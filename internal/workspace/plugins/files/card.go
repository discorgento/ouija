// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"context"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/engine"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The bounds of what is read.
const (
	maxRead    = 1 << 20   // bytes of a file that are shown
	maxColored = 256 << 10 // and highlighted
	maxEntries = 2000      // of a folder
	maxTried   = 300       // names of the terminal looked for as files
)

// Peek is a card over the screen to look at a file and leave: a field that
// finds it, the files the terminal just named first, and the file beside them.
// The terminals under it keep their size, and esc gives the keys back.

const (
	maxIndexed  = 20000 // files of a project that are searched
	maxFound    = 200   // matches listed
	maxMentions = 8     // files of the terminal listed
	scanLines   = 1500  // of its output, looked in for them
	indexFor    = 3 * time.Second
)

// Card is the one of files, while it is open.
type Card struct {
	plugin *Plugin
	host   plugins.Host
	input  textinput.Model
	root   string // the folder of the project
	dir    string // that of the terminal, which its paths may start from
	index  []string
	ready  bool // the index is in

	output []string  // what the terminal showed when it opened
	items  []peekRow // the list
	sel    int       // the one marked
	top    int       // the first row of the list in sight
	read   bool      // the file has the whole card
	said   string    // what opening it outside came to
	// shownSel is the one marked when the list was last drawn.
	shownSel int

	bar   ui.Scrollbar // of the list and of the file
	barOf int          // which of them it holds

	discarding bool  // discard was clicked once
	unlisted   bool  // the index came while editing: the list is to be made
	flushing   bool  // the drafts are to be written in a moment
	seen       stamp // the writing of the file shown
	find       finder

	drawn drawing

	content    *contentSearch // the search of the text of the files, or nil
	contentGen int            // of the last one asked
	lastTerm   string         // it searched for

	viewer       // the file marked
	editing bool // the keys go to it
	editor
	pv     previewPane
	sy     syncState             // where the two columns of the split were when last drawn
	colors map[string]coloredMsg // of those seen, by path
}

// peekRow is a row of the list: a file or a folder, or the heading of those
// under it.
type peekRow struct {
	heading string
	path    string
	line    int // the line the terminal named, or the one asked for
	dir     bool
	up      bool      // the way back to the folder above
	marks   []int     // the letters of the path that were found, by byte
	hit     *textHit  // a line found by the search of the text
	head    *textHead // the file over its lines
	note    bool      // a heading that says what a search left out
	gap     bool      // a blank row between two files
	tree    bool      // a row of the tree of the project (tree.go)
	depth   int       // of the tree: 0 for the root's
	open    bool      // a folder of the tree with its rows under it
}

// peekIndexMsg brings the files of a project.
type peekIndexMsg struct {
	root  string
	files []string
}

func indexFiles(root string) func() tea.Msg {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), indexFor)
		defer cancel()
		files, _ := engine.ProjectFiles(ctx, root, maxIndexed) // what it got in time
		return peekIndexMsg{root, files}
	}
}

// fit gives the field the room the card has for it.
func (p *Card) fit() {
	a := p.areas()
	p.input.SetWidth(max(a.card.W-8-ui.CloseWidth, 1))
	p.input.SetCursor(p.input.Position())
}

func (p *Card) indexed(msg peekIndexMsg) {
	if p.root == msg.root {
		p.index, p.ready = msg.files, true
		if p.content != nil { // the list is of what was found in them
			return
		}
		if p.editing { // the list must not move from under the user
			p.unlisted = true
			return
		}
		p.list()
	}
}

// Update takes the keys, the mouse and what the card asked for.
func (p *Card) Update(msg tea.Msg) tea.Cmd {
	p.drawn.still = false
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		p.discarding = false
		if e := p.plugin.showing; e != nil {
			p.around(e.Key(msg))
			return nil
		}
		msg.Mod &^= ui.LockMods
		switch {
		case msg.String() == "alt+m":
			return p.cycleMode()
		case msg.String() == "alt+z" && p.foldLabel() != "":
			return p.toggleFold()
		case (msg.String() == "alt+n" || msg.String() == "alt+p") && p.showsPreview() && len(p.pv.changes()) > 0:
			p.goChange(map[string]int{"alt+n": 1, "alt+p": -1}[msg.String()])
			return nil
		case msg.String() == "ctrl+t":
			return p.openContent()
		case msg.String() == "ctrl+f":
			return p.openFind()
		case p.find.open:
			return p.findKey(msg)
		case p.editing:
			return p.editKey(msg)
		}
		return p.key(msg)
	case tea.MouseMsg:
		if e := p.plugin.showing; e != nil {
			p.around(e.Mouse(msg))
			return nil
		}
		return p.mouse(msg)
	case tea.PasteMsg:
		if e := p.plugin.showing; e != nil {
			e.Paste(msg.Content)
			return nil
		}
		if p.find.open {
			return p.findType(msg)
		}
		if p.editing {
			p.put(msg.Content)
			return nil
		}
		return p.edit(msg)
	case tea.WindowSizeMsg:
		p.fit()
		if e := p.plugin.showing; e != nil {
			e.Fit()
		}
	case contentDueMsg:
		if p.content != nil && msg.gen == p.content.gen {
			return p.searchContent()
		}
	case contentFoundMsg:
		return p.foundContent(msg)
	case peekIndexMsg:
		p.indexed(msg)
	case flushMsg:
		p.flush()
	case coloredMsg:
		p.colorize(msg)
	case editColorsMsg:
		p.dyedText(msg)
	case previewMsg:
		return p.previewed(msg)
	case fadeMsg:
		return p.faded()
	case pasteMsg:
		if p.editing && p.doc == msg.d {
			p.put(msg.text)
		}
	default: // the field replies to itself, to paste and to blink its cursor
		if p.find.open {
			return p.findType(msg)
		}
		return p.edit(msg)
	}
	return nil
}

// Say shows what came of opening the file.
func (p *Card) Say(said string) { p.said, p.drawn.still = said, false }

// Query is what is typed in the field.
func (p *Card) Query() string { return p.input.Value() }

// Marked is the path of the row marked, or "".
func (p *Card) Marked() string {
	r, _ := p.current()
	return r.path
}
