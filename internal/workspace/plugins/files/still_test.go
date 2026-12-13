// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// pointed is a room with the mouse somewhere.
type pointed struct {
	room
	at *ui.Rect
}

func (p pointed) Look() ui.Look { return ui.Look{Mouse: *p.at} }

// The mouse moving over nothing that lights up draws nothing anew, and over a
// button it does.
func TestStillMouseReusesTheDrawing(t *testing.T) {
	c, _ := editingFile(t, "one\n")
	at := ui.Rect{X: 60, Y: 10, W: 1, H: 1}
	c.host = pointed{c.host.(room), &at}
	first := c.Draw()
	c.LetGo()
	at.X++
	if again := c.Draw(); &again[0] != &first[0] {
		t.Fatal("drawn anew for nothing")
	}
	b := c.areas().actions[0]
	at.X, at.Y = b.at.X, b.at.Y
	c.LetGo()
	if again := c.Draw(); &again[0] == &first[0] {
		t.Fatal("the button under the mouse did not light")
	}
	c.LetGo()
	c.Say("told")
	if !strings.Contains(strings.Join(c.Draw(), "\n"), "told") {
		t.Fatal("what was said is not shown")
	}
}
