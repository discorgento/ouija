// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package changes

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes/gitrepo"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// askTrust asks before git is used in a repository whose config names programs.
func (c *Card) askTrust() {
	if c.unsafe == nil {
		return
	}
	c.ask = "Trust " + ui.OneLine(strings.Join(c.unsafe.Keys, ", ")) + " here, until ouija closes? Git will run them."
	dir := c.dir
	c.yes = func() tea.Cmd {
		gitrepo.Trust(dir)
		return c.read()
	}
}

// take replaces what the card shows, keeping marked what was.
func (c *Card) take(msg changesReadMsg) tea.Cmd {
	c.ready = true
	if msg.err != nil {
		c.err, c.unsafe = ui.OneLine(msg.err.Error()), nil
		var unsafe *gitrepo.UnsafeError
		if errors.As(msg.err, &unsafe) {
			c.unsafe = unsafe
			c.err += " Press t to trust it."
		}
		return nil
	}
	path, hash := "", ""
	if f, ok := c.file(); ok {
		path = f.Path
	}
	if l, ok := c.commit(); ok {
		hash = l.Hash
	}
	c.repo, c.err = msg.repo, ""
	c.graph, _ = gitrepo.Graph(c.repo.Log, maxLanes)
	if i := slices.IndexFunc(c.repo.Files, func(f gitrepo.File) bool { return f.Path == path }); path != "" && i >= 0 {
		c.sel = i
	} else if i := slices.IndexFunc(c.repo.Log, func(l gitrepo.Commit) bool { return l.Hash == hash }); hash != "" && i >= 0 {
		c.sel = len(c.repo.Files) + i
	}
	c.sel = max(min(c.sel, c.entries()-1), 0)
	return c.load()
}

func (c *Card) entries() int { return len(c.repo.Files) + len(c.repo.Log) }

func (c *Card) file() (gitrepo.File, bool) {
	if c.sel >= 0 && c.sel < len(c.repo.Files) {
		return c.repo.Files[c.sel], true
	}
	return gitrepo.File{}, false
}

func (c *Card) commit() (gitrepo.Commit, bool) {
	if i := c.sel - len(c.repo.Files); i >= 0 && i < len(c.repo.Log) {
		return c.repo.Log[i], true
	}
	return gitrepo.Commit{}, false
}

// key names the entry marked.
func (c *Card) key() string {
	if f, ok := c.file(); ok {
		return "file " + f.Path
	}
	if l, ok := c.commit(); ok {
		return "commit " + l.Hash
	}
	return ""
}

// load reads the diff of the entry marked.
func (c *Card) load() tea.Cmd {
	key, root := c.key(), c.repo.Root
	if key == "" {
		c.shown, c.diff = "", nil
		c.diffGen++
		return nil
	}
	f, isFile := c.file()
	l, _ := c.commit()
	return plugins.Reply(c, func() tea.Msg {
		if isFile {
			return changesDiffMsg{key, []gitrepo.Diff{gitrepo.Change(root, f)}}
		}
		diff, err := gitrepo.Show(root, l.Hash)
		if err != nil {
			diff = []gitrepo.Diff{{Note: err.Error()}}
		}
		return changesDiffMsg{key, diff}
	})
}

// hunks is how many the marked file has to act on.
func (c *Card) hunks() int {
	if _, ok := c.file(); !ok || c.shown != c.key() || len(c.diff) == 0 {
		return 0
	}
	return len(c.diff[0].Hunks)
}

func (c *Card) current() (gitrepo.Hunk, bool) {
	if c.hunk < c.hunks() {
		return c.diff[0].Hunks[c.hunk], true
	}
	return gitrepo.Hunk{}, false
}

func (c *Card) selectEntry(i int) tea.Cmd {
	i = max(min(i, c.entries()-1), 0)
	if i == c.sel {
		return nil
	}
	c.sel, c.hunk, c.diffTop = i, 0, 0
	return c.load()
}

func (c *Card) focusOn(f int) {
	c.focus = f
	if f == changesMessage {
		c.input.Focus()
	} else {
		c.input.Blur()
	}
}

// do runs a git command for the user, one at a time.
func (c *Card) do(busy, said string, committed bool, run func() error) tea.Cmd {
	if c.busy != "" {
		return nil
	}
	c.busy, c.said = busy, ""
	return plugins.Reply(c, func() tea.Msg { return changesDoneMsg{said, run(), committed} })
}

func (c *Card) toggleFile(i int) tea.Cmd {
	if i < 0 || i >= len(c.repo.Files) {
		return nil
	}
	f, root := c.repo.Files[i], c.repo.Root
	_, all := f.Marked()
	return c.do("Marking…", "", false, func() error { return gitrepo.Mark(root, f, !all) })
}

func (c *Card) toggleHunk() tea.Cmd {
	f, ok := c.file()
	h, found := c.current()
	if !ok || !found {
		return nil
	}
	root := c.repo.Root
	return c.do("Marking…", "", false, func() error { return gitrepo.MarkHunk(root, f, h) })
}

// toggleAll marks every file, or none once all are.
func (c *Card) toggleAll() tea.Cmd {
	every := true
	for _, f := range c.repo.Files {
		if _, all := f.Marked(); !all && !f.Conflicted() {
			every = false
		}
	}
	files, root := slices.Clone(c.repo.Files), c.repo.Root
	return c.do("Marking…", "", false, func() error {
		var failed error
		for _, f := range files {
			if !f.Conflicted() {
				failed = errors.Join(failed, gitrepo.Mark(root, f, !every))
			}
		}
		return failed
	})
}

// staged is how many files the next commit takes.
func (c *Card) staged() (n int) {
	for _, f := range c.repo.Files {
		if some, _ := f.Marked(); some {
			n++
		}
	}
	return n
}

func (c *Card) doCommit() tea.Cmd {
	message, n := strings.TrimSpace(c.input.Value()), c.staged()
	switch {
	case n == 0:
		c.said = "Nothing is marked: space marks a file or a part of it."
		return nil
	case message == "":
		c.said = "Write a message first."
		c.focusOn(changesMessage)
		return nil
	}
	root := c.repo.Root
	return c.do("Committing…", fmt.Sprintf("Committed %d %s.", n, plural(n, "file")), true, func() error {
		return gitrepo.Record(root, message)
	})
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// askDiscard asks before the hunk, from the diff, or the whole file is lost.
func (c *Card) askDiscard() {
	f, ok := c.file()
	if !ok || c.busy != "" {
		return
	}
	root := c.repo.Root
	h, found := c.current()
	if c.focus == changesDiff && found && h.Alone() && c.hunks() > 1 {
		c.ask = "Discard this part of " + ui.OneLine(filepath.Base(f.Path)) + "? It cannot be undone."
		c.yes = func() tea.Cmd {
			return c.do("Discarding…", "Discarded.", false, func() error { return gitrepo.DiscardHunk(root, f, h) })
		}
		return
	}
	c.ask = "Discard all changes of " + ui.OneLine(filepath.Base(f.Path)) + "? It cannot be undone."
	if f.Untracked() || f.Staged == 'A' {
		c.ask = "Delete the new file " + ui.OneLine(filepath.Base(f.Path)) + "? It cannot be undone."
	}
	c.yes = func() tea.Cmd {
		return c.do("Discarding…", "Discarded.", false, func() error { return gitrepo.Discard(root, f) })
	}
}

func (c *Card) doPull() tea.Cmd {
	root := c.repo.Root
	return c.do("Pulling…", "Up to date.", false, func() error { return gitrepo.Pull(root) })
}

func (c *Card) doPush() tea.Cmd {
	root, branch, upstream := c.repo.Root, c.repo.Branch, c.repo.Upstream
	if upstream && c.repo.Ahead == 0 {
		c.said = "Nothing to push."
		return nil
	}
	return c.do("Pushing…", "Pushed.", false, func() error { return gitrepo.Push(root, branch, upstream) })
}
