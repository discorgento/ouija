// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"image/color"

	"github.com/discorgento/ouija/internal/theme"
)

// Icons are the symbols a tool draws with: those the terminal can show.
type Icons struct {
	// Nerd says the terminal draws the Nerd Font symbols, for a plugin that
	// brings its own.
	Nerd                      bool
	Close, Back, Find, Branch string
	Files, Dir, Doc           string
	// Changes is the mark of the repository, and the boxes say what of it the
	// next commit takes.
	Changes, Checked, Partial, Unchecked string
	// Liber is the mark of a tab's page of notes.
	Liber string
	// Heart is one cell wide in the terminal, for the credit.
	Heart string
}

// Look is how things are drawn in this terminal, and where the mouse is.
type Look struct {
	Icons Icons
	Round bool // pills have round ends
	Mouse Rect // empty with the mouse away
}

// Hovered reports whether the mouse is over r.
func (l Look) Hovered(r Rect) bool { return l.Mouse.W > 0 && r.Has(l.Mouse.X, l.Mouse.Y) }

// Pill paints s, which starts and ends with a space, on bg. Where the terminal
// can, those two cells round its ends.
func (l Look) Pill(s string, fg, bg color.Color) string {
	if !l.Round || len(s) < 2 {
		return Ink(fg, bg).Bold(true).Render(s)
	}
	return Paint(bg).Render(LeftCap) + Ink(fg, bg).Bold(true).Render(s[1:len(s)-1]) + Paint(bg).Render(RightCap)
}

// Cross draws the × at r, red under the mouse.
func (l Look) Cross(r Rect, bg color.Color) string {
	label := " " + l.Icons.Close + " "
	if l.Hovered(r) {
		return Ink(theme.Red, bg).Bold(true).Render(label)
	}
	return Ink(theme.Gray, bg).Render(label)
}
