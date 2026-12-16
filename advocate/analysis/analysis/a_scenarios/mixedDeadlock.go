// advocate/analysis/analysis/scenarios/mixedDeadlock.go

// Copyright (c) 2024 Erik Kassubek
//
// File: mixedDeadlock.go
//
// License: BSD-3-Clause

package a_scenarios

import (
	"advocate/analysis/a_base"
	"advocate/analysis/a_hb"
	"advocate/analysis/hb/a_clock"
	"advocate/trace"
	"advocate/utils/log"
	"advocate/utils/results/buginfo"
	"advocate/utils/results/results"
	"advocate/utils/timer"
	"fmt"
)

// A mixed deadlock is a cycle of two routines over one lock l and one channel c:
//   - the holder holds l and is blocked on its operation on c
//   - the waiter is blocked on the acquire of l, which it needs before it can
//     execute the operation on c that would release the holder
//
// From a trace, a mixed deadlock (P05) is reported for two operations on c that
// communicated with each other (send/recv or close/recv), if
//  1. the holder executes its operation while holding l
//  2. the waiter acquires l before its operation, i.e. the operation is inside
//     or after a critical section of l
//  3. the operation of the holder can block: a receive, a send on an unbuffered
//     channel, or a send on a buffered channel if the buffer can be full. This
//     can also be a later send of the holder on c, while it holds l. A close
//     never blocks
//  4. the critical section of the holder and the acquire of the waiter are
//     concurrent, and the acquire does not have to happen before the critical
//     section of the holder
//
// Other routines, that could also release the holder, are not considered. The
// result is therefore a possible mixed deadlock, which is checked by the replay.

// ---------------------------------------------------------------------------
// Data structures
// ---------------------------------------------------------------------------

// mdLockRef associates a lock ID and its CS/PCS status with the concrete RD
type mdLockRef struct {
	LockID a_base.LockID
	IsCS   bool
	RD     *mdRDNode
}

// mdRDNode represents a single lock-acquire event in a goroutine
type mdRDNode struct {
	Thread   int
	Lock     a_base.LockID
	Requests []*trace.ElementMutex
	Elem     *trace.ElementMutex
}

// mdCDNode represents a channel operation that has at least one lock context
type mdCDNode struct {
	Thread     int
	ChanID     int
	OpType     trace.OperationType // ChannelSend | ChannelRecv | ChannelClose
	Buffered   bool
	AssocRDs   []mdLockRef           // CS and PCS lock contexts at time of op
	Elem       *trace.ElementChannel // concrete trace element
	Depth      int                   // total lock stack depth at channel op
	ReadDepth  int                   // read lock depth at channel op (for RWMutex)
	WriteDepth int                   // write lock depth at channel op
}

// mdThreadState holds per-goroutine online recording state
type mdThreadState struct {
	CurrentLockset a_base.Lockset
	ActiveRDs      map[a_base.LockID][]*mdRDNode // Stack for nested locks
	MostRecentRD   map[a_base.LockID]*mdRDNode
	AllRDs         map[a_base.LockID][]*mdRDNode // all acquires in order of execution
	ReadLockCount  map[a_base.LockID]int
	LockDepth      int // Total locks currently held
	ReadDepth      int // Read locks currently held (for RWMutex)
	WriteDepth     int // Write locks currently held
}

// mdState as global analysis state for mixed-deadlock detection
type mdState struct {
	Threads map[int]*mdThreadState
	AllCDs  []*mdCDNode
	Sends   map[int][]*trace.ElementChannel // channel id -> committed sends
	Recvs   map[int][]*trace.ElementChannel // channel id -> committed receives
	Blocked map[mdBlockedKey]mdBlockedSend  // results of mdFindBlocked for buffered channels
}

// mdBlockedKey identifies a pair of routines that use the same channel and lock
type mdBlockedKey struct {
	holder, waiter, channel int
	lock                    a_base.LockID
}

// mdBlockedSend is a send that can be blocked on a full buffer. All values are nil,
// if there is no such send
type mdBlockedSend struct {
	send  *mdCDNode
	ref   mdLockRef
	stuck *mdRDNode
}

var currentMDState mdState

// ---------------------------------------------------------------------------
// Phase 1: Online event recording
// ---------------------------------------------------------------------------

// ResetMixedDeadlockState resets all state before a new analysis run.
func ResetMixedDeadlockState() {
	timer.Start(timer.AnaResource)
	defer timer.Stop(timer.AnaResource)
	currentMDState = mdState{
		Threads: make(map[int]*mdThreadState),
		Sends:   make(map[int][]*trace.ElementChannel),
		Recvs:   make(map[int][]*trace.ElementChannel),
		Blocked: make(map[mdBlockedKey]mdBlockedSend),
	}
}

// getOrCreateMDThread returns the per-goroutine state, creating it if absent.
func getOrCreateMDThread(tid int) *mdThreadState {
	if t, ok := currentMDState.Threads[tid]; ok {
		return t
	}
	t := &mdThreadState{
		CurrentLockset: make(a_base.Lockset),
		ActiveRDs:      make(map[a_base.LockID][]*mdRDNode),
		MostRecentRD:   make(map[a_base.LockID]*mdRDNode),
		AllRDs:         make(map[a_base.LockID][]*mdRDNode),
		ReadLockCount:  make(map[a_base.LockID]int),
		LockDepth:      0,
		ReadDepth:      0,
		WriteDepth:     0,
	}
	currentMDState.Threads[tid] = t
	return t
}

// HandleMutexEventForMixedDeadlock processes one mutex trace event
func HandleMutexEventForMixedDeadlock(element *trace.ElementMutex) {
	timer.Start(timer.AnaResource)
	defer timer.Stop(timer.AnaResource)

	// a failed TryLock or a lock that is still blocked does not hold the lock
	if element.IsAcq() && (!element.IsSuc() || !element.Committed()) {
		return
	}

	tid := element.RoutineID()
	t := getOrCreateMDThread(tid)

	isReadLock := false
	isReadUnlock := false
	switch element.Type(true) {
	case trace.MutexRLock, trace.MutexTryRLock:
		isReadLock = true
	case trace.MutexRUnlock:
		isReadUnlock = true
	}

	lockID := a_base.LockID{ID: element.ResourceID(), ReadLock: isReadLock || isReadUnlock}

	switch element.Type(true) {

	// --------- WRITE LOCK ---------
	case trace.MutexLock, trace.MutexTryLock:
		mdPushRD(t, tid, lockID, element, element)
		t.CurrentLockset.Add(lockID, element)
		t.LockDepth++
		t.WriteDepth++

	// --------- READ LOCK (RWMutex RLock) ---------
	case trace.MutexRLock, trace.MutexTryRLock:
		if _, ok := t.ReadLockCount[lockID]; !ok {
			t.ReadLockCount[lockID] = 0
		}
		t.ReadLockCount[lockID]++

		if t.ReadLockCount[lockID] == 1 {
			mdPushRD(t, tid, lockID, element, element)
			t.CurrentLockset.Add(lockID, element)
			t.LockDepth++
		}
		t.ReadDepth++

	// --------- WRITE UNLOCK ---------
	case trace.MutexUnlock:
		t = mdGetHolder(t, lockID)
		if stack, ok := t.ActiveRDs[lockID]; ok && len(stack) > 0 {
			rd := stack[len(stack)-1]
			t.ActiveRDs[lockID] = stack[:len(stack)-1]
			t.MostRecentRD[lockID] = rd
			if len(t.ActiveRDs[lockID]) == 0 {
				delete(t.ActiveRDs, lockID)
			}
			t.LockDepth--
			t.WriteDepth--
		}
		t.CurrentLockset.Remove(lockID)

	// --------- READ UNLOCK (RWMutex RUnlock) ---------
	case trace.MutexRUnlock:
		t = mdGetHolder(t, lockID)
		if _, ok := t.ReadLockCount[lockID]; !ok {
			break
		}

		t.ReadLockCount[lockID]--
		t.ReadDepth--

		if t.ReadLockCount[lockID] == 0 {
			if stack, ok := t.ActiveRDs[lockID]; ok && len(stack) > 0 {
				rd := stack[len(stack)-1]
				t.ActiveRDs[lockID] = stack[:len(stack)-1]
				t.MostRecentRD[lockID] = rd
				if len(t.ActiveRDs[lockID]) == 0 {
					delete(t.ActiveRDs, lockID)
				}
				t.LockDepth--
			}
			t.CurrentLockset.Remove(lockID)
			delete(t.ReadLockCount, lockID)
		}

	default:
		log.Error(fmt.Sprintf("MD phase1: unknown mutex operation: %s", element.String()))
	}
}

// mdGetHolder returns the state of the routine that holds the lock. This is
// normally the routine that executes the unlock, but in Go a lock can also be
// released by another routine.
//
// Parameter:
//   - t *mdThreadState: state of the routine that executes the unlock
//   - lockID a_base.LockID: the lock that is released
//
// Returns:
//   - *mdThreadState: state of the holder, t if no routine holds the lock
func mdGetHolder(t *mdThreadState, lockID a_base.LockID) *mdThreadState {
	if len(t.ActiveRDs[lockID]) > 0 {
		return t
	}

	// A read lock can have multiple holders. Use the one that acquired it first,
	// to not depend on the iteration order of the map
	holder := t
	first := -1
	for _, other := range currentMDState.Threads {
		stack := other.ActiveRDs[lockID]
		if len(stack) == 0 {
			continue
		}
		if tReq := stack[0].Elem.T(trace.Request); first == -1 || tReq < first {
			holder = other
			first = tReq
		}
	}
	return holder
}

// mdPushRD pushes a new RD node onto the stack for the given lock
func mdPushRD(
	t *mdThreadState,
	tid int,
	lockID a_base.LockID,
	event *trace.ElementMutex,
	element *trace.ElementMutex,
) {
	rd := &mdRDNode{
		Thread:   tid,
		Lock:     lockID,
		Requests: []*trace.ElementMutex{event},
		Elem:     element,
	}
	t.ActiveRDs[lockID] = append(t.ActiveRDs[lockID], rd)
	t.AllRDs[lockID] = append(t.AllRDs[lockID], rd)
}

// HandleChannelEventForMixedDeadlock processes one channel trace event
func HandleChannelEventForMixedDeadlock(element *trace.ElementChannel) {
	timer.Start(timer.AnaResource)
	defer timer.Stop(timer.AnaResource)

	opType := element.Type(true)
	switch opType {
	case trace.ChannelSend, trace.ChannelRecv, trace.ChannelClose:
	default:
		return
	}

	mdAddChannelOp(element)

	tid := element.RoutineID()
	t := getOrCreateMDThread(tid)

	var assocRDs []mdLockRef

	// CS locks: currently held locks at time of channel op
	for lockID := range t.CurrentLockset {
		if stack, ok := t.ActiveRDs[lockID]; ok && len(stack) > 0 {
			topRD := stack[len(stack)-1]
			assocRDs = append(assocRDs, mdLockRef{LockID: lockID, IsCS: true, RD: topRD})
		}
	}

	// PCS locks: released before the channel op
	for lockID, rd := range t.MostRecentRD {
		if _, held := t.CurrentLockset[lockID]; held {
			continue
		}
		assocRDs = append(assocRDs, mdLockRef{LockID: lockID, IsCS: false, RD: rd})
	}

	if len(assocRDs) == 0 {
		return
	}

	cd := &mdCDNode{
		Thread:     tid,
		ChanID:     element.ResourceID(),
		OpType:     opType,
		Buffered:   element.IsBuffered(),
		AssocRDs:   assocRDs,
		Elem:       element,
		Depth:      t.LockDepth,
		ReadDepth:  t.ReadDepth,
		WriteDepth: t.WriteDepth,
	}
	currentMDState.AllCDs = append(currentMDState.AllCDs, cd)
}

// HandleSelectEventForMixedDeadlock processes one select trace event. The select
// is only used to count the operations on the buffered channels.
func HandleSelectEventForMixedDeadlock(element *trace.ElementSelect) {
	timer.Start(timer.AnaResource)
	defer timer.Stop(timer.AnaResource)

	if chosen := element.ChosenCase(); chosen != nil {
		mdAddChannelOp(chosen)
	}
}

// mdAddChannelOp stores a committed send or receive
func mdAddChannelOp(element *trace.ElementChannel) {
	if !element.Committed() {
		return
	}

	id := element.ResourceID()
	switch element.Type(true) {
	case trace.ChannelSend:
		currentMDState.Sends[id] = append(currentMDState.Sends[id], element)
	case trace.ChannelRecv:
		if !element.GetClosed() { // does not take an element from the buffer
			currentMDState.Recvs[id] = append(currentMDState.Recvs[id], element)
		}
	}
}

// ---------------------------------------------------------------------------
// Phase 2: Offline CD-CD partner matching
// ---------------------------------------------------------------------------

// CheckForMixedDeadlock as entry point
func CheckForMixedDeadlock() {
	timer.Start(timer.AnaResource)
	defer timer.Stop(timer.AnaResource)

	cdByChan := make(map[int][]*mdCDNode, len(currentMDState.AllCDs))
	for _, cd := range currentMDState.AllCDs {
		cdByChan[cd.ChanID] = append(cdByChan[cd.ChanID], cd)
	}

	reported := make(map[[2]*trace.ElementChannel]bool)

	for _, cd := range currentMDState.AllCDs {
		switch cd.OpType {

		case trace.ChannelRecv:
			partner := mdFindPartnerForRecv(cd, cdByChan)
			if partner != nil {
				mdCheckAndReport(cd, partner, reported)
			}

		case trace.ChannelSend:
			if cd.Buffered {
				continue
			}
			partner := mdFindPartnerCDByElem(cd.Elem.GetPartner(), cdByChan[cd.ChanID])
			if partner == nil {
				continue
			}
			mdCheckAndReport(cd, partner, reported)

		default:
		}
	}
}

// ---------------------------------------------------------------------------
// Partner lookup helpers
// ---------------------------------------------------------------------------

func mdFindPartnerForRecv(recvCD *mdCDNode, cdByChan map[int][]*mdCDNode) *mdCDNode {
	elem := recvCD.Elem
	if elem.GetClosed() {
		return mdFindCloseCDNode(recvCD, cdByChan)
	}
	return mdFindPartnerCDByElem(elem.GetPartner(), cdByChan[recvCD.ChanID])
}

func mdFindPartnerCDByElem(partnerElem *trace.ElementChannel, candidates []*mdCDNode) *mdCDNode {
	if partnerElem == nil {
		return nil
	}
	for _, c := range candidates {
		if c.Elem == partnerElem {
			return c
		}
	}
	return nil
}

func mdFindCloseCDNode(recvCD *mdCDNode, cdByChan map[int][]*mdCDNode) *mdCDNode {
	for _, c := range cdByChan[recvCD.ChanID] {
		if c.OpType != trace.ChannelClose {
			continue
		}
		if c.Thread == recvCD.Thread {
			continue
		}
		return c
	}
	return nil
}

// ---------------------------------------------------------------------------
// MD condition checks and reporting
// ---------------------------------------------------------------------------

func mdCheckAndReport(cdA, cdB *mdCDNode, reported map[[2]*trace.ElementChannel]bool) {
	key := mdPairKey(cdA.Elem, cdB.Elem)
	if reported[key] {
		return
	}

	for _, refA := range cdA.AssocRDs {
		for _, refB := range cdB.AssocRDs {

			if !refA.LockID.EqualsCouldBlock(refB.LockID) {
				continue
			}

			if !refA.IsCS && !refB.IsCS {
				continue
			}

			if refA.IsCS && refB.IsCS && !cdA.Buffered {
				if cdA.OpType != trace.ChannelClose && cdB.OpType != trace.ChannelClose {
					continue
				}
			}

			// The holder must hold the lock while it is blocked on the channel,
			// the waiter must need the lock to get to its channel operation
			blockedA, blockedRefA, stuckB := mdFindBlocked(cdA, refA, cdB, refB)
			blockedB, blockedRefB, stuckA := mdFindBlocked(cdB, refB, cdA, refA)

			aIsHolder := stuckB != nil
			if stuckA == nil && stuckB == nil {
				continue
			} else if stuckA != nil && stuckB != nil { // both possible
				holder, _, _, _ := mdDetermineRoles(cdA, refA, cdB, refB)
				aIsHolder = holder == cdA
			}

			holderCD, holderRef, waiterCD, waiterRef := blockedA, blockedRefA, cdB, refB
			waiterRef.RD = stuckB
			if !aIsHolder {
				holderCD, holderRef, waiterCD, waiterRef = blockedB, blockedRefB, cdA, refA
				waiterRef.RD = stuckA
			}

			mdReportCandidate(holderCD, holderRef, waiterCD, waiterRef)
			reported[key] = true
			return
		}
	}
}

// mdFindBlocked checks if the holder can be blocked on its channel operation
// while it holds the lock, and the waiter needs this lock before it can release
// the holder.
//
// Parameter:
//   - holder *mdCDNode: channel operation of the possible holder
//   - holderRef mdLockRef: lock of the possible holder
//   - waiter *mdCDNode: channel operation of the possible waiter
//   - waiterRef mdLockRef: lock of the possible waiter
//
// Returns:
//   - *mdCDNode: the operation on which the holder is blocked. This is either the
//     given one, or a later send on the same buffered channel
//   - mdLockRef: the lock the holder holds during this operation
//   - *mdRDNode: the lock acquire in which the waiter gets stuck, nil if the
//     deadlock is not possible with these roles
func mdFindBlocked(holder *mdCDNode, holderRef mdLockRef, waiter *mdCDNode, waiterRef mdLockRef) (*mdCDNode, mdLockRef, *mdRDNode) {
	// a close never blocks
	if !holderRef.IsCS || holder.OpType == trace.ChannelClose {
		return nil, mdLockRef{}, nil
	}

	if !mdLockAcqAreConcurrent(holderRef.RD, waiterRef.RD) {
		return nil, mdLockRef{}, nil
	}

	if holder.OpType == trace.ChannelRecv || !holder.Buffered {
		return holder, holderRef, waiterRef.RD
	}

	// A send on a buffered channel only blocks if the buffer is full. This may only
	// be possible for a later send of the holder, which also holds the lock.
	// The result is stored, because the search would otherwise be repeated for each
	// message. The pairs are checked in the order of the trace.
	key := mdBlockedKey{holder: holder.Thread, waiter: waiter.Thread, channel: holder.ChanID, lock: waiterRef.LockID}
	if b, ok := currentMDState.Blocked[key]; ok {
		if b.send == nil || b.send.Elem.T(trace.Request) >= holder.Elem.T(trace.Request) {
			return b.send, b.ref, b.stuck
		}
	}

	res := mdBlockedSend{}
search:
	for _, send := range currentMDState.AllCDs {
		if send.Thread != holder.Thread || send.ChanID != holder.ChanID || send.OpType != trace.ChannelSend ||
			send.Elem.T(trace.Request) < holder.Elem.T(trace.Request) {
			continue
		}
		for _, ref := range send.AssocRDs {
			if !ref.IsCS || !ref.LockID.EqualsCouldBlock(waiterRef.LockID) {
				continue
			}
			if stuck := mdFindStuckAcq(send, ref, waiter, waiterRef); stuck != nil {
				res = mdBlockedSend{send: send, ref: ref, stuck: stuck}
				break search
			}
		}
	}
	currentMDState.Blocked[key] = res
	return res.send, res.ref, res.stuck
}

// mdFindStuckAcq returns the lock acquire in which the waiter gets stuck, while
// the holder is blocked on a send, because the buffer is full.
//
// This is most likely, if the waiter gets stuck as early as possible, because it
// has then taken the fewest messages. The strong clocks can not be used to find
// this acquire, because they also contain the order of the critical sections,
// which can be different in another run.
//
// Parameter:
//   - send *mdCDNode: send on a buffered channel
//   - sendRef mdLockRef: lock that is held during the send
//   - waiter *mdCDNode: channel operation of the waiter
//   - waiterRef mdLockRef: lock of the waiter
//
// Returns:
//   - *mdRDNode: the lock acquire, nil if the buffer cannot be full
func mdFindStuckAcq(send *mdCDNode, sendRef mdLockRef, waiter *mdCDNode, waiterRef mdLockRef) *mdRDNode {
	for _, rd := range currentMDState.Threads[waiter.Thread].AllRDs[waiterRef.LockID] {
		if mdMustBeBefore(rd.Elem, sendRef.RD.Elem) {
			continue
		}
		if !mdMustBeBefore(send.Elem, rd.Elem) && mdBufferCanBeFull(send.Elem, rd.Elem) {
			return rd
		}
		break
	}
	return nil
}

// mdBufferCanBeFull checks if the buffer of the channel can be full when the
// send is executed, while another routine is stuck at a lock. The buffer can
// contain all sends that do not have to be after the send, except those for which
// a receive must have already made place again.
//
// Parameter:
//   - send *trace.ElementChannel: the send on a buffered channel
//   - stuck *trace.ElementMutex: the lock operation where the other routine is stuck
//
// Returns:
//   - bool: true if the buffer can be full
func mdBufferCanBeFull(send *trace.ElementChannel, stuck *trace.ElementMutex) bool {
	id := send.ResourceID()

	if len(currentMDState.Sends[id]) <= send.QSize() {
		return false
	}

	inBuffer := 0
	for _, other := range currentMDState.Sends[id] {
		if other != send && !mdMustBeBefore(send, other) {
			inBuffer++
		}
	}
	for _, recv := range currentMDState.Recvs[id] {
		if mdMustBeBefore(recv, send) || mdMustBeBefore(recv, stuck) {
			inBuffer--
		}
	}

	return inBuffer >= send.QSize()
}

// mdMustBeBefore returns if a is always executed before b. It uses the weak
// clocks, because the order of communications and locks can change between runs.
func mdMustBeBefore(a, b trace.Element) bool {
	if a.RoutineID() == b.RoutineID() {
		return a.T(trace.Request) < b.T(trace.Request)
	}
	return a_clock.GetHappensBefore(a.VC(a_clock.Weak), b.VC(a_clock.Weak)) == a_hb.Before
}

func mdLockAcqAreConcurrent(rdA, rdB *mdRDNode) bool {
	if rdA == nil || rdB == nil {
		return false
	}
	for _, reqA := range rdA.Requests {
		if reqA.VC(a_clock.Strong) == nil {
			continue
		}
		for _, reqB := range rdB.Requests {
			if reqB.VC(a_clock.Strong) == nil {
				continue
			}
			if a_clock.GetHappensBefore(reqA.VC(a_clock.Strong), reqB.VC(a_clock.Strong)) == a_hb.Concurrent {
				return true
			}
		}
	}
	return false
}

// mdDetermineRoles assigns holder and waiter roles
func mdDetermineRoles(
	cdA *mdCDNode, refA mdLockRef,
	cdB *mdCDNode, refB mdLockRef,
) (holderCD *mdCDNode, holderRef mdLockRef, waiterCD *mdCDNode, waiterRef mdLockRef) {

	// Asymmetric: CS side is the holder
	if refA.IsCS && !refB.IsCS {
		return cdA, refA, cdB, refB
	}
	if refB.IsCS && !refA.IsCS {
		return cdB, refB, cdA, refA
	}

	// Both CS (MD2-1)
	if refA.IsCS && refB.IsCS {
		// For RWMutex: reader with read lock should be holder
		if cdA.ReadDepth > 0 && cdB.ReadDepth == 0 {
			return cdA, refA, cdB, refB
		}
		if cdB.ReadDepth > 0 && cdA.ReadDepth == 0 {
			return cdB, refB, cdA, refA
		}
		// Otherwise use total depth (deeper stack = inner CS = holder)
		if cdA.Depth > cdB.Depth {
			return cdA, refA, cdB, refB
		}
		if cdB.Depth > cdA.Depth {
			return cdB, refB, cdA, refA
		}
	}

	// Both CS with same depth VC order
	if len(refA.RD.Requests) > 0 && len(refB.RD.Requests) > 0 {
		vcA := refA.RD.Requests[0].VC(a_clock.Strong)
		vcB := refB.RD.Requests[0].VC(a_clock.Strong)
		if vcA != nil && vcB != nil {
			switch a_clock.GetHappensBefore(vcA, vcB) {
			case a_hb.Before:
				return cdB, refB, cdA, refA
			case a_hb.After:
				return cdA, refA, cdB, refB
			}
		}
	}

	// Tie-break: larger tPre = acquired later = holder
	tPreA, tPreB := 0, 0
	if refA.RD.Elem != nil {
		tPreA = refA.RD.Elem.T(trace.Request)
	}
	if refB.RD.Elem != nil {
		tPreB = refB.RD.Elem.T(trace.Request)
	}
	if tPreA >= tPreB {
		return cdA, refA, cdB, refB
	}
	return cdB, refB, cdA, refA
}

// ---------------------------------------------------------------------------
// Reporting
// ---------------------------------------------------------------------------

func mdReportCandidate(
	holderCD *mdCDNode, holderRef mdLockRef,
	waiterCD *mdCDNode, waiterRef mdLockRef,
) {
	if holderCD.Elem == nil || holderRef.RD == nil || holderRef.RD.Elem == nil ||
		waiterCD.Elem == nil || waiterRef.RD == nil || waiterRef.RD.Elem == nil {
		log.Error("MD report: nil element pointer in candidate — skipping")
		return
	}

	// holder's channel element
	holderChanRes := results.TraceElementResult{
		RoutineID:  int(holderCD.Thread),
		ResourceID: holderCD.ChanID,
		TRequest:   holderCD.Elem.T(trace.Request),
		ObjType:    holderCD.OpType,
		File:       holderCD.Elem.File(),
		Line:       holderCD.Elem.Line(),
	}

	// holder's lock acquire element
	holderLockReq := holderRef.RD.Requests[0]
	holderLockRes := results.TraceElementResult{
		RoutineID:  int(holderRef.RD.Thread),
		ResourceID: holderRef.LockID.ID,
		TRequest:   holderLockReq.T(trace.Request),
		ObjType:    "ML",
		File:       holderLockReq.File(),
		Line:       holderLockReq.Line(),
	}

	// waiter's channel element
	waiterChanRes := results.TraceElementResult{
		RoutineID:  int(waiterCD.Thread),
		ResourceID: waiterCD.ChanID,
		TRequest:   waiterCD.Elem.T(trace.Request),
		ObjType:    waiterCD.OpType,
		File:       waiterCD.Elem.File(),
		Line:       waiterCD.Elem.Line(),
	}

	// waiter's lock acquire element (stuck element)
	waiterLockReq := waiterRef.RD.Requests[0]
	waiterLockRes := results.TraceElementResult{
		RoutineID:  int(waiterRef.RD.Thread),
		ResourceID: waiterRef.LockID.ID,
		TRequest:   waiterLockReq.T(trace.Request),
		ObjType:    "ML",
		File:       waiterLockReq.File(),
		Line:       waiterLockReq.Line(),
	}

	stuckElement := waiterLockRes
	stuckElement.ObjType = "DH"

	cycleElements := []results.ResultElem{
		holderChanRes,
		holderLockRes,
		waiterChanRes,
		waiterLockRes,
	}

	results.Result(
		results.CRITICAL,
		buginfo.PMixedDeadlock,
		[]results.ResultElem{stuckElement}, cycleElements,
	)
}

// mdPairKey returns a canonical key for a channel-element pair (de-duplication)
func mdPairKey(a, b *trace.ElementChannel) [2]*trace.ElementChannel {
	if a.T(trace.Request) <= b.T(trace.Request) {
		return [2]*trace.ElementChannel{a, b}
	}
	return [2]*trace.ElementChannel{b, a}
}
