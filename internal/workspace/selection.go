// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

// Dragging over a terminal selects its text, and releasing copies it: the
// terminal ouija runs in knows nothing about the panes, so its own selection
// would take the sidebar and the borders along.

// textPane is a pane that can tell whether its program asked for the mouse.
type textPane interface {
	TakesMouse() bool
}

// selectable reports whether dragging over t selects its text. A program that
// asked for the mouse keeps it, unless it is an agent: copying from its chat
// comes first, and it still gets the clicks.
func selectable(t *terminal) bool {
	if keepsDrag(t) {
		return false
	}
	if isAgent(t) {
		return true
	}
	p, ok := t.pane.(textPane)
	return ok && !p.TakesMouse()
}

// keepsDrag reports whether t selects and copies by itself, so that a drag over
// it is for the program. Claude Code in fullscreen keeps its own history on the
// alternate screen: ouija sees only what is on show, but it scrolls while the
// mouse is at an edge and copies all that was marked.
func keepsDrag(t *terminal) bool {
	p, ok := t.pane.(textPane)
	return ok && t.command == "claude" && isAgent(t) && p.TakesMouse()
}

// passing is a drag that goes on in a program, which asked for it: the button's
// motion and release reach it also past the edges of its screen, where they
// are as at the edge, or it would never know the button was let go.
type passing struct {
	term     *terminal
	screen   Rect
	from, to cell // where the button went down, and where the mouse is, on its screen
	moved    bool // it is a drag, not a click
}

// passMouse follows the mouse while a program is selecting, and reports whether
// msg was part of that.
func (w *workspace) passMouse(msg tea.MouseMsg) bool {
	s := w.passing
	if s == nil {
		return false
	}
	m := msg.Mouse()
	p, ok := s.term.pane.(mousePane)
	at := uv.Mouse{
		X: max(min(m.X-s.screen.X, s.screen.W-1), 0), Y: max(min(m.Y-s.screen.Y, s.screen.H-1), 0),
		Button: m.Button, Mod: m.Mod,
	}
	switch msg.(type) {
	case tea.MouseWheelMsg: // it goes on
		return false
	case tea.MouseReleaseMsg:
		w.passing = nil
		if s.moved {
			w.dragged = &dragged{s.term, s.from, s.to} // the program copies; a right click may ask for more
		}
		if ok {
			p.SendMouse(uv.MouseReleaseEvent(at))
		}
		return true
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
			s.to = cell{at.X, at.Y}
			s.moved = s.moved || s.to != s.from
			if ok {
				p.SendMouse(uv.MouseMotionEvent(at))
			}
			return true
		}
	}
	w.passing = nil // the release did not reach ouija
	return false
}

// cell is a place on a terminal's screen.
type cell struct{ x, y int }

// edgeEvery is how often the screen scrolls while the mouse is held past an
// edge of it, a line at a time.
const edgeEvery = 30 * time.Millisecond

// selection is the text of a terminal between where the left button went down
// and where the mouse is. A cell's y is the place of its line in the history, so
// that the selection goes on from one screen to the next as this one scrolls.
type selection struct {
	term     *terminal
	screen   Rect           // the terminal's, on ours
	doc      map[int]string // the lines it showed, by place, which hold still meanwhile
	view     int            // the place of the first line in sight
	from, to cell
	edge     int  // 1 while the mouse is past the top, -1 past the bottom
	rolling  bool // the screen is waiting for its next turn
	moved    bool // it is a drag, not a click
}

// startSelection takes the left button going down on the cell at x, y of t.
func startSelection(t *terminal, screen Rect, x, y int) *selection {
	s := &selection{term: t, screen: screen, doc: map[int]string{}}
	if p, ok := t.pane.(rollPane); ok {
		s.view = p.Top()
	}
	s.grab()
	s.from = cell{x - screen.X, s.view + y - screen.Y}
	s.to = s.from
	return s
}

// grab takes the lines in sight now.
func (s *selection) grab() {
	for i, row := range strings.Split(fit(s.term.pane.Render(), s.screen.W, s.screen.H), "\n") {
		s.doc[s.view+i] = row
	}
}

// columns are those selected in the row y, from a up to b, whole characters
// only; ok is false with none.
func (s *selection) columns(y int) (a, b int, ok bool) {
	start, end := s.from, s.to
	if end.y < start.y || end.y == start.y && end.x < start.x {
		start, end = end, start
	}
	row, ok := s.doc[y]
	if !ok || y < start.y || y > end.y {
		return 0, 0, false
	}
	a, b = 0, s.screen.W
	if y == start.y {
		a = start.x
	}
	if y == end.y {
		b = end.x + 1
	}
	// A wide character cut in two is taken whole.
	splits := func(x int) bool { return ansi.StringWidth(ansi.Truncate(row, x, "")) < x }
	for a > 0 && splits(a) {
		a--
	}
	for b < s.screen.W && splits(b) {
		b++
	}
	return a, b, true
}

// text is what is selected, fit to be pasted: without the blanks that fill the
// screen, or a last line break that would run it in a shell.
func (s *selection) text() string {
	var rows []string
	for y := min(s.from.y, s.to.y); y <= max(s.from.y, s.to.y); y++ {
		if a, b, ok := s.columns(y); ok {
			rows = append(rows, strings.TrimRight(ansi.Strip(ansi.Cut(s.doc[y], a, b)), " "))
		}
	}
	return termsafe.Clean(strings.TrimRight(strings.Join(rows, "\n"), "\n"))
}

// markCols is row with its columns from a up to b marked, as selected text is.
func markCols(row string, a, b int) string {
	return ansi.Truncate(row, a, "") + ansi.ResetStyle +
		ink(theme.Bright, theme.Purple).Render(ansi.Strip(ansi.Cut(row, a, b))) +
		ansi.TruncateLeft(row, b, "")
}

// marked is the screen with the selected text marked.
func (s *selection) marked() []string {
	out := make([]string, s.screen.H)
	for i := range out {
		y := s.view + i
		row := s.doc[y]
		out[i] = row
		if a, b, ok := s.columns(y); ok {
			out[i] = markCols(row, a, b)
		}
	}
	return out
}

// over marks what s selected on the rows of the screen as it is now, whose first
// line is the place top: the program has gone on writing, and what was there is
// not painted back. A place that is no longer in sight has no mark.
func (s *selection) over(rows []string, top int) []string {
	out := slices.Clone(rows)
	for i, row := range rows {
		if a, b, ok := s.columns(top + i); ok {
			out[i] = markCols(row, a, b)
		}
	}
	return out
}

// selectMouse follows the mouse while text is being selected, and reports
// whether msg was part of that, and so for nothing else. Any message but the
// wheel, the release and the mouse moving with the button down gives it up.
func (w *workspace) selectMouse(msg tea.MouseMsg) (cmd tea.Cmd, taken bool) {
	s := w.selecting
	if s == nil {
		return nil, false
	}
	m := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg: // the screen holds still
		return nil, true
	case tea.MouseReleaseMsg:
		w.selecting = nil
		if s.moved {
			w.lastCopy = s // a right click on it may ask for more
			return w.copy(s.text()), true
		}
		// A click after all: the program gets it, whole.
		if p, ok := s.term.pane.(mousePane); ok {
			event := uv.Mouse{X: s.from.x, Y: s.from.y, Button: tea.MouseLeft, Mod: m.Mod}
			p.SendMouse(uv.MouseClickEvent(event))
			p.SendMouse(uv.MouseReleaseEvent(event))
		}
		return nil, true
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
			// Past the terminal's edges is its edge.
			at := cell{m.X - s.screen.X, m.Y - s.screen.Y}
			s.to = cell{
				max(min(at.x, s.screen.W-1), 0),
				s.view + max(min(at.y, s.screen.H-1), 0),
			}
			s.moved = s.moved || s.to != s.from
			// Held at an edge, the screen scrolls to go on selecting.
			s.edge = 0
			if _, ok := s.term.pane.(rollPane); ok && s.moved {
				switch {
				case at.y <= 0:
					s.edge = 1
				case at.y >= s.screen.H-1:
					s.edge = -1
				}
			}
			if s.edge != 0 && !s.rolling {
				s.rolling = true
				return edgeTick(s), true
			}
			return nil, true
		}
	}
	w.selecting = nil // the release did not reach ouija
	return nil, false
}

// edgeMsg says that it is time for the screen of s to scroll one more line.
type edgeMsg struct{ s *selection }

func edgeTick(s *selection) tea.Cmd {
	return tea.Tick(edgeEvery, func(time.Time) tea.Msg { return edgeMsg{s} })
}

// roll scrolls the screen a line towards the edge the mouse is held past, takes
// the new line into the selection and sets the next turn. It stops when the
// mouse comes back, the button is let go or there is no more history.
func (w *workspace) roll(s *selection) tea.Cmd {
	p, ok := s.term.pane.(rollPane)
	if w.selecting != s || s.edge == 0 || !ok || !p.Roll(s.edge) {
		s.rolling = false
		return nil
	}
	s.view = p.Top()
	s.grab()
	s.to.y = s.view
	if s.edge < 0 {
		s.to.y = s.view + s.screen.H - 1
	}
	return edgeTick(s)
}

// copiedMsg says how writing to the system's clipboard went.
type copiedMsg struct{ err error }

// copy puts text in the clipboard, through the terminal, which also works over
// SSH where it can, and through the system's own tools.
func (w *workspace) copy(text string) tea.Cmd {
	if text == "" {
		return nil
	}
	w.note = "copied 1 line"
	if n := strings.Count(text, "\n") + 1; n > 1 {
		w.note = fmt.Sprintf("copied %d lines", n)
	}
	system := func() tea.Msg { return nil }
	if write := w.clipboard; write != nil {
		system = func() tea.Msg { return copiedMsg{write(text)} }
	}
	cmds := []tea.Cmd{tea.SetClipboard(text), system}
	if w.copiedFor > 0 { // then the pill goes: left there, it reads as new
		w.copyCount++
		n := w.copyCount
		cmds = append(cmds, tea.Tick(w.copiedFor, func(time.Time) tea.Msg { return uncopiedMsg{n} }))
	}
	return tea.Batch(cmds...)
}

// uncopiedMsg says the pill of the copy numbered n has been up long enough.
type uncopiedMsg struct{ n int }
