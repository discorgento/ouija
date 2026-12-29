// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// openPicked hands what is marked, or the folder it is in, to the system's app.
func (p *Card) openPicked(folder bool) {
	r, ok := p.current()
	if !ok {
		return
	}
	path := r.path
	if folder && !r.dir {
		path = filepath.Dir(path)
	}
	p.said = p.host.OpenOutside(path)
}

// enter goes into the folder marked. A file shows beside the list, and only
// where there is no room for that does it take the card.
func (p *Card) enter() {
	r, ok := p.current()
	switch {
	case !ok:
	case r.head != nil:
		p.fold()
	case r.up:
		p.up()
	case r.dir && r.tree: // a folder of the tree opens in place
		p.toggle()
	case r.dir:
		p.listFolder(r.path)
	case p.areas().code.W == 0, hasPreview(r.path) && p.content == nil:
		p.read = true // a file with a preview takes the card, in the way it was last seen
	}
}

// key takes the keys while the card is open.
func (p *Card) key(msg tea.KeyPressMsg) tea.Cmd {
	msg.Mod &^= ui.LockMods
	page := max(p.areas().code.H-1, 1)
	if p.read && p.previewing() && p.previewKeys(msg.String()) { // with the list, the arrows go through it
		return nil
	}
	switch key := msg.String(); {
	case key == "ctrl+a" && p.showsPreview() && p.pv.doc != nil && !p.editing:
		p.previewSelectAll()
	case key == "esc" && p.read:
		p.read = false
	case key == "esc" && p.content != nil:
		return p.closeContent()
	case key == "esc", key == "ctrl+q":
		p.host.Close()
	case key == "ctrl+c":
		return p.copyOut()
	case key == "ctrl+a" && len(p.raw) > 0:
		p.selectAll()
	case key == "ctrl+s":
		p.saveDraft()
	case key == "ctrl+h":
		return p.openReplace()
	case key == "ctrl+g":
		return p.openGoTo()
	case key == "ctrl+e":
		p.startEdit()
	case key == "ctrl+o":
		return p.askEditor()
	case key == "enter": // what is marked goes to the agent
		if r, ok := p.current(); ok && r.up {
			p.up()
		} else {
			p.tellAgent()
		}
	case key == "pgup":
		p.at -= page
	case key == "pgdown":
		p.at += page
	case p.read:
		switch key {
		case "up", "k":
			p.at--
		case "down", "j":
			p.at++
		case "space":
			p.at += page
		case "home", "g":
			p.at = 0
		case "end", "G":
			p.at = len(p.wrapped)
		case "q", "left", "backspace":
			p.read = false
		}
	case key == "up", key == "ctrl+p":
		p.markRow(p.sel-1, -1)
	case key == "down", key == "ctrl+n":
		p.markRow(p.sel+1, 1)
	case (key == "left" || key == "right") && p.treeKey(key):
	case (key == "left" || key == "right") && p.content != nil && p.foldKey(key):
	case key == "tab":
		if r, ok := p.current(); ok && r.dir && r.tree { // into the folder, as a path typed: the tree opens by click and →
			p.listFolder(r.path)
		} else {
			p.enter()
		}
	case key == "right" && p.atFolder():
		p.enter()
	case (key == "left" || key == "backspace" && strings.HasSuffix(filepath.ToSlash(p.input.Value()), "/")) && p.atFolder():
		p.up()
	default:
		return p.edit(msg)
	}
	return nil
}

// atFolder reports whether the arrows move among folders: with nothing typed
// that they would move over.
func (p *Card) atFolder() bool {
	value := filepath.ToSlash(p.input.Value())
	return p.content == nil && p.input.Position() == len([]rune(value)) && (value == "" || strings.HasSuffix(value, "/"))
}

// edit hands a message to the field, and lists again for what it changed.
func (p *Card) edit(msg tea.Msg) (cmd tea.Cmd) {
	before := p.input.Value()
	p.input, cmd = p.input.Update(msg)
	if p.input.Value() != before {
		p.read = false
		if p.content != nil {
			return tea.Batch(cmd, p.typedContent(false))
		}
		p.list()
	}
	return cmd
}

// markLine marks the line clicked, on that row of the file in sight, or takes
// the mark off the one that has it.
func (p *Card) markLine(row int) {
	r, ok := p.current()
	if n := p.at + row; ok && !r.dir && n < len(p.wrapped) {
		if line := p.wrapped[n].line; line != p.mark {
			p.mark = line
		} else {
			p.mark = 0
		}
	}
}

// tellAgent types where the file or folder marked is, with the line marked, into
// the agent of the tab, for the user to ask about it. Nothing is submitted: that
// Enter is theirs.
func (p *Card) tellAgent() {
	r, ok := p.current()
	if !ok || r.up {
		return
	}
	first, last := 0, 0
	if !r.dir {
		first, last = p.sendLines()
	}
	if first > 0 && p.draft() != nil { // the agent reads the file on disk
		p.said = "Save it first, so that the lines are the same for the agent."
		return
	}
	if why := p.host.Send(r.path, r.dir, first, last); why != "" {
		p.said = why
	}
}

// sendLines are the lines of the file shown that go to the agent, from 1: those
// selected, in the text or in the preview, or else the one marked, or the one of
// the cursor in the editor. first is 0 for none: the whole file.
func (p *Card) sendLines() (first, last int) {
	switch {
	case p.editing:
		from, to, ok := p.doc.span()
		if !ok {
			return p.doc.cur.line + 1, p.doc.cur.line + 1
		}
		if to.col == 0 && to.line > from.line { // a selection that ends where a line starts does not take it
			to.line--
		}
		return from.line + 1, to.line + 1
	case p.showsPreview():
		if from, to, ok := p.pv.pick.span(); ok && p.pv.doc != nil {
			if first, last := p.pv.doc.linesOf(from.line, to.line); first > 0 {
				return first, last
			}
		}
	default:
		if from, to, ok := p.pick.span(); ok {
			return from.line + 1, to.line + 1
		}
	}
	return p.mark, p.mark
}

// sendLabel is the button that sends those lines.
func sendLabel(first, last int) string {
	switch {
	case first <= 0:
		return " ↵ send file "
	case last > first:
		return fmt.Sprintf(" ↵ send lines %d-%d ", first, last)
	}
	return fmt.Sprintf(" ↵ send line %d ", first)
}

// mouse acts on the card; a click away from it closes it.
func (p *Card) mouse(msg tea.MouseMsg) tea.Cmd {
	m, a := msg.Mouse(), p.areas()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		by := 0
		switch m.Button {
		case tea.MouseWheelUp:
			by = -3
		case tea.MouseWheelDown:
			by = 3
		}
		switch {
		case a.list.Has(m.X, m.Y):
			p.top = max(min(p.top+by, len(p.items)-a.list.H), 0)
		case p.showsPreview() && p.previewArea(a).Has(m.X, m.Y):
			p.pv.top = max(p.pv.top+by, 0)
		case a.code.Has(m.X, m.Y):
			p.scrollBy(by)
		}
	case tea.MouseMotionMsg:
		switch left := m.Button == tea.MouseLeft; {
		case p.bar.Held() && left:
			p.pull(a, m)
		case p.pv.pick.held && left:
			p.previewDrag(p.previewArea(a), m)
		case p.editing && p.held && left:
			p.edDrag(m)
		case p.pick.held && left:
			p.drag(m)
		default:
			p.plugin.side.Move(m, a.list)
		}
	case tea.MouseReleaseMsg:
		p.plugin.side.Release()
		p.held, p.pick.held, p.pv.pick.held = false, false, false
		p.bar.Release()
	case tea.MouseClickMsg:
		if m.Button != tea.MouseLeft {
			return nil
		}
		if !(p.showsPreview() && p.previewArea(a).Has(m.X, m.Y)) { // what was picked there is not what copy is of
			p.pv.pick = selection{}
		}
		for _, b := range a.actions {
			if b.at.Has(m.X, m.Y) {
				if strings.TrimSpace(b.label) != "discard" {
					p.discarding = false
				}
				return b.do()
			}
		}
		switch {
		case p.grab(a, m):
		case a.find.Has(m.X, m.Y):
			if p.find.replacing {
				return p.intoWith(false)
			}
		case a.with.Has(m.X, m.Y):
			return p.intoWith(true)
		case p.plugin.side.Take(m, a.list, a.title):
		case !a.card.Has(m.X, m.Y), a.close.Has(m.X, m.Y):
			p.host.Close()
		case a.back.Has(m.X, m.Y):
			if p.editing {
				p.stopEdit()
			}
			p.read = false
		case p.showsPreview() && p.previewArea(a).Has(m.X, m.Y):
			p.previewPress(p.previewArea(a), m)
		case a.code.Has(m.X, m.Y):
			if p.editing {
				p.edPress(m)
			} else {
				p.press(m)
			}
		case a.list.Has(m.X, m.Y):
			i := p.top + m.Y - a.list.Y
			if i >= len(p.items) || p.items[i].heading != "" {
				return nil
			}
			p.markRow(i, 1)
			p.enter() // a folder opens at once
		}
	}
	return nil
}

// Hand reports whether the cell at x, y is clicked on while it is open.
func (p *Card) Hand(x, y int) bool {
	if e := p.plugin.showing; e != nil {
		return e.Hand(x, y)
	}
	a := p.areas()
	i := p.top + y - a.list.Y
	return p.onBar(a, x, y) || p.plugin.side.On(a.list, a.title, x, y) || a.close.Has(x, y) || a.back.Has(x, y) || slices.ContainsFunc(a.actions, func(b action) bool { return b.at.Has(x, y) }) ||
		a.list.Has(x, y) && i < len(p.items) && p.items[i].heading == ""
}
