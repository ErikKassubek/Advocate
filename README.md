# AdvocateGo

![Arechitecture](./doc/img/architecture/architecture_new.png)

## What is AdvocateGo

AdvocateGo is an analysis tool for concurrent Go programs.
It tries to detects concurrency bugs and gives diagnostic insight.

AdvocateGo tries to detect the following situations:

- A11: "Actual Send on Closed Channel",
- A12: "Actual Close on Closed Channel",
- A13: "Actual Close on Nil Channel",
- A14: "Actual Negative Wait Group",
- A15: "Actual Unlock of Not Locked Mutex",

- A21: "Actual Local Non-Cyclic Blocking Bug",
- A22: "Actual Local Deadlock of one type",
- A23: "Actual Local Deadlock of multiple types (mixed)"

- A31: "Actual Global Non-Cyclic Blocking Bug",
- A32: "Actual Global Deadlock of one type",
- A33: "Actual Global Deadlock of multiple types (mixed)"

- A41: "Actual concurrent receive on multiple channels"

- P01: "Possible Send on Closed Channel",
- P02: "Possible Negative WaitGroup cCounter",
- P03: "Possible unlock of not locked mutex",
- P04: "Possible Cyclic Deadlock with Mutex",
- P05: "Possible Cyclic Deadlock with Mutex and Channel", 

- L..: "Leak" (Blocked but not necessarily finally blocked routine),

Additionally it is able to record and deterministically replay
executions of concurrent GO programs.

## Modes

Advocate provides 4 different modes:

- record: record the execution of a program or test into a trace
- replay: given a trace file, execute a program in such a way, that it follows the trace
- analysis: record a program and analyze the recorded trace to detect potential concurrency bugs. If a potential bug is found, rewrite the trace in such a way that the bug is triggered and replay this trace to confirm that the bug is possible.
- fuzzing: Apply different fuzzing approaches to increase the reach of the analysis.

## Usage

For an explanation on how to use advocate, see [here](./doc/usage.md).

> [!IMPORTANT]
> advocate is implemented for go version 1.27.
> Make sure, that the program does not choose another version/toolchain and is compatible with go 1.27.
> The output `package advocate is not in std` or similar indicates a problem with the used version.
> It can help to shorten the go version number in the go.mod file of the analyzed program from go 1.27.x to go 1.27.

## Documentation

A detailed description of how advocate works can be found in the [doc](doc) folder.
