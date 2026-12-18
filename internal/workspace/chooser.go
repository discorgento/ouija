// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

// chooserRows is how many choices the box shows at once.
const chooserRows = 8

// choice is one line of a chooser, and what choosing it does.
type choice struct {
	group, name string // "project", "tab": the line reads group › name
	do          func()
	// hay is the text the filter looks in, in lower case, when it is not the
	// line; plain says that the line is only name.
	hay   string
	plain bool
	// run, when set, is what choosing it does in place of do, and it may start
	// the command of what it opens: a box with a field to blink its cursor.
	run func() tea.Cmd
}

func (c choice) label() string {
	if c.plain {
		return c.name
	}
	return c.group + " › " + c.name
}

// picker is the list of a chooser: the choices that match, the one marked, and
// how many lines it shows.
type picker struct {
	shown []choice
	at    int
	first int // the first one in sight
	rows  int
	none  string // what the list says when nothing matches
	hint  string // the line under the list, or the usual one
}

// move marks another choice, wrapping around, keeping it in sight.
func (p *picker) move(by int) {
	if len(p.shown) > 0 {
		p.at = step(p.at, by, len(p.shown))
		p.scroll()
	}
}

// scroll keeps the one marked in sight.
func (p *picker) scroll() {
	p.first = min(max(p.first, p.at-p.rows+1), p.at)
}

// isKey reports whether msg is the key named, whatever the lock keys say.
func isKey(msg tea.KeyPressMsg, name string) bool {
	msg.Mod &^= lockMods
	return msg.Keystroke() == name
}

// choose opens a box with a field that filters all, and the ones that match
// under it: ↑ ↓ move, enter does the one marked. none is what to say with no
// choice at all.
func (w *workspace) choose(title, action, none string, all []choice) tea.Cmd {
	input := textinput.New()
	input.CharLimit = maxTitle
	input.Prompt = w.icons.find + " "
	input.Placeholder = "type to filter"
	styles := input.Styles()
	styles.Focused.Prompt = paint(theme.Lavender)
	styles.Focused.Text = paint(theme.Bright)
	styles.Focused.Placeholder = paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)

	// The box is as tall as the list needs, and keeps its size while filtering.
	pick := &picker{rows: max(min(len(all), chooserRows), 1), none: none}
	d := &dialog{title: title, input: &input, action: action, onAction: true, safe: true, pick: pick}
	d.body = make([]string, pick.rows+1) // the list and the line of hints
	d.onEdit = func() {
		pick.shown, pick.at, pick.first = pick.shown[:0], 0, 0
		query := strings.ToLower(strings.TrimSpace(input.Value()))
		for _, c := range all {
			hay := c.hay
			if hay == "" {
				hay = strings.ToLower(c.label())
			}
			if strings.Contains(hay, query) {
				if c.plain {
					c.name = around(c.name, query)
				}
				pick.shown = append(pick.shown, c)
			}
		}
	}
	d.onMove = pick.move
	d.act = func() tea.Cmd {
		if pick.at < len(pick.shown) {
			if c := pick.shown[pick.at]; c.run != nil {
				return c.run()
			}
			pick.shown[pick.at].do()
		}
		return nil
	}
	d.onEdit()
	w.dialog = d
	w.fitField()
	return input.Focus()
}

// askSwitch opens the box that goes to a tab by name, across the projects.
func (w *workspace) askSwitch() tea.Cmd {
	var all []choice
	for pi, p := range w.projects {
		for ti, t := range p.tabs {
			all = append(all, choice{
				group: termsafe.Clean(w.name(p)), name: w.tabName(t),
				do: func() {
					w.cursor, p.active, w.typing = pi+1, ti, true
				},
			})
		}
	}
	return w.choose("Go to", "Go", "Nothing by that name.", all)
}

// askReopen opens the box that brings back one of the closed tabs, the last
// closed first.
func (w *workspace) askReopen() tea.Cmd {
	if len(w.closed) == 0 {
		w.note = "No closed tab to bring back."
		return nil
	}
	var all []choice
	for i := len(w.closed) - 1; i >= 0; i-- {
		c := w.closed[i]
		name := c.tab.Name
		if name == "" && len(c.tab.Folders) > 0 {
			name = filepath.Base(c.tab.Folders[0])
		}
		all = append(all, choice{
			group: termsafe.Clean(w.name(c.project)), name: termsafe.Clean(name),
			do: func() { w.reopenAt(i) },
		})
	}
	return w.choose("Bring back", "Bring back", "Nothing by that name.", all)
}
