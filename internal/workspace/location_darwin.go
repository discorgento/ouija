package workspace

import (
	"github.com/charmbracelet/x/xpty"
	"golang.org/x/sys/unix"
)

// Location returns the name of the command the pane runs in the foreground, if
// it is not the program itself: the terminal says which process group that is.
// The folder is not followed on macOS.
func (p *Pane) Location() (dir, command string) {
	terminal, ok := p.pty.(*xpty.UnixPty)
	if !ok || p.Exited() {
		return "", ""
	}
	var group int
	var ioctlErr error
	err := terminal.Control(func(fd uintptr) {
		group, ioctlErr = unix.IoctlGetInt(int(fd), unix.TIOCGPGRP)
	})
	if err != nil || ioctlErr != nil || group <= 0 || group == p.cmd.Process.Pid {
		return "", ""
	}
	info, err := unix.SysctlKinfoProc("kern.proc.pid", group)
	if err != nil {
		return "", ""
	}
	args, _ := unix.SysctlRaw("kern.procargs2", group) // without them, the name serves
	return "", commandName(unix.ByteSliceToString(info.Proc.P_comm[:]), procArgs(args))
}
