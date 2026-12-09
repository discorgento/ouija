// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"image/color"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/art"
	"github.com/discorgento/ouija/internal/theme"
)

// The welcome moves as the chat's does: the planchette spells the name under
// the logo, then the gradient flows for a while and rests.
const (
	animStep     = 120 * time.Millisecond
	introTicks   = 12 // ≈1.4s
	welcomeTicks = 60 // ≈7s in all
)

// After the intro the gradient moves a place every shineSlowdown turns of the
// fire's clock, and a shine crosses the logo every shineEvery of them (≈6s).
const (
	shineSlowdown = 5
	shineEvery    = 75
)

// bigHeight is the shortest screen for the big logo: the tab bar, the welcome,
// a line of fire and the two of the status.
const bigHeight = 23

var sparkles = []string{"◆", "◇", "✦", "✧", "❖", "◈", "✧", "✦", "◇"}

// animMsg moves the welcome one step. A step of an earlier run is ignored, so
// that starting again never makes two of them move it.
type animMsg struct{ run int }

func (w *workspace) nextStep() tea.Cmd {
	msg := animMsg{w.run}
	return tea.Tick(animStep, func(time.Time) tea.Msg { return msg })
}

// animate starts the welcome's movement from the beginning, unless motion is
// turned off.
func (w *workspace) animate() tea.Cmd {
	if theme.NoMotion {
		return nil
	}
	w.run++
	w.moving, w.tick = true, 0
	return w.nextStep()
}

// step takes the animation one step on, while the welcome is in sight.
func (w *workspace) step(msg animMsg) tea.Cmd {
	if msg.run != w.run {
		return nil
	}
	if w.selected() != nil || w.tick >= welcomeTicks {
		w.moving = false
		return nil
	}
	w.tick++
	return w.nextStep()
}

// reveal is how many columns of the logo show, or -1 once all of it does.
func (w *workspace) reveal() int {
	if !w.moving || w.tick >= introTicks {
		return -1
	}
	return w.tick * art.LogoWidth() / introTicks
}

// slogan is ouija's, as the site and the README say it.
const slogan = "the agent summoning board"

// pitch says what ouija is for, in a line no wider than width when it can.
func pitch(width int) string {
	const long = "Run your agents side by side, and see which one needs you."
	if len(long)+4 <= width {
		return long
	}
	return "Your agents, all in one window."
}

// planchette follows the mouse over the logo at logo: the planchette glides
// under it at the mouse's column, and a lantern lights the letters around the
// mouse. texts are the welcome's lines from the logo's first row, with indent
// before the logo.
func (w *workspace) planchette(texts []string, indent string, logo Rect) {
	near := Rect{X: logo.X - 4, Y: logo.Y - 1, W: logo.W + 8, H: logo.H + 2}
	if !w.hovered(near) || w.dialog != nil || w.help {
		return
	}
	col, row := w.mouseAt.X-logo.X, w.mouseAt.Y-logo.Y
	shift := w.tick + w.glow/shineSlowdown
	for i, l := range art.Lit(shift, art.Lantern(col, row)) {
		texts[i] = indent + l
	}
	at := min(max(col, 0), logo.W-1)
	texts[logo.H] = indent + "  " + strings.Repeat(" ", at) + paint(theme.Pink).Bold(true).Render("◉")
}

// agentButton starts an agent: its name and where its button is.
type agentButton struct {
	name  string
	place Rect
}

// maxAgentButtons keeps the welcome from filling with every agent there is.
const maxAgentButtons = 4

// welcome returns the lines shown with no project selected, as wide as the
// right side and as tall as the screen, where their button is and where those
// that start an agent are.
func (w *workspace) welcome() ([]string, Rect, []agentButton) {
	a := w.layout()
	center := func(s string) string {
		return strings.Repeat(" ", max((a.status.W-ansi.StringWidth(s))/2, 0)) + s
	}
	shift, reveal := w.tick, w.reveal()

	// The logo, then two lines: the planchette and the letters it passed during
	// the intro, the slogan between sparkles after it.
	var texts []string
	big := a.status.W >= art.LogoWidth()+4 && w.height >= bigHeight
	// The rows move as one block, so that the letters stay aligned.
	indent := strings.Repeat(" ", max((a.status.W-art.LogoWidth()-2)/2, 0))
	if big {
		frame := art.Frame(shift, reveal)
		if reveal < 0 && w.glow > 0 {
			// Once the intro is over, the fire's clock moves the logo on: the
			// gradient flows slowly, and a shine crosses it now and then.
			copy(frame, art.Lit(shift+w.glow/shineSlowdown, art.Shine(w.glow%shineEvery)))
		}
		for _, l := range frame[:len(art.OuijaArt)+1] {
			texts = append(texts, indent+l)
		}
		texts = append(texts, center(strings.TrimSpace(frame[len(frame)-1])))
	} else {
		texts = []string{center("🔮 " + theme.GradientText("ouija", shift)), "", ""}
	}
	if reveal < 0 || !big {
		spark := paint(theme.Rainbow[shift%len(theme.Rainbow)]).Bold(true).Render(sparkles[shift%len(sparkles)])
		tagline := lipgloss.NewStyle().Italic(true).Foreground(theme.Lavender).Render(slogan)
		texts[len(texts)-1] = center(spark + "  " + tagline + "  " + spark)
	}

	label := "     " + w.icons.newProjectLabel() + "     "
	buttonAt := len(texts) + 3
	// The agents found, as many as fit side by side, each in a button.
	var names []string
	room := a.status.W - 4
	for _, name := range w.offered() {
		used := 0
		for _, n := range names {
			used += len(n) + 6
		}
		if len(names) >= maxAgentButtons || used+len(name)+4 > room {
			break
		}
		names = append(names, name)
	}
	height := buttonAt + 4
	if len(names) > 0 {
		height += 4
	}
	// Centered, but higher in a short window, to leave the fire a few lines;
	// never over the tab bar, as long as the window holds the rest under it.
	under := max(min(tabRow+1, w.height-height-2), 0)
	top := max(min((w.height-height)/2, w.height-height-fireLeast-3), under)
	w.logoAt = Rect{}
	if big && reveal < 0 {
		w.logoAt = Rect{X: a.status.X + len(indent) + 2, Y: top, W: art.LogoWidth(), H: len(art.OuijaArt)}
		if w.spelling == nil {
			w.planchette(texts, indent, w.logoAt)
		}
		w.spelled(texts, indent, center)
	}
	button := Rect{X: a.status.X + max((a.status.W-ansi.StringWidth(label))/2, 0), Y: top + buttonAt, W: min(ansi.StringWidth(label), a.status.W), H: 1}

	fill := highlight
	if w.cursor == 0 && !w.typing || w.hovered(button) {
		fill = theme.Purple
	}
	texts = append(texts,
		"",
		center(paint(theme.Silver).Render(pitch(a.status.W))),
		"",
		center(w.pill(label, theme.Bright, fill)),
		"",
	)
	var buttons []agentButton
	if len(names) > 0 {
		texts = append(texts, center(paint(theme.Muted).Render("or summon an agent here")), "")
		// Each is " name " with a space either side; two spaces between them.
		total := 2 * (len(names) - 1)
		for _, name := range names {
			total += len(name) + 4
		}
		x := a.status.X + max((a.status.W-total)/2, 0)
		row := strings.Repeat(" ", max((a.status.W-total)/2, 0))
		for i, name := range names {
			place := Rect{X: x, Y: top + len(texts), W: len(name) + 4, H: 1}
			bg := color.Color(highlight)
			if w.hovered(place) {
				bg = theme.Purple
			}
			row += w.pill("  "+name+"  ", theme.Bright, bg)
			if i < len(names)-1 {
				row += "  "
			}
			buttons = append(buttons, agentButton{name, place})
			x += place.W + 2
		}
		texts = append(texts, row, "",
			center(paint(theme.Muted).Render("starts in "+w.path(w.dir))))
	} else {
		texts = append(texts,
			center(paint(theme.Muted).Render("It opens a terminal: cd into your project")),
			center(paint(theme.Muted).Render("and run claude, opencode, codex…")))
	}
	rows := make([]string, max(w.height, 0))
	if len(rows) > top {
		copy(rows[top:], slices.Clip(texts))
	}
	return rows, button, buttons
}
