// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
)

// Scroller is what a scrollbar shows and moves: a screen with a history behind
// it, which can be scrolled back through.
type Scroller interface {
	Behind() int   // how many lines the screen can go back through
	Scrolled() int // how many lines back it is
	Roll(n int) bool
}

// Thumb is where the bar of a screen h lines high is drawn, for history lines
// behind it and back of them scrolled to: the line it starts at and how many it
// takes, which is more than one and in proportion to what is in sight. A screen
// with no history has none.
func Thumb(history, back, h int) (at, size int, ok bool) {
	if history <= 0 || h <= 0 {
		return 0, 0, false
	}
	size = min(max(h*h/(history+h), 1), h)
	if h == size {
		return 0, size, true
	}
	back = max(min(back, history), 0)
	return (history - back) * (h - size) / history, size, true
}

// Back is how many lines up the screen is for the mouse at line row of a screen
// h lines high: the bar goes where the mouse is, by its middle.
func Back(history, h, row int) int {
	_, size, ok := Thumb(history, 0, h)
	if !ok || h == size {
		return 0
	}
	at := max(min(row-size/2, h-size), 0)
	return history - at*history/(h-size)
}

// ScrollCells is the column of cells beside a screen h lines high: the bar drawn
// at the places it covers, and blank where there is no history to show. It is
// muted at the present, amber when scrolled back and violet while held.
func ScrollCells(src Scroller, h int, held bool) []string {
	cells := make([]string, max(h, 0))
	for i := range cells {
		cells[i] = " "
	}
	back := src.Scrolled()
	at, size, ok := Thumb(src.Behind(), back, h)
	if !ok {
		return cells
	}
	style := Paint(theme.Muted)
	if back > 0 {
		style = Paint(theme.Amber)
	}
	if held {
		style = Paint(theme.Violet)
	}
	for y := at; y < at+size && y < h; y++ {
		cells[y] = style.Render("┃")
	}
	return cells
}

// Scrollbar is the bar beside a screen, which the mouse can take and drag. A
// view keeps one for what it scrolls, gives it the mouse, and draws it with
// ScrollCells.
type Scrollbar struct{ held bool }

// Column is the column of the bar: the one right of the screen.
func (Scrollbar) Column(screen Rect) Rect {
	return Rect{X: screen.X + screen.W, Y: screen.Y, W: 1, H: screen.H}
}

// Grab takes the bar if the click is on it, scrolls to where it is, and says
// so. A screen with no history has no bar to take.
func (s *Scrollbar) Grab(src Scroller, screen Rect, m tea.Mouse) bool {
	if src.Behind() == 0 || !s.Column(screen).Has(m.X, m.Y) {
		return false
	}
	s.held = true
	s.Drag(src, screen, m)
	return true
}

// Drag scrolls to where the mouse is, along the bar.
func (s *Scrollbar) Drag(src Scroller, screen Rect, m tea.Mouse) {
	row := max(min(m.Y-screen.Y, screen.H-1), 0)
	src.Roll(Back(src.Behind(), screen.H, row) - src.Scrolled())
}

// Held reports whether the mouse holds the bar.
func (s *Scrollbar) Held() bool { return s.held }

// Release lets go of the bar.
func (s *Scrollbar) Release() { s.held = false }
