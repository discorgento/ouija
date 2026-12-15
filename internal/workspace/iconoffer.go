// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/iconfont"
)

// iconsDoneMsg is the end of the icon font's installation: what to tell.
type iconsDoneMsg struct {
	note string
	err  error
}

// offerIcons asks, once, whether to install the icon font, for whoever has an
// ouija without it: the installer asks too, but an ouija that was installed
// before it did, or whose question was answered no, never would. It asks only
// where the terminal does not draw the icons already, and never again after the
// first time, whichever the answer: ouija font install does it later.
func (w *workspace) offerIcons() {
	if w.iconsAsked || w.installIcons == nil || w.dialog != nil {
		return
	}
	w.iconsAsked = true
	body := wrapDialog("ouija's buttons are icons from a Nerd Font.",
		"Without one, they show as plain symbols.",
		"", strings.Join(w.iconKind.Describe(), " "), "")
	w.dialog = &dialog{
		title:    "Sharper icons?",
		body:     append(body, "Later: ouija font install"),
		action:   "Install the font",
		onAction: true, // yes is the answer that is wanted: Enter gives it
		safe:     true,
		act:      w.installIconFont,
	}
}

// installIconFont downloads the font while the workspace goes on. A box says it
// is under way, since the status line is easy to miss, and the end says how it
// went in the same place.
func (w *workspace) installIconFont() tea.Cmd {
	install := w.installIcons
	w.note = "Installing the icon font…"
	w.tell("Installing the icon font…", "This takes a few seconds: it downloads a small font.", "You can close this: it goes on.")
	return func() tea.Msg {
		note, err := install()
		return iconsDoneMsg{note: note, err: err}
	}
}

// tell opens a box that only tells something, with the lines wrapped to fit it.
func (w *workspace) tell(title string, lines ...string) {
	w.dialog = &dialog{title: title, body: wrapDialog(lines...), action: "OK", notice: true, onAction: true, act: func() tea.Cmd { return nil }}
}

// iconsDone shows how the installation of the font ended.
func (w *workspace) iconsDone(msg iconsDoneMsg) {
	// Over what the user is doing now (another box) it would be in the way: the
	// status line says it then.
	box := w.dialog == nil || w.dialog.notice
	if msg.err != nil {
		w.note = "The icon font was not installed. Later: ouija font install"
		if box {
			w.tell("Icon font not installed", cleanLine(msg.err.Error()), "", "ouija works without it. To try again later:", "ouija font install")
		}
		return
	}
	w.note = msg.note
	if !box {
		return
	}
	// The terminals that need the font (the ones that bring their own icons are
	// never offered it) read the fonts of the machine only when they start, and
	// all their windows do (Terminator, GNOME Terminal): ouija starting again in
	// one would still draw squares, so the box says to close the terminal.
	if w.iconKind == iconfont.Symbols {
		w.tell("Icon font installed", msg.note, "",
			"Close this terminal completely, every window, and open it again:",
			"it reads the fonts only when it starts. The icons come by themselves then.")
		return
	}
	w.tell("Icon font installed", msg.note, "", "Not sure it worked? ouija doctor says what is in place.")
}

// wrapDialog are the lines as a dialog shows them, none cut at its border.
func wrapDialog(lines ...string) (body []string) {
	for _, l := range lines {
		body = append(body, strings.Split(ansi.Wrap(l, dialogWidth-8, ""), "\n")...)
	}
	return body
}
