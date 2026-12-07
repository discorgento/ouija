// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// In a small window the sidebar says how many projects are out of sight, and the
// wheel reaches them, also while typing.
func TestSidebarScrollsToWhatIsOutOfSight(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ)
	for range 6 {
		press(w, keyN, keyCtrlQ)
	}
	press(w, keyEnter)
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 22})
	s := w.sidebarRows()
	if s.count >= len(w.projects) || s.first == 0 {
		t.Fatalf("nothing above to reach: %+v", s)
	}
	shows(t, w, "PROJECTS ↑")
	cursor := w.cursor
	wheel := func(b tea.MouseButton) { w.Update(tea.MouseWheelMsg{X: 3, Y: listRow + 1, Button: b}) }
	for range len(w.projects) {
		wheel(tea.MouseWheelUp)
	}
	if got := w.sidebarRows().first; got != 0 || w.cursor != cursor || !w.typing {
		t.Fatalf("first %d, cursor %d, typing %v", got, w.cursor, w.typing)
	}
	shows(t, w, "PROJECTS ↓")
	press(w, keyA) // typing leaves the list where it is
	if w.sidebarRows().first != 0 {
		t.Error("typing moved the list")
	}
	press(w, keyCtrlQ, keyUp) // another project is selected: the list follows it
	if s := w.sidebarRows(); w.cursor-1 < s.first || w.cursor-1 >= s.first+s.count {
		t.Errorf("the selection %d is out of sight: %+v", w.cursor, s)
	}
}

// A narrow window drops whole hints from the bottom line, never "?".
func TestStatusKeepsWholeHints(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ)
	w.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	got := ansi.Strip(w.status())
	if strings.Contains(got, "…") || !strings.Contains(got, "enter type") || !strings.Contains(got, "? keys") || strings.Contains(got, "split") {
		t.Errorf("the bottom line is %q", got)
	}
}

// The agents scroll as the projects do.
func TestAgentsScrollToWhatIsOutOfSight(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ)
	for range 6 {
		press(w, keyN, keyCtrlQ)
	}
	for _, p := range *opened {
		p.command = "claude"
	}
	w.locate() // reads what each terminal runs
	press(w, keyEnter)
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	s := w.sidebarRows()
	if !s.showAgents || s.agents >= len(w.agentLines()) || s.agentFirst == 0 {
		t.Fatalf("nothing above to reach: %+v of %d", s, len(w.agentLines()))
	}
	shows(t, w, "AGENTS ↑")
	first := w.sidebarRows().first
	for range len(w.agentLines()) {
		w.Update(tea.MouseWheelMsg{X: 3, Y: s.agentTop, Button: tea.MouseWheelUp})
	}
	if got := w.sidebarRows(); got.agentFirst != 0 || got.first != first || !w.typing {
		t.Fatalf("scrolled to %+v, typing %v", got, w.typing)
	}
	shows(t, w, "AGENTS ↓")
}
