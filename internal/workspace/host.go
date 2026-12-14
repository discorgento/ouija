// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// host is the workspace as the card of a plugin sees it.
type host struct{ w *workspace }

var _ plugins.Host = host{}

func (h host) Area() Rect               { return h.w.pluginCard() }
func (h host) Height() int              { return h.w.height }
func (h host) Look() ui.Look            { return h.w.look() }
func (h host) Dir() string              { return h.w.projectDir() }
func (h host) Home() string             { return h.w.home }
func (h host) Short(path string) string { return h.w.path(path) }
func (h host) CanSend() bool            { return h.w.agentNear() }
func (h host) Close()                   { h.w.closeCard() }

func (h host) Tab() plugins.Tab {
	p := h.w.selected()
	if p == nil {
		return nil
	}
	return tabPage{h.w, p.current()}
}

// tabPage is a tab as a card sees it.
type tabPage struct {
	w *workspace
	t *tab
}

func (p tabPage) Name() string     { return p.w.tabName(p.t) }
func (p tabPage) Note() string     { return p.t.note }
func (p tabPage) SetNote(s string) { p.t.note = cleanNote(s) }

func (h host) Terminal(lines int) (dir string, output []string) {
	w := h.w
	if w.selected() == nil {
		return w.dir, nil
	}
	t := w.focused()
	if p, ok := t.pane.(historyPane); ok {
		output, _, _ = p.History()
	}
	if p, ok := t.pane.(screenPane); ok && output == nil {
		output = p.Screen() // a program with the whole screen keeps no history
	}
	return t.dir, slices.Clone(output[max(len(output)-lines, 0):])
}

func (h host) Send(path string, folder bool, line int) string {
	return h.w.typeWhere(path, folder, line)
}

func (h host) SendText(text string) string { return h.w.typeText(text) }

func (h host) TextTarget() string {
	switch _, t := h.w.textTarget(); {
	case t == nil:
		return ""
	case isAgent(t):
		return "agent"
	}
	return "terminal"
}

func (h host) Edit(path string, line int, root string) tea.Cmd {
	return h.w.askEditor(path, line, root)
}

func (h host) OpenOutside(path string) string { return h.w.openWithSystem(path) }

// Copy leaves out a last line break, which would run the text in a shell. The
// card may be over the status line, so it is told what that says.
func (h host) Copy(text string) tea.Cmd {
	w := h.w
	cmd := w.copy(strings.TrimRight(termsafe.Clean(text), " \n"))
	if cmd != nil {
		w.copiedOn = w.openCard
		w.say(w.icons.done + " " + w.note)
	}
	return cmd
}

func (h host) Start(argv []string, dir string, width, height int) plugins.Program {
	return h.w.start(argv, dir, width, height, h.w.changed)
}

func (h host) Keep(p plugins.Program, dir, title string) {
	pane, ok := p.(paneView)
	if !ok {
		return
	}
	h.w.closeCard()
	h.w.addPaneTab(pane, dir, title)
}

// look is how things are drawn here, for ouija and for the plugins.
func (w *workspace) look() ui.Look {
	i := w.icons
	return ui.Look{
		Icons: ui.Icons{Nerd: i == nerdIcons, Close: i.close, Back: i.back, Find: i.find, Branch: i.branch,
			Files: i.files, Dir: i.dir, Doc: i.doc,
			Changes: i.changes, Checked: i.checked, Partial: i.partial, Unchecked: i.unchecked, Heart: i.heart, Liber: i.liber},
		Round: w.rounded,
		Mouse: w.mouseAt,
	}
}

// say shows on the open card what came of something it asked for.
func (w *workspace) say(said string) {
	if c, ok := w.openCard.(plugins.Sayer); ok {
		c.Say(said)
	}
}

// openWithSystem hands a file or folder to the system's app, never one it would
// run, and returns what came of it.
func (w *workspace) openWithSystem(path string) string {
	if wouldRun(path, runtime.GOOS) {
		return "It could run: not opened. Try its folder."
	}
	if err := w.openOutside(path); err != nil {
		return "No app to open it with."
	}
	return "Opened outside ouija."
}

// typeWhere types a path, with a line of it, into the agent of the tab, closing
// the card first. Nothing is submitted: that Enter is the user's. It returns why
// it could not.
func (w *workspace) typeWhere(path string, dir bool, line int) string {
	t := w.agentHere()
	if t == nil {
		return "No agent in this tab: start claude, codex or another."
	}
	name := path
	if rel, err := filepath.Rel(t.dir, path); err == nil && filepath.IsLocal(rel) {
		name = rel
	}
	// A name is a file's to choose: one with a new line would submit by itself.
	if termsafe.Clean(name) != name || strings.ContainsAny(name, "\r\n\t") {
		return "Its name cannot be typed safely."
	}
	switch {
	case dir:
		name = filepath.Clean(name) + string(filepath.Separator)
	case line > 0:
		name += ":" + strconv.Itoa(line)
	}
	name += " "
	w.closeCard()
	w.typing = true
	t.write(name)
	t.pane.Paste(name)
	return ""
}

// typeText types text, as one line, into the terminal textTarget finds, closing
// the card first. A line break in a paste would submit what came before it, for a
// program that has not asked for bracketed pastes, so the lines are joined.
// Nothing is submitted: that Enter is the user's. It returns why it could not.
func (w *workspace) typeText(text string) string {
	line := strings.Join(strings.Fields(termsafe.Clean(text)), " ")
	if line == "" {
		return "Nothing to send."
	}
	i, t := w.textTarget()
	if t == nil {
		return "No agent or shell at its prompt in this tab."
	}
	w.closeCard()
	w.selected().current().focus = i
	w.typing = true
	t.write(line)
	t.pane.Paste(line)
	return ""
}

// textTarget is the terminal text goes to, and its place in the tab: the one in
// focus, if it is an agent or a shell at its prompt, where what is typed waits to
// be read and run; else an agent beside it. It is nil with none. It moves nothing:
// the menu asks it at each draw.
func (w *workspace) textTarget() (int, *terminal) {
	p := w.selected()
	if p == nil {
		return 0, nil
	}
	tab := p.current()
	if t := tab.current(); isAgent(t) || atPrompt(t) {
		return tab.focus, t
	}
	for i, t := range tab.terms {
		if isAgent(t) {
			return i, t
		}
	}
	return 0, nil
}

// atPrompt reports whether t is a shell with nothing running in it. A program
// would take what is typed as its keys, so it is told only where ouija can tell
// what runs in a terminal: by the foreground command on Linux and macOS, and by
// the processes under the shell on Windows.
func atPrompt(t *terminal) bool {
	known := runtime.GOOS == "linux" || runtime.GOOS == "darwin" || runtime.GOOS == "windows"
	return known && !t.pane.Exited() && t.command == ""
}

// agentNear reports whether the tab has an agent to send things to.
func (w *workspace) agentNear() bool {
	p := w.selected()
	return p != nil && slices.ContainsFunc(p.current().terms, isAgent)
}

// agentHere is the agent in focus, or else one beside it in the tab, which takes
// the focus; nil with none.
func (w *workspace) agentHere() *terminal {
	p := w.selected()
	if p == nil {
		return nil
	}
	tab := p.current()
	if t := tab.current(); isAgent(t) {
		return t
	}
	for i, t := range tab.terms {
		if isAgent(t) {
			tab.focus = i
			return t
		}
	}
	return nil
}
