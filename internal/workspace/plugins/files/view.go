// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"image/color"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// areas are the places of the card's parts; one it does not show is empty.
type peekAreas struct {
	card, close, back ui.Rect
	list, title, code ui.Rect
	// send types where it is into the agent, open asks what to open the file
	// with, and folder shows where it is.
	send, open, folder ui.Rect
}

func (p *Card) areas() (a peekAreas) {
	a.card = p.host.Area()
	cw, ch := a.card.W, a.card.H
	if cw < 24 || ch < 10 {
		return a
	}
	x, inner := a.card.X+1, cw-2
	a.close = ui.Rect{X: x + inner - ui.CloseWidth, Y: a.card.Y + 1, W: ui.CloseWidth, H: 1}
	// Under the field and its rule, over the rule and the line of keys.
	y, h := a.card.Y+3, ch-6
	list := 0
	switch {
	case p.read:
		a.back = ui.Rect{X: x, Y: y, W: ui.CloseWidth, H: 1}
	case inner >= ui.Split:
		list = p.plugin.side.Width(min(max(inner*34/100, 30), 48), inner)
		a.list = ui.Rect{X: x, Y: y, W: list, H: h}
		list++
	default:
		a.list = ui.Rect{X: x, Y: y, W: inner, H: h}
		return a
	}
	a.title = ui.Rect{X: x + list, Y: y, W: inner - list, H: 1}
	if r, ok := p.current(); ok && a.title.W >= 40 {
		right := a.title.X + a.title.W - 1
		place := func(label string) ui.Rect {
			n := ansi.StringWidth(label)
			right -= n
			return ui.Rect{X: right, Y: y, W: n, H: 1}
		}
		if a.title.W >= 56 {
			a.folder = place(p.folderButton())
			right--
		}
		if !r.dir {
			a.open = place(openButton)
			right--
		}
		if !r.up {
			a.send = place(p.sendButton())
		}
	}
	a.code = ui.Rect{X: x + list, Y: y + 1, W: inner - list, H: h - 1}
	return a
}

const openButton = " ↗ open "

// sendButton says what Enter types into the agent.
func (p *Card) sendButton() string {
	r, _ := p.current()
	switch {
	case r.dir:
		return " ↵ send folder "
	case p.mark > 0:
		return fmt.Sprintf(" ↵ send line %d ", p.mark)
	}
	return " ↵ send file "
}

func (p *Card) folderButton() string { return " " + p.host.Look().Icons.Files + " folder " }

// Draw is the card, frame included.
func (p *Card) Draw() []string {
	if e := p.plugin.showing; e != nil {
		return e.Draw(p.plugin.Info().Icon(p.host.Look().Icons)+" Files", "")
	}
	a := p.areas()
	if a.card.W < 24 || a.card.H < 10 {
		return nil
	}
	inner := a.card.W - 2
	split := a.list.W > 0 && a.code.W > 0
	edge := ui.Paint(ui.Border)
	rule := func(mid string) string {
		bar := strings.Repeat("─", inner)
		if split {
			bar = strings.Repeat("─", a.list.W) + mid + strings.Repeat("─", inner-a.list.W-1)
		}
		return bar
	}
	keys := [][2]string{{"↑↓", "choose"}, {"enter", "send to agent"}, {"→←", "folders"}, {"click", "mark a line"}, {"ctrl+o", "open"}, {"esc", "close"}}
	if p.read {
		keys = [][2]string{{"↑↓", "scroll"}, {"enter", "send to agent"}, {"ctrl+o", "open"}, {"esc", "back"}}
	}
	foot := ui.Foot(p.said, keys, inner)

	var list, code []string
	if a.list.W > 0 {
		list = p.drawList(a.list)
	}
	if a.code.W > 0 {
		code = append([]string{p.title(a)}, p.drawCode(a.code)...)
	}
	lines := []string{
		ui.Line(" "+p.input.View(), inner-ui.CloseWidth, nil) + p.host.Look().Cross(a.close, nil),
		edge.Render(rule("┬")),
	}
	for i := range a.card.H - 6 {
		s := ""
		if list != nil {
			s += list[i]
		}
		if split {
			s += p.plugin.side.Line(a.list, p.host.Look())
		}
		if code != nil {
			s += code[i]
		}
		lines = append(lines, s)
	}
	lines = append(lines, edge.Render(rule("┴")), ui.Line(foot, inner, nil))
	// The rules reach the frame.
	return ui.Frame(lines, a.card.W, 1, a.card.H-4)
}

// rel is a path as the card shows it: from the project's folder, if in it.
func (p *Card) rel(path string) string {
	if rel, err := filepath.Rel(p.root, path); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(p.host.Short(path))
}

// title is the line over the file: where it is, and the button back to the
// list.
func (p *Card) title(a peekAreas) string {
	s, room := " ", a.title.W-2
	if a.back.W > 0 {
		s = ui.Paint(theme.Lavender).Bold(true).Render(" "+p.host.Look().Icons.Back+" ") + " "
		room -= ui.CloseWidth
	}
	r, ok := p.current()
	if !ok {
		return ui.Line(s, a.title.W, nil)
	}
	button := func(at ui.Rect, label string) string {
		if p.host.Look().Hovered(at) {
			return p.host.Look().Pill(label, theme.Bright, theme.Purple)
		}
		return p.host.Look().Pill(label, theme.Lavender, ui.Selected)
	}
	right := ""
	if a.send.W > 0 { // the main one, filled to stand out
		fill := color.Color(theme.Purple)
		if p.host.Look().Hovered(a.send) {
			fill = theme.Pink
		}
		right = p.host.Look().Pill(p.sendButton(), theme.Bright, fill) + " "
	}
	if a.open.W > 0 {
		right += button(a.open, openButton) + " "
	}
	if a.folder.W > 0 {
		right += button(a.folder, p.folderButton()) + " "
	}
	room -= ansi.StringWidth(right)
	if r.up {
		r.path = filepath.Clean(r.path)
	}
	dir, name := "", p.rel(r.path)
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		dir, name = name[:i+1], name[i+1:]
	}
	name = ansi.Truncate(ui.OneLine(name), room, "…")
	if left := room - ansi.StringWidth(name); dir != "" && left >= 4 {
		s += ui.Paint(theme.Muted).Render(ui.Tail(ui.OneLine(dir), left))
	}
	s += ui.Paint(theme.Bright).Bold(true).Render(name)
	return ui.Line(s, a.title.W-ansi.StringWidth(right), nil) + right
}

// drawList draws the rows of the list in sight, keeping the one marked there.
func (p *Card) drawList(at ui.Rect) (lines []string) {
	if p.sel != p.shownSel { // it moved: the list follows
		p.top = min(p.top, max(p.sel-1, 0))
		p.top = max(p.top, p.sel-at.H+1)
		p.shownSel = p.sel
	}
	p.top = max(min(p.top, len(p.items)-at.H), 0)
	_, _, browsing := p.browsed(p.input.Value())
	for i := range at.H {
		n := p.top + i
		if n >= len(p.items) {
			s := ""
			if len(p.items) == 0 && i == 0 {
				s = ui.Paint(theme.Muted).Render("  " + map[bool]string{true: "No file by that name.", false: "Reading the project…"}[p.ready])
			}
			lines = append(lines, ui.Line(s, at.W, nil))
			continue
		}
		r := p.items[n]
		if r.heading != "" {
			lines = append(lines, ui.Line(ui.Paint(theme.Muted).Bold(true).Render(" "+ui.Tail(ui.OneLine(r.heading), at.W-2)), at.W, nil))
			continue
		}
		var bg = ui.Selected
		mark := ui.Ink(theme.Pink, bg).Render("▌")
		if n != p.sel {
			mark = " "
			if !p.host.Look().Hovered(ui.Rect{X: at.X, Y: at.Y + i, W: at.W, H: 1}) {
				bg = nil
			} else {
				mark = ui.Ink(theme.Text, bg).Render(" ")
			}
		}
		lines = append(lines, ui.Line(mark+p.listRow(r, at.W-2, browsing, bg), at.W, bg))
	}
	return lines
}

// listRow is a file or folder in the list: its name, the letters found lit, and
// after it, dimmed, the folder it is in.
func (p *Card) listRow(r peekRow, width int, browsing bool, bg color.Color) string {
	if r.up {
		return ui.Ink(theme.Lavender, bg).Bold(true).Render(" "+p.host.Look().Icons.Back+" ..") + ui.Ink(theme.Muted, bg).Render("  back")
	}
	rel := filepath.ToSlash(p.rel(r.path))
	start := strings.LastIndexByte(rel, '/') + 1
	icon, iconInk := p.host.Look().Icons.Doc, ui.Ink(ui.KindColor(r.path), bg)
	if r.dir {
		icon, iconInk = p.host.Look().Icons.Dir, ui.Ink(theme.Lavender, bg)
	}
	s := ui.Ink(theme.Text, bg).Render(" ") + iconInk.Render(icon) + ui.Ink(theme.Text, bg).Render(" ")
	for i, c := range rel[start:] {
		style := ui.Ink(theme.Silver, bg)
		if slices.Contains(r.marks, start+i) {
			style = ui.Ink(theme.Pink, bg).Bold(true)
		}
		s += style.Render(ui.OneLine(string(c)))
	}
	if r.dir {
		s += ui.Ink(theme.Muted, bg).Render("/")
	}
	if r.line > 0 {
		s += ui.Ink(theme.Amber, bg).Render(":" + strconv.Itoa(r.line))
	}
	if p.edited(r.path) { // an editor of it is running
		s += ui.Ink(theme.Pink, bg).Bold(true).Render(" >_")
	}
	// The folder shows where the list is not that of one folder.
	if left := width - ansi.StringWidth(s) - 2; start > 0 && !browsing && left >= 4 {
		s += ui.Ink(theme.Muted, bg).Render("  " + ui.Tail(ui.OneLine(rel[:start-1]), left))
	}
	return ansi.Truncate(s, width+1, "…")
}

// drawCode draws the file marked, its long lines broken to be read whole, or
// what a folder holds.
func (p *Card) drawCode(at ui.Rect) (lines []string) {
	if r, ok := p.current(); ok && r.dir {
		inside := folderRows(r.path)
		for i := range at.H {
			s := ""
			if i < len(inside) {
				name := ui.OneLine(filepath.Base(inside[i].path))
				if inside[i].dir {
					name += "/"
				}
				s = ui.Paint(theme.Muted).Render("  " + name)
			}
			lines = append(lines, ui.Line(s, at.W, nil))
		}
		return lines
	}
	digits := max(len(strconv.Itoa(len(p.lines))), 2)
	p.wrap(max(at.W-digits-5, 1)) // the mark, the number, the rule and a margin
	if p.place {
		first := slices.IndexFunc(p.wrapped, func(r codeRow) bool { return r.line == p.mark })
		p.at, p.place = first-at.H/3, false
	}
	total := len(p.wrapped)
	if p.note != "" {
		total++
	}
	p.at = max(min(p.at, total-at.H), 0)
	for i := range at.H {
		n, s := p.at+i, ""
		switch {
		case n < len(p.wrapped):
			r := p.wrapped[n]
			number, bar, ink := strings.Repeat(" ", digits), " ", ui.Paint(theme.Muted)
			if r.line == p.mark {
				bar, ink = ui.Paint(theme.Amber).Render("▌"), ui.Paint(theme.Amber).Bold(true)
			}
			if r.first {
				number = fmt.Sprintf("%*d", digits, r.line)
			}
			text := r.text
			if r.first {
				text = guided(text)
			}
			s = bar + ink.Render(number) + ui.Paint(ui.Border).Render(" │ ") + text + ansi.ResetStyle
		case n == len(p.wrapped) && p.note != "":
			s = ui.Paint(theme.Amber).Render("  " + p.note)
		}
		lines = append(lines, ui.Line(s, at.W, nil))
	}
	return lines
}
