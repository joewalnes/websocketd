// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package integration

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// --reverselookup is documented as "Set REMOTE_HOST from a reverse DNS lookup
// of the client address instead of the address itself". These tests pin where
// that is true (the WebSocket child's environment) and where it is not (a CGI
// script's).

// loopbackReverseName returns the name reverse DNS gives 127.0.0.1 on this
// machine, or skips the test if there is none. It is never written down here:
// it differs between machines, and could be a real host name.
func loopbackReverseName(t *testing.T) string {
	t.Helper()
	names, err := net.LookupAddr("127.0.0.1")
	if err != nil || len(names) == 0 {
		t.Skipf("reverse DNS for 127.0.0.1 is unavailable here (names=%v, err=%v), so "+
			"--reverselookup has nothing observable to do", names, err)
	}
	if names[0] == "127.0.0.1" {
		t.Skip("reverse DNS for 127.0.0.1 answers with the address itself, so a lookup " +
			"is indistinguishable from no lookup on this machine")
	}
	return names[0]
}

// TestReverseLookupSetsRemoteHostForWebSocketChild runs the same child twice,
// once with the flag and once without, and compares the environment it was
// given. The without-flag run is what stops the with-flag run passing for a
// server that always resolves; the REMOTE_ADDR check is what stops it passing
// for a server that resolved the wrong field.
func TestReverseLookupSetsRemoteHostForWebSocketChild(t *testing.T) {
	t.Parallel()
	want := loopbackReverseName(t)

	off := websocketChildEnv(t, nil)
	on := websocketChildEnv(t, []string{"--reverselookup"})

	offHost, ok := findEnvValue(off, "REMOTE_HOST")
	if !ok {
		t.Fatalf("REMOTE_HOST missing from the child environment without the flag:\n%s", off)
	}
	if offHost != "127.0.0.1" {
		t.Errorf("without --reverselookup REMOTE_HOST = %q, want the client address %q",
			offHost, "127.0.0.1")
	}

	onHost, ok := findEnvValue(on, "REMOTE_HOST")
	if !ok {
		t.Fatalf("REMOTE_HOST missing from the child environment with the flag:\n%s", on)
	}
	if onHost != want {
		t.Errorf("with --reverselookup REMOTE_HOST = %q, want the reverse-DNS name for "+
			"127.0.0.1, which is %q on this machine", onHost, want)
	}
	if onHost == offHost {
		t.Errorf("REMOTE_HOST was %q both with and without --reverselookup; the flag "+
			"changed nothing", onHost)
	}

	// REMOTE_ADDR is the literal peer address either way. A script that logs
	// the client IP must not silently start logging a name because the flag
	// was turned on somewhere else in the command line.
	for _, run := range []struct{ name, env string }{{"without", off}, {"with", on}} {
		addr, ok := findEnvValue(run.env, "REMOTE_ADDR")
		if !ok || addr != "127.0.0.1" {
			t.Errorf("%s --reverselookup: REMOTE_ADDR = %q (present=%v), want 127.0.0.1",
				run.name, addr, ok)
		}
	}
}

// websocketChildEnv returns the environment websocketd handed its WebSocket
// child, given extra flags.
func websocketChildEnv(t *testing.T, flags []string) string {
	t.Helper()
	s := startServerOpts(t, flags, "env")
	ws := s.Connect("/")
	defer ws.Close()
	return strings.Join(collectMessages(ws, 5*time.Second), "\n")
}

// TestReverseLookupDoesNotReachCGIEnvironment pins a limit of the flag. --reverselookup is wired into GetRemoteInfo,
// which builds the environment for the *WebSocket* child only; the CGI
// handler's environment comes from net/http/cgi, which sets REMOTE_HOST to
// the client IP and never consults websocketd's config. So a CGI script sees
// the address whatever the flag says.
//
// The environment variables reference documents this. If the flag is ever made
// to reach CGI scripts, update that page together with this test.
func TestReverseLookupDoesNotReachCGIEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the CGI fixture is a /bin/sh script")
	}
	t.Parallel()
	// Not used in an assertion — it establishes that a reverse lookup would
	// produce something distinguishable here, so "REMOTE_HOST is the address"
	// below is evidence about the CGI path and not about the resolver.
	_ = loopbackReverseName(t)

	dir := t.TempDir()
	writeEnvDumpCGIScript(t, filepath.Join(dir, "env.sh"))
	s := startServerRaw(t, []string{"--reverselookup", "--cgidir=" + dir}, testcmdBin, "echo")

	resp, body := s.HTTPGet("/env.sh")
	assertNotSource(t, "/env.sh", resp.StatusCode, body)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /env.sh = %d, want 200; the CGI script did not run, so nothing "+
			"below is an observation about the CGI environment:\n%s", resp.StatusCode, body)
	}

	addr, ok := findEnvValue(body, "REMOTE_ADDR")
	if !ok || addr != "127.0.0.1" {
		t.Fatalf("REMOTE_ADDR = %q (present=%v), want 127.0.0.1; the CGI environment is "+
			"not the one this test means to inspect:\n%s", addr, ok, body)
	}
	host, ok := findEnvValue(body, "REMOTE_HOST")
	if !ok {
		t.Fatalf("REMOTE_HOST missing from the CGI environment:\n%s", body)
	}
	if host != "127.0.0.1" {
		t.Errorf("CGI REMOTE_HOST = %q with --reverselookup, but this test records that "+
			"the flag does not reach the CGI environment (net/http/cgi sets REMOTE_HOST "+
			"to the client IP). If the flag now reaches CGI, update this test and the "+
			"environment variables reference", host)
	}
}

// writeEnvDumpCGIScript writes a CGI script that prints its whole
// environment. Its source carries cgiSourceMarker and its output does not, so
// assertNotSource can tell "executed" from "disclosed" the same way the rest
// of this package's CGI fixtures do.
func writeEnvDumpCGIScript(t *testing.T, path string) {
	t.Helper()
	script := "#!/bin/sh\n# " + cgiSourceMarker + "\n" +
		"printf 'Content-Type: text/plain\\r\\n\\r\\n'\n" +
		"env\n"
	if err := os.WriteFile(path, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
}
