// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package liber

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// width is that of the box, where the window has room for it.
const width = 44

// maxNote is as many characters as a page takes; the workspace keeps it to
// 64 KiB.
const maxNote = 64 << 10

const (
	placeholder = "Notes for this tab, only for you. Kept across runs and in Limbo; gone once the tab is closed for good."
	footer      = "esc close · kept with the tab"
	noTab       = "No tab here."
)

// card is the page of the tab in sight, in a box at the right of the terminals.
type card struct {
	host  plugins.Host
	tab   plugins.Tab // the one the page is of; nil with none
	input textarea.Model
}

func newCard(host plugins.Host) *card {
	input := textarea.New()
	input.ShowLineNumbers, input.Prompt = false, ""
	input.CharLimit, input.Placeholder = maxNote, placeholder
	styles := input.Styles()
	plain := lipgloss.NewStyle()
	styles.Focused.CursorLine, styles.Focused.Base = plain, plain
	styles.Focused.Text = ui.Paint(theme.Bright)
	styles.Focused.Placeholder = ui.Paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)
	c := &card{host: host, input: input}
	c.show(host.Tab())
	c.fit()
	return c
}

// show puts the page of tab in the box.
func (c *card) show(tab plugins.Tab) {
	c.tab = tab
	if tab != nil {
		c.input.SetValue(tab.Note())
	} else {
		c.input.SetValue("")
	}
}

// Place is the box: at the right of the area, as high as it.
func (c *card) Place(area ui.Rect) ui.Rect {
	w := min(width, area.W)
	return ui.Rect{X: area.X + area.W - w, Y: area.Y, W: w, H: area.H}
}

// fit sizes the field to the box: its frame, the title and the footer are not
// the field's.
func (c *card) fit() {
	r := c.Place(c.host.Area())
	c.input.SetWidth(max(r.W-4, 1))
	c.input.SetHeight(max(r.H-4, 1))
}

func (c *card) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.fit()
		return nil
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			c.host.Close()
			return nil
		}
	case tea.PasteMsg:
	default: // the blink of its cursor
		var cmd tea.Cmd
		c.input, cmd = c.input.Update(msg)
		return cmd
	}
	if c.tab == nil {
		return nil
	}
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	if v := c.input.Value(); v != c.tab.Note() {
		c.tab.SetNote(v)
	}
	return cmd
}

// Settle follows the tab in sight: the user may go to another with the box
// open. Each change is already on the page it was made on.
func (c *card) Settle() tea.Cmd {
	if tab := c.host.Tab(); tab != c.tab {
		c.show(tab)
	}
	return nil
}

// Closed keeps the page once more, as it is.
func (c *card) Closed() {
	if c.tab != nil && c.input.Value() != c.tab.Note() {
		c.tab.SetNote(c.input.Value())
	}
}

func (c *card) Draw() []string {
	r := c.Place(c.host.Area())
	if r.W < 4 || r.H < 4 {
		return nil
	}
	title := Name
	if c.tab != nil {
		title += " · " + c.tab.Name()
	}
	rows := []string{" " + ui.Paint(theme.Lavender).Bold(true).Render(title)}
	body := make([]string, r.H-4)
	if c.tab == nil {
		body[0] = " " + ui.Paint(theme.Muted).Render(noTab)
	} else {
		for i, line := range strings.Split(c.input.View(), "\n") {
			if i < len(body) {
				body[i] = " " + line
			}
		}
	}
	rows = append(rows, body...)
	rows = append(rows, " "+ui.Paint(theme.Muted).Render(footer))
	return ui.Frame(rows, r.W) // the title, the field, the footer and the frame: r.H rows
}

// Hand is never so: the page takes no click.
func (c *card) Hand(int, int) bool { return false }
