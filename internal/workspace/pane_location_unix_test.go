// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package workspace

import (
	"path/filepath"
	"testing"
	"time"
)

func TestPaneLocation(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := startPane(t, "bash", "--norc", "--noprofile", "-i")
	enter(p, "cd '"+dir+"'; sleep 30")
	var at, command string
	for deadline := time.Now().Add(3 * time.Second); command != "sleep"; time.Sleep(10 * time.Millisecond) {
		if at, command = p.Location(); time.Now().After(deadline) {
			t.Fatalf("location = %q, %q", at, command)
		}
	}
	if !sameDir(at, dir) {
		t.Errorf("dir = %q, want %q", at, dir)
	}
	p.Close()
	if at, command := p.Location(); at != "" || command != "" {
		t.Errorf("after the end: %q, %q", at, command)
	}
}
