// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"unicode"
	"unicode/utf8"

	"charm.land/glamour/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

func TestOnlySGR(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"colors stay", "a\x1b[1mb\x1b[0m", "a\x1b[1mb\x1b[0m"},
		{"truecolor stays", "\x1b[38;2;1;2;3mx", "\x1b[38;2;1;2;3mx"},
		{"hyperlink goes", "\x1b]8;;http://x\x1b\\link\x1b]8;;\x1b\\", "link"},
		{"erase goes", "a\x1b[2Jb", "ab"},
		{"cursor move goes", "a\x1b[5Ab", "ab"},
		{"private mode goes", "a\x1b[?25lb", "ab"},
		{"title goes", "a\x1b]0;title\x07b", "ab"},
		{"controls go", "a\x07b\x00c\rd", "abcd"},
		{"tab stays", "\tx", "\tx"},
		{"wide letters stay", "漢字 ok", "漢字 ok"},
		{"what goes at both ends", "\x1b[2Ja\x1b[2J", "a"},
		{"nothing stays", "\x1b[2J\r", ""},
		{"color never ended goes", "a\x1b[31", "a"},
		{"color with a space inside goes", "a\x1b[1 mb", "ab"},
		{"title never ended goes to the end", "a\x1b]0;b\x1b[2", "a"},
		{"title with 0x9c inside a letter goes whole", "a\x1b]0;Ü 日本 朝\x07b", "ab"},
		{"link with 0x9c inside a letter goes whole", "\x1b]8;;http://x/Ü/本\x1b\\link\x1b]8;;\x1b\\", "link"},
		{"title ends at the C1 terminator", "a\x1b]0;t\u009cb", "ab"},
		{"bell does not end a device string", "a\x1bPq\x07b\x1b\\c", "ac"},
		{"title canceled goes to where it was", "a\x1b]0;t\x18b\x1b]0;t\x1b[1mc", "ab\x1b[1mc"},
		{"C1 controls go", "a\u009b2Jb\u009d0;t\u0085", "a2Jb0;t"},
		{"bytes that are not text go", "a\x9b2Jb\x9d\xff\xe6\x9cc", "a2Jbc"},
		{"the replacement character stays", "a\ufffdb", "a\ufffdb"},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := onlySGR(tc.in); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// sgrParts is what onlySGR reads, one part at a time: the first group is a color
// and the second a letter, the two that stay.
var sgrParts = regexp.MustCompile(`(?s)^(?:(\x1b\[[0-9:;]*m)` +
	`|\x1b\][^\x07\x18\x1a\x1b\x{9c}]*(?:\x07|\x1b\\|\x{9c})?` +
	`|\x1b[PX^_][^\x18\x1a\x1b\x{9c}]*(?:\x1b\\|\x{9c})?` +
	`|\x1b\[[0-?]*[ -/]*[@-~]?` +
	`|\x1b[ -/]*[0-~]?` +
	`|[\x00-\x08\x0a-\x1f\x7f-\x{9f}]` +
	`|(.))`)

// sgrByParts is onlySGR written as an expression, to compare with.
func sgrByParts(s string) string {
	var out strings.Builder
	for len(s) > 0 {
		m := sgrParts.FindStringSubmatch(s)
		if s = s[len(m[0]):]; utf8.ValidString(m[2]) {
			out.WriteString(m[1] + m[2])
		}
	}
	return out.String()
}

// checkSGR fails when onlySGR answers other than the expression, or lets through
// anything but text, tabs and colors.
func checkSGR(t *testing.T, s string) {
	t.Helper()
	got := onlySGR(s)
	if want := sgrByParts(s); got != want {
		t.Fatalf("%q: got %q, want %q", s, got, want)
	}
	control := func(r rune) bool { return r != '\t' && unicode.IsControl(r) }
	if text := sgrOnly.ReplaceAllString(got, ""); !utf8.ValidString(text) || strings.ContainsFunc(text, control) {
		t.Fatalf("%q: not only text and colors: %q", s, got)
	}
}

// sgrPieces are parts that mean something to a terminal, also cut short, and letters that join the one after them.
var sgrPieces = []string{
	"a", " ", "m", "0", ";", ":", "?", "[", "]", "\\", "\t", "\n", "\r", "\x00", "\x07", "\x18", "\x1a", "\x1f", "\x7f",
	"\x1b", "\x1b[", "\x1b[1m", "\x1b[38;2;1;2;3m", "\x1b[4:3m", "\x1b[m", "\x1b[?25l", "\x1b[>4;1m", "\x1b[1 m",
	"\x1b[2J", "\x1b]0;t", "\x1b]8;;x\x1b\\", "\x1bP1m", "\x1b_x", "\x1b^x", "\x1bXx", "\x1b(B", "\x1b(", "\x1b\\", "é", "Ü", "漢", "朝", "👩\u200d💻", "e\u0301",
	"\u0600", "\u200d", "\u0301", "\u0080", "\u0085", "\u009b", "\u009c", "\u009d", "\u009f", "\u00a0", "\ufffd", "\u2028", "\ufeff",
	"\x80", "\x90", "\x9b", "\x9b1m", "\x9b2J", "\x9c", "\x9d", "\x9f", "\xc3", "\xe6\xbc", "\xf0\x9f", "\xff",
}

// Any one, two or three of the pieces in a row leave only text and colors.
func TestOnlySGRLeavesTextAndColors(t *testing.T) {
	t.Parallel()
	for _, a := range sgrPieces {
		checkSGR(t, a)
		for _, b := range sgrPieces {
			checkSGR(t, a+b)
			for _, c := range sgrPieces {
				checkSGR(t, a+b+c)
			}
		}
	}
}

func FuzzOnlySGR(f *testing.F) {
	for _, piece := range sgrPieces {
		f.Add("x" + piece + "\x1b[0my")
	}
	f.Fuzz(func(t *testing.T, s string) { checkSGR(t, s) })
}

// Text with only colors, which nearly every row is, is not copied.
func TestOnlySGRDoesNotCopyWhatStays(t *testing.T) {
	row := strings.Repeat("\x1b[1mword\x1b[0m 漢\t", 100)
	if n := testing.AllocsPerRun(10, func() { onlySGR(row) }); n != 0 {
		t.Fatalf("%v allocations", n)
	}
}

var sgrOnly = regexp.MustCompile("\x1b\\[[0-9;:]*m")

func planSource(t testing.TB) string {
	t.Helper()
	data, err := os.ReadFile("testdata/plan.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// What the renderer sends to the screen is text and colors, whatever the
// document held.
func TestPreviewHasOnlySGR(t *testing.T) {
	source := "[a](http://x) ![i](p.png) <b>h</b> \x1b]8;;http://y\x1b\\z\x1b]8;;\x1b\\\n"
	d := renderPreview(source, 40, newBlockCache(10))
	if len(d.lines) == 0 {
		t.Fatal("nothing rendered")
	}
	for _, line := range d.lines {
		if strings.Contains(sgrOnly.ReplaceAllString(line, ""), "\x1b") {
			t.Fatalf("not only colors: %q", line)
		}
	}
}

// The renderer writes the address of a link in a sequence, and none of it is left
// beside the name of the link, also when a letter of it has the byte 0x9c. The
// addresses here have no hyphen: the renderer cuts a row at one that comes after
// such a letter, in the middle of the sequence, and that is not seen here.
func TestPreviewLinkAddressLeavesNothing(t *testing.T) {
	for _, address := range []string{"https://x.org/Übung/a", "https://x.org/日本語", "https://x.org/Москва", "https://x.org/月/a"} {
		d := renderPreview("See [docs]("+address+") now\n", 60, newBlockCache(10))
		want := "See docs " + address + " now"
		if got := strings.TrimSpace(ansi.Strip(strings.Join(d.lines, "\n"))); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// The renderer turns an entity into its character, so the document can hold a
// control character that its source does not.
func TestPreviewDropsControlsFromEntities(t *testing.T) {
	d := renderPreview("&#27;]0;朝&#8;&#14;&#7;a &#x9d;b&#x90; `&#x1b;[2J` c\n", 60, newBlockCache(10))
	text := sgrOnly.ReplaceAllString(strings.Join(d.lines, ""), "")
	if strings.ContainsFunc(text, unicode.IsControl) || !utf8.ValidString(text) {
		t.Fatalf("not only text: %q", text)
	}
	if !strings.HasPrefix(text, "a b ") {
		t.Fatalf("%q", text)
	}
}

// An entity also brings back the invisible characters that the reader takes out
// of a file, which reorder or hide the text around them.
func TestPreviewDropsHiddenCharactersFromEntities(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"direction", "a &#x202e;abc&#x202c; b", "a abc b"},
		{"zero width", "r&#x200b;m &shy;x", "rm x"},
		{"separators", "a&#x2028;b&#x2029;c", "abc"},
		{"in code color", "`k` &#x202e;abc", "\u00a0k\u00a0 abc"},
		{"joined emoji stays", "\U0001F469&#x200d;\U0001F4BB ok", "\U0001F469\u200d\U0001F4BB ok"},
		{"tab is one space", "a&#9;b", "a b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := renderPreview(tc.in+"\n", 60, newBlockCache(10))
			if got := strings.TrimRight(ansi.Strip(strings.Join(d.lines, "\n")), " "); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// The colors of a code block and of bold text part an emoji from its joiner, and
// the joiner stays: what is dropped is told from the text without the colors.
func TestPreviewKeepsJoinersPartedByColors(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"code block", "```go\nx := \U0001F469\u200d\U0001F4BB \u2764\ufe0f\n```\n", "\U0001F469\u200d\U0001F4BB \u2764\ufe0f"},
		{"script in code", "```js\nconst \u0915\u094d\u200d\u0937 = 1\n```\n", "\u0915\u094d\u200d\u0937"},
		{"bold", "**\U0001F469&#x200d;**\U0001F4BB\n", "\U0001F469\u200d\U0001F4BB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := strings.Join(renderPreview(tc.in, 60, newBlockCache(10)).lines, "\n")
			if !strings.Contains(rows, "\x1b[") {
				t.Fatalf("no colors: %q", rows)
			}
			if got := ansi.Strip(rows); !strings.Contains(got, tc.want) {
				t.Fatalf("got %q, want %q in it", got, tc.want)
			}
		})
	}
}

// A list item rendered alone keeps its number.
func TestPreviewKeepsOrderedNumbers(t *testing.T) {
	d := renderPreview("3. a\n4. b\n", 40, newBlockCache(10))
	text := ansi.Strip(strings.Join(d.lines, "\n"))
	if !strings.Contains(text, "3.") || !strings.Contains(text, "4.") {
		t.Fatalf("%q", text)
	}
}

func trimmedLines(out string) []string {
	lines := strings.Split(out, "\n")
	for len(lines) > 0 && strings.TrimSpace(ansi.Strip(lines[0])) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(ansi.Strip(lines[len(lines)-1])) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// Cutting the document into blocks does not stretch it: the blocks come out
// about as many rows as the document rendered whole.
func TestPreviewSpacing(t *testing.T) {
	source := strings.SplitN(planSource(t), "---\n\n", 2)[1] // without its front matter, which whole is not YAML
	for _, width := range []int{60, 100} {
		r, err := glamour.NewTermRenderer(glamour.WithStylesFromJSONBytes(theme.MarkdownDocument()), glamour.WithWordWrap(width))
		if err != nil {
			t.Fatal(err)
		}
		out, err := r.Render(source)
		if err != nil {
			t.Fatal(err)
		}
		whole := len(trimmedLines(out))
		got := len(renderPreview(source, width, newBlockCache(maxCachedBlocks)).lines)
		if got*100 < whole*95 || got*100 > whole*105 {
			t.Errorf("width %d: %d rows in blocks, %d whole", width, got, whole)
		}
	}
}

func TestPreviewSpans(t *testing.T) {
	d := renderPreview("# A\n\npar\n", 40, newBlockCache(10))
	if len(d.spans) != 2 {
		t.Fatalf("%+v", d.spans)
	}
	if d.spans[0].srcFrom != 0 || d.spans[1].srcFrom != 2 {
		t.Fatalf("%+v", d.spans)
	}
	if d.spans[0].rowFrom != 0 || d.spans[0].rowTo > d.spans[1].rowFrom || d.spans[1].rowTo != len(d.lines) {
		t.Fatalf("%+v of %d rows", d.spans, len(d.lines))
	}
	if d.width != 40 {
		t.Fatalf("width %d", d.width)
	}
}

// A heading sits right over what it heads, as in the style of the whole
// document.
func TestPreviewHeadingHugsItsBlock(t *testing.T) {
	d := renderPreview("# H\n\ntext\n", 40, newBlockCache(10))
	plain := make([]string, len(d.lines))
	for i, line := range d.lines {
		plain[i] = strings.TrimSpace(ansi.Strip(line))
	}
	if len(plain) != 2 || plain[0] != "H" || plain[1] != "text" {
		t.Fatalf("%q", plain)
	}
}

// Items of one list sit one under the other; blocks are parted by a blank row.
func TestPreviewSeparatesBlocksNotItems(t *testing.T) {
	d := renderPreview("- a\n- b\n\ntext\n", 40, newBlockCache(10))
	plain := make([]string, len(d.lines))
	for i, line := range d.lines {
		plain[i] = strings.TrimSpace(ansi.Strip(line))
	}
	a, b, text := -1, -1, -1
	for i, line := range plain {
		switch {
		case strings.HasSuffix(line, "a") && a < 0:
			a = i
		case strings.HasSuffix(line, "b") && b < 0:
			b = i
		case line == "text":
			text = i
		}
	}
	if a < 0 || b != a+1 {
		t.Fatalf("items apart: %q", plain)
	}
	if text != b+2 || plain[b+1] != "" {
		t.Fatalf("no blank row before the text: %q", plain)
	}
}

// The blocks that did not change are not rendered again, and a new width
// renders all of them.
func TestPreviewUsesTheCache(t *testing.T) {
	var calls atomic.Int64
	was := renderBlock
	renderBlock = func(r *glamour.TermRenderer, text string) (string, error) {
		calls.Add(1)
		return was(r, text)
	}
	defer func() { renderBlock = was }()

	source := planSource(t)
	blocks := int64(len(mdBlocks(source)))
	cache := newBlockCache(maxCachedBlocks)
	renderPreview(source, 60, cache)
	if first := calls.Load(); first == 0 || first > blocks {
		t.Fatalf("%d renders for %d blocks", first, blocks)
	}
	calls.Store(0)
	renderPreview(source, 60, cache)
	if calls.Load() != 0 {
		t.Fatalf("%d renders of what was in the cache", calls.Load())
	}
	changed := strings.Replace(source, "# Plano de qualidade", "# Plano de qualidade total", 1)
	renderPreview(changed, 60, cache)
	if calls.Load() != 1 {
		t.Fatalf("%d renders for one changed block", calls.Load())
	}
	calls.Store(0)
	renderPreview(source, 80, cache)
	if calls.Load() < blocks/2 {
		t.Fatalf("%d renders for a new width", calls.Load())
	}
}

func TestPreviewOfTinyWidth(t *testing.T) {
	for _, width := range []int{-3, 0, 1, 2} {
		d := renderPreview(planSource(t), width, newBlockCache(maxCachedBlocks))
		if len(d.lines) == 0 {
			t.Fatalf("width %d: nothing", width)
		}
	}
}

func TestPreviewOfNothing(t *testing.T) {
	for _, source := range []string{"", "  \n\n"} {
		d := renderPreview(source, 40, newBlockCache(10))
		if len(d.lines) != 0 || len(d.spans) != 0 {
			t.Fatalf("%q: %+v", source, d)
		}
	}
}

// The cache forgets all when it is full, and never holds more than its limit.
func TestBlockCacheHasALimit(t *testing.T) {
	cache := newBlockCache(3)
	for _, key := range []string{"a", "b", "c", "d"} {
		cache.put(key, []string{key})
	}
	if _, ok := cache.get("a"); ok {
		t.Fatal("the first stayed")
	}
	if got, ok := cache.get("d"); !ok || got[0] != "d" {
		t.Fatal("the last was lost")
	}
}

func BenchmarkPreview(b *testing.B) {
	source := planSource(b)
	b.ReportAllocs()
	for b.Loop() {
		renderPreview(source, 80, newBlockCache(maxCachedBlocks))
	}
}

func BenchmarkPreviewCached(b *testing.B) {
	source := planSource(b)
	cache := newBlockCache(maxCachedBlocks)
	renderPreview(source, 80, cache)
	b.ReportAllocs()
	for b.Loop() {
		renderPreview(source, 80, cache)
	}
}

// A tab in a block does not make a row wider than what is measured of it.
func TestPreviewHasNoTabs(t *testing.T) {
	d := renderPreview("```go\nfunc a() {\n\treturn\n}\n```\n", 40, newBlockCache(10))
	for _, row := range d.lines {
		if strings.Contains(row, "\t") {
			t.Fatalf("a tab in %q", row)
		}
	}
}

// A block that the renderer panics on shows as written, and the others go on.
func TestPreviewSurvivesABlockThatPanics(t *testing.T) {
	was := renderBlock
	defer func() { renderBlock = was }()
	renderBlock = func(r *glamour.TermRenderer, text string) (string, error) {
		if strings.Contains(text, "boom") {
			panic("boom")
		}
		return was(r, text)
	}
	d := renderPreview("fine\n\nboom\n\nalso fine\n", 40, newBlockCache(10))
	var plain []string
	for _, row := range d.lines {
		plain = append(plain, strings.TrimSpace(ansi.Strip(row)))
	}
	if got := strings.Join(plain, "|"); !strings.Contains(got, "boom") || !strings.Contains(got, "also fine") {
		t.Fatalf("%q", got)
	}
}

// The cache of blocks is bounded by its size too.
func TestBlockCacheIsBoundedBySize(t *testing.T) {
	c := newBlockCache(1 << 20)
	big := []string{strings.Repeat("x", 1<<20)}
	for i := range 100 {
		c.put(strconv.Itoa(i), big)
	}
	if c.bytes > maxCachedBytes+(2<<20) {
		t.Fatalf("keeps %d bytes", c.bytes)
	}
}
