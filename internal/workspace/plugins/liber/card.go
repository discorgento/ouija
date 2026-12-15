// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package liber

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// width is that of the box, where the window has room for it.
const width = 44

// maxNote is as many characters as a page takes; the workspace keeps it to
// 64 KiB.
const maxNote = 64 << 10

const (
	placeholder = "Notes for this tab, only for you. Kept across runs and in Limbo; gone once the tab is closed for good."
	footer      = "drag to copy · esc close · kept with tab"
	noTab       = "No tab here."
)

// card is the page of the tab in sight, in a box at the right of the terminals.
type card struct {
	host   plugins.Host
	tab    plugins.Tab // the one the page is of; nil with none
	input  textarea.Model
	drag   *drag // while the left button is down on the text
	bar    ui.Scrollbar
	said   string // what came of a copy, in place of the footer
	picked pick   // what the last drag copied, until the page changes
	menu   *menu  // the one a right click opened
}

func newCard(host plugins.Host) *card {
	input := textarea.New()
	input.ShowLineNumbers, input.Prompt = false, ""
	input.CharLimit, input.Placeholder = maxNote, placeholder
	input.MaxHeight = 0 // a page has as many lines as it is given
	styles := input.Styles()
	plain := lipgloss.NewStyle()
	styles.Focused.CursorLine, styles.Focused.Base = plain, plain
	styles.Focused.Text = ui.Paint(theme.Bright)
	styles.Focused.Placeholder = ui.Paint(theme.Muted)
	styles.Focused.Selection = ui.Ink(theme.Bright, theme.Purple) // as over a terminal
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)
	c := &card{host: host, input: input}
	c.show(host.Tab())
	c.fit()
	return c
}

// show puts the page of tab in the box.
func (c *card) show(tab plugins.Tab) {
	c.goOn()
	c.unpick()
	c.menu = nil
	c.tab = tab
	if tab != nil {
		c.input.SetValue(tab.Note())
	} else {
		c.input.SetValue("")
	}
}

// Place is the box: at the right of the area, as high as it.
func (c *card) Place(area ui.Rect) ui.Rect {
	w := min(width, area.W)
	return ui.Rect{X: area.X + area.W - w, Y: area.Y, W: w, H: area.H}
}

// fit sizes the field to the box: its frame, the title and the footer are not
// the field's.
func (c *card) fit() {
	r := c.Place(c.host.Area())
	c.input.SetWidth(max(r.W-4, 1))
	c.input.SetHeight(max(r.H-4, 1))
}

func (c *card) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.goOn() // the text is not where it was
		c.fit()
		return nil
	case tea.KeyPressMsg:
		c.goOn()
		if c.menu != nil {
			switch msg.String() {
			case "esc": // the menu only, not the page
				c.menu = nil
				return nil
			case "enter", menuKey:
				c.sendMenu()
				return nil
			}
			c.menu = nil // any other key goes on to the page
		}
		c.unpick() // before the key: typing over a mark would replace it
		switch msg.String() {
		case "esc", "ctrl+q", "ctrl+c": // as the other cards: ctrl+q goes on to the menu
			c.host.Close()
			return nil
		}
	case tea.MouseClickMsg:
		c.goOn()
		m := msg.Mouse()
		switch {
		case !c.Place(c.host.Area()).Has(m.X, m.Y), m.Button == tea.MouseLeft && c.cross().Has(m.X, m.Y):
			c.host.Close() // a click away, on a tab or a terminal, or on the ×
		case c.menu != nil && c.menuRect().Has(m.X, m.Y):
			c.menuClick(m)
		case m.Button == tea.MouseLeft && c.tab != nil && c.bar.Grab(pageScroll{c}, c.field(), m):
			c.menu = nil
		case m.Button == tea.MouseRight:
			c.openMenu(m)
		default: // a click away from the menu closes it, and does what it would
			c.menu = nil
			if m.Button == tea.MouseLeft {
				c.unpick()
				c.press(m)
			}
		}
		return nil
	case tea.MouseWheelMsg:
		c.goOn()
		switch msg.Mouse().Button {
		case tea.MouseWheelUp:
			pageScroll{c}.Roll(wheelLines)
		case tea.MouseWheelDown:
			pageScroll{c}.Roll(-wheelLines)
		}
		return nil
	case tea.MouseMotionMsg:
		if m := msg.Mouse(); c.bar.Held() {
			if m.Button != tea.MouseLeft {
				c.bar.Release() // the release did not reach ouija
			} else {
				c.bar.Drag(pageScroll{c}, c.field(), m)
			}
			return nil
		}
		return c.move(msg.Mouse())
	case tea.MouseReleaseMsg:
		c.bar.Release()
		return c.release()
	case edgeMsg:
		return c.roll(msg.d)
	case tea.PasteMsg:
		c.goOn()
		c.unpick()
		c.menu = nil
	default: // the blink of its cursor
		var cmd tea.Cmd
		c.input, cmd = c.input.Update(msg)
		return cmd
	}
	if c.tab == nil {
		return nil
	}
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	if v := c.input.Value(); v != c.tab.Note() {
		c.tab.SetNote(v)
		// The tab keeps less than was given, as past its size: the page shows
		// what is kept, never what would be lost unseen.
		if kept := c.tab.Note(); kept != v {
			c.input.SetValue(kept)
		}
	}
	return cmd
}

// Dragging over the text selects it and releasing copies it, as over a terminal.
// The mark stays after the release, until the page is touched.

// drag is the left button held on the text.
type drag struct {
	down    int // the column it went down on
	row     int // and the line, counted from the top of the page
	from    int // the column brought back onto the text
	after   int // that past the character there
	x, y    int // the cell of the field the mouse is on, or past its top or bottom
	moved   bool
	rolling bool // the page is waiting for its next turn
}

// field is where the text of the page is: inside the frame, under the title.
func (c *card) field() ui.Rect {
	r := c.Place(c.host.Area())
	return ui.Rect{X: r.X + 2, Y: r.Y + 2, W: c.input.Width(), H: c.input.Height()}
}

// onRow brings the column x of the line y of the field back onto that line: past
// the end of one the box wraps, PositionAt is already at the start of the next.
func (c *card) onRow(x, y int) int {
	next := c.input.PositionAt(0, y+1)
	if next.Col == 0 || next == c.input.PositionAt(c.input.Width(), y+1) {
		return x // the line ends here, with the spaces typed at its end
	}
	for x > 0 && c.input.PositionAt(x, y) == next {
		x--
	}
	return x
}

// past is the column after the character at x of the line y: a drag takes the one
// under the mouse too.
func (c *card) past(x, y int) int {
	at := c.input.PositionAt(x, y)
	for next := x + 1; next <= x+2; next++ { // a character is two cells at most
		if c.input.PositionAt(next, y) != at {
			return next
		}
	}
	return x
}

// press takes the left button going down: a drag may follow, and a click alone
// leaves the cursor there.
func (c *card) press(m tea.Mouse) {
	f := c.field()
	x, y := max(min(m.X-f.X, f.W-1), 0), m.Y-f.Y
	if c.tab == nil || y < 0 || y >= f.H {
		return
	}
	from := c.onRow(x, y)
	after := from
	if from == x { // brought back, the mouse is past the line, on no character
		after = c.past(x, y)
	}
	c.drag = &drag{down: x, row: c.input.ScrollYOffset() + y, from: from, after: after, x: x, y: y}
	c.input.BeginSelection(from, y)
	c.input.ClearSelection()
	c.input.SetCursorColumn(c.input.Column()) // the arrows go on from here
}

// mark selects from where the button went down to where the mouse is.
func (c *card) mark() {
	d := c.drag
	y := max(min(d.y, c.input.Height()-1), 0)
	x := c.onRow(d.x, y)
	from, row := d.from, d.row-c.input.ScrollYOffset()
	if y < row || y == row && x < from {
		from = d.after // backwards: the character it went down on goes too
	} else if x == d.x {
		x = c.past(x, y)
	}
	c.input.BeginSelection(from, row)
	c.input.ExtendSelection(x, y)
}

// move follows the mouse with the button down. Held past the top or the bottom of
// the text, the page scrolls.
func (c *card) move(m tea.Mouse) tea.Cmd {
	d := c.drag
	if d == nil {
		return nil
	}
	if m.Button != tea.MouseLeft {
		c.LetGo() // the release did not reach ouija
		return nil
	}
	f := c.field()
	d.x, d.y = max(min(m.X-f.X, f.W-1), 0), m.Y-f.Y
	d.moved = d.moved || d.x != d.down || c.input.ScrollYOffset()+d.y != d.row
	if !d.moved {
		return nil
	}
	c.mark()
	if d.edge(f.H) == 0 || d.rolling {
		return nil
	}
	d.rolling = true
	return c.edgeTick(d)
}

// edge is -1 with the mouse above a field h lines high, 1 below it.
func (d *drag) edge(h int) int {
	switch {
	case d.y < 0:
		return -1
	case d.y >= h:
		return 1
	}
	return 0
}

// edgeEvery is how often the page scrolls while the mouse is held past an edge of
// it, a line at a time, as a terminal does.
const edgeEvery = 30 * time.Millisecond

// edgeMsg says that it is time for the page to scroll one more line under d.
type edgeMsg struct{ d *drag }

func (c *card) edgeTick(d *drag) tea.Cmd {
	return tea.Tick(edgeEvery, func(time.Time) tea.Msg { return plugins.Msg{To: c, Body: edgeMsg{d}} })
}

// roll scrolls a line towards the edge the mouse is past, and sets the next turn.
// It stops when the mouse comes back, the button is let go or the text ends.
func (c *card) roll(d *drag) tea.Cmd {
	if c.drag != d {
		return nil
	}
	edge := d.edge(c.input.Height())
	if edge == 0 {
		d.rolling = false
		return nil
	}
	// The field follows its cursor, at the next message it takes.
	top, y := c.input.ScrollYOffset(), -1
	if edge > 0 {
		y = c.input.Height()
	}
	c.input.BeginSelection(0, y)
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(nil)
	c.mark()
	if c.input.ScrollYOffset() == top {
		d.rolling = false
		return cmd
	}
	return tea.Batch(cmd, c.edgeTick(d))
}

// release copies what was dragged over.
func (c *card) release() tea.Cmd {
	d := c.drag
	if d == nil {
		return nil
	}
	c.drag = nil
	if !d.moved {
		return nil
	}
	text := c.input.SelectedText()
	from, to, _ := c.input.Selection()
	// The mark stays, so that it is plain what a right click on it sends: the next
	// key, paste or click takes it away, and typing never replaces it.
	c.picked = pick{text: text, from: from, to: to}
	return c.host.Copy(text)
}

// unpick takes away what the last drag marked, and what a right click on it would
// have sent.
func (c *card) unpick() {
	if c.picked.text != "" {
		c.input.ClearSelection()
	}
	c.picked = pick{}
}

// LetGo gives up a drag, with its mark: its release did not reach ouija.
func (c *card) LetGo() {
	c.bar.Release()
	if c.drag != nil {
		c.drag = nil
		c.input.ClearSelection()
	}
}

// goOn leaves behind a drag and what was said of a copy.
func (c *card) goOn() {
	c.LetGo()
	c.said = ""
}

// Say shows what came of a copy; "" brings the footer back.
func (c *card) Say(said string) { c.said = said }

// Settle follows the tab in sight: the user may go to another with the box
// open. Each change is already on the page it was made on.
func (c *card) Settle() tea.Cmd {
	if tab := c.host.Tab(); tab != c.tab {
		c.show(tab)
	}
	return nil
}

// Closed keeps the page once more, as it is.
func (c *card) Closed() {
	if c.tab != nil && c.input.Value() != c.tab.Note() {
		c.tab.SetNote(c.input.Value())
	}
}

func (c *card) Draw() []string {
	r := c.Place(c.host.Area())
	if r.W < 4 || r.H < 4 {
		return nil
	}
	title := Name
	if c.tab != nil {
		title += " · " + c.tab.Name()
	}
	inner := r.W - 2
	rows := []string{ui.Line(" "+ui.Paint(theme.Lavender).Bold(true).Render(ansi.Truncate(title, max(inner-ui.CloseWidth-2, 1), "…")),
		inner-ui.CloseWidth, nil) + c.host.Look().Cross(c.cross(), nil)}
	body := make([]string, r.H-4)
	if c.tab == nil && len(body) > 0 {
		body[0] = " " + ui.Paint(theme.Muted).Render(noTab)
	} else if c.tab != nil {
		bar := ui.ScrollCells(pageScroll{c}, len(body), c.bar.Held())
		for i, line := range strings.Split(c.input.View(), "\n") {
			if i < len(body) {
				body[i] = " " + line
			}
		}
		for i := range body { // the bar, in the column at the right of the text
			body[i] = ui.Line(body[i], inner-1, nil) + bar[i]
		}
	}
	rows = append(rows, body...)
	last := ui.Paint(theme.Muted).Render(footer)
	if c.said != "" {
		last = ui.Paint(ui.Green).Render(c.said)
	}
	rows = append(rows, " "+last)
	framed := ui.Frame(rows, r.W) // the title, the field, the footer and the frame: r.H rows
	if c.menu != nil {
		c.drawMenu(framed, r.W)
	}
	return framed
}

// Hand is so over the × and over the bar.
func (c *card) Hand(x, y int) bool {
	return c.cross().Has(x, y) || c.tab != nil && pageScroll{c}.Behind() > 0 && c.bar.Column(c.field()).Has(x, y)
}
