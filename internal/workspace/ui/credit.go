// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/discorgento/ouija/internal/theme"
)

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

// creditCursor ends the name, like the cursor of a prompt.
const creditCursor = "_"

// CreditWidth is the cells the credit takes: the heart, two spaces, "by ", the
// name and its underscore.
func CreditWidth() int {
	return 1 + len(creditGap) + len(creditBy) + len(CreditName) + len(creditCursor)
}

// The effect of the mouse over the name: it stays written, and strange symbols
// pass through its letters from the first to the last, each taking the place of
// the letter it is over, as in disco&@ento. A step moves them one letter on.
const (
	settleStep = 55 * time.Millisecond
	// ScrambleDur is how long the symbols take to go through the name.
	ScrambleDur = settleStep * time.Duration(len(CreditName)+symbolsWide)
	// ScrambleFrame is how long a symbol stays before it changes.
	ScrambleFrame = 27 * time.Millisecond

	symbolsWide = 3 // how many letters the symbols cover at once
)

// scrambleChars are what the symbols are: one cell each.
const scrambleChars = "!$@%#^&*?<>/\\|~=+"

// name draws the name of the credit, hover after the mouse came onto it; a
// negative hover, or one past the effect, is the name at rest. The symbols take
// the cells of the letters they cover, so that nothing around the name moves; seed
// makes the symbols of each time its own; ink is the style of the letters and the
// symbols.
func name(hover time.Duration, seed uint32, ink lipgloss.Style) string {
	letters, symbol := ink, ink
	if hover < 0 || hover >= ScrambleDur {
		return letters.Render(CreditName)
	}
	at := int(hover/settleStep) - symbolsWide + 1 // the first letter they cover
	from, to := max(at, 0), min(at+symbolsWide, len(CreditName))
	if from >= to {
		return letters.Render(CreditName)
	}
	frame := uint32(hover / ScrambleFrame)
	var out strings.Builder
	out.WriteString(letters.Render(CreditName[:from]))
	for cell := from; cell < to; cell++ {
		h := (seed + frame*2246822519 + uint32(cell+1)*2654435761) * 2246822519
		h ^= h>>15 ^ seed>>7
		h *= 2654435761
		out.WriteString(symbol.Render(string(scrambleChars[h>>16%uint32(len(scrambleChars))])))
	}
	out.WriteString(letters.Render(CreditName[to:]))
	return out.String()
}

// Credit draws "♥ by discorgento_": an orange heart, and the name in bold white
// with an orange underscore, which is the link. The underscore blinks, as the cursor
// of a prompt: cursor says whether it is lit. Once the blinking is over, calm draws
// all of it in the gray of the "by", still, and the effect of the mouse over the name
// plays in that gray too. hover is how long the mouse has been over the name, or
// negative when it is not, which plays the effect of name, and seed makes each time
// its own. heart is the icon of the terminal (Icons.Heart), one cell wide, since the
// ♥ of some fonts is wider than its cell and runs over the next. The screen puts it
// where it has room and opens CreditURL on a click, as the system does for a link.
func Credit(heart string, cursor, calm bool, hover time.Duration, seed uint32) string {
	if heart == "" {
		heart = "♥"
	}
	gray := Paint(theme.Gray).Faint(true)
	if calm {
		return gray.Render(heart) + creditGap + gray.Render(creditBy) + name(hover, seed, gray) + gray.Render(creditCursor)
	}
	end := " " // the underscore blinks: off, it leaves its cell blank
	if cursor {
		end = Paint(theme.Orange).Bold(true).Render(creditCursor)
	}
	return Paint(theme.Orange).Render(heart) + creditGap + gray.Render(creditBy) + name(hover, seed, Paint(theme.Bright).Bold(true)) + end
}
