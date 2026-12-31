// Copyright 2013 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"time"
)

type Config struct {
	// base initiaization fields
	StartupTime    time.Time // Server startup time (used for dev console caching).
	CommandName    string    // Command to execute.
	CommandArgs    []string  // Additional args to pass to command.
	ServerSoftware string    // Value to pass to SERVER_SOFTWARE environment variable (e.g. websocketd/1.2.3).
	CloseMs        uint      // Milliseconds to start sending signals

	HandshakeTimeout time.Duration // time to finish handshake (default 1500ms)
	PingInterval     time.Duration // interval between WebSocket pings (0 = disabled)
	MaxFrameSize     int64         // Max inbound WebSocket message size in bytes (0 = unlimited)

	// settings
	Binary         bool   // Use binary communication (send data in chunks they are read from process)
	PassStderr     bool   // Forward STDERR to WebSocket clients as tagged JSON messages, alongside tagged STDOUT
	ReverseLookup  bool   // Perform reverse DNS lookups on hostnames (useful, but slower).
	Ssl            bool   // websocketd works with --ssl which means TLS is in use
	SslCaFile      string // CA certificate file for client certificate verification (mutual TLS).
	ScriptDir      string // Base directory for websocket scripts.
	UsingScriptDir bool   // Are we running with a script dir.
	StaticDir      string // If set, static files will be served from this dir over HTTP.
	CgiDir         string // If set, CGI scripts will be served from this dir over HTTP.
	DevConsole     bool   // Enable dev console. This disables StaticDir and CgiDir.
	Headers        []string
	HeadersWs      []string
	HeadersHTTP    []string

	// Which pages may open a WebSocket. With none of these set, only pages that
	// this server served itself: same scheme, host and port.
	AllowOrigins       []string // If not nil, replaces that default with a list, see ValidateOriginEntry.
	SameOrigin         bool     // Require the same origin in addition to AllowOrigins, if both are set.
	AnyOrigin          bool     // Do not check the origin, unless AllowOrigins or SameOrigin is set.
	AllowMissingOrigin bool     // Accept clients that send no Origin header. One that is sent is still checked.

	// Which names the server may be reached by, for all requests. localhost and
	// IP addresses always are. This is what stops DNS rebinding.
	PublicURL    string   // URL clients use to reach this server, if not the one it listens on. See ValidatePublicURL.
	AllowedHosts []string // More host names, or "*" for any. See ValidateAllowedHost.

	// created environment
	Env       []string // Additional environment variables to pass to process ("key=value").
	ParentEnv []string // Variables kept from os.Environ() before sanitizing it for subprocess.
}
