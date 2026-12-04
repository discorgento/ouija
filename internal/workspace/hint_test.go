// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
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
	l := reopen()
	hover(w, l.x+1, w.layout().tabs.Y)
	row := hintRow(w)
	if !strings.Contains(row, "Reopen a closed tab (2) · C") {
		t.Fatalf("hint row %q", row)
	}
	// The text starts under the arrow, past the space the label starts with.
	if at := column(row, "Reopen"); at != l.x+1 {
		t.Errorf("hint at column %d, button at %d", at, l.x)
	}
	press(w, keyShiftT)
	l = reopen()
	hover(w, l.x+1, w.layout().tabs.Y)
	if row := hintRow(w); !strings.Contains(row, "Reopen closed tab · T") {
		t.Errorf("with one closed: %q", row)
	}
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
	text, at := w.hint()
	if text != "Notifications · i" {
		t.Fatalf("hint %q", text)
	}
	if end := at.X + at.W - 1; end >= w.width {
		t.Errorf("hint ends at column %d of %d", end, w.width)
	}
	row := strings.TrimRight(hintRow(w), "─")
	if !strings.HasSuffix(strings.TrimSuffix(row, " "), "Notifications · i") {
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
	hover(w, bar.X+bar.W-1, bar.Y)
	if text, _ := w.hint(); text != "" {
		t.Errorf("hint %q", text)
	}
	w.View()
}
