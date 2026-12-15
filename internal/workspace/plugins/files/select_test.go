// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// clip is a room that keeps what is copied.
type clip struct {
	room
	text *string
}

func (c clip) Copy(s string) tea.Cmd { *c.text = s; return nil }

// In a file that cannot be edited, a drag selects and marks no line, and ctrl+c copies it with its tabs, as the
// button does; ctrl+a selects all.
func TestCopiesFromTheFile(t *testing.T) {
	c, dir := open(t)
	var got string
	c.host = clip{room{dir}, &got}
	path := filepath.Join(dir, "a.go")
	if err := os.WriteFile(path, []byte("func a() {\n\treturn\n}\n\x1b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.listFolder(dir)
	for i, r := range c.items {
		if r.path == path {
			c.markRow(i, 1)
		}
	}
	c.Draw()
	a := c.areas()
	x, y := a.code.X+6, a.code.Y // past the number of the line
	c.Update(tea.MouseClickMsg{X: x + 5, Y: y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 9, Y: y + 1, Button: tea.MouseLeft})
	c.Draw()
	c.Update(tea.MouseReleaseMsg{X: x + 9, Y: y + 1, Button: tea.MouseLeft})
	if got != "" {
		t.Fatalf("copied %q without being asked", got)
	}
	c.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if want := "a() {\n\treturn"; got != want || c.mark != 0 {
		t.Fatalf("copied %q, mark %d, want %q", got, c.mark, want)
	}
	c.Update(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	a = c.areas()
	for _, b := range a.actions {
		if b.label == " copy " {
			c.Update(tea.MouseClickMsg{X: b.at.X, Y: b.at.Y, Button: tea.MouseLeft})
		}
	}
	if want := "func a() {\n\treturn\n}\n"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
}
