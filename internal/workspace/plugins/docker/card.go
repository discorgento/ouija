// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// refreshEvery is how often the open card reads the containers and the logs.
const refreshEvery = 2 * time.Second

// loose is the group of the containers that are of no project of Compose.
const loose = "others"

// group is the containers of a project of Compose.
type group struct {
	name string
	all  []container
}

func (g group) up() (n int) {
	for _, c := range g.all {
		if c.running() {
			n++
		}
	}
	return n
}

// groups parts the containers by project: those with something running first,
// and the loose ones last.
func groups(all []container) (out []group) {
	for _, c := range all {
		name := cmp.Or(c.project, loose)
		i := slices.IndexFunc(out, func(g group) bool { return g.name == name })
		if i < 0 {
			i, out = len(out), append(out, group{name: name})
		}
		out[i].all = append(out[i].all, c)
	}
	rank := func(g group) int {
		switch {
		case g.name == loose:
			return 2
		case g.up() == 0:
			return 1
		}
		return 0
	}
	slices.SortFunc(out, func(a, b group) int {
		return cmp.Or(rank(a)-rank(b), strings.Compare(a.name, b.name))
	})
	for _, g := range out {
		slices.SortFunc(g.all, func(a, b container) int { return strings.Compare(a.short(), b.short()) })
	}
	return out
}

// row is one of the list: the heading of a group, or a container.
type row struct {
	group int
	at    int // in the group, or -1 for the heading
}

// zone is a place of the card that takes a click.
type zone struct {
	at ui.Rect
	do func() tea.Cmd
}

// Card is the one of docker, while it is open.
type Card struct {
	host   plugins.Host
	plugin *Plugin

	ready  bool
	err    string
	remote *RemoteError // Docker is not on this machine
	groups []group
	folded map[string]bool // the groups closed; one not here is yet to be seen
	rows   []row
	sel    int
	top    int
	moved  bool     // the list is to follow the one marked
	alert  ui.Alert // why something failed, until a key or a click reads it away

	logsOf string // the container the logs are of
	logs   []string
	ips    []string // the addresses of the container the logs are of, in its networks
	back   int      // lines scrolled up from the end of them
	bar    ui.Scrollbar
	logsAt ui.Rect // where the lines of the logs were drawn, the last time

	usage     usageMsg   // what those that run take
	measuring bool       // a reading of it is on its way
	limit     *limitForm // the form of a limit, while open

	busy  string
	said  string
	ask   string // a question that waits for y
	yes   func() tea.Cmd
	zones []zone
}

type (
	listMsg struct {
		all []container
		err error
	}
	logsMsg struct {
		id    string
		lines []string
		ips   []string
	}
	doneMsg struct {
		said string
		err  error
	}
	tickMsg struct{}
)

func (c *Card) read() tea.Cmd {
	run := c.plugin.run
	return plugins.Reply(c, func() tea.Msg {
		all, err := list(run)
		return listMsg{all, err}
	})
}

func (c *Card) readLogs() tea.Cmd {
	current, ok := c.current()
	if !ok {
		return nil
	}
	run, id := c.plugin.run, current.id
	return plugins.Reply(c, func() tea.Msg { return logsMsg{id, logs(run, id), addresses(run, id)} })
}

func (c *Card) tick() tea.Cmd {
	return tea.Tick(refreshEvery, func(time.Time) tea.Msg { return plugins.Msg{To: c, Body: tickMsg{}} })
}

// Update takes the keys, the mouse and what Docker answered.
func (c *Card) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if s := c.plugin.showing; s != nil {
			return c.around(s.Key(msg))
		}
		return c.key(msg)
	case tea.MouseMsg:
		if s := c.plugin.showing; s != nil {
			return c.around(s.Mouse(msg))
		}
		return c.mouse(msg)
	case tea.PasteMsg:
		if s := c.plugin.showing; s != nil {
			s.Paste(msg.Content)
		}
	case tea.WindowSizeMsg:
		if s := c.plugin.showing; s != nil {
			s.Fit()
		}
	case listMsg:
		return tea.Batch(c.take(msg), c.measure())
	case limitsMsg:
		if c.limit != nil && c.limit.id == msg.id {
			c.limit.take(msg)
		}
	case usageMsg:
		c.usage, c.measuring = msg, false
	case logsMsg:
		if current, ok := c.current(); ok && current.id == msg.id {
			c.logsOf, c.logs, c.ips = msg.id, msg.lines, msg.ips
		}
	case doneMsg:
		c.busy, c.said = "", msg.said
		if msg.err != nil {
			c.said = ""
			c.alert.Show("Docker did not do that", msg.err.Error())
		}
		return tea.Batch(c.read(), c.readLogs())
	case tickMsg:
		if c.plugin.showing != nil { // the list is out of sight
			return c.tick()
		}
		return tea.Batch(c.read(), c.readLogs(), c.tick())
	}
	return nil
}

// Say shows what came of a copy.
func (c *Card) Say(said string) { c.said = said }

// Closed has the number on the button read again.
func (c *Card) Closed() { c.plugin.count.read = time.Time{} }

// key names a row, to find it again once the list is read anew.
func (c *Card) name(r row) string {
	g := c.groups[r.group]
	if r.at < 0 {
		return "group " + g.name
	}
	return g.all[r.at].id
}

// take replaces what the card shows, keeping marked what was.
func (c *Card) take(msg listMsg) tea.Cmd {
	first := !c.ready
	c.ready = true
	if msg.err != nil {
		c.err, c.groups, c.rows, c.remote = msg.err.Error(), nil, nil, nil
		var remote *RemoteError
		if errors.As(msg.err, &remote) && !remote.Refused {
			c.remote = remote
		}
		return nil
	}
	marked := ""
	if c.sel < len(c.rows) {
		marked = c.name(c.rows[c.sel])
	}
	c.err, c.groups, c.remote = "", groups(msg.all), nil
	for _, g := range c.groups {
		if _, seen := c.folded[g.name]; !seen {
			c.folded[g.name] = g.up() == 0 // what is stopped stays out of the way
		}
	}
	c.layout(marked)
	if first || c.logsOf == "" {
		return c.readLogs()
	}
	return nil
}

// layout makes the rows of the list and marks the one named, or the first
// container.
func (c *Card) layout(marked string) {
	c.rows = c.rows[:0]
	for i, g := range c.groups {
		c.rows = append(c.rows, row{i, -1})
		if !c.folded[g.name] {
			for j := range g.all {
				c.rows = append(c.rows, row{i, j})
			}
		}
	}
	if i := slices.IndexFunc(c.rows, func(r row) bool { return c.name(r) == marked }); i >= 0 {
		c.sel = i
		return
	}
	if marked == "" {
		c.sel = max(slices.IndexFunc(c.rows, func(r row) bool { return r.at >= 0 }), 0)
		c.moved = true
		return
	}
	c.sel = max(min(c.sel, len(c.rows)-1), 0)
}

// current is the container marked.
func (c *Card) current() (container, bool) {
	if c.sel >= len(c.rows) || c.rows[c.sel].at < 0 {
		return container{}, false
	}
	r := c.rows[c.sel]
	return c.groups[r.group].all[r.at], true
}

// marked are the containers an action is for: the one marked, or all of the
// group whose heading is.
func (c *Card) marked() (name string, all []container) {
	if one, ok := c.current(); ok {
		return one.short(), []container{one}
	}
	if c.sel >= len(c.rows) {
		return "", nil
	}
	g := c.groups[c.rows[c.sel].group]
	return g.name, g.all
}

func (c *Card) choose(i int) tea.Cmd {
	i = max(min(i, len(c.rows)-1), 0)
	if i == c.sel {
		return nil
	}
	c.sel, c.back, c.moved, c.said, c.limit = i, 0, true, "", nil
	c.logsOf, c.logs, c.ips = "", nil, nil
	return c.readLogs()
}

// fold opens or closes the group whose heading is marked.
func (c *Card) fold(closed bool) {
	if c.sel >= len(c.rows) {
		return
	}
	g := c.groups[c.rows[c.sel].group]
	c.folded[g.name] = closed
	c.layout("group " + g.name)
	c.moved = true
}

// do asks Docker for something, one thing at a time.
func (c *Card) do(verb, busy, said string, all []container) tea.Cmd {
	if c.busy != "" || len(all) == 0 {
		return nil
	}
	ids := make([]string, len(all))
	for i, one := range all {
		ids[i] = one.id
	}
	c.busy, c.said = busy, ""
	run := c.plugin.run
	return plugins.Reply(c, func() tea.Msg { return doneMsg{said, act(run, verb, ids)} })
}

func (c *Card) restart() tea.Cmd {
	name, all := c.marked()
	return c.do("restart", "Restarting "+name+"…", "Restarted "+name+".", all)
}

// toggle starts what is stopped, or asks before stopping what runs.
func (c *Card) toggle() tea.Cmd {
	name, all := c.marked()
	up := slices.DeleteFunc(slices.Clone(all), func(one container) bool { return !one.running() })
	if len(up) == 0 {
		return c.do("start", "Starting "+name+"…", "Started "+name+".", all)
	}
	c.ask = "Stop " + name + "?"
	if len(up) > 1 {
		c.ask = "Stop the " + plural(len(up), "container") + " of " + name + "?"
	}
	c.yes = func() tea.Cmd { return c.do("stop", "Stopping "+name+"…", "Stopped "+name+".", up) }
	return nil
}
