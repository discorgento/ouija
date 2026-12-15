// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The mouse pointer turns into a hand over what is clicked on its own: the flag
// and the × of a card or a tab, the button of a new project, the ones that start an agent, the one that hides
// the sidebar or shows it again, and the ones that add a tab, split it or bring
// back one that was closed, the × of a terminal, the buttons of a dialog and the
// items of a tab's menu. A terminal that does not know the sequence ignores it.
const (
	handPointer    = "pointer"
	defaultPointer = "default"
)

// onIcon reports whether the cell at x, y is one of those.
func (w *workspace) onIcon(x, y int) bool {
	if w.dialog != nil { // under a dialog, nothing is clicked on but its own
		return w.onDialogButton(x, y)
	}
	if _, ok := w.pluginAt(x, y); ok && w.tabMenu == nil {
		return true
	}
	if w.tabMenu == nil && (w.creditRect().Has(x, y) || w.feedbackRect().Has(x, y)) {
		return true
	}
	if w.openCard != nil && !w.throughCard(tea.Mouse{X: x, Y: y, Button: tea.MouseLeft}) {
		return w.openCard.Hand(x, y)
	}
	if w.tabMenu != nil { // nor under the menu of a tab: a click away only closes it
		return w.onMenuItem(x, y)
	}
	if w.noticeHand(x, y) || w.limboHand(x, y) {
		return true
	}
	a := w.layout()
	switch p := w.selected(); {
	case w.railShown() && x < railW:
		_, ok := w.railAt(x, y)
		return ok
	case a.side.Has(x, y):
		if y == buttonRow || y == w.logoRow() && x >= a.side.W-closeWidth-1 {
			return true
		}
		s := w.sidebarRows()
		project := s.first + (y-listRow)/cardRows
		if w.searchButton(a.side.W).Has(x, y) || w.muteButton(a.side.W).Has(x, y) || w.soundHit(a.side.W, x, y) {
			return true
		}
		if y < listRow || project >= s.first+s.count {
			return false
		}
		top := listRow + (project-s.first)*cardRows
		return w.cardPin(a.side.W, top).Has(x, y) || deleteButton(a.side.W, top).Has(x, y)
	case w.collapsed && y == w.logoRow() && x < w.expanderWidth():
		return true
	case p == nil:
		_, button, agents := w.welcome()
		return button.Has(x, y) || slices.ContainsFunc(agents, func(a agentButton) bool { return a.place.Has(x, y) })
	case a.tabs.Has(x, y):
		for _, l := range w.tabLabels(p) {
			end := l.x + l.width()
			onPair := l.tab >= 0 && y == a.tabs.Y && (x == w.icons.pinAt(end) || x == end-2)
			button := l.tab == addTab || l.tab == addSplit || l.tab == reopenTab || l.tab == moreLeft || l.tab == moreRight
			onButton := button && (Rect{X: l.x, Y: a.tabs.Y, W: l.width(), H: 1}).Has(x, y)
			if onPair || onButton {
				return true
			}
		}
	}
	// The × in the header of a terminal closes it.
	if p := w.selected(); p != nil && p.current() != nil {
		for _, box := range w.boxes(p.current()) {
			if headerButton(box).Has(x, y) {
				return true
			}
		}
	}
	return false
}

// onDialogButton reports whether the cell at x, y is a button of the dialog, or
// a row of the list it picks from.
func (w *workspace) onDialogButton(x, y int) bool {
	box, yes, no := w.dialogLayout()
	if yes.Has(x, y) || no.Has(x, y) {
		return true
	}
	p := w.dialog.pick
	if p == nil {
		return false
	}
	i := y - box.Y - pickRow
	return i >= 0 && i < p.rows && p.first+i < len(p.shown) && x > box.X && x < box.X+box.W-1
}

// pointer changes the shape of the mouse pointer when it comes onto an icon or
// leaves it, and does nothing otherwise.
func (w *workspace) pointer(m tea.Mouse) tea.Cmd {
	shape := defaultPointer
	switch {
	case w.sizing != nil:
		shape = w.sizing.shape()
	case w.agentSizing:
		shape = "row-resize"
	case w.help || w.held != nil:
	case w.onIcon(m.X, m.Y):
		shape = handPointer
	case w.dialog == nil && w.tabMenu == nil && !w.cardOpen():
		if d := w.dividerAt(m.X, m.Y); d != nil {
			shape = d.shape()
		}
		if w.agentRule().Has(m.X, m.Y) {
			shape = "row-resize"
		}
	}
	if shape == w.shape || shape == defaultPointer && w.shape == "" {
		return nil
	}
	w.shape = shape
	return tea.Raw(ansi.SetPointerShape(shape))
}
