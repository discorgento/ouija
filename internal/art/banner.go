// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package art holds shared banner/logo assets used by the CLI and TUI.
package art

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/discorgento/ouija/internal/theme"
)

// OuijaArt is the figlet rendering of "OUIJA", shared between the CLI wizard
// and the chat TUI so the logo is always the same everywhere.
var OuijaArt = []string{
	`   ____  __  ______    _____ `,
	`  / __ \/ / / /  _/   / /   |`,
	` / / / / / / // /__  / / /| |`,
	`/ /_/ / /_/ // // /_/ / ___ |`,
	`\____/\____/___/\____/_/  |_|`,
}

// renderArt builds the colored logo lines for a given time-based shift.
func renderArt(shift int, subtitle string) []string {
	var out []string
	for _, line := range OuijaArt {
		var b strings.Builder
		ci := shift
		for _, r := range line {
			if r != ' ' {
				c := theme.Rainbow[ci%len(theme.Rainbow)]
				s := lipgloss.NewStyle().Bold(true).Foreground(c)
				b.WriteString(s.Render(string(r)))
				ci++
			} else {
				b.WriteRune(r)
			}
		}
		out = append(out, b.String())
	}
	if subtitle != "" {
		s := lipgloss.NewStyle().Foreground(theme.Muted)
		out = append(out, "", s.Render("  "+subtitle))
	}
	return out
}

// Print renders the ouija logo once with a time-based rainbow gradient.
func Print(subtitle string) {
	shift := int(time.Now().UnixMilli()/200) % len(theme.Rainbow)
	fmt.Println()
	for _, l := range renderArt(shift, subtitle) {
		fmt.Println(l)
	}
	fmt.Println()
}

// Animate renders the logo with a short rainbow cycling effect (8 frames ×
// 100ms). It leaves the last frame visible. Uses per-line clear + cursor-up,
// which works in most modern terminals (konsole, iterm2, vscode, gnome).
func Animate(subtitle string) {
	art := renderArt(0, subtitle)
	total := 1 + len(art) + 1 // blank + art lines + blank

	for frame := 0; frame < 8; frame++ {
		shift := frame % len(theme.Rainbow)
		lines := renderArt(shift, subtitle)

		if frame == 0 {
			fmt.Println()
			for _, l := range lines {
				fmt.Println(l)
			}
			fmt.Println()
		} else {
			// Clear each line from bottom to top, then redraw.
			for i := 0; i < total; i++ {
				fmt.Print("\033[A\033[2K\r")
			}
			fmt.Println()
			for _, l := range lines {
				fmt.Println(l)
			}
			fmt.Println()
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// seanceFrame is one frame of the séance intro: the logo shown up to column
// reveal with a diagonal gradient sheen (shift moves it), the planchette (◉)
// under the last column shown, and the letters it has passed spelled out.
// reveal < 0 is the finished logo with the subtitle.
func seanceFrame(shift, reveal int, subtitle string) []string {
	w := LogoWidth()
	out := logoRows(shift, reveal, nil)
	if reveal >= 0 {
		col := min(reveal, w-1)
		pl := lipgloss.NewStyle().Bold(true).Foreground(theme.Pink).Render("◉")
		out = append(out, "  "+strings.Repeat(" ", col)+pl)
		spelled := "OUIJA"[:min(5, col*5/w+1)]
		out = append(out, "  "+theme.GradientText(strings.Join(strings.Split(spelled, ""), " · "), shift))
	} else {
		out = append(out, "")
		out = append(out, "  "+lipgloss.NewStyle().Foreground(theme.Muted).Render(subtitle))
	}
	return out
}

// ShineSpan is how far the shine travels across the logo, from before its
// first diagonal to past its last.
func ShineSpan() int { return LogoWidth() + 2*len(OuijaArt) + 2*shineWidth }

// shineWidth is how many diagonals on each side of its middle the shine lights.
const shineWidth = 2

// Light is the color a light gives the cell of the logo at col, row, or nil to
// leave it to the gradient.
type Light func(col, row int) color.Color

// logoRows are the rows of the logo, LogoWidth+2 wide, shown up to the column
// reveal (all of it below 0), with the gradient moved by shift and lit by light,
// if any.
func logoRows(shift, reveal int, light Light) []string {
	w := LogoWidth()
	colors := theme.Gradient(w+2*len(OuijaArt), shift)
	var out []string
	for row, l := range OuijaArt {
		var b strings.Builder
		for col, r := range l + strings.Repeat(" ", w-len(l)) {
			if r == ' ' || (reveal >= 0 && col > reveal) {
				b.WriteRune(' ')
				continue
			}
			c := colors[col+2*row]
			if light != nil {
				if lit := light(col, row); lit != nil {
					c = lit
				}
			}
			b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(c).Render(string(r)))
		}
		out = append(out, "  "+b.String())
	}
	return out
}

// Lit is the whole logo, as Frame draws it once revealed, with the gradient
// moved by shift and lit by light.
func Lit(shift int, light Light) []string { return logoRows(shift, -1, light) }

// Shine is a band of light across the logo at the place at of ShineSpan, along
// its diagonals, which run from the top right to the bottom left: the cell at
// col, row is on the diagonal col+2*row.
func Shine(at int) Light {
	return func(col, row int) color.Color {
		switch d := col + 2*row - (at - shineWidth); {
		case d == 0:
			return theme.Bright
		case d >= -shineWidth && d <= shineWidth:
			return theme.Blush
		}
		return nil
	}
}

// Lantern is a light held at col, row of the logo: the cells near it light up,
// the nearest the most. A column is half as far as a row.
func Lantern(col, row int) Light {
	return func(c, r int) color.Color {
		dx, dy := float64(c-col)/2, float64(r-row)
		switch d := dx*dx + dy*dy; {
		case d <= 1:
			return theme.Bright
		case d <= 4:
			return theme.Blush
		case d <= 9:
			return theme.Pink
		}
		return nil
	}
}

// Frame is one frame of the séance intro, for a screen that redraws itself:
// the logo's rows, all LogoWidth+2 wide, then two more lines. While reveal is
// ≥ 0 only that many columns show, and the two lines are the planchette under
// the last one and the letters it has passed; below 0 the logo is whole and the
// two lines are empty. shift moves the gradient.
func Frame(shift, reveal int) []string {
	lines := seanceFrame(shift, reveal, "")
	if reveal < 0 {
		lines[len(lines)-1] = ""
	}
	return lines
}

// LogoWidth is the width of OuijaArt.
func LogoWidth() int {
	w := 0
	for _, l := range OuijaArt {
		w = max(w, len(l))
	}
	return w
}

// Seance draws the intro of the CLI wizards: the planchette moves under the
// logo and spells its name, then the gradient sweeps across it (about 1.8s).
// It redraws in place and leaves the finished logo on screen.
func Seance(subtitle string) {
	w := 0
	for _, l := range OuijaArt {
		w = max(w, len(l))
	}
	height := len(OuijaArt) + 2
	draw := func(lines []string, first bool) {
		if !first {
			fmt.Printf("\033[%dA", height)
		}
		for _, l := range lines {
			fmt.Print("\033[2K" + l + "\n")
		}
	}
	fmt.Println()
	frame := 0
	for reveal := 0; reveal < w; reveal += 2 {
		draw(seanceFrame(frame, reveal, subtitle), frame == 0)
		frame++
		time.Sleep(55 * time.Millisecond)
	}
	for i := 0; i < 10; i++ {
		draw(seanceFrame(frame, -1, subtitle), false)
		frame++
		time.Sleep(60 * time.Millisecond)
	}
	fmt.Println()
}
