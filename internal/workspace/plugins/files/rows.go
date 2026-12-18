// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"image/color"
	"strings"
	"unicode"
	"unicode/utf8"
)

// rowWriter builds the rows of a data preview: colors, indentation and the
// break of a long token by width. The readers of each format drive it.
type rowWriter struct {
	doc           previewDoc
	row           strings.Builder
	cells, indent int
}

// sgrColor encodes a foreground color as a true-color SGR sequence.
func sgrColor(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r>>8, g>>8, b>>8)
}

// flush appends the current row and resets its cell count.
func (w *rowWriter) flush() {
	w.doc.lines = append(w.doc.lines, w.row.String())
	w.row.Reset()
	w.cells = 0
}

// write wraps styled text to the available width using terminal cells.
func (w *rowWriter) write(s, ink string) {
	for len(s) > 0 {
		if w.cells == 0 {
			// Leave room for the color reset and a trailing comma.
			w.row.Grow(w.indent + min(len(s), w.doc.width) + len(ink) + len("\x1b[0m,"))
			w.row.WriteString(strings.Repeat(" ", w.indent))
			w.cells = w.indent
		}
		end := 0
		for end < len(s) {
			// An invalid byte is one rune of one byte, which RuneLen does not say.
			r, size := utf8.DecodeRuneInString(s[end:])
			cells := runeCells(r)
			if w.cells+cells > w.doc.width && w.cells > w.indent {
				break
			}
			w.cells += cells
			end += size
		}
		if end > 0 {
			w.row.WriteString(ink)
			w.row.WriteString(s[:end])
			if ink != "" {
				w.row.WriteString("\x1b[0m")
			}
			s = s[end:]
		}
		if len(s) > 0 {
			w.flush()
		}
	}
}

// runeCells estimates the number of terminal cells occupied by a rune.
func runeCells(r rune) int {
	switch {
	case r < 128:
		return 1
	case unicode.Is(unicode.Mn, r), unicode.Is(unicode.Me, r), r == 0x200d:
		return 0
	case r >= 0x1100 && r <= 0x115f, r >= 0x2e80 && r <= 0xa4cf, r >= 0xac00 && r <= 0xd7a3,
		r >= 0xf900 && r <= 0xfaff, r >= 0xfe10 && r <= 0xfe6f, r >= 0xff01 && r <= 0xff60,
		r >= 0xffe0 && r <= 0xffe6, r >= 0x1f300 && r <= 0x1faff, r >= 0x20000 && r <= 0x3fffd:
		return 2
	}
	return 1
}
