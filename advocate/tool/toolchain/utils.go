// Copyright (c) 2024 Erik Kassubek
//
// File: headerUnitTests.go
// Brief: Functions to add and remove the ADVOCATE header into file containing
//    unit tests
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package toolchain

import (
	"advocate/utils/paths"
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const buildFlagsDefault = "-gcflags=all=-N -l"

// extractTraceNumber extracts the numeric part from a trace directory name
//
// Parameter:
//   - trace string: path to the rewritten trace folder
//
// Returns:
//   - string: trace number
//   - string: bug string of the rewritten trace
func extractTraceNumber(trace string) (string, string) {
	traceNumber := ""
	bugString := ""

	// read trace number
	parts := strings.Split(trace, paths.NameRewrittenConsts+"_")
	if len(parts) > 1 {
		traceNumber = parts[1]
	}

	// read bug string
	rewrittenInfoPath := filepath.Join(trace, paths.NameRewrittenInfo)
	file, err := os.Open(rewrittenInfoPath)
	if err != nil {
		return traceNumber, bugString
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if scanner.Scan() {
		line := scanner.Text()
		elems := strings.Split(line, "#")
		if len(elems) > 1 {
			bugString = elems[1]
		}
	}

	return traceNumber, bugString
}

// For a given run, check if it was terminated by a timeout
//
// Parameter:
//   - output (string): path to the advocateOutput.log file
//
// Returns:
//   - true if an timeout occurred, false otherwise
func checkForTimeout(output string) bool {
	outFile, err := os.Open(output)
	if err != nil {
		return false
	}
	defer outFile.Close()

	content, err := io.ReadAll(outFile)
	if err != nil {
		return false
	}

	if strings.Contains(string(content), "panic: test timed out after") {
		return true
	}

	return false
}
