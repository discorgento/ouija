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
			s := Credit(heart, hot)
			if got := ansi.StringWidth(s); got != CreditWidth() {
				t.Fatalf("heart %q hot %v: %d wide, want %d", heart, hot, got, CreditWidth())
			}
		}
		if got := ansi.Strip(Credit("♥", hot)); got != "♥  by discorgento" {
			t.Fatalf("hot %v: %q", hot, got)
		}
	}
	if Credit("♥", false) == Credit("♥", true) {
		t.Fatal("it does not light up")
	}
	if CreditURL != "https://discorgento.com/" {
		t.Fatalf("link = %q", CreditURL)
	}
}
