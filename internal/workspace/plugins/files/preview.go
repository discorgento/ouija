// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"charm.land/glamour/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

// maxCachedBlocks is how many rendered blocks are kept. A document of a few
// hundred blocks fits many times over; when it is full the cache is emptied,
// since a new width or a new file makes the old ones useless anyway.
const maxCachedBlocks = 4096

// span ties the lines of a block in the file to its rows in the preview.
type span struct {
	srcFrom, srcTo int // lines of the file, both in
	rowFrom, rowTo int // rows of the preview, from the first to the one after the last
}

// previewDoc is a file rendered to a width.
type previewDoc struct {
	discrete bool     // map token starts instead of interpolating between blocks
	api      bool     // of a file that describes an API, as a summary or as a tree
	warn     bool     // show a diagnostic in the same color as a reader note
	lines    []string // rows with only colors in them
	spans    []span   // where each block is, in order
	notes    []int    // rows that are warnings, drawn in amber, in order
	texts    []string // the text of each block, in the same order
	width    int
}

// blockCache keeps rendered blocks by their text and the width.
type blockCache struct {
	mu    sync.Mutex
	limit int
	bytes int // of the keys and the rows kept
	rows  map[string][]string
}

// maxCachedBytes bounds what the cache keeps by its size and not only by how many
// blocks: typing in one very long block makes a new entry on every key.
const maxCachedBytes = 32 << 20

func newBlockCache(limit int) *blockCache {
	return &blockCache{limit: limit, rows: map[string][]string{}}
}

func (c *blockCache) get(key string) ([]string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rows, ok := c.rows[key]
	return rows, ok
}

func (c *blockCache) put(key string, rows []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	size := len(key)
	for _, row := range rows {
		size += len(row)
	}
	if _, ok := c.rows[key]; !ok && (len(c.rows) >= c.limit || c.bytes+size > maxCachedBytes) {
		clear(c.rows)
		c.bytes = 0
	}
	c.rows[key] = rows
	c.bytes += size
}

// renderBlock renders the text of a block; a variable so a test can count them.
var renderBlock = func(r *glamour.TermRenderer, text string) (string, error) {
	// A tab is four spaces to Markdown, and a row with one in it is wider on the
	// screen than what is measured of it.
	return r.Render(strings.ReplaceAll(text, "\t", "    "))
}

// renderPreview renders source, cut in blocks, each rendered on its own and
// kept in cache; the ones that are not in it are rendered at the same time.
func renderPreview(source string, width int, cache *blockCache) previewDoc {
	width = max(width, 1)
	blocks := mdBlocks(source)
	rendered := make([][]string, len(blocks))
	keys := make([]string, len(blocks))
	var missing []int
	for i, b := range blocks {
		keys[i] = strconv.Itoa(width) + "\x00" + b.text
		if rows, ok := cache.get(keys[i]); ok {
			rendered[i] = rows
			continue
		}
		missing = append(missing, i)
	}
	renderMissing(blocks, rendered, missing, width)
	for _, i := range missing {
		cache.put(keys[i], rendered[i])
	}

	doc := previewDoc{width: width}
	for i, b := range blocks {
		// A blank row parts one block from the next, as the whole document renders:
		// the style puts none under a heading, and the items of a list stay
		// together, as they are one list that was cut only to be aligned.
		sameList := i > 0 && b.item && blocks[i-1].item && blocks[i-1].to+1 == b.from
		if i > 0 && !sameList && !blocks[i-1].heading {
			doc.lines = append(doc.lines, "")
		}
		from := len(doc.lines)
		doc.lines = append(doc.lines, rendered[i]...)
		doc.spans = append(doc.spans, span{b.from, b.to, from, len(doc.lines)})
		doc.texts = append(doc.texts, b.text)
	}
	return doc
}

// renderMissing renders the blocks at the indexes in missing into rendered.
func renderMissing(blocks []mdBlock, rendered [][]string, missing []int, width int) {
	if len(missing) == 0 {
		return
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(missing)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// A renderer is not for two goroutines at once: each has its own.
			r, err := glamour.NewTermRenderer(glamour.WithStylesFromJSONBytes(theme.MarkdownDocument()), glamour.WithWordWrap(width))
			for i := range jobs {
				if source, ok := mermaidSource(blocks[i].text); ok {
					if rows, drawn := renderDiagram(source, width); drawn == nil {
						rendered[i] = rows
						continue
					}
				}
				rendered[i] = renderedRows(r, err, blocks[i].text)
			}
		}()
	}
	for _, i := range missing {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

// renderedRows is the rows of a block: what the renderer made of it, with the
// blank rows it puts around it left out and only colors in them. When it cannot
// render, the block shows as it was written.
func renderedRows(r *glamour.TermRenderer, err error, text string) (rows []string) {
	defer func() {
		if recover() != nil { // a block the renderer cannot take shows as written, and the rest goes on
			rows = cleanRows(strings.Clone(text))
		}
	}()
	if err == nil {
		var out string
		if out, err = renderBlock(r, text); err == nil {
			return trimBlank(cleanRows(out))
		}
	}
	// The rows are kept in the cache, and the text may be a part of the whole file.
	return cleanRows(strings.Clone(text))
}

// cleanRows is text cut in rows, each with only text and colors, and without
// the hidden characters.
func cleanRows(text string) []string {
	rows := strings.Split(text, "\n")
	for i, row := range rows {
		rows[i] = dropHidden(onlySGR(row))
	}
	return rows
}

// dropHidden takes out of a row what termsafe.Clean takes out of a file, and
// makes a tab a space. The renderer turns an entity such as &#x202e; into its
// character, after the file was cleaned. The row holds no sequence but colors,
// which stay where they are.
func dropHidden(row string) string {
	if strings.IndexFunc(row, func(r rune) bool { return r == '\t' || r >= utf8.RuneSelf }) < 0 {
		return row
	}
	row = strings.ReplaceAll(row, "\t", " ")
	// Whether a joiner stays is told by the characters beside it, and a color may
	// part it from them, so the text is cleaned whole, without the colors.
	text := ansi.Strip(row)
	clean := termsafe.Clean(text)
	if clean == text {
		return row
	}
	var out strings.Builder
	for i := 0; i < len(row); {
		if row[i] == 0x1b {
			n := sgrLen(row[i:])
			out.WriteString(row[i : i+n])
			i += n
			continue
		}
		_, n := utf8.DecodeRuneInString(row[i:])
		// What Clean keeps comes in the same order: the rest was dropped.
		if strings.HasPrefix(clean, row[i:i+n]) {
			out.WriteString(row[i : i+n])
			clean = clean[n:]
		}
		i += n
	}
	return out.String()
}

// trimBlank leaves out the rows with nothing in them at both ends.
func trimBlank(rows []string) []string {
	blank := func(row string) bool { return strings.TrimSpace(ansi.Strip(row)) == "" }
	for len(rows) > 0 && blank(rows[0]) {
		rows = rows[1:]
	}
	for len(rows) > 0 && blank(rows[len(rows)-1]) {
		rows = rows[:len(rows)-1]
	}
	return rows
}

// onlySGR leaves in s the text, the tab and the sequences that set colors and
// style. A file is outside text: what the renderer lets through of it must not
// move the cursor, set the title or open a link on the terminal.
//
// The rows of nearly every preview go through here, and nearly all of them stays,
// so what stays is copied in runs, and s itself is the answer when nothing goes.
func onlySGR(s string) string {
	var (
		out  strings.Builder
		from int // where the run that stays began
	)
	for i := 0; i < len(s); {
		for i < len(s) && s[i] >= 0x20 && s[i] < 0x7f {
			i++
		}
		if i == len(s) {
			break
		}
		n, stays := 1, true
		switch c := s[i]; {
		case c == 0x1b:
			if n = sgrLen(s[i:]); n == 0 {
				n, stays = escapeLen(s[i:]), false
			}
		case c < 0x20 && c != '\t', c == 0x7f:
			stays = false
		case c >= utf8.RuneSelf:
			var r rune
			r, n = utf8.DecodeRuneInString(s[i:])
			// U+0080 to U+009F are controls too, and some terminals also take their
			// bytes alone, which are not valid text, as controls.
			stays = r > 0x9f && (r != utf8.RuneError || n > 1)
		}
		if !stays {
			if out.Cap() == 0 {
				out.Grow(len(s))
			}
			out.WriteString(s[from:i])
			from = i + n
		}
		i += n
	}
	if from == 0 {
		return s
	}
	out.WriteString(s[from:])
	return out.String()
}

// escapeLen is the length of the sequence that s, which starts with ESC, starts
// with, also when it is cut short.
//
// It is not the decoder of the ansi package because that one ends a title or a
// link at the byte 0x9c, which is also a part of letters such as Ü and 本: the
// rest of an address with one of them would show as text.
func escapeLen(s string) int {
	i := 1
	skip := func(from, to byte) {
		for i < len(s) && s[i] >= from && s[i] <= to {
			i++
		}
	}
	first := byte('@')
	switch {
	case len(s) > 1 && strings.IndexByte("]PX^_", s[1]) >= 0:
		return stringLen(s)
	case len(s) > 1 && s[1] == '[':
		i++
		skip('0', '?')
	default:
		first = '0'
	}
	skip(' ', '/')
	if i < len(s) && s[i] >= first && s[i] <= '~' {
		i++
	}
	return i
}

// stringLen is escapeLen for a title, a link and the others that carry text up
// to a terminator. One that never ends takes all of s.
func stringLen(s string) int {
	for i, r := range s {
		switch r {
		case 0x07: // ends only the kind that titles and links are
			if s[1] == ']' {
				return i + 1
			}
		case 0x18, 0x1a: // cancel the sequence
			return i
		case 0x1b:
			if i == 0 {
				continue
			}
			if strings.HasPrefix(s[i:], "\x1b\\") {
				return i + 2
			}
			return i
		case 0x9c:
			return i + utf8.RuneLen(r)
		}
	}
	return len(s)
}

// sgrLen is the length of the color or style sequence that s starts with, or 0.
func sgrLen(s string) int {
	if !strings.HasPrefix(s, "\x1b[") {
		return 0
	}
	for i := len("\x1b["); i < len(s); i++ {
		switch c := s[i]; {
		case c == 'm':
			return i + 1
		case c < '0' || c > ';': // the digits, ':' and ';' are in a row
			return 0
		}
	}
	return 0
}
