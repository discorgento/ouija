// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/discorgento/ouija/internal/theme"
)

// onA makes the terminal a light one, or one of few colors, for the test.
func onA(t *testing.T, light, few bool) {
	t.Helper()
	l, f := Light, Few
	t.Cleanup(func() { Light, Few = l, f })
	Light, Few = light, few
}

// accents are the colors the text is painted in.
var accents = []color.Color{
	theme.Pink, theme.Blush, theme.Lavender, theme.Mauve, theme.Violet, theme.Purple, theme.Bright, theme.Silver,
	theme.Gray, theme.Muted, theme.Green, theme.Amber, theme.Orange, theme.Red, Green,
}

func TestADarkTerminalKeepsThePalette(t *testing.T) {
	onA(t, false, false)
	for _, c := range accents {
		if got := Paint(c).GetForeground(); got != c {
			t.Errorf("%v painted as %v", c, got)
		}
		if s := Ink(c, Selected); s.GetForeground() != c || s.GetBackground() != Selected {
			t.Errorf("%v over the fill is %v over %v", c, s.GetForeground(), s.GetBackground())
		}
	}
}

func TestTextReadsOnALightTerminal(t *testing.T) {
	onA(t, true, false)
	for _, c := range accents {
		got := Paint(c).GetForeground()
		if got == theme.Text {
			continue // the terminal's own
		}
		if n := contrast(got, color.White); n < legible {
			t.Errorf("%v on white has a contrast of %.1f", c, n)
		}
		// The same style taken over a fill, as the sign of an agent in a chosen row.
		if n := contrast(Over(Paint(c), Selected).GetForeground(), Selected); n < legible {
			t.Errorf("%v taken over the fill has a contrast of %.1f", c, n)
		}
	}
	if got := Over(Paint(theme.Bright), Selected).GetForeground(); got != theme.Bright {
		t.Errorf("bright text over the fill is %v", got)
	}
	if got := Ink(theme.Text, Selected).GetForeground(); got != theme.Bright {
		t.Errorf("the terminal's own dark text stays over the fill: %v", got)
	}
}

func TestFillsWithFewColors(t *testing.T) {
	onA(t, false, true)
	for _, c := range []color.Color{theme.Lavender, theme.Muted, theme.Bright} {
		s := Ink(c, Selected)
		if s.GetBackground() != lipgloss.Black {
			t.Errorf("the fill is %v, want black", s.GetBackground())
		}
		if n := contrast(s.GetForeground(), color.Black); n < legible {
			t.Errorf("%v over black has a contrast of %.1f", c, n)
		}
	}
	if s := Ink(theme.Surface, theme.Lavender); s.GetForeground() != lipgloss.Black || s.GetBackground() != theme.Lavender {
		t.Errorf("dark letters over an accent are %v over %v", s.GetForeground(), s.GetBackground())
	}
}

// Bold black is gray on a terminal of few colors, which does not read over a fill.
func TestDarkLettersOfAPillStayBlackWithFewColors(t *testing.T) {
	onA(t, false, true)
	if strong(Ink(theme.Surface, theme.Lavender)).GetBold() {
		t.Error("black letters are bold")
	}
	if !strong(Ink(theme.Bright, theme.Purple)).GetBold() {
		t.Error("bright letters are not bold")
	}
	Few = false
	if !strong(Ink(theme.Surface, theme.Lavender)).GetBold() {
		t.Error("dark letters are not bold with many colors")
	}
}
