// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/theme"
)

// patchFile is what a patch says of a file.
type patchFile struct {
	path, from     string
	tags           []string
	added, removed int
}

// patchGen writes patches from random choices and keeps what they say.
type patchGen struct {
	*rand.Rand
	out   []string
	files []patchFile
	notes []string
	git   bool // the next file has to be of git: the block before it lacks lines
}

// patchTexts are lines of a file that look like lines of a patch, or that the
// drawing has to clean or wrap.
var patchTexts = []string{
	"a := 1", "", " ", "\tif x {", "}", "-- a comment", "++ counter", "- item", "+ item", "-- ", "--", "++", "@@ -1 +1 @@", "@@ -3,2 +3,2 @@ x", "@@@ -1 -1 +1 @@@",
	"diff --git a/z b/z", "index 0..1", "--- a/z", "+++ b/z", "\\ No newline at end of file", "GIT binary patch", "Binary files a and b differ", "*** old", "Subject: x",
	"From 46806e4248133e75dae8b4c23f7b5f3964b3a274 Mon", "commit 46806e4", "2.40.1", "\u6f22\u5b57 \U0001f600", "e\u0301\u200d", "\x1b[2J\x07\x1b]52;c;aGk=\x07", "\u009b2J\u202e", "tab\there", "back\\slash",
	strings.Repeat("words that wrap ", 12), strings.Repeat("\u6f22", 70), strings.Repeat("x", 150),
}

// patchNames are names of files, and how git writes them.
var patchNames = []struct{ name, written string }{
	{"x.go", ""}, {"src/cart.go", ""}, {"a b.txt", ""}, {"b/b", ""}, {"dev/null", ""},
	{"q\"uote", `q\"uote`}, {"caf\u00e9.md", `caf\303\251.md`}, {"back\\slash", `back\\slash`}, {"tab\tname", `tab\tname`}, {"bell\x07\x1b[2J", `bell\a\033[2J`},
}

// some is true once in n times.
func (g *patchGen) some(n int) bool { return g.IntN(n) == 0 }

// line writes lines of the patch.
func (g *patchGen) line(lines ...string) { g.out = append(g.out, lines...) }

// block writes a block and returns how many lines it adds and removes. Some
// have a header that says other counts, which is a note.
func (g *patchGen) block() (added, removed int) {
	lie := g.some(6)
	header := len(g.out)
	g.line("")
	context := 0
	for range 1 + g.IntN(8) {
		text := patchTexts[g.IntN(len(patchTexts))]
		if lie {
			// Where a block with other counts ends depends on what its lines say.
			text = "plain"
		}
		switch g.IntN(3) {
		case 0:
			context++
			if text != "" || g.some(2) {
				text = " " + text
			}
			g.line(text)
		case 1:
			added++
			g.line("+" + text)
		default:
			removed++
			g.line("-" + text)
		}
		if g.some(12) {
			g.line("\\ No newline at end of file")
		}
	}
	before, after := context+removed, context+added
	if lie {
		before, after, g.git = max(before+g.IntN(5)-2, 0), max(after+g.IntN(5)-2, 0), true
		if before != context+removed || after != context+added {
			g.notes = append(g.notes, fmt.Sprintf("! block of %d old and %d new lines, not the %d and %d of its header (line %d)", context+removed, context+added, before, after, header+1))
		}
	}
	count := func(n int) string {
		if n == 1 && g.some(2) {
			return ""
		}
		return "," + strconv.Itoa(n)
	}
	g.out[header] = fmt.Sprintf("@@ -%d%s +%d%s @@", g.IntN(3000), count(before), g.IntN(3000), count(after))
	if g.some(2) {
		g.out[header] += " func f() {"
	}
	return added, removed
}

// file writes a file, of git or of diff -u.
func (g *patchGen) file() {
	name := patchNames[g.IntN(len(patchNames))]
	quote := func(prefix string) string {
		if name.written != "" {
			return `"` + prefix + name.written + `"`
		}
		return prefix + name.name
	}
	f, before, after := patchFile{path: name.name}, quote("a/"), quote("b/")
	if g.git || g.some(2) {
		g.git = false
		g.line("diff --git " + before + " " + after)
		switch g.IntN(7) {
		case 0:
			f.tags, before = []string{"new"}, "/dev/null"
			g.line("new file mode 100644")
		case 1:
			f.tags, after = []string{"deleted"}, "/dev/null"
			g.line("deleted file mode 100644")
		case 2:
			f.tags = []string{"mode changed"}
			g.line("old mode 100644", "new mode 100755")
		case 3:
			f.tags, f.from = []string{"renamed"}, "old name"
			g.line("similarity index 90%", "rename from old name", "rename to "+quote(""))
			before = "a/old name"
		case 4:
			f.tags = []string{"binary"}
			g.line("index 1..2 100644", "GIT binary patch", "literal 7", "OcmeAS@N;KiW&r>QQUP`V", "", "literal 7", "OcmeAS@N;KiWC8#POaXEL", "")
			g.files = append(g.files, f)
			return
		}
		g.line("index 1111111..2222222 100644")
	} else {
		if g.some(4) {
			f.path, before, after = "new/"+name.name, quote("old/"), quote("new/")
		}
		before, after = before+"\t2026-12-27 23:44:53", after+"\t2026-12-27 23:44:54"
	}
	g.line("--- "+before, "+++ "+after)
	for range 1 + g.IntN(3) {
		added, removed := g.block()
		f.added, f.removed = f.added+added, f.removed+removed
		if g.git {
			break // the lines that a block lacks would be looked for in the next
		}
	}
	g.files = append(g.files, f)
}

// newPatchGen writes a whole patch.
func newPatchGen(seed uint64) *patchGen {
	g := &patchGen{Rand: rand.New(rand.NewPCG(seed, 8))}
	if g.some(3) {
		g.line("From 46806e4248133e75dae8b4c23f7b5f3964b3a274 Mon Sep 17 00:00:00 2001", "From: Ana <ana@example.com>", "Date: today",
			"Subject: [PATCH] a long", " subject", "", "A message.", "---", " x | 2 +-", "")
	}
	for range 1 + g.IntN(4) {
		g.file()
		if !g.git && g.some(4) {
			g.line("", "", "Text between files.")
		}
	}
	if g.some(4) {
		g.line("-- ", "2.98.0")
	}
	return g
}

// text is the patch.
func (g *patchGen) text() string { return strings.Join(g.out, "\n") + "\n" }

// diffSourceLines is the lines the reader takes from src.
func diffSourceLines(src string) []string {
	lines := strings.Split(strings.TrimSuffix(src, "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines
}

// checkDiffRead checks what is true of any text read: each line is one of the
// source, in order, numbered from the header of its block, and the totals are
// those of the lines.
func checkDiffRead(src string) error {
	source, patch := diffSourceLines(src), readDiff(src)
	files, added, removed, last, at := 0, 0, 0, 0, -1
	for i, part := range patch.parts {
		if part.src < 0 || part.src >= len(source) || part.src <= at {
			return fmt.Errorf("part %d is at line %d, after %d of %d", i, part.src, at, len(source))
		}
		if at = part.src - 1; part.file {
			files++
		}
		plus, minus, before, after, header := 0, 0, 0, 0, -1
		for j, line := range part.lines {
			if line.src <= at && !(line.kind == diffNote && line.src == header) {
				return fmt.Errorf("part %d, line %d is at %d, after %d", i, j, line.src, at)
			}
			if at = line.src; at >= len(source) {
				return fmt.Errorf("part %d, line %d is at %d of %d", i, j, at, len(source))
			}
			written, number := source[at], 0
			switch line.kind {
			case diffHunk:
				header = at
				if _, err := fmt.Sscanf(written, "@@ -%d", &before); err != nil {
					return fmt.Errorf("a block starts at %q", written)
				}
				_, side, _ := strings.Cut(written, " +")
				if _, err := fmt.Sscanf(side, "%d", &after); err != nil || !strings.HasSuffix(written, line.text) {
					return fmt.Errorf("title %q of %q: %v", line.text, written, err)
				}
			case diffAdded:
				number, plus, after, written = after, plus+1, after+1, strings.TrimPrefix(written, "+")
			case diffRemoved:
				number, minus, before, written = before, minus+1, before+1, strings.TrimPrefix(written, "-")
			case diffContext:
				number, before, after, written = after, before+1, after+1, strings.TrimPrefix(written, " ")
			case diffNote:
				if !strings.HasSuffix(line.text, "(line "+strconv.Itoa(at+1)+")") {
					return fmt.Errorf("note %q at line %d", line.text, at+1)
				}
			}
			if line.kind <= diffRemoved && (line.text != written || line.number != number || header < 0) {
				return fmt.Errorf("line %d is %d %q, want %d %q", at+1, line.number, line.text, number, written)
			}
			last = max(last, number)
		}
		if part.added != plus || part.removed != minus {
			return fmt.Errorf("part %d says +%d -%d and has +%d -%d", i, part.added, part.removed, plus, minus)
		}
		added, removed = added+plus, removed+minus
	}
	if patch.files != files || patch.added != added || patch.removed != removed || patch.last != last {
		return fmt.Errorf("totals %d +%d -%d, last %d, want %d +%d -%d, last %d", patch.files, patch.added, patch.removed, patch.last, files, added, removed, last)
	}
	return nil
}

// checkDiffRow checks that a row is text and colors of the preview only, closed
// at its end, and that a background goes to the edge.
func checkDiffRow(row string, width int) error {
	plain := csvColors.ReplaceAllString(row, "")
	if !utf8.ValidString(row) || strings.ContainsFunc(plain, func(r rune) bool {
		return r < 0x20 || r >= 0x7f && r <= 0x9f || r >= 0x202a && r <= 0x202e || r == 0x2028 || r == 0x2029
	}) {
		return fmt.Errorf("control or bad text in %q", row)
	}
	cells, last := csvCells(plain), ""
	for _, code := range csvColors.FindAllString(row, -1) {
		last = code
		switch {
		case code == "\x1b[0m", code == "\x1b[m", code == "\x1b[1m", strings.HasPrefix(code, "\x1b[38;2;"):
		case code == diffPaper(theme.DiffAddBg), code == diffPaper(theme.DiffDelBg):
			if cells < width {
				return fmt.Errorf("the background ends at cell %d of %d: %q", cells, width, row)
			}
		default:
			return fmt.Errorf("a color of the file in %q", row)
		}
	}
	if last != "" && last != "\x1b[0m" && last != "\x1b[m" {
		return fmt.Errorf("color left open in %q", row)
	}
	// Nothing can be done for a wide character in one cell.
	if cells > width {
		if size, _ := csvGlyph(plain); width == 1 && size == len(plain) {
			return nil
		}
		return fmt.Errorf("%d cells, over %d: %q", cells, width, row)
	}
	return nil
}

// checkDiffDoc checks what is true of the preview of any text of that many lines.
func checkDiffDoc(d previewDoc, width, lines int) error {
	if d.width != width || len(d.lines) == 0 || !d.warn && !d.discrete {
		return fmt.Errorf("width %d, %d rows, discrete %v", d.width, len(d.lines), d.discrete)
	}
	for i, row := range d.lines {
		if err := checkDiffRow(row, width); err != nil {
			return fmt.Errorf("row %d: %w", i, err)
		}
	}
	for i, n := range d.notes {
		if n < 0 || n >= len(d.lines) || i > 0 && n <= d.notes[i-1] {
			return fmt.Errorf("notes out of order or range: %v of %d rows", d.notes, len(d.lines))
		}
	}
	if d.warn {
		return nil
	}
	row, line := 0, -1
	for i, s := range d.spans {
		if s.srcFrom <= line || s.srcTo < s.srcFrom || s.srcTo >= lines || s.rowFrom != row || s.rowTo <= s.rowFrom {
			return fmt.Errorf("bad span %d: %v after line %d, row %d, in %d lines", i, s, line, row, lines)
		}
		row, line = s.rowTo, s.srcTo
	}
	if row != len(d.lines) {
		return fmt.Errorf("the spans end at row %d of %d", row, len(d.lines))
	}
	return nil
}

// checkDiffFold checks that the list of files has, of each file, the row and the
// notes that the whole preview has. The width has to be one where none wraps.
func checkDiffFold(src string, width int) error {
	patch, open, folded := readDiff(src), renderDiff(src, width, false), renderDiff(src, width, true)
	if patch.files == 0 {
		return nil
	}
	want := []string{open.lines[0]}
	for _, part := range patch.parts {
		row := int(open.rowOf(float64(part.src)))
		if part.src == 0 {
			row = 2 // under the first row and a blank one, which are of its line too
		}
		if part.file {
			want = append(want, open.lines[row])
		}
		for _, line := range part.lines {
			if line.kind == diffNote {
				want = append(want, cleanText(line.text))
			}
		}
	}
	if !slices.Equal(folded.lines, want) {
		return fmt.Errorf("folded %q, want %q", folded.lines, want)
	}
	return nil
}

// checkDiffText checks how any text is read and drawn, whole and folded.
func checkDiffText(src string, widths ...int) error {
	source := strings.ToValidUTF8(strings.TrimPrefix(src, bom), "\ufffd")
	if err := checkDiffRead(source); err != nil {
		return err
	}
	for _, width := range widths {
		for _, folded := range []bool{false, true} {
			if err := checkDiffDoc(renderDiff(src, width, folded), width, strings.Count(src, "\n")+1); err != nil {
				return fmt.Errorf("width %d, folded %v: %w", width, folded, err)
			}
		}
	}
	return checkDiffFold(source, 5000)
}

// What the patches written here say is what the reader finds in them.
func TestDiffGeneratedPatches(t *testing.T) {
	t.Parallel()
	for seed := range uint64(1500) {
		g := newPatchGen(seed)
		src := g.text()
		patch := readDiff(src)
		var files []patchFile
		var notes []string
		for _, part := range patch.parts {
			if part.file {
				files = append(files, patchFile{part.path, part.from, part.tags, part.added, part.removed})
			}
			for _, line := range part.lines {
				if line.kind == diffNote {
					notes = append(notes, line.text)
				}
			}
		}
		if !slices.EqualFunc(files, g.files, func(a, b patchFile) bool {
			return a.path == b.path && a.from == b.from && slices.Equal(a.tags, b.tags) && a.added == b.added && a.removed == b.removed
		}) {
			t.Fatalf("seed %d:\n got %+v\nwant %+v\n%s", seed, files, g.files, src)
		}
		if !slices.Equal(notes, g.notes) {
			t.Fatalf("seed %d:\n got %q\nwant %q\n%s", seed, notes, g.notes, src)
		}
		if err := checkDiffText(src, 1+int(seed%24), 52); err != nil {
			t.Fatalf("seed %d: %v\n%s", seed, err, src)
		}
	}
}

// editPatch is a patch after some edits of its lines by hand.
func editPatch(g *patchGen) string {
	lines := slices.Clone(g.out)
	for range 1 + g.IntN(4) {
		from := g.IntN(len(lines))
		to := min(from+1+g.IntN(4), len(lines))
		switch g.IntN(4) {
		case 0:
			if to-from < len(lines) {
				lines = slices.Delete(lines, from, to)
			}
		case 1:
			lines = slices.Insert(lines, from, slices.Clone(lines[from:to])...)
		case 2:
			lines = slices.Insert(lines, from, []string{"+", "-", " ", ""}[g.IntN(4)]+patchTexts[g.IntN(len(patchTexts))])
		default:
			lines[from] = lines[from][min(1, len(lines[from])):]
		}
	}
	return strings.Join(lines, "\n")
}

func TestDiffEditedPatches(t *testing.T) {
	t.Parallel()
	for seed := range uint64(1500) {
		src := editPatch(newPatchGen(seed))
		if err := checkDiffText(src, 1+int(seed%24), 52); err != nil {
			t.Fatalf("seed %d: %v\n%s", seed, err, src)
		}
	}
}

// diffHostile is text meant to break the reader or the drawing.
func diffHostile() map[string]string {
	const head = "--- a/x\n+++ b/x\n"
	return map[string]string{
		"nothing":              "",
		"blank lines":          "\n \n\t\n\r\n",
		"no diff":              "just\n\n\ntext\n",
		"bom":                  bom + head + "@@ -1 +1 @@\n-a\n+b\n",
		"not UTF-8":            "--- a/\xff\n+++ b/\xff\n@@ -1 +1 @@ \xc3\n-\xe6\xbc\n+\xff\xfe\n",
		"bytes in quotes":      "--- \"a/\\377\\033[2J\\n\"\n+++ \"b/\\377\\033[2J\\n\"\n@@ -1 +1 @@\n-a\n+b\n",
		"CRLF":                 strings.ReplaceAll(head+"@@ -1,2 +1,2 @@ t\n a\n-b\n+c\n", "\n", "\r\n"),
		"highest number":       head + "@@ -9223372036854775806 +9223372036854775806 @@\n-a\n+b\n",
		"number over an int":   head + "@@ -9223372036854775808 +1 @@\n-a\n+b\n",
		"count over an int":    head + "@@ -1,99999999999999999999 +1 @@\n-a\n+b\n",
		"start and count over": head + "@@ -9223372036854775807,2 +9223372036854775807,2 @@\n a\n b\n c\n",
		"header alone":         "@@ -1 +1 @@",
		"headers alone":        strings.Repeat("@@ -1 +1 @@\n", 500),
		"names alone":          strings.Repeat(head, 500),
		"old names alone":      strings.Repeat("--- a/x\n", 2000),
		"files alone":          strings.Repeat("diff --git a/x b/x\n", 500),
		"mails alone":          strings.Repeat("From 46806e4248133e75dae8b4c23f7b5f3964b3a274 x\n", 500),
		"stars":                strings.Repeat("*** x\n--- y\n", 500),
		"no signs":             head + "@@ -1,900 +1,900 @@\n" + strings.Repeat("\n", 900),
		"all removed":          head + "@@ -1,9 +0,0 @@\n" + strings.Repeat("--- a\n", 900),
		"marks alone":          head + "@@ -1 +1 @@\n-\u0301\n+" + strings.Repeat("e\u0301", 300) + "\n",
		"wide":                 head + "@@ -0,0 +1 @@\n+" + strings.Repeat("\u6f22\U0001f600", 300) + "\n",
		"escapes":              "\x1b[2J\n--- a/\x1b]0;x\x07\n+++ b/\x9b\n@@ -1 +1 @@ \x1b[31m\n-\x1b[2J\n+\u202e\x00\n\\ \x1bc\n",
		"long texts":           head + "@@ -1 +1 @@ " + strings.Repeat("t", 5000) + "\n-" + strings.Repeat("x", 9000) + "\n+" + strings.Repeat("w ", 4000) + "\n",
	}
}

// diffSeeds are the texts the fuzz starts from.
func diffSeeds() []string {
	seeds := []string{panePatch, "diff --cc x\n@@@ -1 -1 +1 @@@\n  a\n", "*** x\n--- y\n***************\n*** 1 ****\n", "Binary files a and b differ\n"}
	texts := diffHostile()
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for name := range texts {
			if !yield(name) {
				return
			}
		}
	}) {
		src := texts[name]
		seeds = append(seeds, src[:min(len(src), 2<<10)])
	}
	for seed := range uint64(12) {
		g := newPatchGen(seed)
		seeds = append(seeds, g.text(), editPatch(g))
	}
	return seeds
}

func TestDiffHostileFiles(t *testing.T) {
	t.Parallel()
	texts := diffHostile()
	for i, s := range diffSeeds() {
		texts["seed "+strconv.Itoa(i)] = s
	}
	for name, src := range texts {
		if err := checkDiffText(src, 1, 2, 3, 7, 16, 52, 157); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func FuzzRenderDiff(f *testing.F) {
	for _, seed := range diffSeeds() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<16 {
			return
		}
		if err := checkDiffText(src, 1, 7, 20, 52); err != nil {
			t.Fatal(err)
		}
	})
}
