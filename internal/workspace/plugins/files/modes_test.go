// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// fileCard is a card in a folder with those files, on a screen width wide, that
// has not marked any.
func fileCard(t *testing.T, width int, files map[string]string) (*Card, string, *string) {
	t.Helper()
	c, dir := open(t)
	copied := new(string)
	c.host = sized{room{dir}, width, copied}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c.listFolder(dir)
	return c, dir, copied
}

// mark marks a file in the list.
func mark(t *testing.T, c *Card, path string) {
	t.Helper()
	for i, r := range c.items {
		if r.path == path {
			c.markRow(i, 1)
			return
		}
	}
	t.Fatalf("%s is not listed", path)
}

// takeIn takes a file into the card, as a click or Tab on it does.
func takeIn(t *testing.T, c *Card, path string) {
	t.Helper()
	mark(t, c, path)
	c.enter()
}

// deliver hands to the card what was asked of it.
func deliver(c *Card, msg tea.Msg) {
	switch m := msg.(type) {
	case plugins.Msg:
		c.Update(m.Body)
	case tea.BatchMsg:
		for _, cmd := range m {
			if cmd != nil {
				deliver(c, cmd())
			}
		}
	}
}

// rendered asks for the preview and has it brought, once; it reports whether
// something was asked.
func rendered(c *Card) bool {
	cmd := c.previewAsk()
	if cmd == nil {
		return false
	}
	deliver(c, cmd())
	return true
}

func alt(r rune) tea.KeyPressMsg     { return tea.KeyPressMsg{Code: r, Mod: tea.ModAlt} }
func ctrlKey(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl} }

const sample = "# Title\n\nSome *words* here.\n\n- one\n- two\n"

// A Markdown file opened is rendered, with the buttons of the way to see it, and
// the list stays beside it to go on through the folders.
func TestMarkdownOpensInPreview(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	if !c.previewing() || c.areas().list.W == 0 || c.editing {
		t.Fatalf("view %d, list %d, editing %v", c.view(), c.areas().list.W, c.editing)
	}
	screen := strings.Join(strip(c.Draw()), "\n")
	for _, want := range []string{" view ", " split ", " src ", "Rendering…"} {
		if !strings.Contains(screen, want) {
			t.Errorf("no %q in\n%s", want, screen)
		}
	}
	rendered(c)
	if screen = strings.Join(strip(c.Draw()), "\n"); !strings.Contains(screen, "Title") || strings.Contains(screen, "*words*") {
		t.Fatalf("not rendered:\n%s", screen)
	}
}

// alt+m goes from the rendering to the two columns, to the text, and back; the
// two columns and the text are being edited, the rendering is not.
func TestAltMCyclesTheModes(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	for _, want := range []struct {
		mode    viewMode
		editing bool
	}{{modeSplit, true}, {modeSource, true}, {modePreview, false}, {modeSplit, true}} {
		c.Update(alt('m'))
		if c.view() != want.mode || c.editing != want.editing {
			t.Fatalf("mode %d editing %v, want %d, %v", c.view(), c.editing, want.mode, want.editing)
		}
	}
}

// Marked in the list, a Markdown file is rendered beside it at once, and alt+m
// goes on to the two columns, with the list still there.
func TestAltMFromTheListStartsAtThePreview(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	mark(t, c, filepath.Join(dir, "a.md"))
	if !c.previewing() {
		t.Fatalf("marked: view %d", c.view())
	}
	c.Update(alt('m'))
	if c.view() != modeSplit || c.areas().list.W == 0 {
		t.Fatalf("view %d, list %d", c.view(), c.areas().list.W)
	}
}

// The way is kept for the file, in the card that is closed and in another.
func TestModeIsKeptForTheFile(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample, "b.md": sample})
	a, b := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")
	takeIn(t, c, a)
	c.Update(alt('m'))
	c.stopEdit()
	c.read = false
	takeIn(t, c, b)
	if !c.previewing() {
		t.Fatalf("another file did not begin in the preview: %d", c.view())
	}
	c.read = false
	takeIn(t, c, a)
	if c.view() != modeSplit {
		t.Fatalf("the file did not keep its way: %d", c.view())
	}
	other, _ := c.plugin.Open(room{dir})
	next := other.(*Card)
	next.listFolder(dir)
	takeIn(t, next, a)
	if next.view() != modeSplit {
		t.Fatalf("a new card did not keep it: %d", next.view())
	}
}

// What is not Markdown has no buttons, and alt+m does nothing to it.
func TestCodeHasNoModes(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.go": "package a\n"})
	mark(t, c, filepath.Join(dir, "a.go"))
	c.read = true
	c.Update(alt('m'))
	screen := strings.Join(strip(c.Draw()), "\n")
	if c.view() != modeSource || c.editing || strings.Contains(screen, " split ") || strings.Contains(screen, " view ") {
		t.Fatalf("view %d editing %v\n%s", c.view(), c.editing, screen)
	}
}

// A card too narrow for two columns shows the text instead, and gives the two
// columns back where there is room, as it was asked.
func TestNarrowCardHidesTheSplit(t *testing.T) {
	c, dir, _ := fileCard(t, 70, map[string]string{"a.md": sample})
	a := filepath.Join(dir, "a.md")
	c.plugin.modes[a] = modeSplit
	takeIn(t, c, a)
	if c.view() != modeSource || c.stored() != modeSplit || c.areas().view.W != 0 {
		t.Fatalf("view %d, stored %d", c.view(), c.stored())
	}
	if screen := strings.Join(strip(c.Draw()), "\n"); strings.Contains(screen, " split ") || !strings.Contains(screen, " src ") {
		t.Fatalf("buttons:\n%s", screen)
	}
	c.host = sized{room{dir}, 140, nil}
	if c.view() != modeSplit || c.areas().view.W == 0 {
		t.Fatalf("view %d after widening", c.view())
	}
}

// A click on a button of the title changes the way.
func TestClickOnTheModeButtons(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	for _, tc := range []struct {
		label string
		mode  viewMode
	}{{" split ", modeSplit}, {" src ", modeSource}, {" view ", modePreview}} {
		for _, b := range c.areas().actions {
			if b.label == tc.label {
				click(c, b.at.X, b.at.Y)
				break
			}
		}
		if c.view() != tc.mode {
			t.Fatalf("after %q the view is %d", tc.label, c.view())
		}
	}
}

// Edit, find and go to line take the rendering to the two columns.
func TestEditingKeysLeaveThePreview(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  tea.KeyPressMsg
		find bool
	}{{"edit", ctrlKey('e'), false}, {"find", ctrlKey('f'), true}, {"go to line", ctrlKey('g'), true}, {"replace", ctrlKey('h'), true}} {
		t.Run(tc.name, func(t *testing.T) {
			c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
			a := filepath.Join(dir, "a.md")
			takeIn(t, c, a)
			c.Update(tc.key)
			if c.view() != modeSplit || !c.editing || c.plugin.modes[a] != modeSplit {
				t.Fatalf("view %d editing %v", c.view(), c.editing)
			}
			if c.find.open != tc.find {
				t.Fatalf("search open: %v", c.find.open)
			}
		})
	}
}

// A letter typed over the rendered file does nothing: it edits nothing and does
// not leave the preview.
func TestALetterOverThePreviewDoesNothing(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	c.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if !c.previewing() || c.editing || c.input.Value() != "" {
		t.Fatalf("view %d, editing %v, typed %q", c.view(), c.editing, c.input.Value())
	}
}

// In a card without room for two columns, those keys bring the text.
func TestEditingKeysInANarrowCardBringTheText(t *testing.T) {
	c, dir, _ := fileCard(t, 70, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	c.Update(ctrlKey('e'))
	if c.view() != modeSource || !c.editing {
		t.Fatalf("view %d editing %v", c.view(), c.editing)
	}
}
