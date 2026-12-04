// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// standInEnv tells a copy of this test binary, named after an agent, to be one.
const standInEnv = "OUIJA_TEST_STAND_IN"

// TestStandIn is no test: it is what the copy runs, for long enough to be seen.
func TestStandIn(t *testing.T) {
	if os.Getenv(standInEnv) == "" {
		t.Skip("what other tests start as an agent")
	}
	time.Sleep(20 * time.Second)
}

func sameDir(a, b string) bool {
	x, errX := os.Stat(a)
	y, errY := os.Stat(b)
	return errX == nil && errY == nil && os.SameFile(x, y)
}

// standIn copies this test binary to a file named after an agent.
func standIn(t *testing.T, name string) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	from, err := os.Open(self)
	if err != nil {
		t.Fatal(err)
	}
	defer from.Close()
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(t.TempDir(), name)
	to, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o700)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(to, from)
	if closed := to.Close(); err != nil || closed != nil {
		t.Fatal(err, closed)
	}
	return path
}

// An agent is started again in its own folder, which need not be the shell's.
// Each system reads it in its own way, so this runs on all of them.
func TestPaneFollowsTheAgentsFolder(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		t.Skip("the folder is not followed here")
	}
	codex := standIn(t, "codex")
	shellDir, agentDir := t.TempDir(), t.TempDir()
	t.Setenv(standInEnv, "1")
	const only = "-test.run=TestStandIn"
	argv := []string{"bash", "--norc", "--noprofile", "-i"}
	if runtime.GOOS == "windows" {
		argv = []string{"cmd.exe", "/c", "start", "/b", "/wait", "/d", agentDir, codex, only}
	}
	p, err := StartPane(argv, shellDir, 80, 24, make(chan struct{}, 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	// It ends before its folder and its file are removed.
	t.Cleanup(func() {
		if pid := p.Foreground(); pid > 0 {
			if agent, err := os.FindProcess(pid); err == nil {
				_ = agent.Kill()
				_, _ = agent.Wait() // fails where it is not a child; that is fine
			}
		}
	})
	if runtime.GOOS != "windows" {
		enter(p, "(cd '"+agentDir+"' && exec '"+codex+"' "+only+")")
	}

	var at, command string
	for deadline := time.Now().Add(10 * time.Second); command != "codex" || !sameDir(at, agentDir); time.Sleep(50 * time.Millisecond) {
		if at, command = p.Location(); time.Now().After(deadline) {
			t.Fatalf("location = %q, %q, want %q, codex; screen:\n%s", at, command, agentDir, screen(p))
		}
	}
	if p.Foreground() <= 0 {
		t.Error("no process for the agent")
	}
}
