// Copyright 2013 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// maxReadAhead bounds the messages held in memory for a process that is not
// accepting input. Reading ahead is what lets a disconnect be seen from behind
// messages that are still waiting. 1 MiB is the default --maxframesize, so by
// default a session holds at most about one more message than it otherwise
// would. A single message larger than this is still accepted, alone.
const maxReadAhead = 1 << 20

// messageOverhead is charged against maxReadAhead for each message on top of
// its length, so a flood of tiny messages cannot cost many times the limit.
const messageOverhead = 64

// stallProbeInterval is how long the read-ahead must stay full before the
// endpoint starts probing whether the client is still there, and how often it
// probes after that. The first write to a client that has gone only provokes a
// TCP reset; it is the next one that fails, so a disconnect is noticed within
// about three intervals.
const stallProbeInterval = time.Second

type WebSocketEndpoint struct {
	ws           *websocket.Conn
	output       chan []byte
	done         chan struct{}
	doneOnce     sync.Once
	gone         chan struct{} // closed once the client is known to have disconnected
	goneOnce     sync.Once
	log          *LogScope
	mtype        int
	pingInterval time.Duration
	readDeadline time.Time // owned by the readFrames goroutine; unused without pingInterval

	mu           sync.Mutex
	pending      [][]byte      // read but not yet accepted from output
	pendingBytes int           // cost of pending, including the message being offered
	readDone     bool          // readFrames has finished; nothing more will be added
	arrived      chan struct{} // capacity 1: pending or readDone changed
	freed        chan struct{} // capacity 1: pendingBytes went down

	stalled   atomic.Bool // the read-ahead is full, so nothing is reading ws
	probeOnce sync.Once
}

func NewWebSocketEndpoint(ws *websocket.Conn, bin bool, log *LogScope, pingInterval time.Duration, maxFrameSize int64) *WebSocketEndpoint {
	endpoint := &WebSocketEndpoint{
		ws:           ws,
		output:       make(chan []byte),
		done:         make(chan struct{}),
		gone:         make(chan struct{}),
		arrived:      make(chan struct{}, 1),
		freed:        make(chan struct{}, 1),
		log:          log,
		mtype:        websocket.TextMessage,
		pingInterval: pingInterval,
	}
	if bin {
		endpoint.mtype = websocket.BinaryMessage
	}
	// Bound how much a single client can buffer in memory. When exceeded,
	// gorilla returns ErrReadLimit from NextReader and closes the connection
	// with 1009 (message too big). Zero leaves gorilla's default: unlimited.
	if maxFrameSize > 0 {
		ws.SetReadLimit(maxFrameSize)
	}
	return endpoint
}

func (we *WebSocketEndpoint) Terminate() {
	// Unblock readFrames waiting for room and deliverFrames parked on the
	// output channel send; closing the connection below only unblocks
	// NextReader.
	we.doneOnce.Do(func() { close(we.done) })
	we.ws.Close() // unblocks readFrames goroutine
	we.log.Trace("websocket", "Terminated websocket connection")
}

// hungUp returns a channel that closes when the client disconnects, even if
// messages it sent earlier are still waiting to be accepted from Output.
func (we *WebSocketEndpoint) hungUp() <-chan struct{} {
	return we.gone
}

func (we *WebSocketEndpoint) markGone() {
	we.goneOnce.Do(func() { close(we.gone) })
}

func (we *WebSocketEndpoint) Output() chan []byte {
	return we.output
}

func (we *WebSocketEndpoint) Send(msg []byte) bool {
	w, err := we.ws.NextWriter(we.mtype)
	if err != nil {
		we.log.Trace("websocket", "Cannot send: %s", err)
		we.markGone()
		return false
	}

	_, err = w.Write(msg)
	if cerr := w.Close(); err == nil {
		err = cerr
	}

	if err != nil {
		we.log.Trace("websocket", "Cannot send: %s", err)
		we.markGone()
		return false
	}

	return true
}

func (we *WebSocketEndpoint) StartReading() {
	if we.pingInterval > 0 {
		we.setupPingPong()
	}
	go we.readFrames()
	go we.deliverFrames()
}

// setupPingPong configures ping/pong keepalive to detect dead connections.
// The read deadline is set to 2x the ping interval, and only a received
// pong resets it: gorilla never touches the deadline itself, and nothing
// below resets it on a data frame. A client that keeps sending but ignores
// pings is therefore cut off at 2x the interval just the same as a silent
// one. If the client crashes, no pong arrives, the deadline expires, and
// NextReader returns an error.
//
// Time during which readFrames is not reading does not count against the
// deadline (see enqueue): a pong that arrives then is not lost, only unread.
func (we *WebSocketEndpoint) setupPingPong() {
	readDeadline := we.pingInterval * 2

	// Set initial read deadline
	we.setReadDeadline(time.Now().Add(readDeadline))

	// When we receive a pong, reset the read deadline.
	// gorilla/websocket calls the PongHandler from the reader goroutine
	// (inside NextReader), so this is safe to call without additional locking.
	we.ws.SetPongHandler(func(string) error {
		we.setReadDeadline(time.Now().Add(readDeadline))
		return nil
	})

	// Send pings periodically using WriteControl, which is safe to call
	// concurrently with NextReader (it uses its own write deadline).
	go func() {
		ticker := time.NewTicker(we.pingInterval)
		defer ticker.Stop()
		for range ticker.C {
			if err := we.ws.WriteControl(
				websocket.PingMessage, []byte{}, time.Now().Add(we.pingInterval),
			); err != nil {
				return // connection closed
			}
		}
	}()
}

func (we *WebSocketEndpoint) setReadDeadline(t time.Time) {
	we.readDeadline = t
	we.ws.SetReadDeadline(t)
}

func notify(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

// tryEnqueue adds msg to the read-ahead if there is room for it.
func (we *WebSocketEndpoint) tryEnqueue(msg []byte) bool {
	cost := len(msg) + messageOverhead
	we.mu.Lock()
	defer we.mu.Unlock()
	if we.pendingBytes > 0 && we.pendingBytes+cost > maxReadAhead {
		return false
	}
	we.pending = append(we.pending, msg)
	we.pendingBytes += cost
	notify(we.arrived)
	return true
}

// enqueue adds msg to the read-ahead, waiting as long as it takes for room.
// It returns false if the endpoint was terminated first.
//
// While it waits nothing reads the connection, which is the backpressure a
// slow process is meant to exert, but it also means a disconnect sits unseen
// behind what the client sent before it. After a while probeClient looks for
// it from the writing side instead.
func (we *WebSocketEndpoint) enqueue(msg []byte) bool {
	if we.tryEnqueue(msg) {
		return true
	}
	start := time.Now()
	timer := time.NewTimer(stallProbeInterval)
	defer timer.Stop()
	defer we.stalled.Store(false)
	for {
		select {
		case <-we.freed:
			if !we.tryEnqueue(msg) {
				continue
			}
			if we.pingInterval > 0 {
				we.setReadDeadline(we.readDeadline.Add(time.Since(start)))
			}
			return true
		case <-timer.C:
			we.stalled.Store(true)
			we.probeOnce.Do(func() { go we.probeClient() })
		case <-we.done:
			return false
		}
	}
}

// deliverFrames offers the messages readFrames has read, in order, and closes
// the output channel once the last of them has been accepted.
func (we *WebSocketEndpoint) deliverFrames() {
	defer close(we.output)
	for {
		we.mu.Lock()
		var msg []byte
		waiting := len(we.pending) > 0
		if waiting {
			msg = we.pending[0]
			we.pending[0] = nil // release it once delivered
			we.pending = we.pending[1:]
		}
		finished := !waiting && we.readDone
		we.mu.Unlock()

		if finished {
			return
		}
		if !waiting {
			select {
			case <-we.arrived:
			case <-we.done:
				return
			}
			continue
		}
		select {
		case we.output <- msg:
		case <-we.done:
			return
		}
		we.mu.Lock()
		we.pendingBytes -= len(msg) + messageOverhead
		we.mu.Unlock()
		notify(we.freed)
	}
}

// probeClient watches for the client disconnecting while readFrames is
// stalled, by writing to the connection. Writing to a closed connection fails
// whatever is still unread on it, and whatever the operating system. The reset
// it provokes can discard what the client sent beyond the read-ahead, which is
// why this is the fallback and reading ahead comes first.
//
// The probe is an unsolicited pong, which RFC 6455 section 5.5.3 allows as a
// one-way heartbeat: unlike a ping it asks nothing of the client, so it is
// not the keepalive --pingms controls. It has no write deadline because
// gorilla makes a timed-out write fatal to the connection, and a client that
// is merely slow to read must not be cut off by a probe.
//
// There is one such goroutine per connection, started by the first stall, so
// probes that block on a full socket cannot pile up.
func (we *WebSocketEndpoint) probeClient() {
	ticker := time.NewTicker(stallProbeInterval)
	defer ticker.Stop()
	for {
		if we.stalled.Load() {
			if err := we.ws.WriteControl(websocket.PongMessage, nil, time.Time{}); err != nil {
				we.log.Debug("websocket", "Client disconnected with input pending: %s", err)
				we.markGone()
				return
			}
		}
		select {
		case <-ticker.C:
		case <-we.done:
			return
		}
	}
}

func (we *WebSocketEndpoint) readFrames() {
	defer func() {
		we.mu.Lock()
		we.readDone = true
		we.mu.Unlock()
		notify(we.arrived)
	}()
	for {
		mtype, rd, err := we.ws.NextReader()
		if err != nil {
			we.log.Debug("websocket", "Cannot receive: %s", err)
			we.markGone()
			break
		}
		if mtype != we.mtype {
			we.log.Debug("websocket", "Ignoring message of unexpected type %d (want %d)", mtype, we.mtype)
			continue
		}

		p, err := io.ReadAll(rd)
		if err != nil { // io.ReadAll never returns io.EOF
			we.log.Debug("websocket", "Cannot read received message: %s", err)
			we.markGone()
			break
		}
		if we.mtype == websocket.TextMessage {
			p = append(p, '\n')
		}
		if !we.enqueue(p) {
			return
		}
	}
}
