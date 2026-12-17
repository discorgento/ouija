// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// listed is the paths of the rows of the list, with the depth of each in the tree.
func listed(c *Card) (out []string) {
	for _, r := range c.items {
		if r.heading == "" {
			out = append(out, strings.Repeat("  ", r.depth)+filepath.Base(r.path))
		}
	}
	return out
}

// A folder of the project opens in place, under itself, and closes again; the
// list stays at the root and the mark on the folder.
func TestTreeOpensAFolderInPlace(t *testing.T) {
	c, dir := open(t)
	c.listFolder(dir)
	src := filepath.Join(dir, "src")
	mark(t, c, src)
	c.enter()
	if got := strings.Join(listed(c), "|"); got != "src|  deep|main.go" {
		t.Fatalf("opened: %s", got)
	}
	if r, _ := c.current(); r.path != src || c.input.Value() != "" {
		t.Fatalf("the mark went to %s, typed %q", r.path, c.input.Value())
	}
	mark(t, c, filepath.Join(src, "deep"))
	c.enter()
	if got := strings.Join(listed(c), "|"); got != "src|  deep|main.go" {
		t.Fatalf("an empty folder opened: %s", got)
	}
	mark(t, c, src)
	c.enter()
	if got := strings.Join(listed(c), "|"); got != "src|main.go" {
		t.Fatalf("closed: %s", got)
	}
	screen := strings.Join(strip(c.Draw()), "\n")
	if !strings.Contains(screen, "▸") {
		t.Fatalf("no ▸ on a folder closed:\n%s", screen)
	}
}

// → opens a folder and then goes into it, ← goes to the folder a row is in and
// then closes it; the folders open are kept for the next card.
func TestTreeArrows(t *testing.T) {
	c, dir := open(t)
	c.listFolder(dir)
	src := filepath.Join(dir, "src")
	mark(t, c, src)
	right, left := tea.KeyPressMsg{Code: tea.KeyRight}, tea.KeyPressMsg{Code: tea.KeyLeft}
	c.Update(right)
	c.Update(right)
	if r, _ := c.current(); r.path != filepath.Join(src, "deep") {
		t.Fatalf("→ → is on %s", r.path)
	}
	c.Update(left)
	if r, _ := c.current(); r.path != src || !r.open {
		t.Fatalf("← is on %s, open %v", r.path, r.open)
	}

	again, _ := c.plugin.Open(room{dir})
	other := again.(*Card)
	other.listFolder(dir)
	if got := strings.Join(listed(other), "|"); got != "src|  deep|main.go" {
		t.Fatalf("not kept: %s", got)
	}
	mark(t, other, src)
	other.Update(left)
	if got := strings.Join(listed(other), "|"); got != "src|main.go" {
		t.Fatalf("← did not close it: %s", got)
	}
}
