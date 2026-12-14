// Copyright (c) 2026 Erik Kassubek
//
// File: advocate.go
// Brief: Func for advocate
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package advocatego

import "runtime"

var FinishFunc func()
var timeoutStarted = false
var timeoutStartedTick = false

func startTimeout(timeout int) {
	if timeoutStarted || timeout < 0 {
		return
	}

	timeoutStarted = true
	runtime.SetTimeout(float64(timeout))
}

func startTimeoutOp() {
	if timeoutStartedTick {
		return
	}

	timeoutStartedTick = true
	runtime.StartAdvocateTick()
}