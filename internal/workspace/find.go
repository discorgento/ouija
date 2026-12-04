// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
)

// Finding text in what a terminal has printed: a box with a field lists the lines
// of its history and screen that have what is typed, the newest first, and
// choosing one scrolls the terminal to it.

// historyPane is a pane that can be searched.
type historyPane interface {
	// History is all the text of the pane, a line each, and the place of the
	// first among all the lines ever written. It is not ok on a screen that
	// has no history, as a full-screen program's.
	History() (lines []string, first int, ok bool)
	// Reveal scrolls to the line at a place, in the middle of the screen.
	Reveal(place int)
}

// History is the text of the history and of the live screen, without styles or
// the blanks at the end of a line.
func (p *Pane) History() (lines []string, first int, ok bool) {
	if p.emu.IsAltScreen() {
		return nil, 0, false
	}
	p.historyMu.Lock() // the history does not lose its oldest lines meanwhile
	defer p.historyMu.Unlock()
	n, width := p.emu.ScrollbackLen(), p.emu.Width()
	lines = make([]string, 0, n+p.emu.Height())
	for y := range n {
		lines = append(lines, p.historyLine(y, width))
	}
	for _, row := range p.Screen() {
		lines = append(lines, strings.TrimRight(row, " "))
	}
	return lines, int(p.dropped), true
}

// historyLine is the text of the line y of the history.
func (p *Pane) historyLine(y, width int) string {
	var b strings.Builder
	for x := 0; x < width; {
		step := 1
		if c := p.emu.ScrollbackCellAt(x, y); c != nil && c.Width > 0 && c.Content != "" {
			b.WriteString(c.Content)
			step = c.Width
		} else if c != nil {
			b.WriteByte(' ')
		} else { // past the end of a line that was cut short
			break
		}
		x += step
	}
	return strings.TrimRight(b.String(), " ")
}

// Reveal scrolls the screen to show the line at place in the middle, as far as
// the history goes. A line already on the live screen shows it.
func (p *Pane) Reveal(place int) {
	n, dropped := p.history()
	i := place - int(dropped) // its place in the history, or past it
	if i >= n {
		p.scrollTo(0)
		return
	}
	p.scrollTo(n - i + p.emu.Height()/2)
}

// askFind opens the box that finds text in the output of the terminal in focus.
func (w *workspace) askFind() tea.Cmd {
	t := w.focused()
	var hp historyPane
	if t != nil {
		hp, _ = t.pane.(historyPane)
	}
	if hp == nil {
		w.note = "Nothing to search here."
		return nil
	}
	lines, first, ok := hp.History()
	if !ok {
		w.note = "This program keeps its own history: search in it."
		return nil
	}
	var all []choice
	for i := len(lines) - 1; i >= 0; i-- { // the newest first
		text := termsafe.Clean(strings.TrimSpace(lines[i]))
		if text == "" {
			continue
		}
		place := first + i
		all = append(all, choice{
			name: text, hay: strings.ToLower(text), plain: true,
			do: func() { hp.Reveal(place) },
		})
	}
	if len(all) == 0 {
		w.note = "Nothing to search yet."
		return nil
	}
	cmd := w.choose("Find in the output", "Show", "No line has it.", all)
	w.dialog.input.Placeholder = "type to search"
	w.dialog.pick.hint = "↑ ↓ choose · enter show · esc cancel"
	return cmd
}

// around is text cut to start a little before where query is in it, so that what
// was found shows in a narrow box. query is in lower case.
func around(text, query string) string {
	const before = 12
	lower := strings.ToLower(text)
	at := strings.Index(lower, query)
	if query == "" || at <= 0 || utf8.RuneCountInString(lower) != utf8.RuneCountInString(text) {
		return text
	}
	start := utf8.RuneCountInString(lower[:at]) - before
	if start <= 0 {
		return text
	}
	return "…" + string([]rune(text)[start:])
}
