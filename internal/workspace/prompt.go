// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"regexp"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// maxPromptLines bounds how far up from the cursor a message is read.
const maxPromptLines = 6

var (
	// promptSign starts the line an agent's message box begins with.
	promptSign = regexp.MustCompile(`^[❯›>](\s+|$)`)
	// aside is what stands far to the right of a message's line.
	aside = regexp.MustCompile(`\s{4,}.*$`)
)

// promptPane is a pane that can tell what is written where its cursor is.
type promptPane interface {
	Prompt() string
}

// linePane is a pane that can tell what is on the line of its cursor.
type linePane interface {
	Line() string
}

// Line is the line the cursor is on, as the shell would run it. A long one
// starts on the rows above, each filled to the edge, or to one short of it where
// a space ends the row, and goes on in the rows below the same way.
//
// What follows the cursor is read only in a search of the history, which leaves
// the cursor on what it found and runs the whole line: bash says
// "(reverse-i-search)" on it, zsh "bck-i-search:" below it. Anywhere else what
// follows may be what the shell suggests, drawn in any style, and a flag it
// suggests must not be taken for one given: the line ends at the cursor, and a
// word the cursor cuts in two is left out, not run half. The right side of a
// shell's prompt, far to the right, is never part of it.
func (p *Pane) Line() string {
	screen, at, width := p.Screen(), p.emu.CursorPosition(), p.emu.Width()
	if p.Exited() || at.Y < 0 || at.Y >= len(screen) {
		return ""
	}
	x, top := max(at.X, 0), at.Y
	line := ansi.Truncate(screen[at.Y], x, "")
	for ; top > 0; top-- {
		above, ok := goesOn(screen[top-1], width)
		if !ok {
			break
		}
		line = above + line
	}
	rest, below := rowsFrom(screen, x, at.Y, width)
	switch {
	case searchShown(screen[top:min(below+2, len(screen))]):
		line += strings.TrimRight(aside.ReplaceAllString(rest, ""), " ")
	case !strings.HasPrefix(rest, " ") && rest != "" && !strings.HasSuffix(line, " "):
		line = line[:strings.LastIndexByte(line, ' ')+1] // the cursor cuts a word
	}
	return line
}

// searchSign is what a shell shows in a search of the history: bash's
// "(reverse-i-search)`x':" and "(i-search)", zsh's "bck-i-search: x_".
var searchSign = regexp.MustCompile(`i-search(\)|:)`)

// searchShown reports whether rows, the line and the row after it, show a search
// of the history.
func searchShown(rows []string) bool {
	return slices.ContainsFunc(rows, searchSign.MatchString)
}

// goesOn is a row of the screen as part of a line that goes on in the next one,
// and whether it is: it is filled to the edge, or to one short of it where a
// space ends it. The screen pads its rows with spaces: they do not fill one.
func goesOn(row string, width int) (string, bool) {
	row = strings.TrimRight(row, " ")
	switch n := ansi.StringWidth(row); {
	case n >= width:
		return row, true
	case n == width-1:
		return row + " ", true
	}
	return row, false
}

// rowsFrom is what is written from the cell x, y to the end of the line it is
// in, over the rows below while each goes on in the next (see goesOn), and the
// last row of it.
func rowsFrom(screen []string, x, y, width int) (string, int) {
	var s strings.Builder
	for ; y < len(screen); y, x = y+1, 0 {
		row, more := goesOn(screen[y], width)
		s.WriteString(ansi.Cut(row, x, width))
		if !more {
			break
		}
	}
	return s.String(), min(y, len(screen)-1)
}

// Prompt is the message being written on the screen, up to the cursor, or "" for
// a program that hides its cursor.
func (p *Pane) Prompt() string {
	if p.emu.CursorHidden() || p.Exited() {
		return ""
	}
	at := p.emu.CursorPosition()
	return promptAt(p.Screen(), at.X, at.Y)
}

// promptAt reads the message that ends at the cell x, y of a screen: that line up
// to there, and those above it that are in the same box, which ends at an empty
// line, at a rule or at the sign it starts with. It reads what an agent shows,
// so it is the same however the text got there, on every system.
func promptAt(screen []string, x, y int) string {
	if y < 0 || y >= len(screen) {
		return ""
	}
	var lines []string
	for i := y; i >= 0 && y-i < maxPromptLines; i-- {
		s := screen[i]
		if i == y {
			s = ansi.Truncate(s, max(x, 0), "")
		}
		// The sides of a box are not part of the message.
		s = strings.Trim(s, " │┃▌▎|")
		first := promptSign.MatchString(s)
		s = aside.ReplaceAllString(promptSign.ReplaceAllString(s, ""), "")
		if i < y && strings.Trim(s, "─━╌╭╮╰╯┌┐└┘╹▀▄ ") == "" && !first {
			break
		}
		lines = append([]string{s}, lines...)
		if first {
			break
		}
	}
	return strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
}
