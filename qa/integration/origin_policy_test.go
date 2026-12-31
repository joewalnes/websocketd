// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package integration

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// expectRefused fails the test unless the server answers the upgrade with status.
func expectRefused(t *testing.T, s *Server, headers http.Header, status int) {
	t.Helper()
	ws, resp, err := s.TryConnect("/", headers)
	if err == nil {
		ws.Close()
		t.Fatalf("upgrade with %v accepted", headers)
	}
	if resp == nil || resp.StatusCode != status {
		t.Fatalf("upgrade with %v: expected %d, got %v (%v)", headers, status, resp, err)
	}
}

// eventually waits for the server's own output copier to deliver what a
// finished request has already written.
func eventually(t *testing.T, get func() string, want string) string {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !strings.Contains(get(), want) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	return get()
}

func TestOriginPolicyFlags(t *testing.T) {
	t.Parallel()
	const other, trusted = "http://other.example", "http://trusted.example"
	const missing = "" // no Origin header at all
	for _, tt := range []struct {
		name   string
		flags  []string
		origin string
		ok     bool
	}{
		{"default same", nil, "SELF", true},
		{"default cross", nil, other, false},
		{"default missing", nil, missing, false},
		{"default null", nil, "null", false},
		{"explicit same", []string{"--sameorigin"}, "SELF", true},
		{"explicit missing", []string{"--sameorigin"}, missing, false},
		{"false cross", []string{"--sameorigin=false"}, other, true},
		{"false null", []string{"--sameorigin=false"}, "null", true},
		{"false missing", []string{"--sameorigin=false"}, missing, true},
		{"list replaces default", []string{"--origin=" + other}, other, true},
		{"list does not add to default", []string{"--origin=" + other}, "SELF", false},
		{"list missing", []string{"--origin=" + other}, missing, false},
		{"list null", []string{"--origin=" + other}, "null", false},
		{"list repeated, first", []string{"--origin=" + other, "--origin=" + trusted}, other, true},
		{"list repeated, last", []string{"--origin=" + other, "--origin=" + trusted}, trusted, true},
		{"list and commas", []string{"--origin=http://a.example," + other, "--origin=" + trusted}, other, true},
		{"false keeps list", []string{"--sameorigin=false", "--origin=" + trusted}, other, false},
		{"false after list", []string{"--origin=" + trusted, "--sameorigin=false"}, other, false},
		{"both must pass", []string{"--sameorigin", "--origin=" + other}, other, false},
		{"both must pass, reversed", []string{"--origin=" + other, "--sameorigin"}, other, false},
		{"missing allowed", []string{"--allowmissingorigin"}, missing, true},
		{"missing allowed, same", []string{"--allowmissingorigin"}, "SELF", true},
		{"missing allowed, cross", []string{"--allowmissingorigin"}, other, false},
		{"missing allowed, null", []string{"--allowmissingorigin"}, "null", false},
		{"missing allowed with list", []string{"--allowmissingorigin", "--origin=" + trusted}, missing, true},
		{"missing allowed with list, cross", []string{"--allowmissingorigin", "--origin=" + trusted}, other, false},
		{"url is the page origin", []string{"--url=https://app.example"}, "https://app.example", true},
		{"url takes ws schemes", []string{"--url=wss://app.example/socket"}, "https://app.example", true},
		{"url replaces the request host", []string{"--url=https://app.example"}, "SELF", false},
		{"url is not http", []string{"--url=https://app.example"}, "http://app.example", false},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := startServerOpts(t, tt.flags, "echo")
			headers := http.Header{}
			switch tt.origin {
			case missing:
			case "SELF":
				headers.Set("Origin", s.Origin())
			default:
				headers.Set("Origin", tt.origin)
			}
			if !tt.ok {
				expectRefused(t, s, headers, http.StatusForbidden)
				return
			}
			ws, _, err := s.TryConnect("/", headers)
			if err != nil {
				t.Fatalf("upgrade refused: %v\n%s", err, s.Stderr())
			}
			defer ws.Close()
			ws.Send("policy round trip")
			ws.ExpectMessage("policy round trip")
		})
	}
}

func TestOriginRejectionDoesNotLaunchCommand(t *testing.T) {
	t.Parallel()
	marker := filepath.Join(t.TempDir(), "launched")
	s := startServer(t, "mark-echo", marker)
	expectRefused(t, s, http.Header{"Origin": {"http://other.example"}}, http.StatusForbidden)
	expectRefused(t, s, http.Header{"Host": {"other.example"}, "Origin": {"http://other.example"}}, http.StatusForbidden)
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("rejected request launched the command: %v", err)
	}
	// Positive control: the same command does create the marker when accepted.
	ws := s.Connect("/")
	ws.Send("accepted")
	ws.ExpectMessage("accepted")
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("accepted command did not create the marker: %v", err)
	}
}

func TestOriginInvalidHeaders(t *testing.T) {
	t.Parallel()
	s := startServer(t, "echo")
	same := s.Origin()
	for _, values := range [][]string{
		{""}, {same, same}, {"", same}, {same + "/path"}, {same + "/"}, {same + "?query"},
		{same + ", " + same}, {"file:"}, {"garbage"}, {"http://user@127.0.0.1:" + itoa(s.Port)}, {"http://127.0.0.1:*"},
	} {
		expectRefused(t, s, http.Header{"Origin": values}, http.StatusBadRequest)
	}
}

// TestOriginSchemeOnTLSListener: the port alone does not tell http and https
// apart when both name it explicitly.
func TestOriginSchemeOnTLSListener(t *testing.T) {
	t.Parallel()
	s := startServerSSL(t, nil, "echo")
	expectRefused(t, s, http.Header{"Origin": {"http://127.0.0.1:" + itoa(s.Port)}}, http.StatusForbidden)
	ws := s.Connect("/")
	ws.Send("TLS same-origin")
	ws.ExpectMessage("TLS same-origin")
}

// TestHostCheckCoversEveryHandler: a page whose DNS name was switched to this
// server is same-origin with it as far as its browser can tell, so a name the
// server does not know must be refused before anything is served.
func TestHostCheckCoversEveryHandler(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("secret page"), 0600); err != nil {
		t.Fatal(err)
	}
	get := func(t *testing.T, port int, host string) (int, string) {
		t.Helper()
		status, _, location := rawRedirect(t, port, "GET / HTTP/1.1", host)
		return status, location
	}
	for name, flags := range map[string][]string{
		"static":           {"--staticdir=" + dir},
		"cgi":              {"--cgidir=" + dir},
		"devconsole":       {"--devconsole"},
		"404":              nil,
		"sameorigin=false": {"--sameorigin=false", "--staticdir=" + dir},
	} {
		flags := flags
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := startServerOpts(t, append(flags, "--allowedhost=known.example"), "echo")
			for _, host := range []string{"attacker.example", "sub.known.example", "localhost.attacker.example"} {
				if status, _ := get(t, s.Port, host); status != http.StatusForbidden {
					t.Errorf("Host %s: got %d, want 403", host, status)
				}
			}
			for _, host := range []string{"localhost:" + itoa(s.Port), "192.168.1.10", "[2001:db8::1]:80", "known.example"} {
				if status, _ := get(t, s.Port, host); status == http.StatusForbidden || status == http.StatusBadRequest {
					t.Errorf("Host %s: got %d, want it accepted", host, status)
				}
			}
		})
	}
	t.Run("redirect", func(t *testing.T) {
		t.Parallel()
		_, redirPort, _ := startRedirectServer(t)
		if status, location := get(t, redirPort, "attacker.example"); status != http.StatusForbidden || location != "" {
			t.Errorf("got %d to %q, want 403", status, location)
		}
	})
}

func TestAllowedHostFlag(t *testing.T) {
	t.Parallel()
	t.Run("adds to the defaults", func(t *testing.T) {
		t.Parallel()
		s := startServerOpts(t, []string{"--allowedhost=a.example,b.example", "--allowedhost=C.example"}, "echo")
		for _, host := range []string{"a.example", "b.example", "c.example", "c.example.", "localhost", "127.0.0.1", "192.168.1.10"} {
			if !upgradeAs(t, s, host) {
				t.Errorf("Host %q should be accepted", host)
			}
		}
		for _, host := range []string{"attacker.example", "sub.a.example", "a.example.attacker.example"} {
			if upgradeAs(t, s, host) {
				t.Errorf("SECURITY: accepted Host %q", host)
			}
		}
		// It adds to the origin check and does not replace it.
		expectRefused(t, s, http.Header{"Host": {"a.example"}, "Origin": {"http://attacker.example"}}, http.StatusForbidden)
	})
	t.Run("star accepts any name and warns", func(t *testing.T) {
		t.Parallel()
		s := startServerOpts(t, []string{"--allowedhost=*"}, "echo")
		if !upgradeAs(t, s, "any.example") {
			t.Error("--allowedhost=* refused a name")
		}
		if out := s.Stdout(); !strings.Contains(out, "ERROR") || !strings.Contains(out, "--allowedhost=*") {
			t.Errorf("no startup warning about --allowedhost=*:\n%s", out)
		}
	})
	t.Run("url adds its host", func(t *testing.T) {
		t.Parallel()
		s := startServerOpts(t, []string{"--url=https://app.example"}, "echo")
		ws, _, err := s.TryConnect("/", http.Header{"Host": {"app.example"}, "Origin": {"https://app.example"}})
		if err != nil {
			t.Fatalf("the public URL was refused: %v", err)
		}
		ws.Close()
		// The page is right, the name it was reached by is not.
		expectRefused(t, s, http.Header{"Host": {"other.example"}, "Origin": {"https://app.example"}}, http.StatusForbidden)
	})
}

func TestOriginFlagsRefusedAtStartup(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ flag, want string }{
		{"--origin=", "--origin"},
		{"--origin=null", "--staticdir"},
		{"--origin=http://a.example,", "--origin"},
		{"--allowedhost=", "--allowedhost"},
		{"--allowedhost=example.com:8080", "--allowedhost"},
		{"--allowedhost=https://example.com", "--allowedhost"},
		{"--allowedhost=*.example.com", "--allowedhost"},
		{"--url=", "--url"},
		{"--url=example.com", "--url"},
		{"--url=ftp://example.com", "--url"},
		{"--url=https://example.com?x=1", "--url"},
		{"--url=https://", "--url"},
	} {
		stdout, stderr, code := runWebsocketd(t, "--port="+itoa(freePort(t)), tt.flag, testcmdBin, "echo")
		if code != 1 || !strings.Contains(stderr, tt.want) {
			t.Errorf("%s: want exit code 1 and an explanation on stderr, got code %d, stdout %q, stderr %q", tt.flag, code, stdout, stderr)
		}
	}
}

// TestRefusalGuidance: the person running websocketd is told what happened and
// which flag to add, once, on stderr. The log keeps one line for every refusal.
func TestRefusalGuidance(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		flags   []string
		headers http.Header
		want    []string
		not     []string
	}{
		{
			name: "cross origin", headers: http.Header{"Origin": {"http://localhost:3000"}},
			want: []string{"http://localhost:3000", "SELF", "0.4.1", "--origin=http://localhost:3000", "--sameorigin=false"},
		},
		{
			name: "explicit policy", flags: []string{"--sameorigin"}, headers: http.Header{"Origin": {"http://localhost:3000"}},
			want: []string{"replace --sameorigin", "--origin=http://localhost:3000"}, not: []string{"0.4.1", "--sameorigin=false"},
		},
		{
			name: "missing", headers: http.Header{},
			want: []string{"no Origin", "--allowmissingorigin"},
		},
		{
			name: "null", headers: http.Header{"Origin": {"null"}},
			want: []string{"--staticdir"}, not: []string{"--origin=null"},
		},
		{
			name: "proxy with TLS", headers: http.Header{"Host": {"app.example"}, "Origin": {"https://app.example"}},
			want: []string{"--url=https://app.example"}, not: []string{"--origin=", "--allowedhost="},
		},
		{
			name: "host and origin together", headers: http.Header{"Host": {"api.example"}, "Origin": {"https://app.example"}},
			want: []string{"--allowedhost=api.example --origin=https://app.example"}, not: []string{"--sameorigin=false"},
		},
		{
			name: "list", flags: []string{"--origin=http://trusted.example"}, headers: http.Header{"Origin": {"http://other.example"}},
			want: []string{"--origin=http://other.example"}, not: []string{"0.4.1"},
		},
		{
			name: "portless entry", flags: []string{"--origin=trusted.example"}, headers: http.Header{"Origin": {"http://trusted.example:3000"}},
			want: []string{"--origin=http://trusted.example:3000", "trusted.example:*"},
		},
		{
			name: "malformed", headers: http.Header{"Origin": {"http://x.example/$(reboot)"}},
			want: []string{"not valid"}, not: []string{"--"},
		},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := startServerOpts(t, tt.flags, "echo")
			if got := s.Stderr(); got != "" {
				t.Errorf("stderr before any refusal: %q", got)
			}
			const times = 3
			for i := 0; i < times; i++ {
				if ws, _, err := s.TryConnect("/", tt.headers); err == nil {
					ws.Close()
					t.Fatal("accepted")
				}
			}
			eventually(t, s.Stdout, "REFUSED")
			time.Sleep(100 * time.Millisecond)
			stderr, stdout := s.Stderr(), s.Stdout()
			for _, want := range tt.want {
				want = strings.ReplaceAll(want, "SELF", s.Origin())
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr lacks %q:\n%s", want, stderr)
				}
			}
			for _, not := range tt.not {
				if strings.Contains(stderr, not) {
					t.Errorf("stderr should not mention %q:\n%s", not, stderr)
				}
			}
			if n := strings.Count(stderr, "refused"); n != 1 {
				t.Errorf("explained %d times, want once:\n%s", n, stderr)
			}
			if n := strings.Count(stdout, "REFUSED"); n != times {
				t.Errorf("logged %d refusals, want %d:\n%s", n, times, stdout)
			}
			if strings.Contains(stdout, "Unable to Upgrade") {
				t.Errorf("a refusal was logged twice:\n%s", stdout)
			}
		})
	}
}

// TestRefusalGuidanceIsBounded: a client that varies what it sends must not be
// able to fill the console, or websocketd's memory.
func TestRefusalGuidanceIsBounded(t *testing.T) {
	t.Parallel()
	s := startServer(t, "echo")
	for i := 0; i < 40; i++ {
		expectRefused(t, s, http.Header{"Origin": {fmt.Sprintf("http://h%d.example", i)}}, http.StatusForbidden)
	}
	eventually(t, s.Stdout, "h39.example")
	time.Sleep(100 * time.Millisecond)
	if n := strings.Count(s.Stderr(), "--origin="); n == 0 || n > 10 {
		t.Errorf("40 different refusals were explained %d times on stderr", n)
	}
}

func TestRefusalRespectsLogNone(t *testing.T) {
	t.Parallel()
	port := freePort(t)
	marker := filepath.Join(t.TempDir(), "quiet-command")
	s := startServerRawArgs(t, []string{"--port=" + itoa(port), "--address=127.0.0.1", "--loglevel=none", testcmdBin, "mark-echo", marker})
	s.Port = port
	// The access log that normally proves readiness is silent, so use a round
	// trip, and a marker that only this server's command can create.
	deadline := time.Now().Add(5 * time.Second)
	for {
		ws, _, err := s.TryConnect("/", nil)
		if err == nil {
			ws.Send("control")
			ws.ExpectMessage("control")
			ws.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("control did not reach our child: %v", err)
	}
	expectRefused(t, s, http.Header{"Origin": {"http://other.example"}}, http.StatusForbidden)
	s.cmd.Process.Kill()
	<-s.exited
	if s.Stdout() != "" || s.Stderr() != "" {
		t.Fatalf("loglevel=none emitted output: stdout=%q stderr=%q", s.Stdout(), s.Stderr())
	}
}

// TestStartupStatesPolicy: the log says who may connect, and the address it
// prints is one the server accepts.
func TestStartupStatesPolicy(t *testing.T) {
	t.Parallel()
	start := func(t *testing.T, flags ...string) string {
		t.Helper()
		port := freePort(t)
		args := append([]string{"--port=" + strconv.Itoa(port)}, flags...)
		s := startServerRawArgs(t, append(args, testcmdBin, "echo"))
		s.Port = port
		if err := s.waitReady(port, 10*time.Second); err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(s.Stdout(), ":"+strconv.Itoa(port), ":PORT")
	}
	for _, tt := range []struct {
		name  string
		flags []string
		want  []string
	}{
		{"default", nil, []string{"ws://localhost:PORT/", "same-origin (default)"}},
		{"missing", []string{"--allowmissingorigin"}, []string{"Clients without Origin      : accepted"}},
		{"list", []string{"--origin=https://a.example", "--origin=b.example:*"}, []string{"https://a.example, b.example:*"}},
		{"unrestricted", []string{"--sameorigin=false"}, []string{"any website (--sameorigin=false)"}},
		{"url", []string{"--url=https://app.example/socket"}, []string{"wss://app.example/socket", "https://app.example only, same-origin (default)"}},
		{"hosts", []string{"--allowedhost=a.example"}, []string{"localhost, IP addresses, a.example"}},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out := start(t, tt.flags...)
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("startup log lacks %q:\n%s", want, out)
				}
			}
		})
	}
}
