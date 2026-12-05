// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"image/color"
	"math/rand/v2"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/discorgento/ouija/internal/theme"
)

// Two effects draw the eye. A terminal just summoned, in a new project, tab or
// split, has its border run through the colors of the theme for a moment. And
// under the welcome a violet fire burns, hottest in the middle, for as long as
// the welcome is in sight and the window has the focus. Neither runs with
// motion turned off.

// ── the summoning ────────────────────────────────────────────────────

const summonFrames = 24 // ≈1.4s

// The turns of the effects' clocks; a variable, so that the tests, which run
// the commands they are given, need not wait for them.
var (
	summonStep = 60 * time.Millisecond
	fireStep   = 80 * time.Millisecond
)

type summonMsg struct{}

func summonTick() tea.Cmd {
	return tea.Tick(summonStep, func(time.Time) tea.Msg { return summonMsg{} })
}

// summonLength is how many frames a summoning lasts; a variable, so that the
// tests, which read the screen at once, see it without one.
var summonLength = summonFrames

// summon marks t as just summoned, to be shown as such.
func summon(t *terminal) *terminal {
	if !theme.NoMotion {
		t.summoned = summonLength
	}
	return t
}

// summoningAny reports whether a terminal still shows its summoning.
func (w *workspace) summoningAny() bool {
	for _, t := range w.terms() {
		if t.summoned > 0 {
			return true
		}
	}
	return false
}

// stepSummon is one turn of the summonings: it returns the next, or nil once
// they are all over.
func (w *workspace) stepSummon() tea.Cmd {
	for _, t := range w.terms() {
		t.summoned = max(t.summoned-1, 0)
	}
	if !w.summoningAny() {
		w.summoning = false
		return nil
	}
	return summonTick()
}

// summoningIn is what is left of the summoning of terms, the most of them, or 0.
func summoningIn(terms []*terminal) int {
	left := 0
	for _, t := range terms {
		left = max(left, t.summoned)
	}
	return left
}

// glowText is s running through the theme's gradient, moved by shift, over bg
// if it is not nil.
func glowText(s string, shift int, bg color.Color) string {
	runes := []rune(s)
	colors := theme.Gradient(len(runes), shift)
	var b strings.Builder
	for i, r := range runes {
		b.WriteString(ink(colors[i], bg).Bold(true).Render(string(r)))
	}
	return b.String()
}

// ── the agents that wait ─────────────────────────────────────────────

// An agent that waits for the user, or is done and not yet seen, makes the
// names of its tab and project breathe, slowly, until the user goes to it; on the clock that reads the
// agents' screens, which runs while there is one.

// breath are the colors of a breath, one to a reading of the screens.
var breath = func() []color.Color {
	return []color.Color{theme.Lavender, theme.Pink, theme.Blush, theme.Bright, theme.Blush, theme.Pink, theme.Lavender, theme.Violet}
}

// breathing is the color of the names of an agent that waits, now.
func (w *workspace) breathing() color.Color {
	b := breath()
	return b[w.spin%len(b)]
}

// waitsIn reports whether one of terms is an agent that waits for the user, or
// is done, other than the one the user is in.
func (w *workspace) waitsIn(terms []*terminal) bool {
	if theme.NoMotion {
		return false
	}
	for _, t := range terms {
		needs := t.shown() == stateWaiting || t.shown() == stateDone
		if isAgent(t) && needs && !(t == w.focused() && w.typing && !w.blurred) {
			return true
		}
	}
	return false
}

// summonEdge is the color of the border of a terminal summoned frames ago,
// running through the theme's.
func summonEdge(left int) lipgloss.Style {
	return paint(theme.Rainbow[(summonFrames-left)%len(theme.Rainbow)]).Bold(true)
}

// ── the fire ─────────────────────────────────────────────────────────

const fireRows = 6 // lines of the screen; each holds two rows of the fire

type fireMsg struct{ run int }

// fire is a field of heat, from 0, cold, to the last of fireColors. The bottom
// row feeds it, and each step every cell takes the heat of the one under it,
// cooled a little and blown sideways.
type fire struct {
	w, h int
	heat []int
	run  int
}

// fireColors are the heat's, from the coldest that shows.
var fireColors = func() []color.Color {
	return []color.Color{
		lipgloss.Color("#1e1930"), lipgloss.Color("#2c2250"), theme.Muted, theme.Purple,
		theme.Violet, theme.Lavender, theme.Pink, theme.Blush,
	}
}

// grow gives the fire a new size, cold, when it changes.
func (f *fire) grow(width, height int) {
	if f.w == width && f.h == height {
		return
	}
	f.w, f.h, f.heat = width, height, make([]int, width*height)
}

// spread moves the fire one step on.
func (f *fire) spread() {
	if f.w == 0 || f.h == 0 {
		return
	}
	hottest := len(fireColors()) - 1
	// The bottom row burns, hottest in the middle, fading towards the sides.
	for x := range f.w {
		d := float64(x-f.w/2) / float64(max(f.w/2, 1))
		f.heat[(f.h-1)*f.w+x] = max(int(float64(hottest)*(1-d*d*1.2)+0.5), 0)
	}
	for y := 1; y < f.h; y++ {
		for x := range f.w {
			r := rand.IntN(4)
			to := min(max(x-r+1, 0), f.w-1)
			f.heat[(y-1)*f.w+to] = max(f.heat[y*f.w+x]-(r&1), 0)
		}
	}
}

// lines draws the fire, two of its rows to a line with half blocks; what is
// cold shows the terminal's own background.
func (f *fire) lines() []string {
	colors := fireColors()
	cells := map[[2]int]string{}
	cell := func(top, bottom int) string {
		if s, ok := cells[[2]int{top, bottom}]; ok {
			return s
		}
		var s string
		switch {
		case top == 0 && bottom == 0:
			s = " "
		case top == 0:
			s = paint(colors[bottom]).Render("▄")
		case bottom == 0:
			s = paint(colors[top]).Render("▀")
		default:
			s = paint(colors[top]).Background(colors[bottom]).Render("▀")
		}
		cells[[2]int{top, bottom}] = s
		return s
	}
	out := make([]string, f.h/2)
	for i := range out {
		var b strings.Builder
		for x := range f.w {
			b.WriteString(cell(f.heat[2*i*f.w+x], f.heat[(2*i+1)*f.w+x]))
		}
		out[i] = b.String()
	}
	return out
}

// burning reports whether the fire is to move: the welcome is in sight, the
// window has the focus and motion is on.
func (w *workspace) burning() bool {
	return !theme.NoMotion && !w.blurred && w.selected() == nil && w.height >= 20
}

// kindle starts the fire's clock, if it is not running and it is to burn.
func (w *workspace) kindle() tea.Cmd {
	if w.fireOn || !w.burning() {
		return nil
	}
	w.fireOn = true
	w.flames.run++
	msg := fireMsg{w.flames.run}
	return tea.Tick(fireStep, func(time.Time) tea.Msg { return msg })
}

// stepFire moves the fire on, and stops its clock once it is not to burn.
func (w *workspace) stepFire(msg fireMsg) tea.Cmd {
	if msg.run != w.flames.run {
		return nil
	}
	if !w.burning() {
		w.fireOn = false
		return nil
	}
	w.flames.grow(w.layout().status.W, 2*fireRows)
	w.flames.spread()
	if !w.moving {
		w.glow++ // the logo's own clock starts once the intro is over
	}
	return tea.Tick(fireStep, func(time.Time) tea.Msg { return msg })
}

// drawFire lays the fire over the bottom lines of rows, the welcome's, above the
// rules and the status line, where nothing else is.
func (w *workspace) drawFire(rows []string, used int) {
	if theme.NoMotion || w.flames.w != w.layout().status.W {
		return
	}
	lines := w.flames.lines()
	bottom := len(rows) - 2 // the rule and the status line
	first := bottom - len(lines)
	w.fireTop = -1
	if first < used+1 {
		return // no room under the welcome
	}
	w.fireTop = first
	copy(rows[first:bottom], lines)
}

// stir feeds the fire under the mouse at x, y: moving over it raises the flames
// there, and a click sends one up to the top.
func (w *workspace) stir(x, y int, click bool) {
	f := &w.flames
	if w.fireTop < 0 || f.w != w.layout().status.W || y < w.fireTop || y >= w.fireTop+fireRows {
		return
	}
	hottest := len(fireColors()) - 1
	fx, fy := x-w.layout().status.X, 2*(y-w.fireTop)
	reach, from, heat := 2, fy, hottest-1
	if click {
		reach, from, heat = 3, 0, hottest
	}
	for yy := from; yy < f.h; yy++ {
		for xx := fx - reach; xx <= fx+reach; xx++ {
			if xx >= 0 && xx < f.w {
				f.heat[yy*f.w+xx] = max(f.heat[yy*f.w+xx], heat)
			}
		}
		if !click && yy > fy {
			break // two rows of the fire to a line of the screen
		}
	}
}
