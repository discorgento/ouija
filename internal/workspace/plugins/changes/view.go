// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package changes

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes/gitrepo"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// areas are the places of the card's parts; one it does not show is
// empty.
type changesAreas struct {
	card, list, diff ui.Rect
}

func (c *Card) areas() (a changesAreas) {
	a.card = c.host.Area()
	cw, ch := a.card.W, a.card.H
	if cw < 24 || ch < 12 {
		return a
	}
	x, inner := a.card.X+1, cw-2
	y, h := a.card.Y+3, ch-6
	switch {
	case inner >= ui.Split:
		list := c.plugin.side.Width(min(max(inner*34/100, 32), 48), inner)
		a.list = ui.Rect{X: x, Y: y, W: list, H: h}
		a.diff = ui.Rect{X: x + list + 1, Y: y, W: inner - list - 1, H: h}
	case c.focus == changesDiff: // one at a time
		a.diff = ui.Rect{X: x, Y: y, W: inner, H: h}
	default:
		a.list = ui.Rect{X: x, Y: y, W: inner, H: h}
	}
	return a
}

// zone makes r take clicks.
func (c *Card) zone(r ui.Rect, do func() tea.Cmd) {
	c.zones = append(c.zones, changesZone{r, do})
}

// button draws a pill of the card at x, y and makes it take clicks.
func (c *Card) button(x, y int, label string, fg, fill color.Color, do func() tea.Cmd) string {
	at := ui.Rect{X: x, Y: y, W: ansi.StringWidth(label), H: 1}
	c.zone(at, do)
	if c.host.Look().Hovered(at) {
		fg, fill = theme.Bright, theme.Pink
	}
	return c.host.Look().Pill(label, fg, fill)
}

// Draw is the card, frame included.
func (c *Card) Draw() []string {
	c.zones = c.zones[:0]
	a := c.areas()
	if a.card.W < 24 || a.card.H < 12 {
		return nil
	}
	inner := a.card.W - 2
	split := a.list.W > 0 && a.diff.W > 0
	edge := ui.Paint(ui.Border)
	rule := func(mid string) string {
		if !split {
			return edge.Render(strings.Repeat("─", inner))
		}
		return edge.Render(strings.Repeat("─", a.list.W) + mid + strings.Repeat("─", inner-a.list.W-1))
	}
	if c.pick != nil {
		lines := []string{c.header(ui.Rect{X: a.card.X + 1, Y: a.card.Y + 1, W: inner, H: 1}), edge.Render(strings.Repeat("─", inner))}
		lines = append(lines, c.drawPick(a)...)
		lines = append(lines, edge.Render(strings.Repeat("─", inner)), ui.Line(c.footer(inner), inner, nil))
		return ui.Frame(c.alert.Over(lines, inner, 2, len(lines)-2), a.card.W, 1, a.card.H-4)
	}
	var list, diff []string
	if a.list.W > 0 {
		list = c.drawChanged(a.list)
	}
	if a.diff.W > 0 {
		diff = c.drawDiff(a.diff)
	}
	lines := []string{c.header(ui.Rect{X: a.card.X + 1, Y: a.card.Y + 1, W: inner, H: 1}), rule("┬")}
	for i := range a.card.H - 6 {
		s := ""
		if list != nil {
			s += list[i]
		}
		if split {
			s += c.plugin.side.Line(a.list, c.host.Look())
		}
		if diff != nil {
			s += diff[i]
		}
		lines = append(lines, s)
	}
	lines = append(lines, rule("┴"), ui.Line(c.footer(inner), inner, nil))
	// The rules reach the frame.
	return ui.Frame(c.alert.Over(lines, inner, 2, len(lines)-2), a.card.W, 1, a.card.H-4)
}

// header is the branch, with the buttons that reach the remote.
func (c *Card) header(at ui.Rect) string {
	title := " " + ui.Paint(theme.Lavender).Bold(true).Render(c.host.Look().Icons.Changes+" Changes")
	if c.repo.Branch != "" {
		x := at.X + ansi.StringWidth(title) + 3
		name := c.host.Look().Icons.Branch + " " + c.repo.Branch + " ▾"
		if c.ready && c.err == "" {
			c.zone(ui.Rect{X: x, Y: at.Y, W: min(ansi.StringWidth(name), max(at.W-x-30, 4)), H: 1}, func() tea.Cmd {
				if c.pick != nil {
					c.closeBranches()
					return nil
				}
				return c.openBranches()
			})
		}
		hot := c.host.Look().Hovered(ui.Rect{X: x, Y: at.Y, W: ansi.StringWidth(name), H: 1})
		title += "   " + ui.Paint(theme.Muted).Render(c.host.Look().Icons.Branch+" ") +
			ui.Paint(theme.Bright).Bold(true).Underline(hot).Render(c.repo.Branch) + ui.Paint(theme.Muted).Render(" ▾")
	}
	cross := ui.Rect{X: at.X + at.W - ui.CloseWidth, Y: at.Y, W: ui.CloseWidth, H: 1}
	c.zone(cross, func() tea.Cmd { c.host.Close(); return nil })
	buttons := c.host.Look().Cross(cross, nil)
	if c.ready && c.err == "" {
		pull, sent := " ↓ pull ", " ↑ push "
		if c.repo.Behind > 0 {
			pull = fmt.Sprintf(" ↓ pull %d ", c.repo.Behind)
		}
		fill := ui.Selected
		if c.repo.Ahead > 0 {
			sent, fill = fmt.Sprintf(" ↑ push %d ", c.repo.Ahead), theme.Purple
		} else if !c.repo.Upstream {
			sent, fill = " ↑ publish ", theme.Purple
		}
		x := cross.X - ansi.StringWidth(pull) - ansi.StringWidth(sent) - 2
		buttons = c.button(x, at.Y, pull, theme.Lavender, ui.Selected, c.doPull) + " " +
			c.button(x+ansi.StringWidth(pull)+1, at.Y, sent, theme.Bright, fill, c.doPush) + " " + buttons
		if c.repo.Merging {
			abort := " ✕ abort merge "
			ax := x - ansi.StringWidth(abort) - 1
			buttons = c.button(ax, at.Y, abort, theme.Bright, theme.Red, c.askAbortMerge) + " " + buttons
		}
	}
	return ui.Line(title, at.W-ansi.StringWidth(buttons), nil) + buttons
}

// changesBox is the rows of the commit box under the list.
const changesBox = 4

// listRow is a row of the list: an entry that can be marked, or a line of text.
type listRow struct {
	entry int // or -1
	draw  func(bg color.Color) string
}

// drawChanged draws the changed files and the history, each a block of its own
// that scrolls apart, with the commit box under them.
func (c *Card) drawChanged(at ui.Rect) (lines []string) {
	text := func(s string) listRow { return listRow{-1, func(color.Color) string { return s }} }
	view := max(at.H-changesBox, 1)
	c.paneFiles, c.paneLog = ui.Rect{}, ui.Rect{}
	c.scrollFiles, c.scrollLog = listScroll{}, listScroll{}

	switch {
	case c.err != "":
		var rows []listRow
		// The message is long, and the column narrow: break it in lines.
		for _, part := range strings.Split(ansi.Wrap(c.err, max(at.W-4, 10), ""), "\n") {
			rows = append(rows, text("  "+ui.Paint(theme.Amber).Render(part)))
		}
		lines = c.paintRows(at, 0, view, rows, 0, nil)
	case !c.ready:
		lines = c.paintRows(at, 0, view, []listRow{text(ui.Paint(theme.Muted).Render("  Reading the repository…"))}, 0, nil)
	default:
		var files, log []listRow
		for i, f := range c.repo.Files {
			files = append(files, listRow{i, func(bg color.Color) string { return c.changedRow(f, at.W-2, bg) }})
		}
		if len(files) == 0 {
			files = append(files, text(ui.Paint(theme.Muted).Render("  Nothing to commit.")))
		}
		for i, l := range c.repo.Log {
			log = append(log, listRow{len(c.repo.Files) + i, func(bg color.Color) string {
				return commitRow(l, c.graphRow(i), i < c.repo.Ahead, at.W-2, bg)
			}})
		}

		// Each block takes the room its rows need, and the one that has more than
		// fits scrolls: the files up to about half, the history the rest.
		filesH, logH := min(1+len(files), view), 0
		if len(log) > 0 {
			filesH = min(1+len(files), max(view*45/100, 3))
			logH = view - filesH
			if need := 1 + len(log); need < logH {
				logH = need
				filesH = min(1+len(files), view-logH)
			}
			if logH < 2 { // no room for a header and a row: only the files
				filesH, logH = view, 0
			}
			if c.filesWant > 0 && logH > 0 { // dragged: the heading of the history goes where it was left
				filesH = max(min(c.filesWant, view-2), 2)
				logH = view - filesH
			}
		}

		if c.sel != c.shownSel { // it moved: its block follows
			if c.sel < len(c.repo.Files) {
				c.filesTop = max(min(c.filesTop, c.sel), c.sel-(filesH-1)+1)
			} else {
				i := c.sel - len(c.repo.Files)
				c.logTop = max(min(c.logTop, i), i-(logH-1)+1)
			}
			c.shownSel = c.sel
		}

		c.paneFiles = ui.Rect{X: at.X, Y: at.Y, W: at.W, H: filesH}
		lines = append(lines, c.blockHead(at.W, "CHANGES", len(c.repo.Files), len(files), &c.filesTop, filesH-1, false))
		c.scrollFiles = listScroll{rows: len(files), top: &c.filesTop, at: ui.Rect{X: at.X, Y: at.Y + 1, W: at.W - 1, H: filesH - 1}}
		lines = append(lines, c.paintRows(at, 1, filesH-1, files, c.filesTop, c.cells(&c.scrollFiles))...)
		if logH > 0 {
			c.paneLog = ui.Rect{X: at.X, Y: at.Y + filesH, W: at.W, H: logH}
			grip := c.dragging || c.host.Look().Hovered(ui.Rect{X: at.X, Y: at.Y + filesH, W: at.W, H: 1})
			lines = append(lines, c.blockHead(at.W, "HISTORY", len(log), len(log), &c.logTop, logH-1, grip))
			c.scrollLog = listScroll{rows: len(log), top: &c.logTop, at: ui.Rect{X: at.X, Y: at.Y + filesH + 1, W: at.W - 1, H: logH - 1}}
			lines = append(lines, c.paintRows(at, filesH+1, logH-1, log, c.logTop, c.cells(&c.scrollLog))...)
		}
		for len(lines) < view {
			lines = append(lines, ui.Line("", at.W, nil))
		}
	}

	frame := ui.Border
	if c.focus == changesMessage {
		frame = theme.Lavender
	}
	c.input.SetWidth(max(at.W-7, 1))
	n := c.staged()
	label, fg, fill := "Mark something to commit", color.Color(theme.Gray), ui.Selected
	if n > 0 {
		label, fg, fill = fmt.Sprintf("✓ Commit %d %s", n, plural(n, "file")), theme.Bright, theme.Purple
	}
	pad := max(at.W-4-ansi.StringWidth(label), 0)
	label = " " + strings.Repeat(" ", pad/2) + ansi.Truncate(label, at.W-4, "…") + strings.Repeat(" ", pad-pad/2) + " "
	c.zone(ui.Rect{X: at.X, Y: at.Y + view, W: at.W, H: 3}, func() tea.Cmd { c.focusOn(changesMessage); return nil })
	edge, across := ui.Paint(frame), strings.Repeat("─", max(at.W-4, 0))
	return append(lines,
		ui.Line(" "+edge.Render("╭"+across+"╮"), at.W, nil),
		ui.Line(" "+edge.Render("│")+ui.Line(" "+c.input.View(), at.W-4, nil)+edge.Render("│"), at.W, nil),
		ui.Line(" "+edge.Render("╰"+across+"╯"), at.W, nil),
		ui.Line(" "+c.button(at.X+1, at.Y+view+3, label, fg, fill, c.doCommit), at.W, nil))
}

// blockHead is the heading of a block of the list: its name and how many it has,
// a rule, and where the rows in sight stand when there are more than fit.
// With grip the rule is the handle of the divider, which can be dragged.
func (c *Card) blockHead(width int, name string, count, rows int, top *int, room int, grip bool) string {
	*top = max(min(*top, rows-room), 0)
	title := " " + ui.Paint(theme.Muted).Bold(true).Render(name+"  "+strconv.Itoa(count))
	where := ""
	if rows > room && room > 0 {
		where = ui.Paint(theme.Muted).Render(fmt.Sprintf(" %d–%d of %d ", *top+1, min(*top+room, rows), rows))
	}
	fill := max(width-ansi.StringWidth(title)-ansi.StringWidth(where)-2, 0)
	rule := ui.Paint(ui.Border).Render(strings.Repeat("─", fill))
	if grip {
		rule = ui.Paint(theme.Lavender).Render(strings.Repeat("━", fill))
	}
	return ui.Line(title+" "+rule+where, width, nil)
}

// listScroll is a block of the list seen as something to scroll through, for the
// scrollbar at its right: top is the first row in sight, and at the place of the
// rows, without the column of the bar.
type listScroll struct {
	rows int
	top  *int
	at   ui.Rect
}

func (l *listScroll) Behind() int { return max(l.rows-l.at.H, 0) }
func (l *listScroll) Scrolled() int {
	if l.top == nil {
		return 0
	}
	return l.Behind() - max(min(*l.top, l.Behind()), 0)
}
func (l *listScroll) Roll(n int) bool {
	if l.top == nil {
		return false
	}
	before := *l.top
	*l.top = max(min(before-n, l.Behind()), 0)
	return *l.top != before
}

// cells is the scrollbar of a block of the list, one cell for each of its rows.
func (c *Card) cells(l *listScroll) []string {
	return ui.ScrollCells(l, l.at.H, c.bar.Held() && c.barOf == l.at.Y)
}

// paintRows draws h rows from top, at row y of the list, and makes the entries
// take clicks. The last column is the scrollbar, drawn from bar, which is blank
// when it is nil.
func (c *Card) paintRows(at ui.Rect, y, h int, rows []listRow, top int, bar []string) (lines []string) {
	top = max(min(top, len(rows)-h), 0)
	cell := func(n int) string {
		if n < len(bar) {
			return bar[n]
		}
		return " "
	}
	for n := range h {
		i := top + n
		if i >= len(rows) {
			lines = append(lines, ui.Line("", at.W-1, nil)+cell(n))
			continue
		}
		r, place := rows[i], ui.Rect{X: at.X, Y: at.Y + y + n, W: at.W, H: 1}
		var bg color.Color
		mark := " "
		switch {
		case r.entry < 0:
		case r.entry == c.sel:
			bg = ui.Selected
			mark = ui.Ink(theme.Pink, bg).Render("▌")
			if c.focus != changesList {
				mark = ui.Ink(theme.Muted, bg).Render("▌")
			}
		case c.host.Look().Hovered(place):
			bg = ui.Selected
			mark = ui.Ink(theme.Text, bg).Render(" ")
		}
		lines = append(lines, ui.Line(mark+r.draw(bg), at.W-1, bg)+cell(n))
		if r.entry < 0 {
			continue
		}
		entry := r.entry
		c.zone(place, func() tea.Cmd {
			c.focusOn(changesList)
			cmd := c.selectEntry(entry)
			if c.areas().diff.W == 0 || c.areas().list.W == 0 {
				c.focusOn(changesDiff)
			}
			return cmd
		})
		if entry < len(c.repo.Files) {
			c.zone(ui.Rect{X: at.X, Y: place.Y, W: 4, H: 1}, func() tea.Cmd { return c.toggleFile(entry) })
		}
	}
	return lines
}

// diffRow is a row of the diff: a heading, a line of code, or a blank.
type diffRow struct {
	hunk int // of the marked file, or -1
	head bool
	text string
	bg   color.Color
}

// diffRows are the rows of the diff of the entry marked. They are made once for
// each diff that is read, with the colors of its language, which take long: the
// card is drawn at each move of the mouse, and must not do that work again.
func (c *Card) diffRows(onFile, onCommit bool) []diffRow {
	if c.shown != c.key() {
		return nil
	}
	if c.rowsFor == (rowsKey{c.diffGen, c.shown}) && c.rows != nil {
		return c.rows
	}
	rows := c.buildRows(onFile, onCommit)
	c.rows, c.rowsFor = rows, rowsKey{c.diffGen, c.shown}
	return rows
}

type rowsKey struct {
	gen   int
	shown string
}

func (c *Card) buildRows(onFile, onCommit bool) []diffRow {
	var all []diffRow
	gutter := ui.Paint(ui.Border).Render(" │ ")
	if c.shown == c.key() {
		for _, f := range c.diff {
			if onCommit && f.Path != "" {
				dir, name := splitName(f.Path)
				all = append(all, diffRow{-1, false, " " + ui.Paint(ui.KindColor(f.Path)).Render(c.host.Look().Icons.Doc) + "  " +
					ui.Paint(theme.Muted).Render(dir) + ui.Paint(theme.Silver).Bold(true).Render(name), nil})
			}
			for i, h := range f.Hunks {
				n := -1
				if onFile {
					n = i
				}
				all = append(all, diffRow{n, true, h.Title, nil})
				code := make([]string, len(h.Rows))
				for j, r := range h.Rows {
					code[j] = r.Text
				}
				if colored := ui.Colorize(f.Path, strings.Join(code, "\n")); len(colored) >= len(code) {
					code = colored
				}
				for j, r := range h.Rows {
					mark, bg := " ", color.Color(nil)
					switch r.Sign {
					case '+':
						mark, bg = ui.Paint(ui.Green).Render("+"), theme.DiffAddBg
					case '-':
						mark, bg = ui.Paint(theme.Red).Render("−"), theme.DiffDelBg
					}
					all = append(all, diffRow{n, false, ui.Paint(theme.Muted).Render(fmt.Sprintf("%5d", r.Number)) +
						gutter + mark + " " + code[j] + ansi.ResetStyle, bg})
				}
				all = append(all, diffRow{-1, false, "", nil})
			}
			if f.Note != "" {
				all = append(all, diffRow{-1, false, "  " + ui.Paint(theme.Amber).Render(f.Note), nil}, diffRow{-1, false, "", nil})
			}
		}
	}
	return append(all[:0:0], all...)
}

// markBox is the box that says how much of something the next commit takes.
func (c *Card) markBox(some, all bool, bg color.Color) string {
	switch {
	case all:
		return ui.Ink(ui.Green, bg).Render(c.host.Look().Icons.Checked)
	case some:
		return ui.Ink(theme.Amber, bg).Render(c.host.Look().Icons.Partial)
	}
	return ui.Ink(theme.Gray, bg).Render(c.host.Look().Icons.Unchecked)
}

func statusColor(letter string) color.Color {
	switch letter {
	case "A":
		return ui.Green
	case "D", "!":
		return theme.Red
	}
	return theme.Amber
}

// splitName parts a path into its folder, with the slash, and its name.
func splitName(path string) (dir, name string) {
	path = ui.OneLine(path)
	i := strings.LastIndexByte(path, '/') + 1
	return path[:i], path[i:]
}

func (c *Card) changedRow(f gitrepo.File, width int, bg color.Color) string {
	some, all := f.Marked()
	dir, name := splitName(f.Path)
	space := func(n int) string { return ui.Ink(theme.Text, bg).Render(strings.Repeat(" ", n)) }
	s := space(1) + c.markBox(some, all, bg) + space(2) + ui.Ink(theme.Silver, bg).Render(name)
	if left := width - ansi.StringWidth(s) - 6; dir != "" && left >= 4 {
		s += space(2) + ui.Ink(theme.Muted, bg).Render(ui.Tail(strings.TrimSuffix(dir, "/"), left))
	}
	letter := f.Letter()
	return ui.Line(s, width-3, bg) + space(1) + ui.Ink(statusColor(letter), bg).Bold(true).Render(letter) + space(1)
}

// age is how long ago, short.
func age(at time.Time) string {
	switch d := time.Since(at); {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + "m"
	case d < 24*time.Hour:
		return strconv.Itoa(int(d.Hours())) + "h"
	case d < 365*24*time.Hour:
		return strconv.Itoa(int(d.Hours()/24)) + "d"
	default:
		return strconv.Itoa(int(d.Hours()/24/365)) + "y"
	}
}

// maxLanes is how many lines of the graph are drawn side by side.
const maxLanes = 6

// laneColors paint the lines of the graph, one for each lane in turn. They are
// colors of the 256 set, so that a lane keeps its own in any terminal; the
// first is the one of the main line.
var laneColors = []color.Color{
	lipgloss.Color("75"),  // blue
	lipgloss.Color("177"), // orchid
	lipgloss.Color("114"), // green
	lipgloss.Color("215"), // orange
	lipgloss.Color("80"),  // teal
	lipgloss.Color("204"), // rose
	lipgloss.Color("220"), // amber
}

// graphRow is the lines left of the commit at i.
func (c *Card) graphRow(i int) []gitrepo.Cell {
	if i < len(c.graph) {
		return c.graph[i]
	}
	return nil
}

// labelStyle is how a branch or a tag is painted: on its own color, as a badge.
func labelStyle(k gitrepo.LabelKind) (fg, bg color.Color) {
	switch k {
	case gitrepo.LabelHead:
		return lipgloss.Color("232"), lipgloss.Color("75") // the branch checked out
	case gitrepo.LabelRemote:
		return lipgloss.Color("252"), lipgloss.Color("238")
	case gitrepo.LabelTag:
		return lipgloss.Color("232"), lipgloss.Color("220")
	}
	return lipgloss.Color("232"), lipgloss.Color("114")
}

// labels draws the names on a commit as badges, as many as there is room for.
func labels(l gitrepo.Commit, room int) string {
	var s strings.Builder
	used, shown := 0, 0
	for _, label := range l.Labels {
		text := " " + ansi.Truncate(label.Name, 20, "…") + " "
		if w := ansi.StringWidth(text) + 1; used+w > room {
			break
		} else {
			used += w
		}
		fg, bg := labelStyle(label.Kind)
		s.WriteString(ui.Ink(fg, bg).Bold(label.Kind == gitrepo.LabelHead).Render(text) + " ")
		shown++
	}
	if more := len(l.Labels) - shown; more > 0 && used+4 <= room {
		s.WriteString(ui.Paint(theme.Muted).Render("+"+strconv.Itoa(more)) + " ")
	}
	return s.String()
}

// commitRow draws a commit: its place in the graph, the names on it, what it said,
// and how long ago.
func commitRow(l gitrepo.Commit, graph []gitrepo.Cell, unsent bool, width int, bg color.Color) string {
	var s strings.Builder
	s.WriteString(ui.Ink(theme.Text, bg).Render(" "))
	for _, cell := range graph {
		fg := color.Color(ui.Border)
		if cell.Lane >= 0 {
			fg = laneColors[cell.Lane%len(laneColors)]
		}
		r := string(cell.R)
		if unsent && cell.R == '●' {
			r, fg = "○", theme.Amber // not sent yet
		}
		s.WriteString(ui.Ink(fg, bg).Render(r))
	}
	s.WriteString(ui.Ink(theme.Text, bg).Render(" "))
	when := ui.Ink(theme.Muted, bg).Render(fmt.Sprintf("%4s ", age(l.At)))
	room := width - 5 - ansi.StringWidth(s.String())
	// The names stay only where the subject still has room to be read.
	if badges := labels(l, room-12); badges != "" {
		s.WriteString(badges)
	}
	s.WriteString(ui.Ink(theme.Silver, bg).Render(l.Subject))
	return ui.Line(ansi.Truncate(s.String(), width-6, "…"), width-5, bg) + when
}

// tinted paints bg behind s, across width, through the colors s has of its own.
func tinted(s string, width int, bg color.Color) string {
	back := lipgloss.NewStyle().Background(bg)
	if ui.Light { // where the text with no color of its own is dark, as bg is
		back = back.Foreground(theme.Bright)
	}
	on := strings.TrimSuffix(back.Render(" "), " \x1b[m")
	s = ansi.Truncate(s, width, "…")
	pad := strings.Repeat(" ", max(width-ansi.StringWidth(s), 0))
	s = strings.NewReplacer("\x1b[m", "\x1b[m"+on, "\x1b[0m", "\x1b[0m"+on).Replace(s)
	return on + s + pad + ansi.ResetStyle
}

// drawDiff draws the diff of the entry marked.
func (c *Card) drawDiff(at ui.Rect) []string {
	_, onFile := c.file()
	commit, onCommit := c.commit()
	title := " "
	if at.X == c.areas().card.X+1 { // alone: there is a way back
		c.zone(ui.Rect{X: at.X, Y: at.Y, W: ui.CloseWidth, H: 1}, func() tea.Cmd { c.focusOn(changesList); return nil })
		title += ui.Paint(theme.Lavender).Bold(true).Render(c.host.Look().Icons.Back) + "  "
	}
	if f, ok := c.file(); ok {
		dir, name := splitName(f.Path)
		title += ui.Paint(theme.Muted).Render(dir) + ui.Paint(theme.Bright).Bold(true).Render(name)
	} else if onCommit {
		title += ui.Paint(theme.Amber).Render(commit.Hash) + "  " + ui.Paint(theme.Bright).Bold(true).Render(commit.Subject)
		for _, ref := range commit.Refs {
			title += "  " + ui.Paint(theme.Lavender).Render(ref)
		}
		title += "   " + ui.Paint(theme.Muted).Render(commit.Author+" · "+age(commit.At))
	}

	all := c.diffRows(onFile, onCommit)

	view := max(at.H-2, 1)
	if c.follow {
		for i, r := range all {
			if r.head && r.hunk == c.hunk && (i < c.diffTop || i >= c.diffTop+view-4) {
				c.diffTop = i
			}
		}
		c.follow = false
	}
	c.diffTop = max(min(c.diffTop, len(all)-view), 0)

	warn := ""
	if c.warn != "" {
		warn = " " + c.host.Look().Pill(" "+ansi.Truncate(c.warn, max(at.W-5, 1), "…")+" ", theme.Surface, theme.Amber)
	}
	buttons := ""
	if _, ok := c.current(); ok && at.W >= 40 {
		const send, drop = " → send to agent ", " discard "
		x := at.X + at.W - ansi.StringWidth(drop) - 1
		ink, fill := color.Color(theme.Bright), color.Color(theme.Purple)
		if !c.host.CanSend() { // dimmed, and a click says why
			ink, fill = theme.Gray, ui.Selected
		}
		buttons = c.button(x-ansi.StringWidth(send)-1, at.Y, send, ink, fill, func() tea.Cmd { c.sendHunk(); return nil }) +
			" " + c.button(x, at.Y, drop, theme.Lavender, ui.Selected, func() tea.Cmd {
			c.focusOn(changesDiff) // it is the part marked that goes
			c.askDiscard()
			return nil
		}) + " "
	}
	room := at.W - ansi.StringWidth(buttons)
	lines := []string{ui.Line(ansi.Truncate(title, room, "…"), room, nil) + buttons, ui.Line(warn, at.W, nil)}
	for n := range view {
		i := c.diffTop + n
		if i >= len(all) {
			s := ""
			if i == 0 && c.ready && c.err == "" && c.entries() == 0 {
				s = ui.Paint(theme.Muted).Render("  Nothing to show.")
			}
			lines = append(lines, ui.Line(s, at.W, nil))
			continue
		}
		r, y := all[i], at.Y+2+n
		bar := " "
		if r.hunk >= 0 && r.hunk == c.hunk && c.focus == changesDiff {
			bar = ui.Paint(theme.Pink).Render("▌")
		}
		if r.hunk >= 0 {
			hunk := r.hunk
			c.zone(ui.Rect{X: at.X, Y: y, W: at.W, H: 1}, func() tea.Cmd { c.hunk = hunk; c.focusOn(changesDiff); return nil })
		}
		switch {
		case r.head && r.hunk >= 0:
			lines = append(lines, bar+c.hunkHead(r.hunk, ui.Rect{X: at.X + 1, Y: y, W: at.W - 1, H: 1}))
		case r.head:
			lines = append(lines, ui.Line("   "+ui.Paint(theme.Muted).Render(r.text), at.W, nil))
		case r.bg != nil:
			lines = append(lines, bar+tinted(r.text, at.W-1, r.bg))
		default:
			lines = append(lines, bar+ui.Line(ansi.Truncate(r.text, at.W-1, "…")+ansi.ResetStyle, at.W-1, nil))
		}
	}
	return lines
}

// hunkHead is the line over a part of the file, with its box.
func (c *Card) hunkHead(n int, at ui.Rect) string {
	h := c.diff[0].Hunks[n]
	name := color.Color(theme.Gray)
	if h.Staged {
		name = theme.Silver
	}
	c.zone(ui.Rect{X: at.X, Y: at.Y, W: 4, H: 1}, func() tea.Cmd {
		c.hunk = n
		c.focusOn(changesDiff)
		return c.toggleHunk()
	})
	s := ansi.Truncate(" "+c.markBox(h.Staged, h.Staged, nil)+"  "+ui.Paint(name).Render(h.Title)+" ", at.W-1, "…")
	return ui.Line(s+ui.Paint(ui.Border).Render(strings.Repeat("─", max(at.W-1-ansi.StringWidth(s), 0))), at.W, nil)
}

func (c *Card) footer(width int) string {
	if c.ask != "" {
		return ui.Ask(c.ask, width)
	}
	if c.pick != nil {
		return c.pickFooter(width)
	}
	keys := [][2]string{{"↑↓", "choose"}, {"→", "diff"}, {"space", "mark"}, {"a", "all"}, {"c", "message"},
		{"d", "discard"}, {"b", "branches"}, {"p/P", "pull/push"}, {"esc", "close"}}
	switch c.focus {
	case changesDiff:
		keys = [][2]string{{"↑↓", "part"}, {"←", "back"}, {"space", "mark"}, {"s", "send to agent"},
			{"d", "discard"}, {"c", "message"}}
	case changesMessage:
		keys = [][2]string{{"enter", "commit"}, {"esc", "back"}}
	}
	return ui.Foot(c.busy+c.said, keys, width)
}
