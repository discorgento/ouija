// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// barDrag is a terminal whose scrollbar is held, until the button is let go.
type barDrag struct {
	term   *terminal
	screen Rect
	bar    ui.Scrollbar
}

// scrollbar is the column of cells beside the screen of term, blank where the
// terminal has no history to show.
func (w *workspace) scrollbar(term *terminal, h int) []string {
	src, ok := term.pane.(ui.Scroller)
	if !ok {
		return ui.ScrollCells(noScroll{}, h, false)
	}
	return ui.ScrollCells(src, h, w.bar != nil && w.bar.term == term)
}

// noScroll is a pane with nothing to scroll through.
type noScroll struct{}

func (noScroll) Behind() int   { return 0 }
func (noScroll) Scrolled() int { return 0 }
func (noScroll) Roll(int) bool { return false }

// grabBar takes the scrollbar of terminal i of t under a click, scrolls to where
// it is, and reports whether there was one to take. A terminal with no history,
// or on the whole screen, has none.
func (w *workspace) grabBar(t *tab, i int, box Rect, m tea.Mouse) bool {
	term := t.terms[i]
	src, ok := term.pane.(ui.Scroller)
	if !ok {
		return false
	}
	drag := &barDrag{term: term, screen: inside(box)}
	if !drag.bar.Grab(src, drag.screen, m) {
		return false
	}
	w.bar = drag
	return true
}

// barMouse follows the mouse while the scrollbar is held, and reports whether msg
// was part of that.
func (w *workspace) barMouse(msg tea.MouseMsg) bool {
	if w.bar == nil {
		return false
	}
	m := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg: // it goes on
		return false
	case tea.MouseReleaseMsg:
		w.bar = nil
		return true
	case tea.MouseMotionMsg:
		if src, ok := w.bar.term.pane.(ui.Scroller); ok && m.Button == tea.MouseLeft {
			w.bar.bar.Drag(src, w.bar.screen, m)
			return true
		}
	}
	w.bar = nil // the release did not reach ouija
	return false
}
