// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package workspace

import (
	"fmt"
	"os"
	"os/signal"

	"golang.org/x/sys/unix"
)

// tellSizes says "ready", then the size of its terminal, rows then columns,
// each time SIGWINCH says it changed.
func tellSizes() {
	changed := make(chan os.Signal, 1)
	signal.Notify(changed, unix.SIGWINCH)
	fmt.Print("ready\r\n")
	for range changed {
		if ws, err := unix.IoctlGetWinsize(0, unix.TIOCGWINSZ); err == nil {
			fmt.Printf("size %d %d\r\n", ws.Row, ws.Col)
		}
	}
}
