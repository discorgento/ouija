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
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

func TestCSVOpensInSource(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.csv": "k,v\na,b\n", "b.tsv": "k\tv\na\tb\n", "c.CSV": "k,v\na,b\n"})
	for _, name := range []string{"a.csv", "b.tsv", "c.CSV"} {
		takeIn(t, c, filepath.Join(dir, name))
		if !hasPreview(name) || c.view() != modeSource || c.showsPreview() {
			t.Fatalf("%s did not open in source", name)
		}
		for _, mode := range []viewMode{modeSplit, modePreview} {
			c.setMode(mode)
			rendered(c)
			if c.previewPlain(0) != "#1  k │ v" || c.previewPlain(2) != "#2  a │ b" || !c.pv.doc.discrete {
				t.Fatalf("%s: unexpected preview %q in mode %d", name, c.previewPlain(2), mode)
			}
		}
		for _, b := range c.modeButtons() {
			if b.label == " fold " {
				t.Fatalf("%s has the fold button of JSON Lines", name)
			}
		}
		c.setMode(modeSource)
		if c.showsPreview() {
			t.Fatalf("%s: source mode shows the preview", name)
		}
	}
}

func TestCSVEmptyFile(t *testing.T) {
	for name, empty := range map[string]string{"a.csv": csvEmptyNote, "a.tsv": tsvEmptyNote} {
		c, dir, _ := fileCard(t, 160, map[string]string{name: ""})
		takeIn(t, c, filepath.Join(dir, name))
		check := func(row int, want string) {
			t.Helper()
			if !rendered(c) || c.previewPlain(row) != want {
				t.Fatalf("unexpected preview %q", c.previewPlain(row))
			}
		}
		c.setMode(modeSplit)
		check(0, emptyFileNote)
		c.Update(letter('x'))
		check(2, "#1  x")
		c.Update(ctrlKey('z'))
		check(0, empty)
	}
}

func TestCSVTruncatedReader(t *testing.T) {
	for name, note := range map[string]string{"a.csv": csvSizeNote, "a.tsv": tsvSizeNote} {
		c, dir, _ := fileCard(t, 160, map[string]string{name: "a\n" + strings.Repeat("x", maxRead)})
		takeIn(t, c, filepath.Join(dir, name))
		c.setMode(modePreview)
		if !rendered(c) || !c.pv.doc.warn || c.previewPlain(0) != note || len(c.raw) == 0 {
			t.Fatal("rendered partial document")
		}
	}
}

func TestCSVEditSaveKeepsTheRest(t *testing.T) {
	const src = "\ufeffid,note\r\n1,\"a, \"\"b\"\"\"\r\n\r\n2,\"x\r\ny\"\r\n3,\r\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.csv": src})
	path := filepath.Join(dir, "a.csv")
	takeIn(t, c, path)
	c.setMode(modeSplit)
	if !rendered(c) || c.previewPlain(2) != `#2  1  │ a, "b"` || c.previewPlain(3) != "#4  2  │ x⏎y" {
		t.Fatalf("unexpected preview %q %q", c.previewPlain(2), c.previewPlain(3))
	}
	c.doc.move(pos{3, 0}, false)
	c.doc.move(pos{3, 1}, true)
	c.Update(letter('7'))
	if !rendered(c) || c.previewPlain(3) != "#4  7  │ x⏎y" {
		t.Fatalf("preview did not follow edit: %q", c.previewPlain(3))
	}
	c.Update(ctrlKey('s'))
	got, err := os.ReadFile(path)
	if err != nil || string(got) != strings.Replace(src, `2,"x`, `7,"x`, 1) {
		t.Fatalf("save changed unrelated bytes %q %v", got, err)
	}
}

func TestCSVSelectionDoesNotRender(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.csv": "a,b\nc,d\n"})
	takeIn(t, c, filepath.Join(dir, "a.csv"))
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

// The columns follow the room the preview has: the same file is one field per
// row in the split and a table where there are more columns of screen.
func TestCSVFollowsTheRoom(t *testing.T) {
	names, values := make([]string, 9), make([]string, 9)
	for i := range names {
		names[i], values[i] = "column_"+strconv.Itoa(i), "some value "+strconv.Itoa(i)
	}
	src := strings.Join(names, ",") + "\n" + strings.Join(values, ",") + "\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.csv": src})
	takeIn(t, c, filepath.Join(dir, "a.csv"))
	c.setMode(modeSplit)
	if !rendered(c) || c.previewPlain(0) != "#1  9 columns" || c.previewPlain(1) != "#2  column_0 │ some value 0" {
		t.Fatalf("split: %q %q", c.previewPlain(0), c.previewPlain(1))
	}
	c.setMode(modePreview)
	if !rendered(c) || strings.Count(c.previewPlain(0), "│") != 8 {
		t.Fatalf("view: %q", c.previewPlain(0))
	}
}

// The numbers of the columns stay in sight when the file is edited and when it
// is rendered again from the same place.
func TestCSVColumnNumbersStay(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.csv": strings.Repeat("1,2\n", 300)})
	takeIn(t, c, filepath.Join(dir, "a.csv"))
	c.setMode(modeSplit)
	rendered(c)
	c.Draw()
	c.Update(letter('7'))
	if !rendered(c) {
		t.Fatal("no render")
	}
	c.Draw()
	if c.pv.top != 0 || c.previewPlain(2) != "  #1  71 │ 2" {
		t.Errorf("after an edit the top is row %d: %q", c.pv.top, c.previewPlain(c.pv.top))
	}
	c.setMode(modePreview)
	rendered(c)
	c.pv.top = 0
	c.pv.remember()
	c.pv.key = previewKey{}
	if !rendered(c) || c.pv.top != 0 {
		t.Errorf("rendered again the top is row %d", c.pv.top)
	}
}

func TestCSVColorsOfNotes(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.csv": "a,b\nc\nd\"e,f\n"})
	takeIn(t, c, filepath.Join(dir, "a.csv"))
	c.setMode(modePreview)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	rows := c.drawPreview(c.areas().code)
	for row, want := range map[int]string{3: "    1 field, expected 2", 4: "#3  Invalid CSV at 3:2: quote in an unquoted field"} {
		if !strings.Contains(rows[row], ui.Paint(theme.Amber).Render(want)) {
			t.Errorf("row %d is not amber whole: %q", row, rows[row])
		}
	}
	if !strings.Contains(rows[2], sgrColor(theme.Amber)+"≠2\x1b[0m  c") {
		t.Errorf("the mark alone is not amber: %q", rows[2])
	}
}

// The separators are at the same cell on the screen, whose width of the text is
// not measured by the code that draws the table.
func TestCSVColumnsAreInLineOnTheScreen(t *testing.T) {
	var src strings.Builder
	src.WriteString("value,end\n")
	for _, s := range []string{"abc", "é", "漢字", "한글", "😀", "✅", "❌", "⭐ x", "❤️", "👍🏽", "👨‍👩‍👧", "🇧🇷🇵🇹", "🌡", "🌡️", "🛠️", "☑️", "ー", "ｱ", "✌🏽", "⛹🏽‍♀️", "❤️‍🔥"} {
		src.WriteString(s + ",x\n")
	}
	d := renderCSV(src.String(), 80, csvFormat)
	want := -1
	for i, row := range strip(d.lines) {
		if i == 1 {
			continue
		}
		before, _, ok := strings.Cut(row, "│")
		if want < 0 {
			want = ansi.StringWidth(before)
		}
		if got := ansi.StringWidth(before); !ok || got != want {
			t.Errorf("separator at cell %d, want %d: %q", got, want, row)
		}
	}
}
