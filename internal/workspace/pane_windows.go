// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os/exec"
	"syscall"
)

// setControllingTerminal does nothing: ConPTY attaches the process itself.
func setControllingTerminal(*exec.Cmd) {}

// groups has none: the program is ended by killing it.
func (*Pane) groups() []int { return nil }

// signalGroups does nothing: there are no groups or hangup to send.
func (*Pane) signalGroups([]int, syscall.Signal) {}
