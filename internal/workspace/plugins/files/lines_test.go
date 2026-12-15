// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestLineCommands(t *testing.T) {
	c, _ := editingFile(t, "a\n\tb\nc\n")
	check := func(want string) {
		t.Helper()
		if got := c.doc.String(); got != want {
			t.Fatalf("%q, want %q", got, want)
		}
	}
	keys(c, tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModAlt})
	check("\tb\na\nc")
	keys(c, ctrl('d'))
	check("\tb\na\na\nc")
	keys(c, ctrl('z'), ctrl('z'))
	check("a\n\tb\nc")
	c.path += ".go" // a kind with a comment mark
	keys(c, ctrl('a'), ctrl('/'))
	check("// a\n// \tb\n// c")
	keys(c, ctrl('a'), ctrl('/'))
	check("a\n\tb\nc")
}

func TestReplacesAndGoesToALine(t *testing.T) {
	c, _ := editingFile(t, strings.Repeat("one two one\n", 100))
	keys(c, ctrl('h'))
	for _, r := range "one" {
		keys(c, letter(r))
	}
	keys(c, tea.KeyPressMsg{Code: tea.KeyTab})
	for _, r := range "ones" {
		keys(c, letter(r))
	}
	keys(c, tea.KeyPressMsg{Code: tea.KeyEnter}, tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := string(c.doc.lines[0]); got != "ones two ones" {
		t.Fatalf("one at a time: %q", got)
	}
	keys(c, tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModAlt})
	if got := string(c.doc.lines[99]); got != "oness two oness" && got != "ones two ones" {
		t.Fatalf("all: %q", got)
	}
	keys(c, ctrl('z'))
	if got := string(c.doc.lines[99]); got != "one two one" {
		t.Fatalf("all undone at once: %q", got)
	}
	keys(c, ctrl('g'), letter('8'), letter('0'), tea.KeyPressMsg{Code: tea.KeyEnter})
	if c.doc.cur.line != 79 || c.find.open {
		t.Fatalf("at line %d", c.doc.cur.line+1)
	}
}

// A click on the text types there; one on the number marks the line.
func TestClickAndType(t *testing.T) {
	c, _ := editingFile(t, "alpha\nbeta\n")
	keys(c, tea.KeyPressMsg{Code: tea.KeyEscape})
	a := c.areas()
	c.Update(tea.MouseClickMsg{X: a.code.X + 1, Y: a.code.Y + 1, Button: tea.MouseLeft})
	if c.editing || c.mark != 2 {
		t.Fatalf("editing %v, mark %d", c.editing, c.mark)
	}
	c.Update(tea.MouseClickMsg{X: a.code.X + c.gutter() + 2, Y: a.code.Y + 1, Button: tea.MouseLeft})
	c.Update(tea.MouseReleaseMsg{})
	keys(c, letter('!'))
	if !c.editing || c.doc.String() != "alpha\nbe!ta" {
		t.Fatalf("editing %v: %q", c.editing, c.doc)
	}
}
