// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package ui draws what the workspace and the tools of its toolbar share.
package ui

import (
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

// Rect is a place on the screen, in cells.
type Rect struct{ X, Y, W, H int }

// Has reports whether the cell at x, y is inside r.
func (r Rect) Has(x, y int) bool { return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H }

// Overlaps reports whether r and o share a cell.
func (r Rect) Overlaps(o Rect) bool {
	return r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H
}

// Size is r's size, never smaller than 1×1.
func (r Rect) Size() (w, h int) { return max(r.W, 1), max(r.H, 1) }

// The screen keeps the terminal's own background; these go over it.
var (
	Selected color.Color = lipgloss.Color("#2c2648")
	Border               = lipgloss.Color("#3d3660")
	Green                = lipgloss.Color("#9ece6a")
)

const (
	// CloseWidth is the width of " × ", which closes things.
	CloseWidth = 3
	// Split is the narrowest card that has two parts side by side.
	Split = 90
)

// LockMods are keyboard states, not modifiers: keys match without them.
const LockMods = tea.ModCapsLock | tea.ModNumLock | tea.ModScrollLock

// LeftCap and RightCap are the round ends of a pill, from the Powerline symbols.
const LeftCap, RightCap = "", ""

// Paint is a style of that color, on the terminal's own background.
func Paint(fg color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(onTerminal(fg)) }

// Ink is a style of that color over bg, if there is one.
func Ink(fg, bg color.Color) lipgloss.Style {
	if bg == nil {
		return Paint(fg)
	}
	fg, bg = onFill(fg, bg)
	return lipgloss.NewStyle().Foreground(fg).Background(bg)
}

// Line pads or cuts s to width cells, painting the padding with bg.
func Line(s string, width int, bg color.Color) string {
	s = ansi.Truncate(s, max(width, 0), "")
	return s + Ink(theme.Text, bg).Render(strings.Repeat(" ", max(width-ansi.StringWidth(s), 0)))
}

// Tail cuts the start of s so that it fits width: the end of a path says more.
func Tail(s string, width int) string {
	if over := ansi.StringWidth(s) - max(width, 0); over > 0 {
		return ansi.TruncateLeft(s, over+1, "…")
	}
	return s
}

// OneLine is a name from the disk, safe to print on one line.
func OneLine(s string) string {
	return strings.NewReplacer("\n", " ", "\t", " ").Replace(termsafe.Clean(s))
}

// Fit cuts and pads s to exactly h lines of w cells.
func Fit(s string, w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	out := make([]string, h)
	for i := range out {
		line := ""
		if i < len(lines) {
			line = ansi.Truncate(strings.TrimSuffix(lines[i], "\r"), w, "")
		}
		// The reset keeps a cut line's style out of the border.
		out[i] = line + ansi.ResetStyle + strings.Repeat(" ", max(w-ansi.StringWidth(line), 0))
	}
	return strings.Join(out, "\n")
}
