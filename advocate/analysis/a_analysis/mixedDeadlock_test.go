// Copyright (c) 2026 Erik Kassubek
//
// File: mixedDeadlock_test.go
// Brief: Tests for the mixed deadlock analysis on small traces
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

// mdTrace builds a trace. Each operation is executed after the previous one.
// The line of an operation is used to identify it in the result.
type mdTrace struct {
	t    *testing.T
	tr   trace.Trace
	time int
	lock int
	ch   int
	oID  int
}

func newMDTrace(t *testing.T, bufferSize int) *mdTrace {
	nextID += 2
	b := &mdTrace{t: t, tr: trace.NewTrace(), lock: nextID, ch: nextID + 1}
	for rout := 1; rout <= 3; rout++ {
		b.tr.AddRoutine(rout)
	}
	b.check(b.tr.AddTraceElementAlloc(1, b.tick(), strconv.Itoa(b.lock), "M", "0", "main.go#1"))
	b.check(b.tr.AddTraceElementAlloc(1, b.tick(), strconv.Itoa(b.ch), "C", strconv.Itoa(bufferSize), "main.go#2"))
	b.check(b.tr.AddTraceElementFork(1, b.tick(), "2", "main.go#3"))
	b.check(b.tr.AddTraceElementFork(1, b.tick(), "3", "main.go#4"))
	return b
}

func (b *mdTrace) check(err error) {
	b.t.Helper()
	if err != nil {
		b.t.Fatal(err)
	}
}

func (b *mdTrace) tick() string {
	b.time += 2
	return strconv.Itoa(b.time)
}

// mutex adds a mutex operation, op: L, U, R, N, T, Y
func (b *mdTrace) mutex(rout int, op string, suc bool, line int) {
	b.t.Helper()
	s := "t"
	if !suc {
		s = "f"
	}
	b.check(b.tr.AddTraceElementMutex(rout, b.tick(), b.tick(), strconv.Itoa(b.lock), op, s, fmt.Sprintf("main.go#%d", line), ""))
}

func (b *mdTrace) channel(rout int, op string, closed bool, oID, qCount, line int) {
	b.t.Helper()
	cl := "f"
	if closed {
		cl = "t"
	}
	b.check(b.tr.AddTraceElementChannel(rout, b.tick(), b.tick(), strconv.Itoa(b.ch), op, cl,
		strconv.Itoa(oID), strconv.Itoa(qCount), fmt.Sprintf("main.go#%d", line), ""))
}

// comm adds a send and its receive
func (b *mdTrace) comm(send, lineSend, recv, lineRecv int) {
	b.t.Helper()
	b.oID++
	b.channel(send, "S", false, b.oID, 1, lineSend)
	b.channel(recv, "R", false, b.oID, 0, lineRecv)
}

// run the mixed deadlock analysis and return the found mixed deadlocks
func (b *mdTrace) run() []string {
	b.t.Helper()
	dir := b.t.TempDir()
	machine := filepath.Join(dir, "machine.log")

	timer.Init(dir)
	for key := range flags.AnalysisCasesMap {
		flags.AnalysisCasesMap[key] = false
	}
	flags.AnalysisCasesMap[flags.MixedDeadlock] = true

	a_base.Clear(true)
	results.InitResults(filepath.Join(dir, "readable.log"), machine)
	b.tr.Sort()
	a_base.SetMainTrace(&b.tr)

	RunHBAnalysis(false)

	_, err := results.CreateResultFiles(true)
	b.check(err)
	content, err := os.ReadFile(machine)
	b.check(err)

	res := make([]string, 0)
	for _, line := range strings.Split(string(content), "\n") {
		if strings.HasPrefix(line, "P05") {
			res = append(res, line)
		}
	}
	return res
}

func (b *mdTrace) expectNone() {
	b.t.Helper()
	if res := b.run(); len(res) != 0 {
		b.t.Errorf("expected no mixed deadlock, got %v", res)
	}
}

// expect exactly one mixed deadlock with the given routines and lines in the
// order holder channel, holder lock, waiter channel, waiter lock
func (b *mdTrace) expect(elems ...[2]int) {
	b.t.Helper()
	res := b.run()
	if len(res) != 1 {
		b.t.Fatalf("expected one mixed deadlock, got %d: %v", len(res), res)
	}

	cycle := strings.Split(strings.Split(res[0], ",")[3], ";")
	if len(cycle) != len(elems) {
		b.t.Fatalf("expected %d elements, got %v", len(elems), cycle)
	}
	for i, e := range cycle {
		f := strings.Split(e, "#")
		got := f[1] + ":" + f[len(f)-1]
		if want := fmt.Sprintf("%d:%d", elems[i][0], elems[i][1]); got != want {
			b.t.Errorf("element %d: expected routine:line %s, got %s", i, want, got)
		}
	}
}

// The receiver holds the lock, the sender needs it before it can send. The
// buffer does not help, because it is empty.
func TestMixedDeadlockRecvHoldsLock(t *testing.T) {
	for _, size := range []int{0, 1, 10} {
		t.Run(fmt.Sprintf("buffer%d", size), func(t *testing.T) {
			b := newMDTrace(t, size)
			b.mutex(2, "L", true, 10)
			b.mutex(2, "U", true, 11)
			b.mutex(3, "L", true, 20)
			b.comm(2, 12, 3, 21)
			b.mutex(3, "U", true, 22)
			b.expect([2]int{3, 21}, [2]int{3, 20}, [2]int{2, 12}, [2]int{2, 10})
		})
	}
}

// Routine 2 sends while holding the lock. For each message, routine 3 receives
// it and then uses the lock. Routine 3 can only get stuck after it has received
// at least one message. The buffer can therefore only be full, if there are at
// least two more messages than places.
func TestMixedDeadlockSendHoldsLockBuffered(t *testing.T) {
	const messages = 4

	for size := 1; size <= messages; size++ {
		t.Run(fmt.Sprintf("buffer%d", size), func(t *testing.T) {
			b := newMDTrace(t, size)
			for i := 0; i < messages; i++ {
				b.mutex(2, "L", true, 10)
				b.comm(2, 11, 3, 20)
				b.mutex(2, "U", true, 12)
				b.mutex(3, "L", true, 21)
				b.mutex(3, "U", true, 22)
			}

			if size+2 <= messages {
				b.expect([2]int{2, 11}, [2]int{2, 10}, [2]int{3, 20}, [2]int{3, 21})
			} else { // e.g. prog04: place for all messages
				b.expectNone()
			}
		})
	}
}

func TestMixedDeadlockUnbufferedSendHoldsLock(t *testing.T) {
	b := newMDTrace(t, 0)
	b.mutex(3, "L", true, 20)
	b.mutex(3, "U", true, 21)
	b.mutex(2, "L", true, 10)
	b.comm(2, 11, 3, 22)
	b.mutex(2, "U", true, 12)
	b.expect([2]int{2, 11}, [2]int{2, 10}, [2]int{3, 22}, [2]int{3, 20})
}

// same as prog12: the lock is released by another routine before the send
func TestMixedDeadlockUnlockInOtherRoutine(t *testing.T) {
	for _, op := range [][2]string{{"L", "U"}, {"R", "N"}} {
		t.Run(op[0], func(t *testing.T) {
			b := newMDTrace(t, 0)
			b.mutex(3, "L", true, 20)
			b.mutex(3, "U", true, 21)
			b.mutex(2, op[0], true, 10)
			b.mutex(1, op[1], true, 30)
			b.comm(2, 11, 3, 22)
			b.expectNone()
		})
	}
}

func TestMixedDeadlockFailedTryLock(t *testing.T) {
	b := newMDTrace(t, 0)
	b.mutex(3, "L", true, 20)
	b.mutex(2, "T", false, 10)
	b.mutex(3, "U", true, 21)
	b.comm(2, 11, 3, 22)
	b.expectNone()
}

// A close does not block, the routine can therefore always release the lock
func TestMixedDeadlockCloseHoldsLock(t *testing.T) {
	b := newMDTrace(t, 0)
	b.mutex(3, "L", true, 20)
	b.mutex(3, "U", true, 21)
	b.mutex(2, "L", true, 10)
	b.channel(2, "C", false, 0, 0, 11)
	b.mutex(2, "U", true, 12)
	b.channel(3, "R", true, 0, 0, 22)
	b.expectNone()
}

func TestMixedDeadlockRecvWaitsForClose(t *testing.T) {
	b := newMDTrace(t, 0)
	b.mutex(2, "L", true, 10)
	b.mutex(2, "U", true, 11)
	b.mutex(3, "L", true, 20)
	b.channel(2, "C", false, 0, 0, 12)
	b.channel(3, "R", true, 0, 0, 21)
	b.mutex(3, "U", true, 22)
	b.expect([2]int{3, 21}, [2]int{3, 20}, [2]int{2, 12}, [2]int{2, 10})
}

func TestBufferSizeIsStored(t *testing.T) {
	b := newMDTrace(t, 7)
	b.channel(1, "S", false, 1, 1, 10)
	if size := b.tr.GetRoutine(1).Last().(*trace.ElementChannel).QSize(); size != 7 {
		t.Errorf("expected buffer size 7, got %d", size)
	}
}

// The message is already in the buffer before the receiver acquires the lock
func TestMixedDeadlockRecvHoldsLockSendBefore(t *testing.T) {
	b := newMDTrace(t, 1)
	b.mutex(2, "L", true, 10)
	b.mutex(2, "U", true, 11)
	b.channel(2, "S", false, 1, 1, 12)
	b.mutex(3, "L", true, 20)
	b.channel(3, "R", false, 1, 0, 21)
	b.mutex(3, "U", true, 22)
	b.expect([2]int{3, 21}, [2]int{3, 20}, [2]int{2, 12}, [2]int{2, 10})
}

// All messages are sent before routine 3 starts to receive. Only the first
// critical sections are therefore concurrent in the trace. The buffer cannot be
// full for these sends, but for a later send of the same routine.
func TestMixedDeadlockLaterSendBlocks(t *testing.T) {
	const messages = 6

	for size := 1; size <= messages; size++ {
		t.Run(fmt.Sprintf("buffer%d", size), func(t *testing.T) {
			b := newMDTrace(t, size)
			for i := 1; i <= messages; i++ {
				b.mutex(2, "L", true, 10)
				b.channel(2, "S", false, i, 1, 11)
				b.mutex(2, "U", true, 12)
			}
			for i := 1; i <= messages; i++ {
				b.channel(3, "R", false, i, 0, 20)
				b.mutex(3, "L", true, 21)
				b.mutex(3, "U", true, 22)
			}

			// routine 3 has taken one message before it gets stuck
			if size+2 <= messages {
				b.expect([2]int{2, 11}, [2]int{2, 10}, [2]int{3, 20}, [2]int{3, 21})
			} else {
				b.expectNone()
			}
		})
	}
}
