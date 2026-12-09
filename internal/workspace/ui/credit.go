// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// The credit: where ouija comes from, as a line a screen can carry in a corner.
const (
	CreditURL  = "https://discorgento.com/"
	CreditText = "made with ♥ by discorgento"
)

// CreditWidth is the cells the credit takes.
func CreditWidth() int { return ansi.StringWidth(CreditText) }

// Credit draws "made with ♥ by discorgento": an orange heart, and the name, which
// is the link, bright and underlined while hot, as when the mouse is over it. It
// is a line of CreditWidth cells that the screen puts where it has room and opens
// CreditURL on a click, as the system does for a link.
func Credit(hot bool) string {
	name := Paint(theme.Silver)
	if hot {
		name = Paint(theme.Bright).Bold(true).Underline(true)
	}
	return Paint(theme.Gray).Render("made with ") + Paint(theme.Orange).Render("♥") +
		Paint(theme.Gray).Render(" by ") + name.Render("discorgento")
}
