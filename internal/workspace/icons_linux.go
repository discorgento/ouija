// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// A terminal reads the fonts of the machine when it starts: one installed after
// that is not drawn, and its icons come out as boxes (Terminator and the other
// VTE terminals do this). So a font counts only if it was there before the
// terminal started.

// shells are the programs between the terminal and ouija: the terminal is the
// first ancestor that is none of them.
var shells = map[string]bool{
	"sh": true, "bash": true, "zsh": true, "fish": true, "dash": true, "ksh": true,
	"tcsh": true, "csh": true, "nu": true, "ouija": true, "sudo": true, "su": true,
	"env": true, "script": true, "login": true,
}

// procStat reads the parent and the start (in clock ticks since the boot) of a
// process, and its name, from /proc.
func procStat(pid int) (ppid int, start uint64, comm string, ok bool) {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, 0, "", false
	}
	return parseStat(string(data))
}

// parseStat reads the line of /proc/<pid>/stat.
func parseStat(s string) (ppid int, start uint64, comm string, ok bool) {
	open, shut := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if open < 0 || shut < open {
		return 0, 0, "", false
	}
	comm = s[open+1 : shut]
	f := strings.Fields(s[shut+1:]) // from the state, the 3rd field of the file
	if len(f) < 20 {
		return 0, 0, "", false
	}
	ppid, err := strconv.Atoi(f[1])
	if err != nil {
		return 0, 0, "", false
	}
	start, err = strconv.ParseUint(f[19], 10, 64)
	return ppid, start, comm, err == nil
}

// terminalProc is the terminal ouija runs in: when it started and its name, when
// they can be told: not under a multiplexer, whose server may have started long
// before.
func terminalProc() (started time.Time, comm string, ok bool) {
	boot := bootTime()
	if boot.IsZero() {
		return time.Time{}, "", false
	}
	pid := os.Getppid()
	for depth := 0; depth < 8 && pid > 1; depth++ {
		ppid, start, name, ok := procStat(pid)
		if !ok {
			return time.Time{}, "", false
		}
		if multiplexer(name) {
			return time.Time{}, "", false
		}
		if !shells[name] {
			const ticks = 100 // the clock ticks a second, on every Linux in use
			return boot.Add(time.Duration(start) * time.Second / ticks), name, true
		}
		pid = ppid
	}
	return time.Time{}, "", false
}

// terminalStart is when the terminal ouija runs in started, when it can be told.
func terminalStart() (time.Time, bool) {
	started, _, ok := terminalProc()
	return started, ok
}

// noFallback are the terminals that draw only the font they were given: a symbol it
// lacks is a box, however many fonts with it the machine has (xterm and the rxvt
// family; the others look in the other fonts for it).
var noFallback = []string{"xterm", "uxterm", "rxvt", "urxvt", "mrxvt", "aterm", "eterm"}

// lacksFallback reports whether the terminal ouija runs in is one of those, so that
// the fonts of the machine say nothing of what it draws.
func lacksFallback() bool {
	_, comm, ok := terminalProc()
	if !ok {
		return false
	}
	c := strings.ToLower(comm)
	for _, p := range noFallback {
		if strings.HasPrefix(c, p) {
			return true
		}
	}
	return false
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

// bootTime is when the system started, from /proc/stat.
func bootTime() time.Time {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}
	}
	for _, l := range strings.Split(string(data), "\n") {
		if v, ok := strings.CutPrefix(l, "btime "); ok {
			if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				return time.Unix(n, 0)
			}
		}
	}
	return time.Time{}
}

// loadedBy reports whether the font file was on the machine when the terminal
// started. When the terminal cannot be told, it is yes.
func loadedBy(file string) bool {
	started, ok := terminalStart()
	return !ok || fileLoadedBy(file, started)
}

// fileLoadedBy reports whether the font file was there when the terminal started
// at started. It goes by the change time of the file, which a copy that keeps the
// date of the original does not fake. A file that cannot be read is not held
// against the font.
func fileLoadedBy(file string, started time.Time) bool {
	fi, err := os.Stat(file)
	if err != nil {
		return true
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return true
	}
	return !time.Unix(int64(st.Ctim.Sec), int64(st.Ctim.Nsec)).After(started)
}
