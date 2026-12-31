// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/joewalnes/websocketd/libwebsocketd"
)

// shippedIdleTimeout is captured before any test runs, because TestIdleTimeout
// shortens idleTimeout for the rest of the run. Nothing else in this package
// depends on it, and restoring it would race with the servers still running.
var shippedIdleTimeout = idleTimeout

func TestIdleTimeoutValue(t *testing.T) {
	if shippedIdleTimeout != 120*time.Second {
		t.Errorf("idleTimeout = %v, want 120s", shippedIdleTimeout)
	}
}

// idleTimeoutSetup runs once however many times the test does (-count):
// http.Handle panics on a second registration.
var idleTimeoutSetup sync.Once

// TestIdleTimeout drives serve itself, over every kind of listener it builds.
// An idle keep-alive connection must be closed, and a WebSocket that has been
// silent for several times as long must still work: net/http stops applying
// its timeouts to a connection once the upgrade has taken it over.
func TestIdleTimeout(t *testing.T) {
	cat, err := exec.LookPath("cat")
	if err != nil {
		t.Skip("needs cat")
	}
	const silence = 2 * time.Second

	log := libwebsocketd.RootLogScope(libwebsocketd.LogNone,
		func(*libwebsocketd.LogScope, libwebsocketd.LogLevel, string, string, string, ...interface{}) {})
	idleTimeoutSetup.Do(func() {
		idleTimeout = 500 * time.Millisecond
		lib := &libwebsocketd.Config{CommandName: cat, HandshakeTimeout: 5 * time.Second}
		// serve uses http.DefaultServeMux, as main does.
		http.Handle("/", libwebsocketd.NewWebsocketdServer(lib, log, 0))
	})

	certFile, keyFile, clientTLS := selfSignedCert(t)
	plain := &Config{Config: &libwebsocketd.Config{}}
	ssl := &Config{Config: &libwebsocketd.Config{Ssl: true}, CertFile: certFile, KeyFile: keyFile}
	mutual := &Config{Config: &libwebsocketd.Config{Ssl: true, SslCaFile: certFile}, CertFile: certFile, KeyFile: keyFile}

	for _, tc := range []struct {
		name   string
		config *Config
		tls    *tls.Config
	}{
		{"http", plain, nil},
		{"https", ssl, clientTLS},
		{"mutual tls", mutual, clientTLS},
	} {
		// A Unix socket, because serve does not report which port it bound.
		// The path has to stay short, which t.TempDir's does not on macOS.
		dir, err := os.MkdirTemp("", "wsd")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		sock := filepath.Join(dir, "s")
		config := tc.config
		go serve("unix", sock, config, log)

		clientTLS := tc.tls
		dial := func(t *testing.T) net.Conn {
			t.Helper()
			var conn net.Conn
			var err error
			for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				if conn, err = net.Dial("unix", sock); err == nil {
					break
				}
			}
			if err != nil {
				t.Fatalf("server did not start: %v", err)
			}
			if clientTLS != nil {
				conn = tls.Client(conn, clientTLS)
			}
			t.Cleanup(func() { conn.Close() })
			return conn
		}

		t.Run(tc.name+"/idle keep-alive is closed", func(t *testing.T) {
			t.Parallel()
			conn := dial(t)
			if _, err := io.WriteString(conn, "GET /none HTTP/1.1\r\nHost: localhost\r\n\r\n"); err != nil {
				t.Fatal(err)
			}
			r := bufio.NewReader(conn)
			resp, err := http.ReadResponse(r, nil)
			if err != nil {
				t.Fatal(err)
			}
			io.Copy(io.Discard, resp.Body)
			if resp.Close {
				t.Fatal("the server did not offer keep-alive, so there is no idle connection to test")
			}

			conn.SetReadDeadline(time.Now().Add(silence))
			_, err = r.ReadByte()
			if errors.Is(err, os.ErrDeadlineExceeded) {
				t.Errorf("idle keep-alive connection still open after %v, with an idle timeout of %v", silence, idleTimeout)
			} else if err != io.EOF {
				t.Errorf("expected the server to close the idle connection, got %v", err)
			}
		})

		t.Run(tc.name+"/idle websocket survives", func(t *testing.T) {
			t.Parallel()
			dialer := websocket.Dialer{NetDial: func(string, string) (net.Conn, error) { return dial(t), nil }}
			origin := "http://localhost"
			if clientTLS != nil {
				origin = "https://localhost"
			}
			ws, _, err := dialer.Dial("ws://localhost/", http.Header{"Origin": {origin}})
			if err != nil {
				t.Fatal(err)
			}
			defer ws.Close()
			for _, msg := range []string{"before", "after"} {
				if msg == "after" {
					time.Sleep(silence)
				}
				if err := ws.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
					t.Fatalf("%s the silence: %v", msg, err)
				}
				ws.SetReadDeadline(time.Now().Add(5 * time.Second))
				if _, got, err := ws.ReadMessage(); err != nil || string(got) != msg {
					t.Fatalf("%s the silence: got %q, %v", msg, got, err)
				}
			}
		})
	}
}

// selfSignedCert writes a certificate that serves as its own CA, and returns
// a client configuration that trusts and presents it.
func selfSignedCert(t *testing.T) (certFile, keyFile string, client *tls.Config) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		DNSNames:              []string{"localhost"},
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	for file, block := range map[string]*pem.Block{
		certFile: {Type: "CERTIFICATE", Bytes: der},
		keyFile:  {Type: "EC PRIVATE KEY", Bytes: keyDER},
	} {
		if err := os.WriteFile(file, pem.EncodeToMemory(block), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	return certFile, keyFile, &tls.Config{Certificates: []tls.Certificate{cert}, RootCAs: pool, ServerName: "localhost"}
}
