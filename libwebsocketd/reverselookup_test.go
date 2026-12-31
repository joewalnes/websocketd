// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"net"
	"testing"
)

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
		t.Skipf("reverse DNS for 127.0.0.1 answers with the address itself, so a lookup " +
			"is indistinguishable from no lookup on this machine")
	}
	return names[0]
}

// TestGetRemoteInfoReverseLookup pins both halves: what REMOTE_HOST is set
// from with the lookup on, and what it is set from with the lookup off. The
// off case is what stops the on case passing vacuously — without it a
// GetRemoteInfo that always looked the address up would satisfy the test.
func TestGetRemoteInfoReverseLookup(t *testing.T) {
	want := loopbackReverseName(t)

	off, err := GetRemoteInfo("127.0.0.1:54321", false)
	if err != nil {
		t.Fatalf("unexpected error with lookup off: %v", err)
	}
	if off.Host != "127.0.0.1" {
		t.Errorf("lookup off: Host = %q, want the address itself %q", off.Host, "127.0.0.1")
	}

	on, err := GetRemoteInfo("127.0.0.1:54321", true)
	if err != nil {
		t.Fatalf("unexpected error with lookup on: %v", err)
	}
	if on.Host != want {
		t.Errorf("lookup on: Host = %q, want the reverse-DNS name %q", on.Host, want)
	}
	if on.Host == off.Host {
		t.Errorf("lookup on and off both produced Host = %q; the flag changed nothing", on.Host)
	}

	// Only Host moves. REMOTE_ADDR and REMOTE_PORT are built from Addr and
	// Port and must still be the literal peer address either way, or a
	// script that logs the client IP would start logging a name instead.
	for name, info := range map[string]*RemoteInfo{"lookup off": off, "lookup on": on} {
		if info.Addr != "127.0.0.1" || info.Port != "54321" {
			t.Errorf("%s: Addr=%q Port=%q, want 127.0.0.1/54321 regardless of the flag",
				name, info.Addr, info.Port)
		}
	}
}

// TestGetRemoteInfoReverseLookupFallsBackToAddress pins the failure path: a
// lookup that errors or comes back empty leaves REMOTE_HOST as the address
// rather than failing the connection. "not-an-ip" is rejected by the resolver
// without touching the network, so this stays fast and deterministic on a
// machine with no DNS at all.
func TestGetRemoteInfoReverseLookupFallsBackToAddress(t *testing.T) {
	info, err := GetRemoteInfo("not-an-ip:54321", true)
	if err != nil {
		t.Fatalf("a failed reverse lookup must not fail the connection, got: %v", err)
	}
	if info.Host != "not-an-ip" {
		t.Errorf("Host = %q, want the unresolvable address itself %q", info.Host, "not-an-ip")
	}
}

// TestGetRemoteInfoReverseLookupUnixPeer pins that the flag does not disturb
// the Unix-socket placeholder: there is no address to resolve, and the
// placeholder must survive rather than becoming an error or an empty string.
func TestGetRemoteInfoReverseLookupUnixPeer(t *testing.T) {
	for _, remote := range []string{"@", ""} {
		info, err := GetRemoteInfo(remote, true)
		if err != nil {
			t.Fatalf("remote %q with lookup on: unexpected error: %v", remote, err)
		}
		if info.Addr != "unix-socket" || info.Host != "unix-socket" {
			t.Errorf("remote %q with lookup on: Addr=%q Host=%q, want the unix-socket placeholder",
				remote, info.Addr, info.Host)
		}
	}
}
