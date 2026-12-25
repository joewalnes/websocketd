// Copyright 2013 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import "time"

type Endpoint interface {
	StartReading()
	Terminate()
	Output() chan []byte
	Send([]byte) bool
}

// hangUpNotifier is implemented by endpoints that can tell their remote side
// has gone away before their Output channel closes. Output closes only once
// everything read so far has been accepted, so on its own it cannot report a
// disconnect while the other endpoint is refusing to accept anything.
//
// It is separate from Endpoint, and optional, so that implementations of
// Endpoint outside this package keep compiling.
type hangUpNotifier interface {
	hungUp() <-chan struct{}
}

// graceful is implemented by endpoints that want pending input to stay
// deliverable for a while after the side that sent it has gone.
type graceful interface {
	inputGrace() time.Duration
}

// PipeEndpoints connects two endpoints bidirectionally. Each direction
// runs in its own goroutine so a blocking Send in one direction does not
// stall the other. This prevents deadlocks when both the process's stdin
// and stdout pipes are full simultaneously (e.g., large binary payloads).
//
// Backpressure is natural: if a Send blocks (e.g., pipe buffer full or
// slow WebSocket client), the corresponding direction stalls, which stops
// draining that endpoint's Output channel, which eventually blocks the
// producer. No unbounded buffering occurs.
//
// A stall lasts as long as both sides stay connected. Once one of them hangs
// up, what it already sent gets the receiver's input grace to be delivered,
// and then both endpoints are terminated, which unblocks the stalled Send.
func PipeEndpoints(e1, e2 Endpoint) {
	e1.StartReading()
	e2.StartReading()

	// e1 → e2 (e.g., process stdout → WebSocket messages)
	forwarded1 := forward(e1, e2)
	// e2 → e1 (e.g., WebSocket messages → process stdin)
	forwarded2 := forward(e2, e1)

	// Wait for either direction to finish (channel closed or send failed) or
	// either side to hang up, then terminate both endpoints to clean up
	// whatever is still running.
	select {
	case <-forwarded1:
	case <-forwarded2:
	case <-hungUp(e1):
	case <-hungUp(e2):
	}
	awaitPendingInput(e1, e2, forwarded1)
	awaitPendingInput(e2, e1, forwarded2)

	e1.Terminate()
	e2.Terminate()
	<-forwarded1
	<-forwarded2
}

// forward relays from's output to to in its own goroutine, and returns a
// channel that closes when that direction is finished.
func forward(from, to Endpoint) <-chan struct{} {
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for msg := range from.Output() {
			if !to.Send(msg) {
				return
			}
		}
	}()
	return finished
}

// awaitPendingInput gives input that from sent before hanging up a bounded
// time to reach to. It returns at once if from has not hung up, or has
// nothing left to deliver.
func awaitPendingInput(from, to Endpoint, forwarded <-chan struct{}) {
	select {
	case <-hungUp(from):
	default:
		return
	}
	var grace time.Duration
	if g, ok := to.(graceful); ok {
		grace = g.inputGrace()
	}
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case <-forwarded:
	case <-timer.C:
	}
}

// hungUp returns e's hang-up channel, or nil (which never becomes ready) if e
// does not report hang-ups.
func hungUp(e Endpoint) <-chan struct{} {
	if n, ok := e.(hangUpNotifier); ok {
		return n.hungUp()
	}
	return nil
}
