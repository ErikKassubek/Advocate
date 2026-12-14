// Copyright (c) 2024 Erik Kassubek
//
// File: bugs.go
// Brief: Operations for handling found bugs
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package bugs

import (
	"advocate/analysis/a_base"
	"advocate/trace"
	"advocate/utils/results/buginfo"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// BugElementSelectCase is a type to store a specific id in a select
//
// Parameter:
//   - ID int: id of the involved channel
//   - ObjType string: object type
//   - Index int: internal index of the select int the case
type BugElementSelectCase struct {
	ID      int
	ObjType string
	Index   int
}

// GetBugElementSelectCase builds a BugElementSelectCase from a string
//
// Parameter:
//   - arg string: the string representing the case
//
// Returns:
//   - BugElementSelectCase: the bug select as a BugElementSelectCase
//   - error
func GetBugElementSelectCase(arg string) (BugElementSelectCase, error) {
	elems := strings.Split(arg, ":")
	id, err := strconv.Atoi(elems[1])
	if err != nil {
		return BugElementSelectCase{}, err
	}
	objType := elems[2]
	index, err := strconv.Atoi(elems[3])
	if err != nil {
		return BugElementSelectCase{}, err
	}
	return BugElementSelectCase{id, objType, index}, nil
}

// Bug is a type to describe and store a found bug
//
// Parameter:
//   - Type ResultType: The type of the bug
//   - FalsePos bool: True if the bug is most likely a false positive
//   - TraceElement1 []trace.TraceElement: first list of trace element involved in the bug
//     normally the elements that actually cause the bug, e.g. for send on close the send
//   - TraceElement2 []trace.TraceElement: second list of trace element involved in the bug
//     normally the elements indirectly involved or elements to solve the bug (possible partner),
//     e.g. for send on close the close
type Bug struct {
	Type          buginfo.ResultType
	FalsePos      bool
	TraceElement1 []trace.Element
	// TraceElement1Sel []BugElementSelectCase
	TraceElement2 []trace.Element
}

// GetBugString Convert the bug to a unique string. Mostly used internally
//
// Returns:
//   - string: The bug as a string
func (this Bug) GetBugString() string {
	paths := make([]string, 0)

	for _, t := range this.TraceElement1 {
		paths = append(paths, t.Pos().String())
	}
	for _, t := range this.TraceElement2 {
		paths = append(paths, t.Pos().String())
	}

	sort.Strings(paths)

	res := string(this.Type)
	for _, path := range paths {
		res += path
	}
	return res
}

// ProcessBug processes the bug that was selected from the analysis results
//
// Parameter:
//   - bugStr: The bug that was selected
//
// Returns:
//   - bool: true, if the bug was not a possible, but a actually occurring bug
//     Bug: The bug that was selected
//     error: An error if the bug could not be processed
func ProcessBug(bugStr string) (bool, Bug, error) {
	bug := Bug{}

	bugSplit := strings.Split(bugStr, ",")
	if len(bugSplit) != 4 && len(bugSplit) != 3 {
		return false, bug, errors.New("Could not split bug: " + bugStr)
	}

	bugType := bugSplit[0]

	actual := false

	var ok bool
	bug.Type, ok = buginfo.ResultTypeFromString(bugType)
	if !ok {
		return actual, bug, errors.New("Unknown bug type in process bug: " + bugStr)
	}
	actual = buginfo.BugInformation[bug.Type].Class == buginfo.Actual

	if bug.Type == buginfo.LUnknown {
		return actual, bug, nil
	}

	bug.FalsePos = (bugSplit[1] == "fp")

	bugArg1 := bugSplit[2]
	bugArg2 := ""
	if len(bugSplit) == 4 {
		bugArg2 = bugSplit[3]
	}

	bug.TraceElement1 = make([]trace.Element, 0)
	// bug.TraceElement1Sel = make([]BugElementSelectCase, 0)

	for _, bugArg := range strings.Split(bugArg1, ";") {
		if strings.TrimSpace(bugArg) == "" {
			continue
		}

		if strings.HasPrefix(bugArg, "T") {
			elem, err := a_base.GetTraceElementFromBugArg(bugArg)
			if err != nil {
				return actual, bug, err
			}
			bug.TraceElement1 = append(bug.TraceElement1, elem)
		}
		// else if strings.HasPrefix(bugArg, "S") {
		// 	elem, err := GetBugElementSelectCase(bugArg)
		// 	if err != nil {
		// 		println("Could not read: " + bugArg + " from results")
		// 		return actual, bug, err
		// 	}
		// 	// bug.TraceElement1Sel = append(bug.TraceElement1Sel, elem)
		// }
	}

	bug.TraceElement2 = make([]trace.Element, 0)

	// if !containsArg2 {
	// 	return actual, bug, nil
	// }

	for _, bugArg := range strings.Split(bugArg2, ";") {
		if strings.TrimSpace(bugArg) == "" {
			continue
		}

		if bugArg[0] == 'T' {
			elem, err := a_base.GetTraceElementFromBugArg(bugArg)
			if err != nil {
				return actual, bug, err
			}

			bug.TraceElement2 = append(bug.TraceElement2, elem)
		}
	}

	return actual, bug, nil
}
