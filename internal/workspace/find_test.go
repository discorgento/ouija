// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// searchFake is a terminal with a history to search.
type searchFake struct {
	*terminalFake
	lines    []string
	first    int
	revealed int
	plain    bool // a screen with no history of its own
}

func (p *searchFake) History() ([]string, int, bool) { return p.lines, p.first, !p.plain }
func (p *searchFake) Reveal(place int)               { p.revealed = place }

// searching opens a terminal whose history is lines, the first at place first.
func searching(t *testing.T, first int, lines ...string) (*workspace, *searchFake) {
	t.Helper()
	w, opened := testWorkspace()
	press(w, keyEnter)
	f := &searchFake{terminalFake: (*opened)[0], lines: lines, first: first, revealed: -1}
	w.projects[0].tabs[0].terms[0].pane = f
	w.View()
	press(w, keyCtrlQ) // back to the menu, where the keys are
	return w, f
}

var (
	keyCtrlF     = tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl}
	keyAltShiftS = tea.KeyPressMsg{Code: 's', Mod: tea.ModAlt | tea.ModShift}
)

func TestFindListsTheLinesThatHaveTheTextNewestFirst(t *testing.T) {
	w, f := searching(t, 100,
		"starting", "error: disk full", "", "all fine", "Error: network down", "done")
	press(w, keyCtrlF)
	if w.dialog == nil || !w.editing() {
		t.Fatal("the box did not open")
	}
	typeIn(w, "error")
	got := w.dialog.pick.shown
	if len(got) != 2 || got[0].name != "Error: network down" || got[1].name != "error: disk full" {
		t.Fatalf("matches: %v", got)
	}
	press(w, keyDown, keyEnter) // the older one
	if w.dialog != nil || f.revealed != 101 {
		t.Errorf("revealed place %d, dialog open %v", f.revealed, w.dialog != nil)
	}
}

func TestFindOpensWithFAndFromATerminal(t *testing.T) {
	w, f := searching(t, 0, "one", "two")
	press(w, tea.KeyPressMsg{Code: 'f', Text: "f"})
	if w.dialog == nil {
		t.Fatal("f did not open it")
	}
	press(w, keyEsc)
	press(w, keyEnter) // typing into the terminal
	press(w, keyAltShiftS)
	if w.dialog == nil {
		t.Fatal("alt+shift+s did not open it")
	}
	typeIn(w, "one")
	press(w, keyEnter)
	if f.revealed != 0 {
		t.Errorf("revealed %d", f.revealed)
	}
}

func TestFindSaysWhenThereIsNothingToSearch(t *testing.T) {
	w, f := searching(t, 0, "", "  ")
	press(w, keyCtrlF)
	if w.dialog != nil || w.note != "Nothing to search yet." {
		t.Errorf("empty: dialog %v, note %q", w.dialog != nil, w.note)
	}
	f.plain = true
	press(w, keyCtrlF)
	if w.dialog != nil || !strings.Contains(w.note, "keeps its own history") {
		t.Errorf("own history: dialog %v, note %q", w.dialog != nil, w.note)
	}

	w, opened := testWorkspace() // a terminal that cannot be searched
	press(w, keyEnter)
	_ = opened
	press(w, keyCtrlQ, keyCtrlF)
	if w.dialog != nil || w.note != "Nothing to search here." {
		t.Errorf("no history: dialog %v, note %q", w.dialog != nil, w.note)
	}
}

func TestAroundShowsWhatWasFound(t *testing.T) {
	long := "0123456789 0123456789 0123456789 needle at the far end of a long line"
	got := around(long, "needle")
	if !strings.HasPrefix(got, "…") || !strings.Contains(got, "needle") ||
		utf8.RuneCountInString(got[:strings.Index(got, "needle")]) > 14 {
		t.Errorf("%q", got)
	}
	if got := around("needle first", "needle"); got != "needle first" {
		t.Errorf("%q", got)
	}
	if got := around(long, ""); got != long {
		t.Errorf("%q", got)
	}
	if got := around("İstanbul needle", "needle"); got != "İstanbul needle" { // lower case changes its length
		t.Errorf("%q", got)
	}
}

// The text of a pane is its history and its screen, with the place of the first
// line, and revealing a line puts it in the middle of the screen.
func TestPaneIsSearchedAndRevealsALine(t *testing.T) {
	p := startPane(t, "sleep", "30")
	p.keep, p.slack = 50, 20
	feed(p, 1, 100)
	lines, first, ok := p.History()
	if !ok || first == 0 {
		t.Fatalf("ok %v, first %d: the oldest lines should have left", ok, first)
	}
	for i, l := range lines {
		if want := fmt.Sprintf("line %d.", first+i+1); l != want && !(l == "" && first+i+1 > 100) {
			t.Fatalf("line %d is %q, want %q", i, l, want)
		}
	}
	target := first + 30 // far enough from the top to be in the middle
	p.Reveal(target)
	rows := strings.Split(screen(p), "\n")
	at := -1
	for y, r := range rows {
		if strings.HasPrefix(r, fmt.Sprintf("line %d.", target+1)) {
			at = y
		}
	}
	if at < len(rows)/2-2 || at > len(rows)/2+2 {
		t.Errorf("the line is at row %d of %d:\n%s", at, len(rows), screen(p))
	}
	p.Reveal(first + len(lines) - 1) // on the live screen
	if p.Scrolled() != 0 {
		t.Errorf("scrolled %d for a line on the screen", p.Scrolled())
	}
	feed(p, 101, 300) // what was found has gone
	p.Reveal(target)
	if p.Scrolled() == 0 {
		t.Error("it did not scroll to the oldest line")
	}
}
