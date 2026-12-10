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

import "internal/runtime/atomic"

var timeoutDeadline atomic.Int64

// Set timeout in seconds
func SetTimeout(d float64) {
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

// ADVOCATE-FILE-END
