// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package browser

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// The result becomes "echoed" only after a real child process echoes a frame.
func originProbeHTML(target string) string {
	return fmt.Sprintf(`<!doctype html><script>
window.result = 'pending';
const ws = new WebSocket(%s);
ws.onopen = () => ws.send('browser-origin-probe');
ws.onmessage = e => { window.result = e.data === 'browser-origin-probe' ? 'echoed' : 'wrong'; ws.close(); };
ws.onerror = () => window.result = 'rejected';
</script>`, target)
}

func assertBrowserOriginResult(t *testing.T, pageURL, expected string) {
	t.Helper()
	assertBrowserResult(t, newBrowserContext(t), pageURL, expected)
}

func assertBrowserResult(t *testing.T, ctx context.Context, pageURL, expected string) {
	t.Helper()
	var result string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(pageURL),
		chromedp.Poll(`window.result && window.result !== 'pending'`, nil, chromedp.WithPollingTimeout(10*time.Second)),
		chromedp.Evaluate(`window.result`, &result),
	); err != nil {
		t.Fatal(err)
	}
	if result != expected {
		t.Fatalf("browser result=%q, want %q", result, expected)
	}
}

func TestBrowserSameOriginStaticPage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(originProbeHTML(`'ws://' + location.host + '/'`)), 0600); err != nil {
		t.Fatal(err)
	}
	s := startBrowserServer(t, "--staticdir="+dir)
	assertBrowserOriginResult(t, s.URL(), "echoed")
}

func TestBrowserCrossPortOrigin(t *testing.T) {
	// A separate HTTP server supplies the frontend's actual browser origin.
	for _, allow := range []bool{false, true} {
		t.Run(fmt.Sprintf("allowlisted=%v", allow), func(t *testing.T) {
			var html atomic.Value
			html.Store("")
			page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, html.Load().(string)) }))
			defer page.Close()
			var flags []string
			if allow {
				flags = append(flags, "--origin="+page.URL)
			}
			s := startBrowserServer(t, flags...)
			html.Store(originProbeHTML(fmt.Sprintf("%q", strings.Replace(s.URL(), "http://", "ws://", 1))))
			want := "rejected"
			if allow {
				want = "echoed"
			}
			assertBrowserOriginResult(t, page.URL, want)
		})
	}
}

func TestBrowserOriginThroughHostRewritingProxy(t *testing.T) {
	for _, allow := range []bool{false, true} {
		t.Run(fmt.Sprintf("url=%v", allow), func(t *testing.T) {
			front := httptest.NewUnstartedServer(nil)
			defer front.Close()
			origin := "http://" + front.Listener.Addr().String()
			var flags []string
			if allow {
				flags = []string{"--url=" + origin}
			}
			s := startBrowserServer(t, flags...)
			backend, err := url.Parse(s.URL())
			if err != nil {
				t.Fatal(err)
			}
			proxy := httputil.NewSingleHostReverseProxy(backend)
			direct := proxy.Director
			proxy.Director = func(r *http.Request) { direct(r); r.Host = backend.Host }
			front.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/" {
					fmt.Fprint(w, originProbeHTML(`'ws://' + location.host + '/ws'`))
					return
				}
				proxy.ServeHTTP(w, r)
			})
			front.Start()
			want := "rejected"
			if allow {
				want = "echoed"
			}
			assertBrowserOriginResult(t, front.URL, want)
		})
	}
}

// TestBrowserOpaqueOrigins: a page opened as a file, and one in a sandboxed
// frame of any website, send the same Origin. That is why null cannot be
// allowed on its own.
func TestBrowserOpaqueOrigins(t *testing.T) {
	for _, tt := range []struct {
		name  string
		flags []string
		want  string
	}{
		{"default", nil, "rejected"},
		{"unrestricted", []string{"--sameorigin=false"}, "echoed"},
	} {
		t.Run(tt.name+"/file", func(t *testing.T) {
			s := startBrowserServer(t, tt.flags...)
			file := filepath.Join(t.TempDir(), "probe.html")
			page := originProbeHTML(fmt.Sprintf("%q", strings.Replace(s.URL(), "http://", "ws://", 1)))
			if err := os.WriteFile(file, []byte(page), 0600); err != nil {
				t.Fatal(err)
			}
			assertBrowserOriginResult(t, (&url.URL{Scheme: "file", Path: file}).String(), tt.want)
			assertNullOrigin(t, s)
		})
		t.Run(tt.name+"/sandboxed frame", func(t *testing.T) {
			s := startBrowserServer(t, tt.flags...)
			child := `<script>Object.defineProperty(window, 'result', {set(value) {parent.postMessage(value, '*')}});</script>` +
				originProbeHTML(fmt.Sprintf("%q", strings.Replace(s.URL(), "http://", "ws://", 1)))
			parent := fmt.Sprintf(`<script>window.result='pending'; addEventListener('message', e => window.result=e.data);</script><iframe sandbox="allow-scripts" srcdoc="%s"></iframe>`, html.EscapeString(child))
			page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, parent) }))
			defer page.Close()
			assertBrowserOriginResult(t, page.URL, tt.want)
			assertNullOrigin(t, s)
		})
	}
}

func assertNullOrigin(t *testing.T, s *devConsole) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if out := s.stdout.String(); strings.Contains(out, "page origin is null") || strings.Contains(out, "origin:'null'") {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("the browser did not send a null origin:\n%s", s.stdout.String())
}

// TestBrowserDNSRebinding: Chrome is told that a public name points at this
// machine, which is what an attacker's DNS server does. The page and the
// WebSocket then have the same origin, so only the name gives it away.
func TestBrowserDNSRebinding(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(originProbeHTML(`'ws://' + location.host + '/'`)), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name  string
		flags []string
		want  string
	}{
		{"unknown name", nil, ""},
		{"allowed name", []string{"--allowedhost=rebound.example"}, "echoed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := startBrowserServer(t, append(tt.flags, "--staticdir="+dir)...)
			ctx := newBrowserContext(t, chromedp.Flag("host-resolver-rules", "MAP rebound.example 127.0.0.1"))
			page := fmt.Sprintf("http://rebound.example:%d/", s.Port)
			if tt.want != "" {
				assertBrowserResult(t, ctx, page, tt.want)
				return
			}
			var body string
			if err := chromedp.Run(ctx, chromedp.Navigate(page), chromedp.Evaluate(`document.body.innerText`, &body)); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(body, "403 Forbidden") {
				t.Fatalf("SECURITY: the page was served under a rebound name: %q", body)
			}
		})
	}
}

// TestBrowserConsoleExplainsRefusal: a browser cannot tell the page why, so the
// console has to say where to look.
func TestBrowserConsoleExplainsRefusal(t *testing.T) {
	target := startBrowserServer(t)
	dc := startDevConsole(t)
	ctx := newBrowserContext(t)
	var frames string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(dc.URL()),
		chromedp.Evaluate(fmt.Sprintf(`document.querySelector('#url').value = 'ws://127.0.0.1:%d/'; document.querySelector('#connect').click()`, target.Port), nil),
		chromedp.Poll(`document.querySelector('#frames').textContent.includes('its output says why')`, nil, chromedp.WithPollingTimeout(10*time.Second)),
		chromedp.Evaluate(`document.querySelector('#frames').textContent`, &frames),
	); err != nil {
		t.Fatalf("%v; console shows: %s", err, frames)
	}
	want := fmt.Sprintf("--origin=http://127.0.0.1:%d", dc.Port)
	if out := target.stderr.String(); !strings.Contains(out, want) {
		t.Errorf("the server does not say %q:\n%s", want, out)
	}
}
