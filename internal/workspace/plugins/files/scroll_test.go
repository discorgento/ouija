// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The bar of a long file takes it to the end when dragged there.
func TestScrollbarDragsTheFile(t *testing.T) {
	c, _ := editingFile(t, strings.Repeat("line\n", 200))
	c.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	c.Draw()
	a := c.areas()
	x := a.code.X + a.code.W
	if !c.Hand(x, a.code.Y) {
		t.Fatal("the bar shows no hand")
	}
	c.Update(tea.MouseClickMsg{X: x, Y: a.code.Y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x, Y: a.code.Y + a.code.H, Button: tea.MouseLeft})
	c.Update(tea.MouseReleaseMsg{X: x, Y: a.code.Y + a.code.H, Button: tea.MouseLeft})
	if want := len(c.wrapped) - a.code.H; c.at != want {
		t.Fatalf("at row %d, want %d", c.at, want)
	}
}
