// Copyright (c) 2024 Erik Kassubek, Mario Occhinegro
//
// File: runCommand.go
// Brief: Functions to run commands
//
// Author: Erik Kassubek, Mario Occhinegro
//
// License: BSD-3-Clause

package command

import (
	"advocate/utils/control"
	"advocate/utils/flags"
	"advocate/utils/log"
	"advocate/utils/paths"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const (
	NoTimeout = -1
)

var count = 0

// RunCommand runs a command line (shell) commands
//
// Parameter:
//   - osOut *os.File: file/output to write to not being what os.Stdout points to
//   - osErr *os.File: file/output to write to not being what os.Stdout points to
//   - timeout int: timeout in seconds, -1 for no timeout
//   - name string: main command
//   - args ...string: command line parameters
//
// Returns:
//   - error
func RunCommand(osOut, osErr *os.File, timeout int, name string, args ...string) error {
	var ctx context.Context
	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	} else {
		ctx, cancel = context.WithCancel(context.Background())
	}
	id := control.AddRunningCom(cancel)
	defer control.RemoveRunningCom(id)

	cmd := exec.CommandContext(ctx, name, args...)

	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	log.Commandf("cd %s", dir)
	log.Command(cmd.String())

	if flags.Output {
		if osOut != nil {
			cmd.Stdout = SafeMultiWriter{
				Writers: []io.Writer{os.Stdout, osOut},
			}
		} else {
			cmd.Stdout = os.Stdout
		}

		if osErr != nil {
			cmd.Stderr = SafeMultiWriter{
				Writers: []io.Writer{os.Stderr, osErr},
			}
		} else {
			cmd.Stderr = os.Stderr
		}
	} else {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}

	count++

	return cmd.Run()
}

type SafeMultiWriter struct {
	Writers []io.Writer
}

func (m SafeMultiWriter) Write(p []byte) (int, error) {
	for _, w := range m.Writers {
		if w == nil {
			continue
		}

		_, err := w.Write(p)
		if err != nil {
			log.Printf("Output writer error: %v", err)
		}
	}

	return len(p), nil
}

func RunGoModTidy() {
	log.Info("Run go mod tidy")

	if err := os.Chdir(paths.ProgDir); err != nil {
		log.Errorf("Failed to change directory: %v", err)
		return
	}

	err := os.Setenv("GOROOT", paths.GoPatch)
	if err == nil {
		defer os.Unsetenv("GOROOT")
	}
	err = RunCommand(nil, nil, NoTimeout, paths.Go, "mod", "tidy")
	if err != nil {
		log.Error("Failed to run go mod tidy: ", err.Error())
	}
}

// func runCommandWithOutput(name, outputFile string, args ...string) (string, error) {
// 	cmd := exec.Command(name, args...)
// 	cmd.Stdout = os.Stdout
// 	cmd.Stderr = os.Stderr
// 	output, err := cmd.CombinedOutput()
// 	if err != nil {
// 		return "", err
// 	}

// 	// Write output to the specified file
// 	return string(output), os.WriteFile(outputFile, output, 0644)
// }

// // runCommandWithTee runs a command and writes output to a file
// func runCommandWithTee(name, outputFile string, args ...string) error {
// 	cmd := exec.Command(name, args...)
// 	outfile, err := os.Create(outputFile)
// 	if err != nil {
// 		return err
// 	}
// 	defer outfile.Close()
// 	cmd.Stdout = outfile
// 	cmd.Stderr = outfile
// 	return cmd.Run()
// }
