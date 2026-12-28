// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/theme"
)

// drawnDiffTags are the colors of a preview and the short tags a test reads them by.
func drawnDiffTags() []string {
	return []string{
		"\x1b[1m" + sgrColor(theme.Lavender), "<path>", "\x1b[1m", "<bold>",
		diffPaper(theme.DiffAddBg), "<A>", diffPaper(theme.DiffDelBg), "<R>",
		sgrColor(theme.Green), "<+>", sgrColor(theme.Red), "<->", sgrColor(theme.Bright), "<text>",
		sgrColor(theme.Gray), "<gray>", sgrColor(theme.Muted), "<muted>", sgrColor(theme.Orange), "<tag>",
		csvReset, "</>",
	}
}

// drawnDiffTagged is the rows of a preview with their colors as short tags.
func drawnDiffTagged(d previewDoc) string {
	return strings.NewReplacer(drawnDiffTags()...).Replace(strings.Join(d.lines, "\n"))
}

// drawnDiffRows is the rows of a preview without their colors.
func drawnDiffRows(d previewDoc) []string {
	tags := drawnDiffTags()
	for i := 1; i < len(tags); i += 2 {
		tags[i] = ""
	}
	return strings.Split(strings.NewReplacer(tags...).Replace(strings.Join(d.lines, "\n")), "\n")
}

// checkDrawnDiff checks what the card relies on: spans that follow one another
// from the first row to the last, notes in order, rows within the width, and
// nothing in them that onlySGR would take out, nor a byte that is not text, which
// onlySGR lets through and a terminal may read as a control. A wide character has
// no way to fit in a width of one cell, where the card cuts it.
func checkDrawnDiff(t *testing.T, name string, d previewDoc) {
	t.Helper()
	if !d.discrete || len(d.spans) == 0 || d.spans[0].srcFrom != 0 {
		t.Fatalf("%s: no discrete map from line 0: %+v", name, d.spans)
	}
	row, line := 0, -1
	for _, s := range d.spans {
		if s.rowFrom != row || s.rowTo <= s.rowFrom || s.srcFrom <= line || s.srcTo != s.srcFrom {
			t.Fatalf("%s: span %+v after row %d and line %d", name, s, row, line)
		}
		row, line = s.rowTo, s.srcTo
	}
	if row != len(d.lines) {
		t.Fatalf("%s: the spans end at row %d of %d", name, row, len(d.lines))
	}
	if !slices.IsSorted(d.notes) || len(d.notes) > 0 && d.notes[len(d.notes)-1] >= len(d.lines) {
		t.Fatalf("%s: notes out of order: %v", name, d.notes)
	}
	rows := drawnDiffRows(d)
	if len(rows) != len(d.lines) {
		t.Fatalf("%s: a line break in a row", name)
	}
	for i, text := range rows {
		cells := csvCells(text)
		if cells > d.width && (d.width > 1 || cells > 2) {
			t.Fatalf("%s: row %d takes %d cells of %d: %q", name, i, cells, d.width, text)
		}
		if paper := d.lines[i]; strings.Contains(paper, "\x1b[48;2;") && (!strings.HasPrefix(paper, "\x1b[48;2;") ||
			cells < d.width || strings.Count(paper, csvReset) != 1 || !strings.HasSuffix(paper, csvReset)) {
			t.Fatalf("%s: the background of row %d of %d cells does not go from edge to edge: %q", name, i, d.width, paper)
		}
		if clean := onlySGR(d.lines[i]); clean != d.lines[i] || strings.ContainsAny(text, "\x1b\t") || !utf8.ValidString(text) {
			t.Fatalf("%s: row %d has more than text and colors: %q", name, i, d.lines[i])
		}
	}
}

// drawnDiffSample is a patch with everything there is to draw.
func drawnDiffSample() diffPatch {
	return diffPatch{
		files: 4, added: 2, removed: 2, last: 1204,
		parts: []diffPart{
			{src: 1, lines: []diffLine{
				{kind: diffProse, src: 1, text: "From: Ana <ana@example.com>"},
				{kind: diffSubject, src: 3, text: "[PATCH] count the quantity"},
				{kind: diffProse, src: 5},
				{kind: diffProse, src: 6, text: "Body."},
			}},
			{file: true, src: 9, path: "src/cart.go", added: 1, removed: 2, lines: []diffLine{
				{kind: diffHunk, src: 13, text: "func Total() {"},
				{kind: diffNote, src: 13, text: "! block of 1 old and 2 new lines (line 14)"},
				{kind: diffContext, src: 14, number: 9, text: "\tfor {"},
				{kind: diffRemoved, src: 15, number: 10, text: "a"},
				{kind: diffRemoved, src: 16, number: 11},
				{kind: diffAdded, src: 17, number: 1204, text: "a long line that has to go on the next row"},
				{kind: diffContext, src: 18, number: 1205},
				{kind: diffNoEnd, src: 19, text: "No newline at end of file"},
			}},
			{file: true, src: 20, path: "b.md", from: "a.md", tags: []string{"renamed", "mode changed"}},
			{file: true, src: 24, tags: []string{"new"}, added: 1, lines: []diffLine{
				{kind: diffHunk, src: 27},
				{kind: diffAdded, src: 28, number: 1, text: "x"},
			}},
			{file: true, src: 30, path: "logo.png", tags: []string{"binary"}},
		},
	}
}

func TestDrawDiffRows(t *testing.T) {
	t.Parallel()
	pad := func(n int) string { return strings.Repeat(" ", n) }
	want := []string{
		`<bold>4 files changed</>  <+>+2</> <->−2</>`,
		``,
		`<gray>From: Ana <ana@example.com></>`,
		`<bold>[PATCH] count the quantity</>`,
		``,
		`<gray>Body.</>`,
		``,
		`<path>src/cart.go</>  <+>+1</>  <->−2</>`,
		`   <muted>⋯   <muted>func Total() {</>`,
		`! block of 1 old and 2 new lines (line`,
		`14)`,
		`   <muted>9   <gray>    for {</>`,
		`<R>  <muted>10 <->− <text>a` + pad(32) + `</>`,
		`<R>  <muted>11 <->−` + pad(34) + `</>`,
		`<A><muted>1204 <+>+ <text>a long line that has to go on the</>`,
		`<A>       <text> next row` + pad(24) + `</>`,
		`<muted>1205</>`,
		`       <muted>No newline at end of file</>`,
		``,
		`<gray>a.md → </><path>b.md</>  <tag>renamed</>  <tag>mode changed</>`,
		``,
		`<gray>(no name)</>  <tag>new</>  <+>+1</>`,
		`   <muted>⋯</>`,
		`<A>   <muted>1 <+>+ <text>x` + pad(32) + `</>`,
		``,
		`<path>logo.png</>  <tag>binary</>`,
	}
	d := drawPatch(drawnDiffSample(), 40, false, maxDiffRows)
	if got := strings.Split(drawnDiffTagged(d), "\n"); !slices.Equal(got, want) {
		t.Errorf("unexpected preview:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !slices.Equal(d.notes, []int{9, 10}) {
		t.Errorf("notes at %v", d.notes)
	}
	checkDrawnDiff(t, "sample", d)
	for line, row := range map[int]int{0: 0, 1: 2, 2: 2, 8: 5, 9: 7, 12: 7, 13: 8, 17: 14, 18: 16, 23: 19, 24: 21, 99: 25} {
		if got := int(d.rowOf(float64(line))); got != row {
			t.Errorf("line %d is at row %d, want %d", line, got, row)
		}
	}
}

func TestDrawDiffFolded(t *testing.T) {
	t.Parallel()
	d := drawPatch(drawnDiffSample(), 50, true, maxDiffRows)
	want := []string{
		"4 files changed  +2 −2",
		"src/cart.go  +1  −2",
		"! block of 1 old and 2 new lines (line 14)",
		"a.md → b.md  renamed  mode changed",
		"(no name)  new  +1",
		"logo.png  binary",
	}
	if got := drawnDiffRows(d); !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
	if !slices.Equal(d.notes, []int{2}) {
		t.Errorf("notes at %v", d.notes)
	}
	checkDrawnDiff(t, "folded", d)
}

func TestDrawDiffWithoutFiles(t *testing.T) {
	t.Parallel()
	prose := diffPatch{parts: []diffPart{{src: 2, lines: []diffLine{{kind: diffProse, src: 2, text: "only words"}}}}}
	for _, folded := range []bool{false, true} {
		d := drawPatch(prose, 30, folded, maxDiffRows)
		if got := drawnDiffRows(d); !slices.Equal(got, []string{diffNoneNote, "", "only words"}) || !slices.Equal(d.notes, []int{0}) {
			t.Errorf("folded %v: rows %q, notes %v", folded, got, d.notes)
		}
		checkDrawnDiff(t, "prose", d)

		if d = drawPatch(diffPatch{}, 40, folded, maxDiffRows); !d.warn || !slices.Equal(d.lines, []string{diffEmptyNote}) {
			t.Errorf("nothing to draw: %+v", d)
		}
	}
	noted := diffPatch{parts: []diffPart{{lines: []diffLine{{kind: diffNote, text: "! odd"}, {kind: diffProse, src: 1, text: "words"}}}}}
	if got := drawnDiffRows(drawPatch(noted, 40, true, maxDiffRows)); !slices.Equal(got, []string{"0 files changed  +0 −0", "! odd"}) {
		t.Errorf("a note without a file: %q", got)
	}
}

func TestDrawDiffOneFile(t *testing.T) {
	t.Parallel()
	d := drawPatch(diffPatch{files: 1, parts: []diffPart{{file: true, path: "a"}}}, 40, false, maxDiffRows)
	if got := drawnDiffRows(d); !slices.Equal(got, []string{"1 file changed  +0 −0", "", "a"}) {
		t.Errorf("rows %q", got)
	}
	// The file starts at line 0, which the summary has.
	if !slices.Equal(d.spans, []span{{0, 0, 0, 3}}) {
		t.Errorf("spans %v", d.spans)
	}
}

func TestDrawDiffSizeRead(t *testing.T) {
	t.Parallel()
	d := renderDiff(strings.Repeat("+", maxRead+1), 80, false)
	if !d.warn || !slices.Equal(d.lines, []string{diffSizeNote}) {
		t.Errorf("over the size read: %d rows", len(d.lines))
	}
	if d = renderDiff(strings.Repeat("+", maxRead), 80, true); slices.Contains(d.lines, diffSizeNote) {
		t.Error("the size read is not drawn")
	}
	if d = renderDiff("", 0, false); !d.warn || d.width != 1 {
		t.Errorf("an empty patch: %+v", d)
	}
}

// drawnDiffWide is lines of a block with characters of every width.
func drawnDiffWide() []diffLine {
	var lines []diffLine
	for i, text := range []string{
		"", " ", "plain text that goes on for longer than a narrow preview", "日本語のテキストは二つのセルを取る",
		"🎉🎉 party 👩‍👩‍👧 family 👍🏽 ok 🇧🇷🇯🇵 flags ❤️ heart", "e\u0301\u0302 accents a\u0308", "\u0301starts with a mark",
		"\ttab\tand tab", "trailing   ", "a日b本c語d",
	} {
		for _, kind := range []diffKind{diffContext, diffAdded, diffRemoved, diffHunk, diffNoEnd, diffProse, diffSubject, diffNote} {
			lines = append(lines, diffLine{kind: kind, src: 1 + i*8 + int(kind), number: 7 + i*900, text: text})
		}
	}
	return lines
}

func TestDrawDiffWidths(t *testing.T) {
	t.Parallel()
	patch := drawnDiffSample()
	wide := diffPatch{files: 1, last: 90_000, parts: []diffPart{{file: true, path: "日本/🎉 a file.go", from: "語.go", lines: drawnDiffWide()}}}
	huge := diffPatch{files: 1, last: math.MaxInt, parts: []diffPart{{file: true, lines: []diffLine{{kind: diffAdded, src: 1, number: math.MaxInt, text: "x"}}}}}
	for width := range 81 {
		for name, patch := range map[string]diffPatch{"sample": patch, "wide": wide, "huge": huge} {
			for _, folded := range []bool{false, true} {
				checkDrawnDiff(t, name+" at "+strconv.Itoa(width), drawPatch(patch, width, folded, maxDiffRows))
			}
		}
	}
}

// The text of each line is all there, in order, whatever the width.
func TestDrawDiffKeepsText(t *testing.T) {
	t.Parallel()
	for width := 1; width <= 80; width++ {
		for _, line := range drawnDiffWide() {
			if line.kind > diffNoEnd {
				continue
			}
			d := drawPatch(diffPatch{files: 1, last: 9000, parts: []diffPart{{file: true, lines: []diffLine{line}}}}, width, false, maxDiffRows)
			got := noSpaces(strings.Join(drawnDiffRows(d)[d.spans[1].rowFrom:], ""))
			sign := map[diffKind]string{diffAdded: "+", diffRemoved: diffMinus, diffHunk: "⋯"}[line.kind]
			want := sign + noSpaces(cleanText(line.text))
			if number := strconv.Itoa(line.number); width >= 3+3+minDiffCode+1 && sign != "⋯" && line.kind != diffNoEnd {
				want = number + want
			}
			if got != want {
				t.Fatalf("width %d: %q, want %q", width, got, want)
			}
		}
	}
}

func TestDrawDiffNarrow(t *testing.T) {
	t.Parallel()
	patch := diffPatch{files: 1, last: 12, parts: []diffPart{{file: true, path: "a", lines: []diffLine{
		{kind: diffHunk, src: 1, text: "f()"}, {kind: diffContext, src: 2, number: 1, text: "one"},
		{kind: diffAdded, src: 3, number: 12, text: "seven or more"}, {kind: diffAdded, src: 4, number: 13},
	}}}}
	for width, want := range map[int][]string{
		16: {"  ⋯   f()", "  1   one", " 12 + seven or m", "      ore       ", " 13 +           "},
		15: {"⋯ f()", "  one", "+ seven or more", "+              "},
		4:  {"⋯ f(", "  )", "  on", "  e", "+ se", "  ve", "  n ", "  or", "   m", "  or", "  e ", "+   "},
		3:  {"⋯", "f()", "one", "+  ", "sev", "en ", "or ", "mor", "e  ", "+  "},
	} {
		d := drawPatch(patch, width, false, maxDiffRows)
		if got := drawnDiffRows(d)[d.spans[1].rowFrom:]; !slices.Equal(got, want) {
			t.Errorf("width %d: %q, want %q", width, got, want)
		}
	}
}

// Counts and tags go to the next row whole when they do not fit.
func TestDrawDiffFileRowBreaks(t *testing.T) {
	t.Parallel()
	patch := diffPatch{files: 1, added: 120, parts: []diffPart{{file: true, path: "long/path.go", tags: []string{"new"}, added: 120}}}
	want := []string{"1 file changed", "+120 −0", "long/path.go", "new  +120"}
	if got := drawnDiffRows(drawPatch(patch, 14, true, maxDiffRows)); !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
}

func TestDrawDiffHostileText(t *testing.T) {
	t.Parallel()
	var every strings.Builder
	for b := range 256 {
		every.WriteByte(byte(b))
		every.WriteByte('x')
	}
	for _, text := range []string{
		"\x1b[2J\x1b]0;title\x07", "\x1b[48;2;1;2;3mpaint", "\x1b]8;;https://example.com\x1b\\link", "\x1bPq\x1b\\", "\x1b", "\x9b2J", "\u009b2J",
		"a\u202eb\u2066c\u200bd\u2028e\ufeff", "one\ntwo\r\nthree\tfour", "\xff\xc3", "\xe2\x80", "\U000e0041", "a\u0085b", every.String(),
	} {
		patch := diffPatch{files: 1, last: 9, parts: []diffPart{{file: true, path: text, from: text, tags: []string{"renamed"}}}}
		file := &patch.parts[0]
		for kind := diffContext; kind <= diffProse; kind++ {
			file.lines = append(file.lines, diffLine{kind: kind, src: 1 + int(kind), text: text})
		}
		for _, width := range []int{1, 2, 7, 40, 600} {
			d := drawPatch(patch, width, false, maxDiffRows)
			checkDrawnDiff(t, strconv.Quote(text)+" at "+strconv.Itoa(width), d)
			if all := strings.Join(d.lines, ""); strings.ContainsAny(all, "\u202e\u2066\u200b\u2028\ufeff\u009b\u0085\U000e0041\r\x07\x7f") {
				t.Errorf("%q leaves a hidden character: %q", text, all)
			}
		}
	}
	// A path with nothing to show is still a file.
	d := drawPatch(diffPatch{files: 1, parts: []diffPart{{file: true, path: "\x1b\u200b"}}}, 40, true, maxDiffRows)
	if got := drawnDiffRows(d); got[1] != "(no name)" {
		t.Errorf("rows %q", got)
	}
}

// The same through the reader, whatever it makes of the text.
func TestRenderDiffHostileText(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"--- \"a/\\033[2J\\233x\\n\"\n+++ \"b/\\033[2J\\233x\\n\"\n@@ -1 +1 @@ \x1b[2J\n-\x1b]0;x\x07\n+\x9b2J\xff\n\\ \x1b[31m\n",
		bom + "From: \x1b[2J\nSubject: \x1b]8;;x\x07\n\n\u202etext\n",
		"diff --git a/\x1b[2J b/\x1b[2J\nBinary files \x1bc and \x1bc differ\n",
	} {
		for _, folded := range []bool{false, true} {
			if d := renderDiff(src, 30, folded); !d.warn {
				checkDrawnDiff(t, strconv.Quote(src), d)
			}
		}
	}
}

// The backgrounds are dark, so text without a color of its own could not be read
// on them where the terminal's own is dark.
func TestDrawDiffTextOnABackgroundHasAColor(t *testing.T) {
	t.Parallel()
	patch := diffPatch{files: 1, last: 90_000, parts: []diffPart{{file: true}}}
	for _, line := range drawnDiffWide() {
		if line.kind == diffAdded || line.kind == diffRemoved {
			patch.parts[0].lines = append(patch.parts[0].lines, line)
		}
	}
	for _, width := range []int{1, 3, 9, 30, 80} {
		rows := 0
		for row := range strings.SplitSeq(drawnDiffTagged(drawPatch(patch, width, false, maxDiffRows)), "\n") {
			row, added := strings.CutPrefix(row, "<A>")
			row, removed := strings.CutPrefix(row, "<R>")
			if !added && !removed {
				continue
			}
			rows++
			before, _, _ := strings.Cut(row, "<text>")
			before = strings.TrimSuffix(before, "</>")
			if number, sign, ok := strings.Cut(before, "<muted>"); ok {
				before = number + strings.TrimLeft(sign, "0123456789")
			}
			before = strings.NewReplacer("<+>+", "", "<->"+diffMinus, "").Replace(before)
			if strings.TrimSpace(before) != "" {
				t.Errorf("width %d: text without a color: %q", width, row)
			}
		}
		if rows < len(patch.parts[0].lines) {
			t.Errorf("width %d: only %d rows with a background", width, rows)
		}
	}
}

func TestDrawDiffRowLimit(t *testing.T) {
	t.Parallel()
	patch := drawnDiffSample()
	whole := drawPatch(patch, 40, false, maxDiffRows)
	for limit := 1; limit <= len(whole.lines); limit++ {
		d := drawPatch(patch, 40, false, limit)
		checkDrawnDiff(t, "limit "+strconv.Itoa(limit), d)
		if limit == len(whole.lines) {
			if !slices.Equal(d.lines, whole.lines) {
				t.Errorf("a patch of as many rows as the limit is not drawn whole")
			}
			break
		}
		if !slices.Equal(d.lines[:limit], whole.lines[:limit]) {
			t.Fatalf("limit %d: other rows: %q", limit, d.lines)
		}
		// Reading goes on at the first line that is not whole. The blank row before
		// a part is in the span above, but what it leaves out is the part.
		next := limit
		for _, s := range whole.spans {
			if next == s.rowTo-1 && next > s.rowFrom && whole.lines[next] == "" {
				next++
			}
		}
		want := csvLimitNote("Diff", int(whole.lineOf(float64(next)))+1)
		got := strings.Join(drawnDiffRows(d)[limit:], " ")
		if got != want {
			t.Errorf("limit %d: %q, want %q", limit, got, want)
		}
		if n := len(d.notes); n == 0 || d.notes[n-1] != len(d.lines)-1 {
			t.Errorf("limit %d: the note is not amber: %v", limit, d.notes)
		}
	}
}
