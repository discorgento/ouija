// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

func TestCreditIsAHeartAndAName(t *testing.T) {
	for _, heart := range []string{"♥", "\uf004", ""} {
		s := Credit(heart, true, false, -1, 1)
		if got := ansi.StringWidth(s); got != CreditWidth() {
			t.Fatalf("heart %q: %d wide, want %d", heart, got, CreditWidth())
		}
	}
	if got := ansi.Strip(Credit("♥", true, false, -1, 1)); got != "♥  by discorgento_" {
		t.Fatalf("%q", got)
	}
	// The name is not underlined, with the mouse over it or not.
	if got := Credit("♥", true, false, -1, 1); strings.Contains(got, "\x1b[4") || strings.Contains(got, ";4;") || strings.Contains(got, ";4m") {
		t.Fatalf("underlined: %q", got)
	}
	if CreditURL != "https://discorgento.com/" {
		t.Fatalf("link = %q", CreditURL)
	}
}

// The underscore blinks: dark, it leaves a blank cell, and the credit keeps its
// width so that nothing around it moves.
func TestCreditUnderscoreBlinks(t *testing.T) {
	on, off := Credit("♥", true, false, -1, 1), Credit("♥", false, false, -1, 1)
	if on == off {
		t.Fatal("it does not blink")
	}
	if ansi.StringWidth(off) != CreditWidth() || ansi.Strip(off) != "♥  by discorgento " {
		t.Fatalf("dark: %q, %d wide", ansi.Strip(off), ansi.StringWidth(off))
	}
}

// With the mouse over the name it stays written, and two symbols pass through its
// letters from the first to the last, each in the cell of the letter it covers.
func TestCreditSymbolsPassThroughTheName(t *testing.T) {
	rest := ansi.Strip(Credit("♥", true, false, -1, 1))
	prefix := len("♥  by ")
	moved := map[int]bool{}
	for at := time.Duration(0); at < ScrambleDur; at += ScrambleFrame / 3 {
		s := Credit("♥", true, false, at, 1)
		if got := ansi.StringWidth(s); got != CreditWidth() {
			t.Fatalf("at %v: %d wide, want %d", at, got, CreditWidth())
		}
		got := ansi.Strip(s)[prefix : prefix+len(CreditName)]
		covered := 0
		for i := range len(CreditName) {
			if got[i] != CreditName[i] {
				covered++
				moved[i] = true
			}
		}
		if covered > symbolsWide {
			t.Fatalf("at %v: %d letters covered, at most %d: %q", at, covered, symbolsWide, got)
		}
	}
	if len(moved) != len(CreditName) || !moved[len(CreditName)-1] {
		t.Fatalf("the symbols reached only %d of %d letters", len(moved), len(CreditName))
	}
	if Credit("♥", true, false, ScrambleDur, 1) != Credit("♥", true, false, -1, 1) || ansi.Strip(Credit("♥", true, false, ScrambleDur, 1)) != rest {
		t.Fatal("the effect does not end in the name at rest")
	}
}

// Each time has its own symbols, so that no two hovers look alike; the letters
// that settle are the same.
func TestCreditSymbolsDifferEachTime(t *testing.T) {
	at := 3*settleStep + ScrambleFrame/2
	if Credit("♥", true, false, at, 1) == Credit("♥", true, false, at, 2) {
		t.Fatal("two seeds drew the same symbols")
	}
	if Credit("♥", true, false, at, 1) == Credit("♥", true, false, at+ScrambleFrame, 1) {
		t.Fatal("the symbols did not change from one frame to the next")
	}
}

// Once the blinking is over the credit is still and gray, like its "by": the same
// text and width, nothing bold or colored; the mouse over the name plays its effect
// in that same gray.
func TestCreditSettlesInTheGrayOfBy(t *testing.T) {
	calm, lively := Credit("♥", true, true, -1, 1), Credit("♥", true, false, -1, 1)
	if ansi.Strip(calm) != ansi.Strip(lively) || ansi.StringWidth(calm) != CreditWidth() {
		t.Fatalf("calm: %q, %d wide", ansi.Strip(calm), ansi.StringWidth(calm))
	}
	if calm == lively {
		t.Fatal("calm looks the same as the lively credit")
	}
	if strings.Contains(calm, Paint(theme.Orange).Render("♥")) {
		t.Fatal("the heart keeps its orange once calm")
	}
	if Credit("♥", false, true, -1, 1) != calm {
		t.Fatal("the underscore still blinks once it settled")
	}
	// the mouse over the name plays the effect, but in the same gray
	hover := Credit("♥", true, true, 100*time.Millisecond, 1)
	if hover == calm || ansi.StringWidth(hover) != CreditWidth() {
		t.Fatalf("the effect does not play over the calm credit: %q", ansi.Strip(hover))
	}
	for _, c := range []struct{ name, open string }{
		{"white", strings.Split(Paint(theme.Bright).Bold(true).Render("x"), "x")[0]},
		{"orange", strings.Split(Paint(theme.Orange).Render("x"), "x")[0]},
	} {
		if strings.Contains(hover, c.open) {
			t.Fatalf("the effect over the calm credit brings back the %s", c.name)
		}
	}
}
