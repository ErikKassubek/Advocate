// ADVOCATE-FILE_START

// Copyright (c) 2026 Erik Kassubek
//
// File: advocate_trace_new_elem.go
// Brief: Functionality to record a make
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package runtime

// Struct to store an make
// For now only channel makes are recorded
//
// Fields
//   - tPost int64: time when the operation finished
//   - res AdvocateTraceResource: the resource the op is applied to
//   - op Opertions: type of created primitive
//   - info int: for channel the buffer size, for mutex 0 for mutex, 1 for rwmutex for all other type always 0
//   - file string: file where the operation occurred
//   - line int: line where the operation occurred
type AdvocateTraceAlloc struct {
	t    int64
	res  AdvocateTraceResource
	info int
	file string
	line int
	op   Operation
}

/*
 * AdvocateAlloc adds a channel make to the trace.
 * Args:
 *  opjType string: object type. Must be qualt to string(Operation)
 *  info int: for channel the buffer size, for mutex 0 for mutex and 1 for rwmutex, for all other type always 0
 * Return:
 * 	(int): id for the channel
 */
func AdvocateAlloc(objType string, info int) uint64 {
	if !AdvocateTracingEnabled.Load() {
		return 0
	}

	_, file, line, _ := Caller(2)

	return AdvocateCallerFromPos(objType, info, file, line)
}

func AdvocateCallerFromPos(objType string, info int, file string, line int) uint64 {
	if !AdvocateTracingEnabled.Load() {
		return 0
	}

	timer := GetNextTimeStep()

	id := GetAdvocateObjectID()

	if AdvocateIgnore(file) {
		return id
	}

	op := OperationNone
	switch objType {
	case "C":
		op = OperationAllocChan
	case "M":
		op = OperationAllocMutex
	case "D":
		op = OperationAllocCond
	case "W":
		op = OperationAllocWg
	case "O":
		op = OperationAllocOnce
	case "A":
		op = OperationAllocAtomic
	}

	res := AdvocateTraceResource{id: id, addr: nil}

	elem := AdvocateTraceAlloc{
		t:    timer,
		res:  res,
		file: file,
		line: line,
		info: info,
		op:   op,
	}

	insertIntoTrace(elem)

	return id
}

// Get a string representation of the trace element
//
// Returns:
//   - string: the string representation
func (self AdvocateTraceAlloc) toString() string {
	operationType := ""

	switch self.op {
	case OperationAllocChan:
		operationType = "C"
	case OperationAllocMutex:
		operationType = "M"
	case OperationAllocCond:
		operationType = "D"
	case OperationAllocWg:
		operationType = "W"
	case OperationAllocOnce:
		operationType = "O"
	case OperationAllocAtomic:
		operationType = "A"
	}

	return buildTraceElemString("N", self.t, self.res.id, operationType, self.info, posToString(self.file, self.line), "-")
}

// Get the string representation for the primitive type
//
// Returns:
//   - string representation of the primitive type
// func (self AdvocateTraceAlloc) getOpStr() string {
// 	switch self.op {
// 	case OperationAllocChan:
// 		return "NC"
// 	case OperationAllocMutex:
// 		return "NM"
// 	case OperationAllocCond:
// 		return "ND"
// 	case OperationAllocWg:
// 		return "NW"
// 	}

// 	return "NX"
// }

// getOperation is a getter for the operation
//
// Returns:
//   - Operation: the operation
func (self AdvocateTraceAlloc) getOperation() Operation {
	return self.op
}

// hasCommit returns if the event has committed
//
// Returns:
//   - bool: true if committed, false if only request
func (self AdvocateTraceAlloc) hasCommit() bool {
	return true
}

// resource returns the resources for the operation. Can only be greater 1 for select
//
// Returns:
//   - []AdvocateTraceResource: recources
func (self AdvocateTraceAlloc) resource() []AdvocateTraceResource {
	return []AdvocateTraceResource{self.res}
}

func (self AdvocateTraceAlloc) causedPanic() traceElem { return self }
