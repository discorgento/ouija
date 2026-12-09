// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package gitrepo

import (
	"os/exec"
	"syscall"
)

// detach runs cmd with no terminal of its own, so that git, ssh or gpg cannot
// ask for a password over the screen: they fail and say why.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
