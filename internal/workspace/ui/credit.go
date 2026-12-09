// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import "github.com/discorgento/ouija/internal/theme"

// The credit: where ouija comes from, as a small line a screen can carry in a
// corner.
const (
	CreditURL  = "https://discorgento.com/"
	CreditName = "discorgento"
)

// What stands between the heart and the name. Two spaces follow the heart: many
// fonts draw it wider than its cell, over the one after it, and one space would
// leave it touching the "by".
const (
	creditGap = "  "
	creditBy  = "by "
)

// CreditWidth is the cells the credit takes: the heart, two spaces, "by " and the
// name.
func CreditWidth() int { return 1 + len(creditGap) + len(creditBy) + len(CreditName) }

// Credit draws "♥ by discorgento": an orange heart, and the name, which is the
// link, faint like a signature, and bright and underlined while hot, as when the
// mouse is over it. heart is the icon of the terminal (Icons.Heart), one cell wide, since
// the ♥ of some fonts is wider than its cell and runs over the next. The screen puts
// it where it has room and opens CreditURL on a click, as the system does for a link.
func Credit(heart string, hot bool) string {
	if heart == "" {
		heart = "♥"
	}
	name := Paint(theme.Gray).Faint(true)
	if hot {
		name = Paint(theme.Bright).Bold(true).Underline(true)
	}
	return Paint(theme.Orange).Render(heart) + creditGap + Paint(theme.Gray).Faint(true).Render(creditBy) + name.Render(CreditName)
}
