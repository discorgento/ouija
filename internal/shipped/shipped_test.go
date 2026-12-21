// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build shipped

// Package shipped checks, before a release reaches anyone, that the built ouija
// opens its workspace on the system it was built for. SHIPPED_OUIJA is the
// binary to open; the release workflow runs this on each system.
package shipped

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/xpty"
)

// screen is what the terminal was sent so far.
type screen struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *screen) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *screen) text() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return ansi.Strip(s.b.String())
}

func TestTheShippedOuijaOpens(t *testing.T) {
	bin := os.Getenv("SHIPPED_OUIJA")
	if bin == "" {
		t.Fatal("SHIPPED_OUIJA must name the ouija to open")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	pty, err := xpty.NewPty(160, 45)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin)
	cmd.Dir = t.TempDir()
	// A home of its own, under every name a system gives it.
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "OUIJA_UPDATE=off",
		"HOME="+home, "USERPROFILE="+home, "APPDATA="+home, "LOCALAPPDATA="+home,
		"XDG_CONFIG_HOME="+home, "XDG_STATE_HOME="+home, "XDG_CACHE_HOME="+home, "XDG_RUNTIME_DIR="+home)
	if err := pty.Start(cmd); err != nil {
		t.Fatal(err)
	}
	var out screen
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := pty.Read(buf)
			_, _ = out.Write(buf[:n])
			if err != nil {
				return
			}
		}
	}()
	exited := make(chan error, 1)
	go func() { exited <- xpty.WaitProcess(t.Context(), cmd) }()
	defer func() {
		_ = cmd.Process.Kill()
		_ = pty.Close()
	}()

	deadline := time.After(time.Minute)
	for !strings.Contains(out.text(), "project") {
		select {
		case err := <-exited:
			t.Fatalf("ouija ended before drawing its workspace: %v\n%s", err, out.text())
		case <-deadline:
			t.Fatalf("no workspace within a minute:\n%q", out.text())
		case <-time.After(200 * time.Millisecond):
		}
	}
	// One that draws a frame and dies is not open.
	select {
	case err := <-exited:
		t.Fatalf("ouija ended after drawing its workspace: %v\n%s", err, out.text())
	case <-time.After(3 * time.Second):
	}
}
