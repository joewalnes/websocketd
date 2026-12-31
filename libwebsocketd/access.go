// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// This file decides which requests are let in. Two questions are asked, and
// both have to be answered yes:
//
//   - Host, for every request: was this server reached by a name it knows?
//     A page whose DNS name is switched to this server (DNS rebinding) is
//     same-origin with it as far as the browser can tell. The name it used is
//     the only thing that gives it away.
//   - Origin, for a WebSocket upgrade: is the page that opens the connection
//     one that may? Browsers do not restrict this themselves.

// webOrigin is one origin in normal form. The port is always filled in.
type webOrigin struct{ scheme, host, port string }

func defaultPort(scheme string) string {
	if scheme == "https" || scheme == "wss" {
		return "443"
	}
	return "80"
}

func (o webOrigin) String() string {
	s := o.scheme + "://" + bracketed(o.host)
	if o.port != defaultPort(o.scheme) {
		s += ":" + o.port
	}
	return s
}

func bracketed(host string) string {
	if strings.Contains(host, ":") {
		return "[" + host + "]"
	}
	return host
}

// maxHostLength is the longest host name DNS allows.
const maxHostLength = 253

// parseWebOrigin parses what a browser sends as Origin, scheme://host[:port].
// Whatever it accepts is made of characters that are safe to show in a
// terminal and to paste into a shell.
func parseWebOrigin(s string) (webOrigin, error) {
	if !strings.Contains(s, "://") || strings.Contains(s, "*") {
		return webOrigin{}, errors.New("it is not of the form scheme://host:port")
	}
	a, err := parseAllowedOrigin(s)
	if err != nil {
		return webOrigin{}, err
	}
	if len(a.host) > maxHostLength {
		return webOrigin{}, errors.New("the host is too long")
	}
	if a.port == "" {
		a.port = defaultPort(a.scheme)
	}
	return webOrigin(a), nil
}

// parsePublicURL parses Config.PublicURL into the origin that pages served
// from it have, and its path.
func parsePublicURL(s string) (origin webOrigin, path string, err error) {
	scheme, rest, _ := strings.Cut(s, "://")
	switch scheme = asciiLower(scheme); scheme {
	case "http", "https":
	case "ws", "wss":
		scheme = "http" + strings.TrimPrefix(scheme, "ws")
	default:
		return webOrigin{}, "", errors.New("it has to start with https:// or http://")
	}
	if strings.ContainsAny(rest, "?#") {
		return webOrigin{}, "", errors.New("leave out the query and fragment")
	}
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		rest, path = rest[:i], rest[i:]
	}
	origin, err = parseWebOrigin(scheme + "://" + rest)
	return origin, path, err
}

// ValidatePublicURL reports why s cannot be used as Config.PublicURL.
func ValidatePublicURL(s string) error {
	_, _, err := parsePublicURL(s)
	return err
}

// ValidateAllowedHost reports why entry cannot be used in Config.AllowedHosts,
// or nil if it is a host name, an IP address or "*".
func ValidateAllowedHost(entry string) error {
	if entry == "*" {
		return nil
	}
	host := entry
	if ip, err := netip.ParseAddr(entry); err == nil && ip.Is6() {
		host = bracketed(entry)
	}
	a, err := parseAllowedOrigin("http://" + host)
	if err != nil || a.port != "" || strings.Contains(entry, "/") {
		return errors.New("it is not a plain host name or IP (leave out the scheme and port; a wildcard is only supported alone, as *)")
	}
	return nil
}

// sameOriginRequired reports whether a page has to come from this server. It
// does unless the configuration names some other policy.
func (c *Config) sameOriginRequired() bool {
	return c.SameOrigin || (c.AllowOrigins == nil && !c.AnyOrigin)
}

// isLocalName reports whether host, in the form parseWebOrigin gives it, is one
// that no website can point at a machine of its choice. An IP address is not
// looked up at all. The localhost domain is reserved (RFC 6761 section 6.3), so
// nobody can own a name in it.
func isLocalName(host string) bool {
	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	name := strings.TrimSuffix(host, ".")
	return name == "localhost" || strings.HasSuffix(name, ".localhost")
}

// acceptsHost reports whether host, in the form parseWebOrigin gives it, may
// name this server.
func (c *Config) acceptsHost(host string) bool {
	if isLocalName(host) {
		return true
	}
	name := strings.TrimSuffix(host, ".")
	if c.PublicURL != "" {
		if o, _, err := parsePublicURL(c.PublicURL); err == nil && strings.TrimSuffix(o.host, ".") == name {
			return true
		}
	}
	for _, a := range c.AllowedHosts {
		if a == "*" || strings.TrimSuffix(asciiLower(a), ".") == name {
			return true
		}
	}
	return false
}

// ownOrigin is the origin of pages served by this server, given the one the
// request was addressed to. A PublicURL that does not parse gives an origin
// nothing matches.
func (c *Config) ownOrigin(requested webOrigin) webOrigin {
	if c.PublicURL == "" {
		return requested
	}
	o, _, _ := parsePublicURL(c.PublicURL)
	return o
}

// refusal is why a request was turned away.
type refusal struct {
	status int
	// reason is for the log. Text taken from the request is in it only quoted
	// and cut short.
	reason string
	// body is for the client, and says nothing about the configuration.
	body string
	// advice explains the refusal to whoever runs the server.
	advice []string
}

const (
	bodyMalformed = "400 Bad Request: the Host or Origin header is not valid"
	bodyHost      = "403 Forbidden: this server is not known by the host name in the request"
	bodyOrigin    = "403 Forbidden: this server does not accept WebSocket connections from this page's origin"
	bodyMissing   = "403 Forbidden: this server does not accept WebSocket connections without an Origin header"
	bodyHint      = ". The output of the server says how to allow it.\n"
)

func shown(s string) string {
	const max = 120
	if len(s) > max {
		return fmt.Sprintf("%.*q...", max, s)
	}
	return fmt.Sprintf("%q", s)
}

func malformed(header, value, why string) *refusal {
	return &refusal{
		status: http.StatusBadRequest,
		reason: fmt.Sprintf("the %s header %s is not valid: %s", header, shown(value), why),
		body:   bodyMalformed + ".\n",
		advice: []string{fmt.Sprintf("Its %s header, %s, is not valid: %s.", header, shown(value), why),
			"No browser sends that, so no setting accepts it."},
	}
}

// checkRequest returns nil if req may be served, or why it is refused.
// upgrade says that it asks for a WebSocket.
func (c *Config) checkRequest(req *http.Request, upgrade bool) *refusal {
	scheme := "http"
	if req.TLS != nil {
		scheme = "https"
	}
	if req.Host == "" && !upgrade {
		// Only an HTTP/1.0 request gets here without a Host. Health checks
		// send those and browsers do not.
		return nil
	}
	server, err := parseWebOrigin(scheme + "://" + req.Host)
	if err != nil {
		return malformed("Host", req.Host, err.Error())
	}
	hostOK := c.acceptsHost(server.host)
	if !upgrade {
		if hostOK {
			return nil
		}
		return c.refuseHost(server)
	}

	values, sent := req.Header["Origin"]
	switch {
	case !c.sameOriginRequired() && c.AllowOrigins == nil:
		if hostOK {
			return nil
		}
		return c.refuseHost(server)
	case !sent || len(values) == 0:
		if !c.AllowMissingOrigin {
			return c.refuseMissing(server, hostOK)
		}
		if hostOK {
			return nil
		}
		return c.refuseHost(server)
	case len(values) > 1:
		return malformed("Origin", strings.Join(values, ", "), "it was sent more than once")
	case values[0] == "null" || values[0] == "file://":
		return c.refuseOpaque(server, hostOK, values[0])
	}
	page, err := parseWebOrigin(values[0])
	if err != nil {
		return malformed("Origin", values[0], err.Error())
	}
	sameOK := !c.sameOriginRequired() || page == c.ownOrigin(server)
	listOK := c.AllowOrigins == nil || matchOrigin(page.host, page.port, page.scheme, c.AllowOrigins)
	switch {
	case !sameOK || !listOK:
		return c.refusePage(req, server, page, hostOK, sameOK, listOK)
	case !hostOK:
		return c.refuseHost(server)
	}
	return nil
}

// flagValue quotes value for a shell where that is needed. Only the brackets
// of an IPv6 address do: nothing else special gets through parseWebOrigin.
func flagValue(flag, value string) string {
	if strings.ContainsAny(value, "[]*") {
		return flag + "='" + value + "'"
	}
	return flag + "=" + value
}

const indent = "    "

func unknownHost(server webOrigin) string {
	return fmt.Sprintf("It reached this server by the name %s, which this server does not know. Only localhost and IP addresses are accepted by default, because any website can point a name of its own at this machine.", server.host)
}

func (c *Config) refuseHost(server webOrigin) *refusal {
	return &refusal{
		status: http.StatusForbidden,
		reason: fmt.Sprintf("the host name %s is not one this server knows", server.host),
		body:   bodyHost + bodyHint,
		advice: []string{
			unknownHost(server),
			fmt.Sprintf("If %s is a name for this server, restart websocketd with:", server.host),
			indent + flagValue("--allowedhost", server.host),
			"If it is the main address your users open, name that URL instead, like --url=https://" + server.host,
		},
	}
}

// withHost completes the flags that answer an Origin problem with the one for
// a Host problem on the same request, so that both are fixed in one restart.
func withHost(server webOrigin, hostOK bool, flag string) string {
	if hostOK {
		return indent + flag
	}
	return indent + strings.TrimSpace(flagValue("--allowedhost", server.host)+" "+flag)
}

func (c *Config) refuseMissing(server webOrigin, hostOK bool) *refusal {
	r := &refusal{
		status: http.StatusForbidden,
		reason: "the client sent no Origin header",
		body:   bodyMissing + bodyHint,
		advice: []string{"The client sent no Origin header. Browsers always send one; scripts and command line tools usually do not."},
	}
	if !hostOK {
		r.reason += fmt.Sprintf(", and the host name %s is not one this server knows", server.host)
		r.advice = append(r.advice, unknownHost(server))
	}
	r.advice = append(r.advice,
		"To accept such clients, while still checking every page, restart websocketd with:",
		withHost(server, hostOK, "--allowmissingorigin"))
	return r
}

func (c *Config) refuseOpaque(server webOrigin, hostOK bool, origin string) *refusal {
	r := &refusal{
		status: http.StatusForbidden,
		reason: fmt.Sprintf("the page origin is %s", origin),
		body:   bodyOrigin + bodyHint,
		advice: []string{
			fmt.Sprintf("The page has no origin of its own (Origin: %s). It was opened as a file, or is in a sandboxed frame, and any website can make a page like that.", origin),
			"Serve the page over HTTP instead. websocketd can do it:",
			indent + "--staticdir=DIR",
		},
	}
	if !hostOK {
		r.reason += fmt.Sprintf(", and the host name %s is not one this server knows", server.host)
		r.advice = append(r.advice, unknownHost(server))
	}
	return r
}

func (c *Config) refusePage(req *http.Request, server, page webOrigin, hostOK, sameOK, listOK bool) *refusal {
	own := c.ownOrigin(server)
	implicit := !c.SameOrigin && c.AllowOrigins == nil
	r := &refusal{status: http.StatusForbidden, body: bodyOrigin + bodyHint}
	r.reason = fmt.Sprintf("the page origin %s is not ", page)
	if !sameOK {
		r.reason += fmt.Sprintf("this server's, %s", own)
	} else {
		r.reason += "in --origin"
	}
	if !hostOK {
		r.reason += fmt.Sprintf(", and the host name %s is not one this server knows", server.host)
	}

	switch {
	case !sameOK && implicit:
		r.advice = append(r.advice, fmt.Sprintf("Only pages from this server itself, %s, are accepted. That is the default; websocketd 0.4.1 and earlier accepted any page.", own))
	case !sameOK && c.AllowOrigins == nil:
		r.advice = append(r.advice, fmt.Sprintf("--sameorigin accepts only pages from this server itself, %s.", own))
	case !sameOK:
		r.advice = append(r.advice, fmt.Sprintf("A page has to be in --origin and, because of --sameorigin, also come from this server itself, %s.", own))
	default:
		r.advice = append(r.advice, "The page is not in the --origin list.")
	}

	// A proxy that ends TLS, or drops the port, leaves a Host that no longer
	// matches the address the browser used. The page is then this server's
	// own, and the server has to be told its address.
	// Not so for localhost or an IP address: another port there is most likely
	// another program, such as a development server.
	behindProxy := !sameOK && c.PublicURL == "" && page.host == server.host && !isLocalName(server.host) &&
		(!hostOK || !hasPort(req.Host) || (page.scheme == "https" && server.scheme == "http"))
	if behindProxy {
		r.advice = append(r.advice,
			"The host is the same and the rest of the address is not, which is what a proxy in front of websocketd causes. If this server is opened as "+page.String()+", say so:",
			indent+flagValue("--url", page.String()))
		return r
	}

	if !hostOK {
		r.advice = append(r.advice, unknownHost(server))
	}
	trust := fmt.Sprintf("If you recognize and trust the page at %s, ", page)
	flag := flagValue("--origin", page.String())
	switch {
	case c.SameOrigin && listOK && c.AllowOrigins != nil:
		r.advice = append(r.advice, trust+"remove --sameorigin.")
		if !hostOK {
			r.advice = append(r.advice, "And add:", withHost(server, hostOK, ""))
		}
		return r
	case c.SameOrigin:
		r.advice = append(r.advice, trust+"replace --sameorigin with:")
	default:
		r.advice = append(r.advice, trust+"restart websocketd with:")
	}
	r.advice = append(r.advice, withHost(server, hostOK, flag))

	if entry := c.portlessEntry(page); entry != "" && !listOK {
		r.advice = append(r.advice, fmt.Sprintf("--origin=%s covers only the default ports, 80 and 443. If you trust every port of that host, write it as --origin='%s:*'", entry, entry))
	}
	if c.AllowOrigins == nil && (c.DevConsole || c.StaticDir != "" || c.CgiDir != "") {
		r.advice = append(r.advice, fmt.Sprintf("--origin replaces the default, so for pages served by websocketd itself also add %s", flagValue("--origin", own.String())))
	}
	if !sameOK && c.PublicURL == "" && page.scheme == "https" && server.scheme == "http" {
		r.advice = append(r.advice, fmt.Sprintf("If %s is instead a proxy in front of this server, use %s", page, flagValue("--url", page.String())))
	}
	if implicit && hostOK {
		r.advice = append(r.advice, "To accept every page, as before, there is --sameorigin=false. Any website you visit can then use this server.")
	}
	return r
}

// portlessEntry returns the --origin entry that would match page but for its
// port. Up to 0.4.1 such an entry covered every port.
func (c *Config) portlessEntry(page webOrigin) string {
	for _, entry := range c.AllowOrigins {
		a, err := parseAllowedOrigin(entry)
		if err == nil && a.port == "" && a.host == page.host && (a.scheme == "" || a.scheme == page.scheme) {
			return entry
		}
	}
	return ""
}

func hasPort(hostport string) bool {
	return strings.LastIndexByte(hostport, ':') > strings.LastIndexByte(hostport, ']')
}

// maxExplained is how many different refusals are explained in a day. The
// rest are only logged: what is refused is up to the client, which could
// otherwise fill the console.
const maxExplained = 5

// explainer remembers which refusals were explained, so that each is once.
type explainer struct {
	mu    sync.Mutex
	since time.Time
	seen  map[string]bool
}

// first reports whether key has not been seen today and there is room for it,
// and whether it is the last there is room for.
func (e *explainer) first(key string, now time.Time) (ok, last bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.seen == nil || now.Sub(e.since) >= 24*time.Hour {
		e.seen, e.since = map[string]bool{}, now
	}
	if e.seen[key] || len(e.seen) >= maxExplained {
		return false, false
	}
	e.seen[key] = true
	return true, len(e.seen) == maxExplained
}

// refuse answers a request that checkRequest turned away.
func (h *WebsocketdServer) refuse(w http.ResponseWriter, upgrade bool, r *refusal, log *LogScope) {
	category, what := "http", "a request"
	if upgrade {
		category, what = "session", "a WebSocket connection"
	}
	log.Access(category, "REFUSED (%d): %s", r.status, r.reason)
	if h.Explain != nil {
		if ok, last := h.explained.first(r.reason, time.Now()); ok {
			text := fmt.Sprintf("websocketd refused %s (HTTP %d).\n  %s\n", what, r.status, strings.Join(r.advice, "\n  "))
			if last {
				text += "  Further refusals are only written to the log.\n"
			}
			h.Explain(text)
		}
	}
	http.Error(w, strings.TrimSuffix(r.body, "\n"), r.status)
}

// CheckHost answers req, and returns false, if its Host is not a name this
// server knows. ServeHTTP does this itself. It is for other handlers that act
// for the same server, such as one that redirects to it.
func (h *WebsocketdServer) CheckHost(w http.ResponseWriter, req *http.Request) bool {
	r := h.Config.checkRequest(req, false)
	if r == nil {
		return true
	}
	h.refuse(w, false, r, h.requestLog(req))
	return false
}

// AccessSummary describes, for the log at startup, which pages may connect,
// whether clients without an Origin header may, and the accepted host names.
func (c *Config) AccessSummary() (pages string, noOrigin bool, hosts string) {
	switch list := strings.Join(c.AllowOrigins, ", "); {
	case c.AllowOrigins != nil && c.SameOrigin:
		pages = "from this server only, and in: " + list
	case c.AllowOrigins != nil:
		pages = list
	case !c.sameOriginRequired():
		pages = "any website (--sameorigin=false)"
	default:
		pages = "from this server only, same-origin"
		if o, _, err := parsePublicURL(c.PublicURL); err == nil {
			pages = o.String() + " only, same-origin"
		}
		if !c.SameOrigin {
			pages += " (default)"
		}
	}
	noOrigin = c.AllowMissingOrigin || (!c.sameOriginRequired() && c.AllowOrigins == nil)
	names := []string{"localhost", "IP addresses"}
	if c.PublicURL != "" {
		if o, _, err := parsePublicURL(c.PublicURL); err == nil {
			names = append(names, o.host)
		}
	}
	for _, a := range c.AllowedHosts {
		if a == "*" {
			return pages, noOrigin, "any (--allowedhost='*')"
		}
		names = append(names, a)
	}
	return pages, noOrigin, strings.Join(names, ", ")
}

// PublicURLFor returns PublicURL with its scheme replaced by scheme, "http" or
// "ws", or by the TLS form of that if PublicURL has it.
func (c *Config) PublicURLFor(scheme string) string {
	o, path, err := parsePublicURL(c.PublicURL)
	if err != nil {
		return ""
	}
	if path == "" {
		path = "/"
	}
	return scheme + strings.TrimPrefix(o.String(), "http") + path
}
