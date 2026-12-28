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

// cleanRows is text cut in rows, each with only text and colors.
func cleanRows(text string) []string {
	rows := strings.Split(text, "\n")
	for i, row := range rows {
		rows[i] = onlySGR(row)
	}
	return rows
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
// The decoder, which takes one character at a time, reads only what may go and
// what is not valid text.
func onlySGR(s string) string {
	var (
		out  strings.Builder
		from int // where the run that stays began
		// In valid text no letter past ASCII starts a sequence. In other text a byte
		// may, as 0x9d does, and only the decoder says where that sequence ends.
		valid = utf8.ValidString(s)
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
				_, _, n, _ = ansi.DecodeSequence(s[i:], ansi.NormalState, nil)
				stays = false
				// A title ends at 0x9c, also inside a letter, as in 朝: what is left
				// of the letter is not valid text.
				valid = valid && (i+n == len(s) || utf8.RuneStart(s[i+n]))
			}
		case c < 0x20 && c != '\t', c == 0x7f:
			stays = false
		case c >= utf8.RuneSelf && !valid:
			_, _, n, _ = ansi.DecodeSequence(s[i:], ansi.NormalState, nil)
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
