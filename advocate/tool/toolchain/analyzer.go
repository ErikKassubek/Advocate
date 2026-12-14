// Copyright (c) 2025 Erik Kassubek
//
// File: analyzer.go
// Brief: Starting point for the analyzer and replay
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package toolchain

import (
	"advocate/analysis/a_analysis"
	"advocate/analysis/a_base"
	"advocate/experiments"
	"advocate/experiments/indexing"
	"advocate/fuzzing/f_base"
	"advocate/fuzzing/f_constraints"
	"advocate/fuzzing/modes/f_active"
	"advocate/utils/control"
	"advocate/utils/flags"
	"advocate/utils/io"
	"advocate/utils/log"
	"advocate/utils/paths"
	"advocate/utils/results/buginfo"
	"advocate/utils/results/results"
	"advocate/utils/timer"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// runAnalyzer is the starting point to the analyzer.
// This function will read the trace at a stored path, analyze it and,
// if needed, rewrite the trace.
//
// Parameter:
//   - pathTrace string: path to the trace to be analyzed
//   - outReadable string: path to the readable result file
//   - outMachine string: path to the machine result file
//   - fifo bool: assume, that the channels work as a fifo queue
//   - newTrace string: path to where the rewritten trace should be created, set to "" to disable rewrite
//   - fuzzingRun int: number of fuzzing run (0 for recording, then always add 1)
//   - testFile string: name of the analzed test file
//   - testName string: name of the analzed test, "main" if main
//   - replay bool: true if called on relpay
//
// Returns:
//   - int: number of rewritten traces
//   - error
func runAnalyzer(pathTrace string,
	outReadable string, outMachine string,
	newTrace string, fuzzingRun int, testFile, testName string, replay bool) (int, error) {

	log.Info("Run Analyzer")

	if pathTrace == "" {
		return 0, fmt.Errorf("Please provide a path to the trace files. Set with -trace [folder]")
	}

	// run the analysis and, if requested, create a reordered trace file
	// based on the analysis results

	if !replay {
		results.InitResults(outReadable, outMachine)
	}

	_, numberOfRoutines, numberElems, err := io.CreateTraceFromFiles(pathTrace, true)

	if err != nil && fuzzingRun <= 0 {
		if strings.HasSuffix(err.Error(), "no such file or directory") {
			if testFile != "" {
				return 0, fmt.Errorf("Test run failed and no trace was recorded for: %s -> %s", testFile, testName)
			} else {
				return 0, fmt.Errorf("Program run failed and no trace was recorded. See advocateOutput.log for more info.")
			}
		}
		return 0, err
	}

	if numberElems == 0 {
		log.Errorf("Trace at %s does not contain any elements", pathTrace)
	}

	log.Infof("Read trace with %d elements in %d routines", numberElems, numberOfRoutines)

	if flags.Mode == flags.ModeExperiments && flags.Experiment == experiments.IndexingEx {
		indexing.BuildExecutionIndexing()
		indexing.CheckForEq()
		return 0, nil
	}

	if canceledGui {
		return 0, fmt.Errorf("Canceled...")
	}

	a_analysis.RunAnalysis(fuzzingRun >= 0)

	if control.WasCanceled() {
		// analysis.LogSizes()
		if control.WasCanceledRAM() {
			a_base.Clear(false)
			return 0, fmt.Errorf("Analysis was canceled due to insufficient RAM")
		}
		a_base.Clear(false)
		return 0, fmt.Errorf("Analysis was canceled due to unexpected panic")
	}
	log.Info("Analysis finished")

	if canceledGui {
		return 0, fmt.Errorf("Canceled...")
	}

	numberOfResults, err := results.CreateResultFiles(true)
	if err != nil {
		log.Error("Error in printing summary: ", err.Error())
	}

	if flags.OnlyAPanicAndLeak {
		return 0, nil
	}

	if flags.NoRewrite {
		log.Info("Skip rewrite")
		return 0, nil
	}

	if canceledGui {
		return 0, fmt.Errorf("Canceled...")
	}

	numberRewrittenTrace := 0
	failedRewrites := 0
	notNeededRewrites := 0

	if err != nil {
		log.Error("Failed to create result files: ", err)
		return 0, nil
	}

	rewrittenBugs := make(map[buginfo.ResultType][]string) // bug type -> paths string

	file := filepath.Base(pathTrace)
	rewriteNr := "0"
	spl := strings.Split(file, "_")
	if len(spl) > 1 {
		rewriteNr = spl[len(spl)-1]
	}

	if newTrace != "" {
		if numberOfResults != 0 {
			log.Info("Start rewrite")
		}

		for resultIndex := 0; resultIndex < numberOfResults; resultIndex++ {
			f_base.NumberWrittenRewrites++
			needed, err := rewriteTrace(outMachine,
				newTrace+"_"+strconv.Itoa(f_base.NumberWrittenRewrites)+paths.Seperator, resultIndex, &rewrittenBugs)

			if !needed {
				notNeededRewrites++
				fmt.Printf("Bugreport info: %s_%d,fail\n", rewriteNr, resultIndex+1)
			} else if err != nil {
				failedRewrites++
				fmt.Printf("Bugreport info: %s_%d,fail\n", rewriteNr, resultIndex+1)
			} else { // needed && err == nil
				numberRewrittenTrace++
				fmt.Printf("Bugreport info: %s_%d,suc\n", rewriteNr, resultIndex+1)
			}

			if control.WasCanceled() {
				failedRewrites += max(0, numberOfResults-resultIndex-1)
				break
			}
		}
		if control.WasCanceledRAM() {
			log.Error("Rewrite Canceled: Not enough RAM")
		} else {
			log.Info("Finished Rewrite")
		}
		log.Info("Number Results: ", numberOfResults)
		log.Info("Successfully rewrites: ", numberRewrittenTrace)
		log.Info("No need/not possible to rewrite: ", notNeededRewrites)
		if failedRewrites > 0 {
			log.Info("Failed rewrites: ", failedRewrites)
		} else {
			log.Info("Failed rewrites: ", failedRewrites)
		}
	}

	return numberRewrittenTrace, nil
}

// Rewrite the trace file based on given analysis results
//
// Parameter:
//   - outMachine string: The path to the analysis result file
//   - newTrace string: The path where the new traces folder will be created
//   - resultIndex int: The index of the result to use for the reordered trace file
//   - rewrittenTrace *map[buginfo.ResultType][]string: set of bugs that have been already rewritten
//
// Returns:
//   - bool: true, if a rewrite was necessary, false if not (e.g. actual bug, warning)
//   - error: An error if the trace file could not be created
func rewriteTrace(outMachine string, newTrace string, resultIndex int,
	rewrittenTrace *map[buginfo.ResultType][]string) (bool, error) {
	timer.Start(timer.Rewrite)
	defer timer.Stop(timer.Rewrite)

	actual, bug, err := io.ReadAnalysisResults(outMachine, resultIndex)
	if err != nil {
		return false, err
	}

	if actual {
		return false, nil
	}

	// the same bug was found and confirmed by replay in an earlier run,
	// either in fuzzing or in another test
	// It is therefore not needed to rewrite it again
	if !flags.NoSkipRewrite && results.WasAlreadyConfirmed(bug.GetBugString()) {
		return false, nil
	}

	if canceledGui {
		return false, fmt.Errorf("Canceled...")
	}

	constr, code, err := f_active.RewriteTrace(bug, *rewrittenTrace)

	if err != nil {
		return constr != nil, err
	}

	if canceledGui {
		return constr != nil, fmt.Errorf("Canceled...")
	}

	closure := f_constraints.CalcuateClosure(constr)

	err = f_base.WriteConstraint(newTrace, &a_base.MainTrace, constr, closure)
	if err != nil {
		return constr != nil, err
	}

	if canceledGui {
		return constr != nil, fmt.Errorf("Canceled...")
	}

	err = io.WriteRewriteInfoFile(newTrace, bug, code, resultIndex)
	if err != nil {
		return constr != nil, err
	}

	return constr != nil, nil
}
