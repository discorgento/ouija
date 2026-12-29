// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// previewKey tells one text rendered to a width from another: a file, the change
// of the text being edited, or the lines read of one not edited.
type previewKey struct {
	kind    previewKind
	folded  bool // JSON Lines or a patch is folded, or an API is shown as a tree
	note    string
	path    string
	doc     *doc
	version int
	raw     *string
	lines   int
	width   int
}

// previewPane is the rendered file on the screen.
type previewPane struct {
	path    string
	doc     *previewDoc
	key     previewKey // what doc was rendered from
	running bool       // a render is being made
	top     int        // the first row in sight
	anchor  int        // the line of the file at the top before it was read again, from 1, or 0
	pick    selection
	disk    bool        // the text was read again from disk since the last render
	fresh   []time.Time // when each block was changed on disk, or zero (fresh.go)
	ticking bool        // the next shade of the bars is on its way
}

// previewMsg brings a file rendered.
type previewMsg struct {
	key previewKey
	doc previewDoc
}

// previewArea is the place of the rendered file.
func (p *Card) previewArea(a peekAreas) ui.Rect {
	if p.view() == modeSplit {
		return a.view
	}
	return a.code
}

// previewWidth is the columns a row of the rendered file has: the first is for
// the line asked for.
func previewWidth(at ui.Rect) int { return max(at.W-1, 1) }

// previewKeyNow is what the file shown is rendered from now.
func (p *Card) previewKeyNow() previewKey {
	key := previewKey{path: p.path, kind: kindOf(p.path), note: p.note, width: previewWidth(p.previewArea(p.areas()))}
	key.folded = (key.kind.folds() || key.kind.mayBeAPI()) && p.plugin.folds[p.path]
	if p.editing {
		key.doc, key.version = p.doc, p.doc.version
		if key.kind.data() {
			key.note = p.doc.emptyNote()
		}
		return key
	}
	key.lines = len(p.raw)
	if len(p.raw) > 0 {
		key.raw = &p.raw[0]
	}
	return key
}

// previewText is the text rendered: what is being edited, or what is read.
func (p *Card) previewText() string {
	if p.editing {
		return p.doc.String()
	}
	return strings.Join(p.raw, "\n")
}

// renderKind draws a format; a variable so a test can make it fail.
var renderKind = previewKind.render

// previewFailedNote is what shows in the place of a preview that could not be made.
const previewFailedNote = "The preview failed: read the file in the source."

// orFailed is the document that draw makes, or a warning when it panics. A
// command that panics ends the program, with every terminal of the workspace.
func orFailed(width int, draw func() previewDoc) (doc previewDoc) {
	defer func() {
		if recover() != nil {
			doc = previewDoc{width: width, warn: true, lines: csvWrap(nil, previewFailedNote, width)}
		}
	}()
	return draw()
}

// previewAsk asks for the file rendered when what is shown is not that of the
// one on the screen. One is made at a time; what arrives for a text that is not
// the one of now is dropped, and the next call asks for the one of now.
func (p *Card) previewAsk() tea.Cmd {
	if !p.showsPreview() || p.path == "" {
		return nil
	}
	pv := &p.pv
	if pv.path != p.path {
		*pv = previewPane{path: p.path} // a render of the file left holds nothing back
	}
	key := p.previewKeyNow()
	if pv.running || pv.doc != nil && pv.key == key {
		return nil
	}
	if pv.doc != nil && pv.anchor == 0 && (key.width != pv.key.width || key.folded != pv.key.folded) { // the rows reflow: keep the text in place
		pv.remember()
	}
	pv.running = true
	text, blocks, records := p.previewText(), p.plugin.blocks, p.plugin.records
	return plugins.Reply(p, func() tea.Msg {
		// Half a document of the other formats is not valid, but the start of a
		// log reads as well as the whole.
		if key.kind == logFormat && key.note == truncatedNote {
			return previewMsg{key, orFailed(key.width, func() previewDoc { return renderLog(text, key.width, true) })}
		}
		if key.kind.data() && key.note != "" {
			note := key.note
			if note == truncatedNote {
				note = key.kind.sizeNote()
			}
			return previewMsg{key, previewDoc{width: key.width, warn: true, lines: []string{note}}}
		}
		return previewMsg{key, orFailed(key.width, func() previewDoc {
			return renderKind(key.kind, text, key.width, key.folded, blocks, records)
		})}
	})
}

// previewed takes a file rendered, if it is still the one wanted.
func (p *Card) previewed(msg previewMsg) tea.Cmd {
	pv := &p.pv
	if msg.key.path != pv.path { // of a file left: the render in course is another
		return nil
	}
	pv.running = false
	if !p.showsPreview() || msg.key != p.previewKeyNow() {
		return nil
	}
	doc, first := msg.doc, pv.doc == nil
	pv.fresh = freshMarks(pv.doc, pv.fresh, &doc, pv.disk, time.Now())
	pv.disk = false
	pv.doc, pv.key = &doc, msg.key
	at := p.previewArea(p.areas())
	switch {
	case (first || p.place) && p.mark > 0: // asked for at a line: it has a third of the room over it
		pv.top = max(int(doc.rowOf(float64(p.mark-1)))-at.H/3, 0)
		p.place = false
	case pv.anchor > 0: // read again: back to the same place of the text
		pv.top = int(doc.rowOf(float64(pv.anchor - 1)))
	}
	pv.anchor = 0
	if !pv.pick.held { // a drag in course goes on
		pv.pick = selection{}
	}
	return p.fade()
}

// remember keeps the line of the file at the top, to go back to it when the file
// is read again.
func (pv *previewPane) remember() {
	if pv.doc != nil {
		pv.anchor = int(pv.doc.lineOf(float64(pv.top))) + 1
	}
}

// previewNote omits the reader note when the data preview supplies its own message.
func (p *Card) previewNote() string {
	if p.note != "" && kindOf(p.path).data() {
		return ""
	}
	return p.note
}

// previewBar is the bar of the rendered file.
func (p *Card) previewBar(at ui.Rect) scrolled {
	rows := 0
	if p.pv.doc != nil {
		rows = len(p.pv.doc.lines)
	}
	if p.previewNote() != "" {
		rows++
	}
	return scrolled{rows: rows, top: &p.pv.top, at: at}
}

// drawPreview draws the rendered file, or says it is being rendered.
func (p *Card) drawPreview(at ui.Rect) (lines []string) {
	pv := &p.pv
	if pv.doc == nil {
		for i := range at.H {
			s := ""
			if i == 0 {
				s = ui.Paint(theme.Muted).Render("  Rendering…")
			}
			lines = append(lines, ui.Line(s, at.W, nil))
		}
		return lines
	}
	doc := pv.doc
	pv.top = p.previewClamped(at.H)
	asked := span{rowFrom: -1, rowTo: -1}
	if p.mark > 0 {
		if block, ok := doc.blockAt(p.mark - 1); ok {
			asked = block
		}
	}
	from, to, picked := pv.pick.span()
	now := time.Now()
	for i := range at.H {
		n, s := pv.top+i, ""
		if n < len(doc.lines) {
			bar := " "
			if fresh := pv.freshAt(n); !fresh.IsZero() {
				bar = freshShade(fresh, now).Render("▌")
			}
			if n >= asked.rowFrom && n < asked.rowTo {
				bar = ui.Paint(theme.Amber).Render("▌")
			}
			text := ansi.Truncate(doc.lines[n], previewWidth(at), "")
			if doc.warn || doc.isNote(n) {
				text = ui.Paint(theme.Amber).Render(text)
			}
			if picked && n >= from.line && n <= to.line {
				a, b := 0, ansi.StringWidth(text)
				if n == from.line {
					a = from.x
				}
				if n == to.line {
					b = min(to.x+1, b)
				}
				if a < b {
					text = ansi.Truncate(text, a, "") + ansi.ResetStyle +
						ui.Ink(theme.Bright, theme.Purple).Render(ansi.Strip(ansi.Cut(text, a, b))) +
						ansi.TruncateLeft(text, b, "")
				}
			}
			s = bar + text + ansi.ResetStyle
		}
		if n == len(doc.lines) && p.previewNote() != "" {
			s = ui.Paint(theme.Amber).Render("  " + p.previewNote())
		}
		lines = append(lines, ui.Line(s, at.W, nil))
	}
	return lines
}

// previewClamped is the top of the rendered file kept to where it can be: not
// past the row that puts its last one at the bottom.
func (p *Card) previewClamped(height int) int {
	total := len(p.pv.doc.lines)
	if p.previewNote() != "" { // why there is nothing to render, or not all of it
		total++
	}
	return max(min(p.pv.top, total-height), 0)
}

// previewPlain is a row of the rendered file as it reads, without its colors.
func (p *Card) previewPlain(row int) string {
	if p.pv.doc == nil || row < 0 || row >= len(p.pv.doc.lines) {
		return ""
	}
	return strings.TrimRight(ansi.Strip(p.pv.doc.lines[row]), " ")
}

// previewSpot is the place of the rendered file at the cell x, y of the screen.
func (p *Card) previewSpot(at ui.Rect, x, y int) (spot, bool) {
	row := p.pv.top + y - at.Y
	if p.pv.doc == nil || row < 0 || row >= len(p.pv.doc.lines) {
		return spot{}, false
	}
	return spot{row, max(min(x-at.X-1, ansi.StringWidth(p.previewPlain(row))-1), 0)}, true
}

// previewPress takes the left button going down on the rendered file.
func (p *Card) previewPress(at ui.Rect, m tea.Mouse) {
	pv := &p.pv
	here, ok := p.previewSpot(at, m.X, m.Y)
	switch {
	case !ok:
		pv.pick = selection{}
	case m.Mod&tea.ModShift != 0:
		pv.pick.to, pv.pick.moved = here, true
	case here == pv.pick.from && time.Since(pv.pick.when) < doubleClick:
		if from, to, found := wordAt(p.previewPlain(here.line), here.x); found {
			pv.pick = selection{from: spot{here.line, from}, to: spot{here.line, to}, moved: true}
		}
	default:
		pv.pick = selection{from: here, to: here, held: true, when: time.Now()}
	}
}

// previewDrag takes the selection with the mouse, scrolling past the edges.
func (p *Card) previewDrag(at ui.Rect, m tea.Mouse) {
	pv := &p.pv
	if pv.doc == nil || !pv.pick.held {
		return
	}
	switch {
	case m.Y < at.Y:
		pv.top = max(pv.top-1, 0)
		m.Y = at.Y
	case m.Y >= at.Y+at.H:
		pv.top = max(min(pv.top+1, len(pv.doc.lines)-at.H), 0)
		m.Y = at.Y + at.H - 1
	}
	m.Y = min(m.Y, at.Y+len(pv.doc.lines)-pv.top-1)
	if here, ok := p.previewSpot(at, m.X, m.Y); ok && here != pv.pick.to {
		pv.pick.moved, pv.pick.to = true, here
	}
}

// previewSelectAll selects the whole rendered file.
func (p *Card) previewSelectAll() {
	if n := p.pv.doc; n != nil && len(n.lines) > 0 {
		last := len(n.lines) - 1
		p.pv.pick = selection{to: spot{last, max(ansi.StringWidth(p.previewPlain(last))-1, 0)}, moved: true}
	}
}

// previewSelected is the text selected of the rendered file, as it reads.
func (p *Card) previewSelected() string {
	from, to, ok := p.pv.pick.span()
	if !ok {
		return ""
	}
	var rows []string
	for n := from.line; n <= to.line; n++ {
		plain := p.previewPlain(n)
		a, b := 0, ansi.StringWidth(plain)
		if n == from.line {
			a = from.x
		}
		if n == to.line {
			b = min(to.x+1, b)
		}
		rows = append(rows, strings.TrimRight(ansi.Cut(plain, a, max(b, a)), " "))
	}
	return strings.Join(rows, "\n")
}

// previewKeys scrolls the rendered file by the keys that do, and reports whether
// the key was one of them.
func (p *Card) previewKeys(key string) bool {
	page := max(p.areas().code.H-1, 1)
	pv := &p.pv
	switch key {
	case "up", "k":
		pv.top--
	case "down", "j":
		pv.top++
	case "pgup":
		pv.top -= page
	case "pgdown", "space":
		pv.top += page
	case "home", "g":
		pv.top = 0
	case "end", "G":
		pv.top = 1 << 30
	default:
		return false
	}
	pv.top = max(pv.top, 0)
	return true
}
