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
	label string
	do    func()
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
	input.Placeholder = "type to filter"
	styles := input.Styles()
	styles.Focused.Prompt = paint(theme.Lavender)
	styles.Focused.Text = paint(theme.Bright)
	styles.Focused.Placeholder = paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)

	d := &dialog{title: title, input: &input, action: action, onAction: true, safe: true}
	var shown []choice
	at := 0
	draw := func() {
		first := max(min(at-chooserRows+1, len(shown)-chooserRows), 0)
		d.body = d.body[:0]
		for i := first; i < min(first+chooserRows, len(shown)); i++ {
			mark := "  "
			if i == at {
				mark = "› "
			}
			d.body = append(d.body, mark+shown[i].label)
		}
		if len(shown) == 0 {
			d.body = append(d.body, none)
		}
		for len(d.body) < chooserRows { // the box keeps its size while typing
			d.body = append(d.body, "")
		}
	}
	d.onEdit = func() {
		shown, at = shown[:0], 0
		query := strings.ToLower(strings.TrimSpace(input.Value()))
		for _, c := range all {
			if strings.Contains(strings.ToLower(c.label), query) {
				shown = append(shown, c)
			}
		}
		draw()
	}
	d.onMove = func(by int) {
		if len(shown) > 0 {
			at = step(at, by, len(shown))
			draw()
		}
	}
	d.act = func() tea.Cmd {
		if at < len(shown) {
			shown[at].do()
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
				label: termsafe.Clean(w.name(p)) + " › " + w.tabName(t),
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
			label: termsafe.Clean(w.name(c.project)) + " › " + termsafe.Clean(name),
			do:    func() { w.reopenAt(i) },
		})
	}
	return w.choose("Bring back", "Bring back", "Nothing by that name.", all)
}
