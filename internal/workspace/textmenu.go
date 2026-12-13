// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// A right click on text just selected in a terminal, and copied, opens a menu
// under the click: it writes the text to the page of liber of the tab. It is the
// menu of a tab, with an item of its own. The selection is of the moment: a key,
// another click or the wheel and the screen is not as it was, so a right click
// then is the program's, as it is anywhere else on the terminal.

// dragged is a drag a program kept, for it to copy: ouija saw where it went, not
// what the program copied, which is on the system's clipboard.
type dragged struct {
	term     *terminal
	from, to cell // on the screen of the terminal
}

// has reports whether the cell x, y of the screen is on what the drag covered, as
// reading order has it: the lines between, whole.
func (d *dragged) has(x, y int) bool {
	a, b := d.from, d.to
	if b.y < a.y || b.y == a.y && b.x < a.x {
		a, b = b, a
	}
	return y >= a.y && y <= b.y && (y != a.y || x >= a.x) && (y != b.y || x <= b.x)
}

// over marks the cells the drag covered, on the rows of the screen of width w.
func (d *dragged) over(rows []string, w int) []string {
	a, b := d.from, d.to
	if b.y < a.y || b.y == a.y && b.x < a.x {
		a, b = b, a
	}
	out := slices.Clone(rows)
	for y := max(a.y, 0); y <= b.y && y < len(rows); y++ {
		from, to := 0, w
		if y == a.y {
			from = a.x
		}
		if y == b.y {
			to = b.x + 1
		}
		out[y] = markCols(rows[y], from, min(to, w))
	}
	return out
}

// markCopied marks what was copied from term, if it is the terminal the copy is
// of, on the rows of its screen as they are.
func (w *workspace) markCopied(term *terminal, rows []string, width int) []string {
	switch s, d := w.lastCopy, w.dragged; {
	case s != nil && s.term == term:
		top := 0
		if p, ok := term.pane.(rollPane); ok {
			top = p.Top()
		}
		return s.over(rows, top)
	case d != nil && d.term == term:
		return d.over(rows, width)
	}
	return rows
}

// forgetCopy gives up what a right click could ask for: a key, a click or the
// wheel, and the screen is not as it was.
func (w *workspace) forgetCopy() { w.lastCopy, w.dragged = nil, nil }

// clipboardWait is as long as the clipboard has to answer: a tool that does not
// would hold the screen.
const clipboardWait = 500 * time.Millisecond

// clipboardText is what the clipboard holds, as a program copied it, or why not.
func (w *workspace) clipboardText() (text, why string) {
	const cannot = "Cannot read the clipboard"
	if w.readClipboard == nil {
		return "", cannot
	}
	type reply struct {
		text string
		err  error
	}
	answer := make(chan reply, 1)
	go func() { s, err := w.readClipboard(); answer <- reply{s, err} }()
	select {
	case r := <-answer:
		if r.err != nil {
			return "", cannot
		}
		if text = strings.TrimRight(termsafe.Clean(r.text), " \n"); strings.TrimSpace(text) == "" {
			return "", "Nothing on the clipboard"
		}
		return text, ""
	case <-time.After(clipboardWait):
		return "", cannot
	}
}

// openTextMenu opens the menu of the text selected in term, if the click at m is
// on it, and reports whether it did. What a drag in term selected is ours; what a
// program kept the drag of copied is on the clipboard, and read only now.
func (w *workspace) openTextMenu(p *project, t *tab, term *terminal, screen Rect, m tea.Mouse) bool {
	x, y := m.X-screen.X, m.Y-screen.Y
	var text, why string
	switch s, d := w.lastCopy, w.dragged; {
	case s != nil && s.term == term:
		a, b, ok := s.columns(s.view + y)
		if !ok || x < a || x >= b {
			return false
		}
		text = s.text()
	case d != nil && d.term == term && d.has(x, y):
		text, why = w.clipboardText()
	default:
		return false
	}
	if text == "" && why == "" {
		return false
	}
	item := menuItem{"Send to liber", "s", why, func() tea.Cmd { return w.writeToLiber(t, text) }}
	if why == "" && !w.liberOn() {
		item.off = "liber is off"
	}
	w.tabMenu = &tabMenu{
		project: p, tab: t, items: []menuItem{item},
		preview: oneLine(text), at: cell{m.X, m.Y},
	}
	if w.tabMenuRect().W == 0 {
		w.tabMenu = nil
		return false
	}
	w.menuHeld = true // the release of this click is the menu's: the program never saw it go down
	return true
}

// textMenuRect is where the menu of a selection is: under the click, so that the
// text stays in sight, or over it with no room under, and pulled left to fit the
// screen. It is empty with no room for it.
func (w *workspace) textMenuRect() Rect {
	m := w.tabMenu
	h, width := len(m.items)+3, tabMenuMin // the frame, the items and the line under them
	for _, it := range m.items {
		width = max(width, min(ansi.StringWidth(it.off)+4, tabMenuMax))
	}
	a := w.layout()
	if w.width < width || h > a.status.Y {
		return Rect{}
	}
	y := m.at.y + 1
	if y+h > a.status.Y {
		y = m.at.y - h
	}
	if y < 0 {
		return Rect{}
	}
	return Rect{X: max(min(m.at.x, w.width-width), 0), Y: y, W: width, H: h}
}

// writeToLiber adds text to the page of the tab, on lines of its own, and opens
// the page. A page that cannot hold it is left as it is: nothing is lost unseen.
func (w *workspace) writeToLiber(t *tab, text string) tea.Cmd {
	if text == "" {
		return nil // the menu said why
	}
	if !w.liberOn() {
		w.note = "liber is off: turn it on to write there."
		return nil
	}
	page := strings.TrimRight(t.note, "\n")
	if page != "" {
		page += "\n\n"
	}
	next := page + text + "\n"
	if cleanNote(next) != next {
		w.note = "The liber page of this tab is full."
		return nil
	}
	t.note = next
	w.forgetCopy() // it is sent: the mark has done its part
	// The page opens at the end of it, where the text went, as sending to the agent
	// goes to the agent. The card is over the status line, so it says so itself.
	cmd := w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Notes }))
	w.say("sent to liber")
	return cmd
}
