// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !windows

package integration

import (
	"os"
	"syscall"
)

// killPID and processAlive exist only so process_test.go compiles on Windows.
// syscall.Kill and syscall.SIGKILL are Unix-only, and referencing them
// directly failed the Windows build of the whole package — which cost the
// other twelve tests in that file, not just the one that needs signals.
// TestPROC013 skips on Windows at runtime, so the stubs are never called.

func killPID(pid int) { _ = syscall.Kill(pid, syscall.SIGKILL) }

// processAlive reports whether the process still exists. Signal(0) succeeds
// while it does, including while it is an unreaped zombie.
func processAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return proc.Signal(syscall.Signal(0)) == nil
}
