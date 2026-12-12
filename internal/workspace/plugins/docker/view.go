// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"image/color"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// areas are the places of the card's parts; one it does not show is empty.
type areas struct{ card, list, detail ui.Rect }

func (c *Card) areas() (a areas) {
	a.card = c.host.Area()
	cw, ch := a.card.W, a.card.H
	if cw < 24 || ch < 10 {
		return a
	}
	x, inner := a.card.X+1, cw-2
	y, h := a.card.Y+3, ch-6
	if inner < ui.Split {
		a.list = ui.Rect{X: x, Y: y, W: inner, H: h}
		return a
	}
	list := c.plugin.side.Width(min(max(inner*40/100, 38), 58), inner)
	a.list = ui.Rect{X: x, Y: y, W: list, H: h}
	a.detail = ui.Rect{X: x + list + 1, Y: y, W: inner - list - 1, H: h}
	return a
}

// Draw is the card, frame included.
func (c *Card) Draw() []string {
	c.zones = c.zones[:0]
	if s := c.plugin.showing; s != nil {
		return c.drawSession(s)
	}
	a := c.areas()
	if a.card.W < 24 || a.card.H < 10 {
		return nil
	}
	inner := a.card.W - 2
	split := a.detail.W > 0
	edge := ui.Paint(ui.Border)
	rule := func(mid string) string {
		if !split {
			return edge.Render(strings.Repeat("─", inner))
		}
		return edge.Render(strings.Repeat("─", a.list.W) + mid + strings.Repeat("─", inner-a.list.W-1))
	}
	list := c.drawList(a.list)
	var detail []string
	if split {
		detail = c.drawDetail(a.detail)
	}
	lines := []string{c.header(ui.Rect{X: a.card.X + 1, Y: a.card.Y + 1, W: inner, H: 1}), rule("┬")}
	for i := range a.list.H {
		s := list[i]
		if split {
			s += c.plugin.side.Line(a.list, c.host.Look()) + detail[i]
		}
		lines = append(lines, s)
	}
	lines = append(lines, rule("┴"), ui.Line(c.footer(inner), inner, nil))
	return ui.Frame(c.alert.Over(lines, inner, 2, len(lines)-2), a.card.W, 1, a.card.H-4)
}

func plural(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return strconv.Itoa(n) + " " + word
}

// header says how many run and how many do not.
func (c *Card) header(at ui.Rect) string {
	look := c.host.Look()
	title := " " + ui.Paint(theme.Lavender).Bold(true).Render(c.plugin.Info().Icon(look.Icons)+" Docker")
	up, down := 0, 0
	for _, g := range c.groups {
		up += g.up()
		down += len(g.all) - g.up()
	}
	if up > 0 {
		title += "   " + ui.Paint(ui.Green).Render("● "+strconv.Itoa(up)+" running")
	}
	if down > 0 {
		title += "   " + ui.Paint(theme.Muted).Render("○ "+strconv.Itoa(down)+" stopped")
	}
	cross := ui.Rect{X: at.X + at.W - ui.CloseWidth, Y: at.Y, W: ui.CloseWidth, H: 1}
	c.zones = append(c.zones, zone{cross, func() tea.Cmd { c.host.Close(); return nil }})
	return ui.Line(title, at.W-ui.CloseWidth, nil) + look.Cross(cross, nil)
}

// dot is the state of a container at a glance.
func dot(one container, bg color.Color) string {
	mark, fg := "○", color.Color(theme.Gray)
	switch {
	case one.state == "restarting":
		mark, fg = "↻", theme.Amber
	case one.state == "paused":
		mark, fg = "◐", theme.Amber
	case one.state == "running" && one.health() == "unhealthy":
		mark, fg = "●", theme.Red
	case one.state == "running" && one.health() == "starting":
		mark, fg = "●", theme.Amber
	case one.state == "running":
		mark, fg = "●", ui.Green
	case one.exitCode() != 0:
		fg = theme.Red
	}
	return ui.Ink(fg, bg).Render(mark)
}

func (c *Card) drawList(at ui.Rect) (lines []string) {
	look := c.host.Look()
	if c.moved { // the list follows the one marked, its heading in sight
		c.top = min(c.top, max(c.sel-1, 0))
		c.top = max(c.top, c.sel-at.H+1)
		c.moved = false
	}
	c.top = max(min(c.top, len(c.rows)-at.H), 0)
	var said []string // what Docker said went wrong, in lines that fit
	if c.err != "" {
		said = strings.Split(ansi.Wrap(c.err, max(at.W-4, 10), ""), "\n")
	}
	for i := range at.H {
		n := c.top + i
		if n >= len(c.rows) {
			s := ""
			switch {
			case len(c.rows) > 0 || i != 1:
			case !c.ready:
				s = ui.Paint(theme.Muted).Render("  Asking Docker…")
			case c.err != "":
				s = ui.Paint(theme.Amber).Bold(true).Render("  Docker did not answer.")
				if c.remote != nil {
					s = ui.Paint(theme.Amber).Bold(true).Render("  Docker is on another machine.")
				}
			default:
				s = ui.Paint(theme.Muted).Render("  No containers yet.")
			}
			if c.err != "" && i >= 3 && i-3 < len(said) {
				s = ui.Paint(theme.Muted).Render("  " + said[i-3])
			}
			if c.err != "" && i == 4+len(said) {
				s = "  " + ui.Paint(theme.Lavender).Bold(true).Render("r") + ui.Paint(theme.Gray).Render(" tries again")
				if c.remote != nil {
					s = "  " + ui.Paint(theme.Lavender).Bold(true).Render("t") + ui.Paint(theme.Gray).Render(" uses it")
				}
			}
			lines = append(lines, ui.Line(s, at.W, nil))
			continue
		}
		r, place := c.rows[n], ui.Rect{X: at.X, Y: at.Y + i, W: at.W, H: 1}
		var bg color.Color
		mark := " "
		switch {
		case n == c.sel:
			bg = ui.Selected
			mark = ui.Ink(theme.Pink, bg).Render("▌")
		case look.Hovered(place):
			bg = ui.Selected
			mark = ui.Ink(theme.Text, bg).Render(" ")
		}
		c.zones = append(c.zones, zone{place, func() tea.Cmd {
			cmd := c.choose(n)
			if r.at < 0 {
				c.fold(!c.folded[c.groups[r.group].name])
			}
			return cmd
		}})
		g := c.groups[r.group]
		if r.at < 0 {
			lines = append(lines, ui.Line(mark+c.heading(g, at.W-1, bg), at.W, bg))
			continue
		}
		one := g.all[r.at]
		s := c.plugin.shells[one.id]
		var takes usage
		if one.running() {
			takes = c.usage[one.id]
		}
		lines = append(lines, ui.Line(mark+containerRow(one, takes, s != nil && !s.Exited(), at.W-1, bg), at.W, bg))
	}
	return lines
}

// heading is the line over a group, with how much of it runs.
func (c *Card) heading(g group, width int, bg color.Color) string {
	fold := "▾"
	if c.folded[g.name] {
		fold = "▸"
	}
	up, fg := g.up(), color.Color(theme.Amber)
	switch up {
	case len(g.all):
		fg = ui.Green
	case 0:
		fg = theme.Muted
	}
	count := ui.Ink(fg, bg).Render(strconv.Itoa(up)+"/"+strconv.Itoa(len(g.all))) + ui.Ink(theme.Text, bg).Render(" ")
	name := ui.Ink(theme.Silver, bg).Bold(true)
	if up == 0 {
		name = ui.Ink(theme.Muted, bg).Bold(true)
	}
	left := width - ansi.StringWidth(count)
	s := ui.Ink(theme.Lavender, bg).Render(fold+" ") + name.Render(ansi.Truncate(g.name, max(left-4, 1), "…"))
	return ui.Line(s, left, bg) + count
}

// containerRow is a container: its state and name, with what it takes, the ports
// and for how long at the right.
func containerRow(one container, takes usage, shell bool, width int, bg color.Color) string {
	space := func(n int) string { return ui.Ink(theme.Text, bg).Render(strings.Repeat(" ", n)) }
	ports := strings.Join(one.ports, " ")
	right := ui.Ink(theme.Muted, bg).Render(strings.Repeat(" ", max(4-ansi.StringWidth(one.age()), 0))+one.age()) + space(1)
	// What it takes comes before the ports: it is what changes.
	if s := takes.cpu + " " + takes.mem + " "; takes.cpu != "" && width-18-ansi.StringWidth(right) >= ansi.StringWidth(s) {
		right = ui.Ink(theme.Silver, bg).Render(s) + right
	}
	if room := width - 22 - ansi.StringWidth(right); ports != "" && room >= 5 {
		right = ui.Ink(theme.Lavender, bg).Render(ansi.Truncate(ports, min(room, 16), "…")) + space(1) + right
	}
	if shell { // one is running in it
		right = ui.Ink(theme.Pink, bg).Bold(true).Render(">_") + space(1) + right
	}
	left := width - ansi.StringWidth(right)
	name := ui.Ink(theme.Bright, bg)
	if !one.running() {
		name = ui.Ink(theme.Gray, bg)
	}
	s := space(2) + dot(one, bg) + space(1) + name.Render(ansi.Truncate(one.short(), max(left-5, 1), "…"))
	return ui.Line(s, left, bg) + right
}

// said is the state of a container in words.
func said(one container) (string, color.Color) {
	age := one.age()
	switch {
	case one.state == "running" && one.health() != "":
		fg := color.Color(ui.Green)
		switch one.health() {
		case "unhealthy":
			fg = theme.Red
		case "starting":
			fg = theme.Amber
		}
		return strings.TrimSpace(one.health() + " · up " + age), fg
	case one.state == "running":
		return strings.TrimSpace("up " + age), ui.Green
	case one.exitCode() != 0:
		return "exited with " + strconv.Itoa(one.exitCode()), theme.Red
	case one.state == "exited":
		return "stopped", theme.Muted
	}
	return one.state, theme.Amber
}

// buttons draws pills from the right end of at, and makes them take clicks,
// leaving keep cells at the left for the title. The last that do not fit are
// left out.
func (c *Card) buttons(at ui.Rect, all []button, keep int) (string, int) {
	look := c.host.Look()
	width := 0
	for _, b := range all {
		width += ansi.StringWidth(b.label) + 1
	}
	for len(all) > 0 && width > at.W-keep {
		width -= ansi.StringWidth(all[len(all)-1].label) + 1
		all = all[:len(all)-1]
	}
	x, s := at.X+at.W-width, ""
	for _, b := range all {
		place := ui.Rect{X: x, Y: at.Y, W: ansi.StringWidth(b.label), H: 1}
		c.zones = append(c.zones, zone{place, b.do})
		fg, fill := color.Color(theme.Lavender), ui.Selected
		if b.main {
			fg, fill = theme.Bright, theme.Purple
		}
		if look.Hovered(place) {
			fg, fill = theme.Bright, theme.Pink
		}
		s += look.Pill(b.label, fg, fill) + " "
		x += place.W + 1
	}
	return s, width
}

type button struct {
	label string
	main  bool
	do    func() tea.Cmd
}

// logColor lights what a line of log says went wrong.
func logColor(l string) color.Color {
	lower := strings.ToLower(l)
	switch {
	case strings.Contains(lower, "error") || strings.Contains(lower, "fatal") || strings.Contains(lower, "panic"):
		return theme.Red
	case strings.Contains(lower, "warn"):
		return theme.Amber
	}
	return theme.Silver
}

// drawDetail is what is beside the list: the container marked and the end of its
// logs, or the group.
func (c *Card) drawDetail(at ui.Rect) (lines []string) {
	blank := func() []string {
		for len(lines) < at.H {
			lines = append(lines, ui.Line("", at.W, nil))
		}
		return lines[:at.H]
	}
	if c.sel >= len(c.rows) {
		return blank()
	}
	name, all := c.marked()
	up := 0
	for _, one := range all {
		if one.running() {
			up++
		}
	}
	power := button{label: " ▶ start ", do: c.toggle}
	if up > 0 {
		power.label = " ■ stop "
	}
	again := button{label: " ↻ restart ", do: c.restart}
	head := func(b []button) {
		// A short name leaves the room it does not need to the buttons.
		keep := min(ansi.StringWidth(name)+3, 14)
		s, width := c.buttons(ui.Rect{X: at.X, Y: at.Y, W: at.W, H: 1}, b, keep)
		title := " " + ui.Paint(theme.Bright).Bold(true).Render(ansi.Truncate(name, max(at.W-width-2, 1), "…"))
		lines = append(lines, ui.Line(title, at.W-width, nil)+s)
	}

	one, ok := c.current()
	if !ok { // a group
		head([]button{power, again})
		lines = append(lines,
			ui.Line(" "+ui.Paint(theme.Muted).Render(strconv.Itoa(up)+" of "+plural(len(all), "container")+" running"), at.W, nil),
			ui.Line("", at.W, nil))
		for _, item := range all {
			words, fg := said(item)
			s := "  " + dot(item, nil) + " " + ui.Line(ui.Paint(theme.Silver).Render(item.short()), 24, nil) +
				" " + ui.Paint(fg).Render(words)
			lines = append(lines, ui.Line(s, at.W, nil))
		}
		return blank()
	}

	head([]button{
		{label: " ↵ logs ", main: true, do: func() tea.Cmd { c.enter(true); return nil }},
		{label: " >_ shell ", do: func() tea.Cmd { c.enter(false); return nil }},
		again, power,
		{label: " limit ", do: c.askLimit},
	})
	words, fg := said(one)
	about := " " + dot(one, nil) + " " + ui.Paint(fg).Render(words)
	if len(one.ports) > 0 {
		about += ui.Paint(theme.Muted).Render("   ") + ui.Paint(theme.Lavender).Render(strings.Join(one.ports, " "))
	}
	// Its address, which a click copies, as the ports' go to the machine.
	if c.logsOf == one.id && len(c.ips) > 0 {
		ip := strings.Join(c.ips, " ")
		x := at.X + ansi.StringWidth(about) + 3
		place := ui.Rect{X: x, Y: at.Y + 1, W: ansi.StringWidth(ip), H: 1}
		fg := color.Color(theme.Silver)
		if c.host.Look().Hovered(place) {
			fg = theme.Pink
		}
		if x+place.W <= at.X+at.W {
			c.zones = append(c.zones, zone{place, func() tea.Cmd { return c.host.Copy(ip) }})
		}
		about += ui.Paint(theme.Muted).Render("   ") + ui.Paint(fg).Render(ip)
	}
	about += ui.Paint(theme.Muted).Render("   " + one.image)
	if c.limit != nil {
		lines = append(lines, ui.Line(ansi.Truncate(about, at.W, "…"), at.W, nil))
		lines = append(lines, c.limit.draw(ui.Rect{X: at.X, Y: at.Y + len(lines), W: at.W, H: at.H - len(lines)}, c.host.Look())...)
		return blank()
	}
	title := " LOGS "
	if c.back > 0 {
		title = " LOGS · scrolled up "
	}
	lines = append(lines, ui.Line(ansi.Truncate(about, at.W, "…"), at.W, nil),
		ui.Line(ui.Paint(theme.Muted).Bold(true).Render(title)+
			ui.Paint(ui.Border).Render(strings.Repeat("─", max(at.W-ansi.StringWidth(title)-1, 0))), at.W, nil))

	room := at.H - len(lines)
	if c.logsOf != one.id || len(c.logs) == 0 {
		note := "Nothing written."
		if c.logsOf != one.id {
			note = "Reading the logs…"
		}
		lines = append(lines, ui.Line("  "+ui.Paint(theme.Muted).Render(note), at.W, nil))
		return blank()
	}
	c.back = max(min(c.back, len(c.logs)-room), 0)
	c.logsAt = ui.Rect{X: at.X, Y: at.Y + len(lines), W: at.W - 1, H: room}
	bar := ui.ScrollCells(logScroll{c}, room, c.bar.Held())
	end := len(c.logs) - c.back
	for i, l := range c.logs[max(end-room, 0):end] {
		lines = append(lines, ui.Line(" "+ui.Paint(logColor(l)).Render(ansi.Truncate(l, max(at.W-3, 1), "…")), at.W-1, nil)+bar[i])
	}
	for i := min(end, room); i < room; i++ { // short logs: the bar still has its column
		lines = append(lines, ui.Line("", at.W-1, nil)+bar[i])
	}
	return blank()
}

// logScroll is the logs of the card seen as something to scroll through, for the
// scrollbar beside them.
type logScroll struct{ c *Card }

func (l logScroll) Behind() int   { return max(len(l.c.logs)-l.c.logsAt.H, 0) }
func (l logScroll) Scrolled() int { return l.c.back }
func (l logScroll) Roll(n int) bool {
	before := l.c.back
	l.c.back = max(min(before+n, l.Behind()), 0)
	return l.c.back != before
}

func (c *Card) footer(width int) string {
	if c.ask != "" {
		return ui.Ask(c.ask, width)
	}
	keys := [][2]string{{"↑↓", "choose"}, {"enter", "logs"}, {"s", "shell"}, {"r", "restart"}, {"space", "start/stop"},
		{"m", "limit"}, {"pgup", "older"}, {"esc", "close"}}
	if c.sel < len(c.rows) && c.rows[c.sel].at < 0 {
		keys = [][2]string{{"↑↓", "choose"}, {"enter", "open/close"}, {"r", "restart all"}, {"space", "start/stop all"}, {"esc", "close"}}
	}
	return ui.Foot(c.busy+c.said, keys, width)
}
