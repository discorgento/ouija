//go:build !windows

package workspace

import (
	"os/exec"
	"syscall"
)

// setControllingTerminal makes the pseudo-terminal on the command's stdin its
// controlling terminal, which xpty does not do. Without it a resize sends no
// SIGWINCH, ctrl+c sends no SIGINT and /dev/tty is still ouija's terminal.
func setControllingTerminal(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
}
