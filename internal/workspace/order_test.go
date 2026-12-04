// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// drags holds the left button from one cell, takes the mouse through the others
// and releases it on the last.
func drags(w *workspace, x, y int, to ...[2]int) {
	click(w, x, y)
	for _, c := range to {
		x, y = c[0], c[1]
		w.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft})
	}
	w.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
}

func projectNames(w *workspace) (all []string) {
	for _, p := range w.projects {
		all = append(all, w.name(p))
	}
	return all
}

func tabNames(w *workspace, p *project) (all []string) {
	for _, t := range p.tabs {
		all = append(all, w.tabName(t))
	}
	return all
}

// withProjects opens a project in each folder.
func withProjects(w *workspace, opened *[]*terminalFake, names ...string) {
	for i, name := range names {
		press(w, keyN, keyCtrlQ)
		(*opened)[i].dir = "/code/" + name
		w.View()
	}
}

// withTabs opens a project with a tab running each command, in a folder named
// after it.
func withTabs(w *workspace, opened *[]*terminalFake, commands ...string) *project {
	press(w, keyEnter)
	for i, c := range commands {
		if i > 0 {
			press(w, keyCtrlQ, keyT)
		}
		(*opened)[i].dir, (*opened)[i].command = "/code/"+c, c
		w.View()
	}
	return w.projects[0]
}

// labelAt is where the tab at i is on the tab bar.
func labelAt(t *testing.T, w *workspace, i int) tabLabel {
	t.Helper()
	for _, l := range w.tabLabels(w.projects[0]) {
		if l.tab == i {
			return l
		}
	}
	t.Fatalf("tab %d is out of sight:\n%s", i, text(w))
	return tabLabel{}
}

func TestMove(t *testing.T) {
	for _, tt := range []struct {
		from, to int
		want     []int
	}{
		{0, 2, []int{1, 2, 0, 3}},
		{3, 1, []int{0, 3, 1, 2}},
		{1, 1, []int{0, 1, 2, 3}},
		{1, -5, []int{1, 0, 2, 3}},
		{1, 9, []int{0, 2, 3, 1}},
	} {
		if got := move([]int{0, 1, 2, 3}, tt.from, tt.to); !slices.Equal(got, tt.want) {
			t.Errorf("move %d to %d = %v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestDragMovesAProject(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b", "c")
	row := func(i int) [2]int { return [2]int{8, listRow + i*cardRows + 1} }
	// From the last to the first, in one jump: the others keep their order.
	drags(w, 8, row(2)[1], row(0))
	if got := projectNames(w); !slices.Equal(got, []string{"c", "a", "b"}) || w.cursor != 1 || w.held != nil {
		t.Fatalf("up: %q, cursor %d, held %v", got, w.cursor, w.held)
	}
	// Far below the list is its end.
	drags(w, 8, row(0)[1], row(1), [2]int{8, 29})
	if got := projectNames(w); !slices.Equal(got, []string{"a", "b", "c"}) || w.cursor != 3 {
		t.Errorf("down: %q, cursor %d", got, w.cursor)
	}
	// Once released, the mouse moves nothing.
	w.Update(tea.MouseMotionMsg{X: 8, Y: row(0)[1], Button: tea.MouseLeft})
	if got := projectNames(w); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("after the release: %q", got)
	}
}

func TestDragScrollsTheProjects(t *testing.T) {
	w, opened := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	var names []string
	for i := range 8 {
		names = append(names, fmt.Sprintf("p%d", i))
	}
	withProjects(w, opened, names...)
	s := w.sidebarRows()
	if s.count < 2 || s.first == 0 {
		t.Fatalf("plan = %+v", s)
	}
	held := w.projects[s.first]
	// Pressing the first in sight leaves the list where it is.
	click(w, 8, listRow+1)
	if got := w.sidebarRows(); got.first != s.first {
		t.Fatalf("the list moved from %d to %d", s.first, got.first)
	}
	// Above the list, each move takes it one place up, and the list with it.
	for i := range 3 {
		w.Update(tea.MouseMotionMsg{X: 8 + i%2, Y: listRow - 1, Button: tea.MouseLeft})
	}
	w.Update(tea.MouseReleaseMsg{X: 8, Y: listRow - 1, Button: tea.MouseLeft})
	want := s.first - 3
	if got := slices.Index(w.projects, held); got != want || w.sidebarRows().first != want {
		t.Errorf("at %d, list from %d, want %d", got, w.sidebarRows().first, want)
	}
}

func TestDragMovesATab(t *testing.T) {
	w, opened := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 130, Height: 30}) // room for each tab's buttons
	// A narrow one among wide ones.
	p := withTabs(w, opened, "a", "bbbbbbbbbbbbbbbb", "cccccccc")
	a, b := labelAt(t, w, 0), labelAt(t, w, 1)
	click(w, a.x+2, tabRow)
	motion := func(x int) {
		w.Update(tea.MouseMotionMsg{X: x, Y: tabRow, Button: tea.MouseLeft})
	}
	// Just over the wide one is not yet where it would go.
	motion(b.x + 1)
	if p.tabs[0].current().command != "a" {
		t.Fatalf("moved too soon: %q", tabNames(w, p))
	}
	// Far enough, it moves, and stays while the mouse does.
	x := b.x + b.width() - 2
	for range 3 {
		motion(x)
		if got := tabNames(w, p); got[1] != "a" || p.active != 1 {
			t.Fatalf("right: %q, active %d", got, p.active)
		}
	}
	motion(99) // past the last
	motion(a.x)
	if got := tabNames(w, p); !slices.Equal(got, []string{"a", "bbbbbbbbbbbbbbbb", "cccccccc"}) || p.active != 0 {
		t.Errorf("back: %q, active %d", got, p.active)
	}
	w.Update(tea.MouseReleaseMsg{X: a.x, Y: tabRow, Button: tea.MouseLeft})
}

// Reordering changes the order only: the project keeps its name, folder and
// branch, now and the next time.
func TestMovingTabsKeepsTheProject(t *testing.T) {
	w, opened := testWorkspace()
	repo := t.TempDir()
	write(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/main\n")
	p := withTabs(w, opened, "shop", "api")
	(*opened)[0].dir = repo
	w.View()
	name, dir := w.name(p), p.dir()
	first, second := labelAt(t, w, 0), labelAt(t, w, 1)
	drags(w, second.x+2, tabRow, [2]int{first.x, tabRow})
	if got := tabNames(w, p); !slices.Equal(got, []string{"api", "shop"}) {
		t.Fatalf("tabs = %q", got)
	}
	if w.name(p) != name || p.dir() != dir {
		t.Errorf("now %q in %s, was %q in %s", w.name(p), p.dir(), name, dir)
	}
	shows(t, w, "⎇ main")

	w.statePath = filepath.Join(t.TempDir(), "workspace.json")
	w.save()
	again, _ := testWorkspace()
	again.statePath = w.statePath
	again.restore()
	if len(again.projects) != 1 || again.projects[0].dir() != dir {
		t.Fatalf("restored %q", projectNames(again))
	}

	// Without that terminal, the first one names it, as ever.
	w.closeTab(p, 1)
	if p.dir() != "/code/api" {
		t.Errorf("dir = %s", p.dir())
	}
}

func TestKeysMoveTabs(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b", "c")
	left := tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModShift}
	right := tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift}
	press(w, keyCtrlQ, left, tea.KeyPressMsg{Code: 'h', Text: "H"}, left) // stops at the end
	if got := tabNames(w, p); !slices.Equal(got, []string{"c", "a", "b"}) || p.active != 0 {
		t.Fatalf("left: %q, active %d", got, p.active)
	}
	press(w, right, tea.KeyPressMsg{Code: 'l', Text: "L"}, right)
	if got := tabNames(w, p); !slices.Equal(got, []string{"a", "b", "c"}) || p.active != 2 {
		t.Errorf("right: %q, active %d", got, p.active)
	}
}

// What a drag takes does not reach the terminals, and a release that never came
// does not leave it held.
func TestDragEnds(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b")
	screen := inside(w.paneBoxes(1)[0])
	drags(w, labelAt(t, w, 1).x+2, tabRow, [2]int{screen.X + 20, screen.Y})
	if got := (*opened)[1].mouse; len(got) != 0 {
		t.Errorf("the terminal got %v", got)
	}
	click(w, labelAt(t, w, 1).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: screen.X, Y: screen.Y})
	if w.held != nil {
		t.Error("still held with no button")
	}
	click(w, labelAt(t, w, 1).x+2, tabRow)
	press(w, keyCtrlQ)
	w.Update(tea.MouseMotionMsg{X: 0, Y: tabRow, Button: tea.MouseLeft})
	if w.held != nil || p.active != 1 {
		t.Errorf("held %v, active %d", w.held, p.active)
	}
}

// What is being dragged shows it, from the first move to the release.
func TestDragShows(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "alpha", "beta")
	hidden := func(when string) {
		t.Helper()
		for _, sign := range []string{"MOVING", "↕", "↔"} {
			if strings.Contains(text(w), sign) {
				t.Errorf("%s: %q shows:\n%s", when, sign, text(w))
			}
		}
	}
	move := func(x, y int) { w.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft}) }
	release := func() { w.Update(tea.MouseReleaseMsg{Button: tea.MouseLeft}) }

	click(w, 8, listRow+1)
	hidden("pressed")
	move(9, listRow+1)
	shows(t, w, "MOVING", "│ ↕ alpha")
	release()
	hidden("released")

	press(w, keyCtrlQ, keyT)
	tab := labelAt(t, w, 1)
	click(w, tab.x+2, tabRow)
	hidden("pressed")
	before := text(w)
	move(tab.x+3, tabRow)
	shows(t, w, "MOVING", "↔")
	// Nothing else on the bar changes place.
	column := func(screen string) string {
		line := strings.Split(screen, "\n")[tabRow]
		at, _, _ := strings.Cut(line, "+")
		return strconv.Itoa(ansi.StringWidth(at))
	}
	if column(before) != column(text(w)) {
		t.Errorf("the bar moved:\n%s\n%s", before, text(w))
	}
	release()
	hidden("released")
}
