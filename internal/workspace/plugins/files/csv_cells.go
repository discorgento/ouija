// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"unicode"
	"unicode/utf8"
)

// The width of the text of a table. runeCells is enough to break a row, where
// being off by one cell only moves the break, but a column goes out of line with
// the ones under it. What is here corrects it for the emoji; runeCells stays as
// it is, since the other previews break their rows by it.

// csvCells is the terminal cells s takes. A line break and a tab take one, the
// symbol they are drawn as.
func csvCells(s string) int {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			cells := i
			for s = s[i:]; len(s) > 0; {
				size, n := csvGlyph(s)
				cells += n
				s = s[size:]
			}
			return cells
		}
	}
	return len(s)
}

// csvGlyph is the bytes and the cells of the first character of s as a terminal
// draws it, with what joins it: marks, an emoji selector, a skin tone, the
// second letter of a flag and the emoji after a joiner.
func csvGlyph(s string) (size, cells int) {
	if s[0] < utf8.RuneSelf && (len(s) == 1 || s[1] < utf8.RuneSelf) {
		return 1, 1
	}
	first, size := utf8.DecodeRuneInString(s)
	cells = csvRuneCells(first)
	flag := csvFlag(first)
	for size < len(s) && s[size] >= utf8.RuneSelf {
		next, n := utf8.DecodeRuneInString(s[size:])
		switch {
		case flag && csvFlag(next):
			flag = false
		case next == 0xfe0f:
			// Only the selector of the first character makes it an emoji.
			if size == utf8.RuneLen(first) {
				cells = 2
			}
		case csvEmoji(first) && next >= 0x1f3fb && next <= 0x1f3ff:
		case next == 0x200d:
			after, more := utf8.DecodeRuneInString(s[size+n:])
			if csvEmoji(first) && csvEmoji(after) {
				n += more
			}
		case csvRuneCells(next) == 0:
		default:
			return size, cells
		}
		size += n
	}
	return size, cells
}

// csvFlag reports whether r is a letter of a flag, which two make.
func csvFlag(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

// csvEmoji reports whether r is in the blocks that hold the emoji.
func csvEmoji(r rune) bool { return r >= 0x2190 && r <= 0x2bff || r >= 0x1f000 && r <= 0x1faff }

// csvRuneCells is the cells of one rune on its own.
func csvRuneCells(r rune) int {
	switch {
	case unicode.Is(csvWide, r):
		return 2
	case unicode.Is(csvNarrow, r):
		return 1
	}
	return runeCells(r)
}

// csvWrap appends s to rows cut at width cells, after a space or a line break of
// the file when the row has one, and leaves out the space it is cut at.
func csvWrap(rows []string, s string, width int) []string {
	if len(s) <= width || csvCells(s) <= width {
		return append(rows, s)
	}
	start, cells, cut := 0, 0, 0
	text := false // the row has more than spaces, so that a cut leaves something on it
	for i := 0; i < len(s); {
		size, n := 1, 1
		if s[i] >= utf8.RuneSelf || i+1 < len(s) && s[i+1] >= utf8.RuneSelf {
			size, n = csvGlyph(s[i:])
		}
		if cells+n > width && i > start {
			end := i
			switch {
			case s[i] == ' ':
				i++
			case cut > start:
				i, end = cut, cut
				if s[cut-1] == ' ' {
					end--
				}
			}
			rows = append(rows, s[start:end])
			start, cells, text = i, 0, false
			continue
		}
		text = text || s[i] != ' '
		if s[i] == '\n' || s[i] == ' ' && text {
			cut = i + 1
		}
		cells += n
		i += size
	}
	if start < len(s) {
		rows = append(rows, s[start:])
	}
	return rows
}

// csvWide and csvNarrow are the runes of the symbol and emoji blocks that take
// two cells and one, where runeCells says the other. They follow the East Asian
// Width of Unicode, which the terminal emulators use.
var csvWide = &unicode.RangeTable{
	R16: []unicode.Range16{
		{0x231a, 0x231b, 1}, {0x2329, 0x232a, 1}, {0x23e9, 0x23ec, 1}, {0x23f0, 0x23f0, 1},
		{0x23f3, 0x23f3, 1}, {0x25fd, 0x25fe, 1}, {0x2614, 0x2615, 1}, {0x2630, 0x2637, 1},
		{0x2648, 0x2653, 1}, {0x267f, 0x267f, 1}, {0x268a, 0x268f, 1}, {0x2693, 0x2693, 1},
		{0x26a1, 0x26a1, 1}, {0x26aa, 0x26ab, 1}, {0x26bd, 0x26be, 1}, {0x26c4, 0x26c5, 1},
		{0x26ce, 0x26ce, 1}, {0x26d4, 0x26d4, 1}, {0x26ea, 0x26ea, 1}, {0x26f2, 0x26f3, 1},
		{0x26f5, 0x26f5, 1}, {0x26fa, 0x26fa, 1}, {0x26fd, 0x26fd, 1}, {0x2705, 0x2705, 1},
		{0x270a, 0x270b, 1}, {0x2728, 0x2728, 1}, {0x274c, 0x274c, 1}, {0x274e, 0x274e, 1},
		{0x2753, 0x2755, 1}, {0x2757, 0x2757, 1}, {0x2795, 0x2797, 1}, {0x27b0, 0x27b0, 1},
		{0x27bf, 0x27bf, 1}, {0x2b1b, 0x2b1c, 1}, {0x2b50, 0x2b50, 1}, {0x2b55, 0x2b55, 1},
	},
	R32: []unicode.Range32{
		{0x1f004, 0x1f004, 1}, {0x1f0cf, 0x1f0cf, 1}, {0x1f18e, 0x1f18e, 1}, {0x1f191, 0x1f19a, 1},
		{0x1f1e6, 0x1f202, 1}, {0x1f210, 0x1f23b, 1}, {0x1f240, 0x1f248, 1}, {0x1f250, 0x1f251, 1},
		{0x1f260, 0x1f265, 1},
	},
}

var csvNarrow = &unicode.RangeTable{
	R32: []unicode.Range32{
		{0x1f321, 0x1f32c, 1}, {0x1f336, 0x1f336, 1}, {0x1f37d, 0x1f37d, 1}, {0x1f394, 0x1f39f, 1},
		{0x1f3cb, 0x1f3ce, 1}, {0x1f3d4, 0x1f3df, 1}, {0x1f3f1, 0x1f3f3, 1}, {0x1f3f5, 0x1f3f7, 1},
		{0x1f43f, 0x1f43f, 1}, {0x1f441, 0x1f441, 1}, {0x1f4fd, 0x1f4fe, 1}, {0x1f53e, 0x1f54a, 1},
		{0x1f54f, 0x1f54f, 1}, {0x1f568, 0x1f579, 1}, {0x1f57b, 0x1f594, 1}, {0x1f597, 0x1f5a3, 1},
		{0x1f5a5, 0x1f5fa, 1}, {0x1f650, 0x1f67f, 1}, {0x1f6c6, 0x1f6cb, 1}, {0x1f6cd, 0x1f6cf, 1},
		{0x1f6d3, 0x1f6d4, 1}, {0x1f6e0, 0x1f6ea, 1}, {0x1f6f0, 0x1f6f3, 1}, {0x1f700, 0x1f7d9, 1},
		{0x1f800, 0x1f80b, 1}, {0x1f810, 0x1f847, 1}, {0x1f850, 0x1f859, 1}, {0x1f860, 0x1f887, 1},
		{0x1f890, 0x1f8ad, 1}, {0x1f8b0, 0x1f8bb, 1}, {0x1f8c0, 0x1f8c1, 1}, {0x1f8d0, 0x1f8d8, 1},
		{0x1f900, 0x1f90b, 1}, {0x1f93b, 0x1f93b, 1}, {0x1f946, 0x1f946, 1}, {0x1fa00, 0x1fa57, 1},
		{0x1fa60, 0x1fa6d, 1},
	},
}
