// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build windows

package integration

// See procsignal_unix_test.go. TestPROC013 skips on Windows before either of
// these is reached; they exist so the package builds.

func killPID(int) {}

func processAlive(int) bool { return false }
