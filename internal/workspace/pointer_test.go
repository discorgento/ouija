// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// shapeAsked is the pointer shape that the commands of an update ask of the
// terminal, or "" with none.
func shapeAsked(t *testing.T, cmd tea.Cmd) string {
	t.Helper()
	if cmd == nil {
		return ""
	}
	raw, ok := cmd().(tea.RawMsg)
	if !ok {
		t.Fatalf("not a raw message")
	}
	return raw.Msg.(string)
}

func TestPointerIsAHandOverAnIconOnly(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b")
	side := w.layout().side.W
	flag, cross := pinButton(side, listRow), deleteButton(side, listRow)
	move := func(x, y int) string {
		return shapeAsked(t, w.pointer(tea.Mouse{X: x, Y: y}))
	}
	hand, normal := ansi.SetPointerShape(handPointer), ansi.SetPointerShape(defaultPointer)

	if got := move(3, listRow+1); got != "" { // already the terminal's own
		t.Errorf("off an icon: %q", got)
	}
	if got := move(flag.X, flag.Y); got != hand {
		t.Errorf("on the flag: %q", got)
	}
	if got := move(flag.X, flag.Y); got != "" { // no sequence for each move
		t.Errorf("still on it: %q", got)
	}
	if got := move(cross.X, cross.Y); got != "" { // from one icon to the next
		t.Errorf("on the ×: %q", got)
	}
	if got := move(flag.X-1, flag.Y); got != normal {
		t.Errorf("beside it: %q", got)
	}
	// A card's name and its row are not icons.
	if got := move(flag.X-6, flag.Y); got != "" {
		t.Errorf("on the name: %q", got)
	}
	// Under a dialog nothing is clicked on but its buttons.
	move(flag.X, flag.Y)
	press(w, keyD)
	if w.dialog == nil {
		t.Fatal("no dialog")
	}
	if got := move(flag.X, flag.Y); got != normal {
		t.Errorf("under a dialog: %q", got)
	}
}

func TestPointerIsAHandOverTheIconsOfTabs(t *testing.T) {
	w, opened := testWorkspace()
	withTabs(w, opened, "a", "b")
	l := labelAt(t, w, 1)
	end, y := l.x+l.width(), w.layout().tabs.Y
	hand := ansi.SetPointerShape(handPointer)
	for _, x := range []int{end - 4, end - 2} {
		w.shape = ""
		if got := shapeAsked(t, w.pointer(tea.Mouse{X: x, Y: y})); got != hand {
			t.Errorf("at %d of the tab ending at %d: %q", x, end, got)
		}
	}
	w.shape = ""
	if got := shapeAsked(t, w.pointer(tea.Mouse{X: end - 6, Y: y})); got != "" {
		t.Errorf("on the name: %q", got)
	}
}

func TestPointerIsAHandOverTheButtons(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a")
	side := w.layout().side.W
	for name, at := range map[string]cell{
		"new project":  {3, buttonRow},
		"hide sidebar": {side - closeWidth, logoRow},
	} {
		if !w.onIcon(at.x, at.y) {
			t.Errorf("%s at %v is not a hand", name, at)
		}
	}
	if w.onIcon(3, buttonRow+1) || w.onIcon(3, logoRow) {
		t.Error("beside the buttons is a hand")
	}
	w.toggleSidebar()
	a := w.layout()
	if !w.onIcon(a.tabs.X+1, a.tabs.Y) {
		t.Error("show sidebar is not a hand")
	}
}

func TestPointerIsAHandOverTheWelcomeButton(t *testing.T) {
	w, _ := testWorkspace()
	w.View()
	_, button, _ := w.welcome()
	if !w.onIcon(button.X+1, button.Y) {
		t.Errorf("new project on the welcome screen at %v is not a hand", button)
	}
	if w.onIcon(button.X-1, button.Y) {
		t.Error("beside it is a hand")
	}
}

func TestPointerIsAHandOverTheWelcomeAgents(t *testing.T) {
	w, _ := testWorkspace()
	w.installed = []string{"claude", "codex"}
	w.View()
	_, _, agents := w.welcome()
	if len(agents) != 2 {
		t.Fatalf("%d agent buttons", len(agents))
	}
	for _, a := range agents {
		if !w.onIcon(a.place.X+1, a.place.Y) {
			t.Errorf("%s at %v is not a hand", a.name, a.place)
		}
	}
	if w.onIcon(agents[0].place.X-1, agents[0].place.Y) {
		t.Error("beside them is a hand")
	}
}

func TestPointerIsAHandOverTheButtonsOfTheTabBar(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b")
	inFolders(t, p, "a", "b")
	press(w, keyCtrlQ, keyX, keyY) // a closed tab to bring back
	y := w.layout().tabs.Y
	seen := map[int]bool{}
	for _, l := range w.tabLabels(p) {
		if l.tab != addTab && l.tab != addSplit && l.tab != reopenTab {
			continue
		}
		seen[l.tab] = true
		for _, x := range []int{l.x, l.x + l.width() - 1} {
			if !w.onIcon(x, y) {
				t.Errorf("no hand at %d, on %q", x, l.text)
			}
		}
	}
	for _, tab := range []int{addTab, addSplit, reopenTab} {
		if !seen[tab] {
			t.Errorf("button %d is not on the tab bar", tab)
		}
	}
}

func TestPointerIsAHandOverTheCloseOfATerminal(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a")
	press(w, keyCtrlQ, keyS) // a second terminal beside it
	boxes := w.boxes(p.current())
	if len(boxes) < 2 {
		t.Fatalf("%d terminals", len(boxes))
	}
	for i, box := range boxes {
		b := headerButton(box)
		if !w.onIcon(b.X+1, b.Y) {
			t.Errorf("no hand over the × of terminal %d", i)
		}
		if w.onIcon(b.X-3, b.Y) {
			t.Errorf("a hand beside the × of terminal %d", i)
		}
	}
}

func TestPointerIsAHandOverTheButtonsOfADialog(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b")
	press(w, keyD)
	if w.dialog == nil {
		t.Fatal("no dialog")
	}
	_, yes, no := w.dialogLayout()
	for name, b := range map[string]Rect{"yes": yes, "no": no} {
		if !w.onIcon(b.X+1, b.Y) {
			t.Errorf("no hand over %q", name)
		}
		if w.onIcon(b.X-1, b.Y) && !yes.has(b.X-1, b.Y) && !no.has(b.X-1, b.Y) {
			t.Errorf("a hand beside %q", name)
		}
	}
	// What was an icon under the dialog is not one now.
	side := w.layout().side.W
	flag := pinButton(side, listRow)
	if w.onIcon(flag.X, flag.Y) {
		t.Error("a hand over an icon under the dialog")
	}
}
