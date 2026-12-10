// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/discorgento/ouija/internal/theme"
)

// The palette is made for a dark terminal with many colors. These say that the terminal
// is another one, once it answers, and Paint and Ink then keep the text readable there.
// They change only on the loop that also draws.
var (
	// Light is whether the background of the terminal is a light one.
	Light bool
	// Few is whether the terminal has only the sixteen colors of ANSI.
	Few bool
)

// legible is the contrast the text is given where the palette has less.
const legible = 4

// onTerminal is fg as it reads on the terminal's own background.
func onTerminal(fg color.Color) color.Color {
	if !Light {
		return fg
	}
	if fg == theme.Bright || fg == theme.Silver {
		return theme.Text // the terminal knows the color of its own text
	}
	return towards(fg, color.White, color.Black)
}

// onFill is fg and bg as they read one over the other.
func onFill(fg, bg color.Color) (color.Color, color.Color) {
	if Light && fg == theme.Text {
		fg = theme.Bright // the terminal's own text is dark, as the fill is
	}
	if !Few {
		return fg, bg
	}
	// The dark colors of the palette would come out blue or gray, over blue.
	if dark(fg) {
		fg = lipgloss.Black
	}
	if bg = fill(bg); bg == lipgloss.Black {
		fg = towards(fg, color.Black, color.White)
	}
	return fg, bg
}

// fill is bg as the terminal has it.
func fill(bg color.Color) color.Color {
	if Few && dark(bg) {
		return lipgloss.Black
	}
	return bg
}

// Over is style over bg: its color was chosen for the terminal's own background.
func Over(style lipgloss.Style, bg color.Color) lipgloss.Style {
	fg := style.GetForeground()
	if Light && fg != theme.Text {
		fg = towards(fg, bg, color.White)
	}
	fg, bg = onFill(fg, bg)
	return style.Foreground(fg).Background(bg)
}

// Cap is the style of the round ends of a pill of color bg.
func Cap(bg color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(fill(bg)) }

// towards takes c to the color to, no more than it needs to be read over bg.
func towards(c, bg, to color.Color) color.Color {
	if _, none := c.(lipgloss.NoColor); none {
		return c
	}
	for step := range 10 {
		if got := mix(c, to, float64(step)/10); contrast(got, bg) >= legible {
			if step == 0 {
				return c
			}
			return got
		}
	}
	return to
}

// mix is c with part, from 0 to 1, of d.
func mix(c, d color.Color, part float64) color.Color {
	r, g, b, _ := c.RGBA()
	x, y, z, _ := d.RGBA()
	one := func(from, to uint32) uint8 {
		return uint8((float64(from)*(1-part) + float64(to)*part) / 257)
	}
	return color.RGBA{one(r, x), one(g, y), one(b, z), 0xff}
}

// dark reports whether c is almost black.
func dark(c color.Color) bool {
	if _, none := c.(lipgloss.NoColor); none {
		return false
	}
	return luminance(c) < 0.03
}

// contrast between two colors, from 1 to 21, and the luminance it comes from, as the
// accessibility guidelines of the web (WCAG) have them.
func contrast(a, b color.Color) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	part := func(v uint32) float64 {
		f := float64(v) / 0xffff
		return f * f // near enough to the curve of sRGB
	}
	return 0.2126*part(r) + 0.7152*part(g) + 0.0722*part(b)
}
