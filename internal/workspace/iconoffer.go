// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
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
// first time, whichever the answer: ouija install --with-font does it later.
func (w *workspace) offerIcons() {
	if w.iconsAsked || w.installIcons == nil || w.dialog != nil {
		return
	}
	w.iconsAsked = true
	body := append([]string{
		"ouija's buttons are icons from a Nerd Font.",
		"Without one, they show as plain symbols.",
		"",
	}, w.iconKind.Describe()...)
	w.dialog = &dialog{
		title:    "Sharper icons?",
		body:     append(body, "Later: ouija install --with-font"),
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
	var body []string
	for _, l := range lines {
		body = append(body, strings.Split(ansi.Wrap(l, dialogWidth-8, ""), "\n")...)
	}
	w.dialog = &dialog{title: title, body: body, action: "OK", notice: true, onAction: true, act: func() tea.Cmd { return nil }}
}

// iconsDone shows how the installation of the font ended.
func (w *workspace) iconsDone(msg iconsDoneMsg) {
	// Over what the user is doing now (another box) it would be in the way: the
	// status line says it then.
	box := w.dialog == nil || w.dialog.notice
	if msg.err != nil {
		w.note = "The icon font was not installed. Later: ouija install --with-font"
		if box {
			w.tell("Icon font not installed", cleanLine(msg.err.Error()), "", "ouija works without it. To try again later:", "ouija install --with-font")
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
			"it reads the fonts only when it starts. Until then ouija keeps the plain symbols.")
		return
	}
	w.tell("Icon font installed", msg.note, "", "Not sure it worked? ouija doctor says what is in place.")
}

// askIconsSeen asks, where ouija only guesses that the terminal can draw the icons
// (a Nerd Font on the machine), whether the user sees them. A guess that is wrong is
// a box where an icon should be, so until the answer is yes the plain symbols stay:
// the box is shown with the icons drawn in it, for the user to see what they get.
// The answer holds for this terminal with these fonts; another asks again.
func (w *workspace) askIconsSeen() {
	if os.Getenv("OUIJA_ICONS") != "" || roundTerminal() || w.dialog != nil {
		return
	}
	fp := iconsFingerprint()
	if fp == "" || fp == w.iconsSeen || fp == w.iconsDenied {
		return
	}
	sample := nerdIcons.add + "   " + nerdIcons.find + "   " + nerdIcons.split + "   " + nerdIcons.files + "   " + nerdIcons.changes
	w.dialog = &dialog{
		title: "Do you see icons?",
		body: []string{
			"These should be small drawings:",
			"",
			"      " + sample,
			"",
			"If you see boxes or question marks instead, answer no:",
			"ouija keeps the plain symbols, which every terminal shows.",
		},
		action:   "Yes, icons",
		onAction: false, // the safe answer is the one Enter gives
		safe:     true,
		act: func() tea.Cmd {
			w.iconsSeen = fp
			w.icons = nerdIcons
			w.rounded = roundEndsFor(true) // the ends were square while it was a guess
			w.save()
			return nil
		},
		onNo: func() {
			w.iconsDenied = fp
			w.save()
		},
	}
}
