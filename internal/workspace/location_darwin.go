// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"unsafe"

	"github.com/charmbracelet/x/xpty"
	"golang.org/x/sys/unix"
)

// What the proc_info system call takes and gives to tell a process's folders;
// see <sys/proc_info.h>.
const (
	procInfoPid       = 2 // PROC_INFO_CALL_PIDINFO
	procVnodePathInfo = 9 // PROC_PIDVNODEPATHINFO
	// A proc_vnodepathinfo is the current folder and then the root one, each
	// 152 bytes about it followed by its path.
	pathAt            = 152
	pathRoom          = 1024 // MAXPATHLEN
	vnodePathInfoSize = 2 * (pathAt + pathRoom)
)

// Location returns the name of the command the pane runs in the foreground, if
// it is not the program itself, and a folder: the command's when it is an agent,
// which need not be where the program is, or else the program's. Both are empty
// once the program has ended.
func (p *Pane) Location() (dir, command string) {
	if p.Exited() {
		return "", ""
	}
	shell := p.cmd.Process.Pid
	group := p.Foreground()
	if group <= 0 {
		return folderOf(shell), ""
	}
	info, err := unix.SysctlKinfoProc("kern.proc.pid", group)
	if err != nil {
		return folderOf(shell), ""
	}
	args, _ := unix.SysctlRaw("kern.procargs2", group) // without them, the name serves
	command = commandName(unix.ByteSliceToString(info.Proc.P_comm[:]), procArgs(args))
	if isAgentName(command) {
		return folderOf(group), command
	}
	return folderOf(shell), command
}

// folderOf is the current folder of a process, or "" when it cannot be read.
func folderOf(pid int) string {
	var info [vnodePathInfoSize]byte
	n, _, errno := unix.Syscall6(unix.SYS_PROC_INFO, procInfoPid, uintptr(pid), procVnodePathInfo, 0,
		uintptr(unsafe.Pointer(&info[0])), vnodePathInfoSize)
	if errno != 0 || n != vnodePathInfoSize {
		return ""
	}
	return unix.ByteSliceToString(info[pathAt : pathAt+pathRoom])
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

// seesCommands reports whether what runs in a terminal can be told: the foreground command tells it.
func seesCommands() bool { return true }
