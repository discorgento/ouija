// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCreditIsTheTextItSaysAndLightsUp(t *testing.T) {
	for _, hot := range []bool{false, true} {
		s := Credit(hot)
		if got := ansi.Strip(s); got != CreditText {
			t.Fatalf("hot %v: %q, want %q", hot, got, CreditText)
		}
		if ansi.StringWidth(s) != CreditWidth() {
			t.Fatalf("hot %v: %d wide, want %d", hot, ansi.StringWidth(s), CreditWidth())
		}
	}
	if Credit(false) == Credit(true) {
		t.Fatal("it does not light up")
	}
	if !strings.Contains(Credit(true), "\x1b[4") && !strings.Contains(Credit(true), ";4") && !strings.Contains(Credit(true), "4;") {
		t.Fatalf("the name is not underlined while hot: %q", Credit(true))
	}
	if CreditURL != "https://discorgento.com/" {
		t.Fatalf("link = %q", CreditURL)
	}
}
