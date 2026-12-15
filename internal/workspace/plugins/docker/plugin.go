// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package docker is the plugin of the toolbar to see the containers of the
// machine, read their logs, enter them, and start or stop them.
package docker

import (
	"os/exec"
	"runtime"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// countAge is how old the number on the button may get.
const countAge = 10 * time.Second

// Plugin is the button of docker, with how many containers run.
type Plugin struct {
	side  ui.Divider // where the user dragged the line between the list and the detail; kept while ouija runs
	run   runner
	found bool // there is a docker to run
	goos  string
	// guarded is set for the real one: Docker is looked at before it is used.
	guarded bool

	// The programs outlive the card.
	shells  map[string]*session // by container
	showing *session            // the one the card is on

	count struct {
		n       int
		read    time.Time
		reading bool
		waiting bool // another read is due
	}
}

type (
	countMsg struct{ n int }
	dueMsg   struct{}
)

// New is the plugin.
func New() *Plugin {
	_, err := exec.LookPath("docker")
	return &Plugin{run: command, found: err == nil, goos: runtime.GOOS, guarded: true, shells: map[string]*session{}}
}

// Info names it.
func (*Plugin) Info() plugins.Info {
	return plugins.Info{
		Name: "docker",
		Icon: func(i ui.Icons) string {
			if i.Nerd {
				return "" // a box
			}
			return "▣"
		},
		Letter: "D",
		Chord:  "alt+shift+d",
		Hint:   "Containers and their logs",
		Help:   "containers of Docker",
		Needs:  "Docker installed",
	}
}

// Available needs the command of Docker.
func (p *Plugin) Available(plugins.Project) bool { return p.found }

// Badge is how many containers run.
func (p *Plugin) Badge(plugins.Project) string {
	if p.count.n == 0 {
		return ""
	}
	return strconv.Itoa(p.count.n)
}

// Refresh keeps the number on the button true.
func (p *Plugin) Refresh(plugins.Project) tea.Cmd {
	c := &p.count
	if !p.found || c.reading {
		return nil
	}
	if time.Since(c.read) < countAge {
		if c.waiting {
			return nil
		}
		c.waiting = true
		return tea.Tick(countAge, func(time.Time) tea.Msg { return plugins.Msg{To: p, Body: dueMsg{}} })
	}
	c.reading = true
	run := p.run
	return plugins.Reply(p, func() tea.Msg {
		all, _ := list(run)
		n := 0
		for _, c := range all {
			if c.running() {
				n++
			}
		}
		return countMsg{n}
	})
}

// Update takes the count.
func (p *Plugin) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case countMsg:
		p.count.n, p.count.read, p.count.reading = msg.n, time.Now(), false
	case dueMsg:
		p.count.waiting = false
	}
	return nil
}

// Open opens the card.
func (p *Plugin) Open(host plugins.Host) (plugins.Card, tea.Cmd) {
	c := &Card{host: host, plugin: p, folded: map[string]bool{}}
	return c, tea.Batch(c.read(), c.tick())
}
