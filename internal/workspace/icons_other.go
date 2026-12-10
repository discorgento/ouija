// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !linux

package workspace

// loadedBy: only Linux terminals are asked about their fonts (fontHas), so
// nowhere else is this asked.
func loadedBy(string) bool { return true }

// lacksFallback: only Linux terminals are asked about their fonts.
func lacksFallback() bool { return false }
