// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

func TestLogOpensInSource(t *testing.T) {
	const src = "2026-12-27T10:00:00Z INFO started\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": src, "b.LOG": src, "c.out": src, "d.err": src, "e.txt": src, "f.log.1": src})
	for _, name := range []string{"a.log", "b.LOG"} {
		takeIn(t, c, filepath.Join(dir, name))
		if !hasPreview(name) || c.view() != modeSource || c.showsPreview() {
			t.Fatalf("%s did not open in source", name)
		}
		for _, mode := range []viewMode{modeSplit, modePreview} {
			c.setMode(mode)
			rendered(c)
			if c.previewPlain(0) != "#1  2026-12-27T10:00:00Z INFO started" || !c.pv.doc.discrete {
				t.Fatalf("%s: unexpected preview %q in mode %d", name, c.previewPlain(0), mode)
			}
			for _, b := range c.modeButtons() {
				if b.label == " fold " {
					t.Fatalf("%s has the fold button of JSON Lines", name)
				}
			}
		}
		c.setMode(modeSource)
		if c.showsPreview() {
			t.Fatalf("%s: source mode shows the preview", name)
		}
	}
	for _, name := range []string{"c.out", "d.err", "e.txt", "f.log.1"} {
		takeIn(t, c, filepath.Join(dir, name))
		if hasPreview(name) || len(c.modeButtons()) > 0 {
			t.Errorf("%s has a preview", name)
		}
	}
}

func TestLogEmptyFile(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": ""})
	takeIn(t, c, filepath.Join(dir, "a.log"))
	check := func(want string) {
		t.Helper()
		if !rendered(c) || len(c.pv.doc.lines) != 1 || c.previewPlain(0) != want {
			t.Fatalf("unexpected preview %q", c.previewPlain(0))
		}
	}
	c.setMode(modeSplit)
	check(emptyFileNote)
	c.Update(letter('x'))
	check("#1  x")
	c.Update(ctrlKey('z'))
	check(logEmptyNote)
}

// The other notes of the reader are of a file with nothing to draw.
func TestLogBinaryFileShowsOnlyItsNote(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": "INFO a\x00b\n"})
	takeIn(t, c, filepath.Join(dir, "a.log"))
	c.setMode(modePreview)
	if !rendered(c) || !c.pv.doc.warn || len(c.pv.doc.lines) != 1 || c.previewPlain(0) != c.note || c.note == "" {
		t.Fatalf("unexpected preview %q of a file with the note %q", c.previewPlain(0), c.note)
	}
}

// A file past what is read shows the note once and then the lines the source
// shows, each with the number it has there.
func TestLogTruncatedReader(t *testing.T) {
	const line = "2026-12-27T10:00:00Z INFO request %05d %s\n"
	var src strings.Builder
	for i := 1; src.Len() <= maxRead; i++ {
		fmt.Fprintf(&src, line, i, strings.Repeat("x", 200))
	}
	src.WriteString("ERROR past what is read\n")
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": src.String()})
	takeIn(t, c, filepath.Join(dir, "a.log"))
	for _, mode := range []viewMode{modePreview, modeSplit} {
		c.setMode(mode)
		if !rendered(c) || c.editing || c.pv.doc.warn {
			t.Fatalf("mode %d: a file cut short is not drawn, or is edited", mode)
		}
		doc := c.pv.doc
		if c.previewPlain(0) != logSizeNote || !doc.isNote(0) {
			t.Fatalf("mode %d: the first row is %q", mode, c.previewPlain(0))
		}
		if len(doc.spans) != len(c.raw) {
			t.Fatalf("mode %d: %d lines in the preview and %d in the source", mode, len(doc.spans), len(c.raw))
		}
		for _, n := range []int{0, 1, len(c.raw) / 2, len(c.raw) - 1} {
			row := int(doc.rowOf(float64(n)))
			if n == 0 { // the note is over the first line and in its span
				row++
			}
			number := fmt.Sprintf("#%d  ", n+1)
			got, found := strings.CutPrefix(strings.TrimLeft(c.previewPlain(row), " "), number)
			if !found || got == "" || !strings.HasPrefix(c.raw[n], got) || int(doc.lineOf(float64(row))) != n {
				t.Errorf("mode %d: line %d is at row %d: %q", mode, n+1, row, c.previewPlain(row))
			}
		}
		notes := 0
		for _, row := range strip(c.drawPreview(c.previewArea(c.areas()))) {
			if strings.Contains(row, logSizeNote) || strings.Contains(row, truncatedNote) {
				notes++
			}
		}
		if notes != 1 {
			t.Errorf("mode %d: the note is %d times on the screen", mode, notes)
		}
		c.previewKeys("end")
		rows := strip(c.drawPreview(c.previewArea(c.areas())))
		if last := strings.TrimRight(rows[len(rows)-1], " "); last != " "+c.previewPlain(len(doc.lines)-1) {
			t.Errorf("mode %d: the last row of the screen is %q", mode, last)
		}
		c.previewKeys("home")
	}
}

func TestLogSizeNoteIsAmber(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": "INFO one\n" + strings.Repeat(strings.Repeat("x", 1023)+"\n", 1024)})
	takeIn(t, c, filepath.Join(dir, "a.log"))
	c.setMode(modePreview)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	rows := c.drawPreview(c.areas().code)
	if !strings.Contains(rows[0], ui.Paint(theme.Amber).Render(logSizeNote)) {
		t.Errorf("the note is not amber whole: %q", rows[0])
	}
	if strings.Contains(rows[1], sgrColor(theme.Amber)) || !strings.Contains(rows[1], sgrColor(theme.Lavender)+"INFO") {
		t.Errorf("the line under the note has not its own colors: %q", rows[1])
	}
}

func TestLogEditSaveKeepsTheRest(t *testing.T) {
	const src = "\ufeff2026-12-27 10:00:00 INFO one\r\n\r\n2026-12-27 10:00:01 ERROR two\r\n\tat a.b(C.java:7)\r\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": src})
	path := filepath.Join(dir, "a.log")
	takeIn(t, c, path)
	c.setMode(modeSplit)
	if !rendered(c) || c.previewPlain(0) != "#1  2026-12-27 10:00:00 INFO one" || c.previewPlain(1) != "#2" || c.previewPlain(3) != "#4  │   at a.b(C.java:7)" {
		t.Fatalf("unexpected preview %q", strip(c.pv.doc.lines))
	}
	at := len("2026-12-27 10:00:0")
	c.doc.move(pos{2, at}, false)
	c.doc.move(pos{2, at + 1}, true)
	c.Update(letter('9'))
	if !rendered(c) || c.previewPlain(2) != "#3  2026-12-27 10:00:09 ERROR two" {
		t.Fatalf("preview did not follow edit: %q", c.previewPlain(2))
	}
	c.Update(ctrlKey('s'))
	if got := read(t, path); got != strings.Replace(src, "10:00:01", "10:00:09", 1) {
		t.Fatalf("save changed unrelated bytes %q", got)
	}
}

// A file with the colors of a program has characters that are not printed, so
// it is not edited; what the reader leaves of them is not in the preview.
func TestLogWithColorsIsReadOnly(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": "\x1b[31mERROR\x1b[0m one\n\x1b[1;32mINFO\x1b[0m two\n"})
	takeIn(t, c, filepath.Join(dir, "a.log"))
	c.setMode(modeSplit)
	if !rendered(c) || c.editing {
		t.Fatal("not read-only with its preview")
	}
	if !strings.Contains(c.raw[0], "[31m") {
		t.Fatalf("the source lost what the file has: %q", c.raw[0])
	}
	for row, want := range []string{"#1  ERROR one", "#2  INFO two"} {
		if c.previewPlain(row) != want {
			t.Errorf("row %d is %q, want %q", row, c.previewPlain(row), want)
		}
	}
	if !strings.Contains(c.pv.doc.lines[0], sgrColor(theme.Red)+"ERROR") {
		t.Errorf("the level is not in its color: %q", c.pv.doc.lines[0])
	}
}

// numberedLog is a log of n lines, each too long for one row of the split.
func numberedLog(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "2026-12-27T10:00:00Z INFO request %d %s\n", i, strings.Repeat("word ", 30))
	}
	return b.String()
}

func TestLogResizeKeepsThePlace(t *testing.T) {
	c, dir, copied := fileCard(t, 160, map[string]string{"a.log": numberedLog(300)})
	takeIn(t, c, filepath.Join(dir, "a.log"))
	c.setMode(modePreview)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	c.pv.top = int(c.pv.doc.rowOf(149))
	rows := len(c.pv.doc.lines)
	for _, width := range []int{100, 220} {
		c.host = sized{room{dir}, width, copied}
		if !rendered(c) || c.pv.doc.width != previewWidth(c.previewArea(c.areas())) {
			t.Fatalf("not rendered to the width of a screen of %d", width)
		}
		if got := int(c.pv.doc.lineOf(float64(c.pv.top))); got != 149 {
			t.Errorf("at %d columns the top is line %d, want 150", width, got+1)
		}
		if len(c.pv.doc.lines) == rows {
			t.Errorf("at %d columns the rows did not wrap again", width)
		}
		rows = len(c.pv.doc.lines)
	}
}

func TestLogExternalReload(t *testing.T) {
	src := numberedLog(300)
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": src})
	path := filepath.Join(dir, "a.log")
	takeIn(t, c, path)
	for _, mode := range []viewMode{modePreview, modeSplit} {
		c.setMode(mode)
		if !rendered(c) {
			t.Fatal("no preview asked for")
		}
		c.pv.top = int(c.pv.doc.rowOf(149))
		src += "2026-12-27T10:00:01Z ERROR added\n"
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		c.followDisk()
		if !rendered(c) {
			t.Fatalf("mode %d: not read again", mode)
		}
		if last := c.previewPlain(len(c.pv.doc.lines) - 1); !strings.HasSuffix(last, "ERROR added") {
			t.Errorf("mode %d: the last row is %q", mode, last)
		}
		if got := int(c.pv.doc.lineOf(float64(c.pv.top))); got != 149 {
			t.Errorf("mode %d: the top moved to line %d", mode, got+1)
		}
	}
}

func TestLogSelectionDoesNotRender(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": "INFO one\nERROR two\n"})
	takeIn(t, c, filepath.Join(dir, "a.log"))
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

// The reader takes the ESC of a color before the preview sees the line.
func TestLogColorsInBrackets(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": "[\x1b[32minfo\x1b[0m] built\n[\x1b[31mERROR\x1b[39m] no\n\x1b[31mERROR\x1b[m x\nrate(x[5m])\n"})
	takeIn(t, c, filepath.Join(dir, "a.log"))
	c.setMode(modeSplit)
	if !rendered(c) {
		t.Fatal("not rendered")
	}
	for i, want := range []string{"#1  [info] built", "#2  [ERROR] no", "#3  ERROR x", "#4  │ rate(x[5m])"} {
		if got := c.previewPlain(i); got != want {
			t.Errorf("row %d: %q, want %q", i, got, want)
		}
	}
	if ink := sgrColor(theme.Lavender); !strings.Contains(c.pv.doc.lines[0], ink+"info") {
		t.Errorf("the level lost its color: %q", c.pv.doc.lines[0])
	}
}

// The source shows the blank lines at the end of a file, and so does the preview.
func TestLogBlankLinesAtTheEnd(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.log": "INFO a\n\n\n", "read.log": "INFO a\x07\n\n\n"})
	for _, name := range []string{"a.log", "read.log"} {
		takeIn(t, c, filepath.Join(dir, name))
		c.setMode(modeSplit)
		if !rendered(c) || len(c.pv.doc.spans) != 3 || c.previewPlain(2) != "#3" {
			t.Errorf("%s: spans %v, last row %q", name, c.pv.doc.spans, c.previewPlain(len(c.pv.doc.lines)-1))
		}
	}
}
