// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// loadedBy: only Linux terminals are asked about the fonts of the machine.
func loadedBy(string) bool { return true }

// lacksFallback: only Linux terminals are asked about their fonts.
func lacksFallback() bool { return false }

// terminalProc is the terminal ouija runs in: when it started and its name, when they
// can be told (see findTerminal).
func terminalProc() (started time.Time, comm string, ok bool) {
	const noTTY = -1
	own := int32(noTTY)
	if p, err := unix.SysctlKinfoProc("kern.proc.pid", os.Getpid()); err == nil {
		own = p.Eproc.Tdev
	}
	return findTerminal(os.Getppid(), func(pid int) (ancestor, bool) {
		p, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
		if err != nil || int(p.Proc.P_pid) != pid {
			return ancestor{}, false
		}
		at := p.Proc.P_starttime
		return ancestor{
			parent: int(p.Eproc.Ppid), started: time.Unix(int64(at.Sec), int64(at.Usec)*1000),
			name: unix.ByteSliceToString(p.Proc.P_comm[:]), inside: own != noTTY && p.Eproc.Tdev == own,
		}, true
	})
}

// inWindowsTerminal: there is none on a Mac.
func inWindowsTerminal() bool { return false }

// fontTerminal is the terminal whose font ouija can look at: Terminal.app or iTerm2 (its
// sessions may run under a server of its own, iTermServer), and not another one that was
// started from it and got its variables.
func fontTerminal() (started time.Time, ok bool) {
	started, comm, ok := terminalProc()
	want := "Terminal"
	if os.Getenv("TERM_PROGRAM") == "iTerm.app" {
		want = "iTerm"
	}
	return started, ok && strings.HasPrefix(comm, want)
}

// fileTime is when the file came to be where it is: its change time, which a copy that
// keeps the date of the original does not fake.
func fileTime(fi os.FileInfo) time.Time {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return time.Unix(st.Ctimespec.Unix())
	}
	return fi.ModTime()
}
