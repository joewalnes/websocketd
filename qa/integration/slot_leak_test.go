// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package integration

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// stuckMessage is larger than any default pipe buffer (64 KB on Linux and
// macOS), so writing it to a child that never reads stdin must block.
var stuckMessage = strings.Repeat("X", 200*1024)

// waitForFreeSlot polls until the server accepts a new session. Every failed
// attempt must be the --maxforks 429: any other error means the test is not
// observing the slot count at all.
func waitForFreeSlot(t *testing.T, s *Server, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		ws, resp, err := s.TryConnect("/", nil)
		if err == nil {
			ws.conn.UnderlyingConn().Close()
			return
		}
		if resp == nil || resp.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("expected a session or 429, got resp=%v err=%v", resp, err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("still 429 %v after every client disconnected: process slots leaked", timeout)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// TestSlotReleasedWhenChildNeverReadsStdin: a client that disconnects while
// its input is stuck in front of a child that never reads stdin must not hold
// a --maxforks slot. The relay blocks in the stdin write, and used to notice
// the disconnect only after that write returned, which was never.
func TestSlotReleasedWhenChildNeverReadsStdin(t *testing.T) {
	sendMessages := func(n int) func(*WSClient) {
		return func(ws *WSClient) {
			for i := 0; i < n; i++ {
				ws.Send(stuckMessage)
			}
		}
	}
	// Send until the kernel buffers on both sides are full, so the server's
	// receive window is closed and the client's FIN cannot even be delivered.
	fillWindow := func(ws *WSClient) {
		ws.conn.SetWriteDeadline(time.Now().Add(time.Second))
		for i := 0; i < 200; i++ {
			if ws.conn.WriteMessage(websocket.TextMessage, []byte(stuckMessage)) != nil {
				return
			}
		}
		ws.t.Fatal("the client never blocked, so the receive window was never full")
	}
	abrupt := func(ws *WSClient) { ws.conn.UnderlyingConn().Close() }
	handshake := func(ws *WSClient) { ws.Close() }

	for _, tc := range []struct {
		name       string
		flags      []string
		child      string
		send       func(*WSClient)
		disconnect func(*WSClient)
	}{
		{"one message", nil, "hang", sendMessages(1), abrupt},
		{"one message, close frame", nil, "hang", sendMessages(1), handshake},
		{"one message, pingms", []string{"--pingms=200"}, "hang", sendMessages(1), abrupt},
		{"one message, chatty child", nil, "chatty-hang", sendMessages(1), abrupt},
		{"queued messages", nil, "hang", sendMessages(5), abrupt},
		{"queued messages, close frame", nil, "hang", sendMessages(5), handshake},
		{"queued messages, pingms", []string{"--pingms=200"}, "hang", sendMessages(5), abrupt},
		{"receive window full", nil, "hang", fillWindow, abrupt},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := startServerOpts(t, append([]string{"--maxforks=2"}, tc.flags...), tc.child)
			clients := []*WSClient{s.Connect("/"), s.Connect("/")}

			// Control: both slots are in use, so a leak would be visible.
			if _, resp, err := s.TryConnect("/", nil); err == nil || resp == nil || resp.StatusCode != http.StatusTooManyRequests {
				t.Fatalf("control: third client should get 429, got resp=%v err=%v", resp, err)
			}
			for _, ws := range clients {
				tc.send(ws)
			}
			time.Sleep(300 * time.Millisecond) // let the relay reach the blocked write
			for _, ws := range clients {
				tc.disconnect(ws)
			}
			waitForFreeSlot(t, s, 10*time.Second)
		})
	}
}

// TestSlotReleaseHonorsCloseMs: --closems is how long input already sent
// stays deliverable once the client has gone. A child that starts reading
// inside that window gets every byte of it.
func TestSlotReleaseHonorsCloseMs(t *testing.T) {
	for _, tc := range []struct {
		name     string
		messages int
	}{
		{"one message", 1},
		{"queued messages", 5},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := filepath.Join(t.TempDir(), "received")
			s := startServerOpts(t, []string{"--closems=8000"}, "slow-sink", "3000", out)
			ws := s.Connect("/")
			for i := 0; i < tc.messages; i++ {
				ws.Send(stuckMessage)
			}
			ws.conn.UnderlyingConn().Close()

			want := tc.messages * (len(stuckMessage) + 1) // text frames gain a newline
			got := 0
			for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
				if fi, err := os.Stat(out); err == nil {
					if got = int(fi.Size()); got == want {
						return
					}
				}
			}
			t.Errorf("child received %d bytes of pending input, want %d", got, want)
		})
	}
}

// TestSlowReaderStillConnectedIsNotCutOff is the twin that must not trigger:
// a child that is slow to read stdin keeps its session for as long as the
// client stays connected, however long the input is stuck. --closems is zero,
// so mistaking the stall for a disconnect would end it almost at once.
func TestSlowReaderStillConnectedIsNotCutOff(t *testing.T) {
	for _, tc := range []struct {
		name  string
		flags []string
	}{
		{"default", nil},
		// The stall is several times the 2x --pingms read deadline.
		{"pingms", []string{"--pingms=300"}},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := startServerOpts(t, tc.flags, "slow-lengths", "4000")
			// Closed by Connect's own cleanup: WSClient.Close writes a frame,
			// which would race with the sending goroutine below.
			ws := s.Connect("/")

			// 3 MB: more than the server reads ahead, so it stops reading the
			// connection and has only its own probes to go on.
			const n = 15
			go func() {
				for i := 0; i < n; i++ {
					if ws.conn.WriteMessage(websocket.TextMessage, []byte(stuckMessage)) != nil {
						return // the reads below report it
					}
				}
			}()
			for i := 0; i < n; i++ {
				got, err := ws.RecvTimeout(15 * time.Second)
				if err != nil {
					t.Fatalf("connected client was cut off after %d of %d replies: %v", i, n, err)
				}
				if got != strconv.Itoa(len(stuckMessage)) {
					t.Errorf("reply %d = %q, want %d", i, got, len(stuckMessage))
				}
			}
		})
	}
}
