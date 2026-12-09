// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package changes

import (
	"errors"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes/gitrepo"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// Changes is a card over the screen to review what changed in the project's
// repository, choose what to commit, and send it: the changed files and the
// history on one side, the diff of the one marked on the other.

// Where the keys go.
const (
	changesList = iota
	changesDiff
	changesMessage
)

// Card is the one of changes, while it is open.
type Card struct {
	host   plugins.Host
	plugin *Plugin
	dir    string // the folder of the project
	repo   gitrepo.State
	graph  [][]gitrepo.Cell     // the lines left of each commit of the history
	err    string               // why there is no repository to show
	unsafe *gitrepo.UnsafeError // the config of the repository names programs

	pick  *picker  // the branches, while they are shown
	alert ui.Alert // why something failed, in the middle of the card until a key is pressed
	ready bool
	busy  string // what git is doing for the user
	focus int
	sel   int // a file, or a commit after the files
	hunk  int
	// Each block of the list, the files and the history, scrolls on its own.
	filesTop, logTop       int
	diffGen                int       // counts the diffs read, so that what was made of one is kept until the next
	rows                   []diffRow // the rows of the diff in sight, made once
	rowsFor                rowsKey
	paneFiles, paneLog     ui.Rect    // where each is drawn, for the wheel
	scrollFiles, scrollLog listScroll // what each scrolls through, for its scrollbar
	bar                    ui.Scrollbar
	barOf                  int  // the row the held bar starts at: which block it is
	filesWant              int  // the rows the user dragged the files block to; 0 leaves it to the card
	dragging               bool // the divider is held
	diffTop                int
	follow                 bool // the marked hunk is still to be brought in sight
	input                  textinput.Model

	shown    string // the entry the diff is of
	shownSel int    // the one marked when the list was last drawn
	diff     []gitrepo.Diff

	ask   string // a question that waits for y
	yes   func() tea.Cmd
	said  string
	warn  string // said over the diff, by the button that was clicked
	zones []changesZone
}

// changesZone is a place of the card that takes a click.
type changesZone struct {
	at ui.Rect
	do func() tea.Cmd
}

type (
	changesReadMsg struct {
		repo gitrepo.State
		err  error
	}
	changesDiffMsg struct {
		key  string
		diff []gitrepo.Diff
	}
	changesDoneMsg struct {
		said string
		err  error
		// committed empties the message.
		committed bool
	}
)

// Update takes the keys, the mouse and what git answered.
func (c *Card) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return c.onKey(msg)
	case tea.MouseMsg:
		return c.onMouse(msg)
	case tea.WindowSizeMsg:
	case changesReadMsg:
		return c.take(msg)
	case branchesMsg:
		c.takeBranches(msg)
	case changesDiffMsg:
		if c.key() == msg.key {
			if c.shown != msg.key {
				c.hunk, c.diffTop = 0, 0
			}
			c.shown, c.diff = msg.key, msg.diff
			c.diffGen++
			c.hunk = max(min(c.hunk, c.hunks()-1), 0)
		}
	case changesDoneMsg:
		c.busy, c.said = "", msg.said
		if msg.err != nil {
			var unsafe *gitrepo.UnsafeError
			if errors.Is(msg.err, gitrepo.ErrConflicts) {
				c.said = "Merge stopped on conflicts: solve the files, mark them and commit, or abort the merge."
			} else if errors.As(msg.err, &unsafe) {
				c.unsafe = unsafe
				c.said = ui.OneLine(msg.err.Error()) + " Press t to trust it."
			} else {
				c.said = ""
				c.alert.Show("Git did not do that", whatFailed(msg.err))
			}
		} else if msg.committed {
			c.input.SetValue("")
			c.focusOn(changesList)
		}
		return tea.Batch(c.read(), c.afterDone(msg.err != nil && !errors.Is(msg.err, gitrepo.ErrConflicts)))
	default:
		return c.edit(msg)
	}
	return nil
}

// Closed has the number on the button read again.
func (c *Card) Closed() { c.plugin.count.read = time.Time{} }

// read reads the repository again.
func (c *Card) read() tea.Cmd {
	dir := c.dir
	return plugins.Reply(c, func() tea.Msg {
		repo, err := gitrepo.Read(dir)
		return changesReadMsg{repo, err}
	})
}
