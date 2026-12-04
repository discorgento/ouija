// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"
	"time"
)

func TestPaneLocationOnWindows(t *testing.T) {
	dir := t.TempDir()
	p, err := StartPane([]string{"cmd.exe", "/c", "ping -n 30 127.0.0.1"}, dir, 80, 24,
		make(chan struct{}, 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	var at, command string
	for deadline := time.Now().Add(10 * time.Second); command != "ping"; time.Sleep(100 * time.Millisecond) {
		if at, command = p.Location(); time.Now().After(deadline) {
			t.Fatalf("command = %q", command)
		}
	}
	if !sameDir(at, dir) {
		t.Errorf("dir = %q, want %q", at, dir)
	}
	if pid := p.Foreground(); pid != 0 {
		t.Errorf("process %d of an agent, with none", pid)
	}
}
