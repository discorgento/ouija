// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestCreditIsAHeartAndAName(t *testing.T) {
	for _, heart := range []string{"♥", "\uf004", ""} {
		s := Credit(heart, true, -1, 1)
		if got := ansi.StringWidth(s); got != CreditWidth() {
			t.Fatalf("heart %q: %d wide, want %d", heart, got, CreditWidth())
		}
	}
	if got := ansi.Strip(Credit("♥", true, -1, 1)); got != "♥  by discorgento_" {
		t.Fatalf("%q", got)
	}
	// The name is not underlined, with the mouse over it or not.
	if got := Credit("♥", true, -1, 1); strings.Contains(got, "\x1b[4") || strings.Contains(got, ";4;") || strings.Contains(got, ";4m") {
		t.Fatalf("underlined: %q", got)
	}
	if CreditURL != "https://discorgento.com/" {
		t.Fatalf("link = %q", CreditURL)
	}
}

// The underscore blinks: dark, it leaves a blank cell, and the credit keeps its
// width so that nothing around it moves.
func TestCreditUnderscoreBlinks(t *testing.T) {
	on, off := Credit("♥", true, -1, 1), Credit("♥", false, -1, 1)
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
	rest := ansi.Strip(Credit("♥", true, -1, 1))
	prefix := len("♥  by ")
	moved := map[int]bool{}
	for at := time.Duration(0); at < ScrambleDur; at += ScrambleFrame / 3 {
		s := Credit("♥", true, at, 1)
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
	if Credit("♥", true, ScrambleDur, 1) != Credit("♥", true, -1, 1) || ansi.Strip(Credit("♥", true, ScrambleDur, 1)) != rest {
		t.Fatal("the effect does not end in the name at rest")
	}
}

// Each time has its own symbols, so that no two hovers look alike; the letters
// that settle are the same.
func TestCreditSymbolsDifferEachTime(t *testing.T) {
	at := 3*settleStep + ScrambleFrame/2
	if Credit("♥", true, at, 1) == Credit("♥", true, at, 2) {
		t.Fatal("two seeds drew the same symbols")
	}
	if Credit("♥", true, at, 1) == Credit("♥", true, at+ScrambleFrame, 1) {
		t.Fatal("the symbols did not change from one frame to the next")
	}
}
