// Copyright (c) 2025 Erik Kassubek
//
// File: bugInformation.go
// Brief: Bug info constants
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

// ResultType is an ID for a type of result

package buginfo

// possible values for ResultType
const (
	Empty ResultType = ""

	// actual
	ASendOnClosed           ResultType = "A11"
	ACloseOnClosed          ResultType = "A12"
	ACloseOnNilChannel      ResultType = "A13"
	ANegWG                  ResultType = "A14"
	AUnlockOfNotLockedMutex ResultType = "A15"

	ABlockingLocal      ResultType = "A21"
	ADeadlockLocal      ResultType = "A22"
	AMixedDeadlockLocal ResultType = "A23"

	ABlockingGlobal      ResultType = "A31"
	ADeadlockGlobal      ResultType = "A32"
	AMixedDeadlockGlobal ResultType = "A33"

	AConcurrentRecv ResultType = "A41"

	// statoc
	SBlocking ResultType = "S00"

	// possible
	PSendOnClosed     ResultType = "P01"
	PNegWG            ResultType = "P02"
	PUnlockBeforeLock ResultType = "P03"
	PCyclicDeadlock   ResultType = "P04"
	PMixedDeadlock    ResultType = "P05"

	// leaks
	LUnknown   ResultType = "L00"
	LChan      ResultType = "L01"
	LNilChan   ResultType = "L02"
	LSelect    ResultType = "L03"
	LMutex     ResultType = "L04"
	LWaitGroup ResultType = "L05"
	LCond      ResultType = "L06"

	// recording
	RUnknownPanic ResultType = "R01"
	RTimeout      ResultType = "R02"
	RReplayFail   ResultType = "R03"

	// not executed select
	// SNotExecutedWithPartner = "S00"
)

var ResultTypes = map[ResultType]bool{
	ASendOnClosed:           true,
	ACloseOnClosed:          true,
	ACloseOnNilChannel:      true,
	ANegWG:                  true,
	AUnlockOfNotLockedMutex: true,

	ABlockingLocal:       true,
	ADeadlockLocal:       true,
	AMixedDeadlockLocal:  true,
	ABlockingGlobal:      true,
	ADeadlockGlobal:      true,
	AMixedDeadlockGlobal: true,

	AConcurrentRecv: true,

	SBlocking: true,

	PSendOnClosed:     true,
	PNegWG:            true,
	PUnlockBeforeLock: true,
	PCyclicDeadlock:   true,
	PMixedDeadlock:    true,

	LUnknown:      true,
	LChan:         true,
	LNilChan:      true,
	LSelect:       true,
	LMutex:        true,
	LWaitGroup:    true,
	LCond:         true,
	RUnknownPanic: true,
	RTimeout:      true,
	RReplayFail:   true,
}

var ResultTypesSorted = []ResultType{
	ASendOnClosed,
	ACloseOnClosed,
	ACloseOnNilChannel,
	ANegWG,
	AUnlockOfNotLockedMutex,

	ABlockingGlobal,
	ADeadlockGlobal,
	AMixedDeadlockGlobal,
	ABlockingLocal,
	ADeadlockLocal,
	AMixedDeadlockLocal,

	AConcurrentRecv,

	SBlocking,

	PSendOnClosed,
	PNegWG,
	PUnlockBeforeLock,
	PCyclicDeadlock,
	PMixedDeadlock,

	LUnknown,
	LChan,
	LNilChan,
	LSelect,
	LMutex,
	LWaitGroup,
	LCond,

	RUnknownPanic,
	RTimeout,
	RReplayFail,
}

var ResultTypesActual = map[ResultType]bool{
	ASendOnClosed:           true,
	ACloseOnClosed:          true,
	ACloseOnNilChannel:      true,
	ANegWG:                  true,
	AUnlockOfNotLockedMutex: true,
	ABlockingGlobal:         true,
	ADeadlockGlobal:         true,
	AMixedDeadlockGlobal:    true,
	ABlockingLocal:          true,
	ADeadlockLocal:          true,
	AMixedDeadlockLocal:     true,
	AConcurrentRecv:         true,
	SBlocking:               true,
}

var ResultTypesPotential = map[ResultType]bool{
	PSendOnClosed:     true,
	PNegWG:            true,
	PUnlockBeforeLock: true,
	PCyclicDeadlock:   true,
	PMixedDeadlock:    true,
}

var ResultTypesLeak = map[ResultType]bool{
	LUnknown:   true,
	LChan:      true,
	LNilChan:   true,
	LSelect:    true,
	LMutex:     true,
	LWaitGroup: true,
	LCond:      true,
}

var ResultTypesRecording = map[ResultType]bool{
	RUnknownPanic: true,
	RTimeout:      true,
	RReplayFail:   true,
}

var ResultTypesPanic = map[ResultType]bool{
	RUnknownPanic:           true,
	ASendOnClosed:           true,
	ACloseOnClosed:          true,
	AUnlockOfNotLockedMutex: true,
	ANegWG:                  true,
	ABlockingGlobal:         true,
	ADeadlockGlobal:         true,
	AMixedDeadlockGlobal:    true,
}

var ResultTypesBlocking = map[ResultType]bool{
	ABlockingGlobal:      true,
	ADeadlockGlobal:      true,
	AMixedDeadlockGlobal: true,
	ABlockingLocal:       true,
	ADeadlockLocal:       true,
	AMixedDeadlockLocal:  true,

	LUnknown:   true,
	LChan:      true,
	LNilChan:   true,
	LSelect:    true,
	LMutex:     true,
	LWaitGroup: true,
	LCond:      true,
}

func OrderedResult(m map[ResultType]bool) []ResultType {
	result := make([]ResultType, 0, len(m))

	for _, key := range ResultTypesSorted {
		if _, ok := m[key]; ok {
			result = append(result, key)
		}
	}

	return result
}

func ResultTypeFromString(code string) (ResultType, bool) {
	rt := ResultType(code)
	_, ok := ResultTypes[rt]
	if !ok {
		return Empty, ok
	}
	return rt, ok
}

// Values for the possible program exit codes
const (
	ExitCodeNone             = -1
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

// var ResultTypeMap = map[ResultType]string{
// 	ASendOnClosed:           "Actual Send on Closed Channel",
// 	ACloseOnClosed:          "Actual Close on Closed Channel",
// 	AConcurrentRecv:         "Concurrent Receive",
// 	ACloseOnNilChannel:      "Actual close on nil channel",
// 	ABlocking:               "Actual Blocking Bug (Leak)",
// 	ADeadlock:               "Actual Deadlock",
// 	ANegWG:                  "Actual negative Wait Group",
// 	AUnlockOfNotLockedMutex: "Actual unlock of not locked mutex",

// 	SBlocking: "Actual Blocking Bug (static)",

// 	PSendOnClosed:     "Potential send on closed channel",
// 	PNegWG:            "Potential negative waitgroup counter",
// 	PUnlockBeforeLock: "Potential unlock of a not locked mutex",
// 	PCyclicDeadlock:   "Potential cyclic deadlock",
// 	PMixedDeadlock:    "Potential Mixed Deadlock",

// 	LUnknown:   "Leak on routine or unknown element",
// 	LChan:      "Leak on channel",
// 	LNilChan:   "Leak on nil channel",
// 	LSelect:    "Leak on select w",
// 	LMutex:     "Leak on mutex",
// 	LWaitGroup: "Leak on wait group",
// 	LCond:      "Leak on conditional variable",

// 	RUnknownPanic: "Unknown Panic",
// 	RTimeout:      "Timeout",
// 	RReplayFail:   "ReplayFailed",

// 	// SNotExecutedWithPartner: "Not executed select with potential partner",
// }

type BugCrit string

const (
	Bug            BugCrit = "Bug"
	Leak           BugCrit = "Leak"
	Diagnostic     BugCrit = "Diagnostic"
	Replay         BugCrit = "Replay"
	UnknownBugCrit BugCrit = "Unknown"
)

type BugClass string

const (
	Actual          BugClass = "Actual"
	Potential       BugClass = "Potential"
	Runtime         BugClass = "Runtime"
	UnknownBugClass BugClass = "Unknown"
)

type ResultTypeInfo struct {
	Crit        BugCrit
	Class       BugClass
	Name        string
	Explanation string
}

var BugInformation = map[ResultType]ResultTypeInfo{
	RUnknownPanic: {Bug, Runtime, "Unknown Panic", "During the execution of the program, a unknown panic occurred"},
	RTimeout:      {Diagnostic, Runtime, "Timeout", "The execution of the program timed out"},
	RReplayFail:   {Diagnostic, Runtime, "Replay Failed", "The replay was not able to execute the full constraint.\nAt the end of the execution, the replay mechanism was still holding back elements."},

	ASendOnClosed: {
		Bug, Actual,
		"Actual Send on Closed Channel",
		"During the execution of the program, a send on a closed channel occurred.\n" +
			"The occurrence of a send on closed leads to a panic."},
	ACloseOnClosed: {
		Bug, Actual,
		"Actual Close on Closed Channel",
		"During the execution of the program, a close on a close channel occurred.\n" +
			"The occurrence of a close on a closed channel lead to a panic."},
	ACloseOnNilChannel: {
		Bug, Actual,
		"Actual Close on Nil Channel",
		"During the execution of the program, a close on a nil channel occurred.\n" +
			"The occurrence of a close on a nil channel lead to a panic."},
	ANegWG: {
		Bug, Actual,
		"Actual Negative Wait Group",
		"During the execution, a negative wait group counter occurred.\n" +
			"The occurrence of a negative wait group counter lead to a panic."},
	AUnlockOfNotLockedMutex: {
		Bug, Actual,
		"Actual Unlock of Not Locked Mutex",
		"During the execution, a not locked mutex was unlocked.\n" +
			"The occurrence of this lead to a panic."},
	ABlockingGlobal: {
		Bug, Actual,
		"Actual Global Non-Cyclic Blocking Bug",
		"During the execution, a blocking bug was detected.\n" +
			"This means, there is a routine that is blocked, and there is not possibility of it being unblocked in the future\n" +
			"The Blocking was global and lead to a panic."},
	ADeadlockGlobal: {
		Bug, Actual,
		"Actual Global Resource Deadlock",
		"During the execution, a deadlock was detected.\n" +
			"This means, there is are routine that are (cyclical) blocked, and there is not possibility of it being unblocked in the future\n" +
			"The Blocking was global and lead to a panic."},

	AMixedDeadlockGlobal: {
		Bug, Actual,
		"Actual Global Mixed Deadlock",
		"During the execution, a mixed deadlock was detected.\n" +
			"This means, there is are routine that are (cyclical) blocked on a combination of different primitives, and there is not possibility of it being unblocked in the future\n" +
			"The Blocking was global and lead to a panic."},
	ABlockingLocal: {
		Bug, Actual,
		"Actual Local Non-Cyclic Blocking Bug (Permanent Leak)",
		"During the execution, a blocking bug was detected.\n" +
			"This means, there is a routine that is blocked, and there is not possibility of it being unblocked in the future\n" +
			"The Blocking was local and did not lead to a panic."},
	ADeadlockLocal: {
		Bug, Actual,
		"Actual Local Resource Deadlock (Permanent Leak)",
		"During the execution, a deadlock was detected.\n" +
			"This means, there is are routine that are (cyclical) blocked, and there is not possibility of it being unblocked in the future\n" +
			"The Blocking was local and did not lead to a panic."},

	AMixedDeadlockLocal: {
		Bug, Actual,
		"Actual Local Mixed Deadlock (Permanent Leak)",
		"During the execution, a mixed deadlock was detected.\n" +
			"This means, there is are routine that are (cyclical) blocked on a combination of different primitives, and there is not possibility of it being unblocked in the future\n" +
			"The Blocking was local and did not lead to a panic."},
	AConcurrentRecv: {
		Diagnostic, Actual,
		"Actual Concurrent Receive",
		"During the execution of the program, a channel waited to receive at multiple positions at the same time.\n" +
			"In this case, the actual receiver of a send message is chosen randomly.\n" +
			"This can lead to nondeterministic behavior."},
	SBlocking: {
		Bug, Actual,
		"Actual Blocking Bug (static)",
		"During the execution, a blocking bug was detected.\n" +
			"This means, there is a routine that is blocked, and there is not possibility of it being unblocked in the future.\n" +
			"The bug was detected based on static analysis."},

	PSendOnClosed: {
		Bug, Potential,
		"Potential Send on Closed Channel",
		"The analyzer detected a possible send on a closed channel.\n" +
			"Although the send on a closed channel did not occur during the recording, " +
			"it is possible that it will occur, based on the happens before relation.\n" +
			"Such a send on a closed channel leads to a panic.",
	},
	PNegWG: {
		Bug, Potential,
		"Potential Negative WaitGroup Counter",
		"The analyzer detected a possible negative WaitGroup counter.\n" +
			"Although the negative counter did not occur during the recording, " +
			"it is possible that it will occur, based on the happens before relation.\n" +
			"A negative counter will lead to a panic.",
	},
	PUnlockBeforeLock: {
		Bug, Potential,
		"Potential Unlock of Not Locked Mutex",
		"The analyzer detected a possible unlock on a not locked mutex.\n" +
			"Although the unlock of a not locked mutex did not occur during the recording, " +
			"it is possible that it will occur, based on the happens before relation.\n" +
			"A unlock of a not locked mutex will result in a panic.",
	},
	PCyclicDeadlock: {
		Bug, Potential,
		"Potential Cyclic Deadlock",
		"The analysis detected a possible cyclic deadlock.\n" +
			"If this deadlock contains or influences the run of the main routine, this can " +
			"result in the program getting stuck. Otherwise it can lead to an unnecessary use of " +
			"resources.",
	},
	PMixedDeadlock: {
		Bug, Potential,
		"Potential Mixed Deadlock",
		"The analysis detected a Possible Mixed Deadlock.\n" +
			"A mixed deadlock is a situation, where two routines are blocked on each other, " +
			"because they are waiting to send or receive on a channel, while holding locks " +
			"that the other routine needs to proceed.\n" +
			"This can lead to the program getting stuck, if one of the routines is the main routine. " +
			"Otherwise it can lead to an unnecessary use of resources.",
	},

	LUnknown: {
		Leak, Actual,
		"Leak on unknown object",
		"The analyzer detected a leak.\n" +
			"This means that the routine was terminated because of a panic in another routine " +
			"or because the main routine terminated while this routine was still running.\n" +
			"A Leak could potentially resolve itself, if the program would run longer.\n" +
			"This can be a desired behavior, but it can also be a signal for a not otherwise detected block.",
	},
	LChan: {
		Leak, Actual,
		"Leak on Channel",
		"The analyzer detected a Leak on a channel.\n" +
			"A Leak on a channel is a situation, where a channel is " +
			"still blocking at the end of the program.\n" +
			"A Leak could potentially resolve itself, if the program would run longer.\n",
	},
	LNilChan: {
		Leak, Actual,
		"Leak on Nil Channel",
		"The analyzer detected a leak on a nil channel.\n" +
			"A leak on a nil channel is a situation, where a nil channel is still blocking at the end of the program.\n" +
			"A nil channel is a channel, which was never initialized or set to nil." +
			"An operation on a nil channel will block indefinitely.",
	},
	LSelect: {
		Leak, Actual,
		"Leak on Select",
		"The analyzer detected a Leak on a select with a possible partner.\n" +
			"A Leak on a select is a situation, where a select is still blocking at the end of the program.\n" +
			"A Leak could potentially resolve itself, if the program would run longer.\n" +
			"The partner is a corresponding send or receive operation, which communicated with another operation, " +
			"but could communicated with the stuck operation instead, resolving the leak.",
	},
	LMutex: {
		Leak, Actual,
		"Leak on Sync.Mutex",
		"The analyzer detected a leak on a sync.Mutex.\n" +
			"A leak on a sync.Mutex is a situation, where a sync.Mutex lock operations is still blocking at the end of the program.\n" +
			"A Leak could potentially resolve itself, if the program would run longer.\n" +
			"A sync.Mutex lock operation is a operation, which is blocking, because the lock is already acquired.",
	},
	LWaitGroup: {
		Leak, Actual,
		"Leak on Sync.WaitGroup",
		"The analyzer detected a leak on a sync.WaitGroup.\n" +
			"A leak on a sync.WaitGroup is a situation, where a sync.WaitGroup is still blocking at the end of the program.\n" +
			"A Leak could potentially resolve itself, if the program would run longer.\n" +
			"A sync.WaitGroup wait is blocking, because the counter is not zero.",
	},
	LCond: {
		Leak, Actual,
		"Leak on Sync.Cond",
		"The analyzer detected a leak on a sync.Cond.\n" +
			"A leak on a sync.Cond is a situation, where a sync.Cond wait is still blocking at the end of the program.\n" +
			"A Leak could potentially resolve itself, if the program would run longer.\n" +
			"A sync.Cond wait is blocking, because the condition is not met.",
	},
}
