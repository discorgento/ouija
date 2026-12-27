// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// tomlCard is a card with src in the two columns, rendered.
func tomlCard(t *testing.T, src string) (*Card, string) {
	t.Helper()
	c, dir, _ := fileCard(t, 160, map[string]string{"a.toml": src})
	path := filepath.Join(dir, "a.toml")
	takeIn(t, c, path)
	c.setMode(modeSplit)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	return c, path
}

// plainTOMLRows is the rows of the preview without colors.
func plainTOMLRows(d previewDoc) []string {
	if len(d.lines) == 0 {
		return nil
	}
	return strings.Split(csvPlain(d), "\n")
}

func TestTOMLOpensInSource(t *testing.T) {
	const src = "[package]\nname = \"x\"\n"
	names := []string{"a.toml", "b.TOML", "Cargo.lock", "poetry.lock", "uv.lock"}
	others := []string{"yarn.lock", "flake.lock", "my-Cargo.lock", "Cargo.lock.bak", "toml", "a.toml.txt"}
	files := map[string]string{}
	for _, name := range slices.Concat(names, others) {
		files[name] = src
	}
	c, dir, _ := fileCard(t, 160, files)
	for _, name := range names {
		takeIn(t, c, filepath.Join(dir, name))
		if !hasPreview(name) || c.view() != modeSource || c.showsPreview() || len(c.modeButtons()) != 3 {
			t.Fatalf("%s did not open in source", name)
		}
		for _, mode := range []viewMode{modeSplit, modePreview} {
			c.setMode(mode)
			rendered(c)
			if c.previewPlain(0) != "[package]" || c.previewPlain(1) != `  name = "x"` || !c.pv.doc.discrete || c.pv.doc.warn {
				t.Fatalf("%s: unexpected preview %q in mode %d", name, plainTOMLRows(*c.pv.doc), mode)
			}
		}
		c.setMode(modeSource)
		if c.showsPreview() {
			t.Fatalf("%s: source mode shows the preview", name)
		}
	}
	for _, name := range others {
		takeIn(t, c, filepath.Join(dir, name))
		if hasPreview(name) || len(c.modeButtons()) > 0 {
			t.Errorf("%s has a preview", name)
		}
	}
	for _, name := range []string{"CARGO.LOCK", "Poetry.lock", "UV.lock"} {
		if !hasPreview(filepath.Join("some", "folder", name)) {
			t.Errorf("%s has no preview", name)
		}
	}
}

func TestTOMLEmptyFile(t *testing.T) {
	c, _ := tomlCard(t, "")
	check := func(want string) {
		t.Helper()
		if len(c.pv.doc.lines) != 1 || c.previewPlain(0) != want {
			t.Fatalf("unexpected preview %q", plainTOMLRows(*c.pv.doc))
		}
	}
	check(emptyFileNote)
	c.Update(letter('x'))
	rendered(c)
	if !strings.HasPrefix(c.previewPlain(0), "Invalid TOML at 1:2: ") || len(c.pv.doc.notes) == 0 {
		t.Fatalf("unexpected preview %q", c.previewPlain(0))
	}
	c.Update(ctrlKey('z'))
	rendered(c)
	check(tomlEmptyNote)
}

func TestTOMLNothingToDraw(t *testing.T) {
	for _, src := range []string{"# only\n# comments = 1\n", "\n\n", " \t\n", "\ufeff", "\ufeff# x\r\n\r\n"} {
		c, _ := tomlCard(t, src)
		if !c.pv.doc.warn || len(c.pv.doc.lines) != 1 || c.previewPlain(0) != tomlEmptyNote {
			t.Errorf("%q: unexpected preview %q", src, plainTOMLRows(*c.pv.doc))
		}
	}
}

func TestTOMLTruncatedReader(t *testing.T) {
	for name, src := range map[string]string{
		"spaces": "a = 1\n" + strings.Repeat(" ", maxRead),
		"pairs":  strings.Repeat("a = 1\n", maxRead/6+1),
	} {
		c, _ := tomlCard(t, src)
		if c.editing || !c.pv.doc.warn || len(c.pv.doc.lines) != 1 || c.previewPlain(0) != tomlSizeNote || len(c.raw) == 0 {
			t.Errorf("%s: a file cut short is drawn or edited: %q", name, c.previewPlain(0))
		}
	}
	c, _ := tomlCard(t, "a = 1\n#"+strings.Repeat("x", maxRead-8)+"\n")
	if !c.editing || c.pv.doc.warn || c.previewPlain(0) != "a = 1" {
		t.Errorf("a file of 1 MiB is not drawn: %q", c.previewPlain(0))
	}
}

func TestTOMLEditSaveKeepsTheRest(t *testing.T) {
	const src = "# top\nname = \"x\" # keep\n\n[server]   # and this\n  port   = 8_080 # odd  spaces\nhosts = [ \"a\", # first\n  \"b\" ]\n\n# end"
	for name, encoded := range map[string]string{
		"plain":        src,
		"CRLF":         strings.ReplaceAll(src, "\n", "\r\n"),
		"BOM":          "\ufeff" + src,
		"BOM and CRLF": "\ufeff" + strings.ReplaceAll(src, "\n", "\r\n") + "\r\n",
	} {
		c, path := tomlCard(t, encoded)
		want := []string{`name = "x"`, "", "[server]", "  port = 8_080", `  hosts = ["a", "b"]`}
		if got := plainTOMLRows(*c.pv.doc); !slices.Equal(got, want) {
			t.Fatalf("%s: unexpected preview %q", name, got)
		}
		at := len("  port   = ")
		c.doc.move(pos{4, at}, false)
		c.doc.move(pos{4, at + 1}, true)
		c.Update(letter('9'))
		if !rendered(c) || c.previewPlain(3) != "  port = 9_080" {
			t.Fatalf("%s: preview did not follow edit: %q", name, c.previewPlain(3))
		}
		c.Update(ctrlKey('s'))
		saved := read(t, path)
		if saved != strings.Replace(encoded, "8_080", "9_080", 1) {
			t.Fatalf("%s: save changed unrelated bytes %q", name, saved)
		}
		before, after := strings.Split(encoded, "\n"), strings.Split(saved, "\n")
		changed := 0
		for i := range before {
			if before[i] != after[i] {
				changed++
			}
		}
		if changed != 1 {
			t.Errorf("%s: %d lines changed", name, changed)
		}
		c.Update(ctrlKey('z'))
		if !rendered(c) || c.previewPlain(3) != "  port = 8_080" {
			t.Errorf("%s: undo did not bring the preview back: %q", name, c.previewPlain(3))
		}
	}
}

// While a value is typed the file is invalid: only its statement says so.
func TestTOMLErrorWhileTypingKeepsTheRest(t *testing.T) {
	c, _ := tomlCard(t, "a = 1\nb = 2\n[t]\nc = 3\n")
	c.doc.move(pos{1, 5}, false)
	c.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	rendered(c)
	got := plainTOMLRows(*c.pv.doc)
	if len(got) != 5 || got[0] != "a = 1" || !strings.HasPrefix(got[1], "Invalid TOML at 2:5: ") || got[3] != "[t]" || got[4] != "  c = 3" {
		t.Fatalf("unexpected preview %q", got)
	}
	if !slices.Equal(c.pv.doc.notes, []int{1}) || c.pv.doc.warn {
		t.Errorf("notes %v, warn %v", c.pv.doc.notes, c.pv.doc.warn)
	}
	rows := c.drawPreview(c.previewArea(c.areas()))
	if !strings.Contains(rows[1], ui.Paint(theme.Amber).Render(got[1])) {
		t.Errorf("the note is not amber: %q", rows[1])
	}
	c.Update(ctrlKey('z'))
	if !rendered(c) || c.previewPlain(1) != "b = 2" || len(c.pv.doc.notes) != 0 {
		t.Errorf("undo: %q", plainTOMLRows(*c.pv.doc))
	}
}

func TestTOMLDrawsTheSample(t *testing.T) {
	const src = `name = "checkout"
started = 2026-12-27T10:00:00Z
[server]
port = 8_080
tls = { cert = "a.pem" }
origins = ["https://shop.example", "https://admin.example"]
[database]
size = 010
host = "a"
host = "b"
[[worker]]
queue = 'C:\jobs\mail'
[[worker]]
motd = """
Hello

  team"""
`
	want := []string{
		`name = "checkout"`, `started = 2026-12-27T10:00:00Z`, ``,
		`[server]`, `  port = 8_080`, `  tls = { cert = "a.pem" }`, `  origins = [`, `    "https://shop.example",`, `    "https://admin.example",`, `  ]`, ``,
		`[database]`, `Invalid TOML at 8:8: number with a leading zero`, `  host = "a"`, `  host = "b"`, `Invalid TOML at 10:1: duplicate key`, ``,
		`[[worker]] #1`, `  queue = 'C:\jobs\mail'`, ``,
		`[[worker]] #2`, `  motd = """`, `    Hello`, ``, `      team`,
	}
	d := renderTOML(src, 52)
	if got := plainTOMLRows(d); !slices.Equal(got, want) {
		t.Fatalf("\n got %q\nwant %q", got, want)
	}
	if !slices.Equal(d.notes, []int{12, 15}) {
		t.Errorf("notes %v", d.notes)
	}
	for row, ink := range map[int]string{
		0: sgrColor(theme.Lavender) + "name", 1: sgrColor(theme.Orange) + "2026", 3: "\x1b[1m", 4: sgrColor(theme.Amber) + "8_080",
		7: sgrColor(theme.Green) + `"https`, 17: sgrColor(theme.Gray), 21: sgrColor(theme.Gray) + `"""`, 22: sgrColor(theme.Green) + "Hello",
	} {
		if !strings.Contains(d.lines[row], ink) {
			t.Errorf("row %d has not %q: %q", row, ink, d.lines[row])
		}
	}
	if d = renderTOML("a = true\n", 52); !strings.Contains(d.lines[0], sgrColor(theme.Pink)+"true") {
		t.Errorf("a boolean is not pink: %q", d.lines[0])
	}
}

// What an escape stands for is never sent to the terminal.
func TestTOMLHostileEscapes(t *testing.T) {
	const src = `a = "\u001b[2J\u0007\e]52;c;aGk=\x07"
"\u001b[31mkey" = 1
b = """
\e[2J
\u009b2J\u202e\r"""
c = [{ "\e[H" = "\U0000001b[H" }, """\x1b[H"""]
["\e]0;x\u0007"]
d = "\e[1mbold"
`
	c, _ := tomlCard(t, src)
	doc := *c.pv.doc
	if len(doc.notes) > 0 || doc.warn {
		t.Fatalf("notes in %q", plainTOMLRows(doc))
	}
	for i, row := range doc.lines {
		if plain := csvColors.ReplaceAllString(row, ""); strings.ContainsFunc(plain, func(r rune) bool { return r < 0x20 || r >= 0x7f && r <= 0x9f || r == 0x202e }) {
			t.Errorf("control in row %d: %q", i, row)
		}
		for _, code := range csvColors.FindAllString(row, -1) {
			if code != "\x1b[0m" && code != "\x1b[1m" && code != "\x1b[m" && !strings.HasPrefix(code, "\x1b[38;2;") && !strings.HasPrefix(code, "\x1b[1;38;2;") {
				t.Errorf("a color of the file in row %d: %q", i, row)
			}
		}
	}
	for _, row := range c.drawPreview(c.previewArea(c.areas())) {
		if strings.Contains(row, "\x1b[2J") || strings.Contains(row, "\x1b[H") || strings.Contains(row, "\x1b]") {
			t.Errorf("the screen has %q", row)
		}
	}
}

func TestTOMLWithControlsIsReadOnly(t *testing.T) {
	c, _ := tomlCard(t, "a = 1 # \x1b[31mred\nb = \"x\u202ey\"\n")
	if c.editing || c.previewPlain(0) != "a = 1" {
		t.Fatalf("editing %v, preview %q", c.editing, plainTOMLRows(*c.pv.doc))
	}
}

// The blank row over a header is of the statement before it, so a header is at
// its own row.
func TestTOMLLineMap(t *testing.T) {
	t.Parallel()
	item := `"` + strings.Repeat("x", 20) + `"`
	for _, tc := range []struct {
		name, src string
		rows      []int // the row each line of the file is at
		lines     []int // the line each row is of
	}{
		{"tables", "a = 1\n\n[t]\nb = 2\n# x\n[u.v]\nc = 3\n", []int{0, 0, 2, 3, 3, 5, 6}, []int{0, 0, 2, 3, 3, 5, 6}},
		{"a header first", "# x\n[t]\nb = 2\n", []int{0, 0, 1}, []int{1, 2}},
		{"entries", "[[e]]\na = 1\n[[e]]\n[[e]]\na = 3\n", []int{0, 1, 3, 5, 6}, []int{0, 1, 1, 2, 2, 3, 4}},
		{"a long list", "a = [\n  " + item + ",\n  " + item + ",\n]\nb = 1\n", []int{0, 0, 0, 0, 4}, []int{0, 0, 0, 0, 4}},
		{"a list that fits", "a = [\n  1,\n  2,\n]\nb = 1\n", []int{0, 0, 0, 0, 1}, []int{0, 4}},
		{"a text", "a = \"\"\"\nx\n\ny\n\"\"\"\nb = 1\n", []int{0, 0, 0, 0, 0, 4}, []int{0, 0, 0, 0, 5}},
		{"an error", "a = 1\nb = \nc = 3\n", []int{0, 1, 2}, []int{0, 1, 2}},
		{"a clash", "a = 1\na = 2\nb = 3\n", []int{0, 1, 3}, []int{0, 1, 1, 2}},
	} {
		d := renderTOML(tc.src, 45)
		if len(d.lines) != len(tc.lines) {
			t.Errorf("%s: %d rows, want %d: %q", tc.name, len(d.lines), len(tc.lines), plainTOMLRows(d))
			continue
		}
		for line, want := range tc.rows {
			if got := d.rowOf(float64(line)); !near(got, float64(want)) {
				t.Errorf("%s: rowOf(%d) = %v, want %d", tc.name, line, got, want)
			}
		}
		for row, want := range tc.lines {
			if got := d.lineOf(float64(row)); !near(got, float64(want)) {
				t.Errorf("%s: lineOf(%d) = %v, want %d", tc.name, row, got, want)
			}
		}
	}
}

func TestTOMLSelectionDoesNotRender(t *testing.T) {
	c, _ := tomlCard(t, "a = 1\nb = 2\n")
	c.Draw()
	at := c.areas().code
	x, y := at.X+c.gutter(), at.Y
	c.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	if c.previewAsk() != nil {
		t.Fatal("selection requested another render")
	}
}

func TestTOMLResizeAndReload(t *testing.T) {
	var b strings.Builder
	for range 100 {
		b.WriteString("[[entry]]\nlist = [\"" + strings.Repeat("x", 45) + "\", \"" + strings.Repeat("y", 45) + "\"]\n\n")
	}
	src := b.String()
	c, dir, copied := fileCard(t, 220, map[string]string{"a.toml": src})
	path := filepath.Join(dir, "a.toml")
	takeIn(t, c, path)
	c.setMode(modePreview)
	rendered(c)
	const line = 150 // the header of entry 51
	c.pv.top = int(c.pv.doc.rowOf(line))
	rows := len(c.pv.doc.lines)
	c.host = sized{room{dir}, 90, copied}
	if !rendered(c) || c.pv.doc.width != previewWidth(c.previewArea(c.areas())) || len(c.pv.doc.lines) <= rows {
		t.Fatalf("not rendered to a narrow screen of %d: %d rows, %d before: %q", c.pv.doc.width, len(c.pv.doc.lines), rows, c.previewPlain(1))
	}
	if got := int(c.pv.doc.lineOf(float64(c.pv.top))); got != line {
		t.Errorf("the top moved to line %d", got+1)
	}
	if err := os.WriteFile(path, []byte(src+"[last]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.followDisk()
	if !rendered(c) || c.previewPlain(len(c.pv.doc.lines)-1) != "[last]" {
		t.Fatal("not read again")
	}
	if got := int(c.pv.doc.lineOf(float64(c.pv.top))); got != line {
		t.Errorf("after reading again the top is line %d", got+1)
	}
}
