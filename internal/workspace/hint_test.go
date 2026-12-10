// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"github.com/discorgento/ouija/internal/workspace/ui"
	"runtime"

	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// hover moves the mouse, with no button down, onto the cell at x, y.
func hover(w *workspace, x, y int) { w.Update(tea.MouseMotionMsg{X: x, Y: y}) }

// hintRow is the text of the rule under the tab bar, where the hint shows.
func hintRow(w *workspace) string { return strings.Split(text(w), "\n")[tabRow+1] }

// column is where s starts on row, in cells, or -1.
func column(row, s string) int {
	before, _, ok := strings.Cut(row, s)
	if !ok {
		return -1
	}
	return ansi.StringWidth(before)
}

// withClosed opens three tabs and closes two, so that ↶ shows, and returns
// the project and the label of ↶.
func withClosed(t *testing.T) (*workspace, *project, func() tabLabel) {
	t.Helper()
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b", "c")
	inFolders(t, p, "a", "b", "c")
	press(w, keyCtrlQ, keyX, keyY, keyX, keyY)
	reopen := func() tabLabel {
		t.Helper()
		for _, l := range w.tabLabels(p) {
			if l.tab == reopenTab {
				return l
			}
		}
		t.Fatal("no ↶ on the bar")
		return tabLabel{}
	}
	return w, p, reopen
}

func TestHintSaysWhatTheReopenButtonDoes(t *testing.T) {
	w, _, reopen := withClosed(t)
	says := func(typing bool, want string) {
		t.Helper()
		w.typing = typing
		l := reopen()
		hover(w, l.x+1, w.layout().tabs.Y)
		row := hintRow(w)
		if !strings.Contains(row, want) {
			t.Fatalf("typing %v: hint row %q, want %q", typing, row, want)
		}
		// The text starts under the arrow, past the space the label starts with.
		if at := column(row, "Reopen"); at != l.x+1 {
			t.Errorf("hint at column %d, arrow at %d", at, l.x+1)
		}
	}
	says(false, "Reopen a closed tab (2) · C")
	says(true, "Reopen a closed tab (2) · ctrl+q C")
	w.typing = false
	press(w, keyShiftT)
	says(false, "Reopen closed tab · T")
	says(true, chordText(runtime.GOOS, "Reopen closed tab · alt+shift+t"))
}

func TestHintLeavesWithTheMouse(t *testing.T) {
	w, p, reopen := withClosed(t)
	l := reopen()
	hover(w, l.x+1, w.layout().tabs.Y)
	if !strings.Contains(hintRow(w), "Reopen") {
		t.Fatal("no hint to begin with")
	}
	screen := inside(w.boxes(p.current())[0])
	hover(w, screen.X+2, screen.Y+2)
	if row := hintRow(w); strings.Contains(row, "Reopen") {
		t.Errorf("hint stays: %q", row)
	}
}

func TestHintHidesUnderWhatIsOnTop(t *testing.T) {
	for name, cover := range map[string]func(*workspace, *project){
		"dragging": func(w *workspace, p *project) { w.held = &drag{project: p, tab: p.tabs[0]} },
		"a dialog": func(w *workspace, _ *project) { press(w, keyR) },
		"help":     func(w *workspace, _ *project) { w.help = true },
		"inbox":    func(w *workspace, _ *project) { w.inboxOpen = true },
		"selecting": func(w *workspace, p *project) {
			w.selecting = &selection{term: p.current().current(), moved: true}
		},
		"a program's drag": func(w *workspace, p *project) { w.passing = &passing{p.current().current(), Rect{}} },
	} {
		t.Run(name, func(t *testing.T) {
			w, p, reopen := withClosed(t)
			l := reopen()
			hover(w, l.x+1, w.layout().tabs.Y)
			if !strings.Contains(hintRow(w), "Reopen") {
				t.Fatal("no hint to begin with")
			}
			cover(w, p)
			if text, _ := w.hint(); text != "" {
				t.Errorf("hint %q", text)
			}
			if row := hintRow(w); strings.Contains(row, "Reopen") {
				t.Errorf("hint shows: %q", row)
			}
		})
	}
}

func TestHintGivesWayToTheBalloon(t *testing.T) {
	w, agents := agentsWithNews(t, "api", "web")
	tell(w, agents[1], stateDone)
	reveal(w)
	if w.bannerAt().whole.W == 0 {
		t.Fatal("no balloon")
	}
	bell := w.bellRect()
	hover(w, bell.X, bell.Y)
	if text, _ := w.hint(); text == "" {
		t.Fatal("no hint for the envelope")
	}
	if strings.Contains(text(w), "Notifications · i") {
		t.Error("the hint shows over the balloon")
	}
}

func TestHintFitsANarrowScreen(t *testing.T) {
	w, opened := testWorkspace()
	withTabs(w, opened, "a")
	w.Update(tea.WindowSizeMsg{Width: 72, Height: 31})
	bell := w.bellRect()
	hover(w, bell.X, bell.Y)
	text, at := w.hint() // in the terminal, the longest the envelope says
	if text != chordText(runtime.GOOS, "Notifications · alt+shift+i") {
		t.Fatalf("hint %q", text)
	}
	if end := at.X + at.W - 1; end >= w.width {
		t.Errorf("hint ends at column %d of %d", end, w.width)
	}
	row := strings.TrimRight(hintRow(w), "─")
	if !strings.HasSuffix(strings.TrimSuffix(row, " "), chordText(runtime.GOOS, "Notifications · alt+shift+i")) {
		t.Errorf("row %q", hintRow(w))
	}
}

func TestNoBellHintOnATinyBar(t *testing.T) {
	w, opened := testWorkspace()
	withTabs(w, opened, "a")
	w.Update(tea.WindowSizeMsg{Width: 45, Height: 31})
	bar := w.layout().tabs
	if bar.W >= 40 {
		t.Fatalf("the bar is %d wide", bar.W)
	}
	for x := bar.X; x < bar.X+bar.W; x++ {
		hover(w, x, bar.Y)
		if text, _ := w.hint(); strings.HasPrefix(text, "Notifications") {
			t.Errorf("column %d: hint %q", x, text)
		}
		w.View()
	}
}

// barCell is the cell of the tab bar that is offset cells into the label of
// kind, or into the label of the tab at that place for kind 0 and up.
func barCell(t *testing.T, w *workspace, kind, offset int) (x, y int) {
	t.Helper()
	for _, l := range w.tabLabels(w.projects[0]) {
		if l.tab == kind {
			if offset < 0 {
				return l.x + l.width() + offset, w.layout().tabs.Y
			}
			return l.x + offset, w.layout().tabs.Y
		}
	}
	t.Fatalf("no label %d:\n%s", kind, text(w))
	return 0, 0
}

func TestHintNamesEachButtonAndItsKey(t *testing.T) {
	// Tabs a and b, b the active one: the keys of the menu act on it alone, and
	// in a terminal they go after ctrl+q, unless ouija has a chord for anywhere.
	flag := func(i int) func(*testing.T, *workspace) (int, int) {
		return func(t *testing.T, w *workspace) (int, int) { return barCell(t, w, i, -4) }
	}
	cross := func(i int) func(*testing.T, *workspace) (int, int) {
		return func(t *testing.T, w *workspace) (int, int) { return barCell(t, w, i, -2) }
	}
	newTab := func(t *testing.T, w *workspace) (int, int) { return barCell(t, w, addTab, 1) }
	split := func(t *testing.T, w *workspace) (int, int) { return barCell(t, w, addSplit, 1) }
	bell := func(_ *testing.T, w *workspace) (int, int) { b := w.bellRect(); return b.X, b.Y }
	for _, tt := range []struct {
		name   string
		setup  func(*workspace)
		typing bool
		cell   func(*testing.T, *workspace) (int, int)
		hint   string
	}{
		{"new tab", nil, false, newTab, "New tab · t"},
		{"split", nil, false, split, "Split · s"},
		{"envelope", nil, false, bell, "Notifications · i"},
		{"flag", nil, false, flag(1), "Pin · p"},
		{"flag of a pinned tab", func(w *workspace) { press(w, keyCtrlQ, keyP) }, false, flag(0), "Unpin · p"},
		{"close", nil, false, cross(1), "Close tab · x"},
		{"close of a split tab", func(w *workspace) { press(w, keyCtrlQ, keyS) }, false, cross(1), "Close tab"},
		{"flag of another tab", nil, false, flag(0), "Pin"},
		{"close of another tab", nil, false, cross(0), "Close tab"},
		{"new tab, typing", nil, true, newTab, "New tab · ctrl+q t"},
		{"split, typing", nil, true, split, "Split · ctrl+q s"},
		{"envelope, typing", nil, true, bell, chordText(runtime.GOOS, "Notifications · alt+shift+i")},
		{"flag, typing", nil, true, flag(1), "Pin · ctrl+q p"},
		{"close, typing", nil, true, cross(1), "Close tab · ctrl+q x"},
		{"flag of another tab, typing", nil, true, flag(0), "Pin"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w, opened := testWorkspace()
			withTabs(w, opened, "a", "b")
			if tt.setup != nil {
				tt.setup(w)
			}
			w.typing = tt.typing
			x, y := tt.cell(t, w)
			hover(w, x, y)
			if text, _ := w.hint(); text != tt.hint {
				t.Errorf("hint %q, want %q", text, tt.hint)
			}
			if row := hintRow(w); !strings.Contains(row, tt.hint) {
				t.Errorf("row %q", row)
			}
		})
	}
}

func TestNoHintOverATabsName(t *testing.T) {
	w, opened := testWorkspace()
	withTabs(w, opened, "a", "b")
	hover(w, labelAt(t, w, 0).x+2, w.layout().tabs.Y)
	if text, _ := w.hint(); text != "" {
		t.Errorf("hint %q", text)
	}
}

func TestHintFollowsTheCollapsedSidebar(t *testing.T) {
	w, opened := testWorkspace()
	withTabs(w, opened, "a")
	press(w, keyCtrlQ, keyB)
	if !w.collapsed {
		t.Fatal("the sidebar shows")
	}
	x, y := barCell(t, w, addTab, 1)
	hover(w, x, y)
	if at := column(hintRow(w), "New tab"); at != x {
		t.Errorf("hint at column %d, button at %d", at, x)
	}
}

func TestHintStaysOnTheBarSide(t *testing.T) {
	for width := 45; width <= 64; width++ {
		w, _, _ := withClosed(t)
		w.Update(tea.WindowSizeMsg{Width: width, Height: 31})
		bar := w.layout().tabs
		for x := bar.X; x < bar.X+bar.W; x++ {
			hover(w, x, bar.Y)
			said, at := w.hint()
			if said == "" {
				continue
			}
			if at.X < bar.X || at.X+at.W > w.width {
				t.Errorf("width %d, column %d: hint %q at %d..%d, bar from %d", width, x, said, at.X, at.X+at.W, bar.X)
			}
			row := hintRow(w)
			if !strings.Contains(row, "├") {
				t.Errorf("width %d, column %d: the sidebar's divider is covered: %q", width, x, row)
			}
		}
	}
}

func TestNoHintWithNoRoomUnderTheBar(t *testing.T) {
	for _, height := range []int{3, 4} {
		w, _, reopen := withClosed(t)
		w.Update(tea.WindowSizeMsg{Width: 100, Height: height})
		l := reopen()
		hover(w, l.x+1, w.layout().tabs.Y)
		if text, _ := w.hint(); text != "" {
			t.Errorf("height %d: hint %q", height, text)
		}
	}
}

// With round ends, what is filled outside the buttons has them too: the hint.
// The bell and the count of Limbo have nothing filled behind them.
func TestRoundEndsOfTheHintNotTheBellNorTheCount(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex")
	w.rounded = true
	press(w, keyCtrlQ, keyO)
	w.typing = false
	bell := w.bellRect()
	hover(w, bell.X+2, bell.Y)
	if got := textIn(w, bell); strings.Contains(got, ui.LeftCap) || strings.Contains(got, ui.RightCap) {
		t.Errorf("the bell under the mouse reads %q", got)
	}
	if row := hintRow(w); !strings.Contains(row, ui.LeftCap) || !strings.Contains(row, ui.RightCap) {
		t.Errorf("hint row %q", row)
	}
	w.openLimbo()
	if got := textIn(w, w.limboListRect()); strings.Contains(got, ui.LeftCap+"1"+ui.RightCap) {
		t.Errorf("the count of the list:\n%s", got)
	}
}

// So has the picked row of a list to pick from.
func TestRoundEndsOfThePickedRow(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex")
	w.rounded = true
	w.askSwitch()
	box, _, _ := w.dialogLayout()
	if got := textIn(w, box); !strings.Contains(got, ui.LeftCap) || !strings.Contains(got, ui.RightCap) {
		t.Errorf("no round ends on the picked row:\n%s", got)
	}
}
