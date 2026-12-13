// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"image/color"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// Frame puts the lines of a card, width cells wide, inside its border. At the
// lines listed in joints a rule inside reaches the border.
func Frame(content []string, width int, joints ...int) []string {
	edge := Paint(theme.Lavender)
	inner := max(width-2, 0)
	lines := []string{edge.Render("╭" + strings.Repeat("─", inner) + "╮")}
	for i, s := range content {
		left, right := "│", "│"
		if slices.Contains(joints, i) {
			left, right = "├", "┤"
		}
		lines = append(lines, edge.Render(left)+Line(s, inner, nil)+edge.Render(right))
	}
	return append(lines, edge.Render("╰"+strings.Repeat("─", inner)+"╯"))
}

// Box is lines inside a border of its own color, width cells wide, with a title
// on the top rule: for what stands over a card, such as a menu or an error.
func Box(title string, content []string, width int, edge color.Color) []string {
	inner := max(width-2, 0)
	line := Paint(edge)
	top := line.Render("╭" + strings.Repeat("─", inner) + "╮")
	if title != "" {
		t := ansi.Truncate(title, max(inner-2, 0), "…")
		top = line.Render("╭─") + line.Bold(true).Render(t) + line.Render(strings.Repeat("─", max(inner-1-ansi.StringWidth(t), 0))+"╮")
	}
	lines := []string{top}
	for _, s := range content {
		lines = append(lines, line.Render("│")+Line(s, inner, nil)+line.Render("│"))
	}
	return append(lines, line.Render("╰"+strings.Repeat("─", inner)+"╯"))
}

// Paste lays lines over the screen of rows, width cells wide, at r. Whatever the
// width of the lines, the rows stay width cells wide.
func Paste(rows []string, r Rect, lines []string, width int) {
	for i, s := range lines {
		if y := r.Y + i; y < len(rows) {
			after := ansi.TruncateLeft(rows[y], r.X+r.W, "")
			rows[y] = Fit(ansi.Truncate(rows[y], r.X, "")+ansi.ResetStyle+s+ansi.ResetStyle+after, width, 1)
		}
	}
}

// PasteCard is Paste for the lines of a card, which are r.W cells wide, as every
// card promises and its tests check. The screen is drawn at each move of the
// mouse, and each row of it is read cell by cell to be cut, which is what makes a
// large window slow: so here the row is cut and joined, and measured again only
// when its left part is not as wide as its place. A card that reaches the edge
// leaves nothing after it to read.
func PasteCard(rows []string, r Rect, lines []string, width int) {
	for i, s := range lines {
		y := r.Y + i
		if y >= len(rows) {
			continue
		}
		before := ansi.Truncate(rows[y], r.X, "")
		after := ""
		if r.X+r.W < width {
			after = ansi.TruncateLeft(rows[y], r.X+r.W, "")
		}
		joined := before + ansi.ResetStyle + s + ansi.ResetStyle + after
		if ansi.StringWidth(before) != r.X || r.X+r.W > width {
			joined = Fit(joined, width, 1)
		}
		rows[y] = joined
	}
}

// Ask is the last line of a card that waits for a yes: the question, cut to fit,
// and always the way to answer it.
func Ask(question string, width int) string {
	const hint = "   y yes · any other key no"
	room := max(width-ansi.StringWidth(hint)-1, 8)
	return " " + Paint(theme.Red).Bold(true).Render(ansi.Truncate(question, room, "…")) + Paint(theme.Silver).Render(hint)
}

// Foot is the last line of a card: what was just said and the keys. One that
// does not fit goes whole, from the end, but the last, which leaves the card.
func Foot(said string, keys [][2]string, width int) string {
	draw := func() string {
		s := " "
		if said != "" {
			s += Paint(theme.Amber).Render(said) + "  "
		}
		for i, k := range keys {
			if i > 0 {
				s += Paint(theme.Muted).Render("  ·  ")
			}
			s += Paint(theme.Lavender).Bold(true).Render(k[0]) + Paint(theme.Silver).Render(" "+k[1])
		}
		return s
	}
	for len(keys) > 1 && ansi.StringWidth(draw()) > width {
		keys = slices.Delete(slices.Clone(keys), len(keys)-2, len(keys)-1)
	}
	return ansi.Truncate(draw(), width, "…")
}
