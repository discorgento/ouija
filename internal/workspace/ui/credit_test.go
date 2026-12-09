// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCreditIsAHeartAndANameThatLightUp(t *testing.T) {
	for _, hot := range []bool{false, true} {
		for _, heart := range []string{"♥", "\uf004", ""} {
			s := Credit(heart, hot, true)
			if got := ansi.StringWidth(s); got != CreditWidth() {
				t.Fatalf("heart %q hot %v: %d wide, want %d", heart, hot, got, CreditWidth())
			}
		}
		if got := ansi.Strip(Credit("♥", hot, true)); got != "♥  by discorgento_" {
			t.Fatalf("hot %v: %q", hot, got)
		}
	}
	if Credit("♥", false, true) == Credit("♥", true, true) {
		t.Fatal("it does not light up")
	}
	if CreditURL != "https://discorgento.com/" {
		t.Fatalf("link = %q", CreditURL)
	}
}

// The underscore blinks: dark, it leaves a blank cell, and the credit keeps its
// width so that nothing around it moves.
func TestCreditUnderscoreBlinks(t *testing.T) {
	on, off := Credit("♥", false, true), Credit("♥", false, false)
	if on == off {
		t.Fatal("it does not blink")
	}
	if ansi.StringWidth(off) != CreditWidth() || ansi.Strip(off) != "♥  by discorgento " {
		t.Fatalf("dark: %q, %d wide", ansi.Strip(off), ansi.StringWidth(off))
	}
}
