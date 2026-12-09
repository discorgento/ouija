// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

var (
	keyP          = tea.KeyPressMsg{Code: 'p', Text: "p"}
	keyShiftLeft  = tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModShift}
	keyShiftRight = tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift}
	keyShiftP     = tea.KeyPressMsg{Code: 'p', Text: "P", ShiftedCode: 'P', Mod: tea.ModShift}
)

func TestPinProjectsComeFirst(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b", "c", "d")
	// Pinning the third takes it to the top; the others keep their order.
	press(w, keyUp, keyShiftP) // the cursor starts on d, the last
	if got := projectNames(w); !slices.Equal(got, []string{"c", "a", "b", "d"}) || w.cursor != 1 {
		t.Fatalf("one pinned: %q, cursor %d", got, w.cursor)
	}
	// The next one goes after it, and not before.
	press(w, keyDown, keyDown, keyDown, keyShiftP) // cursor on d
	if got := projectNames(w); !slices.Equal(got, []string{"c", "d", "a", "b"}) || w.cursor != 2 {
		t.Fatalf("two pinned: %q, cursor %d", got, w.cursor)
	}
	// Moving stays in the group: the pinned one does not leave, nor an
	// unpinned one go among them.
	press(w, keyShiftUp, keyShiftUp)
	if got := projectNames(w); !slices.Equal(got, []string{"d", "c", "a", "b"}) {
		t.Errorf("up past the first: %q", got)
	}
	press(w, keyShiftDown, keyShiftDown)
	if got := projectNames(w); !slices.Equal(got, []string{"c", "d", "a", "b"}) {
		t.Errorf("down past the last pinned: %q", got)
	}
	press(w, keyDown, keyShiftUp, keyShiftUp, keyShiftUp) // a, up
	if got := projectNames(w); !slices.Equal(got, []string{"c", "d", "a", "b"}) {
		t.Errorf("an unpinned one went among the pinned: %q", got)
	}
	// Letting go sends it to the top of the others.
	press(w, keyUp, keyShiftP) // d
	if got := projectNames(w); !slices.Equal(got, []string{"c", "d", "a", "b"}) || w.projects[1].pinned {
		t.Errorf("unpinned: %q", got)
	}
}

func TestPinnedProjectIsNotDeletedByAccident(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b")
	press(w, keyDown, keyShiftP, keyD)
	if w.dialog == nil || len(w.projects) != 2 {
		t.Fatalf("dialog %v, %d projects", w.dialog, len(w.projects))
	}
	shows(t, w, "is pinned", "Unpin it first")
	press(w, keyY) // unpins, and deletes nothing
	if len(w.projects) != 2 || w.projects[0].pinned {
		t.Errorf("%d projects, pinned %v", len(w.projects), w.projects[0].pinned)
	}
	press(w, keyD, keyY)
	if len(w.projects) != 1 {
		t.Errorf("an unpinned one stays: %q", projectNames(w))
	}
}

func TestPinTabsComeFirst(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b", "c")
	press(w, keyCtrlQ, keyP) // the third, the last one opened
	if got := tabNames(w, p); !slices.Equal(got, []string{"c", "a", "b"}) || p.active != 0 {
		t.Fatalf("pinned: %q, active %d", got, p.active)
	}
	// It cannot go down among the others, and the others cannot go up over it.
	press(w, keyShiftRight)
	if got := tabNames(w, p); !slices.Equal(got, []string{"c", "a", "b"}) {
		t.Errorf("the pinned left its group: %q", got)
	}
	press(w, keyRight, keyShiftLeft)
	if got := tabNames(w, p); !slices.Equal(got, []string{"c", "a", "b"}) {
		t.Errorf("an unpinned one went over it: %q", got)
	}
	// Closing it asks to unpin instead.
	press(w, keyLeft, keyX)
	if w.dialog == nil || len(p.tabs) != 3 {
		t.Fatalf("dialog %v, %d tabs", w.dialog, len(p.tabs))
	}
	shows(t, w, "is pinned", "⚑")
}

func TestPinsComeBack(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "workspace.json")
	w, opened := saving(path)
	withProjects(w, opened, "a", "b")
	// Saved folders must be absolute and exist on every system, which "/code/a"
	// is not on Windows.
	for _, name := range []string{"a", "b"} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, p := range w.projects {
			if w.name(p) == name {
				p.tabs[0].terms[0].dir = dir
			}
		}
	}
	press(w, keyShiftP) // b, which is selected
	w.save()

	w, _ = saving(path)
	if got := projectNames(w); !slices.Equal(got, []string{"b", "a"}) || !w.projects[0].pinned || w.projects[1].pinned {
		t.Errorf("restored: %q", got)
	}
}

func TestPinByClicking(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b")
	// The ◇ of the second card.
	r := pinButton(w.layout().side.W, listRow+cardRows)
	click(w, r.X, r.Y)
	if got := projectNames(w); !slices.Equal(got, []string{"b", "a"}) || !w.projects[0].pinned {
		t.Fatalf("pinned by click: %q", got)
	}
	shows(t, w, "⚑")
	click(w, r.X, listRow+1) // the same button, now on the first card
	if got := projectNames(w); !slices.Equal(got, []string{"b", "a"}) || w.projects[0].pinned {
		t.Errorf("let go by click: %q", got)
	}

	w, opened = testWorkspace()
	p := withTabs(w, opened, "x", "y")
	l := labelAt(t, w, 1)
	click(w, l.x+l.width()-4, tabRow) // the flag of the second tab
	if got := tabNames(w, p); !slices.Equal(got, []string{"y", "x"}) || !p.tabs[0].pinned {
		t.Errorf("tab pinned by click: %q", got)
	}
}

func TestFlagChangesColorUnderTheMouse(t *testing.T) {
	w, _ := testWorkspace()
	r := Rect{X: 10, Y: 3, W: 1, H: 1}
	for _, pinned := range []bool{false, true} {
		w.mouseAt = Rect{}
		idle := w.pinMark(r, nil, pinned)
		w.mouseAt = r
		over := w.pinMark(r, nil, pinned)
		if idle == over || ansi.Strip(idle) != ansi.Strip(over) {
			t.Errorf("pinned %v: %q, then %q", pinned, idle, over)
		}
	}
}
