// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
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
