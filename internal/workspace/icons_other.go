// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !linux

package workspace

import "time"

// loadedBy: only Linux terminals are asked about their fonts (fontHas), so
// nowhere else is this asked.
func loadedBy(string) bool { return true }

// lacksFallback: only Linux terminals are asked about their fonts.
func lacksFallback() bool { return false }

// terminalProc: only Linux terminals are guessed at, and told apart, by their
// process (see iconsFingerprint); elsewhere there is no guess to ask about.
func terminalProc() (started time.Time, comm string, ok bool) { return time.Time{}, "", false }
