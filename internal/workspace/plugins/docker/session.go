// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins/term"
)

// A shell in a container, or its logs followed, runs inside the card. Closing
// the card leaves it running, so that a stray click loses nothing; ctrl+q goes
// back to the list, and the button to a tab moves it there as it is.

// session is a program running in the card.
type session struct {
	*term.Term
	id   string // of the container
	logs bool   // else a shell
}

// enter shows the shell or the logs of the container marked, starting them if
// they are not running already.
func (c *Card) enter(logs bool) {
	one, ok := c.current()
	if err := allowed(context.Background()); ok && c.plugin.guarded && err != nil {
		c.alert.Show("Docker is not ready", err.Error())
		return
	}
	switch {
	case !ok:
		return
	case !logs && one.state != "running":
		c.said = one.short() + " is not running: space starts it."
		return
	}
	if !logs {
		if s := c.plugin.shells[one.id]; s != nil && !s.Exited() {
			c.plugin.showing = s
			s.Fit()
			return
		}
	}
	argv, title := shellArgv(one.id), "sh "+one.short()
	if logs {
		argv, title = followArgv(c.plugin.goos, one.id), "logs "+one.short()
	}
	s := &session{term.Start(c.host, argv, c.host.Dir(), title), one.id, logs}
	if !logs {
		c.plugin.shells[one.id] = s
	}
	c.plugin.showing = s
}

// forget drops a session from those kept.
func (c *Card) forget(s *session) {
	if c.plugin.shells[s.id] == s {
		delete(c.plugin.shells, s.id)
	}
	if c.plugin.showing == s {
		c.plugin.showing = nil
	}
}

// leave goes back to the list. A shell stays; logs can be asked for again.
func (c *Card) leave() tea.Cmd {
	s := c.plugin.showing
	c.plugin.showing = nil
	if s != nil && (s.logs || s.Exited()) {
		c.forget(s)
		s.Stop()
	}
	return tea.Batch(c.read(), c.readLogs())
}

// do acts on what was asked around the program.
func (c *Card) around(a term.Action) tea.Cmd {
	switch s := c.plugin.showing; a {
	case term.Back:
		return c.leave()
	case term.ToTab:
		c.forget(s)
		s.Keep()
	case term.Close:
		c.host.Close()
	}
	return nil
}

// Settle goes back to the list once the program in sight has ended.
func (c *Card) Settle() tea.Cmd {
	s := c.plugin.showing
	if s == nil || !s.Gone() {
		return nil
	}
	cmd := c.leave()
	c.said = s.Title + " ended."
	return cmd
}

// Cursor is that of the program in sight, on the screen.
func (c *Card) Cursor() (x, y int, ok bool) {
	if s := c.plugin.showing; s != nil {
		return s.Cursor()
	}
	return 0, 0, false
}

func (c *Card) drawSession(s *session) []string {
	ends := "exit"
	if s.logs {
		ends = ""
	}
	return s.Draw(c.plugin.Info().Icon(c.host.Look().Icons)+" Docker", ends)
}
