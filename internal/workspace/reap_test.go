// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"
	"time"
)

// livedFake is a terminal that says how long its program ran.
type livedFake struct {
	*terminalFake
	lived time.Duration
}

func (p livedFake) Lifetime() time.Duration { return p.lived }

// ended gives the terminal of the project, tab and place, an end.
func ended(w *workspace, p, ti, i int) {
	w.projects[p].tabs[ti].terms[i].pane.(interface{ Close() }).Close()
}

func TestReapedTerminalLeavesWithItsTabAndProject(t *testing.T) {
	t.Parallel()
	w, opened := testWorkspace()
	press(w, keyEnter)
	w.split(w.projects[0])
	tab := w.projects[0].tabs[0]
	w.closed = nil

	ended(w, 0, 0, 1)
	w.Update(redrawMsg{})
	if len(tab.terms) != 1 || tab.terms[0].pane != paneView((*opened)[0]) || tab.focus != 0 {
		t.Fatalf("after one exit: %d terminals, focus %d, the first one kept: %v",
			len(tab.terms), tab.focus, tab.terms[0].pane == paneView((*opened)[0]))
	}
	if len(w.closed) != 0 {
		t.Fatalf("a terminal that left a tab alone was remembered as a closed tab: %d", len(w.closed))
	}

	ended(w, 0, 0, 0)
	w.Update(redrawMsg{})
	if len(w.projects) != 0 || w.typing || w.cursor != 0 {
		t.Fatalf("after the last exit: %d projects, typing %v, cursor %d", len(w.projects), w.typing, w.cursor)
	}
	if len(w.closed) != 1 {
		t.Fatalf("the tab that went with the last terminal is to be brought back: %d remembered", len(w.closed))
	}
}

func TestReapsManyInOneRedraw(t *testing.T) {
	t.Parallel()
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ)
	w.newProject()
	w.newProject()
	selected := w.projects[1]
	w.cursor = 2

	ended(w, 0, 0, 0)
	ended(w, 2, 0, 0)
	w.Update(redrawMsg{})
	if len(w.projects) != 1 || w.projects[0] != selected || w.selected() != selected || w.cursor != 1 {
		t.Fatalf("%d projects left, cursor %d, the selected one kept: %v", len(w.projects), w.cursor, w.selected() == selected)
	}
}

func TestReapLeavesWhatDidNotRun(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		setup func(w *workspace, opened []*terminalFake)
		want  int
	}{
		{"a command that did not start", func(w *workspace, _ []*terminalFake) {
			w.projects[0].tabs[0].terms[0].pane = failedPane{"no such shell"}
		}, 1},
		{"a terminal still asleep", func(w *workspace, _ []*terminalFake) {
			w.projects[0].tabs[0].terms[0].pane = asleepPane{}
		}, 1},
		{"a shell that ended as it began", func(w *workspace, opened []*terminalFake) {
			opened[0].exited = true
			w.projects[0].tabs[0].terms[0].pane = livedFake{opened[0], time.Second}
		}, 1},
		{"a shell that ran long enough", func(w *workspace, opened []*terminalFake) {
			opened[0].exited = true
			w.projects[0].tabs[0].terms[0].pane = livedFake{opened[0], time.Minute}
		}, 0},
		{"the last terminal of a pinned tab", func(w *workspace, opened []*terminalFake) {
			w.newTab(w.projects[0], startDir)
			w.pinTab(w.projects[0], w.projects[0].tabs[0])
			opened[0].exited = true
		}, 2},
		{"the only tab of a pinned project", func(w *workspace, opened []*terminalFake) {
			w.pinProject(w.projects[0])
			opened[0].exited = true
		}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w, opened := testWorkspace()
			press(w, keyEnter)
			c.setup(w, *opened)
			w.Update(redrawMsg{})
			if got := len(w.terms()); got != c.want {
				t.Fatalf("%d terminals, want %d", got, c.want)
			}
		})
	}
}

func TestReapWaitsForADialog(t *testing.T) {
	t.Parallel()
	w, opened := testWorkspace()
	press(w, keyEnter)
	w.split(w.projects[0])
	tab := w.projects[0].tabs[0]

	w.askCloseTerm(w.projects[0], 0, 1)
	if w.dialog == nil {
		t.Fatal("closing a terminal that runs asked nothing")
	}
	(*opened)[0].exited = true
	w.Update(redrawMsg{})
	if len(tab.terms) != 2 {
		t.Fatalf("a terminal was reaped under an open dialog: %d left", len(tab.terms))
	}

	press(w, keyY)
	if w.dialog != nil || len(tab.terms) != 1 || tab.terms[0].pane != paneView((*opened)[0]) {
		t.Fatalf("the dialog closed the wrong terminal or stayed: dialog %v, %d terminals", w.dialog != nil, len(tab.terms))
	}

	w.Update(redrawMsg{})
	if len(w.projects) != 0 {
		t.Fatalf("with the dialog gone the ended terminal stayed: %d projects", len(w.projects))
	}
}

func TestReapKeepsARealProgramThatEndedAtOnce(t *testing.T) {
	t.Parallel()
	w, _ := testWorkspace()
	press(w, keyEnter)
	p := startPane(t, "sh", "-c", "exit 0")
	waitExit(t, p)
	w.projects[0].tabs[0].terms[0].pane = p

	w.Update(redrawMsg{})
	if len(w.projects) != 1 {
		t.Fatalf("a real program that ended within %v was reaped: %d projects", shortestShellLife, len(w.projects))
	}
}
