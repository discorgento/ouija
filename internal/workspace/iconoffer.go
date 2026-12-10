// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	tea "charm.land/bubbletea/v2"
)

// iconsDoneMsg is the end of the icon font's installation: what to tell.
type iconsDoneMsg struct{ note string }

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
		title:  "Sharper icons?",
		body:   append(body, "Later: ouija install --with-font"),
		action: "Install the font",
		safe:   true,
		act:    w.installIconFont,
	}
}

// installIconFont downloads the font while the workspace goes on, and then says
// how it went.
func (w *workspace) installIconFont() tea.Cmd {
	install := w.installIcons
	w.note = "Installing the icon font…"
	return func() tea.Msg {
		note, err := install()
		if err != nil {
			note = "The icon font was not installed (" + cleanLine(err.Error()) + "). Later: ouija install --with-font"
		}
		return iconsDoneMsg{note}
	}
}
