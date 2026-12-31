// Copyright 2013 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/joewalnes/websocketd/libwebsocketd"
)

// readHeaderTimeout bounds how long a client may take to send its request
// headers before the handler runs. It applies only to the header read (not the
// hijacked WebSocket stream or a long-running CGI/static response), so it is
// safe on every server and defends against slowloris-style header dribbling.
const readHeaderTimeout = 10 * time.Second

// idleTimeout bounds how long a keep-alive connection may sit between
// requests. Without it such a connection is held, with its file descriptor
// and goroutine, for as long as the client cares to keep it open. It does not
// apply while a request is being handled, nor to a WebSocket, whose connection
// net/http gives up control of at the upgrade. A variable only so that tests
// can shorten it.
var idleTimeout = 120 * time.Second

// escapeControls neutralizes control characters that have no business in a
// log line: terminal escape sequences (ESC, OSC, BEL ...), embedded newlines
// that would forge additional log lines, and DEL. Tab is kept (harmless
// whitespace), and all other bytes — including UTF-8 — pass through
// untouched. Child stderr is attacker-influenced when the wrapped program
// echoes its input, and it is relayed into the log verbatim, so the log
// function is the last place to keep such bytes out of the log stream.
func escapeControls(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 0x20 && c != '\t') || c == 0x7f {
			fmt.Fprintf(&b, "\\x%02x", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func logfunc(l *libwebsocketd.LogScope, level libwebsocketd.LogLevel, levelName string, category string, msg string, args ...interface{}) {
	if level < l.MinLevel {
		return
	}
	fullMsg := fmt.Sprintf(msg, args...)

	assocDump := ""
	for index, pair := range l.Associated {
		if index > 0 {
			assocDump += " "
		}
		assocDump += fmt.Sprintf("%s:'%s'", pair.Key, escapeControls(pair.Value))
	}

	l.Mutex.Lock()
	fmt.Printf("%s | %-6s | %-10s | %s | %s\n", libwebsocketd.Timestamp(), levelName, category, assocDump, escapeControls(fullMsg))
	l.Mutex.Unlock()
}

// serve listens on the given network ("tcp" or "unix") and address/path and
// runs an HTTP(S) server on it, honoring the Ssl/mutual-TLS config. It blocks
// until the listener errors out.
func serve(network, address string, config *Config, log *libwebsocketd.LogScope) error {
	listener, err := net.Listen(network, address)
	if err != nil {
		return err
	}
	// Pin the Unix socket's permissions when asked: the umask default can
	// leave the socket connectable by other local users. Chmod immediately
	// after bind so the umask-derived window is as short as it can be.
	if network == "unix" && config.SocketMode != 0 {
		if err := os.Chmod(address, config.SocketMode); err != nil {
			listener.Close()
			return fmt.Errorf("failed to chmod unix socket %s to %o: %w", address, config.SocketMode, err)
		}
	}
	if !config.Ssl {
		return newServer(nil).Serve(listener)
	}
	if config.SslCaFile != "" {
		return serveMutualTLS(listener, config.CertFile, config.KeyFile, config.SslCaFile, log)
	}
	return newServer(tlsConfig()).ServeTLS(listener, config.CertFile, config.KeyFile)
}

// newServer returns a main server with the timeouts every one of them needs.
// There is deliberately no ReadTimeout or WriteTimeout: they would cut off
// long-lived WebSocket and streaming CGI responses.
func newServer(tlsConfig *tls.Config) *http.Server {
	return &http.Server{
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		TLSConfig:         tlsConfig,
	}
}

// tlsConfig returns the base TLS settings shared by all HTTPS servers. It pins
// a minimum protocol version explicitly rather than relying on the Go default,
// which has drifted across releases.
func tlsConfig() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS12}
}

// serveMutualTLS runs an HTTPS server on the given listener that requires
// client certificates verified against the given CA file.
func serveMutualTLS(listener net.Listener, certFile, keyFile, caFile string, log *libwebsocketd.LogScope) error {
	caCert, err := os.ReadFile(caFile)
	if err != nil {
		return fmt.Errorf("failed to read CA file %s: %w", caFile, err)
	}
	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		return fmt.Errorf("failed to parse CA certificates from %s", caFile)
	}

	cfg := tlsConfig()
	cfg.ClientAuth = tls.RequireAndVerifyClientCert
	cfg.ClientCAs = caCertPool
	log.Info("server", "Mutual TLS enabled (client certs verified against %s)", caFile)
	return newServer(cfg).ServeTLS(listener, certFile, keyFile)
}

// unixSocketProbeTimeout bounds the liveness probe against an existing socket
// file. A local AF_UNIX connect either succeeds or is refused immediately; the
// timeout only guards against a pathological listener that accepts nothing.
const unixSocketProbeTimeout = time.Second

// serveUnixSocket removes a stale socket file left behind by an unclean
// shutdown (if any) and then serves on it. It only ever removes a path that
// is actually a socket, never an arbitrary file that happens to be there.
//
// A socket file at the path may equally belong to a server that is still
// running, so removing it unconditionally is not safe: unlinking a live
// server's socket and binding a new one in its place leaves that process
// running but permanently unreachable, with no error on either side. Probing
// first tells the two apart — a successful dial means someone is listening, a
// refused connection means the file is stale. Refusing to start on a live
// socket matches what a TCP listener already does when its port is taken.
func serveUnixSocket(path string, config *Config, log *libwebsocketd.LogScope) error {
	if info, err := os.Stat(path); err == nil && info.Mode()&os.ModeSocket != 0 {
		if conn, err := net.DialTimeout("unix", path, unixSocketProbeTimeout); err == nil {
			conn.Close()
			return fmt.Errorf("socket %s is already in use by a running server", path)
		}
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("failed to remove stale socket %s: %w", path, err)
		}
	}
	return serve("unix", path, config, log)
}

// redirectAddress returns addr with its port replaced by redirPort. IPv6
// literals must be split with net.SplitHostPort (which understands brackets);
// splitting on the first colon lands inside "[::1]:port" and produced a
// malformed listener address that failed to bind — and, being a listener
// error, killed every other listener too.
func redirectAddress(addr string, redirPort int) (string, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("cannot derive redirect address from %q: %w", addr, err)
	}
	return net.JoinHostPort(host, strconv.Itoa(redirPort)), nil
}

// redirectLocation builds the redirect server's Location header: the host
// the client itself sent, switched to the canonical scheme and the main
// server's port. Not an open redirect: the target host is the client's own
// Host header, only the port is rewritten.
func redirectLocation(clientHost, listenAddr string, ssl bool) string {
	scheme := "http"
	if ssl {
		scheme = "https"
	}
	host, _, err := net.SplitHostPort(clientHost)
	if err != nil {
		host = clientHost // no port in Host header — use it verbatim
	}
	_, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return scheme + "://" + host + "/"
	}
	// A client Host that is already a bracketed IPv6 literal without a port
	// must not be bracketed again by JoinHostPort.
	if len(host) > 1 && host[0] == '[' && host[len(host)-1] == ']' {
		return scheme + "://" + host + ":" + port + "/"
	}
	return scheme + "://" + net.JoinHostPort(host, port) + "/"
}

// redirectTarget builds the Location header the redirect server actually
// sends for one request: redirectLocation's canonical origin, carrying the
// path and query the client asked for. Without this a link into the site
// (http://example.com/docs/page.html?q=1) redirected to the front page.
//
// Still not an open redirect. The origin is produced by redirectLocation and
// nothing here can change it. The client-controlled bytes are never
// concatenated onto that string; they travel as the Path/RawPath/RawQuery
// fields of a reference URL that has no scheme and no host, and
// URL.ResolveReference applies RFC 3986 resolution. A reference without an
// authority cannot introduce one, so a path beginning "//" stays a path
// rather than becoming a protocol-relative URL, and dot segments are removed
// against the origin's root instead of climbing above it. URL.String() then
// does the escaping: EscapedPath keeps the client's own percent-encoding
// where it is a valid encoding of the decoded path and escapes what is not,
// so nothing is double-encoded and an encoded "%2F" is not decoded into a
// path separator.
//
// r.URL.Opaque and r.URL.Host are deliberately ignored. An absolute-form or
// opaque request target ("GET http:foo") carries a host of its own, and
// r.URL.RequestURI() would splice "http:foo" into the middle of the Location;
// reading only Path and RawQuery degrades such a request to the bare origin.
func redirectTarget(clientHost, listenAddr string, ssl bool, reqURL *url.URL) string {
	origin := redirectLocation(clientHost, listenAddr, ssl)
	if reqURL == nil {
		return origin
	}
	base, err := url.Parse(origin)
	if err != nil {
		// redirectLocation built this string from a host it had already
		// split; if it will not parse, the origin alone is the safe answer.
		return origin
	}
	ref := &url.URL{
		Path:       reqURL.Path,
		RawPath:    reqURL.RawPath,
		RawQuery:   reqURL.RawQuery,
		ForceQuery: reqURL.ForceQuery,
	}
	return base.ResolveReference(ref).String()
}

// startupURL is the address the log gives for a listener. It is one that the
// server accepts: a listener on all interfaces is shown as localhost, not by
// the name of the machine, which --allowedhost would have to list.
func startupURL(handler *libwebsocketd.WebsocketdServer, scheme, addr string) string {
	if handler.Config.PublicURL != "" {
		return handler.Config.PublicURLFor(scheme)
	}
	if strings.HasPrefix(addr, ":") {
		addr = "localhost" + addr
	}
	return handler.TellURL(scheme, addr, "/")
}

func main() {
	config := parseCommandLine()

	log := libwebsocketd.RootLogScope(config.LogLevel, logfunc)

	for _, o := range schemelessOriginWarnings(config.Ssl, config.AllowOrigins) {
		log.Error("server", "--origin=%q has no scheme, so it also accepts insecure http origins; use \"https://%s\" to require TLS", o, o)
	}
	for _, h := range config.AllowedHosts {
		if h == "*" {
			log.Error("server", "--allowedhost=* turns off the protection against DNS rebinding: any website can point a name of its own at this server")
		}
	}

	if config.DevConsole {
		if config.StaticDir != "" {
			log.Fatal("server", "Invalid parameters: --devconsole cannot be used with --staticdir. Pick one.")
			os.Exit(4)
		}
		if config.CgiDir != "" {
			log.Fatal("server", "Invalid parameters: --devconsole cannot be used with --cgidir. Pick one.")
			os.Exit(4)
		}
	}

	if runtime.GOOS != "windows" { // windows relies on env variables to find its libs... e.g. socket stuff
		os.Clearenv() // it's ok to wipe it clean, we already read env variables from passenv into config
	}
	handler := libwebsocketd.NewWebsocketdServer(config.Config, log, config.MaxForks)
	// Printed to stderr rather than logged, so that it is seen even if the log
	// is redirected to a file.
	if config.LogLevel <= libwebsocketd.LogError {
		handler.Explain = func(text string) { fmt.Fprint(os.Stderr, text) }
	}
	http.Handle("/", handler)

	if config.UsingScriptDir {
		log.Info("server", "Serving from directory      : %s", config.ScriptDir)
	} else if config.CommandName != "" {
		log.Info("server", "Serving using application   : %s %s", config.CommandName, strings.Join(config.CommandArgs, " "))
	}
	if config.StaticDir != "" {
		log.Info("server", "Serving static content from : %s", config.StaticDir)
	}
	if config.CgiDir != "" {
		log.Info("server", "Serving CGI scripts from    : %s", config.CgiDir)
	}

	pages, noOrigin, hosts := config.AccessSummary()
	log.Info("server", "Accepting page origins      : %s", pages)
	if noOrigin {
		log.Info("server", "Clients without Origin      : accepted")
	}
	if len(config.AllowedHosts) > 0 || config.PublicURL != "" {
		log.Info("server", "Accepting host names        : %s", hosts)
	}

	// Buffered for every possible sender (one listener plus one redirect
	// server per address, plus the Unix socket listener if any) so no
	// goroutine blocks on report; main exits on the first error received.
	rejectCap := len(config.Addr) * 2
	if config.UnixSocket != "" {
		rejectCap++
	}
	rejects := make(chan error, rejectCap)
	for _, addrSingle := range config.Addr {
		listening := ""
		if config.PublicURL != "" {
			listening = " (listening on " + addrSingle + ")"
		}
		log.Info("server", "Starting WebSocket server   : %s%s", startupURL(handler, "ws", addrSingle), listening)
		if config.DevConsole {
			log.Info("server", "Developer console enabled   : %s", startupURL(handler, "http", addrSingle))
		} else if config.StaticDir != "" || config.CgiDir != "" {
			log.Info("server", "Serving CGI or static files : %s", startupURL(handler, "http", addrSingle))
		}
		// serve is a blocking call. Let's run it in a goroutine, reporting
		// the result to the control channel. Since it's blocking it'll
		// never return non-error.

		go func(addr string) {
			rejects <- serve("tcp", addr, config, log)
		}(addrSingle)

		if config.RedirPort != 0 {
			go func(addr string) {
				rediraddr, redirErr := redirectAddress(addr, config.RedirPort)
				if redirErr != nil {
					rejects <- redirErr
					return
				}
				redir := &http.Server{Addr: rediraddr,
					// The redirect server only emits tiny immediate responses,
					// so full timeouts are safe here (unlike the main server,
					// which carries long-lived WebSocket/CGI streams).
					ReadHeaderTimeout: readHeaderTimeout,
					ReadTimeout:       10 * time.Second,
					WriteTimeout:      10 * time.Second,
					IdleTimeout:       60 * time.Second,
					Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						// The host is copied into the target, so it has to be one
						// of this server's.
						if !handler.CheckHost(w, r) {
							return
						}
						// Not an open redirect: the target is the host the client itself
						// sent, switched to the canonical scheme and port, carrying the
						// path and query it asked for. See redirectTarget for why the
						// client-controlled bytes cannot move the authority.
						http.Redirect(w, r, redirectTarget(r.Host, addr, config.Ssl, r.URL), http.StatusMovedPermanently) // #nosec G710
					})}
				log.Info("server", "Starting redirect server   : http://%s/", rediraddr)
				rejects <- redir.ListenAndServe()
			}(addrSingle)
		}
	}
	if config.UnixSocket != "" {
		log.Info("server", "Starting WebSocket server   : unix socket at %s", config.UnixSocket)
		go func(path string) {
			rejects <- serveUnixSocket(path, config, log)
		}(config.UnixSocket)
	}
	err := <-rejects
	if err != nil {
		log.Fatal("server", "Can't start server: %s", err)
		os.Exit(3)
	}
}
