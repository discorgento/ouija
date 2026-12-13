// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import "github.com/discorgento/ouija/internal/workspace/ui"

// The screen is drawn again at each move of the mouse, which mostly changes
// nothing: in a large window the card as it was is shown again, unless the
// mouse went over something else that lights up.

// drawing is the card as last drawn.
type drawing struct {
	lines []string
	over  glow
	area  ui.Rect
	still bool // nothing happened since but the mouse moving on its own
}

// glow is what lights up under the mouse.
type glow struct {
	button, row     int // from 1; 0 is none
	close, back, at bool
}

// lights is what the mouse lights now.
func (p *Card) lights() (l glow) {
	look := p.host.Look()
	m := look.Mouse
	if m.W == 0 {
		return l
	}
	a := p.areas()
	for i, b := range a.actions {
		if b.at.Has(m.X, m.Y) {
			l.button = i + 1
		}
	}
	if a.list.Has(m.X, m.Y) {
		l.row = m.Y - a.list.Y + 1
	}
	l.close, l.back = a.close.Has(m.X, m.Y), a.back.Has(m.X, m.Y)
	l.at = p.plugin.side.On(a.list, a.title, m.X, m.Y)
	return l
}

// Draw is the card, frame included.
func (p *Card) Draw() []string {
	if e := p.plugin.showing; e != nil {
		return e.Draw(p.plugin.Info().Icon(p.host.Look().Icons)+" Files", "")
	}
	over, area := p.lights(), p.host.Area()
	if d := &p.drawn; d.still && d.over == over && d.area == area {
		return d.lines
	}
	p.drawn = drawing{lines: p.draw(), over: over, area: area}
	return p.drawn.lines
}
