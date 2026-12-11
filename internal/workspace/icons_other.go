// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !linux && !darwin && !windows

package workspace

import (
	"os"
	"time"
)

// loadedBy: only Linux terminals are asked about their fonts (fontHas), so
// nowhere else is this asked.
func loadedBy(string) bool { return true }

// lacksFallback: only Linux terminals are asked about their fonts.
func lacksFallback() bool { return false }

// terminalProc: only Linux terminals are guessed at, and told apart, by their
// process; elsewhere there is nothing to guess.
func terminalProc() (started time.Time, comm string, ok bool) { return time.Time{}, "", false }

// fontTerminal: ouija sets the font of no terminal here.
func fontTerminal() (started time.Time, ok bool) { return time.Time{}, false }

func fileTime(fi os.FileInfo) time.Time { return fi.ModTime() }

// inWindowsTerminal: there is none here.
func inWindowsTerminal() bool { return false }
