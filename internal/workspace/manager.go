// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The manager is the first button of the toolbar. It opens a box, over the
// terminals, that lists the other plugins and turns each on or off. A plugin
// that is off has no button and no keys, and does nothing in the background. What
// is chosen is kept between runs.

// active are the plugins that are on: the manager, which is never off, and those
// the user did not turn off.
func (w *workspace) active() []plugins.Plugin {
	if len(w.pluginsOff) == 0 {
		return w.plugins
	}
	var on []plugins.Plugin
	for _, t := range w.plugins {
		if w.isOn(t) {
			on = append(on, t)
		}
	}
	return on
}

func (w *workspace) isOn(t plugins.Plugin) bool {
	if _, own := t.(*pluginManager); own {
		return true
	}
	return !w.pluginsOff[t.Info().Name]
}

// offNames are the plugins turned off, in order, for the saved state.
func (w *workspace) offNames() []string {
	var names []string
	for name, off := range w.pluginsOff {
		if off {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// setOn turns a plugin on or off and keeps the choice.
func (w *workspace) setOn(t plugins.Plugin, on bool) {
	if _, own := t.(*pluginManager); own {
		return
	}
	if w.pluginsOff == nil {
		w.pluginsOff = map[string]bool{}
	}
	if on {
		delete(w.pluginsOff, t.Info().Name)
	} else {
		w.pluginsOff[t.Info().Name] = true
	}
	w.save()
}

// pluginManager is the plugin that manages the plugins.
type pluginManager struct{ w *workspace }

func (*pluginManager) Info() plugins.Info {
	return plugins.Info{
		Name: "plugins",
		Icon: func(i ui.Icons) string {
			if i.Nerd {
				return "" // a gear
			}
			return "≡"
		},
		Letter: "w",
		Chord:  "alt+shift+w",
		Hint:   "Turn plugins on or off",
		Help:   "turn plugins on or off",
	}
}

// Available is always so: with every other plugin off, it is how to bring one back.
func (*pluginManager) Available(plugins.Project) bool { return true }

func (m *pluginManager) Open(plugins.Host) (plugins.Card, tea.Cmd) {
	return &managerCard{w: m.w}, nil
}

const (
	managerWidth = 78
	managerIntro = "Turn off the ones you do not use. A plugin that is off has no button and no keys, and runs nothing."
)

// managerCard is the box with the list.
type managerCard struct {
	w     *workspace
	sel   int
	top   int
	said  string
	zones []managerZone
}

// managerZone is a place of the box that takes a click.
type managerZone struct {
	at ui.Rect
	do func()
}

// others are the plugins the box lists.
func (c *managerCard) others() []plugins.Plugin {
	var rest []plugins.Plugin
	for _, t := range c.w.plugins {
		if _, own := t.(*pluginManager); !own {
			rest = append(rest, t)
		}
	}
	return rest
}

// Place is where the box goes: in the middle of the area, as high as its list.
func (c *managerCard) Place(area ui.Rect) ui.Rect {
	width := min(managerWidth, area.W)
	height := min(c.height(true), area.H)
	if height < c.height(false) { // too low for the descriptions: one line each
		height = min(c.height(false), area.H)
	}
	return ui.Rect{X: area.X + (area.W-width)/2, Y: area.Y + max((area.H-height)/2, 0), W: width, H: height}
}

// height is what the box takes, with a line more for each description if full.
func (c *managerCard) height(full bool) int {
	n := len(c.others())
	if full {
		// frame 2, title and rule 2, intro 3 and a blank, rows of two lines, a blank, rule and keys 2
		return 2 + 2 + 4 + 2*n + 2
	}
	return 2 + 2 + n + 2
}

// Draw is the box, frame included.
func (c *managerCard) Draw() []string {
	c.zones = c.zones[:0]
	area := c.w.pluginCard()
	at := c.Place(area)
	if at.W < 30 || at.H < 8 {
		return nil
	}
	look := c.w.look()
	inner := at.W - 2
	full := at.H >= c.height(true)
	rest := c.others()
	edge := ui.Paint(ui.Border)

	var lines []string
	closeAt := ui.Rect{X: at.X + at.W - 1 - ui.CloseWidth, Y: at.Y + 1, W: ui.CloseWidth, H: 1}
	c.zones = append(c.zones, managerZone{closeAt, func() { c.w.closeCard() }})
	title := " " + ui.Paint(theme.Lavender).Bold(true).Render(c.w.pluginManagerIcon()) + " " +
		ui.Paint(theme.Bright).Bold(true).Render("Plugins")
	lines = append(lines, ui.Line(title, inner-ui.CloseWidth, nil)+look.Cross(closeAt, nil))
	lines = append(lines, edge.Render(strings.Repeat("─", inner)))
	joints := []int{1}
	if full {
		for _, part := range strings.Split(ansi.Wrap(managerIntro, inner-4, ""), "\n") {
			lines = append(lines, "  "+ui.Paint(theme.Gray).Render(part))
		}
		lines = append(lines, "")
	}

	per := 1
	if full {
		per = 2
	}
	room := at.H - len(lines) - 4 // the rule, the keys and the frame
	visible := max(room/per, 1)
	c.sel = max(min(c.sel, len(rest)-1), 0)
	c.top = max(min(c.top, c.sel), c.sel-visible+1)
	c.top = max(min(c.top, len(rest)-visible), 0)
	project := c.w.project()
	for i := c.top; i < len(rest) && i < c.top+visible; i++ {
		t := rest[i]
		y := at.Y + 1 + len(lines)
		row := ui.Rect{X: at.X + 1, Y: y, W: inner, H: per}
		i, t := i, t
		c.zones = append(c.zones, managerZone{row, func() { c.sel = i; c.toggle(t) }})
		lines = append(lines, c.row(t, i == c.sel, look.Hovered(row), inner, full, project)...)
	}
	for len(lines) < at.H-4 { // the list is as high as the box: the keys stay at the foot
		lines = append(lines, "")
	}
	joints = append(joints, len(lines))
	lines = append(lines, edge.Render(strings.Repeat("─", inner)))
	on := 0
	for _, t := range rest {
		if c.w.isOn(t) {
			on++
		}
	}
	count := ui.Paint(theme.Muted).Render(strconv.Itoa(on) + " of " + strconv.Itoa(len(rest)) + " on")
	keys := ui.Foot(c.said, [][2]string{{"↑↓", "choose"}, {"space", "turn on or off"}, {"a", "all"}, {"esc", "close"}},
		max(inner-ansi.StringWidth(count)-3, 10))
	lines = append(lines, ui.Line(keys, inner-ansi.StringWidth(count)-1, nil)+count+" ")
	return ui.Frame(lines, at.W, joints...)
}

// row is a plugin of the list: its switch and name, and what it does. The one
// marked has a bar at its side and a bright name, and the one under the mouse a
// bright name: no fill, which only crowds a box this small.
func (c *managerCard) row(t plugins.Plugin, marked, hovered bool, width int, full bool, p plugins.Project) []string {
	look := c.w.look()
	info := t.Info()
	on := c.w.isOn(t)
	box, state, name := look.Icons.Unchecked, ui.Paint(theme.Muted).Render("off"), theme.Gray
	boxColor := theme.Muted
	if on {
		box, state, name, boxColor = look.Icons.Checked, ui.Paint(ui.Green).Bold(true).Render("on"), theme.Bright, ui.Green
	}
	// One that is on and cannot show says so where the eye is, in one line too.
	missing := !t.Available(p)
	if on && missing {
		state, boxColor = ui.Paint(theme.Amber).Bold(true).Render("unavailable"), theme.Amber
	}
	if hovered && !on {
		name = theme.Silver
	}
	mark := " "
	if marked {
		mark = ui.Paint(theme.Pink).Render("▌")
	}
	head := mark + " " + ui.Paint(boxColor).Render(box) + "  " +
		ui.Paint(name).Bold(on || marked).Underline(hovered).Render(info.Icon(look.Icons)+" "+info.Name)
	right := ui.Paint(theme.Muted).Render(chordLabel(c.w.goos, info.Chord)) + "  " + state + " "
	gap := max(width-ansi.StringWidth(head)-ansi.StringWidth(right), 1)
	first := ui.Line(head+strings.Repeat(" ", gap)+right, width, nil)
	if !full {
		return []string{first}
	}
	note := info.Help
	if missing { // the reason first: a narrow box cuts the end
		note = "no button here: it needs " + cmp.Or(info.Needs, "something this project lacks") + " · " + note
	}
	second := ui.Line("      "+ui.Paint(theme.Gray).Render(capital(note)), width, nil)
	return []string{first, second}
}

// chordLabel is "alt+shift+d" as "Alt+Shift+D", or as "Option+Shift+D" on a Mac.
func chordLabel(goos, chord string) string {
	chord = chordText(goos, chord)
	parts := strings.Split(chord, "+")
	for i, p := range parts {
		parts[i] = capital(p)
	}
	return strings.Join(parts, "+")
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// pluginManagerIcon is the symbol on the button of the manager.
func (w *workspace) pluginManagerIcon() string {
	return w.plugins[0].Info().Icon(w.look().Icons)
}

// toggle turns the plugin on or off, and says so.
func (c *managerCard) toggle(t plugins.Plugin) {
	on := !c.w.isOn(t)
	c.w.setOn(t, on)
	if on {
		c.said = t.Info().Name + " is on."
	} else {
		c.said = t.Info().Name + " is off."
	}
}

// Update takes the keys and the mouse.
func (c *managerCard) Update(msg tea.Msg) tea.Cmd {
	rest := c.others()
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		msg.Mod &^= ui.LockMods
		c.said = ""
		switch msg.String() {
		case "esc", "q", "ctrl+q", "ctrl+c", "alt+shift+w":
			c.w.closeCard()
		case "up", "k":
			c.sel = max(c.sel-1, 0)
		case "down", "j":
			c.sel = min(c.sel+1, len(rest)-1)
		case "home", "g":
			c.sel = 0
		case "end", "G":
			c.sel = len(rest) - 1
		case "space", "enter", "x":
			if c.sel < len(rest) {
				c.toggle(rest[c.sel])
			}
		case "a": // all on, or all off when all are on
			on := slices.ContainsFunc(rest, func(t plugins.Plugin) bool { return !c.w.isOn(t) })
			for _, t := range rest {
				c.w.setOn(t, on)
			}
			c.said = "All are on."
			if !on {
				c.said = "All are off."
			}
		}
	case tea.MouseClickMsg:
		m := msg.Mouse()
		if m.Button != tea.MouseLeft {
			return nil
		}
		if !c.Place(c.w.pluginCard()).Has(m.X, m.Y) {
			c.w.closeCard() // a click away from the box closes it
			return nil
		}
		for i := len(c.zones) - 1; i >= 0; i-- {
			if z := c.zones[i]; z.at.Has(m.X, m.Y) {
				c.said = ""
				z.do()
				break
			}
		}
	case tea.MouseWheelMsg:
		switch msg.Mouse().Button {
		case tea.MouseWheelUp:
			c.sel = max(c.sel-1, 0)
		case tea.MouseWheelDown:
			c.sel = min(c.sel+1, len(rest)-1)
		}
	}
	return nil
}

// Hand reports whether the cell at x, y is clicked on.
func (c *managerCard) Hand(x, y int) bool {
	return slices.ContainsFunc(c.zones, func(z managerZone) bool { return z.at.Has(x, y) })
}
