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
	// the intro, a tagline between sparkles after it.
	var texts []string
	big := a.status.W >= art.LogoWidth()+4 && w.height >= 20
	if big {
		frame := art.Frame(shift, reveal)
		// The rows move as one block, so that the letters stay aligned.
		indent := strings.Repeat(" ", max((a.status.W-art.LogoWidth()-2)/2, 0))
		for _, l := range frame[:len(art.OuijaArt)+1] {
			texts = append(texts, indent+l)
		}
		texts = append(texts, center(strings.TrimSpace(frame[len(frame)-1])))
	} else {
		texts = []string{center("🔮 " + theme.GradientText("ouija", shift)), "", ""}
	}
	if reveal < 0 || !big {
		spark := paint(theme.Rainbow[shift%len(theme.Rainbow)]).Bold(true).Render(sparkles[shift%len(sparkles)])
		tagline := lipgloss.NewStyle().Italic(true).Foreground(theme.Lavender).Render("the board is listening")
		texts[len(texts)-1] = center(spark + "  " + tagline + "  " + spark)
	}

	label := "     " + newProjectLabel + "     "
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
		height += 2
	}
	top := max((w.height-height)/2, 0)
	button := Rect{
		X: a.status.X + max((a.status.W-ansi.StringWidth(label))/2, 0),
		Y: top + buttonAt,
		W: min(ansi.StringWidth(label), a.status.W),
		H: 1,
	}
	fill := highlight
	if w.cursor == 0 && !w.typing || w.hovered(button) {
		fill = theme.Purple
	}
	texts = append(texts,
		"",
		center(paint(theme.Silver).Render("Your agents, all in one window.")),
		"",
		center(w.pill(label, theme.Bright, fill)),
		"",
	)
	var buttons []agentButton
	if len(names) > 0 {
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
