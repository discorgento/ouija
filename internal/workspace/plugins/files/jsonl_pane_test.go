// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

func TestJSONLOpensInSource(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": "{\"a\":1}\n", "b.ndjson": "[2]\n", "c.JSONL": "3\n"})
	for name, want := range map[string]string{"a.jsonl": `#1  {"a": 1}`, "b.ndjson": "#1  [2]", "c.JSONL": "#1  3"} {
		takeIn(t, c, filepath.Join(dir, name))
		if !hasPreview(name) || c.view() != modeSource || c.showsPreview() {
			t.Fatalf("%s did not open in source", name)
		}
		c.setMode(modeSplit)
		if !rendered(c) || c.previewPlain(0) != want || !c.pv.doc.discrete {
			t.Fatalf("%s: unexpected preview %q", name, c.previewPlain(0))
		}
		c.setMode(modePreview)
		if c.previewPlain(0) != want {
			t.Fatalf("%s: preview mode lost the records", name)
		}
		c.setMode(modeSource)
		if c.showsPreview() {
			t.Fatalf("%s: source mode shows the preview", name)
		}
	}
}

func TestJSONLEmptyFile(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": ""})
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	check := func(want string) {
		t.Helper()
		if !rendered(c) || len(c.pv.doc.lines) != 1 || c.previewPlain(0) != want {
			t.Fatalf("unexpected preview %q in mode %d", c.previewPlain(0), c.view())
		}
	}
	c.setMode(modeSplit)
	check(emptyFileNote)
	c.Update(letter('x'))
	check("#1  Invalid JSON at column 1")
	c.Update(ctrlKey('z'))
	check(jsonlEmptyNote)
}

func TestJSONLTruncatedReader(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": "1\n" + strings.Repeat(" ", maxRead)})
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	c.setMode(modePreview)
	if !rendered(c) || !c.pv.doc.warn || c.previewPlain(0) != jsonlSizeNote || len(c.raw) == 0 {
		t.Fatal("rendered partial document")
	}
}

func TestJSONLEditSaveKeepsTheRest(t *testing.T) {
	const src = "{\"a\":1}\r\n{\"b\":2}\r\n\r\n{\"c\": [1, {\"d\":3}]}\r\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": src})
	path := filepath.Join(dir, "a.jsonl")
	takeIn(t, c, path)
	c.setMode(modeSplit)
	if !rendered(c) || c.previewPlain(1) != `#2  {"b": 2}` || c.previewPlain(2) != `#4  {"c": [1, {"d": 3}]}` {
		t.Fatalf("unexpected preview %q %q", c.previewPlain(1), c.previewPlain(2))
	}
	c.doc.move(pos{1, 5}, false)
	c.doc.move(pos{1, 6}, true)
	c.Update(letter('5'))
	if !rendered(c) || c.previewPlain(1) != `#2  {"b": 5}` {
		t.Fatalf("preview did not follow edit: %q", c.previewPlain(1))
	}
	c.Update(ctrlKey('s'))
	got, err := os.ReadFile(path)
	if err != nil || string(got) != strings.Replace(src, `"b":2`, `"b":5`, 1) {
		t.Fatalf("save changed unrelated bytes %q %v", got, err)
	}
}

func TestJSONLSelectionDoesNotRender(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": "{\"a\":[1,2]}\n{\n"})
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	c.setMode(modeSplit)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	c.Draw()
	at := c.areas().code
	x, y := at.X+c.gutter(), at.Y
	c.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	if c.previewAsk() != nil {
		t.Fatal("selection requested another render")
	}
}

func TestJSONLNoteIsAmberWhole(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": "1\n{\n3\n"})
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	c.setMode(modePreview)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	rows := c.drawPreview(c.areas().code)
	if !strings.Contains(rows[1], ui.Paint(theme.Amber).Render("#2  Invalid JSON at column 1")) {
		t.Fatalf("the note is not amber from its number to its end: %q", rows[1])
	}
	if strings.Contains(rows[0], ui.Paint(theme.Amber).Render("#1")) {
		t.Fatal("a record is amber")
	}
}

func TestJSONLFoldButton(t *testing.T) {
	const src = "{\"a\":{\"b\":1},\"c\":[1,2]}\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": src, "b.jsonl": src, "c.json": "{}"})
	labels := func() (fold *action) {
		for _, a := range c.modeButtons() {
			if a.label == " fold " {
				return &a
			}
		}
		return nil
	}
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	if labels() != nil {
		t.Fatal("fold button in source mode")
	}
	c.setMode(modeSplit)
	if !rendered(c) || c.previewPlain(0) != `#1  {"a": {"b": 1}, "c": [1, 2]}` {
		t.Fatalf("not open by default: %q", c.previewPlain(0))
	}
	if b := labels(); b == nil || b.main || b.key != "alt+z" {
		t.Fatalf("fold button %+v", b)
	}
	// What the key returns is the render it asked for.
	done := func(cmd tea.Cmd) bool {
		if cmd == nil {
			return false
		}
		deliver(c, cmd())
		return true
	}
	if !done(c.Update(alt('z'))) || c.previewPlain(0) != `#1  {"a": {…1 key}, "c": […2 items]}` {
		t.Fatalf("alt+z did not fold: %q", c.previewPlain(0))
	}
	if b := labels(); b == nil || !b.main {
		t.Fatal("fold button not filled when folded")
	}
	// The choice is kept for each file: another one opens unfolded, and the first
	// is folded again when it comes back.
	takeIn(t, c, filepath.Join(dir, "b.jsonl"))
	c.setMode(modeSplit)
	if !rendered(c) || c.previewPlain(0) != `#1  {"a": {"b": 1}, "c": [1, 2]}` {
		t.Fatalf("fold leaked to another file: %q", c.previewPlain(0))
	}
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	if !rendered(c) || c.previewPlain(0) != `#1  {"a": {…1 key}, "c": […2 items]}` {
		t.Fatalf("fold not kept for the file: %q", c.previewPlain(0))
	}
	// The button does what the key does.
	if b := labels(); b == nil || !done(b.do()) || c.previewPlain(0) != `#1  {"a": {"b": 1}, "c": [1, 2]}` {
		t.Fatalf("the button did not open the file again: %q", c.previewPlain(0))
	}
	takeIn(t, c, filepath.Join(dir, "c.json"))
	c.setMode(modeSplit)
	rendered(c)
	if labels() != nil {
		t.Fatal("fold button on a JSON file")
	}
	c.Update(alt('z'))
	if c.plugin.folds[filepath.Join(dir, "c.json")] {
		t.Fatal("alt+z folded a JSON file")
	}
}

// Folding changes how many rows each record takes, so the record at the top
// of the preview stays there, as when the width changes.
func TestJSONLFoldKeepsTheRecordInView(t *testing.T) {
	var src strings.Builder
	for i := range 200 {
		src.WriteString(`{"id":` + strconv.Itoa(i) + `,"user":{"name":"ana","roles":["admin","dev"],"team":"core","since":2019},"tags":["a","b"],"ok":true}` + "\n")
	}
	c, dir, _ := fileCard(t, 160, map[string]string{"big.jsonl": src.String()})
	takeIn(t, c, filepath.Join(dir, "big.jsonl"))
	c.setMode(modePreview)
	if !rendered(c) {
		t.Fatal("no render")
	}
	c.pv.top = int(c.pv.doc.rowOf(99))
	if at := int(c.pv.doc.lineOf(float64(c.pv.top))); at != 99 {
		t.Fatalf("top at line %d, want 99", at)
	}
	for _, want := range []string{"folded", "open"} {
		if cmd := c.toggleFold(); cmd == nil {
			t.Fatal("no render after folding")
		} else {
			deliver(c, cmd())
		}
		c.pv.top = c.previewClamped(c.previewArea(c.areas()).H)
		if at := int(c.pv.doc.lineOf(float64(c.pv.top))); at != 99 {
			t.Fatalf("%s: top at line %d, want 99", want, at)
		}
	}
}
