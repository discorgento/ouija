// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

// ask runs do, asking first while any of the terminals it ends runs.
func (w *workspace) ask(ends []*terminal, title, action string, notes []string, do func()) {
	n := running(ends)
	if n == 0 {
		do()
		return
	}
	w.dialog = &dialog{
		title:  title,
		body:   append([]string{fmt.Sprintf("Ends %s and what runs there.", count(n))}, notes...),
		action: action,
		act:    func() tea.Cmd { do(); return nil },
	}
}

// pagesGo says, if any of tabs has a page of liber, that it goes with them.
func pagesGo(tabs []*tab) []string {
	n := 0
	for _, t := range tabs {
		if t.note != "" {
			n++
		}
	}
	switch n {
	case 0:
		return nil
	case 1:
		return []string{"Its liber page goes with it."}
	}
	return []string{fmt.Sprintf("Its %d liber pages go with it.", n)}
}

func count(n int) string {
	if n == 1 {
		return "1 terminal"
	}
	return fmt.Sprintf("%d terminals", n)
}

// refusePinned stops the closing of what is pinned, and offers to let it go.
func (w *workspace) refusePinned(title string, unpin func()) {
	w.dialog = &dialog{
		title:  title,
		body:   []string{"Pinned things do not close by accident.", "Unpin it first to close it."},
		action: "Unpin",
		act:    func() tea.Cmd { unpin(); return nil },
		safe:   true,
	}
}

func (w *workspace) askCloseTerm(p *project, ti, i int) {
	if tab := p.tabs[ti]; tab.pinned && len(tab.terms) == 1 {
		w.askCloseTab(p, ti)
		return
	}
	t := p.tabs[ti].terms[i]
	var notes []string
	if tab := p.tabs[ti]; len(tab.terms) == 1 && tab.note != "" { // the tab goes with it
		notes = []string{"Its liber page goes with it: T brings it back until you quit."}
	}
	w.ask([]*terminal{t}, "Close this terminal ("+w.termName(t)+")?", "Close", notes,
		func() { w.closeTerm(p, ti, i) })
}

func (w *workspace) askCloseTab(p *project, i int) {
	if t := p.tabs[i]; t.pinned {
		w.refusePinned(fmt.Sprintf("Tab %d (%s) is pinned", i+1, w.tabName(t)), func() { w.pinTab(p, t) })
		return
	}
	var notes []string
	if p.tabs[i].note != "" {
		notes = []string{"Its liber page goes with it: T brings it back until you quit."}
	}
	w.ask(p.tabs[i].terms, fmt.Sprintf("Close tab %d (%s)?", i+1, w.tabName(p.tabs[i])), "Close tab", notes,
		func() { w.closeTab(p, i) })
}

func (w *workspace) askDelete(p *project) {
	if p.pinned {
		w.refusePinned("Project "+w.name(p)+" is pinned", func() { w.pinProject(p) })
		return
	}
	title, notes := "Remove project "+w.name(p)+" from ouija?", append([]string{"Your files are not touched."}, pagesGo(p.tabs)...)
	if pages := pagesGo(p.tabs); pages != nil && running(p.terms()) == 0 {
		// Nothing ends, but a removed project is not kept to bring back: its
		// pages would go unannounced.
		w.dialog = &dialog{title: title, body: pages, action: "Remove project",
			act: func() tea.Cmd { w.deleteProject(p); return nil }}
		return
	}
	w.ask(p.terms(), title, "Remove project", notes, func() { w.deleteProject(p) })
}

// askQuit quits, asking first while any terminal runs, or always if told to.
func (w *workspace) askQuit(always bool) tea.Cmd {
	quit := func() tea.Cmd { w.close(); return tea.Quit }
	n := running(w.terms())
	if n == 0 && !always {
		return quit()
	}
	body := "Nothing is running."
	if n > 0 {
		body = fmt.Sprintf("Ends %s and what runs there.", count(n))
	}
	w.dialog = &dialog{
		title:  "Quit ouija?",
		body:   []string{body},
		action: "Quit",
		act:    quit,
	}
	return nil
}

// askRenameTab opens the box that renames p's tab i.
func (w *workspace) askRenameTab(p *project, i int) tea.Cmd {
	t := p.tabs[i]
	return w.askName("Rename tab", w.paneName(t.current())+others(t), &t.title)
}

// askRenamePane opens the box that renames terminal j of p's tab i.
func (w *workspace) askRenamePane(p *project, i, j int) tea.Cmd {
	term := p.tabs[i].terms[j]
	return w.askName("Rename terminal", w.termName(term), &term.name)
}

// askRenameProject opens the box that renames p.
func (w *workspace) askRenameProject(p *project) tea.Cmd {
	return w.askName("Rename project", w.folderName(p), &p.title)
}

// newField is a field of a box, as short as a name, with placeholder shown while
// it is empty.
func newField(placeholder string) textinput.Model {
	input := textinput.New()
	input.CharLimit = maxTitle
	if ansi.StringWidth(placeholder) > 0 { // textinput panics on one with no width
		input.Placeholder = placeholder
	}
	styles := input.Styles()
	styles.Focused.Prompt = paint(theme.Lavender)
	styles.Focused.Text = paint(theme.Bright)
	styles.Focused.Placeholder = paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)
	return input
}

// askName opens a box with a field for title; automatic is the name shown while
// there is none. It returns the command that makes the cursor blink.
func (w *workspace) askName(heading, automatic string, title *string) tea.Cmd {
	input := newField(automatic)
	w.dialog = &dialog{
		title:    heading,
		input:    &input,
		body:     []string{"Leave empty for the automatic name."},
		action:   "Save",
		onAction: true,
		act:      func() tea.Cmd { *title = cleanTitle(input.Value()); return nil },
	}
	w.fitField()
	input.SetValue(*title)
	input.CursorEnd()
	return input.Focus()
}

// cleanTitle is a given name fit to be shown: one line, safe, not too long.
func cleanTitle(s string) string {
	r := []rune(strings.Join(strings.Fields(termsafe.Clean(s)), " "))
	// Cleaned again: the cut may leave a joiner with nothing to join.
	return strings.TrimSpace(termsafe.Clean(string(r[:min(len(r), maxTitle)])))
}

// maxNote bounds a tab's page of liber, in bytes.
const maxNote = 64 << 10

// cleanNote is a note as it may be kept and shown: with no character a terminal
// acts on but new lines and tabs, and no longer than maxNote.
func cleanNote(s string) string {
	s = termsafe.Clean(s)
	if len(s) > maxNote {
		cut := maxNote
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		s = s[:cut]
	}
	// Cleaned again: the cut may leave a joiner with nothing to join.
	return termsafe.Clean(s)
}

// editing reports whether a box with a field is open.
func (w *workspace) editing() bool { return w.dialog != nil && w.dialog.input != nil }

// edit hands a message to the field of the box.
func (w *workspace) edit(msg tea.Msg) (cmd tea.Cmd) {
	*w.dialog.input, cmd = w.dialog.input.Update(msg)
	return cmd
}

// fitField gives the field of the box the room the box has for it.
func (w *workspace) fitField() {
	box, _, _ := w.dialogLayout()
	input := w.dialog.input
	// The margins, the border, the prompt and the cursor take their columns.
	input.SetWidth(max(box.W-7-ansi.StringWidth(input.Prompt), 1))
	input.SetCursor(input.Position()) // what is in sight depends on the width
}

// answer closes the dialog, doing what it asked about if yes.
func (w *workspace) answer(yes bool) tea.Cmd {
	d := w.dialog
	w.dialog = nil
	if yes {
		return d.act()
	}
	return nil
}
