// ADVOCATE-FILE_START

// Copyright (c) 2026 Erik Kassubek
//
// File: advocate_trace_channel.go
// Brief: Functionality for the channel
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package runtime

import "unsafe"

var unbufferedChannelComSend = make(map[uint64]int64) // id -> tpost
var unbufferedChannelComRecv = make(map[uint64]int64) // id -> tpost
var unbufferedChannelComSendMutex mutex
var unbufferedChannelComRecvMutex mutex

// Struct to store an operation on a channel variable
//
// Fields
//   - tPre int64: time when the operation started
//   - tPost int64: time when the operation finished
//   - res AdvocateTraceResource: the resource the op is applied to
//   - op Operation: operation type
//   - cl bool: true if the recv was executed because the channel is closed
//   - oId uint64: operation id, communicating send and recv have the same oID
//   - qSize uint: size of the channel buffer
//   - qCount uint: number of element in the buffer after the operation finished
//   - file string: file where the operation occurred
//   - line int: line where the operation occurred
//   - isNil bool: true if the channel is nil
//   - pan bool: true if it caused a panic
type AdvocateTraceChannel struct {
	tReq   int64
	tCom   int64
	res    AdvocateTraceResource
	op     Operation
	cl     bool
	oId    uint64
	qCount uint
	file   string
	line   int
	isNil  bool
	pan    bool
}

// AdvocateChanReq adds a channel send/receive to the trace.
//
// Parameters:
//   - mem unsafe.Pointer: memory address
//   - op Operation: operation send/recv
//   - isNil bool: true if the channel is nil
//
// Returns:
//   - int: index of the operation in the trace, return -1 if it is a atomic operation
func AdvocateChanReq(c *hchan, op Operation, isNil bool) int {
	if !AdvocateTracingEnabled.Load() {
		return -1
	}

	timer := GetNextTimeStep()

	_, file, line, _ := Caller(CallerSkipChanSendRecv)

	if AdvocateIgnore(file) {
		return -1
	}

	var res AdvocateTraceResource
	res, c.id = newAdvocateTraceResource(c.id, unsafe.Pointer(c), "C", int(c.dataqsiz), file, line)

	elem := AdvocateTraceChannel{
		tReq:  timer,
		res:   res,
		op:    op,
		oId:   0,
		file:  file,
		line:  line,
		isNil: isNil,
	}

	return insertIntoTrace(elem)
}

// AdvocateChanClose adds a channel close to the trace
//
// Parameter:
//   - c *hchan
//
// Returns:
//   - index of the operation in the trace
func AdvocateChanClose(c *hchan) int {
	if !AdvocateTracingEnabled.Load() {
		return -1
	}

	timer := GetNextTimeStep()

	_, file, line, _ := Caller(CallerSkipChanClose)
	if AdvocateIgnore(file) {
		return -1
	}

	var res AdvocateTraceResource
	res, c.id = newAdvocateTraceResource(c.id, unsafe.Pointer(c), "C", int(c.dataqsiz), file, line)

	elem := AdvocateTraceChannel{
		tReq:   timer,
		tCom:   timer,
		res:    res,
		op:     OperationChannelClose,
		qCount: c.qcount,
		file:   file,
		line:   line,
	}

	return insertIntoTrace(elem)
}

// AdvocateChanCom sets the operation as successfully finished
//
// Parameters:
//   - index: index of the operation in the trace
//   - c: the channel
//   - op: the operation
func AdvocateChanCom(index int, c *hchan, op Operation) {
	if !AdvocateTracingEnabled.Load() {
		return
	}

	time := GetNextTimeStep()

	if index == -1 {
		return
	}

	elem := currentGoRoutineInfo().getElement(index).(AdvocateTraceChannel)
	elem.tCom = time

	if c.dataqsiz == 0 { // unbuffered channel
		set := false
		switch elem.op {
		case OperationChannelSend:
			lock(&unbufferedChannelComRecvMutex)
			tpost, ok := unbufferedChannelComRecv[elem.res.id]
			unlock(&unbufferedChannelComRecvMutex)
			if ok {
				elem.tCom = tpost - 1
				lock(&unbufferedChannelComRecvMutex)
				delete(unbufferedChannelComRecv, elem.res.id)
				unlock(&unbufferedChannelComRecvMutex)
			} else {
				elem.tCom = time
				lock(&unbufferedChannelComSendMutex)
				unbufferedChannelComSend[elem.res.id] = time
				unlock(&unbufferedChannelComSendMutex)
			}
			set = true
		case OperationChannelRecv:
			lock(&unbufferedChannelComSendMutex)
			tpost, ok := unbufferedChannelComSend[elem.res.id]
			unlock(&unbufferedChannelComSendMutex)
			if ok {
				elem.tCom = tpost + 1
				lock(&unbufferedChannelComSendMutex)
				delete(unbufferedChannelComSend, elem.res.id)
				unlock(&unbufferedChannelComSendMutex)
			} else {
				elem.tCom = time
				lock(&unbufferedChannelComRecvMutex)
				unbufferedChannelComRecv[elem.res.id] = time
				unlock(&unbufferedChannelComRecvMutex)
			}

			set = true
		}
		if !set {
			elem.tCom = time
		}
	}

	elem.qCount = c.qcount

	if c != nil {
		switch op {
		case OperationChannelSend:
			c.numberSend++
			elem.oId = c.numberSend
		case OperationChannelRecv:
			c.numberRecv++
			elem.oId = c.numberRecv
		}
	}

	currentGoRoutineInfo().updateElement(index, elem)
}

// AdvocateChanPostCausedByClose sets the operation as successfully finished
// Args:
//   - index: index of the operation in the trace
func AdvocateChanPostCausedByClose(index int) {
	if !AdvocateTracingEnabled.Load() {
		return
	}

	time := GetNextTimeStep()

	if index == -1 {
		return
	}

	elem := currentGoRoutineInfo().getElement(index).(AdvocateTraceChannel)

	elem.tCom = time
	elem.cl = true

	if elem.op == OperationChannelSend {
		elem.pan = true
	}

	currentGoRoutineInfo().updateElement(index, elem)
}

// Get a string representation of the trace element
//
// Returns:
//   - string: the string representation of the form
//     C,[tPre],[tPost],[id],[operation],[cl],[oId],[qSize],[qCount],[file],[line]
func (self AdvocateTraceChannel) toString() string {
	opStr := ""
	switch self.op {
	case OperationChannelSend:
		opStr = "S"
	case OperationChannelRecv:
		opStr = "R"
	case OperationChannelClose:
		opStr = "C"
	}

	idStr := "*"
	if !self.isNil {
		idStr = uint64ToString(self.res.id)
	}

	panStr := "-"
	if self.pan {
		panStr = "P"
	}

	return buildTraceElemString("C", self.tReq, self.tCom, idStr, opStr, self.cl, self.oId, self.qCount, posToString(self.file, self.line), panStr)
}

// Get a string representation for the channel if it is used as a select case
//
// Returns:
//   - string: the string representation of the form
//     C,[id].[operation].[cl].[oId].[qSize].[qCount]
func (self AdvocateTraceChannel) toStringForSelect() string {
	opStr := ""
	switch self.op {
	case OperationChannelSend:
		opStr = "S"
	case OperationChannelRecv:
		opStr = "R"
	case OperationChannelClose:
		opStr = "C"
	}

	idStr := "*"
	if !self.isNil {
		idStr = uint64ToString(self.res.id)
	}

	return buildTraceElemStringSep(".", "C", idStr, opStr, self.cl, self.oId, self.qCount)
}

// getOperation is a getter for the operation
//
// Returns:
//   - Operation: the operation
func (self AdvocateTraceChannel) getOperation() Operation {
	return self.op
}

// hasCommit returns if the event has committed
//
// Returns:
//   - bool: true if committed, false if only request
func (self AdvocateTraceChannel) hasCommit() bool {
	return self.tCom != 0
}

// resource returns the resources for the operation. Can only be greater 1 for select
//
// Returns:
//   - []AdvocateTraceResource: recources
func (self AdvocateTraceChannel) resource() []AdvocateTraceResource {
	return []AdvocateTraceResource{self.res}
}

func (self AdvocateTraceChannel) causedPanic() traceElem {
	self.pan = true
	return self
}
