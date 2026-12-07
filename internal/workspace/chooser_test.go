// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var (
	keySlash     = tea.KeyPressMsg{Code: '/', Text: "/"}
	keyShiftC    = tea.KeyPressMsg{Code: 'c', Text: "C", ShiftedCode: 'C', Mod: tea.ModShift}
	keyAltShiftF = tea.KeyPressMsg{Code: 'f', Mod: tea.ModAlt | tea.ModShift}
)

// typeIn sends text to the box with a field, a key at a time.
func typeIn(w *workspace, text string) {
	for _, r := range text {
		press(w, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func TestSwitcherGoesToATabByName(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "alpha", "beta")
	press(w, keySlash)
	if w.dialog == nil || !w.editing() {
		t.Fatal("the box did not open")
	}
	typeIn(w, "beta")
	if got := w.dialog.pick.shown; len(got) != 1 || !strings.Contains(got[0].label(), "beta") {
		t.Fatalf("matches: %v", got)
	}
	press(w, keyEnter)
	if w.dialog != nil || w.selected() != w.projects[1] || !w.typing {
		t.Errorf("went to %v, typing %v", w.cursor, w.typing)
	}
}

func TestSwitcherOpensFromATerminalAndMovesWithTheArrows(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "claude", "codex", "shell")
	press(w, keyAltShiftF) // typing into a terminal
	if w.dialog == nil {
		t.Fatal("the box did not open")
	}
	press(w, keyDown, keyDown, keyEnter)
	if p.active != 2 {
		t.Errorf("went to tab %d", p.active)
	}
	press(w, keyAltShiftF, keyUp, keyEnter) // wraps around
	if p.active != 1 && p.active != 2 {
		t.Errorf("went to tab %d", p.active)
	}
}

func TestSwitcherSaysWhenNothingMatchesAndEscCloses(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "alpha")
	press(w, keySlash)
	typeIn(w, "zzz")
	if len(w.dialog.pick.shown) != 0 || !strings.Contains(text(w), "Nothing by that name.") {
		t.Errorf("matches %v", w.dialog.pick.shown)
	}
	cursor := w.cursor
	press(w, keyEnter) // nothing to go to
	if w.cursor != cursor {
		t.Error("moved")
	}
	press(w, keySlash, keyEsc)
	if w.dialog != nil {
		t.Error("esc did not close it")
	}
}

func TestReopenPickerBringsBackTheOneChosen(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b", "c", "d")
	dirs := inFolders(t, p, "a", "b", "c", "d")
	press(w, keyCtrlQ, keyX, keyY, keyX, keyY) // d, then c
	press(w, keyShiftC)
	if w.dialog == nil || len(w.closed) != 2 {
		t.Fatal("the box did not open")
	}
	typeIn(w, "c")
	press(w, keyEnter)
	var in []string
	for _, tb := range p.tabs {
		in = append(in, tb.current().dir)
	}
	if len(in) != 3 || !slices.Contains(in, dirs["c"]) || len(w.closed) != 1 {
		t.Errorf("tabs in %q, still closed %d", in, len(w.closed))
	}
}

func TestReopenPickerWithNothingClosedSaysSo(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a")
	press(w, keyShiftC)
	if w.dialog != nil || w.note == "" {
		t.Errorf("dialog %v, note %q", w.dialog, w.note)
	}
}

func TestSearchButtonOnTheSidebarOpensTheSwitcher(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "alpha")
	w.View()
	b := w.searchButton(w.layout().side.W)
	if !w.onIcon(b.X+1, b.Y) {
		t.Error("no hand over it")
	}
	click(w, b.X+1, b.Y)
	if w.dialog == nil || w.dialog.title != "Go to" {
		t.Errorf("dialog %v", w.dialog)
	}
	// Under the dialog it is not clicked on any more.
	if w.onIcon(b.X+1, b.Y) {
		t.Error("a hand over it under the dialog")
	}
}

func TestReopenButtonShowsOnlyWithAClosedTab(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b", "c")
	inFolders(t, p, "a", "b", "c")
	has := func() (tabLabel, bool) {
		for _, l := range w.tabLabels(p) {
			if l.tab == reopenTab {
				return l, true
			}
		}
		return tabLabel{}, false
	}
	if _, ok := has(); ok {
		t.Fatal("button with nothing closed")
	}
	press(w, keyCtrlQ, keyX, keyY, keyX, keyY)
	l, ok := has()
	if !ok {
		t.Fatal("no button")
	}
	y := w.layout().tabs.Y
	click(w, l.x+1, y)
	if w.dialog == nil || w.dialog.title != "Bring back" {
		t.Fatalf("two closed should ask: %v", w.dialog)
	}
	press(w, keyEsc)
	press(w, keyShiftT) // one left
	l, _ = has()
	click(w, l.x+1, y)
	if len(p.tabs) != 3 || len(w.closed) != 0 || w.dialog != nil {
		t.Errorf("tabs %d, closed %d", len(p.tabs), len(w.closed))
	}
	if _, ok := has(); ok {
		t.Error("button stays with nothing closed")
	}
}

func TestMuteByKeyAndByButtonAndItIsSaved(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "alpha")
	w.View()
	press(w, tea.KeyPressMsg{Code: 'm', Text: "m"})
	if !w.muted {
		t.Fatal("not muted by the key")
	}
	b := w.muteButton(w.layout().side.W)
	click(w, b.X+1, b.Y)
	if w.muted {
		t.Fatal("still muted after the click")
	}
	click(w, b.X+1, b.Y)
	if !w.muted || !w.onIcon(b.X+1, b.Y) {
		t.Fatal("button did not mute, or no hand over it")
	}
	if s := w.snapshot(); !s.Muted {
		t.Error("mute not saved")
	}
}

func TestSwitcherRowsAreClickable(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "alpha", "beta", "gamma")
	press(w, keySlash)
	box, _, _ := w.dialogLayout()
	click(w, box.X+4, box.Y+pickRow+1) // the second row
	if w.dialog != nil || w.cursor != 2 || !w.typing {
		t.Errorf("dialog %v, cursor %d", w.dialog, w.cursor)
	}
}
