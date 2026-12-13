// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func bigCard(tb testing.TB) *Card {
	tb.Helper()
	dir := tb.TempDir()
	path := filepath.Join(dir, "big.go")
	if err := os.WriteFile(path, []byte(strings.Repeat("\tvalue := compute(a, b)\n", 30000)), 0o600); err != nil {
		tb.Fatal(err)
	}
	card, _ := New().Open(room{dir})
	c := card.(*Card)
	c.listFolder(dir)
	for i, r := range c.items {
		if r.path == path {
			c.markRow(i, 1)
		}
	}
	c.Draw()
	return c
}

// What each letter typed in a big file costs, the screen drawn.
func BenchmarkTypingInABigFile(b *testing.B) {
	c := bigCard(b)
	c.startEdit()
	b.ReportAllocs()
	for b.Loop() {
		c.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
		c.Settle()
		c.Draw()
	}
}

// What each move of the mouse costs while selecting in a big file.
func BenchmarkSelectingInABigFile(b *testing.B) {
	c := bigCard(b)
	a := c.areas()
	c.Update(tea.MouseClickMsg{X: a.code.X + 8, Y: a.code.Y, Button: tea.MouseLeft})
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		c.Update(tea.MouseMotionMsg{X: a.code.X + 10 + i%5, Y: a.code.Y + 3, Button: tea.MouseLeft})
		c.Draw()
	}
}
