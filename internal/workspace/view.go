// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/version"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

const (
	// The sidebar's rows, from the top; the logo is at its foot (toolbar.go).
	// What there is to tell about a new version takes a card at the foot of a
	// sidebar at least updateCardFrom rows high, and else the line under the button.
	noteRow        = 2
	updateRows     = 5
	updateCardFrom = 24
	buttonRow      = 1
	listRow        = 4
	// A project takes the top of its border, its name and its branch. The bottom
	// of the border goes over the top of the next one.
	cardRows = 3
	// The rows of the tab bar and of the first terminal.
	tabRow  = 1
	paneRow = 3
	// maxDots is how many agents a project card shows one by one.
	maxDots = 4
	// maxTabName keeps one long name from taking the tab bar.
	maxTabName = 24
	// maxTitle bounds a name the user gives.
	maxTitle    = 40
	dialogWidth = 50
	// helpWidest is how wide the card of the keys may grow, to show a line whole.
	helpWidest = 90
	// What a label of the tab bar does when it is not a tab.
	addTab    = -1
	addSplit  = -2
	reopenTab = -3
	// The markers of the tabs out of sight, before and after those on the bar.
	moreLeft  = -4
	moreRight = -5
)

var (
	// agentColors tell the agents apart. The name of each one picks its own, so
	// a new agent needs none chosen for it.
	agentColors = []color.Color{
		lipgloss.Color("#7aa2f7"), lipgloss.Color("#d98cf0"), lipgloss.Color("#7dcfff"),
		lipgloss.Color("#f7768e"), softGreen, lipgloss.Color("#c9a27e"),
		lipgloss.Color("#5fd3c6"), lipgloss.Color("#e8956f"),
	}
)

// kindColor is the color of what a terminal runs: an agent's own, always the
// same one, or the color of everything else.
func kindColor(command string) color.Color {
	if !isAgentName(command) {
		return theme.Lavender
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(command))
	return agentColors[h.Sum32()%uint32(len(agentColors))]
}

// spinner are the frames of a working agent's marker; stillWorking stands for
// them with motion turned off.
var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

const stillWorking = "⠿"

// marker is the one cell sign of what a terminal running command is doing, and
// its style: the color says which agent and the shape says the state. Waiting is
// always amber, and an error red.
func (w *workspace) marker(command string, s state) (string, lipgloss.Style) {
	style := paint(kindColor(command))
	switch s {
	case stateWaiting:
		return "!", paint(theme.Amber).Bold(true)
	case stateWorking:
		if theme.NoMotion {
			return stillWorking, style
		}
		return spinner[w.spin%len(spinner)], style
	case stateFailed:
		return w.icons.failed, paint(theme.Red).Bold(true)
	case stateDone:
		return w.icons.done, style.Bold(true)
	}
	return "●", style
}

// foremost is the agent of terms that says the most about them, the first of
// those in the highest state, or nil with no agent.
func foremost(terms []*terminal) (found *terminal) {
	for _, t := range terms {
		if isAgent(t) && (found == nil || t.shown() > found.shown()) {
			found = t
		}
	}
	return found
}

// roundTerminal reports whether the terminal draws the Powerline symbols by
// itself, whatever the font. Its variables reach the programs started from it, another
// terminal among them, so they count only where ouija does not see it runs in one, and
// where the terminal does not say that it is another.
func roundTerminal() bool {
	switch os.Getenv("TERM") {
	case "xterm-kitty", "xterm-ghostty": // set by themselves, whatever they were started from
	default:
		if saysItIsAnother("ghostty", "WezTerm", "kitty") {
			return false
		}
	}
	return (os.Getenv("GHOSTTY_RESOURCES_DIR") != "" || os.Getenv("KITTY_WINDOW_ID") != "" ||
		os.Getenv("WEZTERM_PANE") != "") && !otherTerminal()
}

// roundEnds reports whether the pills can have round ends: in a terminal that
// draws them by itself, or in one on this machine that can take them from an
// installed font. OUIJA_ROUND=1 or 0 decides it instead.
func roundEnds() bool { return roundEndsFor(nerdTerminal()) }

// roundEndsFor is roundEnds for a terminal that does (or does not) draw the icons:
// the ends follow the icons.
func roundEndsFor(nerd bool) bool {
	switch os.Getenv("OUIJA_ROUND") {
	case "1":
		return true
	case "0":
		return false
	}
	// VS Code and Windows Terminal draw these two themselves as well.
	if roundTerminal() || os.Getenv("TERM_PROGRAM") == "vscode" || windowsTerminalRound() || itermDraws() {
		return true
	}
	// The round ends are Nerd Font symbols too: they need a font
	// that has them, as the icons do. Terminator also says which font its profile uses:
	// with another one, the ends come from a fallback and do not fit the button.
	return nerd && (wholeFont() || roundFont()) && terminatorFontFits()
}

// roundFont reports whether the machine has a whole monospace font with the round ends (a
// proportional one, as Adwaita Sans, has them too, but they spill over the cell).
// The small Symbols Only font, which ouija installs on Linux, has them too, but a
// terminal takes it as a fallback and does not fit its glyphs to the cell: the ends
// come out apart from the button and past its border. With only that font the ends
// stay square.
func roundFont() bool {
	for _, f := range fontFiles("e0b4 e0b6 mono") {
		if !strings.Contains(strings.ToLower(filepath.Base(f)), "symbols") {
			return true
		}
	}
	return false
}

// wholeFont reports whether the icons, where they are drawn, come from the font of the
// terminal itself, as they do on macOS and Windows: a whole Nerd Font, with the round ends.
// fc-list, which tells it on Linux, does not exist there. Tests replace it.
var wholeFont = func() bool { return runtime.GOOS != "linux" }

// ownBackground is the background ouija paints in place of the terminal's, or
// nil to keep that one: OUIJA_BACKGROUND=1 for ouija's, or a color as #rrggbb.
func ownBackground() color.Color {
	value := os.Getenv("OUIJA_BACKGROUND")
	if value == "1" {
		value = "#1b1626"
	}
	if hex, ok := strings.CutPrefix(value, "#"); !ok || len(hex) != 6 || strings.Trim(hex, "0123456789abcdefABCDEF") != "" {
		return nil
	}
	return lipgloss.Color(value)
}

// dialog is a question over the screen: a yes or no one, or one answered in a
// field.
type dialog struct {
	tab      *tab // the tab the box is about, if the box goes when the tab does
	title    string
	input    *textinput.Model // the field, if any
	body     []string
	action   string // the label of the button that goes ahead
	onAction bool   // that button is selected, rather than Cancel
	act      func() tea.Cmd
	warning  string // a line after the body that must not be missed
	safe     bool   // going ahead ends nothing
	notice   bool   // it only tells: one button, which closes it
	// onEdit and onMove, when set, tell a list in the body that the field changed
	// or that ↑ or ↓ was pressed (-1 or 1).
	onEdit func()
	onMove func(int)
	pick   *picker // a list to choose from, drawn in place of the body
}

// button is the label of the button that goes ahead, with its key.
func (d *dialog) button() string {
	if d.input != nil {
		return d.action + " (enter)"
	}
	return d.action + " (y)"
}

// areas are the places of the screen's parts. A divider separates the sidebar
// from the rest; rules separate the tab bar, the terminals and the status line.
type areas struct{ side, tabs, panes, status Rect }

func (w *workspace) layout() areas {
	width, height := max(w.width, 0), max(w.height, 0)
	sw, x := 0, 0
	if !w.collapsed {
		sw = min(max(width/6, 30), 36, width/2)
		x = min(sw+1, width)
	} else if w.railShown() {
		x = railW + 1
	}
	rest := width - x
	return areas{
		side:   Rect{X: 0, Y: 0, W: sw, H: height},
		tabs:   Rect{X: x, Y: min(tabRow, max(height-1, 0)), W: rest, H: min(height, 1)},
		panes:  Rect{X: min(x+1, width), Y: min(paneRow, height), W: max(rest-2, 0), H: max(height-paneRow-2-footRows, 0)},
		status: Rect{X: x, Y: max(height-1-w.toolbarRows(), 0), W: rest, H: min(height, 1)},
	}
}

// paneBoxes are the places, border included, of the n terminals of a tab split
// in halves.
func (w *workspace) paneBoxes(n int) []Rect { return w.splitBoxes(n, Split{}) }

// splitBoxes are the places, border included, of the n terminals of a tab with
// its dividers where s puts them.
func (w *workspace) splitBoxes(n int, s Split) []Rect {
	panes := w.layout().panes
	boxes := SplitLayout(panes.W, panes.H, n, s)
	for i := range boxes {
		if boxes[i].X+boxes[i].W < panes.W {
			boxes[i].W = max(boxes[i].W-1, 0) // a gap between columns
		}
		boxes[i].X += panes.X
		boxes[i].Y += panes.Y
	}
	return boxes
}

// boxes are the places of t's terminals. In a zoomed tab the focused one takes
// them all, and the others have none.
func (w *workspace) boxes(t *tab) []Rect {
	if !t.zoomed() {
		return w.splitBoxes(len(t.terms), t.split)
	}
	boxes := make([]Rect, len(t.terms))
	boxes[t.focus] = w.paneBoxes(1)[0]
	return boxes
}

// expander is the button that shows a hidden sidebar, with how many agents wait,
// which the sidebar would have told.
func (w *workspace) expander() string {
	if w.railShown() { // the rail has the button
		return ""
	}
	s := " " + w.footButton(w.icons.show, w.hovered(Rect{X: 0, Y: w.logoRow(), W: closeWidth + 1, H: 1}))
	if w.newer.Version != "" {
		s += paint(softGreen).Bold(true).Render("↑ ")
	}
	if n := w.waiting(); n > 0 {
		s += paint(theme.Amber).Bold(true).Render(fmt.Sprintf("! %d ", n))
	}
	return s
}

func (w *workspace) expanderWidth() int { return ansi.StringWidth(w.expander()) }

// inside is the screen of a terminal within its box: under the border, the
// header and its rule, with a column of space at each side.
func inside(box Rect) Rect {
	return Rect{X: box.X + 2, Y: box.Y + 3, W: max(box.W-4, 0), H: max(box.H-4, 0)}
}

// headerButton is the × of a terminal's box.
func headerButton(box Rect) Rect {
	return Rect{X: box.X + box.W - closeWidth - 1, Y: box.Y + 1, W: closeWidth, H: 1}
}

// deleteButton is the × of the project card that starts at row y of a sidebar
// of that width.
func deleteButton(width, y int) Rect { return Rect{X: width - 4, Y: y + 1, W: 1, H: 1} }

// bare draws a button of the tab bar: no fill behind it and no round ends, its
// color alone says where the mouse is.
func (w *workspace) bare(label string, over bool) string {
	if over {
		return paint(theme.Pink).Bold(true).Render(label)
	}
	return paint(theme.Lavender).Bold(true).Render(label)
}

// pinMark draws the flag at r: muted, orchid once pinned, and bright under the
// mouse, in either case.
func (w *workspace) pinMark(r Rect, bg color.Color, pinned bool) string {
	switch {
	case w.hovered(r): // the color of the flag alone says where the mouse is
		return ink(theme.Bright, bg).Bold(true).Render(" " + w.icons.pin + w.icons.wordGap)
	case pinned:
		return ink(theme.Pink, bg).Bold(true).Render(" " + w.icons.pin + w.icons.wordGap)
	}
	return ink(theme.Muted, bg).Render(" " + w.icons.pin + w.icons.wordGap)
}

// searchButton is where the heading of the projects goes to a tab by name. Its
// glyph is in the column of the × of the cards below.
func (w *workspace) searchButton(width int) Rect {
	n := ansi.StringWidth(w.icons.searchLabel())
	return Rect{X: width - 1 - n, Y: listRow - 1, W: n, H: 1}
}

// muteLabel says whether the bell and the sound are on.
func (w *workspace) muteLabel() string {
	if w.muted {
		return " " + w.icons.muted + w.icons.soundGap + "off "
	}
	return " " + w.icons.sound + w.icons.soundGap + "on "
}

// muteButton is where the heading of the agents silences the bell and the sound
// they ask for, or brings them back; with no heading there is none.
func (w *workspace) muteButton(width int) Rect {
	if s := w.sidebarRows(); s.showAgents {
		n := ansi.StringWidth(w.muteLabel())
		return Rect{X: width - 1 - n, Y: s.agentTop - 2, W: n, H: 1}
	}
	return Rect{}
}

// The volume of the tones sits in the AGENTS heading, left of the mute button: a
// button to lower it, a staircase that lights up as it rises, a button to raise
// it. The bell has no volume, so it stays with the mute.
const (
	// volumeWidth is the columns the volume takes: "-", a space, the steps,
	// a space, "+".
	volumeWidth = 1 + 1 + volumeMax + 1 + 1
)

// volumeGlyphs are the steps of the staircase, from the lowest to the loudest,
// drawn in braille, whose dots sit at the height of the letters of the "on"
// beside it, where the lower blocks would sink below them.
var volumeGlyphs = [volumeMax]string{"⣀", "⣤", "⣶", "⣿"}

// volumeColors are the steps of the staircase as they light up, each one lighter
// than the last, in ouija's palette.
func volumeColors() [volumeMax]color.Color {
	return [volumeMax]color.Color{theme.Purple, theme.Violet, theme.Lavender, theme.Pink}
}

// soundRow is where the volume controls are.
type soundRow struct {
	y        int
	x        int // the first column of the volume
	down, up Rect
	steps    [volumeMax]Rect
}

// agentsTitle is the heading of the agents without its margin: the name, what is
// out of sight, and how many wait.
func (w *workspace) agentsTitle(s sidebarPlan) string {
	title := paint(theme.Gray).Bold(true).Render("AGENTS") + outOfSight(s.agentFirst, len(w.agentLines())-s.agentFirst-s.agents)
	if n := w.waiting(); n > 0 {
		title += paint(theme.Amber).Bold(true).Render(fmt.Sprintf(" · %d waiting", n))
	}
	return title
}

// soundRow is the place of the volume controls, or false where they are not
// drawn: with no AGENTS heading, or when the title leaves no room for them next
// to the mute button. The keys work all the same.
func (w *workspace) soundRow(width int) (soundRow, bool) {
	s := w.sidebarRows()
	if !s.showAgents {
		return soundRow{}, false
	}
	mute := w.muteButton(width)
	r := soundRow{y: mute.Y, x: mute.X - volumeWidth}
	if r.x <= ansi.StringWidth(" "+w.agentsTitle(s)) {
		return soundRow{}, false
	}
	// Each button takes the space between it and the steps, and the lowering one
	// the column before it, so that a click that falls a little off still counts.
	r.down = Rect{X: r.x - 1, Y: r.y, W: 3, H: 1}
	r.up = Rect{X: r.x + volumeWidth - 2, Y: r.y, W: 2, H: 1}
	for i := range r.steps {
		r.steps[i] = Rect{X: r.x + 2 + i, Y: r.y, W: 1, H: 1}
	}
	return r, true
}

// soundHit reports whether a click at x, y is on one of the volume controls.
func (w *workspace) soundHit(width, x, y int) bool {
	r, ok := w.soundRow(width)
	if !ok {
		return false
	}
	if r.down.Has(x, y) || r.up.Has(x, y) {
		return true
	}
	for _, step := range r.steps {
		if step.Has(x, y) {
			return true
		}
	}
	return false
}

// soundClick acts on a click at x, y when it is on a volume control, and says so.
func (w *workspace) soundClick(width, x, y int) (cmd tea.Cmd, hit bool) {
	r, ok := w.soundRow(width)
	if !ok {
		return nil, false
	}
	switch {
	case r.down.Has(x, y):
		return w.stepVolume(-1), true
	case r.up.Has(x, y):
		return w.stepVolume(1), true
	}
	for i, step := range r.steps {
		if step.Has(x, y) {
			return w.setVolume(i + 1), true
		}
	}
	return nil, false
}

// soundLine draws the volume. Lit steps wear the palette; the unlit ones are
// dim, and when everything is muted the lit ones turn gray, keeping the level in
// sight.
func (w *workspace) soundLine(r soundRow) string {
	button := func(at Rect, glyph string) string {
		look := paint(theme.Gray)
		if w.hovered(at) {
			look = paint(theme.Pink).Bold(true)
		}
		return look.Render(glyph)
	}
	lit := volumeColors()
	var stairs strings.Builder
	for i, at := range r.steps {
		look := paint(theme.Muted)
		switch {
		case i < w.volume && w.muted:
			look = paint(theme.Gray)
		case i < w.volume:
			look = paint(lit[i])
		}
		if w.hovered(at) {
			look = look.Bold(true).Foreground(theme.Pink)
		}
		stairs.WriteString(look.Render(volumeGlyphs[i]))
	}
	return button(r.down, "-") + " " + stairs.String() + " " + button(r.up, "+")
}

// pinButton is where the card at y pins its project; the tab bar has its own.
func pinButton(width, y int) Rect { return Rect{X: width - 6, Y: y + 1, W: 1, H: 1} }

// cardPin is pinButton where the icons need more room: one cell to the left then.
func (w *workspace) cardPin(width, y int) Rect {
	r := pinButton(width, y)
	r.X -= len(w.icons.wordGap)
	return r
}

// closeMark draws the × of the cell r, with a space either side: red under the
// mouse.
func (w *workspace) closeMark(r Rect, bg color.Color) string {
	if w.hovered(r) {
		return ink(theme.Red, bg).Bold(true).Render(w.icons.closeLabel())
	}
	return ink(theme.Gray, bg).Render(w.icons.closeLabel())
}

// View draws the screen.
func (w *workspace) View() tea.View {
	if w.moves.skip {
		return w.moves.drawn
	}
	w.locate()
	a := w.layout()
	var left []string
	leftW := a.side.W
	switch {
	case a.side.W > 0:
		left = w.sidebar(a.side.W, a.side.H)
	case w.railShown():
		left, leftW = w.rail(a.side.H), railW
	}
	right := w.content()
	rows := make([]string, len(right))
	for y := range rows {
		if left != nil {
			divider := "│"
			if w.selected() != nil && y == tabRow+1 || y == len(rows)-2 || y == len(rows)-2-w.toolbarRows() && w.toolbarRows() > 0 && !w.cardOpen() {
				divider = "├"
			}
			rows[y] = fit(left[y], leftW, 1) + paint(border).Render(divider)
		}
		rows[y] = fit(rows[y]+right[y], w.width, 1)
	}
	w.overlayBell(rows)
	w.overlayLimboButton(rows)
	w.overlayLimboDrop(rows)
	w.overlayBanner(rows)
	w.overlayHint(rows)
	w.overlayInbox(rows)
	w.overlayLimbo(rows)
	w.overlayTabMenu(rows)
	w.overlayCard(rows)
	if w.cardOpen() {
		w.overlayBanner(rows) // news is in sight over a box too
	}
	switch {
	case w.help:
		w.overlayHelp(rows)
	case w.dialog != nil:
		w.overlayDialog(rows)
	}
	screen := strings.Join(rows, "\n")
	if w.drawable != nil {
		screen = w.drawable.Replace(screen)
	}
	v := tea.NewView(screen)
	v.AltScreen = true
	if w.background != nil { // the terminal has its colors back on leaving
		v.BackgroundColor, v.ForegroundColor = w.background, theme.Bright
	}
	v.ReportFocus = true // to ring only for what the user is not watching
	v.MouseMode = tea.MouseModeAllMotion
	if w.typing && !w.cardOpen() && w.dialog == nil && !w.help && w.tabMenu == nil && (w.selecting == nil || !w.selecting.moved) {
		t := w.selected().current()
		screen := inside(w.boxes(t)[t.focus])
		if p, ok := t.current().pane.(cursorPane); ok {
			if x, y, visible := p.Cursor(); visible && x >= 0 && y >= 0 && x < screen.W && y < screen.H {
				v.Cursor = tea.NewCursor(screen.X+x, screen.Y+y)
			}
		}
	}
	if c, ok := w.openCard.(plugins.Cursorer); ok && w.dialog == nil && !w.help {
		if x, y, shown := c.Cursor(); shown {
			v.Cursor = tea.NewCursor(x, y)
		}
	}
	w.moves.drawn, w.moves.at = v, time.Now()
	return v
}

// sidebarPlan is which projects and agents the sidebar shows, and where.
type sidebarPlan struct {
	first, count int // the projects, from listRow
	agentTop     int // the row of the first line of the agents list
	agentFirst   int
	agents       int // how many lines of it are shown
	showAgents   bool
	rows         int // the rows the agents' list takes
}

func (w *workspace) sidebarRows() sidebarPlan {
	height := w.layout().side.H - footRows
	if card := w.updatePlace(); card.H == updateRows {
		height -= card.H
	}
	lines := w.agentLines()
	total := len(lines)
	var s sidebarPlan
	end := height // where the projects' room ends
	// The agents take what they need at the bottom, up to half the room; the
	// rule, the heading, a blank line and a margin go with them.
	if room := (height-listRow)/2 - 4; room > 0 {
		rows := max(min(total, room), 1)
		// Set by hand, it may take all but the room of one card.
		if w.agentRows > 0 {
			rows = max(min(w.agentRows, height-listRow-4-cardRows-1), 1)
		}
		s.rows = rows
		s.showAgents = true
		s.agentTop = height - rows - 1
		s.agents = min(total, rows)
		current := slices.IndexFunc(lines, func(l agentLine) bool { return !l.folder && w.isFocused(l.agent) })
		if current >= 0 && current+1 < total && lines[current+1].task != "" {
			current++ // its task is in sight with it
		}
		s.agentFirst = min(max(current-rows+1, 0), total-s.agents)
		if w.byWheel(w.agentHand) {
			s.agentFirst = min(w.agentFrom, total-s.agents)
		}
		end = s.agentTop - 3
	}
	// One more row is for the bottom of the last border.
	s.count = min(len(w.projects), max(end-listRow-1, 0)/cardRows)
	if s.count > 0 {
		selected := max(w.cursor-1, 0)
		s.first = min(max(w.top, selected-s.count+1), selected, len(w.projects)-s.count)
		if w.byWheel(w.listHand) {
			s.first = min(w.top, len(w.projects)-s.count)
		}
	}
	return s
}

// isFocused reports whether a is the terminal in sight that has the focus.
func (w *workspace) isFocused(a agent) bool {
	p := w.selected()
	return p == a.project && p.active == a.tab && p.current().focus == a.term
}

// outOfSight tells, beside a heading of the sidebar, how much of its list is
// above and below what shows.
func outOfSight(above, below int) string {
	s := ""
	if above > 0 {
		s += fmt.Sprintf(" ↑%d", above)
	}
	if below > 0 {
		s += fmt.Sprintf(" ↓%d", below)
	}
	return paint(theme.Lavender).Render(s)
}

// sidebar returns the sidebar's lines.
func (w *workspace) sidebar(width, height int) []string {
	rows := make([]string, height)
	set := func(y int, s string) {
		if y >= 0 && y < len(rows) {
			rows[y] = s
		}
	}
	inner := max(width-2, 0)
	heading := paint(theme.Gray).Bold(true)

	// The name, its version as a tag, and the button that hides the sidebar,
	// which ends where the one of a new project does.
	foot := w.logoRow()
	title := " 🔮 " + theme.GradientText("ouija", w.tick) + " " + w.pill(" v"+version.Version+" ", theme.Mauve, highlight)
	room := max(width-closeWidth-1, 0)
	hide := w.footButton(w.icons.hide, w.hovered(Rect{X: width - closeWidth - 1, Y: foot, W: closeWidth + 1, H: 1}))
	set(foot-1, " "+paint(border).Render(strings.Repeat("─", inner)))
	set(foot, line(ansi.Truncate(title, room, "…"), room, nil)+hide)

	fg, bg := theme.Lavender, color.Color(highlight)
	if w.cursor == 0 || w.hovered(Rect{X: 0, Y: buttonRow, W: width, H: 1}) {
		fg, bg = theme.Bright, theme.Purple
	}
	label := ansi.Truncate(w.icons.newProjectLabel(), max(inner-2, 0), "")
	pad := max(inner-ansi.StringWidth(label), 0)
	set(buttonRow, " "+w.pill(strings.Repeat(" ", pad/2)+label+strings.Repeat(" ", pad-pad/2), fg, bg))

	look := paint(theme.Gray)
	if b := w.searchButton(width); w.hovered(b) {
		look = paint(theme.Pink).Bold(true)
	}
	s := w.sidebarRows()
	projects := heading.Render("PROJECTS") + outOfSight(s.first, len(w.projects)-s.first-s.count)
	set(listRow-1, line(" "+projects, w.searchButton(width).X, nil)+look.Render(w.icons.searchLabel()))
	if len(w.projects) == 0 {
		set(listRow+1, "   "+paint(theme.Muted).Render("none yet"))
	}
	// The selected card is drawn last: its border goes over its neighbors'.
	draw := func(i int) {
		y := listRow + i*cardRows
		for j, text := range w.card(s.first+i, y, width) {
			if text != "" {
				set(y+j, text)
			}
		}
	}
	selected := w.cursor - 1 - s.first
	for i := range s.count {
		if i != selected {
			draw(i)
		}
	}
	if selected >= 0 && selected < s.count {
		draw(selected)
	}

	if s.showAgents {
		rule := paint(border)
		if w.agentSizing || w.dialog == nil && w.hovered(w.agentRule()) {
			rule = paint(theme.Pink)
		}
		set(s.agentTop-3, " "+rule.Render(strings.Repeat("─", inner)))
		title := w.agentsTitle(s)
		sound, mute := paint(theme.Gray), w.muteButton(width)
		switch {
		case w.muted && w.hovered(mute):
			sound = paint(theme.Red).Bold(true)
		case w.muted:
			sound = paint(theme.Red)
		case w.hovered(mute):
			sound = paint(theme.Pink).Bold(true)
		}
		volume, room := "", mute.X
		if row, ok := w.soundRow(width); ok {
			volume, room = w.soundLine(row), row.x
		}
		set(s.agentTop-2, line(" "+title, room, nil)+volume+sound.Render(w.muteLabel()))
		list := w.agentLines()
		if len(list) == 0 {
			set(s.agentTop, "   "+paint(theme.Muted).Render("none running"))
		}
		for i := range s.agents {
			l, place := list[s.agentFirst+i], Rect{X: 0, Y: s.agentTop + i, W: width, H: 1}
			switch {
			case l.folder:
				set(place.Y, " "+w.folderRow(l.project, place, inner))
			case l.task != "":
				set(place.Y, " "+taskRow(l, inner))
			default:
				set(place.Y, " "+w.agentRow(l, place, inner))
			}
		}
	}
	w.drawSideBars(rows, width)
	switch place := w.updatePlace(); place.H {
	case 1:
		style := paint(softGreen)
		if (w.canApply() || w.hasProblem()) && w.hovered(place) {
			style = paint(theme.Bright).Bold(true) // it can be clicked
		}
		set(place.Y, "    "+style.Render(ansi.Truncate("↑ "+w.updateNote(), max(width-5, 0), "…")))
	case updateRows:
		for i, s := range w.updateCard(place) {
			set(place.Y+i, s)
		}
	}
	if f := w.feedbackRect(); f.W > 0 {
		// It takes the end of the rule over the version.
		set(f.Y, " "+paint(border).Render(strings.Repeat("─", max(f.X-1, 0)))+w.bare(feedbackLabel, w.hovered(f)))
	}
	return rows
}

// updatePlace is where the sidebar tells about a new version, or nowhere.
func (w *workspace) updatePlace() Rect {
	side := w.layout().side
	switch {
	case w.newer.Version == "" || side.W == 0:
		return Rect{}
	case side.H >= updateCardFrom:
		return Rect{X: 0, Y: side.H - footRows - updateRows, W: side.W, H: updateRows}
	}
	return Rect{X: 0, Y: noteRow, W: side.W, H: 1}
}

// updateCard draws the card of a new version: what it is, from which version to
// which, and what to do. Once installed it is a button, where ouija can restart.
func (w *workspace) updateCard(place Rect) []string {
	inner := max(place.W-4, 0)
	hover := (w.canApply() || w.hasProblem()) && w.hovered(place)
	edge, title := paint(theme.Lavender), "↑ New version"
	if w.newer.Installed {
		edge, title = paint(softGreen), "✦ Update ready"
	} else if w.hasProblem() {
		edge, title = paint(theme.Amber), "! Update failed"
	}
	if hover {
		edge = paint(theme.Bright)
	}
	room := max(inner-2, 0) // with a space at each side
	var action string
	switch {
	case w.canApply():
		label := w.icons.restart + " Restart  u"
		if w.typing {
			label = w.icons.restart + " Restart  ctrl+q u" // in a terminal the keys are its own
		}
		label = ansi.Truncate(label, max(room-2, 0), "…")
		pad := max(room-ansi.StringWidth(label), 0)
		bg := color.Color(highlight)
		if hover {
			bg = theme.Purple
		}
		action = w.pill(" "+strings.Repeat(" ", max(pad/2-1, 0))+label+strings.Repeat(" ", max(pad-pad/2-1, 0))+" ", theme.Bright, bg)
	case w.newer.Installed:
		action = paint(theme.Gray).Render("quit and open ouija again")
	case w.hasProblem():
		keys := "u"
		if w.typing {
			keys = "ctrl+q u"
		}
		action = paint(theme.Lavender).Bold(true).Render(keys) + paint(theme.Gray).Render(" shows why")
	default:
		action = paint(theme.Gray).Render("run ") + paint(theme.Lavender).Bold(true).Render("ouija update")
	}
	row := func(s string) string {
		return " " + edge.Render("│") + line(" "+s, inner, nil) + edge.Render("│")
	}
	versions := paint(theme.Muted).Render("v"+version.Version+" → ") +
		paint(softGreen).Bold(true).Render("v"+w.newer.Version)
	return []string{
		" " + edge.Render("╭"+strings.Repeat("─", inner)+"╮"),
		row(paint(theme.Bright).Bold(true).Render(title)),
		row(versions),
		row(action),
		" " + edge.Render("╰"+strings.Repeat("─", inner)+"╯"),
	}
}

// carriedCard is the card of the project being dragged: framed and named in a
// color of its own, with the ways it can go. It has no background, whose corners
// could not be round.
func (w *workspace) carriedCard(p *project, width int) []string {
	inner := max(width-4, 0)
	edge := paint(theme.Pink).Bold(true)
	row := func(s string, style lipgloss.Style) string {
		return " " + edge.Render("│") + line(style.Render(ansi.Truncate(s, inner, "…")), inner, nil) + edge.Render("│")
	}
	detail := w.path(p.dir())
	if b := termsafe.Clean(w.branch(p.dir())); b != "" {
		detail = w.icons.branch + " " + b
	}
	across := strings.Repeat("─", inner)
	return []string{
		" " + edge.Render("╭"+across+"╮"),
		row(" "+w.icons.along+" "+w.name(p), edge),
		row("   "+detail, paint(theme.Bright)),
		" " + edge.Render("╰"+across+"╯"),
	}
}

// card is the project at index n, in a sidebar of that width: its name with the
// × that deletes it, its branch and a marker for each of its agents. A rounded
// border in the color of the focused terminal marks the selected one, and a gray
// one the one under the mouse. Where the two are neighbors, the row they share
// joins them.
func (w *workspace) card(n, y, width int) []string {
	p := w.projects[n]
	if w.carried().project == p {
		return w.carriedCard(p, width)
	}
	selected := n+1 == w.cursor
	hover := !selected && w.hovered(Rect{X: 0, Y: y, W: width, H: cardRows})
	inner := max(width-4, 0) // inside the margins and the border
	edge, name := paint(theme.Muted), theme.Silver
	switch {
	case selected:
		edge, name = paint(theme.Lavender), theme.Bright
		if t := p.current().current(); !t.pane.Exited() {
			edge = paint(kindColor(t.command))
		}
	case hover:
		name = theme.Bright
	}
	// The corners join the neighbor under the mouse, where there is one.
	top, bottom := [2]string{"╭", "╮"}, [2]string{"╰", "╯"}
	if selected {
		s := w.sidebarRows()
		if n > s.first && w.hovered(Rect{X: 0, Y: y - cardRows, W: width, H: cardRows}) {
			top = [2]string{"├", "┤"}
		}
		if n+1 < s.first+s.count && w.hovered(Rect{X: 0, Y: y + cardRows, W: width, H: cardRows}) {
			bottom = [2]string{"├", "┤"}
		}
	}
	across := func(corners [2]string) string {
		if !selected && !hover {
			return ""
		}
		return " " + edge.Render(corners[0]+strings.Repeat("─", inner)+corners[1])
	}
	row := func(s string) string {
		side := " "
		if selected || hover {
			side = edge.Render("│")
		}
		return " " + side + line(s, inner, nil) + side
	}
	space := func(n int) string { return strings.Repeat(" ", n) }

	dot := paint(theme.Silver).Render("●")
	if running(p.terms()) == 0 {
		dot, name = paint(theme.Gray).Render("○"), theme.Gray
	}
	room := max(inner-w.icons.pairWidth()-3, 0) // beside a space, the dot and a space
	text := ansi.Truncate(w.name(p), room, "…")
	shown := paint(name).Bold(selected).Render(text)
	switch left := summoningIn(p.terms()); {
	case left > 0: // just opened: the eye finds it
		shown = glowText(text, summonFrames-left, nil)
		if selected || hover {
			edge = summonEdge(left)
		}
	case w.waitsIn(p.terms()):
		shown = paint(w.breathing()).Bold(true).Render(text)
	}
	title := space(1) + dot + space(1) + shown
	// How many tabs, where the name leaves room for it.
	tabs := ""
	if n := len(p.tabs); n > 1 {
		tabs = fmt.Sprintf("%d tabs", n)
		if ansi.StringWidth(text)+len(tabs)+1 > room {
			tabs = ""
		}
	}
	title = line(title, inner-w.icons.pairWidth()-len(tabs), nil) + paint(theme.Muted).Render(tabs) +
		w.pinMark(w.cardPin(width, y), nil, p.pinned) +
		w.closeMark(deleteButton(width, y), nil)

	dots := w.agentDots(p.terms())
	left := inner // beside the dots and the space after them
	if dots != "" {
		left = max(inner-ansi.StringWidth(dots)-1, 0)
	}
	room = max(left-3, 0)
	if dots != "" {
		room = max(room-1, 0) // a space before them
	}
	path := w.path(p.dir())
	if path == w.name(p) { // "~" says it once
		path = "home folder"
	}
	detail := paint(theme.Muted).Render(tail(path, room))
	if b := termsafe.Clean(w.branch(p.dir())); b != "" {
		detail = paint(theme.Muted).Render(w.icons.branch+" ") + paint(theme.Mauve).Render(ansi.Truncate(b, max(room-2, 0), "…"))
	}
	return []string{
		across(top),
		row(title),
		row(line(space(3)+detail, left, nil) + dots + space(max(inner-left-ansi.StringWidth(dots), 0))),
		across(bottom),
	}
}

// agentDots is the marker of each agent of terms, in their order: a dot until
// its state is known. With more than maxDots, those that say the most are shown,
// and how many more there are.
func (w *workspace) agentDots(terms []*terminal) string {
	agents := slices.DeleteFunc(slices.Clone(terms), func(t *terminal) bool { return !isAgent(t) })
	pressing := slices.Clone(agents)
	slices.SortStableFunc(pressing, func(a, b *terminal) int { return cmp.Compare(b.shown(), a.shown()) })
	pressing = pressing[:min(len(pressing), maxDots)]
	var signs []string
	for _, t := range agents {
		if slices.Contains(pressing, t) {
			glyph, style := w.marker(t.command, t.shown())
			signs = append(signs, style.Render(glyph))
		}
	}
	if more := len(agents) - len(pressing); more > 0 {
		signs = append(signs, paint(theme.Gray).Render(fmt.Sprintf("+%d", more)))
	}
	return strings.Join(signs, " ")
}

// folderRow is the line the agents of a project are listed under.
func (w *workspace) folderRow(p *project, place Rect, width int) string {
	name := paint(theme.Silver).Bold(true)
	if p == w.selected() || w.hovered(place) {
		name = paint(theme.Bright).Bold(true)
	}
	// The arrow of an open folder, over the branches of its agents.
	arrow := paint(theme.Lavender).Render("  " + w.icons.folder + " ")
	if w.carried().project == p { // being dragged
		arrow = paint(theme.Pink).Bold(true).Render("  " + w.icons.along + " ")
		name = paint(theme.Pink).Bold(true)
	}
	return line(arrow+name.Render(ansi.Truncate(w.name(p), max(width-5, 0), "…")), width, nil)
}

// taskRow is the line under an agent's that says what it is on.
func taskRow(l agentLine, width int) string {
	branch := " │    "
	if l.last {
		branch = "      "
	}
	task := ansi.Truncate(l.task, max(width-ansi.StringWidth(branch)-2, 0), "…")
	return line(" "+paint(theme.Muted).Render(branch)+paint(theme.Gray).Italic(true).Render(task), width, nil)
}

// agentRow is an agent's line, on a branch of its project's folder: its marker,
// what runs and, in a column of its own at the right, what it is doing.
func (w *workspace) agentRow(l agentLine, place Rect, width int) string {
	var bg color.Color
	focused := w.isFocused(l.agent)
	if focused || w.hovered(place) {
		bg = highlight
	}
	name := ink(theme.Silver, bg)
	if focused {
		name = ink(theme.Bright, bg).Bold(true)
	}
	s := l.project.tabs[l.tab].terms[l.term].shown()
	glyph, style := w.marker(l.name, s)
	if bg != nil {
		style = ui.Over(style, bg)
	}
	branch := "├─ "
	if l.last {
		branch = "└─ "
	}
	word := ""
	switch s {
	case stateIdle:
		word = ink(theme.Muted, bg).Render("idle")
	case stateWorking:
		word = ink(kindColor(l.name), bg).Render("working")
	case stateDone:
		word = ink(softGreen, bg).Bold(true).Render("done")
	case stateFailed:
		word = ink(theme.Red, bg).Bold(true).Render("error")
	case stateWaiting:
		word = ink(theme.Amber, bg).Bold(true).Render("waiting")
	}
	lead := ink(theme.Muted, bg).Render(" " + branch)
	if w.carried().agent == l.project.tabs[l.tab].terms[l.term] { // being dragged
		lead = ink(theme.Pink, bg).Bold(true).Render(" " + w.icons.along + "  ")
	}
	left := lead + style.Render(glyph) + ink(theme.Text, bg).Render(" ") +
		ink(theme.Muted, bg).Render(l.tag+" ")
	// A space at least before the word.
	room := max(width-2-ansi.StringWidth(left)-ansi.StringWidth(word)-1, 0)
	left += name.Render(ansi.Truncate(agentName(l.agent), room, "…"))
	gap := max(width-2-ansi.StringWidth(left)-ansi.StringWidth(word), 0)
	body := line(left+ink(theme.Text, bg).Render(strings.Repeat(" ", gap))+word, max(width-2, 0), bg)
	if bg == nil {
		return " " + body + " "
	}
	if !w.rounded {
		return ink(theme.Text, bg).Render(" ") + body + ink(theme.Text, bg).Render(" ")
	}
	return ui.Cap(bg).Render(ui.LeftCap) + body + ui.Cap(bg).Render(ui.RightCap)
}

// content returns the lines to the right of the sidebar.
func (w *workspace) content() []string {
	a := w.layout()
	rows := make([]string, max(w.height, 0))
	width := a.status.W
	p := w.selected()
	if p == nil {
		welcome, _, _ := w.welcome()
		copy(rows, welcome)
		used := len(welcome)
		for used > 0 && welcome[used-1] == "" {
			used--
		}
		w.drawFire(rows, used)
	} else {
		t := p.current()
		boxes := w.boxes(t)
		drawn := make([][]string, len(boxes))
		for i, box := range boxes {
			drawn[i] = w.paneBox(t, i, box)
		}
		for y := range rows {
			switch {
			case y == tabRow:
				rows[y] = w.tabBar(p)
			case y == tabRow+1:
				rows[y] = paint(border).Render(strings.Repeat("─", width))
			default:
				at := a.status.X
				// Layout gives the boxes of a row from left to right.
				for i, box := range boxes {
					if y >= box.Y && y < box.Y+box.H && box.W > 0 {
						rows[y] += strings.Repeat(" ", max(box.X-at, 0)) + drawn[i][y-box.Y]
						at = box.X + box.W
					}
				}
			}
		}
	}
	// From the bottom: the toolbar, and over it the keys, each under its rule.
	rule := paint(border).Render(strings.Repeat("─", width))
	// With no project there is no toolbar: the keys are the last line.
	switch n := len(rows); {
	case n < 4:
	case w.cardOpen() && p != nil:
		rows[n-4], rows[n-3], rows[n-2], rows[n-1] = "", "", rule, w.footer()
	case p == nil && w.collapsed:
		rows[n-2], rows[n-1] = rule, w.expander()+w.status()
	case p == nil:
		rows[n-2], rows[n-1] = rule, w.status()
	default:
		rows[n-4], rows[n-3], rows[n-2], rows[n-1] = rule, w.status(), rule, w.footer()
	}
	return rows
}

// paneBox draws the terminal i of a tab: a rounded border, a header with what
// runs and where, and its screen. The focused one's border takes its color.
func (w *workspace) paneBox(t *tab, i int, box Rect) []string {
	if box.W < 6 || box.H < 3 {
		return strings.Split(fit("", box.W, max(box.H, 1)), "\n")
	}
	term := t.terms[i]
	edge := paint(border)
	switch {
	case i == t.focus && w.typing:
		edge = paint(kindColor(term.command))
	case i == t.focus:
		edge = paint(theme.Muted)
	}
	if term.summoned > 0 {
		edge = summonEdge(term.summoned)
	}
	inner := box.W - 2
	left, right, top, bottom := edge, edge, edge, edge
	lit := paint(theme.Violet)
	l, r, tp, bt := w.lit(t, box)
	for _, side := range []struct {
		on    bool
		style *lipgloss.Style
	}{{l, &left}, {r, &right}, {tp, &top}, {bt, &bottom}} {
		if side.on {
			*side.style = lit
		}
	}
	across := func(s lipgloss.Style, l, r string) string {
		return s.Render(l + strings.Repeat("─", inner) + r)
	}

	glyph, style := w.marker(term.command, term.shown())
	dot, note := style.Render(glyph), ""
	if isAgent(term) && term.answeredBy != "" {
		note = " (" + term.answeredBy + ")"
	}
	if term.pane.Exited() {
		dot = paint(theme.Gray).Render("○")
		if !asleep(term) {
			note = " (exited)"
		}
	}
	if t.zoomed() {
		note += fmt.Sprintf(" (zoom, +%d)", len(t.terms)-1)
	}
	above := ""
	if s, ok := term.pane.(scrollPane); ok && s.Scrolled() > 0 {
		above = paint(theme.Amber).Render(fmt.Sprintf(" ↑ %d ", s.Scrolled()))
	}
	room := max(inner-closeWidth-3-ansi.StringWidth(above), 0) // beside a space, the dot and a space
	name := headName(w.paneName(term), note, room)
	head := " " + dot + " " + paint(theme.Bright).Bold(i == t.focus).Render(name)
	if left := room - ansi.StringWidth(name) - 3; left >= 4 {
		head += paint(theme.Muted).Render("  " + tail(w.path(term.dir), left))
	}
	head = line(head, inner-closeWidth-ansi.StringWidth(above), nil) + above
	lines := []string{
		across(top, "╭", "╮"),
		left.Render("│") + line(head, inner-closeWidth, nil) + w.cross(headerButton(box), nil) + right.Render("│"),
		left.Render("├") + edge.Render(strings.Repeat("─", inner)) + right.Render("┤"),
	}
	screen := inside(box)
	var output []string
	if screen.W > 0 && screen.H > 0 {
		if s := w.selecting; s != nil && s.moved && s.term == term {
			output = strings.Split(fit(strings.Join(s.marked(), "\n"), screen.W, screen.H), "\n")
		} else {
			output = w.markCopied(term, strings.Split(fit(term.pane.Render(), screen.W, screen.H), "\n"), screen.W)
		}
	}
	bar := w.scrollbar(term, screen.H)
	for y := range screen.H {
		lines = append(lines, left.Render("│")+" "+output[y]+bar[y]+right.Render("│"))
	}
	lines = append(lines, across(bottom, "╰", "╯"))
	// A box too short for the header and the border still takes its height.
	if len(lines) > box.H {
		lines = append(lines[:box.H-1], lines[len(lines)-1])
	}
	return lines
}

// tabLabel is a tab or a button of the tab bar, at its column of the screen.
type tabLabel struct {
	x    int
	text string
	tab  int // or addTab, addSplit
	// agent is the one whose marker the tab shows, if any.
	agent *terminal
}

func (l tabLabel) width() int { return ansi.StringWidth(l.text) }

// tabLabels places p's tabs on the tab bar, scrolled no further than it takes
// for the active one to be in sight, or where the user scrolled it by hand, with
// the button that opens another after them and the one that splits the tab at
// the end, before the moon and the bell. Tabs that do not all fit leave room at
// each end for a marker that counts those out of sight on its side: ‹2 before
// them and 3› after.
func (w *workspace) tabLabels(p *project) []tabLabel {
	bar := w.layout().tabs
	x, end := bar.X+1, bar.X+bar.W-1
	if moon := w.limboRect(); moon.W > 0 { // the moon ends at the bell
		end = moon.X
	}
	var split []tabLabel
	if len(p.current().terms) < maxPanes {
		if at := end - ansi.StringWidth(w.icons.splitLabel()); at > x+16 {
			split = []tabLabel{{x: at, text: w.icons.splitLabel(), tab: addSplit}}
			end = at
		}
	}
	if len(split) > 0 {
		end--
	}
	room := end - x - ansi.StringWidth(w.icons.newTabLabel()) - 1
	agents := make([]*terminal, len(p.tabs))
	heads := make([]string, len(p.tabs))
	for i, t := range p.tabs {
		heads[i] = fmt.Sprintf(" %d ", i+1)
		agents[i] = foremost(t.terms)
		switch {
		case running(t.terms) == 0:
			heads[i] += "○ "
		case agents[i] != nil:
			glyph, _ := w.marker(agents[i].command, agents[i].shown())
			heads[i] += glyph + " "
		}
		if t.note != "" && w.liberOn() {
			heads[i] += w.icons.liber + " "
		}
		if t.remind != nil {
			heads[i] += w.icons.remind + " "
		}
	}
	// texts are the labels of the tabs, each cut to fit in room.
	texts := make([]string, len(p.tabs))
	cut := func(room int) {
		for i, t := range p.tabs {
			name := ansi.Truncate(w.tabName(t), max(min(room-ansi.StringWidth(heads[i])-w.icons.pairWidth(), maxTabName), 0), "…")
			texts[i] = heads[i] + name + w.icons.pairLabel()
		}
	}
	// span is the width of the tabs from one to another, a space between each.
	span := func(from, to int) (n int) {
		for _, s := range texts[from : to+1] {
			n += ansi.StringWidth(s) + 1
		}
		return n - 1
	}
	cut(room)
	// Each marker's room: as wide as the most it may count, and a space. A
	// narrow bar has room for fewer markers, then none, before the tab it has
	// to show, the active one or the one scrolled to, no longer fits with a
	// letter of its name.
	reserve, markers := 0, 0
	if len(texts) > 0 && span(0, len(texts)-1) > room {
		reserve, markers = ansi.StringWidth(fmt.Sprintf(" ‹%d ", len(texts)))+1, 2
		shown := p.active
		if p.byHand() {
			shown = min(p.top, len(texts)-1)
		}
		for markers > 0 && room-markers*reserve < ansi.StringWidth(heads[shown])+1+w.icons.pairWidth() {
			markers--
		}
		cut(room - markers*reserve)
	}
	inner := room - markers*reserve // what the tabs have, with the markers
	first := min(p.top, p.active)
	if p.byHand() {
		first = min(p.top, len(texts)-1)
	}
	for !p.byHand() && first < p.active && span(first, p.active) > inner {
		first++
	}
	// With room to spare after the last tab, those before it come back.
	for first > 0 && span(first-1, len(texts)-1) <= inner {
		first--
	}
	var labels []tabLabel
	start := x
	if first > 0 && markers > 0 {
		labels = append(labels, tabLabel{x: x, text: fmt.Sprintf(" ‹%d ", first), tab: moreLeft})
		x += reserve
		markers--
	}
	limit := start + room - min(markers, 1)*reserve // the room of the marker after the tabs
	last := first - 1
	for i := first; i < len(texts); i++ {
		size := ansi.StringWidth(texts[i])
		if x+size > limit {
			break
		}
		labels = append(labels, tabLabel{x, texts[i], i, agents[i]})
		x += size + 1
		last = i
	}
	if after := len(texts) - 1 - last; after > 0 && markers > 0 {
		more := fmt.Sprintf(" %d› ", after)
		labels = append(labels, tabLabel{x: x, text: more, tab: moreRight})
		x += ansi.StringWidth(more) + 1
	}
	if x+ansi.StringWidth(w.icons.newTabLabel()) <= end {
		labels = append(labels, tabLabel{x: x, text: w.icons.newTabLabel(), tab: addTab})
		x += ansi.StringWidth(w.icons.newTabLabel()) + 1
	}
	if len(w.closed) > 0 && x+ansi.StringWidth(w.icons.reopenLabel()) <= end {
		labels = append(labels, tabLabel{x: x, text: w.icons.reopenLabel(), tab: reopenTab})
		x += ansi.StringWidth(w.icons.reopenLabel()) + 1
	}
	return append(labels, split...)
}

// tabBar draws p's tabs: the active one as a pill, its number in the color of
// what it runs.
func (w *workspace) tabBar(p *project) string {
	bar := w.layout().tabs
	var s strings.Builder
	at := bar.X
	for _, l := range w.tabLabels(p) {
		s.WriteString(strings.Repeat(" ", max(l.x-at, 0)))
		at = l.x + l.width()
		over := w.hovered(Rect{X: l.x, Y: bar.Y, W: l.width(), H: 1})
		if l.tab < 0 {
			s.WriteString(w.bare(l.text, over))
			continue
		}
		if p.tabs[l.tab] == w.carried().tab {
			// The one being dragged is filled, with the ways it can go, or over
			// the moon that takes it the moon, as it goes to rest there.
			mark := " " + w.icons.across + "   " + w.icons.wordGap
			if _, _, refused, ok := w.carriedTab(); ok && refused == "" && w.hovered(w.limboRect()) {
				mark = " " + w.icons.limbo + "   " + w.icons.wordGap
			}
			s.WriteString(w.pill(strings.TrimSuffix(l.text, w.icons.pairLabel())+mark, theme.Bright, theme.Purple))
			continue
		}
		active := l.tab == p.active
		var bg color.Color
		if active { // the one fill of the bar: where the user is
			bg = highlight
		}
		terms := p.tabs[l.tab].terms
		glow := summoningIn(terms)
		if glow > summonFrames/2 { // just opened, it lights up as a button pressed
			bg = theme.Purple
		}
		number, rest, _ := strings.Cut(strings.TrimPrefix(strings.TrimSuffix(l.text, w.icons.pairLabel()), " "), " ")
		name := ink(theme.Gray, bg)
		if active {
			name = ink(theme.Bright, bg).Bold(true)
		} else if over {
			name = ink(theme.Silver, bg)
		}
		if glow == 0 && w.waitsIn(terms) {
			name = ink(w.breathing(), bg).Bold(true)
		}
		body := ink(kindColor(p.tabs[l.tab].current().command), bg).Bold(true).Render(number)
		rest = " " + rest
		if l.agent != nil {
			glyph, style := w.marker(l.agent.command, l.agent.shown())
			if bg != nil {
				style = ui.Over(style, bg)
			}
			// A narrow bar may have cut the marker off.
			if after, ok := strings.CutPrefix(rest, " "+glyph); ok {
				body += name.Render(" ") + style.Render(glyph)
				rest = after
			}
		}
		if glow > 0 { // just opened: the eye finds it
			body += glowText(rest, summonFrames-glow, bg)
		} else {
			body += name.Render(rest)
		}
		body += w.pinMark(Rect{X: w.icons.pinAt(at), Y: bar.Y, W: 1, H: 1}, bg, p.tabs[l.tab].pinned) +
			w.closeMark(Rect{X: at - 2, Y: bar.Y, W: 1, H: 1}, bg)
		switch {
		case bg == nil:
			s.WriteString(" " + body)
		case w.rounded:
			// The × keeps its three cells; the last one rounds the end.
			s.WriteString(ui.Cap(bg).Render(ui.LeftCap) + ansi.Truncate(body, l.width()-2, "") +
				ansi.ResetStyle + ui.Cap(bg).Render(ui.RightCap))
		default:
			s.WriteString(ink(theme.Text, bg).Render(" ") + body)
		}
	}
	return s.String()
}

// overlayLimboDrop shows the moon as a place to let a carried tab go: it stands
// out while the tab is carried, if it can rest, lights up under it, and is
// crossed out in red when that tab cannot rest.
func (w *workspace) overlayLimboDrop(rows []string) {
	b, label := w.limboRect(), w.limboLabel()
	_, _, refused, ok := w.carriedTab()
	if !ok || b.W == 0 {
		return
	}
	var s string
	switch {
	case !w.hovered(b) && refused != "":
		return
	case !w.hovered(b):
		s = w.pill(label, theme.Lavender, highlight)
	case refused != "":
		s = paint(theme.Red).Bold(true).Render(strings.Replace(label, w.icons.limbo, w.icons.failed, 1))
	default:
		s = w.pill(label, theme.Bright, theme.Purple)
	}
	w.put(rows, b.Y, b.X, s)
}

// status is the bottom line: where the keys go and the main ones.
func (w *workspace) status() string {
	mode, fill := " BOARD ", color.Color(theme.Lavender)
	keys := [][2]string{{"enter", "type"}, {"n", "project"}, {"t", "tab"}, {"space", "tab menu"}, {"s", "split"}, {"?", "keys"}}
	switch {
	case w.saveErr != nil:
		mode, fill = " NOT SAVED ", theme.Red
		keys = [][2]string{{"projects", termsafe.Clean(w.saveErr.Error())}}
	case w.help:
		mode, keys = " HELP ", [][2]string{{"any key", "close"}}
	case w.editing():
		mode, fill = " RENAME ", theme.Amber
		keys = [][2]string{{"enter", "save"}, {"esc", "cancel"}}
	case w.dialog != nil:
		mode, fill = " CONFIRM ", theme.Amber
		if w.dialog.safe {
			fill = theme.Lavender
		}
		keys = [][2]string{{"y", "confirm"}, {"esc", "cancel"}, {"←→ enter", "choose"}}
	case w.carried() != drag{}:
		mode, fill = " MOVING ", theme.Pink
		keys = [][2]string{{"drag", "to another place"}, {"release", "to drop it there"}}
	case w.typing:
		mode, fill = " TERMINAL ", kindColor(w.focused().command)
		keys = [][2]string{{"ctrl+q", "board"}, {"alt+shift+arrows", "switch"}, {"wheel", "scroll"}}
		if w.focused().pane.Exited() {
			keys = append([][2]string{{"○", "this terminal has ended"}}, keys...)
		}
	}
	copied := "" // said in a pill of its own: among the keys it went unseen
	if w.note != "" && w.saveErr == nil && !w.help && w.dialog == nil {
		if strings.HasPrefix(w.note, "copied ") {
			copied = " " + w.icons.done + " " + w.note + " "
		} else {
			keys = append([][2]string{{w.icons.done, w.note}}, keys...)
		}
	}
	// A hidden sidebar cannot tell about a new version.
	if note := w.updateNote(); note != "" && w.collapsed && w.saveErr == nil && !w.help && w.dialog == nil {
		keys = append([][2]string{{"↑", note}}, keys...)
	}
	// Dark letters read on every one of these colors.
	head := " " + w.pill(mode, theme.Surface, fill)
	if copied != "" {
		head += " " + w.pill(copied, theme.Surface, softGreen)
	}
	line := func() string {
		s := head
		for i, k := range keys {
			sep := paint(theme.Muted).Render("  ·  ")
			if i == 0 {
				sep = "  "
			}
			s += sep + paint(theme.Lavender).Bold(true).Render(w.chords(k[0])) + paint(theme.Gray).Render(" "+w.chords(k[1]))
		}
		return s
	}
	// A narrow window gets fewer hints, never half of one: the last go first, but
	// "?", which leads to all of them, stays.
	width := w.layout().status.W
	if w.collapsed && w.selected() == nil {
		width = max(width-w.expanderWidth(), 0) // the button shares the line
	}
	for i := len(keys) - 1; i > 0 && ansi.StringWidth(line()) > width; i-- {
		if keys[i][0] != "?" {
			keys = slices.Delete(keys, i, i+1)
		}
	}
	return ansi.Truncate(line(), width, "…")
}

// dialogLayout returns the places of the dialog and of its two buttons.
func (w *workspace) dialogLayout() (box, yes, no Rect) {
	width := min(dialogWidth, max(w.width, 0))
	height := len(w.dialog.body) + 8
	if w.dialog.input != nil {
		height++
	}
	if w.dialog.warning != "" {
		height++
	}
	box = Rect{X: (max(w.width, 0) - width) / 2, Y: max((w.height-height)/2, 0), W: width, H: height}
	y := box.Y + height - 3
	yes = Rect{X: box.X + 3, Y: y, W: ansi.StringWidth(w.dialog.button()) + 2, H: 1}
	no = Rect{X: yes.X + yes.W + 2, Y: y, W: len(" Cancel (esc) "), H: 1}
	return box, yes, no
}

func (w *workspace) overlayDialog(rows []string) {
	d := w.dialog
	box, yes, no := w.dialogLayout()
	room := max(box.W-6, 0)
	text := func(style lipgloss.Style, s string) string {
		return "  " + style.Render(ansi.Truncate(s, room, "…"))
	}
	// The selected button is filled with its color; the other only writes in it.
	button := func(label string, selected bool, accent, resting color.Color) string {
		if selected {
			return w.pill(" "+label+" ", theme.Bright, accent)
		}
		return w.pill(" "+label+" ", resting, highlight)
	}
	content := []string{"", text(paint(theme.Bright).Bold(true), d.title), ""}
	// Going ahead is red where it ends something; saving a name does not.
	accent, resting := color.Color(theme.RedDeep), color.Color(theme.Red)
	if d.input != nil {
		// textinput pads a placeholder of wide characters with NULs.
		field := strings.ReplaceAll(d.input.View(), "\x00", "")
		content = append(content, "  "+ansi.Truncate(field, room, ""))
		accent, resting = theme.Purple, theme.Silver
	}
	if d.safe {
		accent, resting = theme.Purple, theme.Silver
	}
	if d.pick != nil {
		content = append(content, w.pickLines(d, box, room)...)
	} else {
		for _, s := range d.body {
			content = append(content, text(paint(theme.Silver), s))
		}
	}
	if d.warning != "" {
		content = append(content, text(paint(theme.Amber).Bold(true), d.warning))
	}
	buttons := "  " + button(d.button(), d.onAction || d.notice || w.hovered(yes), accent, resting) +
		"  " + button("Cancel (esc)", !d.onAction || w.hovered(no), theme.Purple, theme.Silver)
	if d.notice { // nothing to cancel: the one button closes it
		buttons = "  " + button(d.button(), true, theme.Purple, theme.Silver)
	}
	content = append(content, "", buttons, "")
	w.overlay(rows, box, content)
}

// pickRow is where the list of a chooser starts inside box: under the margin,
// the title, a blank line and the field.
const pickRow = 5

// pickLines draws the list of a chooser: the one marked, or under the mouse, on
// a filled bar, and the line of hints.
func (w *workspace) pickLines(d *dialog, box Rect, room int) (lines []string) {
	p := d.pick
	for i := range p.rows {
		row := Rect{X: box.X + 1, Y: box.Y + pickRow + i, W: box.W - 2, H: 1}
		at := p.first + i
		switch {
		case at >= len(p.shown):
			text := ""
			if i == 0 && len(p.shown) == 0 {
				text = "  " + paint(theme.Muted).Render(p.none)
			}
			lines = append(lines, text)
		case at == p.at || w.hovered(row):
			c := p.shown[at]
			bar := ansi.Truncate(" "+c.label(), room+1, "…")
			bar += strings.Repeat(" ", max(room+1-ansi.StringWidth(bar), 0)) + " "
			lines = append(lines, " "+w.pill(bar, theme.Bright, highlight))
		default:
			c := p.shown[at]
			text := paint(theme.Silver).Render(c.group) + paint(theme.Muted).Render(" › ") + paint(theme.Gray).Render(c.name)
			if c.plain {
				text = paint(theme.Silver).Render(c.name)
			}
			lines = append(lines, "  "+ansi.Truncate(text, room, "…"))
		}
	}
	hint := p.hint
	if hint == "" {
		hint = "↑ ↓ choose · enter go · esc cancel"
	}
	return append(lines, "  "+paint(theme.Muted).Render(hint))
}

// shortcuts is the list the "?" key shows.
var shortcuts = [][2]string{
	{"↑ ↓", "choose a project"},
	{"← →", "choose a tab"},
	{"tab", "choose a terminal of a split tab"},
	{"enter", "type into it"},
	{"ctrl+q", "back to the board"},
	{"alt+shift", "with arrows: tab or project, anywhere"},
	{"a", "who needs you (also alt+shift+a)"},
	{"n", "new project"},
	{"t", "new tab"},
	{"space", "menu of the tab: then press a letter"},
	{"T C", "bring back the closed tab (also alt+shift+t), or choose one"},
	{"o O", "rest the tab in Limbo, or open Limbo (also alt+shift+o)"},
	{"/", "go to a project or tab by name (also alt+shift+f)"},
	{"f", "find text in the output (ctrl+f, or alt+shift+s anywhere)"},
	{"s", "split the tab"},
	{"z", "zoom a terminal (also alt+shift+z)"},
	{"< > - +", "resize the split (or drag a divider); = or double-click evens it"},
	{"shift ↑↓", "move the project (K J, or drag)"},
	{"shift ←→", "move the tab (H L, or drag)"},
	{"p P", "pin the tab, or the project"},
	{"x", "close the terminal"},
	{"d", "remove the project"},
	{"r", "rename the tab (or right-click it)"},
	{"R", "rename the project (or right-click)"},
	{"N", "rename the terminal (or right-click its header)"},
	{"b", "hide or show the sidebar"},
	{"i", "open what the agents told you (Alt+Shift+I anywhere)"},
	{"m", "mute or unmute the bell and sound (or click on/off)"},
	{"[ ]", "lower or raise the volume of the tones (or click - + or a step)"},
	{"u", "restart into an update, or see why not"},
	{"F", "report a problem or send feedback"},
	{"q", "quit"},
	{"wheel", "scroll back through the output"},
	{"shift+pgup / pgdn", "scroll back a page, and forward"},
	{"drag", "copy text from a terminal"},
	{"shift", "select with your terminal instead"},
}

// helpKeys are the keys listed in the help, those of the tools after the split.
func (w *workspace) helpKeys() [][2]string {
	keys := slices.Clone(shortcuts)
	at := slices.IndexFunc(keys, func(k [2]string) bool { return k[0] == "s" }) + 1
	for i, t := range w.active() {
		info := t.Info()
		keys = slices.Insert(keys, at+i, [2]string{info.Letter, info.Help + " (also " + info.Chord + ")"})
	}
	return keys
}

func (w *workspace) overlayHelp(rows []string) {
	content := []string{"", "  " + paint(theme.Bright).Bold(true).Render("Keys"), ""}
	// The keys column fits "alt+shift", and the card grows to show the longest line
	// whole, as far as the window lets it: a Mac's "option+shift" is longer.
	keyW, textW := max(11, ansi.StringWidth(w.chords("alt+shift"))+2), 0
	for _, k := range w.helpKeys() {
		textW = max(textW, ansi.StringWidth(w.chords(k[1])))
	}
	for _, k := range w.helpKeys() {
		content = append(content, "  "+line(paint(theme.Lavender).Bold(true).Render(w.chords(k[0])), keyW, nil)+
			paint(theme.Silver).Render(w.chords(k[1])))
	}
	content = append(content, "")
	// The status line stays in sight: a screen too short for every key loses the
	// last ones, and the space under them first.
	if room := w.height - 3; len(content) > room {
		content = content[:max(room, 0)]
	}
	width, height := min(max(dialogWidth, keyW+textW+6), helpWidest, max(w.width, 0)), len(content)+2
	box := Rect{X: (max(w.width, 0) - width) / 2, Y: max((w.height-height)/2, 0), W: width, H: height}
	w.overlay(rows, box, content)
}

// headName is a terminal's name and the note after it, cut to fit in room. The
// name is cut first, down to a few letters, for the note to stay in sight.
func headName(name, note string, room int) string {
	name = ansi.Truncate(name, max(room-ansi.StringWidth(note), 6), "…")
	return ansi.Truncate(name+note, room, "…")
}

// termName is what a terminal runs, or its shell when it runs nothing.
func (w *workspace) termName(t *terminal) string {
	if t.command != "" {
		return termsafe.Clean(t.command)
	}
	return termsafe.Clean(filepath.Base(w.shell[0]))
}

// paneName is the terminal's given name, or else what it runs.
func (w *workspace) paneName(t *terminal) string { return cmp.Or(t.name, w.termName(t)) }

// tabName is the tab's given name, or else the focused terminal's, and how many
// more share the tab.
func (w *workspace) tabName(t *tab) string {
	return cmp.Or(t.title, w.paneName(t.current())) + others(t)
}

// others says how many terminals share the tab with the focused one.
func others(t *tab) string {
	if n := len(t.terms) - 1; n > 0 {
		return fmt.Sprintf(" +%d", n)
	}
	return ""
}

// name is the project's given name, or else its folder's.
func (w *workspace) name(p *project) string { return cmp.Or(p.title, w.folderName(p)) }

// folderName is the folder of a project's first terminal.
func (w *workspace) folderName(p *project) string {
	dir := p.dir()
	if dir == w.home {
		return "~"
	}
	return termsafe.Clean(filepath.Base(dir))
}

// path is a folder as shown to the user, the home folder written "~".
func (w *workspace) path(dir string) string {
	if w.home != "" && within(dir, w.home) {
		rel, _ := filepath.Rel(w.home, dir)
		dir = filepath.Join("~", rel)
	}
	return termsafe.Clean(dir)
}
