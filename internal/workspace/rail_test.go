// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// A hidden sidebar leaves a rail, whose project and » act on a click.
func TestHiddenSidebarLeavesARail(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	press(w, keyEnter)
	w.toggleSidebar()
	items := w.railItems()
	kinds := map[railKind]railItem{}
	for _, it := range items {
		kinds[it.kind] = it
	}
	p, show := kinds[railProject], kinds[railShow]
	if p.project == nil {
		t.Fatalf("no project on the rail: %+v\n%s", items, text(w))
	}
	if row := strings.Split(text(w), "\n")[p.y]; !strings.HasPrefix(row, "▌● ") {
		t.Fatalf("the project's row is %q", row)
	}
	w.cursor, w.typing = 0, false
	w.Update(tea.MouseClickMsg{X: 1, Y: p.y, Button: tea.MouseLeft})
	if w.selected() != p.project {
		t.Fatal("a click did not select the project")
	}
	w.Update(tea.MouseClickMsg{X: 1, Y: show.y, Button: tea.MouseLeft})
	if w.collapsed {
		t.Fatal("» did not show the sidebar")
	}
}

// A narrow window has no rail.
func TestNoRailInANarrowWindow(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: railMinWidth - 1, Height: 30})
	w.toggleSidebar()
	if w.railShown() || w.layout().tabs.X != 0 {
		t.Fatalf("a rail in %d columns", railMinWidth-1)
	}
}

// An agent that waits is marked on the rail.
func TestRailMarksWhoWaits(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	press(w, keyEnter, keyCtrlQ, keyB)
	(*opened)[0].command, (*opened)[0].screen = "claude", "WAITING"
	read(w, 0)
	shows(t, w, "└ ! claude")
}

// A new version is told of on the rail, over the feedback.
func TestRailTellsOfANewVersion(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	press(w, keyEnter)
	w.toggleSidebar()
	if strings.Contains(text(w), "↑ update") {
		t.Fatal("an update with none")
	}
	w.newer.Version = "9.9.9"
	shows(t, w, "↑ update")
}

// A list of the sidebar with more than what shows has a bar, which one that fits
// does not.
func TestSidebarListsShowTheirScrollbar(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	press(w, keyEnter, keyCtrlQ)
	side := func() (s string) {
		for _, row := range w.sidebar(w.layout().side.W, w.layout().side.H) {
			s += row
		}
		return s
	}
	if strings.Contains(side(), "┃") {
		t.Fatal("a bar with everything in sight")
	}
	for range 8 {
		press(w, keyN, keyCtrlQ)
	}
	if !strings.Contains(side(), "┃") {
		t.Fatalf("no bar\n%s", text(w))
	}
}

// The bar of the projects is dragged: to the foot for the last ones, and back.
func TestSidebarScrollbarIsDragged(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	press(w, keyEnter, keyCtrlQ)
	for range 8 {
		press(w, keyN, keyCtrlQ)
	}
	list := w.sideLists()[0]
	at := list.screen()
	drag := func(row int) int {
		w.Update(tea.MouseClickMsg{X: at.W, Y: at.Y, Button: tea.MouseLeft})
		w.Update(tea.MouseMotionMsg{X: at.W, Y: row, Button: tea.MouseLeft})
		w.Update(tea.MouseReleaseMsg{X: at.W, Y: row, Button: tea.MouseLeft})
		return w.sidebarRows().first
	}
	if first := drag(at.Y); first != 0 {
		t.Fatalf("at the top the first is %d", first)
	}
	_, hidden := list.state()
	if first := drag(at.Y + at.H - 1); first != hidden {
		t.Fatalf("at the foot the first is %d of %d hidden", first, hidden)
	}
}

// A rail with more projects than rows scrolls, by the wheel and by its bar, and
// follows the selection again once it moves.
func TestRailScrolls(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: railMinHeight})
	press(w, keyEnter, keyCtrlQ)
	for range 8 {
		press(w, keyN, keyCtrlQ)
	}
	w.toggleSidebar()
	s := w.railRows()
	last := len(s.tree) - s.count
	if last <= 0 || s.first != last {
		t.Fatalf("nothing above to reach: %d of %d from %d", s.count, len(s.tree), s.first)
	}
	shows(t, w, "PROJ ↑", "┃")
	cursor := w.cursor
	wheel := func(b tea.MouseButton) { w.Update(tea.MouseWheelMsg{X: 1, Y: s.top, Button: b}) }
	for range len(s.tree) {
		wheel(tea.MouseWheelUp)
	}
	if got := w.railRows().first; got != 0 || w.cursor != cursor {
		t.Fatalf("first %d, cursor %d", got, w.cursor)
	}
	shows(t, w, "PROJ ↓")

	drag := func(row int) int {
		w.Update(tea.MouseClickMsg{X: railW - 1, Y: s.top, Button: tea.MouseLeft})
		w.Update(tea.MouseMotionMsg{X: railW - 1, Y: row, Button: tea.MouseLeft})
		w.Update(tea.MouseReleaseMsg{X: railW - 1, Y: row, Button: tea.MouseLeft})
		return w.railRows().first
	}
	if first := drag(s.top + s.count - 1); first != last {
		t.Fatalf("at the foot the first is %d of %d hidden", first, last)
	}
	if first := drag(s.top); first != 0 || w.cursor != cursor {
		t.Fatalf("at the top the first is %d, cursor %d", first, w.cursor)
	}
	press(w, keyUp) // another project is selected: the list follows it
	if s := w.railRows(); s.first == 0 {
		t.Errorf("the list did not follow the selection: %+v", s.first)
	}
}

// The rail counts who waits, whatever of the list is in sight.
func TestRailCountsWhoWaits(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	press(w, keyEnter, keyCtrlQ, keyB)
	(*opened)[0].command, (*opened)[0].screen = "claude", "WAITING"
	read(w, 0)
	shows(t, w, "new  !1")
}

// The row under the mouse is filled whole, not behind its letters alone.
func TestRailFillsTheRowUnderTheMouse(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	press(w, keyEnter)
	w.toggleSidebar()
	for _, it := range w.railItems() {
		if it.kind != railProject && it.kind != railAgent {
			continue
		}
		w.Update(tea.MouseMotionMsg{X: 2, Y: it.y})
		row := w.rail(30)[it.y]
		if got := ansi.StringWidth(row); got < railW-1 {
			t.Errorf("the row is filled for %d cells of %d: %q", got, railW-1, row)
		}
	}
}
