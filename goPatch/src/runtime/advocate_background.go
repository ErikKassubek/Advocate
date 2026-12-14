// Copyright (c) 2026 Erik Kassubek
//
// File: advocate_background.go
// Brief: Allow running periodic goroutines in the background
//        Those routines are ignored by checkdead
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

// ADVOCATE-FILE-START

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

// advocateBgWorker is a persistent, parked goroutine that sysmon (or any
// nowritebarrierrec code) can wake to run a function on a normal goroutine,
// where allocation, locks and panics are allowed.
type advocateBgWorker struct {
	g       atomic.Uintptr // parked goroutine, 0 = running or not started
	started uint32
}

// start creates the worker goroutine once. fn runs every time the worker is
// triggered. Returns false if the worker was already started.
func (w *advocateBgWorker) start(fn func()) bool {
	if !atomic.Cas(&w.started, 0, 1) {
		return false
	}
	go w.run(fn)
	return true
}

func (w *advocateBgWorker) run(fn func()) {
	for {
		gopark(advocateBgPark, unsafe.Pointer(w), waitReasonZero, traceBlockForever, 1)
		fn()
	}
}

// Runs after the goroutine is fully parked, so the pointer is only
// published once it is safe to wake it.
func advocateBgPark(gp *g, p unsafe.Pointer) bool {
	(*advocateBgWorker)(p).g.Store(uintptr(unsafe.Pointer(gp)))
	return true
}

// trigger wakes the worker. Returns false if the worker is not parked
// (not started yet, or still busy with the previous trigger).
// Must be called without sched.lock held.
//
//go:nowritebarrierrec
func (w *advocateBgWorker) trigger() bool {
	gp := (*g)(unsafe.Pointer(w.g.Swap(0)))
	if gp == nil {
		return false
	}
	var list gList
	list.push(gp)
	injectglist(&list)
	return true
}

// Wake sysmon if it is in its long idle sleep so it sees new deadlines/ticks.
func advocateWakeSysmon() {
	lock(&sched.lock)
	if sched.sysmonwait.Load() {
		sched.sysmonwait.Store(false)
		notewakeup(&sched.sysmonnote)
	}
	unlock(&sched.lock)
}

// ADVOCATE-FILE-END
