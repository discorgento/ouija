// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var (
	keyShiftT    = tea.KeyPressMsg{Code: 't', Text: "T", ShiftedCode: 'T', Mod: tea.ModShift}
	keyAltShiftT = tea.KeyPressMsg{Code: 't', Mod: tea.ModAlt | tea.ModShift}
)

func TestClosedTabComesBackInItsPlace(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b", "c")
	dirs := inFolders(t, p, "a", "b", "c")
	press(w, keyCtrlQ, keyLeft, keyX, keyY) // closes the middle one, b
	if got := tabNames(w, p); !slices.Equal(got, []string{"a", "c"}) {
		t.Fatalf("closed: %q", got)
	}
	press(w, keyShiftT)
	if got := tabNames(w, p); len(got) != 3 || p.active != 1 || !w.typing {
		t.Fatalf("back: %q, active %d, typing %v", got, p.active, w.typing)
	}
	if got := p.tabs[1].current().dir; got != dirs["b"] {
		t.Errorf("in %q", got)
	}
	// A shell opens where it was.
	last := (*opened)[len(*opened)-1]
	if last.startDir != dirs["b"] {
		t.Errorf("started in %q", last.startDir)
	}
}

func TestClosedProjectTabComesBackWithItsProject(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b")
	inFolders(t, w.projects[1], "b")
	press(w, keyX, keyY) // b's only tab, and so b
	if got := projectNames(w); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("closed: %q", got)
	}
	press(w, keyShiftT)
	if got := projectNames(w); !slices.Equal(got, []string{"a", "b"}) || w.cursor != 2 {
		t.Errorf("back: %q, cursor %d", got, w.cursor)
	}
}

func TestClosedTabsComeBackLastFirstAndSayWhenThereIsNone(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b", "c")
	dirs := inFolders(t, p, "a", "b", "c")
	press(w, keyCtrlQ, keyX, keyY, keyX, keyY) // c, then b
	press(w, keyAltShiftT)                     // from anywhere
	if got := tabNames(w, p); len(got) != 2 || p.tabs[1].current().dir != dirs["b"] {
		t.Fatalf("first back: %q", got)
	}
	press(w, keyCtrlQ, keyShiftT)
	if got := p.tabs[2].current().dir; len(p.tabs) != 3 || got != dirs["c"] {
		t.Fatalf("second back: %d tabs, last in %q", len(p.tabs), got)
	}
	press(w, keyCtrlQ, keyShiftT)
	shows(t, w, "No closed tab to bring back")
}

func TestClosedTabsAreKeptInNumber(t *testing.T) {
	w, opened := testWorkspace()
	cmds := make([]string, maxClosed+3)
	for i := range cmds {
		cmds[i] = "t" + string(rune('a'+i))
	}
	withTabs(w, opened, cmds...)
	for range maxClosed + 2 {
		if w.typing { // on the board, ctrl+q asks to quit
			press(w, keyCtrlQ)
		}
		press(w, keyX, keyY)
	}
	if len(w.closed) != maxClosed {
		t.Errorf("%d kept", len(w.closed))
	}
}

// inFolders gives each tab of p a folder that exists, named after it: a closed
// tab opens again where it was only if the folder is still there.
func inFolders(t *testing.T, p *project, names ...string) map[string]string {
	t.Helper()
	root, dirs := t.TempDir(), map[string]string{}
	for i, name := range names {
		dirs[name] = filepath.Join(root, name)
		if err := os.MkdirAll(dirs[name], 0o700); err != nil {
			t.Fatal(err)
		}
		p.tabs[i].terms[0].dir = dirs[name]
	}
	return dirs
}
