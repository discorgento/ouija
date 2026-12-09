// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package changes

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes/gitrepo"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// picker is the list of branches that takes the place of the changes, to go to
// one, make one or delete one.
type picker struct {
	items    []gitrepo.Branch
	loaded   bool
	err      string
	sel      int // an index of items
	top      int // the first row of the list in sight
	naming   bool
	name     textinput.Model
	from     string // the branch a new one starts from; empty for where the repository is
	leaving  bool   // the card goes back to the changes once the command is done
	rowsHigh int    // how many rows of the list are in sight, for the keys that page
	menu     *pickMenu
	hits     []pickHit // where each branch is drawn, for the right button
}

// pickHit is the place of a branch on the screen.
type pickHit struct {
	at   ui.Rect
	item int
}

// pickMenu is the menu of a branch, opened with the right button.
type pickMenu struct {
	item    int
	at      ui.Rect // where it was drawn
	from    ui.Rect // where the mouse opened it
	entries []menuEntry
	sel     int
}

type menuEntry struct {
	label string
	do    func() tea.Cmd
}

type branchesMsg struct {
	items []gitrepo.Branch
	err   error
}

// openBranches shows the branches in place of the changes.
func (c *Card) openBranches() tea.Cmd {
	if !c.ready || c.err != "" {
		return nil
	}
	name := textinput.New()
	name.Prompt = ""
	name.Placeholder = "name of the new branch"
	name.CharLimit = 200
	styles := name.Styles()
	styles.Focused.Text, styles.Blurred.Text = ui.Paint(theme.Bright), ui.Paint(theme.Silver)
	styles.Focused.Placeholder, styles.Blurred.Placeholder = ui.Paint(theme.Muted), ui.Paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	name.SetStyles(styles)
	c.pick = &picker{name: name}
	c.input.Blur()
	return c.readBranches()
}

func (c *Card) readBranches() tea.Cmd {
	dir := c.repo.Root
	return plugins.Reply(c, func() tea.Msg {
		items, err := gitrepo.Branches(dir)
		return branchesMsg{items, err}
	})
}

// takeBranches keeps what was read, and puts the mark on the branch it is on the
// first time.
func (c *Card) takeBranches(msg branchesMsg) {
	p := c.pick
	if p == nil {
		return
	}
	if msg.err != nil {
		p.err = ui.OneLine(msg.err.Error())
		return
	}
	var keep string
	if p.loaded && p.sel < len(p.items) {
		keep = p.items[p.sel].Name
	}
	p.items, p.err = msg.items, ""
	p.sel = 0
	for i, b := range p.items {
		if keep != "" && b.Name == keep || keep == "" && b.Current {
			p.sel = i
			break
		}
	}
	p.loaded = true
}

func (c *Card) closeBranches() { c.pick = nil }

// branch is the one marked.
func (p *picker) branch() (gitrepo.Branch, bool) {
	if p.sel < 0 || p.sel >= len(p.items) {
		return gitrepo.Branch{}, false
	}
	return p.items[p.sel], true
}

func (c *Card) pickKey(msg tea.KeyPressMsg) tea.Cmd {
	p, key := c.pick, msg.String()
	if p.menu != nil {
		return c.menuKey(key)
	}
	if p.naming {
		switch key {
		case "esc", "ctrl+q":
			p.naming, p.from = false, ""
			p.name.Blur()
			p.name.SetValue("")
		case "enter":
			name := strings.TrimSpace(p.name.Value())
			if name == "" {
				c.said = "Write the name first."
				return nil
			}
			root, from := c.repo.Root, p.from
			p.leaving = true
			return c.do("Creating…", "On "+ui.OneLine(name)+".", false, func() error { return gitrepo.NewBranchFrom(root, name, from) })
		default:
			var cmd tea.Cmd
			p.name, cmd = p.name.Update(msg)
			return cmd
		}
		return nil
	}
	page := max(p.rowsHigh-1, 1)
	switch key {
	case "esc", "q", "b", "ctrl+q":
		c.closeBranches()
	case "ctrl+c":
		c.host.Close()
	case "up", "k":
		p.sel = max(p.sel-1, 0)
	case "down", "j":
		p.sel = min(p.sel+1, max(len(p.items)-1, 0))
	case "pgup":
		p.sel = max(p.sel-page, 0)
	case "pgdown":
		p.sel = min(p.sel+page, max(len(p.items)-1, 0))
	case "home":
		p.sel = 0
	case "end":
		p.sel = max(len(p.items)-1, 0)
	case "enter":
		return c.goToBranch()
	case "n":
		p.naming = true
		return p.name.Focus()
	case "d":
		c.askDeleteBranch()
	case "f":
		return c.fetchBranches()
	}
	return nil
}

func (c *Card) goToBranch() tea.Cmd {
	b, ok := c.pick.branch()
	if !ok {
		return nil
	}
	if b.Current {
		c.said = "You are on " + ui.OneLine(b.Name) + "."
		return nil
	}
	root := c.repo.Root
	c.pick.leaving = true
	return c.do("Switching…", "On "+ui.OneLine(b.Name)+".", false, func() error { return gitrepo.Checkout(root, b) })
}

func (c *Card) fetchBranches() tea.Cmd {
	root := c.repo.Root
	return c.do("Fetching…", "Fetched.", false, func() error { return gitrepo.Fetch(root) })
}

// askDeleteBranch asks before a local branch goes.
func (c *Card) askDeleteBranch() {
	b, ok := c.pick.branch()
	switch {
	case !ok || c.busy != "":
		return
	case b.Remote:
		c.said = "Only the branches of this repository can be deleted here."
		return
	case b.Current:
		c.said = "Go to another branch first."
		return
	}
	root := c.repo.Root
	c.ask = "Delete branch " + ui.OneLine(b.Name) + "? Git keeps it if it has unmerged commits."
	c.yes = func() tea.Cmd {
		return c.do("Deleting…", "Deleted "+ui.OneLine(b.Name)+".", false, func() error { return gitrepo.DeleteBranch(root, b) })
	}
}

// askMerge asks before a branch is brought into the one the repository is on.
func (c *Card) askMerge() {
	b, ok := c.pick.branch()
	switch {
	case !ok || c.busy != "":
		return
	case b.Current:
		c.said = "That is the branch you are on."
		return
	case c.repo.Merging:
		c.said = "Finish or abort the merge in progress first."
		return
	}
	root, into := c.repo.Root, ui.OneLine(c.repo.Branch)
	c.ask = "Merge " + ui.OneLine(b.Name) + " into " + into + "?"
	c.yes = func() tea.Cmd {
		c.pick.leaving = true
		return c.do("Merging…", "Merged "+ui.OneLine(b.Name)+" into "+into+".", false, func() error { return gitrepo.Merge(root, b) })
	}
}

// askAbortMerge asks before a merge that stopped is given up.
func (c *Card) askAbortMerge() tea.Cmd {
	if !c.repo.Merging || c.busy != "" {
		return nil
	}
	root := c.repo.Root
	c.ask = "Abort the merge? What you solved so far is lost."
	c.yes = func() tea.Cmd {
		return c.do("Aborting…", "Merge aborted.", false, func() error { return gitrepo.AbortMerge(root) })
	}
	return nil
}

// afterDone tells the picker how a command ended: it goes away when the user
// went somewhere, and reads again when something was deleted or fetched.
func (c *Card) afterDone(failed bool) tea.Cmd {
	p := c.pick
	if p == nil {
		return nil
	}
	if p.leaving && !failed {
		c.pick = nil
		return nil
	}
	p.leaving = false
	if !failed {
		p.naming, p.from = false, ""
		return c.readBranches()
	}
	return nil
}

// openMenu opens the menu of the branch at item, where the mouse is.
func (c *Card) openMenu(item int, x, y int) tea.Cmd {
	p := c.pick
	if item < 0 || item >= len(p.items) {
		return nil
	}
	b := p.items[item]
	p.sel = item
	var entries []menuEntry
	if !b.Current {
		entries = append(entries, menuEntry{"↵  Go to this branch", c.goToBranch})
	}
	if !b.Current {
		entries = append(entries, menuEntry{"⇄  Merge into " + ui.OneLine(c.repo.Branch), func() tea.Cmd { c.askMerge(); return nil }})
	}
	entries = append(entries, menuEntry{"+  New branch from here…", func() tea.Cmd {
		p.from, p.naming = b.Name, true
		return p.name.Focus()
	}})
	if !b.Remote && !b.Current {
		entries = append(entries, menuEntry{"✕  Delete this branch", func() tea.Cmd { c.askDeleteBranch(); return nil }})
	}
	w := 0
	for _, e := range entries {
		w = max(w, ansi.StringWidth(e.label))
	}
	p.menu = &pickMenu{item: item, from: ui.Rect{X: x, Y: y, W: w + 4, H: len(entries) + 2}, entries: entries}
	return nil
}

// menuKey takes the keys while a menu is open.
func (c *Card) menuKey(key string) tea.Cmd {
	m := c.pick.menu
	switch key {
	case "up", "k":
		m.sel = max(m.sel-1, 0)
	case "down", "j":
		m.sel = min(m.sel+1, len(m.entries)-1)
	case "enter":
		do := m.entries[m.sel].do
		c.pick.menu = nil
		return do()
	default:
		c.pick.menu = nil
	}
	return nil
}

// pickRow is a row of the list of branches.
type pickRow struct {
	item int // or -1 for a heading
	text func(marked, hot bool) string
}

func (c *Card) pickRows(width int) (rows []pickRow) {
	p := c.pick
	heading := func(s string, n int) pickRow {
		label := "  " + ui.Paint(theme.Gray).Bold(true).Render(s) + ui.Paint(theme.Muted).Render(fmt.Sprintf("  %d ", n))
		line := ui.Paint(ui.Border).Render(strings.Repeat("─", max(width-ansi.StringWidth(label), 0)))
		return pickRow{-1, func(bool, bool) string { return label + line }}
	}
	nameW, local, remote := 16, 0, 0
	for _, b := range p.items {
		nameW = max(nameW, min(ansi.StringWidth(b.Name), width/3))
		if b.Remote {
			remote++
		} else {
			local++
		}
	}
	section := ""
	for i, b := range p.items {
		want := "LOCAL"
		if b.Remote {
			want = "REMOTE"
		}
		if want != section {
			if section != "" {
				rows = append(rows, pickRow{-1, func(bool, bool) string { return "" }})
			}
			section = want
			n := local
			if b.Remote {
				n = remote
			}
			rows = append(rows, heading(section, n))
		}
		rows = append(rows, pickRow{i, func(marked, hot bool) string { return c.branchRow(b, width, nameW, marked, hot) }})
	}
	return rows
}

// branchRow is a branch in columns: the dot of the one it is on, the bar of the
// one marked, the name, how far it is from what it follows, what its last commit
// said and when, and its hash.
func (c *Card) branchRow(b gitrepo.Branch, width, nameW int, marked, hot bool) string {
	mark, dot := " ", "  "
	if marked {
		mark = ui.Paint(theme.Pink).Render("▌")
	}
	name := ui.Paint(theme.Silver)
	switch {
	case b.Current:
		dot = ui.Paint(ui.Green).Render("● ")
		name = ui.Paint(theme.Bright).Bold(true)
	case marked:
		name = ui.Paint(theme.Bright).Bold(true)
	case b.Remote:
		name = ui.Paint(theme.Gray)
	}
	if hot {
		name = name.Underline(true)
	}
	track := ""
	switch {
	case b.Gone:
		track = ui.Paint(theme.Red).Render("gone")
	case b.Ahead > 0 || b.Behind > 0:
		var parts []string
		if b.Ahead > 0 {
			parts = append(parts, fmt.Sprintf("↑%d", b.Ahead))
		}
		if b.Behind > 0 {
			parts = append(parts, fmt.Sprintf("↓%d", b.Behind))
		}
		track = ui.Paint(theme.Amber).Render(strings.Join(parts, " "))
	case b.Upstream != "":
		track = ui.Paint(theme.Green).Render("✓")
	}
	const trackW, whenW, hashW = 7, 16, 7
	left := " " + mark + " " + dot + ui.Line(name.Render(ansi.Truncate(b.Name, nameW, "…")), nameW, nil) + "  " + ui.Line(track, trackW, nil)
	tail := ui.Line(ui.Paint(theme.Muted).Render(b.When), whenW, nil) + ui.Paint(theme.Muted).Render(b.Hash)
	room := width - ansi.StringWidth(left) - 2 - whenW - hashW - 2
	subject := ""
	if room >= 12 {
		subject = ui.Line(ui.Paint(theme.Gray).Render(ansi.Truncate(b.Subject, room, "…")), room, nil)
	}
	return ui.Line(left+"  "+subject+"  "+tail+" ", width, nil)
}

// drawPick is the body of the card while the branches are shown: its heading with
// the buttons, a line for the name of a new branch, and the list in a column in
// the middle, which reads better than rows that reach from one edge to the other.
func (c *Card) drawPick(a changesAreas) []string {
	p := c.pick
	c.paneFiles, c.paneLog = ui.Rect{}, ui.Rect{}
	p.hits = p.hits[:0]
	inner, high := a.card.W-2, a.card.H-6
	x0, y0 := a.card.X+1, a.card.Y+3
	look := c.host.Look()

	newLabel, fetchLabel := " + new branch ", " ↻ fetch "
	fx := x0 + inner - ansi.StringWidth(fetchLabel) - 1
	nx := fx - ansi.StringWidth(newLabel) - 1
	buttons := c.button(nx, y0, newLabel, theme.Lavender, ui.Selected, func() tea.Cmd {
		p.from, p.naming = "", true
		return p.name.Focus()
	}) + " " + c.button(fx, y0, fetchLabel, theme.Lavender, ui.Selected, c.fetchBranches)
	count := ""
	if p.loaded {
		count = ui.Paint(theme.Muted).Render(fmt.Sprintf("  %d", len(p.items)))
	}
	title := " " + ui.Paint(theme.Lavender).Bold(true).Render(look.Icons.Branch+" BRANCHES") + count
	lines := []string{ui.Line(title, nx-x0, nil) + buttons + " "}

	if p.naming {
		from := c.repo.Branch
		if p.from != "" {
			from = p.from
		}
		p.name.SetWidth(max(inner-26, 8))
		prompt := ui.Paint(theme.Muted).Render(" new branch from " + ansi.Truncate(ui.OneLine(from), 24, "…") + ": ")
		lines = append(lines, ui.Line(prompt+p.name.View(), inner, nil))
	} else {
		lines = append(lines, ui.Line(ui.Paint(ui.Border).Render(strings.Repeat("─", inner)), inner, nil))
	}

	cw := min(inner-4, 112)
	off := max((inner-cw)/2, 0)
	pad := strings.Repeat(" ", off)
	view := max(high-2, 1)
	p.rowsHigh = view
	switch {
	case p.err != "":
		lines = append(lines, ui.Line(pad+ui.Paint(theme.Red).Render(ansi.Truncate(p.err, cw, "…")), inner, nil))
	case !p.loaded:
		lines = append(lines, ui.Line(pad+ui.Paint(theme.Muted).Render("Reading the branches…"), inner, nil))
	default:
		rows := c.pickRows(cw)
		at := 0 // the row of the one marked
		for i, r := range rows {
			if r.item == p.sel {
				at = i
			}
		}
		if at < p.top {
			p.top = at
		}
		if at >= p.top+view {
			p.top = at - view + 1
		}
		p.top = max(min(p.top, len(rows)-view), 0)
		for i := range view {
			if p.top+i >= len(rows) {
				break
			}
			r := rows[p.top+i]
			hot := false
			if r.item >= 0 {
				item := r.item
				rect := ui.Rect{X: x0, Y: y0 + 2 + i, W: inner, H: 1}
				hot = look.Hovered(rect) && p.menu == nil
				p.hits = append(p.hits, pickHit{rect, item})
				c.zone(rect, func() tea.Cmd {
					if p.sel == item {
						return c.goToBranch()
					}
					p.sel = item
					return nil
				})
			}
			lines = append(lines, ui.Line(pad+r.text(r.item == p.sel, hot), inner, nil))
		}
	}
	for len(lines) < high {
		lines = append(lines, ui.Line("", inner, nil))
	}
	lines = lines[:high]
	if p.menu != nil {
		c.overlayMenu(lines, ui.Rect{X: x0, Y: y0, W: inner, H: high})
	}
	return lines
}

// overlayMenu draws the menu of a branch over the body, where the mouse opened
// it, or as near as the card allows.
func (c *Card) overlayMenu(lines []string, body ui.Rect) {
	m := c.pick.menu
	w, h := m.from.W, m.from.H
	x := min(max(m.from.X, body.X), body.X+body.W-w)
	y := min(max(m.from.Y, body.Y), body.Y+body.H-h)
	m.at = ui.Rect{X: x, Y: y, W: w, H: h}
	look := c.host.Look()
	var content []string
	for i, e := range m.entries {
		rect := ui.Rect{X: x + 1, Y: y + 1 + i, W: w - 2, H: 1}
		hot := look.Hovered(rect)
		style := ui.Paint(theme.Silver)
		mark := " "
		if i == m.sel || hot {
			style, mark = ui.Paint(theme.Bright).Bold(true), ui.Paint(theme.Pink).Render("▌")
		}
		content = append(content, mark+" "+style.Render(e.label)+" ")
		do := e.do
		c.zone(rect, func() tea.Cmd {
			c.pick.menu = nil
			return do()
		})
	}
	ui.Paste(lines, ui.Rect{X: x - body.X, Y: y - body.Y, W: w, H: h}, ui.Box("", content, w, theme.Lavender), body.W)
}

// pickFooter is the keys of the list of branches.
func (c *Card) pickFooter(width int) string {
	keys := [][2]string{{"↑↓", "choose"}, {"enter", "go to"}, {"n", "new"}, {"d", "delete"}, {"f", "fetch"},
		{"right click", "menu"}, {"esc", "back"}}
	switch {
	case c.pick.naming:
		keys = [][2]string{{"enter", "create"}, {"esc", "cancel"}}
	case c.pick.menu != nil:
		keys = [][2]string{{"↑↓", "choose"}, {"enter", "do it"}, {"esc", "close"}}
	}
	return ui.Foot(c.busy+c.said, keys, width)
}

// pickWheel scrolls the list of branches.
func (c *Card) pickWheel(by int) { c.pick.top = max(c.pick.top+by, 0) }

// rightClick opens the menu of the branch under the mouse.
func (c *Card) rightClick(x, y int) tea.Cmd {
	for _, h := range c.pick.hits {
		if h.at.Has(x, y) {
			return c.openMenu(h.item, x, y)
		}
	}
	return nil
}
