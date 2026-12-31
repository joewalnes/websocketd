// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

// allowedOrigin is one parsed --origin entry.
type allowedOrigin struct {
	scheme string // "" accepts any scheme
	host   string // as normalizeOriginHost spells it
	port   string // "" is the scheme's default port, "*" is any port
}

var (
	originSchemePattern = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)
	originHostPattern   = regexp.MustCompile(`^[a-z0-9._-]+$`)
)

// parseAllowedOrigin parses an --origin entry, [scheme://]host[:port], where
// the port may be "*". It fails for an entry that could never match.
func parseAllowedOrigin(entry string) (allowedOrigin, error) {
	var a allowedOrigin
	rest := entry
	if scheme, after, found := strings.Cut(rest, "://"); found {
		a.scheme, rest = asciiLower(scheme), after
		if !originSchemePattern.MatchString(a.scheme) {
			return a, errors.New("the scheme is not valid")
		}
	}
	if strings.ContainsAny(rest, "/?#@ \t") {
		return a, errors.New("an origin is only scheme://host:port, with no path, trailing slash, user name or spaces")
	}
	if before, found := strings.CutSuffix(rest, ":*"); found {
		a.port, rest = "*", before
	}

	host := rest
	port, hasPort := "", false
	// Only a colon after the closing bracket of an IPv6 address starts a port.
	if i := strings.LastIndexByte(rest, ':'); i > strings.LastIndexByte(rest, ']') {
		host, port, hasPort = rest[:i], rest[i+1:], true
	}
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		return a, errors.New("an IPv6 address needs brackets, like [::1]")
	}
	if hasPort {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return a, fmt.Errorf("%q is not a port number", port)
		}
		// A port written before ":*" is redundant: any port still matches.
		if a.port == "" {
			a.port = strconv.FormatUint(n, 10)
		}
	}

	a.host = normalizeOriginHost(host)
	switch {
	case a.host == "":
		return a, errors.New("it names no host")
	case a.host == "null":
		return a, errors.New("the null origin, of a page opened as a file, cannot be listed because any website can make such a page; serve the page over HTTP instead, for example with --staticdir")
	case strings.Contains(a.host, "*"):
		return a, errors.New("a wildcard is only supported as the port, like example.com:*")
	case strings.HasPrefix(host, "["):
		if !strings.Contains(a.host, ":") || strings.HasPrefix(a.host, "[") {
			return a, errors.New("brackets are only for IPv6 addresses, like [::1]")
		}
	case !originHostPattern.MatchString(a.host):
		return a, errors.New("the host is not valid; write an international name in its xn-- form, as browsers send it")
	}
	return a, nil
}

// ValidateOriginEntry reports why a Config.AllowOrigins entry could never
// match an origin, or nil if it can. Such entries are ignored when matching,
// so a caller that does not check would only see the rejected connections.
func ValidateOriginEntry(entry string) error {
	_, err := parseAllowedOrigin(entry)
	return err
}

// matches takes a normalized host, and a port that tellHostPort has filled in:
// 443 for an https origin that names none, 80 for any other.
func (a allowedOrigin) matches(host, port, scheme string) bool {
	if a.host != host || (a.scheme != "" && a.scheme != scheme) {
		return false
	}
	switch a.port {
	case "*":
		return true
	case "":
		return (port == "80" && a.scheme != "https") || (port == "443" && (a.scheme == "" || a.scheme == "https"))
	}
	return a.port == port
}

// matchOrigin checks if the given origin server/port/scheme matches any entry
// in the allowed origins list. Extracted for testability.
//
// Port semantics (issue #473): an entry with an explicit port matches that
// port only. A portless entry matches only the scheme's default port (80 for
// http, 443 for https — both, if the entry carries no scheme). Appending
// ":*" opts back in to matching any port, e.g. --origin=trusted.com:*, for
// setups where every service on the host is trusted. Portless entries used
// to match any port implicitly, so a single allowlisted host also vouched
// for whatever else happened to listen on its other ports.
func matchOrigin(originServer, originPort, originScheme string, allowedOrigins []string) bool {
	host := normalizeOriginHost(originServer)
	for _, entry := range allowedOrigins {
		if a, err := parseAllowedOrigin(entry); err == nil && a.matches(host, originPort, originScheme) {
			return true
		}
	}
	return false
}

// normalizeOriginHost returns the one spelling of a host that matchOrigin
// compares. Host names are case-insensitive, and browsers send them in lower
// case. An IPv6 literal loses its brackets in net.SplitHostPort only when a
// port follows, and can be written in several ways, so it is reduced to its
// shortest form. Brackets around anything else stay: "[]" must not become the
// empty host of a request without an Origin header.
func normalizeOriginHost(host string) string {
	bare := host
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		bare = host[1 : len(host)-1]
	}
	if ip, err := netip.ParseAddr(bare); err == nil && ip.Is6() && ip.Zone() == "" {
		return ip.String()
	}
	return asciiLower(host)
}

// asciiLower lowers A to Z and nothing else. strings.ToLower also maps some
// other characters to ASCII letters, the Kelvin sign to k for one, which would
// make two different hosts look the same.
func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, s)
}
