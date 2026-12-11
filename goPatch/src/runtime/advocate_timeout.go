// ADVOCATE-FILE_START

// Copyright (c) 2026 Erik Kassubek
//
// File: advocate_time.go
// Brief: Get the timer
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

var timeoutDeadline atomic.Int64

var (
	advocateWorker      atomic.Uintptr
	advocateFatalFired  uint32
	advocateFatalReason atomic.Uint32 // 0: timeout, 1: deadlock
)

var timeoutStarted bool

// Set timeout in seconds
func SetTimeout(d float64) {
	go advocateFatalWorker()

	timeNano := sToNs(d)
	timeoutDeadline.Store(nanotime() + timeNano)

	// wake sysmon if it is in its long idle sleep so it sees the new deadline
	lock(&sched.lock)
	if sched.sysmonwait.Load() {
		sched.sysmonwait.Store(false)
		notewakeup(&sched.sysmonnote)
	}
	unlock(&sched.lock)
}

func advocateFatalWorker() {
	gopark(
		advocateWorkerPark,
		nil,
		waitReasonZero,
		traceBlockForever,
		1,
	)

	AdvocateStopFatal(advocateFatalReason.Load())
}

func advocateWorkerPark(gp *g, _ unsafe.Pointer) bool {
	advocateWorker.Store(uintptr(unsafe.Pointer(gp)))
	return true
}

//go:nowritebarrierrec
func advocateTriggerFatal(reason uint32) bool {

    // Only one fatal event may trigger the worker.
    if !atomic.Cas(&advocateFatalFired, 0, 1) {
        return true
    }

    gp := (*g)(unsafe.Pointer(advocateWorker.Load()))

    if gp == nil {
        atomic.Store(&advocateFatalFired, 0)
        return false
    }

    advocateFatalReason.Store(reason)

    var list gList
    list.push(gp)

    // Wake the worker.
    // Must be called without sched.lock held.
    injectglist(&list)

    return true
}

// ADVOCATE-FILE-END
