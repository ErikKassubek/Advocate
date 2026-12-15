// Copyright (c) 2026 Erik Kassubek
//
// File: bufferedChannel_test.go
// Brief: Tests for the happens before relation of buffered channels
//
// License: BSD-3-Clause

package a_analysis

import (
	"advocate/analysis/a_base"
	"advocate/trace"
	"advocate/utils/flags"
	"advocate/utils/results/results"
	"advocate/utils/timer"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// nextID makes sure, that each test uses new resource ids
var nextID = 1000

// chanOp is an operation on one of the channels
type chanOp struct {
	rout, req, com int
	ch             string // "data" (unbuffered) or "done" (buffered)
	op             string // S, R, C, or s, r for an operation in a select
	oID, qCount    int
}

// countResults runs the given analysis and returns how often the code was found
func countResults(t *testing.T, analysis flags.AnalysisCases, code string, routines, doneSize int, ops []chanOp) int {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	nextID += 2
	ids := map[string]string{"data": strconv.Itoa(nextID), "done": strconv.Itoa(nextID + 1)}

	tr := trace.NewTrace()
	for rout := 1; rout <= routines; rout++ {
		tr.AddRoutine(rout)
	}
	check(tr.AddTraceElementAlloc(1, "1", ids["data"], "C", "0", "main.go#1"))
	check(tr.AddTraceElementAlloc(1, "2", ids["done"], "C", strconv.Itoa(doneSize), "main.go#2"))
	for rout := 2; rout <= routines; rout++ {
		check(tr.AddTraceElementFork(1, strconv.Itoa(1+rout), strconv.Itoa(rout), "main.go#3"))
	}
	for i, o := range ops {
		if o.op == "s" || o.op == "r" {
			c := fmt.Sprintf("%s.%s.f.%d.%d", ids[o.ch], strings.ToUpper(o.op), o.oID, o.qCount)
			check(tr.AddTraceElementSelect(o.rout, strconv.Itoa(o.req), strconv.Itoa(o.com), strconv.Itoa(100+i),
				"C."+c, "0", "main.go#"+strconv.Itoa(10+i), ""))
			continue
		}
		check(tr.AddTraceElementChannel(o.rout, strconv.Itoa(o.req), strconv.Itoa(o.com), ids[o.ch], o.op, "f",
			strconv.Itoa(o.oID), strconv.Itoa(o.qCount), "main.go#"+strconv.Itoa(10+i), ""))
	}

	dir := t.TempDir()
	timer.Init(dir)
	for key := range flags.AnalysisCasesMap {
		flags.AnalysisCasesMap[key] = false
	}
	flags.AnalysisCasesMap[analysis] = true

	a_base.Clear(true)
	machine := filepath.Join(dir, "machine.log")
	results.InitResults(filepath.Join(dir, "readable.log"), machine)
	tr.Sort()
	a_base.SetMainTrace(&tr)
	RunHBAnalysis(false)
	_, err := results.CreateResultFiles(true)
	check(err)
	content, err := os.ReadFile(machine)
	check(err)
	return strings.Count(string(content), code)
}

// In all cases, the workers send on data, and then on done. Routine 1 closes
// data after it has received from done. The close is therefore always after the
// sends on data.
func TestBufferedSendBeforeRecv(t *testing.T) {
	tests := map[string]struct {
		size int
		ops  []chanOp
	}{
		"value in buffer": {1, []chanOp{
			{3, 10, 13, "data", "R", 1, 0},
			{2, 11, 12, "data", "S", 1, 0},
			{2, 20, 21, "done", "S", 1, 1},
			{1, 30, 31, "done", "R", 1, 0},
			{1, 40, 41, "data", "C", 0, 0},
		}},
		"direct handoff": {1, []chanOp{
			{1, 9, 31, "done", "R", 1, 0},
			{3, 10, 13, "data", "R", 1, 0},
			{2, 11, 12, "data", "S", 1, 0},
			{2, 20, 21, "done", "S", 1, 0},
			{1, 40, 41, "data", "C", 0, 0},
		}},
		// the second send is executed before the first receive has returned
		"direct handoff followed by send": {2, []chanOp{
			{1, 9, 31, "done", "R", 1, 1},
			{3, 10, 13, "data", "R", 1, 0},
			{2, 11, 12, "data", "S", 1, 0},
			{3, 14, 17, "data", "S", 2, 0},
			{4, 15, 18, "data", "R", 2, 0},
			{2, 20, 21, "done", "S", 1, 0},
			{3, 22, 23, "done", "S", 2, 1},
			{1, 32, 33, "done", "R", 2, 0},
			{1, 40, 41, "data", "C", 0, 0},
		}},
		// the buffer is full, the send returns after its receive and the close
		"blocked send": {1, []chanOp{
			{4, 7, 8, "done", "S", 1, 1},
			{3, 10, 13, "data", "R", 1, 0},
			{2, 11, 12, "data", "S", 1, 0},
			{2, 20, 50, "done", "S", 2, 0},
			{1, 30, 31, "done", "R", 1, 1},
			{1, 32, 33, "done", "R", 2, 0},
			{1, 40, 41, "data", "C", 0, 0},
		}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if n := countResults(t, flags.SendOnClosed, "P01", 4, test.size, test.ops); n != 0 {
				t.Errorf("expected no possible send on closed, got %d", n)
			}
		})
	}
}

// The close does not wait for the send on data. Two sends on done in different
// routines are not ordered, even if a value was passed directly.
func TestBufferedNoOrderBetweenSends(t *testing.T) {
	ops := []chanOp{
		{4, 9, 31, "done", "R", 1, 1},
		{3, 10, 13, "data", "R", 1, 0},
		{2, 11, 12, "data", "S", 1, 0},
		{2, 20, 21, "done", "S", 1, 0},
		{1, 22, 23, "done", "S", 2, 1},
		{1, 40, 41, "data", "C", 0, 0},
	}
	if n := countResults(t, flags.SendOnClosed, "P01", 4, 2, ops); n != 1 {
		t.Errorf("expected one possible send on closed, got %d", n)
	}
}

// Two routines receive from the same buffered channel without synchronization
func TestBufferedConcurrentRecv(t *testing.T) {
	for _, op := range []string{"R", "r"} { // r: in select
		t.Run(op, func(t *testing.T) {
			ops := []chanOp{
				{1, 10, 11, "done", "S", 1, 1},
				{1, 12, 13, "done", "S", 2, 2},
				{2, 20, 21, "done", op, 1, 1},
				{3, 22, 23, "done", op, 2, 0},
			}
			if n := countResults(t, flags.ConcurrentRecv, "A41", 3, 2, ops); n != 1 {
				t.Errorf("expected one concurrent receive, got %d", n)
			}
		})
	}
}
