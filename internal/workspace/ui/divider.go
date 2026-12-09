// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
)

// The least a list or what stands beside it may be given, so that neither can be
// dragged out of sight.
const (
	leastList = 20
	leastRest = 30
)

// Divider is the line between the list of a card and what it shows beside it. The
// mouse can take it and move it, like the divider of a split. A card keeps one,
// asks it for the width of its list, and gives it the mouse.
type Divider struct {
	Want int // the width asked for by dragging; 0 leaves it to the card
	held bool
}

// Width is the width of the list: the card's own choice, until the divider is
// moved. inner is what the card has to share.
func (d *Divider) Width(auto, inner int) int {
	if d.Want <= 0 || inner < leastList+leastRest+1 {
		return auto
	}
	return min(max(d.Want, leastList), inner-leastRest-1)
}

// Hit is where the mouse takes the divider: its column, the first after the list,
// and the one on each side, which are blank in a card. A line of one cell is
// too narrow to aim at.
func Hit(list Rect) Rect { return Rect{X: list.X + list.W - 1, Y: list.Y, W: 3, H: list.H} }

// On reports whether the cell x, y is the divider of a list with something beside
// it.
func (d *Divider) On(list, rest Rect, x, y int) bool {
	return list.W > 0 && rest.W > 0 && Hit(list).Has(x, y)
}

// Line is the divider as drawn on a row: thin, and thick and lit when the mouse
// is over it or holds it, which tells where to take it.
func (d *Divider) Line(list Rect, look Look) string {
	if d.held || look.Hovered(Hit(list)) {
		return Paint(theme.Pink).Render("┃")
	}
	return Paint(Border).Render("│")
}

// Take takes the divider if the click is on it, and says so.
func (d *Divider) Take(m tea.Mouse, list, rest Rect) bool {
	d.held = m.Button == tea.MouseLeft && d.On(list, rest, m.X, m.Y)
	return d.held
}

// Held reports whether the mouse is dragging the divider.
func (d *Divider) Held() bool { return d.held }

// Move follows the mouse while the divider is held.
func (d *Divider) Move(m tea.Mouse, list Rect) {
	if d.held && m.Button == tea.MouseLeft {
		d.Want = max(m.X-list.X, 1)
	}
}

// Release lets go of the divider.
func (d *Divider) Release() { d.held = false }

// Reset gives the width back to the card.
func (d *Divider) Reset() { d.Want, d.held = 0, false }
