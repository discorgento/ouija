// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/testenv"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

func editingFile(t *testing.T, content string) (*Card, string) {
	t.Helper()
	c, dir := open(t)
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	c.listFolder(dir)
	for i, r := range c.items {
		if r.path == path {
			c.markRow(i, 1)
		}
	}
	c.Update(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	if !c.editing {
		t.Fatalf("not editing: %q", c.said)
	}
	return c, path
}

func keys(c *Card, all ...tea.KeyPressMsg) {
	for _, k := range all {
		c.Update(k)
		c.Draw()
	}
}

func letter(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Text: string(r)} }
func ctrl(r rune) tea.KeyPressMsg   { return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl} }

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// What is typed is saved, with the line breaks and the tabs the file had.
func TestEditsAndSaves(t *testing.T) {
	c, path := editingFile(t, "one\r\n\ttwo\r\n")
	keys(c, tea.KeyPressMsg{Code: tea.KeyDown}, tea.KeyPressMsg{Code: tea.KeyEnd},
		tea.KeyPressMsg{Code: tea.KeyEnter}, letter('x'), letter('y'), ctrl('s'))
	if got, want := read(t, path), "one\r\n\ttwo\r\n\txy\r\n"; got != want {
		t.Fatalf("saved %q, want %q", got, want)
	}
	keys(c, ctrl('z'), ctrl('s'))
	if got, want := read(t, path), "one\r\n\ttwo\r\n\t\r\n"; got != want {
		t.Fatalf("saved %q after undo, want %q", got, want)
	}
}

// Changes not saved outlive the card, and a file changed meanwhile is not
// written over without being asked twice.
func TestKeepsChangesAndAsksBeforeOverwriting(t *testing.T) {
	c, path := editingFile(t, "mine\n")
	keys(c, letter('!'), tea.KeyPressMsg{Code: tea.KeyEscape})
	again, _ := c.plugin.Open(c.host)
	d := again.(*Card)
	d.show(path, 0)
	if d.raw[0] != "!mine" {
		t.Fatalf("lost: %q", d.raw)
	}
	if err := os.WriteFile(path, []byte("theirs\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.Update(ctrl('e'))
	keys(c, ctrl('s'))
	if got := read(t, path); got != "theirs\n" {
		t.Fatalf("overwritten at once: %q", got)
	}
	keys(c, ctrl('s'))
	if got := read(t, path); got != "!mine\n" {
		t.Fatalf("saved %q", got)
	}
}

// A narrow window gives the whole card to the file edited.
func TestEditsInANarrowWindow(t *testing.T) {
	c, _ := editingFile(t, "one\n")
	c.host = narrow{c.host.(room)}
	if a := c.areas(); a.code.W == 0 || a.list.W != 0 {
		t.Fatalf("the file is not in sight: %+v", a)
	}
}

type narrow struct{ room }

func (narrow) Area() ui.Rect { return ui.Rect{W: 60, H: 30} }

// A read-only file is not replaced, and a link out of the project is written
// only when asked twice.
func TestSavingIsCareful(t *testing.T) {
	c, path := editingFile(t, "one\n")
	keys(c, letter('x'))
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	keys(c, ctrl('s'))
	if read(t, path) != "one\n" {
		t.Fatalf("a read-only file was written: %q", c.said)
	}
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	testenv.Symlinks(t) // fails in CI where there are none
	if err := os.Symlink(secret, path); err != nil {
		t.Fatal(err)
	}
	keys(c, ctrl('s'))
	if read(t, secret) != "one\n" {
		t.Fatal("written through the link at once")
	}
	keys(c, ctrl('s'))
	if read(t, secret) != "xone\n" {
		t.Fatalf("not written when asked again: %q", c.said)
	}
}
