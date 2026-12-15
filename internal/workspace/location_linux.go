// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"bytes"
	"os"
	"strconv"
	"strings"
)

// Location returns the name of the command the pane runs in the foreground, if
// it is not the program itself, and a folder: the command's when it is an agent,
// which need not be where the program is, or else the program's. Both come from
// /proc, and are empty once the program has ended.
func (p *Pane) Location() (dir, command string) {
	if p.Exited() {
		return "", ""
	}
	shell := p.cmd.Process.Pid
	front := p.Foreground()
	if front <= 0 {
		return folderOf(shell), ""
	}
	proc := "/proc/" + strconv.Itoa(front)
	name, err := os.ReadFile(proc + "/comm")
	if err != nil {
		return folderOf(shell), ""
	}
	args, _ := os.ReadFile(proc + "/cmdline")
	command = programName(strings.TrimSpace(string(name)), string(args))
	if isAgentName(command) {
		return folderOf(front), command
	}
	return folderOf(shell), command
}

// folderOf is the current folder of a process, or "" when it cannot be read.
func folderOf(pid int) string {
	dir, _ := os.Readlink("/proc/" + strconv.Itoa(pid) + "/cwd")
	return dir
}

// Foreground is the process the pane runs in the foreground, or 0 when it is the
// program itself.
func (p *Pane) Foreground() int {
	if p.Exited() {
		return 0
	}
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(p.cmd.Process.Pid) + "/stat")
	if err != nil {
		return 0
	}
	// The fields after the name, which is in parentheses and may hold spaces:
	// state, parent, group, session, terminal, foreground group.
	fields := strings.Fields(string(stat[bytes.LastIndexByte(stat, ')')+1:]))
	if len(fields) < 6 {
		return 0
	}
	if front, err := strconv.Atoi(fields[5]); err == nil && front != p.cmd.Process.Pid {
		return front
	}
	return 0
}

// seesCommands reports whether what runs in a terminal can be told: the foreground command tells it.
func seesCommands() bool { return true }
