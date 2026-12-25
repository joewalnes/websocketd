// Copyright 2013 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"fmt"
	"net/http"
	"strings"
)

const (
	gatewayInterface = "CGI/1.1"
)

var newlineReplacer = strings.NewReplacer("\n", " ", "\r", " ")
var dashReplacer = strings.NewReplacer("-", "_")

// ambiguousHeader reports whether a header name must be kept out of the
// environment because it contains an underscore. Dashes become underscores in
// a variable name, so X_Auth_User and X-Auth-User both map to
// HTTP_X_AUTH_USER: a client could use the first to override what a trusted
// proxy put in the second. nginx and Apache drop such names too.
func ambiguousHeader(name string) bool {
	return strings.Contains(name, "_")
}

// withoutAmbiguousHeaders returns req without the headers ambiguousHeader
// rejects, for handing to net/http/cgi, which maps every header it is given.
// req itself is not modified.
func withoutAmbiguousHeaders(req *http.Request, log *LogScope) *http.Request {
	filtered := make(http.Header, len(req.Header))
	for k, v := range req.Header {
		if ambiguousHeader(k) {
			log.Debug("env", "Dropped header %s: its name contains an underscore", k)
			continue
		}
		filtered[k] = v
	}
	r := req.WithContext(req.Context()) // shallow copy
	r.Header = filtered
	return r
}

func createEnv(handler *WebsocketdHandler, req *http.Request, log *LogScope) []string {
	headers := req.Header

	url := req.URL

	serverName, serverPort, err := tellHostPort(req.Host, handler.server.Config.Ssl)
	if err != nil {
		// This does mean that we cannot detect port from Host: header... Just keep going with "", guessing is bad.
		log.Debug("env", "Host port detection error: %s", err)
		serverPort = ""
	}

	standardEnvCount := 20
	if handler.server.Config.Ssl {
		standardEnvCount += 1
	}

	parentLen := len(handler.server.Config.ParentEnv)
	env := make([]string, 0, len(headers)+standardEnvCount+parentLen+len(handler.server.Config.Env))

	// This variable could be rewritten from outside
	env = appendEnv(env, "SERVER_SOFTWARE", handler.server.Config.ServerSoftware)

	parentStarts := len(env)
	env = append(env, handler.server.Config.ParentEnv...)

	// IMPORTANT ---> Adding a header? Make sure standardEnvCount (above) is up to date.

	// Standard CGI specification headers.
	// As defined in http://tools.ietf.org/html/rfc3875
	env = appendEnv(env, "REMOTE_ADDR", handler.RemoteInfo.Addr)
	env = appendEnv(env, "REMOTE_HOST", handler.RemoteInfo.Host)
	env = appendEnv(env, "SERVER_NAME", serverName)
	env = appendEnv(env, "SERVER_PORT", serverPort)
	env = appendEnv(env, "SERVER_PROTOCOL", req.Proto)
	env = appendEnv(env, "GATEWAY_INTERFACE", gatewayInterface)
	env = appendEnv(env, "REQUEST_METHOD", req.Method)
	env = appendEnv(env, "SCRIPT_NAME", handler.URLInfo.ScriptPath)
	env = appendEnv(env, "PATH_INFO", handler.URLInfo.PathInfo)
	env = appendEnv(env, "PATH_TRANSLATED", url.Path)
	env = appendEnv(env, "QUERY_STRING", url.RawQuery)

	// Not supported, but we explicitly clear them so we don't get leaks from parent environment.
	env = appendEnv(env, "AUTH_TYPE", "")
	env = appendEnv(env, "CONTENT_LENGTH", "")
	env = appendEnv(env, "CONTENT_TYPE", "")
	env = appendEnv(env, "REMOTE_IDENT", "")
	env = appendEnv(env, "REMOTE_USER", "")

	// Non standard, but commonly used headers.
	env = appendEnv(env, "UNIQUE_ID", handler.Id) // Based on Apache mod_unique_id.
	env = appendEnv(env, "REMOTE_PORT", handler.RemoteInfo.Port)
	env = appendEnv(env, "REQUEST_URI", url.RequestURI()) // e.g. /foo/blah?a=b

	// The following variables are part of the CGI specification but carry no
	// value here. The first five are not omitted: they are set above to the
	// empty string, so nothing can reach the child from the parent
	// environment under those names. A script sees them present and empty,
	// not absent.
	//
	//   AUTH_TYPE, REMOTE_USER, REMOTE_IDENT
	//     -- Authentication left to the underlying programs.
	//
	//   CONTENT_LENGTH, CONTENT_TYPE
	//     -- makes no sense for WebSocket connections.
	//
	// SSL_* is the one group genuinely absent: SSL variables are not
	// supported, and only HTTPS=on is added for websocketd running with --ssl.

	if handler.server.Config.Ssl {
		env = appendEnv(env, "HTTPS", "on")
	}

	if log.MinLevel == LogDebug {
		for i, v := range env {
			if i >= parentStarts && i < parentLen+parentStarts {
				log.Debug("env", "Parent envvar: %v", v)
			} else {
				log.Debug("env", "Std. variable: %v", v)
			}
		}
	}

	for k, hdrs := range headers {
		// Never propagate a client-supplied "Proxy" header as HTTP_PROXY:
		// many HTTP clients honour that variable, so it would let a remote
		// caller redirect the child's outbound traffic (httpoxy, CVE-2016-5385).
		// net/http/cgi drops it for the same reason.
		if http.CanonicalHeaderKey(k) == "Proxy" {
			continue
		}
		if ambiguousHeader(k) {
			log.Debug("env", "Dropped header %s: its name contains an underscore", k)
			continue
		}
		header := fmt.Sprintf("HTTP_%s", dashReplacer.Replace(k))
		env = appendEnv(env, header, hdrs...)
		log.Debug("env", "Header variable %s", env[len(env)-1])
	}

	for _, v := range handler.server.Config.Env {
		env = append(env, v)
		log.Debug("env", "External variable: %s", v)
	}

	return env
}

// Adapted from net/http/header.go
func appendEnv(env []string, k string, v ...string) []string {
	if len(v) == 0 {
		return env
	}

	var b strings.Builder
	b.WriteString(strings.ToUpper(k))
	b.WriteByte('=')
	for i, val := range v {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(strings.TrimSpace(newlineReplacer.Replace(val)))
	}
	return append(env, b.String())
}
