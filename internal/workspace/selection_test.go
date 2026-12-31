// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/discorgento/ouija/internal/theme"
)

// textFake is a terminal that says whether its program asked for the mouse.
type textFake struct {
	*terminalFake
	takes bool
}

func (p *textFake) TakesMouse() bool { return p.takes }

// selecting opens a terminal showing screen, running command, and returns its
// pane and the place of its screen.
func selecting(t *testing.T, command, screen string, takes bool) (*workspace, *terminalFake, Rect) {
	t.Helper()
	w, opened := testWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.command, p.screen = command, screen
	w.projects[0].tabs[0].terms[0].pane = &textFake{p, takes}
	w.View()
	return w, p, inside(w.paneBoxes(1)[0])
}

// dragOver drags from a cell of the screen to another, and returns what is to be
// done on the release.
func dragOver(w *workspace, screen Rect, from, to cell) tea.Cmd {
	click(w, screen.X+from.x, screen.Y+from.y)
	w.Update(tea.MouseMotionMsg{X: screen.X + to.x, Y: screen.Y + to.y, Button: tea.MouseLeft})
	return w.mouse(tea.MouseReleaseMsg{X: screen.X + to.x, Y: screen.Y + to.y, Button: tea.MouseLeft})
}

// copied runs cmd and returns what it wrote to the system's clipboard.
func copied(w *workspace, from, to cell, screen Rect) (got string) {
	w.clipboard = func(s string) error { got = s; return nil }
	cmd := dragOver(w, screen, from, to)
	if cmd == nil {
		return ""
	}
	if batch, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range batch {
			c()
		}
	}
	return got
}

func TestDragCopiesFromATerminal(t *testing.T) {
	const output = "first line   \n\x1b[31msecond\x1b[0m line\nthird"
	for _, tt := range []struct {
		name     string
		from, to cell
		want     string
	}{
		{"within a line", cell{0, 0}, cell{4, 0}, "first"},
		{"over lines", cell{6, 0}, cell{5, 1}, "line\nsecond"},
		{"backwards", cell{5, 1}, cell{6, 0}, "line\nsecond"},
		{"past the text", cell{0, 1}, cell{200, 200}, "second line\nthird"},
		{"past the left edge", cell{4, 0}, cell{-30, 0}, "first"},
		{"blank", cell{0, 5}, cell{9, 6}, ""},
	} {
		w, p, screen := selecting(t, "", output, false)
		if got := copied(w, tt.from, tt.to, screen); got != tt.want {
			t.Errorf("%s: copied %q, want %q", tt.name, got, tt.want)
		}
		if w.selecting != nil || len(p.mouse) != 0 {
			t.Errorf("%s: selecting %v, mouse %v", tt.name, w.selecting, p.mouse)
		}
	}
}

func TestDragTakesWideCharactersWhole(t *testing.T) {
	w, _, screen := selecting(t, "", "ab 漢字 cd", false)
	// From the second half of one to the first half of the other.
	if got := copied(w, cell{4, 0}, cell{5, 0}, screen); got != "漢字" {
		t.Errorf("copied %q", got)
	}
}

func TestDragMarksAndHoldsTheScreen(t *testing.T) {
	w, p, screen := selecting(t, "opencode", "an answer", true)
	skipCreditIntro(w) // two screens are compared, and the credit moves by the clock
	click(w, screen.X, screen.Y)
	plain := w.View().Content
	w.Update(tea.MouseMotionMsg{X: screen.X + 1, Y: screen.Y, Button: tea.MouseLeft})
	marked := w.View().Content
	if marked == plain {
		t.Error("nothing is marked")
	}
	p.screen = "more output" // the agent goes on
	shows(t, w, "an answer")
	w.Update(tea.MouseReleaseMsg{X: screen.X + 1, Y: screen.Y, Button: tea.MouseLeft})
	shows(t, w, "more output", "copied 1 line")
	press(w, keyA)
	if strings.Contains(text(w), "copied") {
		t.Error("the note stayed")
	}
}

// An agent that asked for the mouse still gets the clicks; other programs that
// did keep the whole of it.
func TestDragAndTheProgramsMouse(t *testing.T) {
	w, p, screen := selecting(t, "opencode", "chat", true)
	click(w, screen.X+2, screen.Y)
	if len(p.mouse) != 0 {
		t.Fatalf("before the release: %v", p.mouse)
	}
	w.Update(tea.MouseReleaseMsg{X: screen.X + 2, Y: screen.Y, Button: tea.MouseLeft})
	if len(p.mouse) != 2 || p.mouse[0].Mouse().X != 2 {
		t.Errorf("a click: %v", p.mouse)
	}
	if got := copied(w, cell{0, 0}, cell{3, 0}, screen); got != "chat" || len(p.mouse) != 2 {
		t.Errorf("a drag: copied %q, mouse %v", got, p.mouse)
	}

	w, p, screen = selecting(t, "vim", "text", true)
	if got := copied(w, cell{0, 0}, cell{3, 0}, screen); got != "" || len(p.mouse) != 3 {
		t.Errorf("vim: copied %q, mouse %v", got, p.mouse)
	}
}

// Claude Code in fullscreen selects, scrolls and copies by itself, from all it
// has said: a drag over it is its own, and holds even when the mouse leaves its
// screen.
func TestDragInClaudeIsClaudes(t *testing.T) {
	w, p, screen := selecting(t, "claude", "an answer", true)
	click(w, screen.X+2, screen.Y+1)
	w.Update(tea.MouseMotionMsg{X: screen.X + 5, Y: screen.Y + 3, Button: tea.MouseLeft})
	// Below it, and over the sidebar: the edge of the screen, at the same column
	// of the screen.
	w.Update(tea.MouseMotionMsg{X: screen.X + 6, Y: screen.Y + screen.H + 4, Button: tea.MouseLeft})
	w.Update(tea.MouseMotionMsg{X: 0, Y: screen.Y + 1, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: 0, Y: screen.Y + 1, Button: tea.MouseLeft})
	if w.selecting != nil || w.passing != nil {
		t.Errorf("still held: %v, %v", w.selecting, w.passing)
	}
	want := []cell{{2, 1}, {5, 3}, {6, screen.H - 1}, {0, 1}, {0, 1}}
	if len(p.mouse) != len(want) {
		t.Fatalf("the program got %d events: %v", len(p.mouse), p.mouse)
	}
	for i, c := range want {
		if m := p.mouse[i].Mouse(); m.X != c.x || m.Y != c.y {
			t.Errorf("event %d at %d,%d, want %d,%d", i, m.X, m.Y, c.x, c.y)
		}
	}
	// Not a drag of the program's any more: out of its screen, nothing reaches it.
	w.Update(tea.MouseMotionMsg{X: 0, Y: screen.Y + 2, Button: tea.MouseLeft})
	if len(p.mouse) != len(want) {
		t.Errorf("a motion after the release: %v", p.mouse)
	}

	// Claude with no mouse asked, in the plain screen: ouija sees all of it.
	w, _, screen = selecting(t, "claude", "chat", false)
	if got := copied(w, cell{0, 0}, cell{3, 0}, screen); got != "chat" {
		t.Errorf("claude on the plain screen: copied %q", got)
	}
}

// Only the left button starts a drag that is Claude's, and a key, a resize or
// anything but the button's motion ends it: after that nothing is passed on.
func TestDragInClaudeEnds(t *testing.T) {
	w, p, screen := selecting(t, "claude", "an answer", true)
	// Out of its screen, where only a drag of the program's reaches it.
	motion := tea.MouseMotionMsg{X: 0, Y: screen.Y + screen.H + 4, Button: tea.MouseLeft}

	w.Update(tea.MouseClickMsg{X: screen.X, Y: screen.Y, Button: tea.MouseRight})
	if w.passing != nil {
		t.Error("the right button started a drag of the program's")
	}

	click(w, screen.X, screen.Y)
	if w.passing == nil {
		t.Fatal("the left button did not start a drag of the program's")
	}
	// The wheel goes on its way and the drag holds.
	w.Update(tea.MouseWheelMsg{X: screen.X, Y: screen.Y, Button: tea.MouseWheelDown})
	if w.passing == nil {
		t.Error("the wheel ended the drag")
	}
	press(w, keyEsc)
	if w.passing != nil {
		t.Error("a key did not end the drag")
	}
	before := len(p.mouse)
	w.Update(motion)
	if len(p.mouse) != before {
		t.Errorf("a motion after the key reached the program: %v", p.mouse[before:])
	}

	click(w, screen.X, screen.Y)
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if w.passing != nil {
		t.Error("a resize did not end the drag")
	}
}

// With no clipboard to reach, a terminal that may not copy gets a hint; one that
// does is left to it.
func TestCopySaysWhenItMayNotPaste(t *testing.T) {
	for _, copies := range []bool{false, true} {
		w, _, screen := selecting(t, "", "text", false)
		w.copies = copies
		dragOver(w, screen, cell{0, 0}, cell{3, 0})
		w.Update(copiedMsg{errors.New("no tool")})
		if copies {
			shows(t, w, "✓ copied 1 line")
			if !strings.Contains(w.status(), w.pill(" ✓ copied 1 line ", theme.Surface, softGreen)) {
				t.Error("the copy is not said in a pill of its own")
			}
		} else {
			shows(t, w, "not pasting? Shift+drag selects")
		}
	}
}

func TestSelectionEnds(t *testing.T) {
	w, _, screen := selecting(t, "", "text", false)
	click(w, screen.X, screen.Y)
	press(w, keyA)
	if w.selecting != nil {
		t.Error("still selecting after a key")
	}
	click(w, screen.X, screen.Y)
	w.Update(tea.MouseMotionMsg{X: screen.X, Y: screen.Y})
	if w.selecting != nil {
		t.Error("still selecting with no button")
	}
}

// rollFake is a terminal with a history: its screen is the h lines that end
// where it is scrolled, which Roll and Top move and tell.
type rollFake struct {
	*textFake
	hist    []string
	h, back int
}

func (p *rollFake) Top() int { return len(p.hist) - p.h - p.back }

func (p *rollFake) Render() string {
	return strings.Join(p.hist[p.Top():p.Top()+p.h], "\n")
}

func (p *rollFake) Roll(n int) bool {
	back := max(min(p.back+n, len(p.hist)-p.h), 0)
	moved := back != p.back
	p.back = back
	return moved
}

// Held at the top edge, the screen scrolls and the selection goes on through
// what was above it; at the bottom it comes back; and it stops where the
// history does, and when the mouse comes back or the button is let go.
func TestDragScrollsThroughTheHistory(t *testing.T) {
	w, p, screen := selecting(t, "claude", "", false)
	rolling := &rollFake{textFake: &textFake{p, false}, h: screen.H}
	for i := range 60 {
		rolling.hist = append(rolling.hist, fmt.Sprintf("line %02d", i))
	}
	w.projects[0].tabs[0].terms[0].pane = rolling
	w.View()
	w.clipboard = func(string) error { return nil }

	first := len(rolling.hist) - screen.H // the line at the top of the screen
	click(w, screen.X, screen.Y+screen.H-1)
	// To the top edge: it asks for the screen to roll.
	_, cmd := w.Update(tea.MouseMotionMsg{X: screen.X + 4, Y: screen.Y, Button: tea.MouseLeft})
	if cmd == nil {
		t.Fatal("at the top edge nothing was set to scroll")
	}
	for range 3 {
		w.Update(edgeMsg{w.selecting})
	}
	if rolling.back != 3 {
		t.Fatalf("scrolled %d lines, want 3", rolling.back)
	}
	// Back inside: it stops.
	w.Update(tea.MouseMotionMsg{X: screen.X + 4, Y: screen.Y + 2, Button: tea.MouseLeft})
	if _, again := w.Update(edgeMsg{w.selecting}); again != nil || rolling.back != 3 {
		t.Errorf("it went on with the mouse inside: %d", rolling.back)
	}
	// To the top edge once more, and let go there.
	w.Update(tea.MouseMotionMsg{X: screen.X + 4, Y: screen.Y, Button: tea.MouseLeft})
	w.Update(edgeMsg{w.selecting})
	var got string
	w.clipboard = func(s string) error { got = s; return nil }
	_, cmd = w.Update(tea.MouseReleaseMsg{X: screen.X + 4, Y: screen.Y, Button: tea.MouseLeft})
	if batch, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range batch {
			c()
		}
	}
	// From the 5th column of the line 4 above the screen, down to the first
	// column of the last line, with the lines that left the screen between.
	lines := strings.Split(got, "\n")
	top := first - rolling.back
	if want := screen.H + rolling.back; len(lines) != want {
		t.Fatalf("copied %d lines, want %d: %q", len(lines), want, got)
	}
	if lines[0] != rolling.hist[top][4:] || lines[1] != rolling.hist[top+1] || lines[len(lines)-1] != "l" {
		t.Errorf("copied %q ... %q", lines[:2], lines[len(lines)-1])
	}
	if w.selecting != nil {
		t.Error("the selection is still held")
	}
}

// A selection keeps the text it took, by the place of each line among all those
// written, so that when the history is full and its oldest lines leave while the
// user selects, what was marked is still what is copied.
func TestSelectionHoldsWhenTheHistoryOverflows(t *testing.T) {
	p := startPane(t, "sleep", "30")
	p.keep, p.slack = 50, 20
	feed(p, 1, 100)
	p.Roll(10)
	screen := Rect{W: 80, H: 24}
	s := startSelection(&terminal{pane: p}, screen, 0, 0)
	s.to = cell{9, 3}
	want := s.text()

	feed(p, 101, 40) // the history is full and its oldest lines are going
	p.Roll(3)
	s.view = p.Top()
	s.grab()
	for y, row := range s.doc {
		if !strings.HasPrefix(row, fmt.Sprintf("line %d.", y+1)) {
			t.Fatalf("place %d holds %q", y, strings.TrimSpace(row))
		}
	}
	if got := s.text(); got != want {
		t.Errorf("the selection changed:\n%q\nwas\n%q", got, want)
	}
}

// "copied" goes after a while, unless something was copied again meanwhile.
func TestCopiedGoesByItself(t *testing.T) {
	w, _, screen := selecting(t, "", "text", false)
	w.copiedFor = time.Millisecond
	dragOver(w, screen, cell{0, 0}, cell{3, 0})
	first := w.copyCount
	dragOver(w, screen, cell{0, 0}, cell{3, 0})
	w.Update(uncopiedMsg{first})
	shows(t, w, "copied 1 line")
	w.Update(uncopiedMsg{w.copyCount})
	if strings.Contains(text(w), "copied 1 line") {
		t.Error("the pill stays")
	}
}
