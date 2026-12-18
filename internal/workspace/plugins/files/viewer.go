// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"bytes"
	"io"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// viewer is a file being read.
type viewer struct {
	path  string   // empty is none
	lines []string // safe to print and highlighted
	note  string   // why it shows none, or not all
	mark  int      // the line asked for, or 0
	at    int      // the first row in sight
	goTo  int      // a line to bring in sight, or 0
	above int      // the rows to leave over it, or -1 for a third
	raw   []string // the lines with their tabs, to be copied
	pick  selection

	wrapped []codeRow // the lines as they fit in
	cellsAt []int     // where each of those starts in its line, once asked
	width   int       // that many columns
	place   bool      // the line asked for is still to be brought in sight
	dyed    bool      // its colors were asked for
}

// codeRow is a row of the file on screen: a line, or the rest of one too long.
type codeRow struct {
	line  int
	first bool // it starts the line
	text  string
}

// coloredMsg brings the colors of a file: those of text, which takes a while for
// a big one, so it is shown plain meanwhile.
type coloredMsg struct {
	path, text string
	lines      []string
}

// Settle asks for the colors of the file shown, once.
func (p *Card) Settle() tea.Cmd {
	p.followDisk()
	p.refresh()
	return tea.Batch(p.later(), p.settle(), p.previewAsk())
}

// settle asks for the colors.
func (p *Card) settle() tea.Cmd {
	if e := p.plugin.showing; e != nil && e.Gone() {
		p.leave()
		p.said = e.Title + " closed."
	}
	if p.editing {
		return p.dye()
	}
	if p.path == "" || p.dyed || len(p.lines) == 0 {
		return nil
	}
	p.dyed = true
	path, text := p.path, strings.Join(p.lines, "\n")
	if had, ok := p.colors[path]; ok && had.text == text {
		p.lines, p.width = had.lines, 0
		return nil
	}
	if len(text) > maxColored {
		return nil
	}
	return plugins.Reply(p, func() tea.Msg { return coloredMsg{path, text, ui.Colorize(path, text)} })
}

// show reads the file at path, to be shown at a line.
func (v *viewer) show(path string, mark int) {
	if path == v.path && mark == v.mark {
		return
	}
	*v = viewer{path: path, mark: mark, place: mark > 0}
	if path != "" {
		v.raw, v.note = readLines(path)
		for _, line := range v.raw {
			v.lines = append(v.lines, strings.ReplaceAll(line, "\t", strings.Repeat(" ", tabWidth)))
		}
	}
}

// wrap breaks the lines to fit in width columns.
func (v *viewer) wrap(width int) {
	if v.width == width {
		return
	}
	v.width, v.wrapped, v.cellsAt = width, v.wrapped[:0], nil
	for i, text := range v.lines {
		if ansi.StringWidth(text) > width {
			text = lipgloss.Wrap(text, width, "")
		}
		for n, part := range strings.Split(text, "\n") {
			v.wrapped = append(v.wrapped, codeRow{i + 1, n == 0, part})
		}
	}
}

const (
	emptyFileNote = "An empty file."
	truncatedNote = "Only the first 1 MB is shown."
)

// readLines is the start of a text file as lines to print, and why there are
// none or not all.
func readLines(path string) (lines []string, note string) {
	// Only a regular file is opened: reading a pipe would wait for ever.
	info, err := os.Stat(path)
	if err != nil {
		return nil, "It cannot be read."
	}
	if !info.Mode().IsRegular() {
		return nil, "Not a regular file."
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "It cannot be read."
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxRead+1))
	if err != nil {
		return nil, "It cannot be read."
	}
	if bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 {
		return nil, "A binary file: nothing to show."
	}
	if len(data) > maxRead {
		data, note = data[:maxRead], truncatedNote
	}
	if len(data) == 0 {
		return nil, emptyFileNote
	}
	text := strings.ToValidUTF8(string(data), "�")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSuffix(termsafe.Clean(text), "\n")
	return strings.Split(text, "\n"), note
}

// guided draws a line down each level of the indentation of a row of code.
func guided(text string) string {
	plain := ansi.Strip(text)
	indent := len(plain) - len(strings.TrimLeft(plain, " "))
	if indent < 4 {
		return text
	}
	guides := strings.Repeat("│   ", indent/4) + strings.Repeat(" ", indent%4)
	return ui.Paint(ui.Border).Render(guides) + ansi.TruncateLeft(text, indent, "")
}

func (p *Card) colorize(msg coloredMsg) {
	if msg.lines == nil {
		return
	}
	if p.colors == nil {
		p.colors = map[string]coloredMsg{}
	}
	p.colors[msg.path] = msg
	if p.path == msg.path && !p.editing && strings.Join(p.lines, "\n") == msg.text {
		p.lines, p.width = msg.lines, 0 // to be wrapped again, where it was
	}
}
