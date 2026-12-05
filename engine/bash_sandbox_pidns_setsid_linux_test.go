// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build linux

package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/discorgento/ouija/internal/testenv"
)

// A job that leaves the command's process group (setsid, a double fork)
// cannot outlive a confined command either: on Linux the sandbox runs the
// command in a PID namespace of its own, which ends with it.
func TestSandboxedSetsidJobDiesWithTheCommand(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		testenv.Unavailable(t, "setsid not found")
	}
	if !pidNamespaceAvailable() {
		testenv.Unavailable(t, "no unprivileged PID namespaces here: the process group is all there is")
	}
	project, _, run := sandboxFixture(t, DefaultSandbox())
	run(`setsid sh -c 'sleep 1; touch late-setsid' >/dev/null 2>&1 < /dev/null & ` +
		`(sh -c '(sleep 1; touch late-fork) &' &) >/dev/null 2>&1; sleep 0.3; echo started`) // the pause lets setsid run before the group is killed
	time.Sleep(2500 * time.Millisecond)
	for _, f := range []string{"late-setsid", "late-fork"} {
		if _, err := os.Stat(filepath.Join(project, f)); err == nil {
			t.Errorf("a job that left the process group outlived its command and wrote %s", f)
		}
	}
}
