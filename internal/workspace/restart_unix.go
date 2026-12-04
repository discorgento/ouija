// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package workspace

import (
	"os"
	"syscall"
)

// canRestart reports whether ouija can start itself again in place.
const canRestart = true

// restartSelf replaces this process with the ouija at exe, run as this one was.
func restartSelf(exe string) error { return syscall.Exec(exe, os.Args, os.Environ()) }
