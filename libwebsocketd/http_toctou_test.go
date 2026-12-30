// Copyright 2026 Joe Walnes and the websocketd team.
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libwebsocketd

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// swapAtOpenFS hands back a handle to a different file for one name, leaving
// the path on disk untouched.
//
// That is the observable shape of a symlink repointed between
// boundedDir.Open's os.Open and the boundary check that follows it. The
// check resolves the path a second time, from the string rather than from
// the descriptor, so it can pass for a file the caller is not holding. The
// response body comes from the handle, so the handle is what has to be
// inside the boundary. Driving the seam directly makes the race
// deterministic: no timing, no attacker process, same outcome.
type swapAtOpenFS struct {
	real   http.FileSystem
	name   string
	handTo string
}

func (s swapAtOpenFS) Open(name string) (http.File, error) {
	if name == s.name {
		return os.Open(s.handTo)
	}
	return s.real.Open(name)
}

func TestBoundedDirRefusesHandleThatIsNotTheCheckedFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "page.html"), []byte("inside"), 0o644); err != nil {
		t.Fatalf("writing the in-boundary file: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("SECRET"), 0o644); err != nil {
		t.Fatalf("writing the out-of-boundary file: %v", err)
	}

	d := boundedDir{
		root: root,
		fs:   swapAtOpenFS{real: http.Dir(root), name: "/page.html", handTo: outside},
	}

	f, err := d.Open("/page.html")
	if err == nil {
		body, _ := io.ReadAll(f)
		f.Close()
		t.Fatalf("served a handle to a file outside the boundary: body %q, want a refusal", body)
	}
	if !os.IsNotExist(err) {
		t.Fatalf("Open returned %v, want a not-exist refusal", err)
	}
}

// TestBoundedDirStillServesTheOrdinaryCase is the positive control for the
// test above: the same fixture without the swap must still be served, so a
// refusal that reaches everything cannot pass for a fix.
func TestBoundedDirStillServesTheOrdinaryCase(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "page.html"), []byte("inside"), 0o644); err != nil {
		t.Fatalf("writing the in-boundary file: %v", err)
	}

	d := boundedDir{root: root, fs: http.Dir(root)}

	f, err := d.Open("/page.html")
	if err != nil {
		t.Fatalf("Open refused an ordinary in-boundary file: %v", err)
	}
	defer f.Close()
	body, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("reading the served file: %v", err)
	}
	if string(body) != "inside" {
		t.Fatalf("served %q, want %q", body, "inside")
	}
}
