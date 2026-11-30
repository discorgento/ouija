package workspace

import (
	"github.com/charmbracelet/x/xpty"
	"golang.org/x/sys/unix"
)

// Location returns the name of the command the pane runs in the foreground, if
// it is not the program itself. The folder is not followed on macOS.
func (p *Pane) Location() (dir, command string) {
	group := p.Foreground()
	if group <= 0 {
		return "", ""
	}
	info, err := unix.SysctlKinfoProc("kern.proc.pid", group)
	if err != nil {
		return "", ""
	}
	args, _ := unix.SysctlRaw("kern.procargs2", group) // without them, the name serves
	return "", commandName(unix.ByteSliceToString(info.Proc.P_comm[:]), procArgs(args))
}

// Foreground is the process group the terminal says is in the foreground, or 0
// when it is the program itself.
func (p *Pane) Foreground() int {
	terminal, ok := p.pty.(*xpty.UnixPty)
	if !ok || p.Exited() {
		return 0
	}
	var group int
	var ioctlErr error
	err := terminal.Control(func(fd uintptr) {
		group, ioctlErr = unix.IoctlGetInt(int(fd), unix.TIOCGPGRP)
	})
	if err != nil || ioctlErr != nil || group <= 0 || group == p.cmd.Process.Pid {
		return 0
	}
	return group
}
