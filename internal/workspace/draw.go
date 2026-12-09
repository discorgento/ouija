// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"image/color"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// What the workspace draws with is shared with the tools, in package ui.
var (
	paint = ui.Paint
	ink   = ui.Ink
	line  = ui.Line
	tail  = ui.Tail
	fit   = ui.Fit

	highlight = ui.Selected
	border    = ui.Border
	softGreen = ui.Green
)

// closeWidth is the width of " × ", which closes things.
const closeWidth = ui.CloseWidth

func (w *workspace) pill(s string, fg, bg color.Color) string { return w.look().Pill(s, fg, bg) }

// hovered reports whether the mouse is over r.
func (w *workspace) hovered(r Rect) bool { return w.look().Hovered(r) }

// cross draws the × at r, red under the mouse.
func (w *workspace) cross(r Rect, bg color.Color) string { return w.look().Cross(r, bg) }

// overlay draws content in a frame over the screen at r.
func (w *workspace) overlay(rows []string, r Rect, content []string) {
	if r.W >= 4 {
		ui.Paste(rows, r, ui.Frame(content, r.W), w.width)
	}
}
