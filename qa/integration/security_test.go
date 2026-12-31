package integration

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSEC001_SameOriginAccepted(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--sameorigin"}, "echo")

	headers := http.Header{}
	headers.Set("Origin", "http://127.0.0.1:"+itoa(s.Port))
	ws, _, err := s.TryConnect("/", headers)
	if err != nil {
		t.Fatalf("same-origin connection should succeed: %v", err)
	}
	defer ws.Close()
	ws.Send("hello")
	ws.ExpectMessage("hello")
}

func TestSEC002_SameOriginRejected(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--sameorigin"}, "echo")

	headers := http.Header{}
	headers.Set("Origin", "http://evil.com")
	_, resp, err := s.TryConnect("/", headers)
	if err == nil {
		t.Fatal("cross-origin connection should be rejected")
	}
	if resp != nil && resp.StatusCode != 403 {
		t.Logf("rejection status: %d (expected 403)", resp.StatusCode)
	}
}

func TestSEC003_OriginWhitelistAccepted(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--origin=trusted.com"}, "echo")

	headers := http.Header{}
	headers.Set("Origin", "http://trusted.com")
	ws, _, err := s.TryConnect("/", headers)
	if err != nil {
		t.Fatalf("whitelisted origin should be accepted: %v", err)
	}
	defer ws.Close()
	ws.Send("hello")
	ws.ExpectMessage("hello")
}

func TestSEC004_OriginWhitelistRejected(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--origin=trusted.com"}, "echo")

	headers := http.Header{}
	headers.Set("Origin", "http://untrusted.com")
	_, _, err := s.TryConnect("/", headers)
	if err == nil {
		t.Fatal("non-whitelisted origin should be rejected")
	}
}

func TestSEC005_OriginWhitelistWithPort(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--origin=trusted.com:3000"}, "echo")

	// Correct port should work
	headers := http.Header{}
	headers.Set("Origin", "http://trusted.com:3000")
	ws, _, err := s.TryConnect("/", headers)
	if err != nil {
		t.Fatalf("correct port origin should be accepted: %v", err)
	}
	ws.Close()

	// Wrong port should be rejected
	headers = http.Header{}
	headers.Set("Origin", "http://trusted.com:4000")
	_, _, err = s.TryConnect("/", headers)
	if err == nil {
		t.Error("wrong port origin should be rejected")
	}
}

func TestSEC006_MultipleOrigins(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--origin=a.com,b.com"}, "echo")

	for _, origin := range []string{"http://a.com", "http://b.com"} {
		headers := http.Header{}
		headers.Set("Origin", origin)
		ws, _, err := s.TryConnect("/", headers)
		if err != nil {
			t.Errorf("origin %s should be accepted: %v", origin, err)
			continue
		}
		ws.Close()
	}

	// Unlisted origin should be rejected
	headers := http.Header{}
	headers.Set("Origin", "http://c.com")
	_, _, err := s.TryConnect("/", headers)
	if err == nil {
		t.Error("unlisted origin should be rejected")
	}
}

func TestSEC007_NullOrigin(t *testing.T) {
	// Regression: v0.2.10 fixed null origin handling
	t.Parallel()
	s := startServerOpts(t, []string{"--sameorigin"}, "echo")

	headers := http.Header{}
	headers.Set("Origin", "null")
	_, _, err := s.TryConnect("/", headers)
	if err == nil {
		t.Error("null origin should be rejected with --sameorigin")
	}
}

func TestSEC008_NoOriginRestrictionDefault(t *testing.T) {
	t.Parallel()
	s := startServer(t, "echo")

	// Any origin should work when no restriction is set
	headers := http.Header{}
	headers.Set("Origin", "http://any-domain.com")
	ws, _, err := s.TryConnect("/", headers)
	if err != nil {
		t.Fatalf("should accept any origin by default: %v", err)
	}
	defer ws.Close()
	ws.Send("hello")
	ws.ExpectMessage("hello")
}

func TestSEC009_EnvironmentIsolation(t *testing.T) {
	t.Parallel()
	s := startServer(t, "env")
	ws := s.Connect("/")
	defer ws.Close()

	output := strings.Join(collectMessages(ws, 3*time.Second), "\n")

	// Standard CGI variables should be present
	if _, ok := findEnvValue(output, "SERVER_SOFTWARE"); !ok {
		t.Error("SERVER_SOFTWARE not found")
	}
	if _, ok := findEnvValue(output, "REMOTE_ADDR"); !ok {
		t.Error("REMOTE_ADDR not found")
	}

	// Parent shell variables should NOT be leaked
	sensitiveVars := []string{"HOME", "USER", "SHELL", "TERM", "LANG"}
	for _, v := range sensitiveVars {
		if _, ok := findEnvValue(output, v); ok {
			t.Errorf("parent variable %s leaked to child (env isolation failure)", v)
		}
	}
}

func TestSEC010_SSLConnection(t *testing.T) {
	t.Parallel()
	s := startServerSSL(t, nil, "echo")
	ws := s.ConnectTLS("/")
	defer ws.Close()
	ws.Send("encrypted")
	ws.ExpectMessage("encrypted")
}

func TestSEC011_CommandInjectionViaURL(t *testing.T) {
	t.Parallel()
	s := startServer(t, "env")

	// These should not execute any shell commands
	dangerousPaths := []string{
		"/;ls",
		"/$(whoami)",
		"/`id`",
		"/|cat",
	}
	// The backend is `testcmd env`, so every output line must be an
	// environment assignment. Any other shape means something else ran
	// (`ls` prints filenames, `whoami` a bare username, `id` "uid=...").
	// Checking line shape rather than substrings like "root" keeps the
	// test independent of the user account running it.
	envLine := regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_()]*=`)
	for _, path := range dangerousPaths {
		ws, _, err := s.TryConnect(path, nil)
		if err != nil {
			continue // rejected is fine
		}
		// If connected, just verify no command injection happened
		for _, line := range collectMessages(ws, 2*time.Second) {
			if line == "" {
				continue
			}
			if !envLine.MatchString(line) || strings.HasPrefix(line, "uid=") {
				t.Errorf("SECURITY: possible command injection via path %q: unexpected output line %q", path, line)
			}
		}
	}
}

func TestSEC012_CommandInjectionViaQueryString(t *testing.T) {
	t.Parallel()
	s := startServer(t, "env")

	ws := s.Connect("/?$(whoami)")
	defer ws.Close()

	output := strings.Join(collectMessages(ws, 2*time.Second), "\n")
	// QUERY_STRING should contain the raw text, not executed
	if v, ok := findEnvValue(output, "QUERY_STRING"); ok {
		if !strings.Contains(v, "$(whoami)") {
			t.Errorf("QUERY_STRING should contain raw text, got %q", v)
		}
	}
}

// TestSEC013_HttpoxyProxyHeaderStripped verifies that a client-supplied "Proxy"
// request header is NOT propagated to the child process as HTTP_PROXY
// (httpoxy, CVE-2016-5385). Otherwise an attacker could redirect the backend's
// outbound HTTP traffic through a proxy they control with a single request.
func TestSEC013_HttpoxyProxyHeaderStripped(t *testing.T) {
	t.Parallel()
	s := startServer(t, "env")

	headers := http.Header{}
	headers["Proxy"] = []string{"http://attacker.example:8080/"}
	// Control header: proves the header->env path is live, so a pass on the
	// assertion below can't be vacuous (e.g. if headers stopped flowing at all).
	headers["X-Custom-Test"] = []string{"custom-value"}

	ws, _, err := s.TryConnect("/", headers)
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	defer ws.Close()

	output := strings.Join(collectMessages(ws, 3*time.Second), "\n")

	if v, ok := findEnvValue(output, "HTTP_PROXY"); ok {
		t.Errorf("Proxy header leaked to child as HTTP_PROXY=%q (httpoxy / CVE-2016-5385)", v)
	}
	if v, ok := findEnvValue(output, "HTTP_X_CUSTOM_TEST"); !ok || v != "custom-value" {
		t.Fatalf("control header missing: HTTP_X_CUSTOM_TEST=%q (ok=%v); test cannot validate the Proxy assertion", v, ok)
	}
}

// TestSEC019_UnderscoreHeaderCannotSpoof: "X-Auth-User" and "X_Auth_User" are
// different headers that map to the same variable, HTTP_X_AUTH_USER. A proxy
// that overwrites the first passes the second through untouched, and map
// iteration order then decided which value the script saw. Header names
// containing an underscore must never reach the environment, over WebSocket
// or through --cgidir (where net/http/cgi builds the environment).
func TestSEC019_UnderscoreHeaderCannotSpoof(t *testing.T) {
	t.Parallel()

	// Which of the two won was random per request, so one attempt could pass
	// by luck. The odds of 20 doing so are about one in a million.
	const attempts = 20

	headers := http.Header{}
	headers.Set("X-Auth-User", "alice") // what the trusted proxy sets
	headers["X_Auth_User"] = []string{"mallory"}
	headers["x_auth_user"] = []string{"mallory"}
	// Nothing legitimate to collide with: dropped, not merely outranked.
	headers["X_Only_Underscore"] = []string{"mallory"}
	headers["X-Mixed_Name"] = []string{"mallory"}

	check := func(t *testing.T, output string) {
		t.Helper()
		if n := strings.Count(output, "HTTP_X_AUTH_USER="); n != 1 {
			t.Errorf("HTTP_X_AUTH_USER is set %d times, want once", n)
		}
		if v, _ := findEnvValue(output, "HTTP_X_AUTH_USER"); v != "alice" {
			t.Errorf("SECURITY: HTTP_X_AUTH_USER = %q, want %q", v, "alice")
		}
		if strings.Contains(output, "mallory") {
			t.Errorf("SECURITY: a header with an underscore in its name reached the environment:\n%s", output)
		}
	}

	t.Run("websocket", func(t *testing.T) {
		s := startServer(t, "env-prefix", "HTTP_X_")
		for i := 0; i < attempts && !t.Failed(); i++ {
			ws, _, err := s.TryConnect("/", headers)
			if err != nil {
				t.Fatalf("connect failed: %v", err)
			}
			check(t, strings.Join(collectMessages(ws, 3*time.Second), "\n"))
		}
	})

	t.Run("cgidir", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("CGI scripts here are /bin/sh")
		}
		cgiDir := t.TempDir()
		script := "#!/bin/sh\nprintf 'Content-Type: text/plain\\r\\n\\r\\n'\nenv | grep '^HTTP_X_'\n"
		if err := os.WriteFile(filepath.Join(cgiDir, "env.sh"), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
		s := startServerOpts(t, []string{"--cgidir=" + cgiDir}, "echo")
		for i := 0; i < attempts && !t.Failed(); i++ {
			req, err := http.NewRequest("GET", s.HTTPURL("/env.sh"), nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header = headers.Clone()
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			check(t, string(body))
		}
	})
}

// Helper
func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}

// TestSEC014_OriginPortMatching verifies the port semantics of --origin
// entries (issue #473). A portless entry used to match ANY port, so
// --origin=trusted.example accepted http://trusted.example:1337 — any service
// listening on any port of the trusted host could produce a matching origin.
// Portless entries now match only the scheme's default port; an explicit
// ":*" wildcard restores any-port matching.
func TestSEC014_OriginPortMatching(t *testing.T) {
	t.Parallel()

	// Portless entry: non-default port must be rejected.
	s := startServerOpts(t, []string{"--origin=trusted.com"}, "echo")
	headers := http.Header{}
	headers.Set("Origin", "http://trusted.com:1337")
	if _, _, err := s.TryConnect("/", headers); err == nil {
		t.Error("portless --origin entry must not match a non-default port")
	}

	// Explicit wildcard: any port must be accepted.
	s2 := startServerOpts(t, []string{"--origin=trusted.com:*"}, "echo")
	if _, _, err := s2.TryConnect("/", headers); err != nil {
		t.Errorf("--origin=trusted.com:* must accept any port: %v", err)
	}
}

// TestSEC025_OriginHostSpelling verifies that an --origin entry matches the
// host it names however that host is spelled: browsers send it in lower case,
// and an IPv6 host loses its brackets only when a port follows.
func TestSEC025_OriginHostSpelling(t *testing.T) {
	t.Parallel()
	tests := []struct{ allowed, origin string }{
		{"https://MyApp.example.com", "https://myapp.example.com"},
		{"MyApp.example.com:*", "https://myapp.example.com:8443"},
		{"[::1]:*", "http://[::1]:3000"},
	}
	for _, tt := range tests {
		s := startServerOpts(t, []string{"--origin=" + tt.allowed}, "echo")
		headers := http.Header{}
		headers.Set("Origin", tt.origin)
		if _, _, err := s.TryConnect("/", headers); err != nil {
			t.Errorf("--origin=%s must accept %s: %v", tt.allowed, tt.origin, err)
		}
	}
}

// TestSEC015_OriginPolicyWarning verifies the hard-to-miss startup warning:
// with no origin policy configured, websocketd must say so loudly, explain the
// options, and announce the future --sameorigin default (audit finding A2).
func TestSEC015_OriginPolicyWarning(t *testing.T) {
	t.Parallel()
	s := startServer(t, "echo") // no --sameorigin/--origin/--anyorigin
	out := s.Stderr()
	for _, want := range []string{
		"SECURITY WARNING",
		"--sameorigin",
		"--origin=",
		"--anyorigin",
		"future version of websocketd will default to --sameorigin",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("origin-policy warning missing %q in server stdout:\n%s", want, out)
		}
	}
}

// TestSEC016_OriginPolicyWarningSilenced verifies the warning appears only
// when no policy is configured: --sameorigin, --origin, and an explicit
// --anyorigin all silence it.
func TestSEC016_OriginPolicyWarningSilenced(t *testing.T) {
	t.Parallel()
	for _, flags := range [][]string{
		{"--sameorigin"},
		{"--origin=example.com"},
		{"--anyorigin"},
	} {
		s := startServerOpts(t, flags, "echo")
		if out := s.Stderr(); strings.Contains(out, "SECURITY WARNING") {
			t.Errorf("warning printed despite %v", flags)
		}
	}
}

// TestSEC017_AnyOriginKeepsPermissiveDefault verifies --anyorigin explicitly
// retains the accept-any-origin behavior it promises.
func TestSEC017_AnyOriginKeepsPermissiveDefault(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--anyorigin"}, "echo")
	headers := http.Header{}
	headers.Set("Origin", "http://evil.example")
	ws, _, err := s.TryConnect("/", headers)
	if err != nil {
		t.Fatalf("--anyorigin must accept any origin: %v", err)
	}
	defer ws.Close()
	ws.Send("hello")
	ws.ExpectMessage("hello")
}

// TestSEC018_AnyOriginConflictsWithPolicies verifies --anyorigin cannot be
// combined with --sameorigin or --origin: the flags say opposite things, and
// a silent precedence rule would hide operator confusion.
func TestSEC018_AnyOriginConflictsWithPolicies(t *testing.T) {
	t.Parallel()
	for _, flags := range []string{"--sameorigin", "--origin=example.com"} {
		_, stderr, code := runWebsocketd(t, append([]string{"--anyorigin"}, flags)...)
		if code == 0 {
			t.Errorf("--anyorigin combined with %s was accepted (exit 0)", flags)
		}
		if !strings.Contains(stderr, "anyorigin") {
			t.Errorf("expected an error naming the conflict with %s, got: %q", flags, stderr)
		}
	}
}

// TestSEC020_NoSuperfluousWriteHeaderOnRejectedUpgrade verifies that a
// rejected WebSocket upgrade doesn't make the net/http server log a
// "superfluous response.WriteHeader" error. gorilla's Upgrade has already
// written its 403 by the time the handler saw the error, so the handler's
// follow-up http.Error wrote the response twice (audit finding A10).
func TestSEC020_NoSuperfluousWriteHeaderOnRejectedUpgrade(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--sameorigin"}, "echo")

	headers := http.Header{}
	headers.Set("Origin", "http://evil.example")
	_, resp, err := s.TryConnect("/", headers)
	if err == nil {
		t.Fatal("cross-origin connection should be rejected")
	}
	if resp == nil || resp.StatusCode != 403 {
		t.Errorf("expected 403, got %v", resp)
	}

	// The double-write happens during the handler, i.e. before the response
	// reaches this point, but give the server's stderr copier a grace period
	// before asserting.
	time.Sleep(300 * time.Millisecond)
	if out := s.Stderr(); strings.Contains(out, "superfluous response.WriteHeader") {
		t.Errorf("net/http logged a superfluous WriteHeader on a rejected upgrade:\n%s", out)
	}
}

// upgradeAs attempts an upgrade whose Host and Origin both name host, which
// is what a browser sends from a page it loaded from host. Anything other
// than acceptance or a 403 fails the test.
func upgradeAs(t *testing.T, s *Server, host string) (accepted bool) {
	t.Helper()
	hostport := fmt.Sprintf("%s:%d", host, s.Port)
	headers := http.Header{}
	headers.Set("Host", hostport)
	headers.Set("Origin", "http://"+hostport)
	ws, resp, err := s.TryConnect("/", headers)
	if err == nil {
		ws.Close()
		return true
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("Host %s: expected 101 or 403, got resp=%v err=%v", hostport, resp, err)
	}
	return false
}

// TestSEC021_SameOriginRejectsDNSRebinding: a page on attacker.example whose
// DNS name is switched to 127.0.0.1 reaches a local server with Origin and
// Host both naming attacker.example. They agree, so comparing the two is not
// enough: a server reached over loopback must also be addressed as loopback.
func TestSEC021_SameOriginRejectsDNSRebinding(t *testing.T) {
	t.Parallel()

	allInterfaces := func(t *testing.T) *Server {
		port := freePort(t)
		s := startServerRawArgs(t, []string{"--port=" + itoa(port), "--sameorigin", testcmdBin, "echo"})
		s.Port = port
		if err := s.waitReady(port, 10*time.Second); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, tc := range []struct {
		name  string
		start func(t *testing.T) *Server
	}{
		{"loopback listener", func(t *testing.T) *Server { return startServerOpts(t, []string{"--sameorigin"}, "echo") }},
		{"all interfaces", allInterfaces}, // the default, and just as reachable
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.start(t)
			for _, host := range []string{
				"attacker.example",
				"localhost.attacker.example",
				"notlocalhost",
				"127.0.0.1.attacker.example",
				"192.168.1.10",
				"0.0.0.0",
				"[2001:db8::1]",
			} {
				if upgradeAs(t, s, host) {
					t.Errorf("SECURITY: --sameorigin accepted Host %q over loopback", host)
				}
			}
			for _, host := range []string{
				"localhost", "LOCALHOST", "localhost.", "app.localhost",
				"127.0.0.1", "127.1.2.3", "[::1]",
			} {
				if !upgradeAs(t, s, host) {
					t.Errorf("--sameorigin rejected loopback Host %q", host)
				}
			}
		})
	}
}

// TestSEC022_AllowHost: --allowhost lets a reverse proxy on the same machine
// forward the public Host, and vouches for exactly the names it lists.
func TestSEC022_AllowHost(t *testing.T) {
	t.Parallel()
	s := startServerOpts(t, []string{"--sameorigin", "--allowhost=example.com,192.168.1.10"}, "echo")

	for _, host := range []string{"example.com", "EXAMPLE.com", "example.com.", "192.168.1.10", "localhost"} {
		if !upgradeAs(t, s, host) {
			t.Errorf("Host %q should be accepted", host)
		}
	}
	for _, host := range []string{"attacker.example", "sub.example.com", "example.com.attacker.example"} {
		if upgradeAs(t, s, host) {
			t.Errorf("SECURITY: --allowhost=example.com,192.168.1.10 accepted Host %q", host)
		}
	}

	// It adds to the --sameorigin comparison and does not replace it.
	headers := http.Header{}
	headers.Set("Host", "example.com")
	headers.Set("Origin", "http://attacker.example")
	if _, _, err := s.TryConnect("/", headers); err == nil {
		t.Error("SECURITY: an allowed Host let a foreign Origin through")
	}
}

// TestSEC023_AllowHostNeedsSameOrigin: on its own the flag would do nothing,
// so it is refused rather than leaving the operator to believe otherwise.
func TestSEC023_AllowHostNeedsSameOrigin(t *testing.T) {
	t.Parallel()
	_, stderr, code := runWebsocketd(t, "--port="+itoa(freePort(t)), "--allowhost=example.com", testcmdBin, "echo")
	if code != 1 || !strings.Contains(stderr, "--allowhost") || !strings.Contains(stderr, "--sameorigin") {
		t.Errorf("expected exit code 1 and an explanation on stderr, got code %d, stderr %q", code, stderr)
	}
}

// TestSEC024_OriginEntryThatCannotMatch: ignoring such an entry would leave
// the operator with nothing but 403s to work from.
func TestSEC024_OriginEntryThatCannotMatch(t *testing.T) {
	t.Parallel()
	for _, entry := range []string{"https://example.com/", "*.example.com", "::1"} {
		_, stderr, code := runWebsocketd(t, "--port="+itoa(freePort(t)), "--origin=http://ok.example.com,"+entry, testcmdBin, "echo")
		if code != 1 || !strings.Contains(stderr, strconv.Quote(entry)) || !strings.Contains(stderr, "never match") {
			t.Errorf("--origin=...,%s: want exit code 1 and an explanation on stderr, got code %d, stderr %q", entry, code, stderr)
		}
	}
}
