// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins/term"
)

// An editor of the terminal runs inside the card. Closing the card leaves it
// running, so that a stray click loses nothing; ctrl+q goes back to the list,
// and the button to a tab moves it there as it is.

// editing is an editor running in the card.
type editing struct {
	*term.Term
	path string // of the file
}

// Embed shows the program that edits file.
func (p *Card) Embed(argv []string, dir, file string) {
	e := &editing{term.Start(p.host, argv, dir, filepath.Base(file)), file}
	p.plugin.editors[file] = e
	p.plugin.showing = e
}

// edited reports whether an editor of the file is running.
func (p *Card) edited(path string) bool {
	e := p.plugin.editors[path]
	return e != nil && !e.Exited()
}

// askEditor goes back to the editor of the file marked, if one is running, and
// else lets the user choose what to open it with.
func (p *Card) askEditor() tea.Cmd {
	r, ok := p.current()
	if !ok || r.dir {
		return nil
	}
	if p.edited(r.path) {
		p.plugin.showing = p.plugin.editors[r.path]
		p.plugin.showing.Fit()
		return nil
	}
	return p.host.Edit(r.path, r.line, p.root)
}

// forget drops an editor from those kept.
func (p *Card) forget(e *editing) {
	if p.plugin.editors[e.path] == e {
		delete(p.plugin.editors, e.path)
	}
	if p.plugin.showing == e {
		p.plugin.showing = nil
	}
}

// leave goes back to the list, and reads again the file that may have changed.
func (p *Card) leave() {
	e := p.plugin.showing
	p.plugin.showing = nil
	if e != nil && e.Exited() {
		p.forget(e)
		e.Stop()
	}
	p.path = "" // read it anew
	p.markRow(p.sel, 1)
}

// around acts on what was asked around the editor.
func (p *Card) around(a term.Action) {
	switch e := p.plugin.showing; a {
	case term.Back:
		p.leave()
	case term.ToTab:
		p.forget(e)
		e.Keep()
	case term.Close:
		p.host.Close()
	}
}

// Cursor is that of the editor in sight, on the screen.
func (p *Card) Cursor() (x, y int, ok bool) {
	if e := p.plugin.showing; e != nil {
		return e.Cursor()
	}
	return 0, 0, false
}
