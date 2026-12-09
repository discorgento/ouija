// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestAlertSaysItsPieceInTheMiddleAndIsReadAwayOnce(t *testing.T) {
	var a Alert
	rows := make([]string, 20)
	for i := range rows {
		rows[i] = Line("row", 60, nil)
	}
	if got := a.Over(rows, 60, 2, 18); strings.Join(got, "") != strings.Join(rows, "") {
		t.Fatal("drew a box that was not opened")
	}
	if a.Eat() {
		t.Fatal("ate a key with nothing open")
	}
	a.Show("Docker did not do that", "first line\nsecond line is long "+strings.Repeat("word ", 30)+"\x1b[31mred\a")
	if !a.Shown() {
		t.Fatal("not shown")
	}
	got := a.Over(rows, 60, 2, 18)
	screen := ansi.Strip(strings.Join(got, "\n"))
	for _, want := range []string{"Docker did not do that", "first line", "second line", "Press any key"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("no %q in\n%s", want, screen)
		}
	}
	if strings.ContainsAny(strings.Join(got, ""), "\a") || strings.Contains(strings.Join(got, ""), "\x1b[31m") {
		t.Fatalf("a control character reached the screen: %q", got)
	}
	// Every row keeps its width, and the rows outside the region are the card's.
	for i, l := range got {
		if ansi.StringWidth(l) != 60 {
			t.Fatalf("row %d is %d wide", i, ansi.StringWidth(l))
		}
	}
	if got[0] != rows[0] || got[1] != rows[1] || got[18] != rows[18] || got[19] != rows[19] {
		t.Fatal("drew outside the region")
	}
	// The box is in the middle of the region, not at its edge.
	first := -1
	for i, l := range got {
		if strings.Contains(ansi.Strip(l), "Docker did not do that") {
			first = i
		}
	}
	if first <= 2 || first >= 10 {
		t.Fatalf("the box starts at row %d", first)
	}
	if !a.Eat() || a.Shown() || a.Eat() {
		t.Fatal("it is read away once")
	}
	// Too little room: the rows are left alone.
	a.Show("x", "y")
	if out := a.Over(rows, 60, 2, 5); strings.Join(out, "") != strings.Join(rows, "") {
		t.Fatal("drew a box that does not fit")
	}
}
