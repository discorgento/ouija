package workspace

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The mouse pointer turns into a hand over what is clicked on its own: the flag
// and the × of a card or a tab, the button of a new project, the one that hides
// the sidebar or shows it again. A terminal that does not know the
// sequence ignores it.
const (
	handPointer    = "pointer"
	defaultPointer = "default"
)

// onIcon reports whether the cell at x, y is one of those.
func (w *workspace) onIcon(x, y int) bool {
	a := w.layout()
	switch p := w.selected(); {
	case a.side.has(x, y):
		if y == buttonRow || y == logoRow && x >= a.side.W-closeWidth-1 {
			return true
		}
		s := w.sidebarRows()
		project := s.first + (y-listRow)/cardRows
		if searchButton(a.side.W).has(x, y) || w.muteButton(a.side.W).has(x, y) {
			return true
		}
		if y < listRow || project >= s.first+s.count {
			return false
		}
		top := listRow + (project-s.first)*cardRows
		return pinButton(a.side.W, top).has(x, y) || deleteButton(a.side.W, top).has(x, y)
	case w.collapsed && y == a.tabs.Y && x >= a.tabs.X && x <= a.tabs.X+w.expanderWidth():
		return true
	case p == nil:
		_, button, _ := w.welcome()
		return button.has(x, y)
	case a.tabs.has(x, y):
		for _, l := range w.tabLabels(p) {
			end := l.x + l.width()
			onPair := l.tab >= 0 && y == a.tabs.Y && (x == end-4 || x == end-2)
			onReopen := l.tab == reopenTab && (Rect{l.x, a.tabs.Y, l.width(), 1}).has(x, y)
			if onPair || onReopen {
				return true
			}
		}
	}
	return false
}

// pointer changes the shape of the mouse pointer when it comes onto an icon or
// leaves it, and does nothing otherwise.
func (w *workspace) pointer(m tea.Mouse) tea.Cmd {
	shape := defaultPointer
	if w.dialog == nil && !w.help && w.held == nil && w.onIcon(m.X, m.Y) {
		shape = handPointer
	}
	if shape == w.shape || shape == defaultPointer && w.shape == "" {
		return nil
	}
	w.shape = shape
	return tea.Raw(ansi.SetPointerShape(shape))
}
