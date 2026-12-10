// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"time"
)

// shells are programs that are never the terminal, even on a terminal device of their own
// (sudo and script make one).
var shells = map[string]bool{
	"sh": true, "bash": true, "zsh": true, "fish": true, "dash": true, "ksh": true,
	"tcsh": true, "csh": true, "nu": true, "ouija": true, "sudo": true, "su": true,
	"env": true, "script": true, "login": true,
}

// ancestor is what findTerminal looks at of a process above ouija.
type ancestor struct {
	parent  int
	started time.Time
	name    string
	inside  bool // it is on the same terminal device as ouija: it runs in the terminal
}

// findTerminal is the terminal above the process pid: the first of its ancestors that
// does not run in it, as a shell does, or a script or any program that started ouija. It
// cannot be told under a multiplexer, whose server may have started long before.
func findTerminal(pid int, look func(pid int) (ancestor, bool)) (started time.Time, name string, ok bool) {
	for depth := 0; depth < 16 && pid > 1; depth++ {
		p, ok := look(pid)
		if !ok || multiplexer(p.name) {
			return time.Time{}, "", false
		}
		if !p.inside && !shells[p.name] {
			return p.started, p.name, true
		}
		pid = p.parent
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
