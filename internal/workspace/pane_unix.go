// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package workspace

import (
	"os/exec"
	"syscall"
)

// setControllingTerminal makes the pseudo-terminal on the command's stdin its
// controlling terminal, which xpty does not do. Without it a resize sends no
// SIGWINCH, ctrl+c sends no SIGINT and /dev/tty is still ouija's terminal.
func setControllingTerminal(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
}

// groups are the process groups of the pane: the shell's, and the one that runs
// in the foreground, which a shell with job control makes for each command. A
// program that ignores the hangup, or a job the shell does not pass it to, would
// otherwise outlive the pane. They are taken while the shell runs, as a number
// is not a group's once nothing is left in it.
func (p *Pane) groups() []int {
	groups := []int{p.cmd.Process.Pid}
	if front := p.Foreground(); front > 1 && front != groups[0] {
		groups = append(groups, front)
	}
	return groups
}

// signalGroups sends sig to each of groups; one that is gone is no error.
func (p *Pane) signalGroups(groups []int, sig syscall.Signal) {
	for _, g := range groups {
		_ = syscall.Kill(-g, sig)
	}
}
