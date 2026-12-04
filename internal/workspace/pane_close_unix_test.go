// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package workspace

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// alive reports whether the process pid still runs; a zombie, left for whoever
// adopts it to reap, does not count.
func alive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	state, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && !strings.HasPrefix(strings.TrimSpace(string(state)), "Z")
}

// Closing a pane ends what runs in it, a program that ignores the hangup
// included, and does not wait for it longer than the grace it gives.
func TestCloseEndsWhatIgnoresTheHangup(t *testing.T) {
	if _, err := exec.LookPath("ps"); err != nil {
		t.Skip("needs ps")
	}
	p := startPane(t, "sh", "-c", `trap "" HUP; (trap "" HUP; exec sleep 300) & echo pid=$!; wait`)
	pidText := regexp.MustCompile(`pid=(\d+)`)
	waitScreen(t, p, func(s string) bool { return pidText.MatchString(s) })
	pid, _ := strconv.Atoi(pidText.FindStringSubmatch(screen(p))[1])
	if !alive(pid) {
		t.Fatal("the child is not running before the close")
	}
	start := time.Now()
	p.Close()
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("closing took %v", took)
	}
	for deadline := time.Now().Add(2 * time.Second); alive(pid); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatal("the child outlived the pane")
		}
	}
}
