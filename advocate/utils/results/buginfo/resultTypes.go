// Copyright (c) 2025 Erik Kassubek
//
// File: ResultType.go
// Brief: Result argument types
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package buginfo

// ResultType is an enum for the type of found bug
type ResultType string

func (rt ResultType) IsLeak() bool {
	return string(rt)[0] == 'L'
}

func (rt ResultType) IsBlocking() bool {
	return rt == ABlockingGlobal || rt == ACyclicDeadlockGlobal || rt == AMixedDeadlockGlobal || rt == ABlockingLocal || rt == ACyclicDeadlockLocal || rt == AMixedDeadlockLocal
}

func (rt ResultType) IsPos() bool {
	return string(rt)[0] == 'P'
}

func (rt ResultType) IsActual() bool {
	return string(rt)[0] == 'A'
}

func (rt ResultType) Args() (string, string) {
	switch rt {
	case ASendOnClosed:
		return "send", "close"
	case ACloseOnClosed:
		return "panic", "close"
	case ACloseOnNilChannel:
		return "close", ""
	case ANegWG:
		return "done", ""
	case AUnlockOfNotLockedMutex:
		return "unlock", ""
	case ABlockingGlobal, ABlockingLocal:
		return "blocking", ""
	case ACyclicDeadlockGlobal, ACyclicDeadlockLocal:
		return "blocking", "" // TODO: add holding
	case AConcurrentRecv:
		return "recv", "recv"
	case AMixedDeadlockGlobal, AMixedDeadlockLocal:
		return "", ""

	// static
	case SBlocking:
		return "blocking", ""

	// possible
	case PSendOnClosed:
		return "send", "close"
	case PNegWG:
		return "done", "add"
	case PUnlockBeforeLock:
		return "unlock", "lock"
	case PCyclicDeadlock:
		return "blocking", "acquired"
	case PMixedDeadlock:
		return "send", "recv"

	// leaks
	case LUnknown:
		return "leak", ""
	case LChan:
		return "leak", ""
	case LNilChan:
		return "leak", ""
	case LSelect:
		return "leak", ""
	case LMutex:
		return "leak", ""
	case LWaitGroup:
		return "leak", ""
	case LCond:
		return "leak", ""

	// recording
	case RUnknownPanic:
		return "panic", ""
	case RTimeout:
		return "", ""
	case RReplayFail:
		return "", ""
	}

	return "", ""
}
