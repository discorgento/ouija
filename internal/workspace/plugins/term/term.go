// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package term is a terminal inside the card of a plugin: a shell, an editor, a
// program that follows logs. Every key but ctrl+q is the program's.
package term

import (
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// tooSoon is how fast a program has to end for what it said to be kept in sight:
// it is likely why it did not work.
const tooSoon = 2 * time.Second

// Action is what the user asked of the card around the program.
type Action int

const (
	Stay  Action = iota
	Back         // to what the card showed before
	ToTab        // the program is to go on in a tab: see Keep
	Close        // the card, with the program left running
)

// Term is a program running in a card.
type Term struct {
	Title   string
	Started time.Time

	host    plugins.Host
	program plugins.Program
	dir     string
	w, h    int // the size it was last given
	zones   []zone
}

type zone struct {
	at ui.Rect
	do Action
}

// optional parts of a program
type (
	cursored interface {
		Cursor() (x, y int, visible bool)
	}
	wheeled interface{ Wheel(uv.MouseWheelEvent) }
	moused  interface{ SendMouse(uv.MouseEvent) }
)

// Start runs argv in dir, in the room of the card.
func Start(host plugins.Host, argv []string, dir, title string) *Term {
	t := &Term{Title: title, Started: time.Now(), host: host, dir: dir}
	at := t.screen()
	t.w, t.h = at.W, at.H
	t.program = host.Start(argv, dir, at.W, at.H)
	return t
}

// screen is where the program is drawn.
func (t *Term) screen() ui.Rect {
	card := t.host.Area()
	return ui.Rect{X: card.X + 2, Y: card.Y + 3, W: max(card.W-4, 1), H: max(card.H-6, 1)}
}

// Fit gives the program the room there is now.
func (t *Term) Fit() {
	if at := t.screen(); at.W != t.w || at.H != t.h {
		t.w, t.h = at.W, at.H
		t.program.Resize(at.W, at.H)
	}
}

// Exited reports whether the program has ended.
func (t *Term) Exited() bool { return t.program.Exited() }

// Gone reports whether there is nothing left to see of it.
func (t *Term) Gone() bool { return t.Exited() && time.Since(t.Started) >= tooSoon }

// Stop ends the program.
func (t *Term) Stop() { t.program.Close() }

// Keep moves it to a tab, where it goes on as it was, and closes the card.
func (t *Term) Keep() { t.host.Keep(t.program, t.dir, t.Title) }

// Key gives the program a key.
func (t *Term) Key(msg tea.KeyPressMsg) Action {
	back := msg.Mod&^ui.LockMods == tea.ModCtrl && msg.Code == 'q'
	if back || t.Exited() && (msg.Code == tea.KeyEnter || msg.Code == tea.KeyEscape) {
		return Back
	}
	t.program.SendKey(msg)
	return Stay
}

// Paste pastes into the program.
func (t *Term) Paste(s string) { t.program.Paste(s) }

// Mouse takes the buttons of the card, and gives the program the rest.
func (t *Term) Mouse(msg tea.MouseMsg) Action {
	m, at := msg.Mouse(), t.screen()
	if _, click := msg.(tea.MouseClickMsg); click && m.Button == tea.MouseLeft {
		if !t.host.Area().Has(m.X, m.Y) {
			return Close
		}
		for _, z := range t.zones {
			if z.at.Has(m.X, m.Y) {
				return z.do
			}
		}
	}
	if !at.Has(m.X, m.Y) {
		return Stay
	}
	event := uv.Mouse{X: m.X - at.X, Y: m.Y - at.Y, Button: m.Button, Mod: m.Mod}
	if _, wheel := msg.(tea.MouseWheelMsg); wheel {
		if p, ok := t.program.(wheeled); ok {
			p.Wheel(uv.MouseWheelEvent(event))
		}
		return Stay
	}
	if p, ok := t.program.(moused); ok {
		switch msg.(type) {
		case tea.MouseClickMsg:
			p.SendMouse(uv.MouseClickEvent(event))
		case tea.MouseReleaseMsg:
			p.SendMouse(uv.MouseReleaseEvent(event))
		case tea.MouseMotionMsg:
			p.SendMouse(uv.MouseMotionEvent(event))
		}
	}
	return Stay
}

// Hand reports whether the cell at x, y is a button of the card.
func (t *Term) Hand(x, y int) bool {
	return slices.ContainsFunc(t.zones, func(z zone) bool { return z.at.Has(x, y) })
}

// Cursor is that of the program, on the screen.
func (t *Term) Cursor() (x, y int, ok bool) {
	p, has := t.program.(cursored)
	if !has || t.Exited() {
		return 0, 0, false
	}
	at := t.screen()
	x, y, visible := p.Cursor()
	if !visible || x < 0 || y < 0 || x >= at.W || y >= at.H {
		return 0, 0, false
	}
	return at.X + x, at.Y + y, true
}

// Draw is the card with the program in it: heading names the plugin, and ends
// says what ends the program.
func (t *Term) Draw(heading, ends string) []string {
	t.zones = t.zones[:0]
	card := t.host.Area()
	if card.W < 24 || card.H < 10 {
		return nil
	}
	t.Fit()
	inner, y := card.W-2, card.Y+1
	look := t.host.Look()

	cross := ui.Rect{X: card.X + 1 + inner - ui.CloseWidth, Y: y, W: ui.CloseWidth, H: 1}
	t.zones = append(t.zones, zone{cross, Close})
	buttons, width := "", 0
	const list, tab = " ‹ list ", " ↗ to tab "
	if n := ansi.StringWidth(list) + ansi.StringWidth(tab) + 2; inner-ui.CloseWidth-n >= 14 {
		x := cross.X - n
		for _, b := range []struct {
			label string
			do    Action
		}{{list, Back}, {tab, ToTab}} {
			at := ui.Rect{X: x, Y: y, W: ansi.StringWidth(b.label), H: 1}
			t.zones = append(t.zones, zone{at, b.do})
			fg, fill := theme.Lavender, ui.Selected
			if b.do == ToTab {
				fg, fill = theme.Bright, theme.Purple
			}
			if look.Hovered(at) {
				fg, fill = theme.Bright, theme.Pink
			}
			buttons += look.Pill(b.label, fg, fill) + " "
			x += at.W + 1
		}
		width = n
	}
	title := " " + ui.Paint(theme.Lavender).Bold(true).Render(heading) + "   " + ui.Paint(theme.Bright).Bold(true).Render(t.Title)
	rule := ui.Paint(ui.Border).Render(strings.Repeat("─", inner))
	lines := []string{ui.Line(title, inner-ui.CloseWidth-width, nil) + buttons + look.Cross(cross, nil), rule}

	at := t.screen()
	for _, l := range strings.Split(ui.Fit(t.program.Render(), at.W, at.H), "\n") {
		lines = append(lines, " "+l+" ")
	}

	said, keys := "", [][2]string{{"ctrl+q", "list"}}
	if ends != "" {
		keys = append([][2]string{{ends, "ends it"}}, keys...)
	}
	if t.Exited() {
		said, keys = "It ended.", [][2]string{{"enter", "back to the list"}}
	}
	lines = append(lines, rule, ui.Line(ui.Foot(said, keys, inner), inner, nil))
	return ui.Frame(lines, card.W, 1, card.H-4)
}
