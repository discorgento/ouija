package workspace

import (
	"bytes"
	"os"
	"strconv"
	"strings"
)

// Location returns the directory the pane's program is in and the name of the
// command it runs in the foreground, if it is not the program itself. Both come
// from /proc, and are empty once the program has ended.
func (p *Pane) Location() (dir, command string) {
	if p.Exited() {
		return "", ""
	}
	dir, _ = os.Readlink("/proc/" + strconv.Itoa(p.cmd.Process.Pid) + "/cwd")
	front := p.Foreground()
	if front <= 0 {
		return dir, ""
	}
	proc := "/proc/" + strconv.Itoa(front)
	name, err := os.ReadFile(proc + "/comm")
	if err != nil {
		return dir, ""
	}
	args, _ := os.ReadFile(proc + "/cmdline")
	return dir, programName(strings.TrimSpace(string(name)), string(args))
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
