// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Dragging the rule over the agents gives them more rows, which are saved, and a
// double click gives the choice back.
func TestAgentRuleIsDraggedAndEvensOut(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	before := w.agentRule()
	if before.W == 0 {
		t.Fatalf("no rule\n%s", text(w))
	}
	w.Update(tea.MouseClickMsg{X: 3, Y: before.Y, Button: tea.MouseLeft})
	w.Update(tea.MouseMotionMsg{X: 3, Y: before.Y - 5, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: 3, Y: before.Y - 5, Button: tea.MouseLeft})
	after := w.agentRule()
	if after.Y != before.Y-5 {
		t.Fatalf("the rule is at %d, not %d", after.Y, before.Y-5)
	}
	if got := w.snapshot().AgentRows; got != w.agentRows || got == 0 {
		t.Fatalf("saved %d, set %d", got, w.agentRows)
	}
	for range 2 {
		w.Update(tea.MouseClickMsg{X: 3, Y: after.Y, Button: tea.MouseLeft})
		w.Update(tea.MouseReleaseMsg{X: 3, Y: after.Y, Button: tea.MouseLeft})
		after = w.agentRule()
	}
	if w.agentRows != 0 || after.Y != before.Y {
		t.Fatalf("not evened out: %d rows, rule at %d", w.agentRows, after.Y)
	}
}
