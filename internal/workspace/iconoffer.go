// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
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
	// Where one font is all it takes, ouija starting again is what shows it: it
	// offers to, with the agents coming back in their conversations.
	if w.iconKind == iconfont.Symbols && w.restartable {
		w.offerRestart()
		return
	}
	w.tell("Icon font installed", msg.note, "", "Not sure it worked? ouija doctor says what is in place.")
}

// offerRestart asks to start ouija again to draw the icons, as the update does
// to start in its new version.
func (w *workspace) offerRestart() {
	restart := func() tea.Cmd {
		w.restarting = true
		w.close()
		return tea.Quit
	}
	body := []string{"ouija draws the icons when it starts."}
	if n := running(w.terms()); n > 0 {
		body = append(body, fmt.Sprintf("Restarting ends %s and what runs there.", count(n)),
			"Agents come back in their conversations;", "work under way and other programs do not.")
	} else {
		body = append(body, "Squares instead? Set OUIJA_ICONS=plain.")
	}
	w.dialog = &dialog{
		title:    "Icon font installed",
		body:     body,
		warning:  busyWarning(w.terms()),
		action:   "Restart now",
		onAction: true,
		act:      restart,
	}
}
