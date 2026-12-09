// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

func lastRow(w *workspace) string {
	rows := strings.Split(text(w), "\n")
	return rows[len(rows)-1]
}

func TestManagerIsTheFirstButtonAndTurnsPluginsOff(t *testing.T) {
	w, _ := testWorkspace()
	w.gitOn, w.dir = true, "../.."
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 36})
	press(w, keyEnter)

	buttons := w.pluginButtons()
	if len(buttons) != 3 || !strings.Contains(buttons[0].label, "plugins") {
		t.Fatalf("buttons %+v: the manager must come first", buttons)
	}
	for _, name := range []string{"files", "changes"} {
		if !strings.Contains(lastRow(w), name) {
			t.Fatalf("no %q in %q", name, lastRow(w))
		}
	}

	click(w, buttons[0].at.X+1, buttons[0].at.Y)
	if w.openCard == nil || w.openedBy.Info().Name != "plugins" {
		t.Fatal("the button did not open the manager")
	}
	box := ansi.Strip(w.View().Content)
	for _, want := range []string{"Plugins", "files", "changes", "2 of 2 on", "Turn off the ones you do not use"} {
		if !strings.Contains(box, want) {
			t.Fatalf("no %q in\n%s", want, box)
		}
	}

	// Space turns off the one marked, and the button is gone at once.
	press(w, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if !w.pluginsOff["files"] || strings.Contains(lastRow(w), "files") || !strings.Contains(lastRow(w), "changes") {
		t.Fatalf("files not turned off: %v, last row %q", w.pluginsOff, lastRow(w))
	}
	if !strings.Contains(ansi.Strip(w.View().Content), "1 of 2 on") {
		t.Fatal("the count did not follow")
	}

	// Its key does nothing now, and the manager cannot be turned off.
	press(w, keyEsc)
	if w.openCard != nil {
		t.Fatal("esc did not close the box")
	}
	press(w, keyCtrlQ)
	press(w, tea.KeyPressMsg{Code: 'e', Text: "e"})
	if w.openCard != nil {
		t.Fatal("a plugin that is off opened by its key")
	}
	w.setOn(w.plugins[0], false)
	if !strings.Contains(lastRow(w), "plugins") {
		t.Fatal("the manager was turned off")
	}

	// "a" brings all back.
	click(w, w.pluginButtons()[0].at.X+1, w.pluginButtons()[0].at.Y)
	press(w, tea.KeyPressMsg{Code: 'a', Text: "a"})
	if len(w.pluginsOff) != 0 || !strings.Contains(lastRow(w), "files") {
		t.Fatalf("not all on: %v", w.pluginsOff)
	}
}

func TestManagerChoiceSurvivesARestart(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	w, _ := testWorkspace()
	w.statePath = statePath()
	w.setOn(w.plugins[1], false) // files
	data, err := os.ReadFile(filepath.Join(os.Getenv("XDG_STATE_HOME"), "ouija", "workspace.json"))
	if err != nil || !strings.Contains(string(data), `"pluginsOff"`) || !strings.Contains(string(data), `"files"`) {
		t.Fatalf("not saved: %v\n%s", err, data)
	}

	again, _ := testWorkspace()
	again.statePath = statePath()
	again.restore()
	if !again.pluginsOff["files"] || again.pluginsOff["changes"] {
		t.Fatalf("not read back: %v", again.pluginsOff)
	}
}

func TestManagerFitsASmallScreen(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter)
	for _, size := range [][2]int{{40, 12}, {60, 16}, {100, 19}, {140, 36}} {
		w.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		w.openPlugin(w.plugins[0])
		for i, line := range strings.Split(text(w), "\n") {
			if got := ansi.StringWidth(line); got != size[0] {
				t.Fatalf("%dx%d: row %d is %d cells wide", size[0], size[1], i, got)
			}
		}
		w.closeCard()
	}
}

// A card must give every line of its box the width of the box: the screen is
// pasted without measuring them again, so one of another width would shift the rest
// of its row.
func TestCardsKeepTheWidthOfTheScreen(t *testing.T) {
	w, _ := testWorkspace()
	w.gitOn, w.dir = true, "../.."
	press(w, keyEnter)
	for _, name := range []string{"files", "changes", "plugins"} {
		for _, size := range [][2]int{{60, 16}, {90, 24}, {100, 31}, {140, 36}, {201, 51}, {320, 90}} {
			w.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == name })))
			for i, line := range strings.Split(text(w), "\n") {
				if got := ansi.StringWidth(line); got != size[0] {
					t.Fatalf("%s at %dx%d: row %d is %d cells wide", name, size[0], size[1], i, got)
				}
			}
			w.closeCard()
		}
	}
}
