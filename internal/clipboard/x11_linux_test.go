// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package clipboard

import (
	"strings"
	"testing"

	"github.com/jezek/xgb/xproto"
)

func TestGive(t *testing.T) {
	o := &owner{targets: 100, types: []xproto.Atom{101, xproto.AtomString}}
	text := []byte("acentuação")

	kind, format, data, ok := o.give(100, text)
	if !ok || kind != xproto.AtomAtom || format != 32 || len(data) != 4*3 || data[0] != 100 {
		t.Errorf("the forms: %v %d %v %v", kind, format, data, ok)
	}
	kind, format, data, ok = o.give(101, text)
	if !ok || kind != 101 || format != 8 || string(data) != string(text) {
		t.Errorf("the text: %v %d %q %v", kind, format, data, ok)
	}
	if _, _, _, ok := o.give(999, text); ok {
		t.Error("an unknown form is given")
	}
}

func TestHoldRefuses(t *testing.T) {
	if hold(strings.Repeat("x", maxHeld+1)) == nil {
		t.Error("holds more than one request takes")
	}
	t.Setenv("DISPLAY", "")
	if hold("x") == nil {
		t.Error("holds with no display")
	}
}
