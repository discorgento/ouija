// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"context"
	"fmt"
	"image/color"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/engine"
	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The card also searches the text of the files: the list is then of the lines
// found, under the file of each, and the file shows at the one marked.

const (
	contentPause = 200 * time.Millisecond // without typing, before searching
	contentBatch = 50 * time.Millisecond  // of results, drawn at once
	contentFor   = 30 * time.Second       // a search at most
	minTerm      = 2                      // runes searched for
)

// contentLimits bounds a search; the size is that of the file shown, so a line
// found can always be shown. A variable so a test can lower them.
var contentLimits = engine.TextLimits{Lines: 500, PerFile: 50, Files: maxIndexed, Size: maxRead, Snippet: 200}

// searchText is the search; a variable so a test can make it fail.
var searchText = engine.SearchText

// contentSearch is the card while it searches the text of the files.
type contentSearch struct {
	term   string
	gen    int // of the search wanted now: what is of another is dropped
	cancel context.CancelFunc
	done   bool // the search of term has ended

	files        []engine.TextFile
	lines, count int // lines found, and times in them
	report       engine.TextReport
	failed       bool

	name, marked string // what the search by name had, to go back to it

	closed map[string]bool // the files whose lines are folded away, by path
}

// textHit is a row of the list that is a line found.
type textHit struct {
	text     string
	col, len int // of what was searched for, in runes
	digits   int // of the longest line number of its file
}

// textHead is the row of a file, over its lines, which fold into it.
type textHead struct {
	path  string // from the project's folder
	count string
	open  bool
}

// contentDueMsg says the pause after typing is over.
type contentDueMsg struct{ gen int }

// contentFoundMsg brings files found, and the report with the last ones.
type contentFoundMsg struct {
	gen    int
	files  []engine.TextFile
	done   bool
	report engine.TextReport
	failed bool
	events <-chan contentEvent // where the next ones come from
	ctx    context.Context
}

// contentEvent is a file found, or the end of the search.
type contentEvent struct {
	file   engine.TextFile
	end    bool
	report engine.TextReport
	failed bool
}

// openContent turns the card to searching the text, or back. What is selected is
// searched for at once.
func (p *Card) openContent() tea.Cmd {
	selected := p.selected()
	switch {
	case p.editing:
		selected = p.doc.selected()
	case p.showsPreview() && selected == "":
		selected = p.previewSelected()
	}
	if strings.Contains(selected, "\n") {
		selected = ""
	}
	selected = termsafe.Clean(strings.ReplaceAll(selected, "\t", " "))
	if p.content != nil && selected == "" {
		return p.closeContent()
	}
	if p.find.open {
		p.closeFind()
	}
	if p.editing {
		p.stopEdit()
	}
	if p.content == nil {
		p.content = &contentSearch{name: p.input.Value(), marked: p.Marked()}
		p.input.Placeholder = "text to find in every file"
		p.input.SetValue(p.lastTerm)
	}
	if selected != "" {
		p.input.SetValue(selected)
	}
	p.input.CursorEnd()
	p.read = false
	p.fit()
	return tea.Batch(p.input.Focus(), p.typedContent(true))
}

// closeContent goes back to the search by name, as it was left.
func (p *Card) closeContent() tea.Cmd {
	s := p.content
	if s == nil {
		return nil
	}
	p.stopContent()
	p.content, p.read = nil, false
	p.input.Placeholder = namePlaceholder
	p.input.SetValue(s.name)
	p.input.CursorEnd()
	p.fit()
	p.list()
	if i := slices.IndexFunc(p.items, func(r peekRow) bool { return r.heading == "" && !r.up && r.path == s.marked }); i >= 0 {
		p.markRow(i, 1)
	}
	return p.input.Focus()
}

// stopContent ends the search running.
func (p *Card) stopContent() {
	if p.content != nil && p.content.cancel != nil {
		p.content.cancel()
		p.content.cancel = nil
	}
}

// typedContent drops what was found for the term before and asks for that of
// the field, after a pause, or at once.
func (p *Card) typedContent(now bool) tea.Cmd {
	s := p.content
	term := p.input.Value()
	p.stopContent()
	p.contentGen++
	*s = contentSearch{term: term, gen: p.contentGen, name: s.name, marked: s.marked}
	p.lastTerm = term
	p.list()
	if utf8.RuneCountInString(term) < minTerm {
		return nil
	}
	if now {
		return p.searchContent()
	}
	gen := s.gen
	return plugins.Reply(p, func() tea.Msg {
		time.Sleep(contentPause)
		return contentDueMsg{gen}
	})
}

// searchContent starts the search of the term: one command walks the files and
// another brings what it finds, a batch at a time.
func (p *Card) searchContent() tea.Cmd {
	s := p.content
	ctx, cancel := context.WithTimeout(context.Background(), contentFor)
	s.cancel = cancel
	events := make(chan contentEvent, 64)
	root, term, lim, search := p.root, s.term, contentLimits, searchText
	walk := func() tea.Msg {
		defer close(events)
		send := func(e contentEvent) {
			select {
			case events <- e:
			case <-ctx.Done():
			}
		}
		end := contentEvent{end: true}
		func() {
			// A command that panics ends the program, with every terminal.
			defer func() {
				if recover() != nil {
					end.failed = true
				}
			}()
			report, err := search(ctx, root, term, lim, func(f engine.TextFile) { send(contentEvent{file: f}) })
			end.report, end.failed = report, err != nil && ctx.Err() == nil
		}()
		// The deadline ends the send too: the end goes whenever there is room.
		select {
		case events <- end:
		default:
			send(end)
		}
		return nil
	}
	return tea.Batch(walk, plugins.Reply(p, nextFound(ctx, s.gen, events)))
}

// nextFound waits for a file found and takes with it those that follow shortly.
func nextFound(ctx context.Context, gen int, events <-chan contentEvent) func() tea.Msg {
	return func() tea.Msg {
		msg := contentFoundMsg{gen: gen, events: events, ctx: ctx}
		var batch <-chan time.Time
		for {
			select {
			case e, open := <-events:
				switch {
				case !open:
					msg.done = true
					// Closed with no end: the deadline came with no room for it.
					msg.report.TimedOut = ctx.Err() == context.DeadlineExceeded
					return msg
				case e.end:
					msg.done, msg.report, msg.failed = true, e.report, e.failed
					return msg
				}
				msg.files = append(msg.files, e.file)
				if batch == nil {
					batch = time.After(contentBatch)
				}
			case <-batch:
				return msg
			}
		}
	}
}

// foundContent adds a batch to the list, under what is there, so that the row
// marked does not move.
func (p *Card) foundContent(msg contentFoundMsg) tea.Cmd {
	s := p.content
	if s == nil || msg.gen != s.gen {
		return nil
	}
	_, marked := p.current() // before the rows that could take the mark
	s.files = append(s.files, msg.files...)
	for _, f := range msg.files {
		for _, l := range f.Lines {
			s.lines, s.count = s.lines+1, s.count+l.Count
		}
		p.addContent(f)
	}
	if msg.done {
		s.done, s.report, s.failed = true, msg.report, msg.failed
		p.stopContent()
		p.items = append(s.notes(), p.items...)
		if n := len(s.notes()); marked && n > 0 {
			p.sel += n
			p.shownSel = p.sel
		}
	}
	if !marked && !p.editing {
		p.markFound()
	}
	if msg.done {
		return nil
	}
	return plugins.Reply(p, nextFound(msg.ctx, msg.gen, msg.events))
}

// contentRows are the rows of a file found.
func (p *Card) contentRows(f engine.TextFile) []peekRow {
	count := 0
	for _, l := range f.Lines {
		count += l.Count
	}
	head := textHead{path: f.Path, count: strconv.Itoa(count), open: !p.content.closed[f.Path]}
	if f.More {
		head.count += "+"
	}
	path := filepath.Join(p.root, filepath.FromSlash(f.Path))
	rows := []peekRow{{path: path, head: &head}}
	if !head.open {
		return rows
	}
	digits := 1
	if n := len(f.Lines); n > 0 {
		digits = len(strconv.Itoa(f.Lines[n-1].Line))
	}
	for _, l := range f.Lines {
		rows = append(rows, peekRow{path: path, line: l.Line, hit: &textHit{l.Text, l.Col, l.Len, digits}})
	}
	return rows
}

// notes are the headings that say what a search left out.
func (s *contentSearch) notes() (rows []peekRow) {
	note := func(text string) { rows = append(rows, peekRow{heading: text, note: true}) }
	r := s.report
	if s.failed || r.Failed > 0 {
		note("The search failed in part.")
	}
	if r.Full {
		note(fmt.Sprintf("Cut at %d lines: type more.", contentLimits.Lines))
	}
	if r.TooMany {
		note(fmt.Sprintf("Only %d files searched.", contentLimits.Files))
	}
	if r.TimedOut {
		note("Stopped: it took too long.")
	}
	if r.Large > 0 {
		note(fmt.Sprintf("Files over %d MiB skipped: %d", contentLimits.Size>>20, r.Large))
	}
	return rows
}

// said is the count of what was found, for the rule over the list.
func (s *contentSearch) said() string {
	if utf8.RuneCountInString(s.term) < minTerm {
		return "text in files"
	}
	plural := func(n int, one, many string) string {
		if n == 1 {
			return "1 " + one
		}
		return strconv.Itoa(n) + " " + many
	}
	if s.lines == 0 {
		if s.done {
			return "no match"
		}
		return "searching…"
	}
	cut := ""
	if s.report.Full || s.report.TooMany || s.report.TimedOut || slices.ContainsFunc(s.files, func(f engine.TextFile) bool { return f.More }) {
		cut = "+"
	}
	said := plural(s.count, "match", "matches")
	if cut != "" {
		said = strconv.Itoa(s.count) + "+ matches"
	}
	said += " in " + plural(len(s.files), "file", "files")
	if !s.done {
		said += "…"
	}
	return said
}

// contentList is the list of a search of text, made anew.
func (p *Card) contentList() {
	p.fillContent()
	p.sel, p.top, p.said = 0, 0, ""
	p.markFound()
}

// fillContent makes the rows of what was found.
func (p *Card) fillContent() {
	p.items = p.items[:0]
	if p.content.done {
		p.items = p.content.notes()
	}
	for _, f := range p.content.files {
		p.addContent(f)
	}
}

// addContent adds a file to the list, parted from the one before by a blank row.
func (p *Card) addContent(f engine.TextFile) {
	if n := len(p.items); n > 0 && !p.items[n-1].note {
		p.items = append(p.items, peekRow{heading: " ", gap: true})
	}
	p.items = append(p.items, p.contentRows(f)...)
}

// markFound marks the first line found, or else the first file.
func (p *Card) markFound() {
	i := slices.IndexFunc(p.items, func(r peekRow) bool { return r.hit != nil })
	p.markRow(max(i, 0), 1)
}

// fold closes the lines of the file marked into its row, or opens them, with
// the mark kept on it.
func (p *Card) fold() {
	r, ok := p.current()
	if !ok || r.head == nil {
		return
	}
	s := p.content
	if s.closed == nil {
		s.closed = map[string]bool{}
	}
	s.closed[r.head.path] = r.head.open
	top := p.top
	p.fillContent()
	if i := slices.IndexFunc(p.items, func(row peekRow) bool { return row.head != nil && row.path == r.path }); i >= 0 {
		p.markRow(i, 1)
	}
	p.top, p.shownSel = top, p.sel
}

// foldKey opens and closes the file marked by the arrows at its sides. On any
// other row, and where there is nothing to do, they are those of the text typed.
func (p *Card) foldKey(key string) bool {
	r, ok := p.current()
	if !ok || r.head == nil || (key == "right") == r.head.open {
		return false
	}
	p.fold()
	return true
}

// headRow is the row of a file: whether its lines show, its name, the folder it
// is in and how many times it has what was searched for.
func (p *Card) headRow(h textHead, width int, bg color.Color) string {
	name, dir := h.path, ""
	if i := strings.LastIndexByte(h.path, '/'); i >= 0 {
		name, dir = h.path[i+1:], h.path[:i]
	}
	chevron := "▸ "
	if h.open {
		chevron = "▾ "
	}
	dim := theme.Muted
	if bg == picked {
		dim = theme.Silver
	}
	count := p.host.Look().Pill(" "+h.count+" ", theme.Bright, theme.Purple)
	room := max(width-ansi.StringWidth(count)-1, 0)
	s := ui.Ink(dim, bg).Render(chevron) +
		ui.Ink(ui.KindColor(h.path), bg).Render(p.host.Look().Icons.Doc) +
		ui.Ink(theme.Bright, bg).Bold(true).Render(" "+ui.OneLine(name))
	if left := room - ansi.StringWidth(s) - 2; dir != "" && left >= 4 {
		s += ui.Ink(dim, bg).Render("  " + ui.Tail(ui.OneLine(dir), left))
	}
	return ui.Line(s, room, bg) + count + ui.Ink(theme.Text, bg).Render(" ")
}

// hitRow is a line found: its number and the part of it around the term, which
// is brought into sight where the list is narrow.
func hitRow(r peekRow, width int, bg color.Color) string {
	// Under the name of the file, hanging from a guide.
	const guide = " │ "
	number := fmt.Sprintf("%*d  ", r.hit.digits, r.line)
	room := max(width-ansi.StringWidth(guide)-len(number), 0)
	before, match, after := splitHit(*r.hit)
	// The term has the room first, then a third of what is left goes before it.
	spare := max(room-ansi.StringWidth(match), 0)
	before = ui.Tail(before, max(spare/3, spare-ansi.StringWidth(after)))
	dim := theme.Muted
	if bg == picked { // too faint to read over it
		dim = theme.Silver
	}
	rail := ui.Border
	if bg == picked {
		rail = theme.Silver
	}
	s := ui.Ink(rail, bg).Render(guide) + ui.Ink(dim, bg).Render(number) +
		ui.Ink(theme.Silver, bg).Render(before) +
		ui.Ink(theme.Bright, lit).Bold(true).Render(match) +
		ui.Ink(theme.Silver, bg).Render(after)
	return ansi.Truncate(s, width, "…")
}

// splitHit is a line found, parted at what was searched for, each part safe to
// print on one line.
func splitHit(h textHit) (before, match, after string) {
	runes := []rune(h.text)
	from := max(min(h.col, len(runes)), 0)
	to := max(min(from+h.len, len(runes)), from)
	return ui.OneLine(string(runes[:from])), ui.OneLine(string(runes[from:to])), ui.OneLine(string(runes[to:]))
}

// contentLit marks the term on a row of the line found, of the file shown.
func (p *Card) contentLit(text string, line []rune, from int) string {
	term := []rune(p.content.term)
	for _, m := range matches([][]rune{line}, term) {
		a, b := max(m.col, from), min(m.col+len(term), len(line))
		if a < b {
			text = lightCells(text, cells(line[from:a]), cells(line[from:b]))
		}
	}
	return text
}

// contentButton is the button, at the right of the field, that turns the card to
// searching the text and back.
func (p *Card) contentButton(a *peekAreas) {
	label := " in files "
	n := ansi.StringWidth(label)
	if a.card.W < 4*n {
		return
	}
	a.actions = append(a.actions, action{label: label, key: "ctrl+t", main: p.content != nil,
		at: ui.Rect{X: a.close.X - n - 1, Y: a.close.Y, W: n, H: 1},
		do: func() tea.Cmd {
			if p.content != nil {
				return p.closeContent()
			}
			return p.openContent()
		}})
}
