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

var (
	timeoutDeadline     atomic.Int64
	advocateFatalBg     advocateBgWorker
	advocateFatalFired  uint32
	advocateFatalReason atomic.Uint32 // 0: timeout, 1: deadlock
)

// Set timeout in seconds
func SetTimeout(d float64) {
	advocateFatalBg.start(advocateFatalFn)

	timeoutDeadline.Store(nanotime() + sToNs(d))
	advocateWakeSysmon()
}

func advocateFatalFn() {
	AdvocateStopFatal(advocateFatalReason.Load())
}

// Returns false if the worker could not be woken (caller should fall back
// to a direct fatal).
//
//go:nowritebarrierrec
func advocateTriggerFatal(reason uint32) bool {
	// Only one fatal event may trigger the worker.
	if !atomic.Cas(&advocateFatalFired, 0, 1) {
		return true
	}

	advocateFatalReason.Store(reason)

	if !advocateFatalBg.trigger() {
		atomic.Store(&advocateFatalFired, 0)
		return false
	}
	return true
}

// ADVOCATE-FILE-END
