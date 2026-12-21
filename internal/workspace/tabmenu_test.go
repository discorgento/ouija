// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// rightClickTab right clicks the label of the first project's tab i, and lets
// the button go.
func rightClickTab(t *testing.T, w *workspace, i int) {
	t.Helper()
	x, y := labelAt(t, w, i).x+2, w.layout().tabs.Y
	w.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseRight})
	w.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseRight})
	if w.tabMenu == nil {
		t.Fatalf("no menu for tab %d:\n%s", i+1, text(w))
	}
}

// menuRows are the lines inside the frame of the menu, as they show.
func menuRows(t *testing.T, w *workspace) (rows []string) {
	t.Helper()
	r := w.tabMenuRect()
	if r.W == 0 {
		t.Fatal("the menu has no place")
	}
	lines := strings.Split(text(w), "\n")
	for y := r.Y + 1; y < r.Y+r.H-1; y++ {
		rows = append(rows, ansi.Cut(lines[y], r.X+1, r.X+r.W-1))
	}
	return rows
}

// menuClick clicks the item k of the menu, lets the button go and returns the
// command of the click.
func menuClick(w *workspace, k int) tea.Cmd {
	r := w.tabMenuRect()
	x, y := r.X+2, r.Y+1+k
	_, cmd := w.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	return cmd
}

func TestRightClickOnATabOpensItsMenu(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b")
	rightClickTab(t, w, 0)
	rows := menuRows(t, w)
	for k, want := range [][]string{{"Rename", "r"}, {"Pin", "p"}, {"Rest", "in", "Limbo", "o"}, {"Remind", "me…", "m"}, {"Close", "x"}} {
		if got := strings.Fields(rows[k]); !slices.Equal(got, want) {
			t.Errorf("item %d reads %q", k, rows[k])
		}
	}
	if p.active != 1 || !w.typing {
		t.Errorf("active %d, typing %v", p.active, w.typing)
	}
	// Under the label of the tab, from the rule under the bar.
	if r, l := w.tabMenuRect(), labelAt(t, w, 0); r.X != l.x || r.Y != w.layout().tabs.Y+1 || r.H != 8 {
		t.Errorf("menu at %+v, the label at %d", r, l.x)
	}
	// A hint would go where the menu is, and nothing but its items is clicked on.
	b, r := labelAt(t, w, 1), w.tabMenuRect()
	flag := b.x + b.width() - 4
	w.Update(tea.MouseMotionMsg{X: flag, Y: w.layout().tabs.Y})
	if text, _ := w.hint(); text != "" {
		t.Errorf("hint %q", text)
	}
	// a runs a program, which cannot rest.
	for k, hand := range []bool{true, true, false, true, true, false} {
		if got := w.onIcon(r.X+2, r.Y+1+k); got != hand {
			t.Errorf("hand over row %d: %v", k, got)
		}
	}
	if w.onIcon(flag, w.layout().tabs.Y) {
		t.Error("a hand over the flag of another tab")
	}
}

// tabsAB opens tabs a and b, b active, and the menu of a.
func tabsAB(t *testing.T) (w *workspace, p *project, a, b *tab) {
	t.Helper()
	w, opened := testWorkspace()
	p = withTabs(w, opened, "a", "b")
	rightClickTab(t, w, 0)
	return w, p, p.tabs[0], p.tabs[1]
}

func TestTabMenuActsOnItsTab(t *testing.T) {
	t.Run("r renames it", func(t *testing.T) {
		w, p, a, b := tabsAB(t)
		press(w, keyR)
		shows(t, w, "Rename tab", "> a")
		typed(w, "first")
		press(w, keyEnter)
		if a.title != "first" || b.title != "" || p.current() != b || w.tabMenu != nil {
			t.Errorf("titles %q %q, active %d, menu %v", a.title, b.title, p.active, w.tabMenu)
		}
	})
	t.Run("p pins it", func(t *testing.T) {
		w, p, a, b := tabsAB(t)
		press(w, keyP)
		if !a.pinned || b.pinned || p.current() != b || w.tabMenu != nil {
			t.Errorf("pinned %v %v, active %d, menu %v", a.pinned, b.pinned, p.active, w.tabMenu)
		}
	})
	t.Run("x asks to close it", func(t *testing.T) {
		w, p, _, _ := tabsAB(t)
		press(w, keyX)
		shows(t, w, "Close tab 1 (a)?")
		press(w, keyY)
		if got := tabNames(w, p); !slices.Equal(got, []string{"b"}) {
			t.Errorf("tabs %q", got)
		}
	})
	t.Run("a click on an item", func(t *testing.T) {
		w, p, a, b := tabsAB(t)
		menuClick(w, 1)
		if !a.pinned || b.pinned || p.current() != b || w.tabMenu != nil {
			t.Fatalf("pinned %v %v, active %d, menu %v", a.pinned, b.pinned, p.active, w.tabMenu)
		}
		rightClickTab(t, w, 0)
		if got := strings.Fields(menuRows(t, w)[1]); !slices.Equal(got, []string{"Unpin", "p"}) {
			t.Errorf("item 1 reads %q", got)
		}
		menuClick(w, 4)
		shows(t, w, "Tab 1 (a) is pinned")
		press(w, keyEsc)
		rightClickTab(t, w, 0)
		if menuClick(w, 0) == nil {
			t.Error("the cursor of the field does not start")
		}
		shows(t, w, "Rename tab", "> a")
	})
	t.Run("the arrows and enter", func(t *testing.T) {
		w, _, a, _ := tabsAB(t)
		press(w, keyDown, keyEnter)
		if !a.pinned {
			t.Fatal("enter did not pin it")
		}
		// a runs a program: Rest in Limbo is passed over.
		rightClickTab(t, w, 0)
		press(w, keyDown, keyDown, keyDown, keyEnter)
		shows(t, w, "Tab 1 (a) is pinned")
		press(w, keyEsc)
		rightClickTab(t, w, 0)
		press(w, keyUp, keyEnter)
		shows(t, w, "Tab 1 (a) is pinned")
	})
}

func TestTabMenuRestsAnAgentTab(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	codex := p.tabs[1]
	rightClickTab(t, w, 0)
	if why := strings.TrimSpace(menuRows(t, w)[5]); why != "" {
		t.Errorf("says %q", why)
	}
	press(w, keyO)
	if len(w.limbo) != 1 || len(p.tabs) != 1 || p.tabs[0] != codex || w.tabMenu != nil {
		t.Fatalf("%d resting, %d tabs, menu %v", len(w.limbo), len(p.tabs), w.tabMenu)
	}
	if w.note != "☾ claude rests in Limbo." {
		t.Errorf("note %q", w.note)
	}
}

func TestTabMenuSaysWhyATabCannotRest(t *testing.T) {
	t.Run("a shell", func(t *testing.T) {
		w, _ := testWorkspace()
		press(w, keyEnter)
		p := w.projects[0]
		rightClickTab(t, w, 0)
		rows := menuRows(t, w)
		if got := strings.Fields(rows[2]); !slices.Equal(got, []string{"Rest", "in", "Limbo", "o"}) {
			t.Errorf("item 2 reads %q", rows[2])
		}
		if why := strings.TrimSpace(rows[5]); why != "#1 runs a shell" {
			t.Errorf("says %q", why)
		}
		if off := w.tabMenuItems()[2].off; off != "#1 runs a shell" {
			t.Errorf("off %q", off)
		}
		press(w, keyO)
		if len(w.limbo) != 0 || len(p.tabs) != 1 || w.tabMenu != nil {
			t.Fatalf("%d resting, %d tabs, menu %v", len(w.limbo), len(p.tabs), w.tabMenu)
		}
		if w.note != "Only agents rest in Limbo: #1 runs a shell." {
			t.Errorf("note %q", w.note)
		}
	})
	t.Run("pinned", func(t *testing.T) {
		w, _, p := agentTabs(t, "claude")
		press(w, keyCtrlQ, keyP)
		rightClickTab(t, w, 0)
		rows := menuRows(t, w)
		if got := strings.Fields(rows[1]); !slices.Equal(got, []string{"Unpin", "p"}) {
			t.Errorf("item 1 reads %q", rows[1])
		}
		if why := strings.TrimSpace(rows[5]); why != "pinned: unpin it first" {
			t.Errorf("says %q", why)
		}
		press(w, keyO)
		if len(w.limbo) != 0 || len(p.tabs) != 1 {
			t.Fatalf("%d resting, %d tabs", len(w.limbo), len(p.tabs))
		}
	})
}

func TestTabMenuAsksWhenTheAgentIsBusy(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[0].current().state = stateWorking
	rightClickTab(t, w, 0)
	press(w, keyO)
	if d := w.dialog; d == nil || d.title != "Rest tab 1 (claude)?" || w.tabMenu != nil {
		t.Fatalf("dialog %+v, menu %v", d, w.tabMenu)
	}
	press(w, keyY)
	if len(w.limbo) != 1 || len(p.tabs) != 1 {
		t.Errorf("%d resting, %d tabs", len(w.limbo), len(p.tabs))
	}
}

func TestTabMenuClosesOnEscAClickAwayOrOuijaKeys(t *testing.T) {
	t.Run("esc", func(t *testing.T) {
		w, p, _, _ := tabsAB(t)
		press(w, keyEsc)
		if w.tabMenu != nil || w.dialog != nil || len(p.tabs) != 2 || p.active != 1 || !w.typing {
			t.Errorf("menu %v, dialog %v, %d tabs, active %d", w.tabMenu, w.dialog, len(p.tabs), p.active)
		}
	})
	t.Run("a click on a terminal", func(t *testing.T) {
		w, opened := testWorkspace()
		p := withTabs(w, opened, "a", "b")
		rightClickTab(t, w, 0)
		screen := inside(w.boxes(p.current())[0])
		x, y := screen.X+screen.W-1, screen.Y+screen.H-1
		click(w, x, y)
		w.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
		if w.tabMenu != nil {
			t.Fatal("still open")
		}
		// The click only closes it.
		if got := (*opened)[1].mouse; len(got) != 0 {
			t.Errorf("the terminal got %v", got)
		}
	})
	t.Run("alt+shift+t", func(t *testing.T) {
		w, opened := testWorkspace()
		p := withTabs(w, opened, "a", "b", "c")
		inFolders(t, p, "a", "b", "c") // a closed tab comes back only in a real folder
		press(w, keyCtrlQ, keyX, keyY) // c
		rightClickTab(t, w, 0)
		press(w, keyAltShiftT)
		if w.tabMenu != nil || len(p.tabs) != 3 {
			t.Errorf("menu %v, %d tabs", w.tabMenu, len(p.tabs))
		}
	})
	t.Run("a screen too small for it", func(t *testing.T) {
		w, _, _, _ := tabsAB(t)
		w.Update(tea.WindowSizeMsg{Width: 100, Height: 9})
		if w.tabMenu != nil {
			t.Error("still open")
		}
	})
	t.Run("letters", func(t *testing.T) {
		w, opened := testWorkspace()
		withTabs(w, opened, "a", "b")
		rightClickTab(t, w, 0)
		typed(w, "abz?q ")
		w.Update(tea.PasteMsg{Content: "pasted"})
		if w.tabMenu == nil || w.dialog != nil || w.help || !w.typing {
			t.Fatalf("menu %v, dialog %v, help %v, typing %v", w.tabMenu, w.dialog, w.help, w.typing)
		}
		for i, p := range *opened {
			if len(p.keys)+len(p.pastes) != 0 {
				t.Errorf("terminal %d got %q %q", i, p.keys, p.pastes)
			}
		}
		// ctrl+q is ouija's: it closes the menu and goes back to it.
		press(w, keyCtrlQ)
		if w.tabMenu != nil || w.typing {
			t.Errorf("menu %v, typing %v", w.tabMenu, w.typing)
		}
	})
}

func TestSpaceOpensTheMenuOfTheTab(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if w.tabMenu == nil || w.tabMenu.tab != p.tabs[p.active] || !w.tabMenu.keyed {
		t.Fatalf("menu %+v", w.tabMenu)
	}
	press(w, keyM)
	if w.tabMenu != nil || w.dialog == nil {
		t.Error("its letters do not act")
	}
}
