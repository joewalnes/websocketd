// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestCheckRequestOrigin(t *testing.T) {
	const ok, forbidden, bad = 0, 403, 400
	list := func(entries ...string) Config { return Config{AllowOrigins: entries} }
	for _, tt := range []struct {
		name, endpoint string
		origins        []string // nil means the header is absent, unlike an empty value.
		config         Config
		want           int
	}{
		{"default same", "http://localhost:8080/", []string{"http://localhost:8080"}, Config{}, ok},
		{"default cross host", "http://localhost:8080/", []string{"http://evil.example:8080"}, Config{}, forbidden},
		{"default cross port", "http://localhost:8080/", []string{"http://localhost:8081"}, Config{}, forbidden},
		{"localhost is not its IP", "http://localhost:8080/", []string{"http://127.0.0.1:8080"}, Config{}, forbidden},
		{"default cross scheme, port given", "https://localhost:8080/", []string{"http://localhost:8080"}, Config{}, forbidden},
		{"explicit cross scheme, port given", "https://localhost:8080/", []string{"http://localhost:8080"}, Config{SameOrigin: true}, forbidden},
		{"scheme mismatch, default port", "http://localhost/", []string{"https://localhost"}, Config{}, forbidden},
		{"default port", "https://localhost/", []string{"https://localhost:443"}, Config{}, ok},
		{"default port in Host", "https://localhost:443/", []string{"https://localhost"}, Config{}, ok},
		{"case", "http://LOCALHOST/", []string{"http://localHOST"}, Config{}, ok},
		{"ipv6 default port", "http://[::1]/", []string{"http://[::1]:80"}, Config{}, ok},
		{"default missing", "http://localhost/", nil, Config{}, forbidden},
		{"list missing", "http://localhost/", nil, list("trusted.example"), forbidden},
		{"default null", "http://localhost/", []string{"null"}, Config{}, forbidden},
		{"null in a list has no effect", "http://localhost/", []string{"null"}, list("null"), forbidden},
		{"null as a host name", "http://localhost/", []string{"http://null"}, list("null"), bad},
		{"file origin", "http://localhost/", []string{"file://"}, Config{}, forbidden},
		{"allow missing", "http://localhost/", nil, Config{AllowMissingOrigin: true}, ok},
		{"allow missing is not null", "http://localhost/", []string{"null"}, Config{AllowMissingOrigin: true}, forbidden},
		{"allow missing is not empty", "http://localhost/", []string{""}, Config{AllowMissingOrigin: true}, bad},
		{"allow missing, cross", "http://localhost/", []string{"http://evil.example"}, Config{AllowMissingOrigin: true}, forbidden},

		{"list clean match", "http://localhost/", []string{"http://example.com"}, list("example.com"), ok},
		{"list, longer name", "http://localhost/", []string{"http://example.com"}, list("server.example.com"), forbidden},
		{"list, junk suffix", "http://localhost/", []string{"http://example.com"}, list("example.com.t"), forbidden},
		{"list any port", "http://localhost/", []string{"http://example.com:81"}, list("example.com:*"), ok},
		{"list port", "http://localhost/", []string{"http://example.com"}, list("example.com:80"), ok},
		{"list port mismatch", "http://localhost/", []string{"http://example.com"}, list("example.com:81"), forbidden},
		{"list ipv6 spelling", "http://localhost/", []string{"http://[::1]:8080"}, list("[0:0:0:0:0:0:0:1]:8080"), ok},
		{"list extension", "http://localhost/", []string{"chrome-extension://abc"}, list("chrome-extension://abc"), ok},
		{"list does not add same", "http://localhost:8080/", []string{"http://localhost:8080"}, list("https://trusted.example"), forbidden},
		{"empty list refuses", "http://localhost/", []string{"http://localhost"}, Config{AllowOrigins: []string{}}, forbidden},
		{"both, only in list", "http://localhost/", []string{"https://trusted.example"}, Config{SameOrigin: true, AllowOrigins: []string{"https://trusted.example"}}, forbidden},
		{"both, only same", "http://localhost/", []string{"http://localhost"}, Config{SameOrigin: true, AllowOrigins: []string{"https://trusted.example"}}, forbidden},
		{"both pass", "http://localhost/", []string{"http://localhost"}, Config{SameOrigin: true, AllowOrigins: []string{"localhost"}}, ok},

		{"any cross", "http://localhost/", []string{"http://evil.example"}, Config{AnyOrigin: true}, ok},
		{"any null", "http://localhost/", []string{"null"}, Config{AnyOrigin: true}, ok},
		{"any missing", "http://localhost/", nil, Config{AnyOrigin: true}, ok},
		{"any does not override a list", "http://localhost/", []string{"http://evil.example"}, Config{AnyOrigin: true, AllowOrigins: []string{"a.example"}}, forbidden},
		{"any does not override same", "http://localhost/", []string{"http://evil.example"}, Config{AnyOrigin: true, SameOrigin: true}, forbidden},

		{"url", "http://app.example/", []string{"https://app.example"}, Config{PublicURL: "https://app.example"}, ok},
		{"url, Host rewritten", "http://127.0.0.1:8080/", []string{"https://app.example"}, Config{PublicURL: "https://app.example"}, ok},
		{"url, insecure page", "http://app.example/", []string{"http://app.example"}, Config{PublicURL: "https://app.example"}, forbidden},
		{"url, page on the proxy's target", "http://127.0.0.1:8080/", []string{"http://127.0.0.1:8080"}, Config{PublicURL: "https://app.example"}, forbidden},
		{"url that does not parse", "http://localhost/", []string{"http://localhost"}, Config{PublicURL: "nonsense"}, forbidden},

		{"empty header", "http://localhost/", []string{""}, Config{}, bad},
		{"duplicate headers", "http://localhost/", []string{"http://localhost", "http://evil.example"}, Config{}, bad},
		{"duplicate, empty first", "http://localhost/", []string{"", "http://localhost"}, Config{}, bad},
		{"malformed", "http://localhost/", []string{"garbage"}, Config{}, bad},
		{"opaque", "http://localhost/", []string{"file:"}, Config{}, bad},
		{"credentials", "http://localhost/", []string{"http://user@localhost"}, Config{}, bad},
		{"path", "http://localhost/", []string{"http://localhost/path"}, Config{}, bad},
		{"query", "http://localhost/", []string{"http://localhost?x=1"}, Config{}, bad},
		{"fragment", "http://localhost/", []string{"http://localhost#x"}, Config{}, bad},
		{"port wildcard", "http://localhost/", []string{"http://localhost:*"}, list("localhost:*"), bad},
		{"other scheme", "http://localhost/", []string{"ftp://localhost:80"}, Config{}, forbidden},
		{"invalid port", "http://localhost/", []string{"http://localhost:99999"}, Config{}, bad},
		{"empty port", "http://localhost/", []string{"http://localhost:"}, Config{}, bad},
		{"brackets around a name", "http://localhost/", []string{"http://[localhost]"}, Config{}, bad},
		{"overlong host", "http://localhost/", []string{"http://" + strings.Repeat("a", 300)}, Config{}, bad},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.endpoint, nil)
			for _, origin := range tt.origins {
				req.Header.Add("Origin", origin)
			}
			got := 0
			if r := tt.config.checkRequest(req, true); r != nil {
				got = r.status
				if len(r.advice) == 0 || r.body == "" || r.reason == "" {
					t.Errorf("incomplete refusal: %+v", r)
				}
			}
			if got != tt.want {
				t.Fatalf("status %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCheckRequestHost(t *testing.T) {
	const ok, forbidden, bad = 0, 403, 400
	for _, tt := range []struct {
		host   string
		config Config
		want   int
	}{
		{"localhost", Config{}, ok},
		{"localhost.:8080", Config{}, ok},
		{"a.b.LOCALHOST", Config{}, ok},
		{"127.0.0.1:1", Config{}, ok},
		{"203.0.113.9", Config{}, ok},
		{"[2001:db8::1]:8080", Config{}, ok},
		{"", Config{}, ok}, // HTTP/1.0 only
		{"example.com", Config{}, forbidden},
		{"example.com", Config{AnyOrigin: true}, forbidden},
		{"localhost.example.com", Config{}, forbidden},
		{"127.0.0.1.example.com", Config{}, forbidden},
		{"xlocalhost", Config{}, forbidden},
		{"127.1", Config{}, forbidden},
		{"2130706433", Config{}, forbidden},
		{"::1", Config{}, bad},
		{"[::1", Config{}, bad},
		{"evil.example/.localhost", Config{}, bad},
		{"evil.example#.localhost", Config{}, bad},
		{"evil@localhost", Config{}, bad},
		{"localhost:x", Config{}, bad},
		{"example.com:8080", Config{AllowedHosts: []string{"Example.COM."}}, ok},
		{"example.com.", Config{AllowedHosts: []string{"example.com"}}, ok},
		{"sub.example.com", Config{AllowedHosts: []string{"example.com"}}, forbidden},
		{"localhost", Config{AllowedHosts: []string{"example.com"}}, ok},
		{"example.com", Config{AllowedHosts: []string{"*"}}, ok},
		{"example.com:9", Config{PublicURL: "https://example.com"}, ok},
		{"other.example", Config{PublicURL: "https://example.com"}, forbidden},
		// U+212A, the Kelvin sign, is k in lower case.
		{"\u212aube.example", Config{AllowedHosts: []string{"kube.example"}}, bad},
	} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Host = tt.host
		got := 0
		if r := tt.config.checkRequest(req, false); r != nil {
			got = r.status
		}
		if got != tt.want {
			t.Errorf("Host %q with %+v: status %d, want %d", tt.host, tt.config, got, tt.want)
		}
	}
}

// TestAdviceWorks applies the flags each explanation offers and asks again:
// what the operator is told to do has to be enough.
func TestAdviceWorks(t *testing.T) {
	flag := regexp.MustCompile(`--(origin|allowedhost|url|allowmissingorigin)(?:=('[^']*'|[^\s']+))?`)
	for _, tt := range []struct {
		endpoint, origin string
		config           Config
	}{
		{"http://localhost:8080/", "http://localhost:3000", Config{}},
		{"http://localhost:8080/", "https://[::1]:3000", Config{}},
		{"http://localhost:8080/", "http://localhost:3000", Config{SameOrigin: true}},
		{"http://localhost:8080/", "http://b.example", Config{AllowOrigins: []string{"a.example"}}},
		{"http://localhost:8080/", "http://a.example:81", Config{AllowOrigins: []string{"a.example"}}},
		{"http://localhost:8080/", "", Config{}},
		{"http://app.example/", "", Config{}},
		{"http://app.example/", "http://app.example", Config{}},
		{"http://app.example/", "https://app.example", Config{}},
		{"http://app.example/", "https://app.example", Config{AllowedHosts: []string{"app.example"}}},
		{"http://app.example/", "http://app.example:8443", Config{AllowedHosts: []string{"app.example"}}},
		{"http://api.example/", "https://app.example", Config{}},
		{"http://api.example/", "https://app.example", Config{SameOrigin: true}},
		{"http://api.example/", "https://app.example", Config{AllowOrigins: []string{"https://app.example"}}},
		{"http://127.0.0.1:8080/", "https://app.example", Config{}},
		{"http://app.example/", "http://other.example", Config{PublicURL: "https://app.example"}},
	} {
		req := httptest.NewRequest("GET", tt.endpoint, nil)
		if tt.origin != "" {
			req.Header.Set("Origin", tt.origin)
		}
		r := tt.config.checkRequest(req, true)
		if r == nil {
			t.Errorf("%s from %q was not refused", tt.endpoint, tt.origin)
			continue
		}
		// The flags to add are on the first line that is only flags.
		var line string
		for _, l := range r.advice {
			if strings.HasPrefix(l, indent) {
				line = l
				break
			}
		}
		c := tt.config
		for _, m := range flag.FindAllStringSubmatch(line, -1) {
			value := strings.Trim(m[2], "'")
			switch m[1] {
			case "origin":
				c.AllowOrigins = append(append([]string{}, c.AllowOrigins...), value)
			case "allowedhost":
				c.AllowedHosts = append(append([]string{}, c.AllowedHosts...), value)
			case "url":
				c.PublicURL = value
			case "allowmissingorigin":
				c.AllowMissingOrigin = true
			}
		}
		if strings.Contains(strings.Join(r.advice, "\n"), "replace --sameorigin") {
			c.SameOrigin = false
		}
		if again := c.checkRequest(req, true); again != nil {
			t.Errorf("%s from %q with %+v: still refused (%s) after following:\n%s",
				tt.endpoint, tt.origin, tt.config, again.reason, strings.Join(r.advice, "\n"))
		}
	}
}

// TestRefusalIsSafeToPrint: the client chooses these values and the operator
// reads, and pastes, the text.
func TestRefusalIsSafeToPrint(t *testing.T) {
	for _, value := range []string{
		"http://a.example/$(reboot)", "http://`id`", "http://a;b", "http://a'b", "\x1b]0;x\a",
		"http://" + strings.Repeat("a", 5000), "http://a\u202eb", "http://a b", "x\u009b31m",
	} {
		for _, where := range []string{"Origin", "Host"} {
			req := httptest.NewRequest("GET", "http://localhost/", nil)
			if where == "Origin" {
				req.Header["Origin"] = []string{value}
			} else {
				req.Host = strings.TrimPrefix(value, "http://")
			}
			r := (&Config{}).checkRequest(req, true)
			if r == nil || r.status != 400 {
				t.Errorf("%s %q: got %+v, want a 400", where, value, r)
				continue
			}
			text := r.reason + strings.Join(r.advice, "\n")
			if strings.Contains(text, " --") || len(text) > 1000 || strings.ContainsAny(text, "\x1b\a\u202e\u009b") {
				t.Errorf("%s %q: unsafe text %q", where, value, text)
			}
			if strings.Contains(r.body, "a.example") {
				t.Errorf("the response repeats the request: %q", r.body)
			}
		}
	}
}

func TestExplainer(t *testing.T) {
	var e explainer
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < maxExplained; i++ {
		ok, last := e.first(fmt.Sprint(i), day)
		if !ok || last != (i == maxExplained-1) {
			t.Errorf("refusal %d: ok=%v last=%v", i, ok, last)
		}
		if ok, _ := e.first(fmt.Sprint(i), day); ok {
			t.Errorf("refusal %d explained twice", i)
		}
	}
	if ok, _ := e.first("one more", day.Add(23*time.Hour)); ok || len(e.seen) != maxExplained {
		t.Errorf("explained more than %d in a day", maxExplained)
	}
	if ok, _ := e.first("one more", day.Add(24*time.Hour)); !ok {
		t.Error("nothing is explained the next day")
	}
}
