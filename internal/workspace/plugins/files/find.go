// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The file is searched from a field at its top right, as in the editors people
// know: the one found is selected, the others are lit.

// finder is the search in the file shown.
type finder struct {
	open  bool
	field textinput.Model
	found []match
	at    int    // which of them is selected
	of    string // what was searched for, and in which text

	goTo      bool // the field takes the number of a line instead
	replacing bool // a second field takes what to put in place
	with      textinput.Model
	inWith    bool // the keys go to it
}

// match is where the text searched for is: a line, and its first rune.
type match struct{ line, col int }

const (
	fieldWidth = 22 // of the search, cells
	// maxFoundInFile bounds those told apart.
	maxFoundInFile = 5000
)

// findField is a field of the search.
func (p *Card) findField(placeholder, value string) textinput.Model {
	field := textinput.New()
	field.Prompt = p.host.Look().Icons.Find + " "
	field.Placeholder = placeholder
	styles := field.Styles()
	styles.Focused.Prompt = ui.Paint(theme.Lavender)
	styles.Focused.Text = ui.Paint(theme.Bright)
	styles.Focused.Placeholder = ui.Paint(theme.Muted)
	styles.Blurred = styles.Focused
	styles.Cursor.Color = theme.Lavender
	field.SetStyles(styles)
	field.SetWidth(fieldWidth - 3)
	field.SetValue(value)
	field.CursorEnd()
	return field
}

// openFind has the keys go to the search, with what is selected in it.
func (p *Card) openFind() tea.Cmd {
	if p.path == "" || len(p.lines) == 0 && !p.editing {
		return nil
	}
	p.showFile()
	query := p.find.field.Value()
	if p.find.goTo {
		query = ""
	}
	selected := p.selected()
	if p.editing {
		selected = p.doc.selected()
	}
	if selected != "" && !strings.Contains(selected, "\n") {
		query = selected
	}
	p.find = finder{open: true, field: p.findField("find in file", query)}
	p.input.Blur()
	cmd := p.find.field.Focus()
	p.lookUp()
	return cmd
}

// openReplace is openFind with a field of what to put in place, which only the
// editor can.
func (p *Card) openReplace() tea.Cmd {
	if !p.editing {
		p.startEdit()
		if !p.editing {
			return nil
		}
	}
	cmd := p.openFind()
	p.find.replacing = true
	p.find.with = p.findField("replace with", "")
	p.find.with.Prompt = "  "
	return cmd
}

// openGoTo has the keys go to a field for the number of a line.
func (p *Card) openGoTo() tea.Cmd {
	if p.path == "" || len(p.lines) == 0 && !p.editing {
		return nil
	}
	p.showFile()
	p.find = finder{open: true, goTo: true, field: p.findField("go to line", "")}
	p.input.Blur()
	return p.find.field.Focus()
}

// goLine brings the line typed in sight.
func (p *Card) goLine() {
	n, err := strconv.Atoi(strings.TrimSpace(p.find.field.Value()))
	if err != nil || n < 1 {
		return
	}
	if p.editing {
		n = min(n, len(p.doc.lines))
		p.doc.move(pos{n - 1, 0}, false)
		p.skip = 0
		p.at, p.follow = max(n-1-p.areas().code.H/3, 0), true
		return
	}
	n = min(n, len(p.lines))
	p.goTo, p.above = n, -1
}

// intoWith has the keys go to the field of what to put, or back.
func (p *Card) intoWith(with bool) tea.Cmd {
	p.find.inWith = with
	if with {
		p.find.field.Blur()
		return p.find.with.Focus()
	}
	p.find.with.Blur()
	return p.find.field.Focus()
}

// replaceOne puts what was typed in place of the one selected, and goes to the
// next.
func (p *Card) replaceOne() {
	p.refresh()
	if !p.editing || p.find.at >= len(p.find.found) {
		return
	}
	m, n := p.find.found[p.find.at], len([]rune(p.find.field.Value()))
	p.doc.edit(pos(m), pos{m.line, m.col + n}, termsafe.Clean(p.find.with.Value()))
	p.touched()
	p.lookUp()
}

// replaceAll does it for every one found, all undone at once.
func (p *Card) replaceAll() {
	p.refresh()
	if !p.editing || len(p.find.found) == 0 {
		return
	}
	n := len(p.find.found)
	p.doc.replaceAll(p.find.found, len([]rune(p.find.field.Value())), termsafe.Clean(p.find.with.Value()))
	p.touched()
	p.lookUp()
	p.said = fmt.Sprintf("%d replaced  ·  ctrl+z undoes them all", n)
}

// closeFind gives the keys back.
func (p *Card) closeFind() tea.Cmd {
	p.find = finder{}
	return p.input.Focus()
}

// showFile gives the card to the file where it shows the list alone.
func (p *Card) showFile() {
	p.leavePreview()
	if p.areas().title.W == 0 {
		p.read = true
	}
}

// text is the lines searched.
func (p *Card) text() [][]rune {
	if p.editing {
		return p.doc.lines
	}
	lines := make([][]rune, len(p.raw))
	for i, line := range p.raw {
		lines[i] = []rune(line)
	}
	return lines
}

// matches are the places of query in lines, whatever the case.
func matches(lines [][]rune, query []rune) (all []match) {
	n := len(query)
	if n == 0 {
		return nil
	}
	same := func(a, b rune) bool { return unicode.ToLower(a) == unicode.ToLower(b) }
	for i, line := range lines {
		for col := 0; col+n <= len(line) && len(all) < maxFoundInFile; col++ {
			if slices.EqualFunc(line[col:col+n], query, same) {
				all = append(all, match{i, col})
				col += n - 1
			}
		}
	}
	return all
}

// lookUp looks for what is typed and selects the first from where the user is.
func (p *Card) lookUp() {
	if p.refresh() {
		p.goFound()
	}
}

// refresh finds the matches again if what is searched for or the text changed,
// and reports whether it did. What acts on a match calls it first: a place kept
// from before may not exist anymore.
func (p *Card) refresh() bool {
	if !p.find.open || p.find.goTo {
		return false
	}
	of := fmt.Sprint(p.find.field.Value(), "\x00", p.path, p.seen, len(p.raw))
	if p.editing {
		of = fmt.Sprintf("%s\x00%s %p %d", p.find.field.Value(), p.path, p.doc, p.doc.version)
	}
	if of == p.find.of {
		return false
	}
	p.find.of = of
	p.find.found = matches(p.text(), []rune(p.find.field.Value()))
	var from pos
	switch {
	case p.editing:
		from, _, _ = p.doc.span()
	case p.at < len(p.wrapped) && p.at >= 0:
		from.line = p.wrapped[p.at].line - 1
	}
	p.find.at = max(slices.IndexFunc(p.find.found, func(m match) bool { return !pos(m).before(from) }), 0)
	return true
}

// step goes to the match by places from the one selected, around the file.
func (p *Card) step(by int) {
	p.refresh()
	if n := len(p.find.found); n > 0 {
		p.find.at = (p.find.at + by + n) % n
		p.goFound()
	}
}

// goFound selects the match and brings it in sight.
func (p *Card) goFound() {
	if p.find.at >= len(p.find.found) {
		if !p.editing {
			p.pick = selection{}
		}
		return
	}
	m, n := p.find.found[p.find.at], len([]rune(p.find.field.Value()))
	if p.editing {
		p.doc.move(pos(m), false)
		p.doc.move(pos{m.line, m.col + n}, true)
		p.follow = true
		return
	}
	line := []rune(p.raw[m.line])
	x, w := cells(line[:m.col]), cells(line[m.col:m.col+n])
	p.pick = selection{from: spot{m.line, x}, to: spot{m.line, x + w - 1}, moved: true}
	p.goTo, p.above, p.mark = m.line+1, -1, 0
}

// findKey takes the keys while the search is typed.
func (p *Card) findKey(msg tea.KeyPressMsg) tea.Cmd {
	switch key := msg.String(); key {
	case "esc", "ctrl+q":
		return p.closeFind()
	case "ctrl+h":
		return p.openReplace()
	case "ctrl+g":
		return p.openGoTo()
	case "tab", "shift+tab":
		if p.find.replacing {
			return p.intoWith(!p.find.inWith)
		}
		return nil
	case "alt+enter":
		p.replaceAll()
		return nil
	case "ctrl+z", "ctrl+y":
		if p.editing {
			return p.editKey(msg)
		}
		return nil
	case "enter", "down":
		switch {
		case p.find.goTo:
			return p.closeFind()
		case p.find.inWith && key == "enter":
			p.replaceOne()
		default:
			p.step(1)
		}
		return nil
	case "shift+enter", "up":
		p.step(-1)
		return nil
	case "ctrl+s":
		if p.editing {
			p.save()
		} else {
			p.saveDraft()
		}
		return nil
	}
	return p.findType(msg)
}

// findType hands a message to the field, and searches for what it changed.
func (p *Card) findType(msg tea.Msg) (cmd tea.Cmd) {
	if p.find.inWith {
		p.find.with, cmd = p.find.with.Update(msg)
		return cmd
	}
	before := p.find.field.Value()
	p.find.field, cmd = p.find.field.Update(msg)
	if p.find.goTo {
		if p.find.field.Value() != before {
			p.goLine()
		}
		return cmd
	}
	p.lookUp()
	return cmd
}

// placeTop puts the search and the way to the next change at the right of the
// name of the file.
func (p *Card) placeTop(a *peekAreas) {
	r, ok := p.current()
	if !ok || r.dir || a.title.W == 0 || len(p.raw) == 0 {
		return
	}
	quietly := func(do func()) func() tea.Cmd {
		return func() tea.Cmd { do(); return nil }
	}
	var all []action
	switch {
	case p.find.open && p.find.goTo:
		all = []action{{label: " × ", do: p.closeFind}}
	case p.find.open:
		all = []action{
			{label: " ↑ ", key: "shift+enter", do: quietly(func() { p.step(-1) })},
			{label: " ↓ ", key: "enter", do: quietly(func() { p.step(1) })},
			{label: " × ", key: "esc", do: p.closeFind},
		}
	default:
		if p.draft() != nil {
			all = append(all, action{label: " ↓ next change ", do: quietly(p.nextChange)})
		}
		all = append(all, action{label: " " + p.host.Look().Icons.Find + " find ", key: "ctrl+f", do: p.openFind})
	}
	all = append(all, p.modeButtons()...)
	const name = 16
	right := a.title.X + a.title.W - 1
	room := a.title.W - name
	for i := len(all) - 1; i >= 0; i-- {
		n := ansi.StringWidth(all[i].label)
		if room -= n + 1; room < 0 {
			break
		}
		right -= n
		all[i].at = ui.Rect{X: right, Y: a.title.Y, W: n, H: 1}
		right--
		a.actions = append(a.actions, all[i])
	}
	if p.find.open {
		if w := min(fieldWidth+len(countWidth), right-a.title.X-4); w > 8 {
			a.find = ui.Rect{X: right - w, Y: a.title.Y, W: w, H: 1}
		}
	}
	p.placeReplace(a)
}

// placeReplace puts the field and the buttons of replacing on the rule under
// the title.
func (p *Card) placeReplace(a *peekAreas) {
	if !p.find.open || !p.find.replacing {
		return
	}
	quietly := func(do func()) func() tea.Cmd {
		return func() tea.Cmd { do(); return nil }
	}
	x, y, end := a.title.X+1, a.title.Y+1, a.title.X+a.title.W
	a.with = ui.Rect{X: x, Y: y, W: min(fieldWidth, end-x), H: 1}
	x += a.with.W + 1
	for _, b := range []action{
		{label: " replace ", key: "enter", do: quietly(p.replaceOne)},
		{label: " replace all ", key: "alt+enter", do: quietly(p.replaceAll)},
	} {
		if n := ansi.StringWidth(b.label); x+n <= end {
			b.at = ui.Rect{X: x, Y: y, W: n, H: 1}
			a.actions = append(a.actions, b)
			x += n + 1
		}
	}
}

const countWidth = " 9999/9999"

// topRight draws what placeTop put, and returns it with its width.
func (p *Card) topRight(a peekAreas) (string, int) {
	left := a.title.X + a.title.W
	if a.find.W > 0 {
		left = a.find.X
	}
	var buttons []action
	for _, b := range a.actions {
		if b.at.Y == a.title.Y {
			left = min(left, b.at.X)
			buttons = append(buttons, b)
		}
	}
	slices.SortFunc(buttons, func(x, y action) int { return x.at.X - y.at.X })
	width := a.title.X + a.title.W - left
	s, x := "", left
	if a.find.W > 0 {
		count := ""
		switch {
		case len(p.find.found) > 0:
			count = fmt.Sprintf(" %d/%d", p.find.at+1, len(p.find.found))
		case !p.find.goTo && p.find.field.Value() != "":
			count = " none"
		}
		field := ui.Line(p.find.field.View(), max(a.find.W-ansi.StringWidth(count), 0), nil)
		s += field + ui.Paint(theme.Amber).Render(count)
		x += a.find.W
	}
	for _, b := range buttons {
		fg, fill := theme.Lavender, ui.Selected
		if b.main || p.host.Look().Hovered(b.at) {
			fg, fill = theme.Bright, theme.Purple
		}
		s += strings.Repeat(" ", max(b.at.X-x, 0)) + p.host.Look().Pill(b.label, fg, fill)
		x = b.at.X + b.at.W
	}
	return ui.Line(s, width, nil), width
}

// lit is the fill of what was found and is not selected.
var lit = lipgloss.Color("#6b5a2a")

// light marks on a piece of a line what was found: text is what is on screen of
// the runes from one to another, of the line n.
func (p *Card) light(text string, line []rune, n, from, to int) string {
	if !p.find.open || len(p.find.found) == 0 {
		return text
	}
	size := len([]rune(p.find.field.Value()))
	first, _ := slices.BinarySearchFunc(p.find.found, n, func(m match, n int) int { return m.line - n })
	for i := first; i < len(p.find.found) && p.find.found[i].line == n; i++ {
		m := p.find.found[i]
		a, b := max(m.col, from), min(m.col+size, to, len(line))
		if i == p.find.at || a >= b {
			continue // the one selected shows as the selection
		}
		text = lightCells(text, cells(line[from:a]), cells(line[from:b]))
	}
	return text
}

// lightCells lights the cells from x up to y of a row.
func lightCells(text string, x, y int) string {
	return ansi.Truncate(text, x, "") + ansi.ResetStyle +
		ui.Ink(theme.Bright, lit).Render(ansi.Strip(ansi.Cut(text, x, y))) + ansi.TruncateLeft(text, y, "")
}
