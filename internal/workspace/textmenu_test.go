// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins/liber"
)

// copiedWithLiber drags over a terminal showing output, as copied does, with
// liber on or off, and returns the tab the page is of.
func copiedWithLiber(t *testing.T, on bool, output string, from, to cell) (*workspace, *terminalFake, Rect, *tab) {
	t.Helper()
	w, p, screen := selecting(t, "claude", output, false)
	if on {
		w.plugins = append(w.plugins, liber.New())
	}
	if got := copied(w, from, to, screen); got == "" {
		t.Fatal("nothing was copied")
	}
	return w, p, screen, w.projects[0].tabs[0]
}

// rightClickAt right clicks a cell of the screen of the terminal, and lets the
// button go.
func rightClickAt(w *workspace, screen Rect, x, y int) {
	w.Update(tea.MouseClickMsg{X: screen.X + x, Y: screen.Y + y, Button: tea.MouseRight})
	w.Update(tea.MouseReleaseMsg{X: screen.X + x, Y: screen.Y + y, Button: tea.MouseRight})
}

// A right click on what was selected, and copied, offers to write it to the page
// of liber of the tab, and the terminal never sees the click.
func TestRightClickOnWhatWasSelectedOffersToWriteItToLiber(t *testing.T) {
	w, p, screen, tab := copiedWithLiber(t, true, "first line\nsecond line", cell{0, 0}, cell{4, 0})
	rightClickAt(w, screen, 2, 0)
	if w.tabMenu == nil {
		t.Fatalf("no menu:\n%s", text(w))
	}
	rows := menuRows(t, w)
	if !strings.Contains(rows[0], "Send to liber") || !strings.Contains(rows[len(rows)-1], "first") {
		t.Errorf("the menu reads %q", rows)
	}
	menuClick(w, 0)
	if tab.note != "first\n" {
		t.Errorf("note = %q", tab.note)
	}
	if w.tabMenu != nil || !strings.Contains(text(w), "liber") {
		t.Errorf("menu %v, screen:\n%s", w.tabMenu, text(w))
	}
	if len(p.mouse) != 0 {
		t.Errorf("the program got %v", p.mouse)
	}
}

func TestWritingToLiberAddsToThePageOnItsOwnLines(t *testing.T) {
	w, _, screen, tab := copiedWithLiber(t, true, "first line", cell{0, 0}, cell{4, 0})
	tab.note = "todo\n\n"
	rightClickAt(w, screen, 2, 0)
	press(w, tea.KeyPressMsg{Code: 's', Text: "s"})
	if tab.note != "todo\n\nfirst\n" {
		t.Errorf("note = %q", tab.note)
	}
}

func TestEscClosesTheMenuOfWhatWasSelected(t *testing.T) {
	w, _, screen, tab := copiedWithLiber(t, true, "first line", cell{0, 0}, cell{4, 0})
	rightClickAt(w, screen, 2, 0)
	press(w, keyEsc)
	if w.tabMenu != nil || tab.note != "" {
		t.Errorf("menu %v, note %q", w.tabMenu, tab.note)
	}
}

// Away from it the right click is the program's, as before.
func TestRightClickAwayFromWhatWasSelectedGoesToTheProgram(t *testing.T) {
	w, p, screen, _ := copiedWithLiber(t, true, "first line\nsecond line", cell{0, 0}, cell{4, 0})
	rightClickAt(w, screen, 2, 1)
	if w.tabMenu != nil || len(p.mouse) == 0 {
		t.Errorf("menu %v, the program got %v", w.tabMenu, p.mouse)
	}
}

// What was selected is of the moment: a key, a click or the wheel, and the
// screen is not as it was.
func TestWhatWasSelectedIsForgotten(t *testing.T) {
	for name, forget := range map[string]func(*workspace, Rect){
		"a key":   func(w *workspace, _ Rect) { press(w, keyA) },
		"a click": func(w *workspace, s Rect) { click(w, s.X+8, s.Y+1) },
		"the wheel": func(w *workspace, s Rect) {
			w.Update(tea.MouseWheelMsg{X: s.X + 2, Y: s.Y, Button: tea.MouseWheelUp})
		},
	} {
		w, _, screen, _ := copiedWithLiber(t, true, "first line\nsecond line", cell{0, 0}, cell{4, 0})
		forget(w, screen)
		rightClickAt(w, screen, 2, 0)
		if w.tabMenu != nil {
			t.Errorf("%s: the menu opened", name)
		}
	}
}

func TestWritingToLiberSaysWhenItIsOff(t *testing.T) {
	w, _, screen, tab := copiedWithLiber(t, false, "first line", cell{0, 0}, cell{4, 0})
	rightClickAt(w, screen, 2, 0)
	if w.tabMenu == nil {
		t.Fatalf("no menu:\n%s", text(w))
	}
	rows := menuRows(t, w)
	if !strings.Contains(rows[len(rows)-1], "liber is off") {
		t.Errorf("the menu reads %q", rows)
	}
	menuClick(w, 0)
	press(w, tea.KeyPressMsg{Code: 's', Text: "s"})
	if tab.note != "" {
		t.Errorf("note = %q", tab.note)
	}
}

// A page keeps no more than its size, and one that is full says so rather than
// lose what was sent.
func TestWritingToAFullPageIsRefused(t *testing.T) {
	w, _, screen, tab := copiedWithLiber(t, true, "first line", cell{0, 0}, cell{4, 0})
	tab.note = strings.Repeat("a", maxNote-3)
	rightClickAt(w, screen, 2, 0)
	menuClick(w, 0)
	if len(tab.note) != maxNote-3 {
		t.Errorf("the page is %d bytes", len(tab.note))
	}
	if !strings.Contains(text(w), "full") {
		t.Errorf("not said:\n%s", text(w))
	}
}

// A program that keeps the drag, as Claude Code in fullscreen does, copies by
// itself and ouija never sees what: it sees the drag, and the clipboard has the
// text. A right click on the drag asks the clipboard, only then.

// draggedInProgram drags over the screen of an agent that asked for the mouse,
// with the clipboard holding what it copied.
func draggedInProgram(t *testing.T, clip string, from, to cell) (*workspace, *terminalFake, Rect, *tab, *int) {
	t.Helper()
	w, p, screen := selecting(t, "claude", "first line of it\nsecond line of it", true)
	w.plugins = append(w.plugins, liber.New())
	reads := 0
	w.readClipboard = func() (string, error) { reads++; return clip, nil }
	dragOver(w, screen, from, to)
	return w, p, screen, w.projects[0].tabs[0], &reads
}

func TestRightClickOnWhatAProgramCopiedOffersToWriteTheClipboard(t *testing.T) {
	w, p, screen, tab, reads := draggedInProgram(t, "first line\n", cell{0, 0}, cell{9, 0})
	if *reads != 0 {
		t.Fatalf("the clipboard was read %d times before anyone asked", *reads)
	}
	seen := len(p.mouse)
	rightClickAt(w, screen, 4, 0)
	if w.tabMenu == nil {
		t.Fatalf("no menu:\n%s", text(w))
	}
	rows := menuRows(t, w)
	if !strings.Contains(rows[0], "Send to liber") || !strings.Contains(rows[len(rows)-1], "first line") {
		t.Errorf("the menu reads %q", rows)
	}
	menuClick(w, 0)
	if tab.note != "first line\n" || *reads != 1 {
		t.Errorf("note = %q, read %d times", tab.note, *reads)
	}
	if len(p.mouse) != seen {
		t.Errorf("the program got %d more events", len(p.mouse)-seen)
	}
}

func TestRightClickAwayFromWhatAProgramCopiedIsTheProgramsOwn(t *testing.T) {
	w, p, screen, _, reads := draggedInProgram(t, "first line", cell{0, 0}, cell{9, 0})
	seen := len(p.mouse)
	rightClickAt(w, screen, 4, 1)
	if w.tabMenu != nil || len(p.mouse) == seen || *reads != 0 {
		t.Errorf("menu %v, the program got %d events, read %d", w.tabMenu, len(p.mouse)-seen, *reads)
	}
}

// A click is not a drag: nothing was copied.
func TestAClickInAProgramCopiedNothing(t *testing.T) {
	w, _, screen := selecting(t, "claude", "first line", true)
	reads := 0
	w.readClipboard = func() (string, error) { reads++; return "old", nil }
	click(w, screen.X+2, screen.Y)
	w.Update(tea.MouseReleaseMsg{X: screen.X + 2, Y: screen.Y, Button: tea.MouseLeft})
	rightClickAt(w, screen, 2, 0)
	if w.tabMenu != nil || reads != 0 {
		t.Errorf("menu %v, read %d", w.tabMenu, reads)
	}
}

func TestWhatAProgramCopiedIsForgotten(t *testing.T) {
	w, _, screen, _, reads := draggedInProgram(t, "first line", cell{0, 0}, cell{9, 0})
	press(w, keyA)
	rightClickAt(w, screen, 4, 0)
	if w.tabMenu != nil || *reads != 0 {
		t.Errorf("menu %v, read %d", w.tabMenu, *reads)
	}
}

// What the clipboard has is shown before it is written, and cleaned as any text
// from a program is: it may not be what the drag copied.
func TestTheClipboardIsCleanedAndTrimmed(t *testing.T) {
	w, _, screen, tab, _ := draggedInProgram(t, "a\x1b[31mb  \n\n", cell{0, 0}, cell{9, 0})
	rightClickAt(w, screen, 4, 0)
	menuClick(w, 0)
	if tab.note != "a[31mb\n" {
		t.Errorf("note = %q", tab.note)
	}
}

func TestAClipboardThatCannotBeReadSaysSo(t *testing.T) {
	for name, read := range map[string]func() (string, error){
		"fails": func() (string, error) { return "", errors.New("no tool") },
		"empty": func() (string, error) { return " \n", nil },
		"none":  nil,
	} {
		w, _, screen, tab, _ := draggedInProgram(t, "x", cell{0, 0}, cell{9, 0})
		w.readClipboard = read
		rightClickAt(w, screen, 4, 0)
		if w.tabMenu == nil {
			t.Errorf("%s: no menu", name)
			continue
		}
		rows := menuRows(t, w)
		if got := rows[len(rows)-1]; !strings.Contains(got, "clipboard") {
			t.Errorf("%s: the menu reads %q", name, rows)
		}
		menuClick(w, 0)
		if tab.note != "" {
			t.Errorf("%s: note = %q", name, tab.note)
		}
	}
}

// Written, the page opens with it at its end, as sending to the agent goes to the
// agent: the user lands where the text went.
func TestWritingToLiberOpensThePageAtTheNewText(t *testing.T) {
	w, _, screen, tab := copiedWithLiber(t, true, "first line\nsecond line", cell{0, 0}, cell{4, 0})
	tab.note = strings.Repeat("an older line\n", 60)
	rightClickAt(w, screen, 2, 0)
	menuClick(w, 0)
	if w.openCard == nil || !w.openedBy.Info().Notes {
		t.Fatalf("liber is not open:\n%s", text(w))
	}
	if got := text(w); !strings.Contains(got, "first") || !strings.Contains(got, "sent to liber") {
		t.Errorf("the page does not show what was written:\n%s", got)
	}
}

// With nothing written there is nothing to look at.
func TestNothingWrittenOpensNothing(t *testing.T) {
	w, _, screen, tab := copiedWithLiber(t, true, "first line", cell{0, 0}, cell{4, 0})
	tab.note = strings.Repeat("a", maxNote-3)
	rightClickAt(w, screen, 2, 0)
	menuClick(w, 0)
	if w.openCard != nil {
		t.Errorf("a card is open:\n%s", text(w))
	}
	w, _, screen, _ = copiedWithLiber(t, false, "first line", cell{0, 0}, cell{4, 0})
	rightClickAt(w, screen, 2, 0)
	menuClick(w, 0)
	if w.openCard != nil {
		t.Errorf("a card is open with liber off:\n%s", text(w))
	}
}

// Any terminal where a drag selects will do, not only an agent's: a shell too.
func TestWhatWasSelectedInAShellCanBeWrittenToLiber(t *testing.T) {
	w, _, screen := selecting(t, "", "$ make test\nok  all passed", false)
	w.plugins = append(w.plugins, liber.New())
	copied(w, cell{2, 0}, cell{10, 0}, screen)
	rightClickAt(w, screen, 5, 0)
	if w.tabMenu == nil {
		t.Fatalf("no menu:\n%s", text(w))
	}
	menuClick(w, 0)
	if got := w.projects[0].tabs[0].note; got != "make test\n" {
		t.Errorf("note = %q", got)
	}
}

// What was copied stays marked, so that it is plain where a right click is on it.
// The mark is of the cells, over what the screen shows now: a program goes on
// writing, and the old text is not painted back over its output.

// markOf is what the mark paints text as.
func markOf(s string) string { return ink(theme.Bright, theme.Purple).Render(s) }

func TestWhatWasCopiedInATerminalStaysMarkedOverTheLiveScreen(t *testing.T) {
	w, p, screen := selecting(t, "", "first line\nsecond line", false)
	copied(w, cell{0, 0}, cell{4, 0}, screen)
	if got := w.View().Content; !strings.Contains(got, markOf("first")) {
		t.Fatalf("not marked:\n%s", text(w))
	}
	p.screen = "other words\nmore output" // the program goes on
	got := w.View().Content
	if !strings.Contains(got, markOf("other")) || strings.Contains(got, markOf("first")) {
		t.Errorf("the mark is not over the live screen:\n%s", text(w))
	}
}

func TestTheMarkOfACopyGoesWhenTheScreenIsTouched(t *testing.T) {
	for name, touch := range map[string]func(*workspace, Rect){
		"a key":   func(w *workspace, _ Rect) { press(w, keyA) },
		"a click": func(w *workspace, s Rect) { click(w, s.X+8, s.Y+1) },
		"the wheel": func(w *workspace, s Rect) {
			w.Update(tea.MouseWheelMsg{X: s.X + 2, Y: s.Y, Button: tea.MouseWheelUp})
		},
	} {
		w, _, screen := selecting(t, "", "first line\nsecond line", false)
		copied(w, cell{0, 0}, cell{4, 0}, screen)
		touch(w, screen)
		if strings.Contains(w.View().Content, markOf("first")) {
			t.Errorf("%s: the mark stayed", name)
		}
	}
}

// Lines between the first and the last are marked whole.
func TestTheMarkOfACopyCoversTheLinesBetween(t *testing.T) {
	w, _, screen := selecting(t, "", "first line\nsecond line\nthird line", false)
	copied(w, cell{6, 0}, cell{4, 2}, screen)
	// A line marked to its end is marked to the edge of the screen: where the mark
	// begins is what is told.
	start := markOf("X")
	start = start[:strings.Index(start, "X")]
	got := w.View().Content
	for _, want := range []string{"line", "second line", "third"} {
		if !strings.Contains(got, start+want) {
			t.Errorf("no mark over %q:\n%s", want, text(w))
		}
	}
	if strings.Contains(got, start+" line") || strings.Contains(got, start+"first") {
		t.Errorf("the mark begins too soon:\n%s", text(w))
	}
}

// A program that keeps the drag shows its own mark, and ouija marks where the
// drag went, which is where a right click is on it.
func TestWhatAProgramCopiedStaysMarked(t *testing.T) {
	w, _, screen, _, _ := draggedInProgram(t, "first line", cell{0, 0}, cell{9, 0})
	_ = screen
	if got := w.View().Content; !strings.Contains(got, markOf("first line")) {
		t.Errorf("not marked:\n%s", text(w))
	}
}

// Once it is sent, it is done with.
func TestTheMarkGoesWhenItIsSentToLiber(t *testing.T) {
	w, _, screen, _ := copiedWithLiber(t, true, "first line\nsecond line", cell{0, 0}, cell{4, 0})
	rightClickAt(w, screen, 2, 0)
	menuClick(w, 0)
	if strings.Contains(w.View().Content, markOf("first")) {
		t.Errorf("the mark stayed:\n%s", text(w))
	}
}
