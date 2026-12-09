// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The credit is at the right end of the toolbar, with its heart, and a click on it
// opens the link.
func TestCreditIsALinkAtTheEndOfTheToolbar(t *testing.T) {
	w, _ := testWorkspace()
	var opened []string
	w.openOutside = func(path string) error { opened = append(opened, path); return nil }
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	if strings.Contains(text(w), "by discorgento") {
		t.Fatalf("a credit with no project\n%s", text(w))
	}
	press(w, keyEnter)
	lines := strings.Split(text(w), "\n")
	last := lines[len(lines)-1]
	if !strings.Contains(last, ui.CreditText) || ansi.StringWidth(last) != 140 {
		t.Fatalf("no credit on the last row (%d wide): %q", ansi.StringWidth(last), last)
	}
	r := w.creditRect()
	if x, y := find(t, w, "made with"); x != r.X || y != r.Y || r.X+r.W > 140 {
		t.Fatalf("drawn at %d,%d, rect %+v", x, y, r)
	}
	// The heart is orange, and the name lights up under the mouse.
	if !strings.Contains(w.View().Content, "♥") {
		t.Fatal("no heart")
	}
	if click(w, r.X+r.W-3, r.Y) {
		t.Fatal("the click quit")
	}
	_, cmd := w.Update(tea.MouseClickMsg{X: r.X + r.W - 3, Y: r.Y, Button: tea.MouseLeft})
	if cmd == nil {
		t.Fatal("a click on the credit did nothing")
	}
	cmd()
	if len(opened) != 1 || opened[0] != ui.CreditURL {
		t.Fatalf("opened %q", opened)
	}
	// A click beside it opens nothing.
	_, cmd = w.Update(tea.MouseClickMsg{X: r.X - 3, Y: r.Y, Button: tea.MouseLeft})
	if cmd != nil {
		cmd()
	}
	if len(opened) != 1 {
		t.Fatalf("a click away opened %q", opened)
	}
	// With a card over the terminals the toolbar is still there, and so is the credit.
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "files" })))
	if !strings.Contains(text(w), ui.CreditText) {
		t.Fatalf("no credit under a card\n%s", text(w))
	}
}

// No room beside the buttons, no credit, and nothing to click.
func TestCreditGivesWayToTheButtons(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 60, Height: 24})
	press(w, keyEnter)
	if w.creditRect().W != 0 || strings.Contains(text(w), "by discorgento") {
		t.Fatalf("credit in a toolbar with no room: %+v\n%s", w.creditRect(), text(w))
	}
}
