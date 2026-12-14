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

const advocateTickPeriod = 500 * 1000 * 1000 // 500 ms in ns

var (
	advocateTickBg   advocateBgWorker
	advocateTickNext atomic.Int64 // next tick time (nanotime), 0 = disabled
)

// Start the periodic function (call once, e.g. at the start of the program/test).
func StartAdvocateTick() {
	if !advocateTickBg.start(advocateTickFn) {
		return
	}
	advocateTickNext.Store(nanotime() + advocateTickPeriod)
	advocateWakeSysmon()
}

func advocateTickFn() {
	constraintMain.releaseOldest()
}

// Called from sysmon every advocateTickPeriod. If the worker is still busy
// with the previous tick, this tick is skipped.
//
//go:nowritebarrierrec
func advocateTriggerTick() {
	advocateTickBg.trigger()
}

// ADVOCATE-FILE-END
