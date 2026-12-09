// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// Alert is a box in the middle of a card that says why something failed, where it
// is seen, in place of a line at the foot that is cut short and goes unread. It
// stays until the user reads it away with a key or a click, which it takes and
// nothing else gets.
//
// A card keeps one, shows it with Show, lets it Eat the first key or click, and
// draws it with Over, over the rows it has made:
//
//	if c.alert.Eat() { return nil }                      // in Update, first
//	c.alert.Show("Docker did not do that", err.Error())  // when something fails
//	lines = c.alert.Over(lines, inner, top, bottom)       // in Draw, last
type Alert struct {
	title string
	text  string
}

// Show opens the box with a title and what to say, which may be several lines.
func (a *Alert) Show(title, text string) { a.title, a.text = title, strings.TrimSpace(text) }

// Shown reports whether the box is open.
func (a *Alert) Shown() bool { return a.text != "" }

// Eat closes the box, and says whether it was open: the key or click that did
// it is not for the card.
func (a *Alert) Eat() bool {
	was := a.text != ""
	a.text = ""
	return was
}

// Over lays the box on lines, rows of width cells, in the middle of the rows from
// top up to bottom. Rows too few to hold it are left as they are.
func (a *Alert) Over(lines []string, width, top, bottom int) []string {
	if a.text == "" || width < 24 {
		return lines
	}
	w := min(width-4, 70)
	content := []string{""}
	for _, line := range strings.Split(a.text, "\n") {
		for _, l := range strings.Split(ansi.Wrap(OneLine(line), w-6, ""), "\n") {
			content = append(content, "  "+Paint(theme.Bright).Render(l))
		}
	}
	content = append(content, "", "  "+Paint(theme.Muted).Render("Press any key to go on."), "")
	title := a.title
	if title == "" {
		title = "Something went wrong"
	}
	box := Box(" "+title+" ", content, w, theme.Red)
	bottom = min(bottom, len(lines))
	if top < 0 || bottom-top < len(box) {
		return lines
	}
	y := top + (bottom-top-len(box))/2
	out := append([]string(nil), lines...)
	Paste(out, Rect{X: (width - w) / 2, Y: y, W: w, H: len(box)}, box, width)
	return out
}
