// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package flow

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// minW is the narrowest the card is, for its keys to fit.
const minW = 64

// chrome is the rows of the card that are not the chart: the frame, the
// header and a blank, then the log, a blank, the agents to start, a blank,
// the status and the keys.
const chrome = 9 + logH

// logH is the rows of the log under the chart: a rule, then what each agent at
// work does, then what happened, the last first.
const logH = 7

const (
	noHost  = "The flow needs the workspace."
	tipNone = "Start agents with the buttons above."
	tipSome = "Drag a box onto another: its answers go there. Right click: more."
)

// card is the flow of the project in sight, in a box over the terminals.
type card struct {
	host    plugins.Host
	board   plugins.Board // nil if the workspace does not offer it
	spirits []plugins.Spirit
	chart   *chart
	chosen  string // the id of the box chosen, "" with none
	lead    string // the id of a team's lider, chosen once its box is there
	linking string // while choosing with the keys where its answers go
	drag    string // the id pressed on, while the button is down
	dragged bool   // the mouse moved with it, far enough to be a drag
	pressX  int    // where the button went down on drag
	pressY  int
	undos   []undo   // what the user changed in the drawing, the last one last
	top     int      // the first row of the chart in sight
	agents  []string // those that can be started, a button each
	zones   []zone   // the buttons, as last drawn
	said    string
	// renaming is the id whose name is being typed, and typed the name so far.
	renaming string
	typed    []rune
	// roling says the words typed are the agent's role, not its name.
	roling bool
	// clicked is the box last clicked, and when: a second click soon on it
	// renames it.
	clicked   string
	clickedAt time.Time
	menu      *menu // the one a right click opened
}

// doubleClick is how soon a second click renames the box.
const doubleClick = 400 * time.Millisecond

// maxName is as long as a name may be typed.
const maxName = 24

// maxRole is as long as a role may be typed, in the user's own words.
const maxRole = 160

// zone is a button of the card, where it is on the screen.
type zone struct {
	at ui.Rect
	do func()
}

func newCard(host plugins.Host) *card {
	c := &card{host: host}
	c.board, _ = host.(plugins.Board)
	c.build()
	return c
}

// build lays out the chart again from what the workspace says.
func (c *card) build() {
	if c.board == nil || c.dragged {
		return // the boxes stay where the user sees them while dragging
	}
	c.spirits = c.board.Spirits()
	c.agents = c.board.Agents() // one installed while the card is open shows up
	c.chart = layout(c.spirits)
	if c.lead != "" && c.find(c.lead) != nil {
		c.chosen, c.lead = c.lead, ""
	}
	if c.find(c.chosen) == nil {
		c.chosen = ""
	}
}

func (c *card) find(id string) *node {
	if c.chart == nil {
		return nil
	}
	for _, n := range c.chart.nodes {
		if n.spirit.ID == id {
			return n
		}
	}
	return nil
}

func (c *card) name(id string) string {
	if n := c.find(id); n != nil {
		return n.spirit.Name
	}
	return "it"
}

// Place is the box, in the middle of the area, as big as the chart.
func (c *card) Place(area ui.Rect) ui.Rect {
	cw, ch := 20, 4
	if c.chart != nil {
		cw, ch = c.chart.w, c.chart.h
	}
	w := min(max(cw+4, minW), area.W)
	h := min(ch+chrome, area.H)
	return ui.Rect{X: area.X + (area.W-w)/2, Y: area.Y + max((area.H-h)/3, 0), W: w, H: h}
}

// origin is where the chart's first cell would be on the screen, scrolled:
// in the middle of the card.
func (c *card) origin() (x, y int) {
	r := c.Place(c.host.Area())
	return r.X + 1 + c.indent(r), r.Y + 3 - c.top
}

// indent is how far the chart is from the card's left border.
func (c *card) indent(r ui.Rect) int { return max((r.W-2-c.chart.w)/2, 1) }

// view is how many rows of the chart are in sight.
func (c *card) view() int { return max(c.Place(c.host.Area()).H-chrome, 1) }

// scroll moves the chart by rows, within its height.
func (c *card) scroll(rows int) {
	c.top = max(min(c.top+rows, c.chart.h-c.view()), 0)
}

// show scrolls the chosen box into sight.
func (c *card) show() {
	if n := c.find(c.chosen); n != nil {
		if n.y < c.top {
			c.top = n.y
		} else if n.y+boxH > c.top+c.view() {
			c.top = n.y + boxH - c.view()
		}
	}
	c.scroll(0)
}

// boxAt is the box at x, y of the screen, nil with none.
func (c *card) boxAt(x, y int) *node {
	if c.chart == nil {
		return nil
	}
	ox, oy := c.origin()
	if row := y - oy - c.top; row < 0 || row >= c.view() {
		return nil // scrolled out of sight
	}
	return c.chart.at(x-ox, y-oy)
}

func (c *card) Hand(x, y int) bool {
	if c.menu != nil && c.menuRect().Has(x, y) {
		return true
	}
	return c.boxAt(x, y) != nil || slices.ContainsFunc(c.zones, func(z zone) bool { return z.at.Has(x, y) })
}

func (c *card) Update(msg tea.Msg) tea.Cmd {
	if c.board == nil {
		if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
			c.host.Close()
		}
		return nil
	}
	c.build()
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case c.renaming != "":
			c.rename(msg)
		case c.menu != nil:
			c.menuKey(msg.String())
		default:
			c.key(msg.String())
		}
	case tea.MouseClickMsg:
		c.click(msg.Mouse())
	case tea.MouseMotionMsg:
		m := msg.Mouse()
		if c.drag != "" && m.Button == tea.MouseLeft {
			// A hand that shakes on a click does not draw an arrow.
			if !c.dragged && abs(m.X-c.pressX)+abs(m.Y-c.pressY) < dragAfter {
				break
			}
			c.dragged = true
			c.said = c.dropSays(m)
		}
	case tea.MouseReleaseMsg:
		c.drop(msg.Mouse())
	case tea.MouseWheelMsg:
		switch msg.Mouse().Button {
		case tea.MouseWheelUp:
			c.scroll(-2)
		case tea.MouseWheelDown:
			c.scroll(2)
		}
	}
	c.build()
	return nil
}

func (c *card) click(m tea.Mouse) {
	if !c.Place(c.host.Area()).Has(m.X, m.Y) {
		c.host.Close()
		return
	}
	if c.menu != nil {
		c.menuClick(m)
		return
	}
	if m.Button == tea.MouseRight {
		if n := c.boxAt(m.X, m.Y); n != nil {
			c.openMenu(n.spirit.ID, m)
		}
		return
	}
	if m.Button != tea.MouseLeft {
		return
	}
	if i := slices.IndexFunc(c.zones, func(z zone) bool { return z.at.Has(m.X, m.Y) }); i >= 0 {
		c.zones[i].do()
		return
	}
	switch n := c.boxAt(m.X, m.Y); {
	case n == nil:
		c.chosen, c.linking = "", "" // a click away lets go of the box
	case c.linking != "":
		c.flow(c.linking, n.spirit.ID)
	case n.spirit.ID == c.clicked && time.Since(c.clickedAt) < doubleClick:
		c.startRename(n.spirit.ID)
	default:
		c.chosen, c.drag = n.spirit.ID, n.spirit.ID
		c.pressX, c.pressY = m.X, m.Y
		c.clicked, c.clickedAt = n.spirit.ID, time.Now()
	}
}

// startRename opens the name of id for typing.
func (c *card) startRename(id string) {
	c.chosen, c.renaming, c.typed, c.roling = id, id, []rune(c.name(id)), false
	c.drag, c.dragged, c.clicked = "", false, ""
}

// startRole opens the role of id for typing, in the user's own words.
func (c *card) startRole(id string) {
	c.startRename(id)
	c.roling, c.typed = true, nil
	if n := c.find(id); n != nil && n.spirit.Chosen {
		c.typed = []rune(n.spirit.Role)
	}
}

// setRole gives id a role, "" for the one the drawing suggests.
func (c *card) setRole(id, role string) {
	if n := c.find(id); n != nil {
		was := ""
		if n.spirit.Chosen {
			was = n.spirit.Role
		}
		c.remember("the role of "+n.spirit.Name, func() { c.board.SetRole(id, was) })
	}
	c.board.SetRole(id, role)
	c.said = fmt.Sprintf("%s %s now; with the autonomous mode on, it is told so.", c.name(id), role)
	if role == plugins.RolePlans || role == plugins.RoleReviews {
		c.said = fmt.Sprintf("%s %s now: a claude is started again, in its conversation, unable to change files.", c.name(id), role)
	}
	if role == "" {
		c.said = c.name(id) + " takes the role the drawing suggests."
	}
}

// rename takes the keys while a name is typed.
func (c *card) rename(k tea.KeyPressMsg) {
	switch k.String() {
	case "enter":
		if c.roling {
			c.setRole(c.renaming, string(c.typed))
			c.renaming, c.roling = "", false
			break
		}
		id, was := c.renaming, c.name(c.renaming)
		c.remember("the name "+was, func() { c.board.Rename(id, was) })
		c.board.Rename(c.renaming, string(c.typed))
		c.said = "Renamed. Its tab has the name too."
		if strings.TrimSpace(string(c.typed)) == "" {
			c.said = "Back to the automatic name."
		}
		c.renaming = ""
	case "esc":
		c.renaming, c.said = "", ""
	case "backspace":
		c.typed = c.typed[:max(len(c.typed)-1, 0)]
	case "ctrl+u":
		c.typed = nil
	default:
		if k.Text != "" && (len(c.typed) < maxName || c.roling && len(c.typed) < maxRole) {
			c.typed = append(c.typed, []rune(k.Text)...)
		}
	}
}

// drop ends a drag: on another box, the answers of the one dragged go there,
// or stop going there.
func (c *card) drop(m tea.Mouse) {
	from, moved := c.drag, c.dragged
	c.drag, c.dragged = "", false
	if !moved {
		return
	}
	if n := c.boxAt(m.X, m.Y); n != nil && n.spirit.ID != from {
		c.flow(from, n.spirit.ID)
		return
	}
	c.said = ""
}

// dropSays tells, while dragging, what letting go there would do.
func (c *card) dropSays(m tea.Mouse) string {
	n := c.boxAt(m.X, m.Y)
	if n == nil || n.spirit.ID == c.drag {
		return fmt.Sprintf("Drawing a flow from %s: let go on the box its answers go to.", c.name(c.drag))
	}
	if c.flows(c.drag, n.spirit.ID) {
		return fmt.Sprintf("Let go: %s stops sending its answers to %s.", c.name(c.drag), n.spirit.Name)
	}
	return fmt.Sprintf("Let go: the answers of %s go to %s.", c.name(c.drag), n.spirit.Name)
}

// flows reports whether the answers of from go to to.
func (c *card) flows(from, to string) bool {
	n := c.find(from)
	return n != nil && slices.Contains(n.spirit.Flows, to)
}

// LetGo ends a drag whose release did not come.
func (c *card) LetGo() { c.drag, c.dragged = "", false }

func (c *card) key(k string) {
	if c.linking != "" {
		switch k {
		case "enter":
			c.flow(c.linking, c.chosen)
		case "esc":
			c.chosen, c.linking, c.said = c.linking, "", ""
		default:
			c.step(k)
		}
		return
	}
	switch k {
	case "esc", "ctrl+q":
		c.host.Close()
	case "u", "ctrl+z":
		c.undo()
	case "enter":
		if c.chosen != "" {
			c.board.GoTo(c.chosen)
		}
	case "f":
		if c.chosen != "" {
			c.linking = c.chosen
			c.said = fmt.Sprintf("Where do the answers of %s go? Choose the box and press enter.", c.name(c.chosen))
		}
	case "r":
		if c.chosen != "" {
			c.startRename(c.chosen)
		}
	case "x":
		if c.chosen != "" {
			c.unflow(c.chosen)
			c.said = "No flow to or from " + c.name(c.chosen) + " now."
		}
	case "a":
		c.toggle()
	case "t":
		c.team()
	default:
		if i, err := strconv.Atoi(k); err == nil && i >= 1 && i <= len(c.agents) {
			c.summon(c.agents[i-1])
			return
		}
		c.step(k)
	}
}

func (c *card) toggle() {
	on := !c.board.Autonomous()
	c.board.SetAutonomous(on)
	c.said = "Autonomous off: answers wait where they are."
	if on {
		c.said = "Autonomous on: answers follow the arrows by themselves."
	}
}

// step moves the choice through the boxes, in the order they are drawn.
func (c *card) step(k string) {
	nodes := slices.Clone(c.chart.nodes)
	if len(nodes) == 0 {
		return
	}
	slices.SortStableFunc(nodes, func(a, b *node) int {
		if a.y != b.y {
			return a.y - b.y
		}
		return a.x - b.x
	})
	i := slices.IndexFunc(nodes, func(n *node) bool { return n.spirit.ID == c.chosen })
	switch k {
	case "left", "up", "shift+tab":
		i = (max(i, 0) - 1 + len(nodes)) % len(nodes)
	case "right", "down", "tab":
		i = (i + 1) % len(nodes)
	default:
		return
	}
	c.chosen = nodes[i].spirit.ID
	c.show()
}

func (c *card) summon(agent string) {
	after := c.chosen
	if why := c.board.Summon(agent, after); why != "" {
		c.said = why
		return
	}
	c.said = fmt.Sprintf("%s starts in a tab of its own.", agent)
	if after != "" {
		c.said = fmt.Sprintf("%s starts in a tab of its own; the answers of %s go to it.", agent, c.name(after))
	}
}

func (c *card) flow(from, to string) {
	c.linking = ""
	was := c.flows(from, to)
	if why := c.board.Flow(from, to); why != "" {
		c.said = why
		return
	}
	c.remember("the arrow "+c.name(from)+" → "+c.name(to), func() { c.board.Flow(from, to) })
	if was {
		c.said = fmt.Sprintf("The answers of %s no longer go to %s.", c.name(from), c.name(to))
	} else {
		c.said = fmt.Sprintf("The answers of %s now go to %s.", c.name(from), c.name(to))
	}
}

func (c *card) Draw() []string {
	c.build() // the agents' states change with no key pressed
	c.zones = c.zones[:0]
	r := c.Place(c.host.Area())
	if r.W < 24 || r.H < chrome {
		return nil
	}
	if c.board == nil {
		return ui.Box("flow", []string{" " + noHost}, r.W, theme.Lavender)
	}
	inner := r.W - 2
	lines := []string{c.header(r), ""}
	var over *node
	if look := c.host.Look(); look.Mouse.W > 0 {
		over = c.boxAt(look.Mouse.X, look.Mouse.Y)
	}
	moving := c.linking
	if c.dragged {
		moving = c.drag
	}
	// A name being typed is typed in its box, with the cursor after it.
	if n := c.find(c.renaming); n != nil && !c.roling {
		n.spirit.Name, moving = string(c.typed)+"▏", c.renaming
	}
	c.scroll(0) // the chart may have shrunk
	cv := c.chart.paint(c.chosen, moving, over)
	if c.dragged {
		c.arrow(cv)
	}
	pad := strings.Repeat(" ", c.indent(r))
	chart := cv.render()
	for _, l := range chart[c.top:min(c.top+c.view(), len(chart))] {
		lines = append(lines, pad+l)
	}
	keys := [][2]string{{"1-9", "new"}, {"f", "flow to"}, {"r", "rename"}, {"x", "no flows"}, {"u", "undo"}, {"a", "autonomous"}, {"enter", "go to"}, {"esc", "close"}}
	switch {
	case c.renaming != "":
		keys = [][2]string{{"enter", "save"}, {"esc", "cancel"}, {"empty", "automatic name"}}
	case c.linking != "":
		keys = [][2]string{{"arrows", "choose"}, {"enter", "flow to it"}, {"esc", "cancel"}}
	}
	for len(lines) < r.H-6-logH {
		lines = append(lines, "")
	}
	lines = append(lines[:r.H-6-logH], c.log(inner)...)
	lines = append(lines, c.palette(r, r.Y+r.H-5), "", c.status(), ui.Foot("", keys, inner))
	card := ui.Box("flow", lines, r.W, theme.Lavender)
	if c.menu != nil {
		c.drawMenu(card, r)
	}
	return card
}

// arrow draws, while dragging, a line from the box dragged to the mouse.
func (c *card) arrow(cv *canvas) {
	look, from := c.host.Look(), c.find(c.drag)
	if look.Mouse.W == 0 || from == nil {
		return
	}
	ox, oy := c.origin()
	x, y := look.Mouse.X-ox, look.Mouse.Y-oy
	ink := ui.Paint(theme.Pink).Bold(true)
	sx, sy := from.center(), from.y+boxH
	if y < from.y {
		sy = from.y - 1
	}
	head := "●"
	// Over another box, the line snaps to it: its head on the box's edge.
	if to := c.chart.at(x, y); to != nil && to != from {
		x, y, head = to.center(), to.y-1, "▼"
		if to.y < from.y || to.y == from.y && sy < from.y {
			y, head = to.y+boxH, "▲"
		}
		if to.y == from.y { // side by side: under both
			sy, y = from.y+boxH, to.y+boxH
		}
	}
	// The line goes under the boxes, never over them; over an arrow it is
	// drawn plain, not mixed into it, and the arrow is back once let go.
	free := func(px, py int) bool { return cv.in(px, py) && c.chart.at(px, py) == nil }
	// Down (or up) from the box, across halfway, and on to the head.
	mid := sy + (y-sy)/2
	var path [][2]int
	walk := func(px, py, tx, ty int) {
		for px != tx || py != ty {
			path = append(path, [2]int{px, py})
			px += cmp.Compare(tx, px)
			py += cmp.Compare(ty, py)
		}
	}
	walk(sx, sy, sx, mid)
	walk(sx, mid, x, mid)
	walk(x, mid, x, y)
	path = append(path, [2]int{x, y}) // the head, drawn last over it
	for i, p := range path[:len(path)-1] {
		dirs := 0
		if i == 0 { // it leaves the box
			dirs = down
			if sy >= from.y+boxH {
				dirs = up
			}
		}
		for _, q := range [][2]int{at(path, i-1), path[i+1]} {
			switch {
			case q == [2]int{-1, -1}:
			case q[0] < p[0]:
				dirs |= left
			case q[0] > p[0]:
				dirs |= right
			case q[1] < p[1]:
				dirs |= up
			case q[1] > p[1]:
				dirs |= down
			}
		}
		if free(p[0], p[1]) {
			cv.put(p[0], p[1], joins[dirs], ink)
		}
	}
	if cv.in(x, y) {
		cv.put(x, y, head, ink)
	}
}

// header is the first line: the button of the autonomous mode, why it stopped,
// and the last answer passing.
func (c *card) header(r ui.Rect) string {
	label, fg, fill := " ◈ autonomous off ", theme.Silver, theme.Shade
	if c.board.Autonomous() {
		label, fg, fill = " ◈ autonomous on ", theme.Bright, theme.Purple
	}
	s := " " + c.button(r.X+2, r.Y+1, label, fg, fill, c.toggle)
	if why := c.board.Stopped(); why != "" && c.board.Autonomous() {
		s += ui.Paint(theme.Amber).Bold(true).Render("  stopped: "+why) +
			ui.Paint(theme.Muted).Render(" · write to go on")
	}
	if c.chart.h > c.view() {
		s += ui.Paint(theme.Muted).Render("  wheel scrolls")
	}
	if p := c.board.Passing(); p != "" {
		s += ui.Paint(theme.Pink).Render("  ✉ " + p)
	}
	return s
}

// palette is the agents that can be started, a button each.
func (c *card) palette(r ui.Rect, y int) string {
	if len(c.agents) == 0 {
		return " " + ui.Paint(theme.Muted).Render("No agent found on the PATH: claude, codex, opencode…")
	}
	lead := "new:  "
	if c.chosen != "" {
		lead = "new, fed by " + c.name(c.chosen) + ":  "
	}
	s := " " + ui.Paint(theme.Silver).Render(lead)
	x := r.X + 1 + ansi.StringWidth(s)
	for i, a := range c.agents {
		label := fmt.Sprintf(" %d %s ", i+1, a)
		s += c.button(x, y, label, theme.Bright, theme.SurfaceRaised, func() { c.summon(a) }) + " "
		x += ansi.StringWidth(label) + 1
	}
	// A team ready, of the first agent: lider, pm and two devs.
	s += " " + c.button(x+1, y, " t team ", theme.Bright, theme.Purple, c.team)
	x += len(" t team ") + 2
	if len(c.undos) > 0 {
		s += "  " + c.button(x+2, y, " ↶ undo ", theme.Bright, theme.SurfaceRaised, c.undo)
	}
	return s
}

// team starts a lider, a pm and two devs of the first agent, drawn ready.
func (c *card) team() {
	if len(c.agents) == 0 {
		return
	}
	lead, why := c.board.Team(c.agents[0])
	if why != "" {
		c.said = why
		return
	}
	c.lead = lead // chosen once its box is there: its agent is still coming up
	c.said = "A team of " + c.agents[0] + ", autonomous on. Once all are idle, press enter and write to the lider."

}

// button draws a pill at x, y of the screen and makes it take clicks.
func (c *card) button(x, y int, label string, fg, fill color.Color, do func()) string {
	at := ui.Rect{X: x, Y: y, W: ansi.StringWidth(label), H: 1}
	c.zones = append(c.zones, zone{at, do})
	look := c.host.Look()
	if look.Hovered(at) {
		fg, fill = theme.Bright, theme.Pink
	}
	return look.Pill(label, fg, fill)
}

// status is what came of the last thing done, or a tip.
func (c *card) status() string {
	switch {
	case c.renaming != "" && c.roling:
		return " " + ui.Paint(theme.Silver).Render("role of "+c.name(c.renaming)+": ") +
			ui.Paint(theme.Bright).Bold(true).Render(string(c.typed[max(len(c.typed)-40, 0):])) + ui.Paint(theme.Pink).Render("▏")
	case c.renaming != "":
		return " " + ui.Paint(theme.Silver).Render("Type the new name in its box.")
	case c.said != "":
		return " " + ui.Paint(theme.Amber).Render(c.said)
	case len(c.spirits) == 0:
		return " " + ui.Paint(theme.Silver).Render(tipNone)
	}
	return " " + ui.Paint(theme.Silver).Render(tipSome)
}

// dragAfter is how far, in cells, the mouse goes with the button down before
// it draws an arrow.
const dragAfter = 2

func abs(n int) int { return max(n, -n) }

// undo is a change to the drawing, and how to take it back.
type undo struct {
	what string
	back func()
}

// remember keeps how to take back a change about to be made.
func (c *card) remember(what string, back func()) {
	c.undos = append(c.undos, undo{what, back})
}

// undo takes back the last change.
func (c *card) undo() {
	if len(c.undos) == 0 {
		c.said = "Nothing to undo."
		return
	}
	u := c.undos[len(c.undos)-1]
	c.undos = c.undos[:len(c.undos)-1]
	u.back()
	c.said = "Undone: " + u.what + "."
}

// unflow takes away every arrow to and from id, and remembers them.
func (c *card) unflow(id string) {
	var arrows [][2]string
	for _, s := range c.spirits {
		for _, to := range s.Flows {
			if s.ID == id || to == id {
				arrows = append(arrows, [2]string{s.ID, to})
			}
		}
	}
	if len(arrows) == 0 {
		return
	}
	c.remember("the arrows of "+c.name(id), func() {
		for _, a := range arrows {
			if !c.flows(a[0], a[1]) {
				c.board.Flow(a[0], a[1])
			}
		}
	})
	c.board.Unflow(id)
}

// at is path[i], or a point no step joins outside it.
func at(path [][2]int, i int) [2]int {
	if i < 0 || i >= len(path) {
		return [2]int{-1, -1}
	}
	return path[i]
}

// log is what goes on in the flow, in logH rows: what each agent at work does
// now, then what happened, the last first.
func (c *card) log(w int) []string {
	rows := []string{" " + ui.Paint(theme.Muted).Render("── what happens "+strings.Repeat("─", max(w-18, 0)))}
	line := func(when, head, gist string, headInk color.Color) string {
		s := " " + ui.Paint(theme.Muted).Render(when) + "  " + ui.Paint(headInk).Bold(true).Render(head)
		if room := w - 4 - ansi.StringWidth(when) - ansi.StringWidth(head); gist != "" && room > 6 {
			s += "  " + ui.Paint(theme.Silver).Render(ansi.Truncate(gist, room, "…"))
		}
		return s
	}
	for _, s := range c.spirits {
		if s.State == "working" && len(rows) < logH {
			rows = append(rows, line("  now", "● "+s.Name, s.Doing, theme.Lavender))
		}
	}
	history := c.board.History()
	for i := len(history) - 1; i >= 0 && len(rows) < logH; i-- {
		h := history[i]
		ink := theme.Pink
		if h.Needs {
			ink = theme.Amber
		}
		rows = append(rows, line(h.At.Format("15:04"), h.Head, h.Gist, ink))
	}
	if len(rows) == 1 {
		tip := "Nothing yet. Turn autonomous on (a), then write to the first agent."
		if c.board.Autonomous() {
			tip = "Nothing yet: write to the first agent, and its answers follow the arrows."
		}
		rows = append(rows, " "+ui.Paint(theme.Muted).Render(tip))
	}
	for len(rows) < logH {
		rows = append(rows, "")
	}
	return rows
}
