// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !windows

package integration

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// --closems lengthens the waits between the steps of the teardown ladder: stdin
// close, SIGINT, SIGTERM, SIGKILL. The two tests are a pair. One asserts that
// the ladder takes longer with the flag, the other that a child which exits at
// the first step pays nothing. Either alone would pass for a wrong server: one
// that always sleeps, or one that ignores the flag.
//
// Windows has no SIGINT or SIGTERM step to lengthen.

// closeMsUnderTest is added to each of the first three waits, which total 850ms
// without it. Three times this value is therefore a lower bound for the run
// with the flag, and lies more than five times above the run without it. A busy
// machine only makes the measurements longer, so only that margin can be used up.
const closeMsUnderTest = 1500

func closeMsLine() time.Duration { return closeMsUnderTest * 3 * time.Millisecond }

// TestCloseMsExtendsTeardownLadder drives a child that ignores SIGINT and
// SIGTERM and never exits on stdin close, so the ladder has to walk all the
// way to SIGKILL, and compares how long that takes with and without
// --closems.
func TestCloseMsExtendsTeardownLadder(t *testing.T) {
	t.Parallel()

	base, baseLog := runTeardownLadder(t, 0)
	extended, extLog := runTeardownLadder(t, closeMsUnderTest)

	// Control: without the flag the ladder must still be a ladder. A server
	// that killed the child immediately would make the comparison below pass
	// for the wrong reason, so pin the floor the fixed rungs impose.
	if base < 800*time.Millisecond {
		t.Errorf("without --closems a child that ignores SIGINT and SIGTERM died after %v; "+
			"the fixed waits alone (100+250+500ms) mean it cannot die before ~850ms, "+
			"so websocketd is not walking the ladder at all", base)
	}
	// Control: the two runs have to be distinguishable for the lower bound
	// below to mean anything. If the unflagged run is already over the line,
	// the machine is too loaded for this measurement to say anything.
	if base >= closeMsLine() {
		t.Errorf("without --closems the ladder took %v, already at or past the %v line "+
			"the flagged run is asserted to cross; the two runs are indistinguishable here",
			base, closeMsLine())
	}
	if extended < closeMsLine() {
		t.Errorf("--closems=%d: ladder finished in %v, but each of the first three waits "+
			"must gain %dms, so it cannot finish before %v (unflagged run took %v)",
			closeMsUnderTest, extended, closeMsUnderTest, closeMsLine(), base)
	}

	// Timing says the teardown took longer; the log says it took longer for
	// the documented reason. Both runs must escalate through every rung in
	// order and finish at SIGKILL — a server that simply slept longer before
	// its first signal would satisfy the numbers above but not this.
	for _, run := range []struct {
		name string
		log  string
	}{{"without --closems", baseLog}, {"with --closems", extLog}} {
		assertLadderOrder(t, run.name, run.log)
	}
}

// assertLadderOrder checks one session's log shows the full escalation:
// SIGINT delivered, then SIGTERM, then the process collected after SIGKILL.
// The two GOT-SIGNAL lines come from the child's own stderr, which websocketd
// relays into its log, so they are evidence the signal was really delivered
// rather than merely that websocketd claims to have sent one.
func assertLadderOrder(t *testing.T, name, log string) {
	t.Helper()
	sigint := strings.Index(log, "GOT-SIGNAL=SIGINT")
	sigterm := strings.Index(log, "GOT-SIGNAL=SIGTERM")
	if sigint < 0 {
		t.Errorf("%s: child never reported receiving SIGINT; log:\n%s", name, log)
	}
	if sigterm < 0 {
		t.Errorf("%s: child never reported receiving SIGTERM; log:\n%s", name, log)
	}
	if sigint >= 0 && sigterm >= 0 && sigint > sigterm {
		t.Errorf("%s: SIGTERM was reported before SIGINT; the ladder escalated out of order", name)
	}
	if !strings.Contains(log, "terminated after SIGKILL") {
		t.Errorf("%s: log does not say the process was collected after SIGKILL, so the "+
			"ladder did not reach its last rung; log:\n%s", name, log)
	}
}

// runTeardownLadder starts a server whose child refuses every rung but
// SIGKILL, closes the connection, and reports how long the child took to die
// and what the server logged about it.
func runTeardownLadder(t *testing.T, closems int) (time.Duration, string) {
	t.Helper()

	// "Process N terminated after ..." is logged at debug level. The last
	// --loglevel wins, so this overrides the harness's own.
	flags := []string{"--loglevel=debug"}
	if closems > 0 {
		flags = append(flags, "--closems="+strconv.Itoa(closems))
	}
	s := startServerOpts(t, flags, "ignore-signals")

	ws := s.Connect("/")
	pid := recvChildPID(t, ws)
	// Never leak the child if an assertion below fails first.
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })

	start := time.Now()
	ws.Close()
	elapsed := waitProcessGone(t, pid, start, 60*time.Second)

	// The "terminated after ..." line is written once cmd.Wait returns, which
	// races with our own observation that the pid is gone, so poll for it
	// rather than reading the log once.
	waitForLog(t, s, "terminated after", 10*time.Second)
	return elapsed, s.Stdout()
}

// TestCloseMsDoesNotDelayAChildThatExitsAtTheFirstRung is the case that must
// not trigger. --closems lengthens the *wait* before websocketd escalates, so
// a child collected at the first rung never costs any of it. Without this,
// a --closems suite would pass for a server that slept unconditionally on
// every teardown.
func TestCloseMsDoesNotDelayAChildThatExitsAtTheFirstRung(t *testing.T) {
	t.Parallel()

	// 5s is far larger than the ~850ms whole ladder, so an unconditional
	// sleep of even one rung's worth would be unmistakable.
	const closems = 5000
	s := startServerOpts(t, []string{"--loglevel=debug", "--closems=" + strconv.Itoa(closems)}, "pid-echo")

	ws := s.Connect("/")
	pid := recvChildPID(t, ws)
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })

	start := time.Now()
	ws.Close()
	elapsed := waitProcessGone(t, pid, start, 60*time.Second)

	if elapsed >= closems*time.Millisecond {
		t.Errorf("--closems=%d delayed a child that exits on stdin close by %v; the flag "+
			"extends the wait before escalating, so a child collected at the first rung "+
			"must not pay it", closems, elapsed)
	}

	waitForLog(t, s, "terminated after", 10*time.Second)
	log := s.Stdout()
	if !strings.Contains(log, "terminated after stdin was closed") {
		t.Errorf("expected the child to be collected at the stdin-close rung; log:\n%s", log)
	}
	for _, rung := range []string{"terminated after SIGINT", "terminated after SIGTERM", "terminated after SIGKILL"} {
		if strings.Contains(log, rung) {
			t.Errorf("child was collected at a later rung (%q) than stdin close; log:\n%s", rung, log)
		}
	}
}

// recvChildPID reads the pid the child printed as its first line.
func recvChildPID(t *testing.T, ws *WSClient) int {
	t.Helper()
	line := strings.TrimSpace(ws.Recv())
	pid, err := strconv.Atoi(line)
	if err != nil {
		t.Fatalf("child did not print its pid first, got %q: %v", line, err)
	}
	return pid
}

// waitProcessGone polls until pid no longer exists and returns how long that
// took, measured from since. Signal 0 succeeds while the process exists or is
// an unreaped zombie; websocketd's own Wait reaps the child, so the pid frees
// up promptly once it dies.
func waitProcessGone(t *testing.T, pid int, since time.Time, timeout time.Duration) time.Duration {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		proc, err := os.FindProcess(pid)
		if err == nil {
			if err := proc.Signal(syscall.Signal(0)); err != nil {
				return time.Since(since)
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("child %d was still alive %v after the session closed", pid, timeout)
	return 0
}

// waitForLog polls the server's captured stdout until want appears, so an
// assertion about a log line written during teardown does not race the
// observation that teardown finished.
func waitForLog(t *testing.T, s *Server, want string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if strings.Contains(s.Stdout(), want) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("server log never contained %q within %v; log:\n%s", want, timeout, s.Stdout())
}
