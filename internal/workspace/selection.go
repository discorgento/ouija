package workspace

import (
	"fmt"
	"strings"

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
	term   *terminal
	screen Rect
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
		if ok {
			p.SendMouse(uv.MouseReleaseEvent(at))
		}
		return true
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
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

// selection is the text of a terminal between where the left button went down
// and where the mouse is.
type selection struct {
	term     *terminal
	screen   Rect     // the terminal's, on ours
	lines    []string // what it showed then, which holds still meanwhile
	from, to cell
	moved    bool // it is a drag, not a click
}

// startSelection takes the left button going down on the cell at x, y of t.
func startSelection(t *terminal, screen Rect, x, y int) *selection {
	at := cell{x - screen.X, y - screen.Y}
	return &selection{term: t, screen: screen, from: at, to: at,
		lines: strings.Split(fit(t.pane.Render(), screen.W, screen.H), "\n")}
}

// columns are those selected in the row y, from a up to b, whole characters
// only; ok is false with none.
func (s *selection) columns(y int) (a, b int, ok bool) {
	start, end := s.from, s.to
	if end.y < start.y || end.y == start.y && end.x < start.x {
		start, end = end, start
	}
	if y < start.y || y > end.y || y >= len(s.lines) {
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
	splits := func(x int) bool { return ansi.StringWidth(ansi.Truncate(s.lines[y], x, "")) < x }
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
	for y := range s.lines {
		if a, b, ok := s.columns(y); ok {
			rows = append(rows, strings.TrimRight(ansi.Strip(ansi.Cut(s.lines[y], a, b)), " "))
		}
	}
	return termsafe.Clean(strings.TrimRight(strings.Join(rows, "\n"), "\n"))
}

// marked is the screen with the selected text marked.
func (s *selection) marked() []string {
	out := make([]string, len(s.lines))
	for y, row := range s.lines {
		out[y] = row
		if a, b, ok := s.columns(y); ok {
			out[y] = ansi.Truncate(row, a, "") + ansi.ResetStyle +
				ink(theme.Bright, theme.Purple).Render(ansi.Strip(ansi.Cut(row, a, b))) +
				ansi.TruncateLeft(row, b, "")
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
			s.to = cell{
				max(min(m.X-s.screen.X, s.screen.W-1), 0),
				max(min(m.Y-s.screen.Y, s.screen.H-1), 0),
			}
			s.moved = s.moved || s.to != s.from
			return nil, true
		}
	}
	w.selecting = nil // the release did not reach ouija
	return nil, false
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
	return tea.Batch(tea.SetClipboard(text), system)
}
