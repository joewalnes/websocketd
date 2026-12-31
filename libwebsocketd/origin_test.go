// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import "testing"

// TestMatchOriginSameHostOnly covers spellings that must, or must not, count
// as the same host.
func TestMatchOriginSameHostOnly(t *testing.T) {
	tests := []struct {
		name                 string
		server, port, scheme string
		allowed              string
		want                 bool
	}{
		// strings.ToLower turns the Kelvin sign into an ASCII k.
		{"non-ASCII lookalike in origin", "bac\u212aend.com", "80", "http", "backend.com", false},
		{"non-ASCII lookalike in entry", "backend.com", "80", "http", "bac\u212aend.com", false},
		{"invalid UTF-8 is not all alike", "\xff.com", "80", "http", "\xfe.com", false},
		{"long form of IPv6 in entry", "::1", "3000", "http", "[0:0:0:0:0:0:0:1]:*", true},
		{"IPv6 case", "[2001:db8::a]", "443", "https", "https://[2001:DB8::A]", true},
		{"trailing dot is another host", "example.com.", "80", "http", "example.com", false},
		{"suffix is another host", "example.com.evil.net", "80", "http", "example.com", false},
		{"no Origin header", "", "80", "file", ":80", false},
		{"no Origin header, any port", "", "80", "file", ":*", false},
		// An extension's origin has no port, and the entry needs none.
		{"browser extension", "abcdef", "80", "chrome-extension", "chrome-extension://abcdef", true},
		{"browser extension, other id", "abcdeg", "80", "chrome-extension", "chrome-extension://abcdef", false},
		{"browser extension, other scheme", "abcdef", "80", "http", "chrome-extension://abcdef", false},
	}
	for _, tt := range tests {
		if got := matchOrigin(tt.server, tt.port, tt.scheme, []string{tt.allowed}); got != tt.want {
			t.Errorf("%s: matchOrigin(%q, %q, %q, %q) = %v, want %v", tt.name, tt.server, tt.port, tt.scheme, tt.allowed, got, tt.want)
		}
	}
}

func TestValidateOriginEntry(t *testing.T) {
	for _, entry := range []string{
		"example.com", "Example.COM", "example.com.", "my_host", "localhost:8080", "example.com:*", "example.com:443:*",
		"https://example.com", "HTTPS://example.com", "http://example.com:8080", "https://example.com:*",
		"127.0.0.1:3000", "[::1]", "[::1]:3000", "[::1]:*", "https://[2001:DB8::1]", "xn--bcher-kva.de",
		"chrome-extension://abcdef", "chrome-extension://abcdef:*",
	} {
		if err := ValidateOriginEntry(entry); err != nil {
			t.Errorf("ValidateOriginEntry(%q) = %v, want it accepted", entry, err)
		}
	}
	// None of these could ever match the origin they appear to name.
	for _, entry := range []string{
		"", ":80", ":*", "https://", "://example.com", "null", "*", "*.example.com", "example.com:", "example.com:http",
		"example.com:0", "example.com:65536", "example.com:*:*", " example.com", "example.com ", "https://example.com/", "example.com/app",
		"https://example.com?x", "https://example.com#x", "user@example.com", "b\u00fccher.de", "::1", "::1:*", "[::1", "[::1:80", "::1]:80", "[]", "[]:*",
		"[example.com]", "[127.0.0.1]", "[fe80::1%25en0]", "[fe80::1%en0]", "https://https://example.com",
	} {
		if err := ValidateOriginEntry(entry); err == nil {
			t.Errorf("ValidateOriginEntry(%q) accepted an entry that can never match", entry)
		}
		for _, o := range [][3]string{{"", "80", "file"}, {"example.com", "443", "https"}, {"example.com", "80", "http"}, {"::1", "80", "http"}, {"[::1]", "80", "http"}} {
			if matchOrigin(o[0], o[1], o[2], []string{entry}) {
				t.Errorf("refused entry %q still matches origin %q", entry, o)
			}
		}
	}
}
