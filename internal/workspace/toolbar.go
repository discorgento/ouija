// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"image/color"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/liber"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The toolbar is the last line, beside the logo: what ouija has beyond the
// terminals. Each plugin shows nothing until it is clicked. The plugins are listed
// in plugins/all; nothing here knows them by name.

// footRows are the rows of the toolbar and the rule over it, which in the
// sidebar are those of the logo.
const footRows = 2

// logoRow is the row of the sidebar with the logo and the button that hides it.
// With the sidebar hidden, the button that shows it is there.
func (w *workspace) logoRow() int { return max(w.height-1, 0) }

// footButton is the one that hides or shows the sidebar, which lights up under
// the mouse.
func (w *workspace) footButton(sign string, over bool) string {
	fg, fill := color.Color(theme.Lavender), highlight
	if over {
		fg, fill = theme.Bright, theme.Purple
	}
	return w.pill(" "+sign+" ", fg, fill)
}

// toolbarRows are those the toolbar takes under the keys: none with no project,
// as it has nothing to work on.
func (w *workspace) toolbarRows() int {
	if w.selected() == nil {
		return 0
	}
	return footRows
}

// projectDir is the folder the plugins work on.
func (w *workspace) projectDir() string {
	if p := w.selected(); p != nil {
		return p.dir()
	}
	return w.dir
}

func (w *workspace) project() plugins.Project {
	p := plugins.Project{Dir: w.projectDir()}
	if w.gitOn {
		p.Branch = w.branch(p.Dir)
	}
	return p
}

// pluginButton is a button of the toolbar, at its column of the screen.
type pluginButton struct {
	at     Rect
	label  string
	plugin plugins.Plugin
}

// pluginButtons are those at hand for the selected project.
func (w *workspace) pluginButtons() (all []pluginButton) {
	if w.selected() == nil {
		return nil
	}
	project := w.project()
	status := w.layout().status
	x := status.X + 1
	if w.collapsed {
		x += w.expanderWidth() // it is where the logo was
	}
	icons := w.look().Icons
	for _, t := range w.active() {
		if !t.Available(project) {
			continue
		}
		info := t.Info()
		label := " " + info.Icon(icons) + " " + info.Name + " "
		if b, ok := t.(plugins.Badger); ok {
			if badge := b.Badge(project); badge != "" {
				label += badge + " "
			}
		}
		n := ansi.StringWidth(label)
		if x+n <= status.X+status.W {
			all = append(all, pluginButton{Rect{X: x, Y: w.logoRow(), W: n, H: 1}, label, t})
			x += n
		}
	}
	return all
}

// toolbar draws the plugins.
func (w *workspace) toolbar() string {
	var s strings.Builder
	if w.collapsed {
		s.WriteString(w.expander())
	}
	for _, b := range w.pluginButtons() {
		if w.cardOpen() && w.openedBy == b.plugin {
			s.WriteString(w.pill(b.label, theme.Bright, highlight))
			continue
		}
		s.WriteString(w.bare(b.label, w.hovered(b.at)))
	}
	return " " + s.String()
}

// pluginAt is the button at the cell x, y.
func (w *workspace) pluginAt(x, y int) (pluginButton, bool) {
	for _, b := range w.pluginButtons() {
		if b.at.Has(x, y) {
			return b, true
		}
	}
	return pluginButton{}, false
}

// openPlugin opens the card of a plugin over the selected project.
func (w *workspace) openPlugin(t plugins.Plugin) tea.Cmd {
	w.closeCard()
	card, cmd := t.Open(host{w})
	w.openCard, w.openedBy = card, t
	return cmd
}

// closeCard takes the open card away, if there is one.
func (w *workspace) closeCard() {
	card := w.openCard
	w.openCard, w.openedBy = nil, nil
	if c, ok := card.(plugins.Closer); ok {
		c.Closed()
	}
}

// clickPlugin opens the card of a button in place of the one open, or closes it if
// it is its own.
func (w *workspace) clickPlugin(b pluginButton) tea.Cmd {
	if w.cardOpen() && w.openedBy == b.plugin {
		w.closeCard()
		return nil
	}
	return w.openPlugin(b.plugin)
}

// pluginFor is the tool whose key matches.
func (w *workspace) pluginFor(match func(plugins.Info) bool) plugins.Plugin {
	for _, t := range w.active() {
		if match(t.Info()) {
			return t
		}
	}
	return nil
}

// liberOn reports whether liber is on, to mark the tabs that have a page of it.
func (w *workspace) liberOn() bool {
	return w.pluginFor(func(i plugins.Info) bool { return i.Name == liber.Name }) != nil
}

// deliver hands an answer to whoever asked for it, if it is still there.
func (w *workspace) deliver(msg plugins.Msg) tea.Cmd {
	if w.openCard != nil && msg.To == w.openCard {
		return w.openCard.Update(msg.Body)
	}
	for _, t := range w.plugins {
		if b, ok := t.(plugins.Badger); ok && msg.To == b {
			return b.Update(msg.Body)
		}
	}
	return nil
}

// afterPlugins starts what the plugins have to do once a message has been taken.
func (w *workspace) afterPlugins() tea.Cmd {
	var cmds []tea.Cmd
	if s, ok := w.openCard.(plugins.Settler); ok {
		cmds = append(cmds, s.Settle())
	}
	if w.selected() != nil {
		for _, t := range w.active() { // one that is off has nothing to refresh
			if b, ok := t.(plugins.Badger); ok {
				cmds = append(cmds, b.Refresh(w.project()))
			}
		}
	}
	return tea.Batch(cmds...)
}

// pluginCard is where the card of a plugin goes: the very place of the terminals,
// down over the line of keys, as the card has its own. A narrow window gives it
// the whole width, and a short one the whole screen.
func (w *workspace) pluginCard() Rect {
	width, height := max(w.width, 0), max(w.height, 0)
	a := w.layout()
	if height < 20 {
		return Rect{X: 0, Y: 0, W: width, H: height}
	}
	r := Rect{X: a.panes.X, Y: a.panes.Y, W: a.panes.W, H: a.status.Y + 1 - a.panes.Y}
	if r.W < ui.Split {
		r.X, r.W = 0, width
	}
	return r
}

// cardOpen reports whether the card of a plugin is over the terminals.
func (w *workspace) cardOpen() bool { return w.openCard != nil }

// overlayCard draws the open card over the screen.
func (w *workspace) overlayCard(rows []string) {
	if w.openCard != nil {
		at := w.pluginCard()
		if p, ok := w.openCard.(plugins.Placer); ok {
			at = p.Place(at)
		}
		ui.PasteCard(rows, at, w.openCard.Draw(), w.width)
	}
}

// creditRect is where the credit is on the screen, or empty when there is no
// toolbar or no room for it beside the buttons.
func (w *workspace) creditRect() Rect {
	if w.selected() == nil || w.height < 4 {
		return Rect{}
	}
	status := w.layout().status
	n := ui.CreditWidth()
	x := status.X + status.W - n - 1
	end := status.X + 1
	if w.collapsed {
		end += w.expanderWidth()
	}
	for _, b := range w.pluginButtons() {
		end = b.at.X + b.at.W
	}
	if x < end+2 {
		return Rect{}
	}
	return Rect{X: x, Y: w.logoRow(), W: n, H: 1}
}

// footer is the toolbar with the credit at its right end.
func (w *workspace) footer() string {
	bar := w.toolbar()
	r, status := w.creditRect(), w.layout().status
	if r.W == 0 {
		return bar
	}
	pad := r.X - status.X - ansi.StringWidth(bar)
	if pad < 0 {
		return bar
	}
	return bar + strings.Repeat(" ", pad) + ui.Credit(w.look().Icons.Heart, blinkOn(time.Now(), w.blinkSince), blinkSettled(time.Now(), w.blinkSince), w.creditHover(), w.creditSeed)
}

// openCredit opens the link in the browser, as the system does for it.
func (w *workspace) openCredit() tea.Cmd {
	open := w.openOutside
	return func() tea.Msg {
		_ = open(ui.CreditURL)
		return nil
	}
}

// blinkEvery is how long the underscore of the credit stays lit, and then dark.
const blinkEvery = 530 * time.Millisecond

// blinkTimes is how many times the underscore goes dark before it settles.
const blinkTimes = 3

// blinkFor is how long the blinking lasts: lit and dark, once per blink.
const blinkFor = 2 * blinkTimes * blinkEvery

// The first time the credit is on the screen it plays: the name is put together by
// the symbols of the effect of the mouse (ui.ScrambleDur), then the underscore blinks
// for blinkFor and the credit settles. since is when that began; a zero time is that
// the credit has not been on the screen yet.

// blinkSettled says whether all of it is over at now, and the credit stays still, in
// the gray of its "by". Without motion it always is.
func blinkSettled(now, since time.Time) bool {
	return theme.NoMotion || (!since.IsZero() && now.Sub(since) >= ui.ScrambleDur+blinkFor)
}

// blinkOn says whether the blinking underscore is lit at now. It is lit while the
// name is put together, goes dark blinkTimes times and then stays lit.
func blinkOn(now, since time.Time) bool {
	if blinkSettled(now, since) || since.IsZero() {
		return true
	}
	e := now.Sub(since) - ui.ScrambleDur
	return e < 0 || e/blinkEvery%2 == 0
}

// creditIntro starts the credit's first play when it is first on the screen: the
// name is put together, which asks for the frames of that effect, and then the
// underscore blinks. Without motion it plays nothing.
func (w *workspace) creditIntro() tea.Cmd {
	if !w.blinkSince.IsZero() || theme.NoMotion || w.creditRect().W == 0 {
		return nil
	}
	w.blinkSince = time.Now()
	w.creditAt = w.blinkSince
	w.creditSeed = uint32(w.blinkSince.UnixNano())
	return scrambleTick()
}

// blinkTick is the clock of the underscore of the credit. It runs always, with or
// without the focus, since nothing else draws the screen again by itself, and stops
// once the blinking is over.
func blinkTick(since time.Time) tea.Cmd {
	if blinkSettled(time.Now(), since) {
		return nil
	}
	return tea.Tick(blinkEvery, func(time.Time) tea.Msg { return blinkMsg{} })
}

// scrambleMsg is a frame of the effect of the mouse over the credit.
type scrambleMsg struct{}

// creditHover is how long ago the mouse came onto the credit or left it, for the
// effect on its name, which plays when it comes onto it; negative once it is over,
// and always without motion.
func (w *workspace) creditHover() time.Duration {
	if theme.NoMotion {
		return -1
	}
	if d := time.Since(w.creditAt); d < ui.ScrambleDur {
		return d
	}
	return -1
}

// creditMouse notes the mouse coming onto the credit or leaving it, and starts
// the frames of the effect when it comes onto it. Leaving plays nothing.
func (w *workspace) creditMouse(m tea.Mouse) tea.Cmd {
	on := w.tabMenu == nil && w.dialog == nil && w.creditRect().Has(m.X, m.Y)
	if on == w.creditOn {
		return nil
	}
	w.creditOn = on
	if !on || theme.NoMotion {
		return nil
	}
	w.creditAt = time.Now()
	w.creditSeed = uint32(w.creditAt.UnixNano())
	return scrambleTick()
}

func scrambleTick() tea.Cmd {
	return tea.Tick(ui.ScrambleFrame, func(time.Time) tea.Msg { return scrambleMsg{} })
}

// scrambleStep goes on with the effect while it lasts: the screen is drawn again
// after each message, and the name changes with the time.
func (w *workspace) scrambleStep() tea.Cmd {
	if time.Since(w.creditAt) < ui.ScrambleDur {
		return scrambleTick()
	}
	return nil
}
