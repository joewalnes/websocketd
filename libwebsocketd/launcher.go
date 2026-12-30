// Copyright 2013 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"io"
	"os"
	"os/exec"
)

type LaunchedProcess struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr io.ReadCloser
}

func launchCmd(commandName string, commandArgs []string, env []string) (*LaunchedProcess, error) {
	cmd := exec.Command(commandName, commandArgs...)
	cmd.Env = env
	// Own process group, so session teardown can signal the whole tree
	// (see proc_unix.go / proc_windows.go).
	cmd.SysProcAttr = newChildSysProcAttr()

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	// Not cmd.StderrPipe: cmd.Wait closes that one as soon as the process has
	// exited, along with any output still waiting in it, and the last thing a
	// failing program writes is usually the reason why. ProcessEndpoint closes
	// this one, once it has been read.
	stderr, stderrWriter, err := os.Pipe()
	if err != nil {
		stdout.Close()
		return nil, err
	}
	defer stderrWriter.Close() // the child has its own copy once started
	cmd.Stderr = stderrWriter

	stdin, err := cmd.StdinPipe()
	if err != nil {
		stdout.Close()
		stderr.Close()
		return nil, err
	}

	if err = cmd.Start(); err != nil {
		stdin.Close()
		stdout.Close()
		stderr.Close()
		return nil, err
	}

	return &LaunchedProcess{cmd, stdin, stdout, stderr}, nil
}
