// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The file is edited where it is read, with the keys and the mouse of the
// editors people know. What is not saved is kept while ouija runs.

// editor is what the card keeps while a file is edited.
type editor struct {
	doc    *doc
	left   int  // the first column in sight
	follow bool // the cursor is to be brought in sight
	wantX  int  // the column up and down keep, or -1
	held   bool // the button is down on the text
	last   pos  // the last click, to tell a double one
	when   time.Time

	colored []string // the lines of the text colored
	of      int      // the change of the text they are of, from 1
	dyeing  bool

	// The text that breaks its lines, which a Markdown file does.
	wraps wrapIndex
	skip  int  // the rows of the line at the top that are over it
	atEnd bool // the cursor is at the end of a row, not at the start of the next
}

// readClipboard is how ctrl+v gets what was copied; a variable for the tests.
var readClipboard = clipboard.ReadAll

// pasteMsg brings what was on the clipboard.
type pasteMsg struct {
	d    *doc
	text string
}

// editColorsMsg brings the colors of a text being edited.
type editColorsMsg struct {
	d     *doc
	of    int
	lines []string
}

// show has the file at path read beside the list, at a line: as it was left, if
// it has changes not saved.
func (p *Card) show(path string, mark int) {
	if path == p.path && (mark == p.mark || p.editing) {
		return
	}
	if p.find.open {
		p.closeFind()
	}
	p.editing, p.editor = false, editor{}
	p.viewer.show(path, mark)
	p.discarding, p.seen = false, stampOf(path)
	if d := p.plugin.drafts[path]; d != nil {
		p.fill(d)
		if mark == 0 { // where the user was
			p.goTo, p.above = d.cur.line+1, -1
		}
	}
}

// fill has the text of d shown to be read.
func (p *Card) fill(d *doc) {
	p.raw = strings.Split(d.String(), "\n")
	p.lines, p.note = nil, ""
	if kindOf(p.path) == jsonFormat {
		p.note = d.jsonNote()
	}
	for _, line := range p.raw {
		p.lines = append(p.lines, spread(line))
	}
	p.width, p.dyed, p.pick = 0, false, selection{}
}

func spread(line string) string { return strings.ReplaceAll(line, "\t", strings.Repeat(" ", tabWidth)) }

// startEdit has the keys go to the file.
func (p *Card) startEdit() {
	r, ok := p.current()
	if !ok || r.dir || p.path == "" {
		return
	}
	fromPreview, mode := p.previewing(), modeSource
	if p.splitFits() { // the text is edited beside the preview, or alone where there is no room
		mode = modeSplit
	}
	top := p.pv.top
	d := p.plugin.drafts[p.path]
	if d == nil {
		var why string
		if d, why = loadDoc(p.path); d == nil {
			p.said = why
			return
		}
		// Where the user was looking: the line marked, or the top of what shows.
		at := pos{}
		if p.mark > 0 {
			at.line = p.mark - 1
		} else if fromPreview && p.pv.doc != nil {
			at.line = int(p.pv.doc.lineOf(float64(top)))
		} else if p.at > 0 && p.at < len(p.wrapped) {
			at.line = p.wrapped[p.at].line - 1
		}
		d.move(at, false)
	}
	if p.find.open {
		p.closeFind()
	}
	if fromPreview {
		p.plugin.modes[p.path] = mode
	}
	p.pv.anchor = 0
	top = max(d.cur.line-p.areas().code.H/3, 0)
	p.editor = editor{doc: d, follow: true, wantX: -1}
	p.editing, p.at, p.said, p.mark = true, top, "", 0
}

// typeAt starts the editor at a spot clicked, without the text moving, and
// reports whether the file can be edited.
func (p *Card) typeAt(a peekAreas, at spot, m tea.Mouse) bool {
	d := p.plugin.drafts[p.path]
	if d == nil {
		if d, _ = loadDoc(p.path); d == nil {
			return false
		}
	}
	if len(p.lines) == 0 || at.line >= len(d.lines) {
		return false
	}
	to := pos{at.line, runeAt(d.lines[at.line], at.x)}
	d.move(to, false)
	if p.find.open {
		p.closeFind()
	}
	p.editor = editor{doc: d, wantX: -1, held: true, last: to, when: time.Now()}
	p.editing, p.said, p.mark, p.pick = true, "", 0, selection{}
	p.at = max(at.line-(m.Y-a.code.Y), 0)
	p.follow = true
	// The view scrolls sideways to it, so a drag would start from elsewhere.
	p.held = cells(d.lines[to.line][:to.col]) < a.code.W-p.gutter()-1
	return true
}

// stopEdit goes back to reading, with the text as it is now.
func (p *Card) stopEdit() {
	d := p.doc
	if p.find.open {
		p.closeFind()
	}
	d.move(d.cur, false)
	line, above := d.cur.line, d.cur.line-p.at
	if above < 0 || above >= p.areas().code.H { // the cursor was scrolled away
		line, above = p.at, 0
	}
	p.editing, p.editor = false, editor{}
	p.flush()
	p.fill(d)
	if p.unlisted { // with the file left still marked
		p.unlisted = false
		path := p.path
		p.list()
		if i := slices.IndexFunc(p.items, func(r peekRow) bool { return r.path == path && !r.up }); i >= 0 {
			p.markRow(i, 1)
		}
	}
	p.goTo, p.above, p.said = line+1, above, ""
}

// touched follows a change of the text.
func (p *Card) touched() {
	d := p.doc
	d.version++
	d.dirty, d.warned = !slices.EqualFunc(d.was, d.lines, slices.Equal), ""
	d.mark()
	if d.dirty {
		p.plugin.drafts[p.path] = d
	} else {
		delete(p.plugin.drafts, p.path)
	}
	p.plugin.pending[p.path] = true
	p.said, p.follow = "", true
}

func (p *Card) save() {
	p.said = p.doc.save(p.path, p.root)
	if !p.doc.dirty {
		p.doc.mark()
		delete(p.plugin.drafts, p.path)
		p.said = strings.TrimSpace(p.said + " " + p.plugin.keep(p.path))
		p.seen = stampOf(p.path)
	}
}

// edCopy puts the selection in the clipboard, or else the line of the cursor.
func (p *Card) edCopy() tea.Cmd {
	text := p.doc.selected()
	if text == "" {
		text = string(p.doc.lines[p.doc.cur.line])
	}
	p.plugin.clip, p.plugin.older = text, ""
	if strings.Trim(text, " \n") == "" { // nothing reaches the clipboard: what it has is older
		p.plugin.older, _ = readClipboard()
	}
	return p.host.Copy(text)
}

// cut is edCopy that takes what it copied out of the text.
func (p *Card) cut() tea.Cmd {
	d := p.doc
	cmd := p.edCopy()
	if _, _, ok := d.span(); !ok { // the whole line goes
		from, to := pos{d.cur.line, 0}, pos{d.cur.line + 1, 0}
		if d.cur.line == len(d.lines)-1 {
			to = d.end()
			if d.cur.line > 0 {
				from = pos{d.cur.line - 1, len(d.lines[d.cur.line-1])}
			}
		}
		d.anchor, d.cur = from, to
	}
	d.erase(d.cur)
	p.touched()
	return cmd
}

// paste asks for what is on the clipboard.
func (p *Card) paste() tea.Cmd {
	d, kept, older := p.doc, p.plugin.clip, p.plugin.older
	return plugins.Reply(p, func() tea.Msg {
		text, err := readClipboard()
		// The clipboard has no last line breaks, and nothing of blanks alone:
		// what was copied here is whole.
		if err != nil || text == "" || text == strings.TrimRight(kept, " \n") || older != "" && text == older {
			text = kept
		}
		return pasteMsg{d, text}
	})
}

// put inserts text pasted, without what a file should not get unseen.
func (p *Card) put(text string) {
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
	if text = termsafe.Clean(text); text == "" {
		return
	}
	p.doc.insert(text)
	p.touched()
}

func (p *Card) selectText() {
	p.doc.move(pos{}, false)
	p.doc.move(p.doc.end(), true)
}

// vertical moves the cursor by lines, keeping its column.
func (p *Card) vertical(by int, extend bool) {
	if p.wrapping() {
		p.wrappedVertical(by, extend)
		return
	}
	d := p.doc
	if p.wantX < 0 {
		p.wantX = cells(d.lines[d.cur.line][:d.cur.col])
	}
	switch line := d.cur.line + by; {
	case line < 0:
		d.move(pos{}, extend)
	case line >= len(d.lines):
		d.move(d.end(), extend)
	default:
		d.move(pos{line, runeAt(d.lines[line], p.wantX)}, extend)
	}
}

// editKey takes the keys while the file is edited.
func (p *Card) editKey(msg tea.KeyPressMsg) tea.Cmd {
	d, key := p.doc, msg.String()
	page := max(p.areas().code.H-1, 1)
	want, upstream := p.wantX, p.atEnd
	p.wantX, p.follow, p.atEnd = -1, true, false
	extend := msg.Mod&tea.ModShift != 0
	move := strings.Replace(key, "shift+", "", 1)
	// Leaving a selection by an arrow goes to that end of it.
	from, to, selected := d.span()
	switch move {
	case "left":
		if selected && !extend {
			d.move(from, false)
		} else {
			d.move(d.left(d.cur), extend)
		}
		return nil
	case "right":
		if selected && !extend {
			d.move(to, false)
		} else {
			d.move(d.right(d.cur), extend)
		}
		return nil
	case "up", "down", "pgup", "pgdown":
		p.wantX, p.atEnd = want, upstream
		p.vertical(map[string]int{"up": -1, "down": 1, "pgup": -page, "pgdown": page}[move], extend)
		return nil
	case "home":
		if p.wrapping() && p.wrappedHome(upstream, extend) {
			return nil
		}
		start := len(indent(d.lines[d.cur.line]))
		if d.cur.col == start {
			start = 0
		}
		d.move(pos{d.cur.line, start}, extend)
		return nil
	case "end":
		if p.wrapping() && p.wrappedEnd(upstream, extend) {
			return nil
		}
		d.move(pos{d.cur.line, len(d.lines[d.cur.line])}, extend)
		return nil
	case "ctrl+left":
		d.move(d.wordLeft(d.cur), extend)
		return nil
	case "ctrl+right":
		d.move(d.wordRight(d.cur), extend)
		return nil
	case "ctrl+home":
		d.move(pos{}, extend)
		return nil
	case "ctrl+end":
		d.move(d.end(), extend)
		return nil
	}
	switch key {
	case "esc", "ctrl+q":
		p.stopEdit()
		return nil
	case "ctrl+s":
		p.save()
		return nil
	case "ctrl+c":
		return p.edCopy()
	case "ctrl+v":
		return p.paste()
	case "ctrl+x":
		return p.cut()
	case "ctrl+a":
		p.selectText()
		return nil
	case "ctrl+h":
		return p.openReplace()
	case "ctrl+g":
		return p.openGoTo()
	case "alt+up":
		d.moveLines(-1)
	case "alt+down":
		d.moveLines(1)
	case "ctrl+d":
		d.copyLines()
	case "ctrl+/", "ctrl+_": // which of them a terminal sends
		p.comment()
		return nil
	case "ctrl+z":
		d.undo()
	case "ctrl+y", "ctrl+shift+z":
		d.redo()
	case "enter", "shift+enter":
		at, _, _ := d.span()
		blank := indent(d.lines[at.line])
		d.insert("\n" + blank[:min(len(blank), at.col)])
	case "tab":
		if selected && from.line != to.line {
			d.shift(false)
		} else {
			unit := d.indentUnit()
			if unit != "\t" {
				unit = unit[:len(unit)-cells(d.lines[from.line][:from.col])%len(unit)]
			}
			d.insert(unit)
		}
	case "shift+tab":
		d.shift(true)
	case "backspace", "shift+backspace":
		d.erase(d.left(d.cur))
	case "delete":
		d.erase(d.right(d.cur))
	case "ctrl+backspace", "ctrl+w", "alt+backspace":
		d.erase(d.wordLeft(d.cur))
	case "ctrl+delete":
		d.erase(d.wordRight(d.cur))
	default:
		if msg.Text == "" || msg.Mod&(tea.ModCtrl|tea.ModAlt) != 0 {
			p.follow = false
			return nil
		}
		d.typed(termsafe.Clean(msg.Text))
	}
	p.touched()
	return nil
}

// gutter is the cells before the text: the mark, the number and the rule.
func (p *Card) gutter() int {
	n := len(p.lines)
	if p.editing {
		n = len(p.doc.lines)
	}
	return max(len(fmt.Sprint(n)), 2) + 4
}

// spotted is the place of the text at the cell x, y of the screen.
func (p *Card) spotted(a peekAreas, x, y int) pos {
	if p.wrapping() {
		return p.wrappedSpot(a, x, y)
	}
	line := max(min(p.at+y-a.code.Y, len(p.doc.lines)-1), 0)
	return pos{line, runeAt(p.doc.lines[line], max(x-a.code.X-p.gutter()+p.left, 0))}
}

// edPress takes the left button going down on the text being edited.
func (p *Card) edPress(m tea.Mouse) {
	a := p.areas()
	p.atEnd = false
	at := p.spotted(a, m.X, m.Y)
	edge := p.atEnd
	if p.find.open {
		p.closeFind()
	}
	if m.X < a.code.X+p.gutter() { // the number of a line selects it
		p.atEnd = false
		p.doc.move(pos{at.line, 0}, false)
		p.doc.move(pos{at.line + 1, 0}, true)
		return
	}
	if at == p.last && time.Since(p.when) < doubleClick {
		p.doc.selectWord(at)
		edge = false
	} else {
		p.doc.move(at, m.Mod&tea.ModShift != 0)
		p.held = true
	}
	p.last, p.when, p.wantX, p.atEnd = at, time.Now(), -1, edge
}

// edDrag takes the selection with the mouse, scrolling past the edges.
func (p *Card) edDrag(m tea.Mouse) {
	a := p.areas()
	switch {
	case m.Y < a.code.Y:
		p.scrollBy(-1)
		m.Y = a.code.Y
	case m.Y >= a.code.Y+a.code.H:
		p.scrollBy(1)
		m.Y = a.code.Y + a.code.H - 1
	}
	p.doc.move(p.spotted(a, m.X, m.Y), true)
}

// settleUnwrapped keeps the top source line in bounds before drawing or aligning.
func (p *Card) settleUnwrapped(height int) {
	if p.follow {
		line := p.doc.cur.line
		p.at = max(min(p.at, line), line-height+1)
	}
	p.at = max(min(p.at, len(p.doc.lines)-1), 0)
}

// drawEditor draws the text being edited, scrolled to keep the cursor in sight.
func (p *Card) drawEditor(at ui.Rect) (lines []string) {
	if p.wrapping() {
		return p.drawWrapped(at)
	}
	d, gutter := p.doc, p.gutter()
	width, digits := max(at.W-gutter-1, 1), gutter-4
	p.settleUnwrapped(at.H)
	x := cells(d.lines[d.cur.line][:d.cur.col])
	if p.follow {
		p.left = max(min(p.left, x), x-width+1)
		p.follow = false
	}
	from, to, selected := d.span()
	for i := range at.H {
		n, s := p.at+i, ""
		if n < len(d.lines) {
			text := spread(string(d.lines[n]))
			if n < len(p.colored) && ansi.Strip(p.colored[n]) == text {
				text = p.colored[n]
			}
			text = p.light(text, d.lines[n], n, 0, len(d.lines[n]))
			if selected && n >= from.line && n <= to.line {
				a, b := 0, ansi.StringWidth(ansi.Strip(text))
				if n == from.line {
					a = cells(d.lines[n][:from.col])
				}
				if n == to.line {
					b = cells(d.lines[n][:to.col])
				}
				mark := ansi.Strip(ansi.Cut(text, a, b))
				if n < to.line { // the line break shows as one more cell
					mark += " "
				}
				text = ansi.Truncate(text, a, "") + ansi.ResetStyle +
					ui.Ink(theme.Bright, theme.Purple).Render(mark) + ansi.TruncateLeft(text, b, "")
			}
			ink := ui.Paint(theme.Muted)
			if n == d.cur.line {
				ink = ui.Paint(theme.Bright).Bold(true)
			}
			s = d.bar(n) + ink.Render(fmt.Sprintf("%*d", digits, n+1)) + ui.Paint(ui.Border).Render(" │ ") +
				ansi.Cut(text, p.left, p.left+width) + ansi.ResetStyle
		}
		lines = append(lines, ui.Line(s, at.W, nil))
	}
	return lines
}

// dye asks for the colors of the text being edited, one at a time.
func (p *Card) dye() tea.Cmd {
	if !p.editing || p.dyeing {
		return nil
	}
	d, path, of := p.doc, p.path, p.doc.version+1
	if of == p.of || len(d.disk) > maxColored { // asked after every message: cheap unless it changed
		return nil
	}
	text := spread(d.String())
	if len(text) > maxColored {
		return nil
	}
	p.dyeing = true
	return plugins.Reply(p, func() tea.Msg { return editColorsMsg{d, of, ui.Colorize(path, text)} })
}

func (p *Card) dyedText(msg editColorsMsg) {
	if p.editing && p.doc == msg.d {
		p.colored, p.of, p.dyeing = msg.lines, msg.of, false
	}
}

// comment comments the lines selected, or takes the comments out.
func (p *Card) comment() {
	open, end := comments(p.path)
	if open == "" {
		p.said = "No comment mark known for this kind of file."
		return
	}
	p.doc.toggleComment(open, end)
	p.touched()
}

// sendFromEdit types the file and the line of the cursor into the agent.
func (p *Card) sendFromEdit() {
	if p.draft() != nil {
		p.said = "Save it first, so that the agent sees your changes."
		return
	}
	first, last := p.sendLines()
	if why := p.host.Send(p.path, false, first, last); why != "" {
		p.said = why
	}
}

// LetGo is told of the mouse moving on its own: it gives up a drag whose
// release did not reach ouija, and where there was none, nothing changed.
func (p *Card) LetGo() {
	p.drawn.still = !p.held && !p.pick.held && !p.bar.Held()
	p.held, p.pick.held, p.pv.pick.held = false, false, false
	p.bar.Release()
}

// Cursor is that of the editor in sight, on the screen.
func (p *Card) Cursor() (x, y int, ok bool) {
	if e := p.plugin.showing; e != nil {
		return e.Cursor()
	}
	if !p.editing || p.find.open {
		return 0, 0, false
	}
	if p.wrapping() {
		return p.wrappedCursor()
	}
	a, d := p.areas(), p.doc
	row, col := d.cur.line-p.at, cells(d.lines[d.cur.line][:d.cur.col])-p.left
	if row < 0 || row >= a.code.H || col < 0 || col+p.gutter() >= a.code.W {
		return 0, 0, false
	}
	return a.code.X + p.gutter() + col, a.code.Y + row, true
}
