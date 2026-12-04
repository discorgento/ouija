// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// While the mouse is over a button of the tab bar, a line under it says what
// the button does and its key. It sits on the rule under the bar, so it covers
// no terminal, and gives way to whatever is on top: a drag, a dialog, the help,
// the inbox or the balloon. The key is the one that works where the user is: in
// the menu its letter, in a terminal ouija's chord for anywhere, or else ctrl+q
// before the letter. A flag or a × of a tab other than the active one names
// none, as the keys act on the active tab.

// hint is what the button under the mouse does, and where to say it: at is the
// place of the text with a space on each side, on the rule under the bar, from
// the button's column and pulled left to fit the screen. Both are zero with
// nothing to say.
func (w *workspace) hint() (text string, at Rect) {
	p := w.selected()
	if w.mouseAt.W == 0 || p == nil || w.held != nil || w.dialog != nil || w.help || w.inboxOpen {
		return "", Rect{}
	}
	bar := w.layout().tabs
	x, y := w.mouseAt.X, w.mouseAt.Y
	if y != bar.Y {
		return "", Rect{}
	}
	from := -1
	if bell := w.bellRect(); bell.has(x, y) {
		text, from = "Notifications"+w.key("i", "alt+shift+i"), bell.X
	}
	for _, l := range w.tabLabels(p) {
		if !(Rect{l.x, bar.Y, l.width(), 1}).has(x, y) {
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
		case l.tab >= 0 && x == end-4:
			text, from = w.pinHint(p, l.tab), x-1
		case l.tab >= 0 && x == end-2:
			text, from = w.closeHint(p, l.tab), x-1
		}
	}
	if text == "" {
		return "", Rect{}
	}
	width := ansi.StringWidth(text) + 2
	return text, Rect{max(min(from, w.width-width), 0), bar.Y + 1, width, 1}
}

// key is how a hint names the key of the menu letter: as it is in the menu, and
// in a terminal as anywhere, the chord that works there, or else after ctrl+q.
func (w *workspace) key(letter, anywhere string) string {
	switch {
	case !w.typing:
		return " · " + letter
	case anywhere != "":
		return " · " + anywhere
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
	if text == "" || at.overlaps(w.bannerAt().whole) {
		return
	}
	does, key, _ := strings.Cut(text, " · ")
	s := ink(theme.Bright, highlight).Render(" " + does)
	if key != "" {
		s += ink(theme.Lavender, highlight).Render(" · " + key)
	}
	w.put(rows, at.Y, at.X, s+ink(theme.Bright, highlight).Render(" "))
}
