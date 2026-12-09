// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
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
	case r.up:
		p.up()
	case r.dir:
		p.listFolder(r.path)
	case p.areas().code.W == 0:
		p.read = true
	}
}

// key takes the keys while the card is open.
func (p *Card) key(msg tea.KeyPressMsg) tea.Cmd {
	msg.Mod &^= ui.LockMods
	page := max(p.areas().code.H-1, 1)
	switch key := msg.String(); {
	case key == "esc" && p.read:
		p.read = false
	case key == "esc", key == "ctrl+q", key == "ctrl+c":
		p.host.Close()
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
	case key == "tab", key == "right" && p.atFolder():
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
	return p.input.Position() == len([]rune(value)) && (value == "" || strings.HasSuffix(value, "/"))
}

// edit hands a message to the field, and lists again for what it changed.
func (p *Card) edit(msg tea.Msg) (cmd tea.Cmd) {
	before := p.input.Value()
	p.input, cmd = p.input.Update(msg)
	if p.input.Value() != before {
		p.read = false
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
	if why := p.host.Send(r.path, r.dir, p.mark); why != "" {
		p.said = why
	}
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
		case a.code.Has(m.X, m.Y):
			p.at += by
		}
	case tea.MouseMotionMsg:
		p.plugin.side.Move(m, a.list)
	case tea.MouseReleaseMsg:
		p.plugin.side.Release()
	case tea.MouseClickMsg:
		if m.Button != tea.MouseLeft {
			return nil
		}
		switch {
		case p.plugin.side.Take(m, a.list, a.title):
		case !a.card.Has(m.X, m.Y), a.close.Has(m.X, m.Y):
			p.host.Close()
		case a.back.Has(m.X, m.Y):
			p.read = false
		case a.send.Has(m.X, m.Y):
			p.tellAgent()
		case a.open.Has(m.X, m.Y):
			return p.askEditor()
		case a.folder.Has(m.X, m.Y):
			p.openPicked(true)
		case a.code.Has(m.X, m.Y):
			p.markLine(m.Y - a.code.Y)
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
	return p.plugin.side.On(a.list, a.title, x, y) || a.close.Has(x, y) || a.back.Has(x, y) || a.send.Has(x, y) || a.open.Has(x, y) || a.folder.Has(x, y) ||
		a.list.Has(x, y) && i < len(p.items) && p.items[i].heading == ""
}
