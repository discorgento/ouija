package workspace

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var (
	keyZ         = tea.KeyPressMsg{Code: 'z', Text: "z"}
	keyShiftUp   = tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModShift}
	keyShiftDown = tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift}
)

// last is the size a terminal was given last.
func last(p *terminalFake) [2]int { return p.sizes[len(p.sizes)-1] }

func TestZoomShowsOneTerminalAlone(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ)
	first, second := (*opened)[0], (*opened)[1]
	first.screen, second.screen = "the first", "the second"
	whole := inside(w.paneBoxes(1)[0])
	half := last(first)

	press(w, keyZ)
	if got := last(second); got != [2]int{whole.W, whole.H} {
		t.Errorf("zoomed size %v, want %dx%d", got, whole.W, whole.H)
	}
	shows(t, w, "the second", "(zoom, +1)")
	if strings.Contains(text(w), "the first") {
		t.Errorf("the other one shows:\n%s", text(w))
	}
	// The focus takes the zoom with it.
	press(w, keyTab)
	shows(t, w, "the first")
	if got := last(first); got != [2]int{whole.W, whole.H} {
		t.Errorf("focused size %v", got)
	}
	// A click types into the one in sight.
	click(w, whole.X+1, whole.Y+1)
	if !w.typing || w.projects[0].current().focus != 0 {
		t.Errorf("typing %v, focus %d", w.typing, w.projects[0].current().focus)
	}
	w.Update(tea.KeyPressMsg{Code: 'z', Mod: tea.ModAlt | tea.ModShift})
	shows(t, w, "the first", "the second")
	if got := last(first); got != half {
		t.Errorf("size %v, want %v", got, half)
	}
	// A split ends it, and a tab with one terminal has none.
	press(w, keyCtrlQ, keyZ, keyS)
	if w.projects[0].current().zoom {
		t.Error("zoomed after a split")
	}
	press(w, keyCtrlQ, keyT, keyCtrlQ, keyZ)
	if w.projects[0].current().zoom {
		t.Error("zoomed with one terminal")
	}
}

func TestHiddenSidebarSaysWhoWaits(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ, keyN, keyCtrlQ, keyB)
	shows(t, w, " » ")
	if strings.Contains(text(w), "! 1") {
		t.Fatal("nobody waits")
	}
	(*opened)[0].command, (*opened)[0].screen = "claude", "WAITING"
	read(w, 0)
	shows(t, w, "» ! 1", "1 sh ×")
	clickOn(t, w, "! 1", 1)
	if w.collapsed {
		t.Error("a click on the count did not show the sidebar")
	}
}

func TestProjectsMove(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyN, keyCtrlQ, keyN, keyCtrlQ)
	for i, dir := range []string{"/code/a", "/code/b", "/code/c"} {
		(*opened)[i].dir = dir
	}
	w.View()
	names := func() (all []string) {
		for _, p := range w.projects {
			all = append(all, w.name(p))
		}
		return all
	}
	press(w, keyShiftUp)
	if got := names(); !slices.Equal(got, []string{"a", "c", "b"}) || w.cursor != 2 {
		t.Fatalf("up: %q, cursor %d", got, w.cursor)
	}
	press(w, tea.KeyPressMsg{Code: 'k', Text: "K"}, keyShiftUp)
	if got := names(); !slices.Equal(got, []string{"c", "a", "b"}) || w.cursor != 1 {
		t.Fatalf("to the top: %q, cursor %d", got, w.cursor)
	}
	press(w, keyShiftDown)
	if got := names(); !slices.Equal(got, []string{"a", "c", "b"}) || w.cursor != 2 {
		t.Errorf("down: %q, cursor %d", got, w.cursor)
	}
	press(w, keyUp, keyUp, keyShiftUp) // on the button
	if got := names(); !slices.Equal(got, []string{"a", "c", "b"}) {
		t.Errorf("from the button: %q", got)
	}
}
