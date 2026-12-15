// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

var enter = tea.KeyPressMsg{Code: tea.KeyEnter}

// A search kept open over a text that got shorter goes to no place that is gone.
func TestSearchFollowsTheText(t *testing.T) {
	c, path := editingFile(t, strings.Repeat("word\n", 50))
	keys(c, tea.KeyPressMsg{Code: tea.KeyEscape}, ctrl('f'))
	for _, r := range "word" {
		keys(c, letter(r))
	}
	c.find.at = 40
	if err := os.WriteFile(path, []byte("word\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.Settle()
	keys(c, enter, enter)
	if len(c.find.found) != 1 {
		t.Fatalf("found %v", c.find.found)
	}
}

// The files of the project arriving do not end the editor.
func TestIndexDoesNotEndTheEditor(t *testing.T) {
	c, path := editingFile(t, "one\n")
	c.Update(peekIndexMsg{c.root, []string{"zzz.txt"}})
	if !c.editing || c.path != path {
		t.Fatalf("editing %v, at %q", c.editing, c.path)
	}
}

// What is cut comes back whole, though the clipboard loses the last breaks.
func TestCutThenPasteKeepsTheLineBreak(t *testing.T) {
	c, _ := editingFile(t, "one\ntwo\n")
	read := readClipboard
	t.Cleanup(func() { readClipboard = read })
	readClipboard = func() (string, error) { return "one", nil }
	c.doc.move(pos{1, 0}, true)
	keys(c, ctrl('x'))
	c.Update(c.paste()().(plugins.Msg).Body)
	if got := c.doc.String(); got != "one\ntwo" {
		t.Fatalf("%q", got)
	}
}
