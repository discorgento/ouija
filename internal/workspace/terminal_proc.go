// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"time"
)

// shells are the programs between the terminal and ouija: the terminal is the
// first ancestor that is none of them.
var shells = map[string]bool{
	"sh": true, "bash": true, "zsh": true, "fish": true, "dash": true, "ksh": true,
	"tcsh": true, "csh": true, "nu": true, "ouija": true, "sudo": true, "su": true,
	"env": true, "script": true, "login": true,
}

// findTerminal is the terminal above the process pid: the first of its ancestors that
// is not a shell, by what stat says of each (its parent, its start and its name). It
// cannot be told under a multiplexer, whose server may have started long before.
func findTerminal(pid int, stat func(pid int) (ppid int, started time.Time, comm string, ok bool)) (time.Time, string, bool) {
	for depth := 0; depth < 8 && pid > 1; depth++ {
		ppid, started, name, ok := stat(pid)
		if !ok || multiplexer(name) {
			return time.Time{}, "", false
		}
		if !shells[name] {
			return started, name, true
		}
		pid = ppid
	}
	return time.Time{}, "", false
}

// multiplexer reports whether the process is a session manager, whose server may have
// started long before the terminal that shows it, or the system itself.
func multiplexer(comm string) bool {
	c := strings.ToLower(comm)
	for _, p := range []string{"tmux", "screen", "zellij", "abduco", "dtach", "mosh", "systemd", "init"} {
		if strings.HasPrefix(c, p) {
			return true
		}
	}
	return false
}
