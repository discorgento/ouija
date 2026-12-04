// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"regexp"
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

// Line is the line the cursor is on, up to the cursor: what follows it, such as
// a suggestion or the right side of a shell's prompt, was not entered. A long
// one starts on the rows above, each filled to the edge, or to one short of it
// where a space ends the row.
func (p *Pane) Line() string {
	screen, at, width := p.Screen(), p.emu.CursorPosition(), p.emu.Width()
	if p.Exited() || at.Y < 0 || at.Y >= len(screen) {
		return ""
	}
	line := ansi.Truncate(screen[at.Y], max(at.X, 0), "")
	for y := at.Y - 1; y >= 0; y-- {
		// The screen pads its rows with spaces: they do not fill one.
		above := strings.TrimRight(screen[y], " ")
		switch n := ansi.StringWidth(above); {
		case n >= width:
			line = above + line
		case n == width-1:
			line = above + " " + line
		default:
			return line
		}
	}
	return line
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
