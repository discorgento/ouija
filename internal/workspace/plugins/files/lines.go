// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
	"slices"
	"strings"
)

// What editors do with whole lines: comment, move and copy them.

// selectedLines are the first and last lines the selection is on.
func (b *buffer) selectedLines() (from, to int) {
	a, z, ok := b.span()
	if !ok {
		return b.cur.line, b.cur.line
	}
	if z.col == 0 && z.line > a.line {
		z.line--
	}
	return a.line, z.line
}

// change keeps what there is to undo and has lines be what the text is.
func (b *buffer) change(lines [][]rune, cur, anchor pos) {
	was := b.keep()
	b.redos, b.typing, b.lines = nil, false, lines
	b.cur, b.anchor = b.clamp(cur), b.clamp(anchor)
	b.remember(was)
}

// moveLines takes the lines selected one up or down.
func (b *buffer) moveLines(by int) {
	from, to := b.selectedLines()
	if from+by < 0 || to+by >= len(b.lines) {
		return
	}
	lines := slices.Clone(b.lines)
	moved := slices.Clone(lines[from : to+1])
	lines = slices.Delete(lines, from, to+1)
	lines = slices.Insert(lines, from+by, moved...)
	cur, anchor := b.cur, b.anchor
	cur.line += by
	anchor.line += by
	b.change(lines, cur, anchor)
}

// copyLines puts a copy of the lines selected under them, with the cursor on it.
func (b *buffer) copyLines() {
	from, to := b.selectedLines()
	lines := slices.Insert(slices.Clone(b.lines), to+1, slices.Clone(b.lines[from:to+1])...)
	cur, anchor, n := b.cur, b.anchor, to-from+1
	cur.line += n
	anchor.line += n
	b.change(lines, cur, anchor)
}

// comments are the marks that start and end a comment in the file at path, or
// none where ouija does not know them.
func comments(path string) (open, end string) {
	name := strings.ToLower(filepath.Base(path))
	switch filepath.Ext(name) {
	case ".go", ".js", ".jsx", ".ts", ".tsx", ".c", ".h", ".cpp", ".cc", ".java", ".rs", ".php", ".swift", ".kt", ".scss", ".less", ".proto", ".zig", ".dart":
		return "//", ""
	case ".py", ".rb", ".sh", ".bash", ".zsh", ".yaml", ".yml", ".toml", ".conf", ".tf", ".pl", ".r":
		return "#", ""
	case ".sql", ".lua", ".hs":
		return "--", ""
	case ".css":
		return "/*", "*/"
	case ".html", ".xml", ".md", ".svg", ".vue", ".svelte":
		return "<!--", "-->"
	}
	switch name {
	case "makefile", "dockerfile", ".gitignore", ".env":
		return "#", ""
	}
	return "", ""
}

// toggleComment comments the lines selected, or takes their comments out if all
// of them have one.
func (b *buffer) toggleComment(open, end string) {
	from, to := b.selectedLines()
	all, at := true, -1
	for _, line := range b.lines[from : to+1] {
		s := strings.TrimLeft(string(line), " \t")
		if s == "" {
			continue
		}
		all = all && strings.HasPrefix(s, open) && strings.HasSuffix(s, end)
		if n := len(indent(line)); at < 0 || n < at {
			at = n
		}
	}
	if at < 0 {
		return
	}
	lines, cur, anchor := slices.Clone(b.lines), b.cur, b.anchor
	for i := from; i <= to; i++ {
		s := string(lines[i])
		blank := indent(lines[i])
		if strings.TrimSpace(s) == "" {
			continue
		}
		var next string
		if all {
			rest := strings.TrimPrefix(strings.TrimPrefix(s[len(blank):], open), " ")
			if end != "" {
				rest = strings.TrimSuffix(strings.TrimSuffix(strings.TrimRight(rest, " \t"), end), " ")
			}
			next = blank + rest
		} else {
			next = s[:at] + open + " " + s[at:]
			if end != "" {
				next += " " + end
			}
		}
		by := len([]rune(next)) - len(lines[i])
		if end != "" { // only what was put before moves the cursor
			if by = len(open) + 1; all {
				by = -by
			}
		}
		if cur.line == i && cur.col >= at {
			cur.col += by
		}
		if anchor.line == i && anchor.col >= at {
			anchor.col += by
		}
		lines[i] = []rune(next)
	}
	b.change(lines, cur, anchor)
}

// replaceAll puts with in every match of n runes, all undone at once.
func (b *buffer) replaceAll(all []match, n int, with string) {
	if len(all) == 0 {
		return
	}
	lines := slices.Clone(b.lines)
	// From the last, so that the places of those before stay.
	for i := len(all) - 1; i >= 0; i-- {
		m := all[i]
		line := lines[m.line]
		lines[m.line] = slices.Concat(line[:m.col], []rune(with), line[m.col+n:])
	}
	b.change(lines, b.cur, b.cur)
}
