// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var keyShiftN = tea.KeyPressMsg{Code: 'n', Text: "N", ShiftedCode: 'N', Mod: tea.ModShift}

// splitOf is a workspace with one tab of two terminals, running claude and
// codex, typing in the second.
func splitOf(t *testing.T) (*workspace, *[]*terminalFake) {
	t.Helper()
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS)
	(*opened)[0].command, (*opened)[1].command = "claude", "codex"
	w.View()
	return w, opened
}

func TestWorkspaceRenamesATerminalWithTheKey(t *testing.T) {
	w, _ := splitOf(t)
	press(w, keyCtrlQ, keyShiftN)
	shows(t, w, "Rename terminal", "> codex", "Leave empty for the automatic name.")
	typed(w, "tests")
	press(w, keyEnter)
	shows(t, w, "● tests", "● claude", "1 ● tests +1 ⚑ ×")
	if w.dialog != nil || w.typing {
		t.Errorf("dialog %v, typing %v", w.dialog, w.typing)
	}
	// The field starts with the given name, and emptied goes back to automatic.
	press(w, keyShiftN)
	shows(t, w, "> tests")
	erase(w, 5)
	shows(t, w, "> codex")
	press(w, keyEnter)
	shows(t, w, "● codex", "1 ● codex +1 ⚑ ×")
	// Spaces alone are empty too.
	press(w, keyShiftN)
	typed(w, "   ")
	press(w, keyEnter)
	shows(t, w, "● codex", "1 ● codex +1 ⚑ ×")
}

func TestWorkspaceTabNameBeatsTerminalName(t *testing.T) {
	w, _ := splitOf(t)
	press(w, keyCtrlQ, keyShiftN)
	typed(w, "tests")
	press(w, keyEnter, keyR)
	typed(w, "pair")
	press(w, keyEnter)
	shows(t, w, "1 ● pair +1 ⚑ ×", "● tests")
}

func TestWorkspaceTerminalNameIsCut(t *testing.T) {
	w, _ := splitOf(t)
	press(w, keyCtrlQ, keyShiftN)
	typed(w, strings.Repeat("é", 50))
	press(w, keyEnter)
	if got := w.projects[0].current().terms[1].name; got != strings.Repeat("é", 40) {
		t.Errorf("name %q", got)
	}
}

func TestWorkspaceTerminalNameLeavesTheAgentAlone(t *testing.T) {
	w, opened := splitOf(t)
	term := w.projects[0].current().terms[1]
	before, _ := w.marker(term.command, term.shown())
	press(w, keyCtrlQ, keyShiftN)
	typed(w, "tests")
	press(w, keyEnter)
	after, _ := w.marker(term.command, term.shown())
	if (*opened)[1].command != "codex" || term.command != "codex" || before != after {
		t.Errorf("runs %q, term %q, marker %q then %q", (*opened)[1].command, term.command, before, after)
	}
}

// clickHeader presses and releases button on the header row of terminal j's
// box, dx columns in from its left edge.
func clickHeader(w *workspace, j, dx int, button tea.MouseButton) {
	box := w.boxes(w.projects[0].current())[j]
	at := func(x, y int) {
		w.Update(tea.MouseClickMsg{X: x, Y: y, Button: button})
		w.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: button})
	}
	at(box.X+dx, box.Y+1)
}

func TestWorkspaceRenamesATerminalWithTheMouse(t *testing.T) {
	for _, save := range []string{"Save (enter)", "Cancel (esc)"} {
		w, _ := splitOf(t)
		p := w.projects[0]
		clickHeader(w, 0, 3, tea.MouseRight)
		shows(t, w, "Rename terminal", "> claude")
		// Right click does not switch to what it renames.
		if p.current().focus != 1 || !w.typing || p.active != 0 {
			t.Fatalf("focus %d, typing %v, active %d", p.current().focus, w.typing, p.active)
		}
		typed(w, "api")
		clickOn(t, w, save, 2)
		want := "● api"
		if save == "Cancel (esc)" {
			want = "● claude"
		}
		shows(t, w, want, "● codex")
		if w.dialog != nil || p.current().focus != 1 || !w.typing {
			t.Errorf("%s: dialog %v, focus %d, typing %v", save, w.dialog, p.current().focus, w.typing)
		}
	}
}

func TestWorkspaceRightClickElsewhereRenamesNoTerminal(t *testing.T) {
	w, opened := splitOf(t)
	box := w.boxes(w.projects[0].current())[0]
	for name, at := range map[string][2]int{
		"the close button": {headerButton(box).X, box.Y + 1},
		"the top border":   {box.X + 3, box.Y},
		"the rule":         {box.X + 3, box.Y + 2},
	} {
		w.Update(tea.MouseClickMsg{X: at[0], Y: at[1], Button: tea.MouseRight})
		w.Update(tea.MouseReleaseMsg{X: at[0], Y: at[1], Button: tea.MouseRight})
		if w.dialog != nil {
			t.Errorf("right click on %s opened %q", name, w.dialog.title)
			w.dialog = nil
		}
	}
	for i, p := range *opened {
		if len(p.mouse) != 0 {
			t.Errorf("terminal %d got %v", i, p.mouse)
		}
	}
	// A left click on the header only focuses.
	clickHeader(w, 0, 3, tea.MouseLeft)
	if w.dialog != nil || w.projects[0].current().focus != 0 {
		t.Errorf("dialog %v, focus %d", w.dialog, w.projects[0].current().focus)
	}
}

func TestWorkspaceTerminalNamesComeBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	w, _ := saving(path)
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyQ, keyY)
	if data, _ := os.ReadFile(path); strings.Contains(string(data), "titles") {
		t.Errorf("automatic names are saved:\n%s", data)
	}
	w, opened := saving(path)
	terms := w.projects[0].tabs[0].terms
	if len(terms) != 2 {
		t.Fatalf("%d terminals", len(terms))
	}
	// Renaming an asleep terminal starts nothing.
	press(w, keyDown)
	w.projects[0].tabs[0].focus = 1
	press(w, keyShiftN)
	typed(w, "tests")
	press(w, keyEnter, keyQ, keyY)
	if len(*opened) != 0 {
		t.Fatalf("started %d terminals", len(*opened))
	}
	w, _ = saving(path)
	terms = w.projects[0].tabs[0].terms
	if terms[0].name != "" || terms[1].name != "tests" {
		t.Errorf("names %q and %q", terms[0].name, terms[1].name)
	}
	if got := w.paneName(terms[1]); got != "tests" {
		t.Errorf("shown as %q", got)
	}
}

// A file from before the names still opens, and a name in one is not trusted.
func TestWorkspaceReadsTerminalNames(t *testing.T) {
	abs := filepath.ToSlash(startDir)
	both := `"` + abs + `","` + abs + `"`
	for _, tt := range []struct {
		folders, titles string
		want            []string
	}{
		{both, ``, []string{"", ""}},
		{both, `"titles":["a","b"],`, []string{"a", "b"}},
		{both, `"titles":["a"],`, []string{"a", ""}},
		{both, `"titles":["a","b","c"],`, []string{"a", "b"}},
		{`"relative","` + abs + `"`, `"titles":["x","y"],`, []string{"y"}},
		{both, `"titles":["` + strings.Repeat("é", 50) + `",""],`, []string{strings.Repeat("é", 40), ""}},
		{both, `"titles":[" \u001b\n ","b"],`, []string{"", "b"}},
	} {
		path := filepath.Join(t.TempDir(), "workspace.json")
		write(t, path, `{"version":1,"projects":[{"tabs":[{`+tt.titles+`"folders":[`+tt.folders+`]}]}]}`)
		w, _ := saving(path)
		if len(w.projects) != 1 {
			t.Fatalf("%q: %d projects", tt.titles, len(w.projects))
		}
		var got []string
		for _, term := range w.projects[0].tabs[0].terms {
			got = append(got, term.name)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%q over %q: names %q, want %q", tt.titles, tt.folders, got, tt.want)
		}
	}
}

// Limbo calls a rested tab what the tab bar did: its own name, or else the name
// given to its focused terminal, or else the agent it runs.
func TestRestNamesTheTabAfterTheTerminal(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, keyShiftN)
	typed(w, "api")
	press(w, keyEnter)
	shows(t, w, "2 ● api ⚑ ×")
	press(w, keyO)
	if w.note != "☾ api rests in Limbo." || len(w.limbo) != 1 || restName(w.limbo[0]) != "api" {
		t.Fatalf("note %q, %d resting", w.note, len(w.limbo))
	}
	w.invoke(0)
	if w.note != "api invoked from Limbo." || p.tabs[1].terms[0].name != "api" {
		t.Errorf("note %q, name %q", w.note, p.tabs[1].terms[0].name)
	}
	// The tab's own name goes first, and the other terminals do not count.
	press(w, keyCtrlQ, keyR) // invoking it went back to typing
	typed(w, "pair")
	press(w, keyEnter, keyO)
	if got := restName(w.limbo[0]); got != "pair" {
		t.Errorf("rested as %q", got)
	}
}

// The note with the model and the effort of the last answer comes after the
// name the user gave, and the name is what is cut for it to stay in sight.
func TestWorkspaceTerminalNameKeepsTheAnswerNote(t *testing.T) {
	w, _ := splitOf(t)
	press(w, keyCtrlQ, keyTab, keyShiftN)
	typed(w, "api")
	press(w, keyEnter)
	w.projects[0].current().terms[0].answeredBy = "opus 5.5 · high"
	shows(t, w, "● api (opus 5.5 · high)", "● codex")
}
