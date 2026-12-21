// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package changes is the plugin of the toolbar to review what changed and commit.
package changes

import (
	"os/exec"
	"strconv"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes/gitrepo"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// countAge is how old the number on the button may get.
const countAge = 3 * time.Second

// Plugin is the button of changes, with how many files changed.
type Plugin struct {
	noGit bool       // there is no git to run
	side  ui.Divider // where the user dragged the line between the lists and the diff; kept while ouija runs
	count struct {
		dir     string
		n       int
		read    time.Time
		took    time.Duration // the last read: a slow repository is asked less
		reading bool
		waiting bool // another read is due
	}
}

type (
	countMsg struct {
		dir  string
		n    int
		took time.Duration
	}
	dueMsg struct{}
)

// New is the plugin.
func New() *Plugin {
	_, err := exec.LookPath("git")
	return &Plugin{noGit: err != nil}
}

// Info names it.
func (t *Plugin) Info() plugins.Info {
	needs := "a git repository"
	if t.noGit {
		needs = "git installed"
	}
	return plugins.Info{
		Name:   "changes",
		Icon:   func(i ui.Icons) string { return i.Changes },
		Letter: "g",
		Chord:  "alt+shift+g",
		Hint:   "Review and commit",
		Help:   "review and commit changes",
		Needs:  needs,
	}
}

// Available needs a repository.
func (*Plugin) Available(p plugins.Project) bool { return p.Branch != "" }

// Badge is how many files changed.
func (t *Plugin) Badge(p plugins.Project) string {
	if t.count.dir != p.Dir || t.count.n == 0 {
		return ""
	}
	return strconv.Itoa(t.count.n)
}

// Refresh keeps the number on the button true.
func (t *Plugin) Refresh(p plugins.Project) tea.Cmd {
	c := &t.count
	if c.reading || p.Branch == "" {
		return nil
	}
	age := max(countAge, 10*c.took)
	if c.dir == p.Dir && time.Since(c.read) < age {
		if c.waiting {
			return nil
		}
		c.waiting = true
		return tea.Tick(age, func(time.Time) tea.Msg { return plugins.Msg{To: t, Body: dueMsg{}} })
	}
	c.reading = true
	dir := p.Dir
	return plugins.Reply(t, func() tea.Msg {
		start := time.Now()
		n := gitrepo.Count(dir)
		return countMsg{dir, n, time.Since(start)}
	})
}

// Update takes the count.
func (t *Plugin) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case countMsg:
		t.count.dir, t.count.n, t.count.read, t.count.took, t.count.reading = msg.dir, msg.n, time.Now(), msg.took, false
	case dueMsg:
		t.count.waiting = false
	}
	return nil
}

// Open opens the card over the project.
func (t *Plugin) Open(host plugins.Host) (plugins.Card, tea.Cmd) {
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = "commit message"
	input.CharLimit = 500
	styles := input.Styles()
	styles.Focused.Text, styles.Blurred.Text = ui.Paint(theme.Bright), ui.Paint(theme.Silver)
	styles.Focused.Placeholder, styles.Blurred.Placeholder = ui.Paint(theme.Muted), ui.Paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)
	c := &Card{host: host, plugin: t, dir: host.Dir(), input: input}
	return c, c.read()
}
