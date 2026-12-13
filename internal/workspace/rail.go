// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// A hidden sidebar leaves a rail: the projects and the agents as a mark and a
// short name each, so that who needs the user stays in sight and one click away. A
// window too small for it gives the whole width to the terminals.

const (
	railW         = 14
	railMinWidth  = 70
	railMinHeight = 12
)

type railKind int

const (
	railNew railKind = iota
	railProject
	railAgent
	railFeedback
	railUpdate
	railShow
	railRule
)

type railItem struct {
	kind    railKind
	y       int
	project *project
	agent   agent
	title   string // of a rule that heads a list
}

func (w *workspace) railShown() bool {
	return w.collapsed && w.width >= railMinWidth && w.height >= railMinHeight
}

// railPlan is the list of the rail, and which of it shows.
type railPlan struct {
	tree         []railItem // the projects, with their agents under them
	top          int        // the row of the first that shows
	first, count int
}

func (w *workspace) railRows() (s railPlan) {
	if !w.railShown() {
		return s
	}
	foot := w.logoRow()
	s.top = buttonRow + 4
	end := foot - 2 // the feedback and the rule over » are under it
	if w.newer.Version != "" {
		end = foot - 3
	}
	agents := w.agents()
	upTo := 0 // the rows of the tree down to the end of the current project
	for i, p := range w.projects {
		s.tree = append(s.tree, railItem{kind: railProject, project: p})
		for _, a := range agents {
			if a.project == p {
				s.tree = append(s.tree, railItem{kind: railAgent, project: p, agent: a})
			}
		}
		if i == w.cursor-1 {
			upTo = len(s.tree)
		}
	}
	room := max(end-s.top, 0)
	s.count = min(len(s.tree), room)
	s.first = min(max(upTo-room, 0), len(s.tree)-s.count)
	if w.byWheel(w.railHand) {
		s.first = min(w.railFrom, len(s.tree)-s.count)
	}
	return s
}

// wheelRail scrolls the list of the rail by one, and reports whether it had
// anything out of sight.
func (w *workspace) wheelRail(by int) bool {
	s := w.railRows()
	last := len(s.tree) - s.count
	if s.count == 0 || last <= 0 {
		return false
	}
	w.railFrom, w.railHand = min(max(s.first+by, 0), last), &handScroll{w.cursor, w.focused()}
	return true
}

// railMouse acts on the rail: the wheel and its scrollbar move the list, and a
// left click does what is under it.
func (w *workspace) railMouse(msg tea.MouseMsg) tea.Cmd {
	m := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		by := wheelStep(m.Button)
		// With everything in sight, the wheel moves the selection, as in the
		// sidebar.
		if by != 0 && !w.wheelRail(by) && !w.typing {
			w.cursor = min(max(w.cursor+by, 0), len(w.projects))
		}
	case tea.MouseClickMsg:
		if m.Button == tea.MouseLeft && !w.grabSideBar(m) {
			return w.railClick(m)
		}
	}
	return nil
}

// railItems is what the rail holds, at its rows: each project, with its agents
// under it. What does not fit is out of sight: the list follows the
// current project, unless the wheel or its scrollbar moved it.
func (w *workspace) railItems() []railItem {
	return w.railLayout(w.railRows())
}

// railLayout is railItems for a list already planned.
func (w *workspace) railLayout(s railPlan) (items []railItem) {
	if !w.railShown() {
		return nil
	}
	foot := w.logoRow()
	items = []railItem{{kind: railNew, y: buttonRow}, {kind: railRule, y: buttonRow + 2, title: "PROJ"}}
	if w.newer.Version != "" { // a row over the feedback tells of it
		items = append(items, railItem{kind: railUpdate, y: foot - 3})
	}
	for i, it := range s.tree[s.first : s.first+s.count] {
		it.y = s.top + i
		items = append(items, it)
	}
	return append(items, railItem{kind: railFeedback, y: foot - 2},
		railItem{kind: railRule, y: foot - 1}, railItem{kind: railShow, y: foot})
}

// railAt is the item of the rail under the cell at x, y.
func (w *workspace) railAt(x, y int) (railItem, bool) {
	if x < 0 || x >= railW {
		return railItem{}, false
	}
	for _, it := range w.railItems() {
		if it.y == y && it.kind != railRule {
			return it, true
		}
	}
	return railItem{}, false
}

// rail draws the lines of the rail.
func (w *workspace) rail(height int) []string {
	rows := make([]string, height)
	s := w.railRows()
	for _, it := range w.railLayout(s) {
		if it.y < 0 || it.y >= height {
			continue
		}
		over := w.hovered(Rect{X: 0, Y: it.y, W: railW, H: 1})
		var bg color.Color
		if over {
			bg = highlight
		}
		switch it.kind {
		case railRule:
			if it.title != "" {
				rows[it.y] = " " + paint(theme.Gray).Bold(true).Render(it.title) +
					outOfSight(s.first, len(s.tree)-s.first-s.count)
			} else {
				rows[it.y] = " " + paint(border).Render(strings.Repeat("─", railW-2))
			}
		case railNew:
			rows[it.y] = " " + w.footButton(w.icons.add+" new", over)
			// Who waits may be out of sight in the list: it is counted here.
			if n := w.waiting(); n > 0 {
				rows[it.y] += paint(theme.Amber).Bold(true).Render(" !" + strconv.Itoa(n))
			}
		case railShow:
			rows[it.y] = " " + w.footButton(w.icons.show, over)
			if w.newer.Version != "" {
				rows[it.y] += paint(softGreen).Bold(true).Render("↑")
			}
		case railUpdate:
			style := paint(softGreen).Bold(true)
			if over {
				style = paint(theme.Bright).Bold(true)
			}
			rows[it.y] = " " + style.Render("↑ update")
		case railFeedback:
			rows[it.y] = " " + w.bare("feedback", over)
		case railProject:
			name, lead := ink(theme.Silver, bg), ink(theme.Silver, bg).Render(" ")
			if i := w.cursor - 1; i >= 0 && i < len(w.projects) && w.projects[i] == it.project {
				bg = highlight
				name = ink(theme.Bright, bg).Bold(true)
				lead = ink(theme.Lavender, bg).Bold(true).Render("▌")
				if w.carried().project == it.project {
					lead = ink(theme.Pink, bg).Bold(true).Render(w.icons.along)
				}
			}
			mark, style := "●", paint(theme.Muted)
			if t := foremost(it.project.terms()); t != nil {
				mark, style = w.marker(t.command, t.shown())
			}
			rows[it.y] = railFill(lead+railLine(mark, style, w.name(it.project), w.railNumber(it.project), railW-1, name, bg), bg)
		case railAgent:
			a := it.agent
			name := ink(theme.Silver, bg)
			if w.isFocused(a) { // the bar and the fill are the project's
				name = ink(theme.Bright, bg).Bold(true)
			}
			mark, style := w.marker(a.name, a.project.tabs[a.tab].terms[a.term].shown())
			lead := ink(theme.Muted, bg).Render(" └ ")
			if w.carried().agent == a.project.tabs[a.tab].terms[a.term] {
				lead = ink(theme.Pink, bg).Bold(true).Render(" " + w.icons.along + " ")
			}
			rows[it.y] = railFill(lead+railLine(mark, style, a.name, "", railW-3, name, bg), bg)
		}
	}
	w.drawSideBars(rows, railW)
	return rows
}

// railPlace is the place in the list that dragging p to the row y of the rail
// asks for. Past the projects in sight it is the next one, so that the list
// follows. Projects differ in height with their agents, so one moves only once
// the mouse is where it will then be: or else two would keep trading places.
func (w *workspace) railPlace(p *project, y int) int {
	s, from := w.railRows(), slices.Index(w.projects, p)
	switch {
	case y < s.top:
		return from - 1
	case y >= s.top+s.count:
		return from + 1
	}
	// The first row of each project in the list, and the one after its last.
	first, after := map[*project]int{}, map[*project]int{}
	for i, it := range s.tree {
		of := it.project
		if it.kind == railAgent {
			of = it.agent.project
		}
		at := s.top + i - s.first
		if _, ok := first[of]; !ok {
			first[of] = at
		}
		after[of] = at + 1
	}
	blocks := make([]span, len(w.projects))
	for i, other := range w.projects {
		blocks[i] = span{first[other], after[other]}
	}
	return placeAt(blocks, from, y)
}

// railNumber tells apart the projects of one name, by their order; it is empty
// for a name of its own.
func (w *workspace) railNumber(p *project) string {
	name, n, at := w.name(p), 0, 0
	for _, other := range w.projects {
		if w.name(other) != name {
			continue
		}
		n++
		if other == p {
			at = n
		}
	}
	if n < 2 {
		return ""
	}
	return " " + strconv.Itoa(at)
}

// railFill carries the fill of a row on to the scrollbar, so that the one marked
// or under the mouse is filled whole.
func railFill(row string, bg color.Color) string {
	if bg == nil {
		return row
	}
	return row + ink(theme.Silver, bg).Render(strings.Repeat(" ", max(railW-1-ansi.StringWidth(row), 0)))
}

// railLine is a mark, a name cut to fit width cells, and the number that tells it
// apart, which is never cut.
func railLine(mark string, style lipgloss.Style, of, number string, width int, name lipgloss.Style, bg color.Color) string {
	if bg != nil {
		style = ui.Over(style, bg)
	}
	room := max(width-ansi.StringWidth(mark)-1-ansi.StringWidth(number), 1)
	of = ansi.Truncate(termsafe.Clean(of), room, "…")
	return style.Render(mark) + name.Render(" "+of+number)
}

// railHint says the whole name of what is under the mouse, beside it.
func (w *workspace) railHint() (string, Rect) {
	it, ok := w.railAt(w.mouseAt.X, w.mouseAt.Y)
	if w.mouseAt.W == 0 || !ok {
		return "", Rect{}
	}
	var text string
	switch it.kind {
	case railNew:
		text = "New project" + w.key("n", "")
	case railProject:
		text = w.name(it.project) + w.railNumber(it.project) + " · " + it.project.dir()
	case railAgent:
		text = it.agent.name + " in " + w.name(it.agent.project) + w.railNumber(it.agent.project)
	case railFeedback:
		text = "Report a problem or send feedback" + w.key("F", "")
	case railUpdate:
		text = w.updateNote()
	case railShow:
		text = "Show the sidebar" + w.key("b", "")
	}
	text = termsafe.Clean(text)
	return text, Rect{X: railW + 1, Y: it.y, W: min(ansi.StringWidth(text)+2, max(w.width-railW-1, 0)), H: 1}
}

// railClick acts on a left click on the rail.
func (w *workspace) railClick(m tea.Mouse) tea.Cmd {
	it, ok := w.railAt(m.X, m.Y)
	if !ok {
		return nil
	}
	switch it.kind {
	case railNew:
		w.newProject()
	case railProject:
		for i, p := range w.projects {
			if p == it.project {
				w.cursor, w.typing = i+1, true
				w.held = &drag{project: p} // a drag moves it
			}
		}
	case railAgent:
		a := it.agent
		held := &drag{project: a.project, agent: a.project.tabs[a.tab].terms[a.term]}
		w.show(a)
		w.held = held // a drag moves it
	case railUpdate:
		return w.actOnUpdate()
	case railFeedback:
		return w.askFeedback()
	case railShow:
		w.toggleSidebar()
	}
	return nil
}
