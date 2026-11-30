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
	proc := "/proc/" + strconv.Itoa(p.cmd.Process.Pid)
	dir, _ = os.Readlink(proc + "/cwd")
	stat, err := os.ReadFile(proc + "/stat")
	if err != nil {
		return dir, ""
	}
	// The fields after the name, which is in parentheses and may hold spaces:
	// state, parent, group, session, terminal, foreground group.
	fields := strings.Fields(string(stat[bytes.LastIndexByte(stat, ')')+1:]))
	if len(fields) < 6 || fields[5] == strconv.Itoa(p.cmd.Process.Pid) {
		return dir, ""
	}
	front := "/proc/" + fields[5]
	name, err := os.ReadFile(front + "/comm")
	if err != nil {
		return dir, ""
	}
	args, _ := os.ReadFile(front + "/cmdline")
	return dir, programName(strings.TrimSpace(string(name)), string(args))
}
