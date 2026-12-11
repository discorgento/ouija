// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// A terminal reads the fonts of the machine when it starts: one installed after
// that is not drawn, and its icons come out as boxes (Terminator and the other
// VTE terminals do this). So a font counts only if it was there before the
// terminal started.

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

// terminalProc is the terminal ouija runs in: when it started and its name, when they
// can be told (see findTerminal).
func terminalProc() (started time.Time, comm string, ok bool) {
	boot := bootTime()
	if boot.IsZero() {
		return time.Time{}, "", false
	}
	own, found := procTTY(os.Getpid()), 0
	started, comm, ok = findTerminal(os.Getppid(), func(pid int) (ancestor, bool) {
		found = pid // the last one looked at is the terminal
		ppid, start, name, ok := procStat(pid)
		name = ownName(pid, name)
		const ticks = 100 // the clock ticks a second, on every Linux in use
		return ancestor{
			parent: ppid, started: boot.Add(time.Duration(start) * time.Second / ticks),
			name: name, inside: own != "" && procTTY(pid) == own,
		}, ok
	})
	if ok && !namedAs(comm, fallbackTerminals) && drawsWithVTE(found) {
		comm = vteTerminal
	}
	return started, comm, ok
}

// drawsWithVTE reports whether the process has the VTE library loaded, which draws the
// terminals of GNOME, Xfce, MATE and many more: they all look in the other fonts of the
// machine for a symbol, so one of them needs no name that ouija knows. It is no where
// the process cannot be looked at.
func drawsWithVTE(pid int) bool {
	maps, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/maps")
	return err == nil && strings.Contains(string(maps), "/libvte-")
}

// ownName is the name of the program a process runs, where comm, the one Linux gives it,
// is not it: Debian and Ubuntu open the terminal by the link x-terminal-emulator, which
// is then its name, and a program in Python may have the name of Python. Otherwise it
// is comm.
func ownName(pid int, comm string) string {
	if comm != "x-terminal-emul" && !strings.HasPrefix(comm, "python") {
		return comm
	}
	proc := "/proc/" + strconv.Itoa(pid)
	program, err := os.Readlink(proc + "/exe")
	if err != nil {
		return comm
	}
	if strings.HasPrefix(filepath.Base(program), "python") {
		// The program is the script: the first argument that is not an option.
		args, err := os.ReadFile(proc + "/cmdline")
		if err != nil {
			return comm
		}
		program = ""
		for i, arg := range strings.Split(string(args), "\x00") {
			if i > 0 && arg != "" && !strings.HasPrefix(arg, "-") {
				program = arg
				break
			}
		}
		if !filepath.IsAbs(program) {
			return comm
		}
		if real, err := filepath.EvalSymlinks(program); err == nil {
			program = real
		}
	}
	return filepath.Base(program)
}

// procTTY is the terminal device of a process, as /proc numbers it, or "" for none.
func procTTY(pid int) string {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return ""
	}
	_, rest, _ := strings.Cut(string(data[strings.LastIndexByte(string(data), ')')+1:]), " ")
	f := strings.Fields(rest) // from the state, the 3rd field of the file
	if len(f) < 5 || f[4] == "0" {
		return ""
	}
	return f[4]
}

// inWindowsTerminal: WSL tells it by its variable (iconfont.Detect).
func inWindowsTerminal() bool { return false }

// fontTerminal: ouija sets the font of no terminal on Linux. The one of WSL is Windows
// Terminal, which runs on the other side and cannot be looked at from here.
func fontTerminal() (started time.Time, ok bool) { return time.Time{}, false }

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
// at started. A file that cannot be read is not held against the font.
func fileLoadedBy(file string, started time.Time) bool {
	fi, err := os.Stat(file)
	return err != nil || !fileTime(fi).After(started)
}

// fileTime is when the file came to be where it is: its change time, which a copy that
// keeps the date of the original does not fake.
func fileTime(fi os.FileInfo) time.Time {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return time.Unix(int64(st.Ctim.Sec), int64(st.Ctim.Nsec))
	}
	return fi.ModTime()
}
