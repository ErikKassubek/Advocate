// ADVOCATE-FILE_START

// Copyright (c) 2026 Erik Kassubek
//
// File: advocate_exit.go
// Brief: Functionality for the exit codes
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package runtime

var advocateExitCode = 0
var advocateExitCodePos = ""
var hasReturnedExitCode = false

const (
	ExitCodeDefault          = 0
	ExitCodePanic            = 3
	ExitCodeTimeout          = 10
	ExitCodeDeadlock         = 20
	ExitCodeSendClose        = 30
	ExitCodeCloseClose       = 32
	ExitCodeCloseNil         = 33
	ExitCodeNegativeWG       = 34
	ExitCodeUnlockBeforeLock = 35
)

var ExitCodeNames = map[int]string{
	0:  "The replay terminated normally",
	3:  "The program panicked unexpectedly",
	10: "Timeout",
	20: "all goroutines are asleep - deadlock!",
	30: "Send on close",
	31: "Receive on close",
	32: "Close on close",
	33: "Close on nil",
	34: "Negative WaitGroup counter",
	35: "Unlock of unlocked mutex",
}

// GetExitCode returns the exit code and exit position
//
// Returns:
//   - int: exit code
//   - string: exit position
func GetExitCode() (int, string) {
	return advocateExitCode, advocateExitCodePos
}

// SetExitCodeFromPanicMsg sets the panic info from the panic message
//
// Parameter:
//   - msg any: the panic message
func SetExitCodeFromPanicMsg(msg any) int {
	skip := 3

	switch m := msg.(type) {
	case plainError:
		if m.Error() == "send on closed channel" {
			advocateExitCode = ExitCodeSendClose
			skip = 5
		} else if m.Error() == "close of closed channel" {
			advocateExitCode = ExitCodeCloseClose
			skip = 4
		} else if m.Error() == "close of nil channel" {
			advocateExitCode = ExitCodeCloseNil
			skip = 4
		}
	case string:
		if m == "sync: negative WaitGroup counter" {
			advocateExitCode = ExitCodeNegativeWG
			skip = 5
		} else if hasPrefix(m, "test timed out") || hasPrefix(m, "Timeout") {
			advocateExitCode = ExitCodeTimeout
		} else if m == "sync: unlock of unlocked mutex" {
			advocateExitCode = ExitCodeUnlockBeforeLock
			skip = 6
		} else if m == "sync: Unlock of unlocked RWMutex" {
			advocateExitCode = ExitCodeUnlockBeforeLock
			skip = 4
		} else if m == "sync: RUnlock of unlocked RWMutex" {
			advocateExitCode = ExitCodeUnlockBeforeLock
			skip = 5
		} else if m == "Timeout" {
			advocateExitCode = ExitCodeTimeout
			skip = 0
		} else if m == "Deadlock" {
			advocateExitCode = ExitCodeDeadlock
		}
	default:
		var p _panic
		p.arg = msg
		preprintpanics(&p)
		printpanics(&p)
		print("\n")
		println("START STACK")
		printAllGoroutines()
		println("END STACK")
	}

	if advocateExitCode == 0 {
		advocateExitCode = ExitCodePanic
	}

	return skip
}

func SetExitCodeFromPanicMsgNoWriteBarrier(msg string) {
	if msg == "Timeout" {
		advocateExitCode = ExitCodeTimeout
	} else if msg == "Deadlock" {
		advocateExitCode = ExitCodeDeadlock
	} else {
		advocateExitCode = ExitCodePanic
	}
}

// Unwind the program with the given code if the program panics.
//
// Parameter:
//   - msg: the panic message
func AdvocateStop(msg any) {
	// if hasPanicked {
	// 	println("Second Panic")
	// 	return
	// }
	// hasPanicked = true

	constraintMain.releaseAllBlocked()

	skip := SetExitCodeFromPanicMsg(msg)

	_, file, line, _ := Caller(skip)
	advocateExitCodePos = file + posSep + intToString(line)

	if advocateFuzzingEnabled.Load() {
		FinishFuzzingFunc()
	} else if AdvocateTracingEnabled.Load() {
		FinishTracingFunc()
	}

	// if !IsReplayEnabled() {
	// 	return
	// }

	ShowExit(advocateExitCode, msg)
}

// Unwind the program with the given code if the program panics.
// Does not call Caller
// Does not violate write barriers
//
// Parameter:
//   - msg: the panic message
func AdvocateStopFatal(reason uint32) {
	// if hasPanicked {
	// 	println("Second Panic")
	// 	return
	// }
	// hasPanicked = true

	// constraintMain.releaseAllBlocked()

	msg := "Timeout"
	if reason == 1 {
		msg = "Deadlock"
	}

	SetExitCodeFromPanicMsgNoWriteBarrier(msg)

	if advocateFuzzingEnabled.Load() {
		FinishFuzzingFunc() // TODO: make fatal
	} else if AdvocateTracingEnabled.Load() {
		FinishTracingFunc()
	}

	// if !IsReplayEnabled() {
	// 	return
	// }

	ShowExitFatal(advocateExitCode)
}

// Print the exit the program with the given code.
//
// Parameter:
//   - code: the exit code
//   - msg any: message
func ShowExit(code int, msg any) {
	if !hasReturnedExitCode {
		println("\nExit Replay with code ", code, ExitCodeNames[code])
		hasReturnedExitCode = true
	} else {
		println("Exit code already returned")
	}

	if msg != "" {
		print("Exit Message: ")

		var p _panic
		p.arg = msg
		preprintpanics(&p)
		printpanics(&p)
		print("\n")
	}

	// exit(int32(code))
}

// Print the exit the program with the given code.
// Does not violate write barriers
//
// Parameter:
//   - code: the exit code
func ShowExitFatal(code int) {
	if !hasReturnedExitCode {
		println("\nExit Replay with code ", code, ExitCodeNames[code])
		hasReturnedExitCode = true
	} else {
		println("Exit code already returned")
	}

	if code == ExitCodeDeadlock {
		fatal("all goroutines are asleep - deadlock!")
	}
	fatal("Timeout")

	// exit(int32(code))
}
