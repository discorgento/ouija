// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// While the mouse is over a button of the tab bar, a line under it says what
// the button does and its key. It sits on the rule under the bar, so it covers
// no terminal, and gives way to whatever is on top: a drag, a dialog, the help,
// the inbox, Limbo or the balloon. The key is the one that works where the user
// is: in the menu its letter, in a terminal ouija's chord for anywhere, or else
// ctrl+q before the letter. A flag or a × of a tab other than the active one
// names none, as the keys act on the active tab.

// hint is what the button under the mouse does, and where to say it: at is the
// place of the text with a space on each side, on the rule under the bar, from
// the button's column and pulled left to fit the screen. Both are zero with
// nothing to say.
func (w *workspace) hint() (text string, at Rect) {
	p := w.selected()
	busy := w.held != nil || w.sizing != nil || w.selecting != nil || w.passing != nil || w.dialog != nil || w.help || w.inboxOpen ||
		w.limboOpen || w.tabMenu != nil || w.cardOpen()
	if w.mouseAt.W == 0 || p == nil || busy {
		return "", Rect{}
	}
	a := w.layout()
	bar := a.tabs
	x, y := w.mouseAt.X, w.mouseAt.Y
	// A tool of the last line is told of on the rule over it.
	if t, ok := w.pluginAt(x, y); ok && y > 0 {
		info := t.plugin.Info()
		hint := info.Hint + w.key(info.Letter, info.Chord)
		n := ansi.StringWidth(hint) + 2
		return hint, Rect{X: max(min(t.at.X, w.width-n), 0), Y: y - 1, W: min(n, w.width), H: 1}
	}
	// On a screen this low the rule under the bar is the status line's.
	if y != bar.Y || bar.Y+1 >= a.status.Y-1 {
		return "", Rect{}
	}
	from := -1
	if bell := w.bellRect(); bell.Has(x, y) {
		text, from = "Notifications"+w.key("i", "alt+shift+i"), bell.X
	}
	if moon := w.limboRect(); moon.Has(x, y) {
		text, from = "Limbo: invoke resting tabs"+w.key("O", "alt+shift+o"), moon.X
		if len(w.limbo) == 0 { // nothing rests yet: say what it is for
			text = "Limbo: send a tab away, bring it back later" + w.key("O", "alt+shift+o")
		}
	}
	for _, l := range w.tabLabels(p) {
		if !(Rect{X: l.x, Y: bar.Y, W: l.width(), H: 1}).Has(x, y) {
			continue
		}
		end := l.x + l.width()
		switch {
		case l.tab == addTab:
			text, from = "New tab"+w.key("t", ""), l.x
		case l.tab == addSplit:
			text, from = "Split"+w.key("s", ""), l.x
		case l.tab == reopenTab:
			text, from = w.reopenHint(), l.x
		case l.tab == moreLeft || l.tab == moreRight:
			text, from = w.moreHint(p, l.tab), l.x
		case l.tab >= 0 && x == w.icons.pinAt(end):
			text, from = w.pinHint(p, l.tab), x-1
		case l.tab >= 0 && x == end-2:
			text, from = w.closeHint(p, l.tab), x-1
		}
	}
	if text == "" {
		return "", Rect{}
	}
	// Pulled left to fit, but never over the sidebar: cut short instead.
	width := ansi.StringWidth(text) + 2
	left := max(min(from, w.width-width), bar.X)
	if room := w.width - left - 2; room < width-2 {
		if room < minHint {
			return "", Rect{}
		}
		text = ansi.Truncate(text, room, "…")
		width = ansi.StringWidth(text) + 2
	}
	return text, Rect{X: left, Y: bar.Y + 1, W: width, H: 1}
}

// minHint is the narrowest a hint is cut to; with less room it says nothing.
const minHint = 8

// key is how a hint names the key of the menu letter: as it is in the menu, and
// in a terminal as anywhere, the chord that works there, or else after ctrl+q.
func (w *workspace) key(letter, anywhere string) string {
	switch {
	case !w.typing:
		return " · " + letter
	case anywhere != "":
		return " · " + w.chords(anywhere)
	}
	return " · ctrl+q " + letter
}

// reopenHint says what ↶ does: with one closed tab it brings it back, with more
// it asks which.
func (w *workspace) reopenHint() string {
	if n := len(w.closed); n > 1 {
		return fmt.Sprintf("Reopen a closed tab (%d)", n) + w.key("C", "")
	}
	return "Reopen closed tab" + w.key("T", "alt+shift+t")
}

// pinHint says what the flag of p's tab i does.
func (w *workspace) pinHint(p *project, i int) string {
	does := "Pin"
	if p.tabs[i].pinned {
		does = "Unpin"
	}
	if i != p.active {
		return does
	}
	return does + w.key("p", "")
}

// closeHint says what the × of p's tab i does. The x of the menu closes the
// terminal in focus of the active tab, which is the tab only when it has no
// other.
func (w *workspace) closeHint(p *project, i int) string {
	if i != p.active || len(p.tabs[i].terms) > 1 {
		return "Close tab"
	}
	return "Close tab" + w.key("x", "")
}

// overlayHint draws the hint, unless the balloon is where it would go.
func (w *workspace) overlayHint(rows []string) {
	text, at := w.hint()
	if text == "" && w.dialog == nil && !w.help && w.tabMenu == nil && !w.cardOpen() {
		text, at = w.railHint()
	}
	if text == "" || at.Overlaps(w.bannerAt().whole) {
		return
	}
	does, key, _ := strings.Cut(text, " · ")
	left := ink(theme.Bright, highlight).Render(" ")
	right := left
	if w.rounded { // round ends in place of the spaces, as a button's
		left, right = ui.Cap(highlight).Render(ui.LeftCap), ui.Cap(highlight).Render(ui.RightCap)
	}
	s := left + ink(theme.Bright, highlight).Render(does)
	if key != "" {
		s += ink(theme.Lavender, highlight).Render(" · " + key)
	}
	w.put(rows, at.Y, at.X, s+right)
}
