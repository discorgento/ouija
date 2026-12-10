// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"strings"
	"testing"
)

func TestOfferIconsOnce(t *testing.T) {
	installed := 0
	w := testWS()
	w.installIcons = func() (string, error) { installed++; return "done", nil }
	w.offerIcons()
	if w.dialog == nil || !strings.Contains(w.dialog.title, "icons") || !w.iconsAsked {
		t.Fatalf("no offer: %+v asked=%v", w.dialog, w.iconsAsked)
	}
	// It is saved, so that the next run does not ask again.
	if !w.snapshot().IconsAsked {
		t.Error("the offer is not remembered")
	}
	w.dialog = nil
	w.offerIcons()
	if w.dialog != nil {
		t.Error("asked a second time")
	}
	// Going ahead installs, and the end says how it went.
	w.iconsAsked = false
	w.offerIcons()
	msg := w.dialog.act()()
	if installed != 1 || msg.(iconsDoneMsg).note != "done" {
		t.Errorf("%d %+v", installed, msg)
	}
}

func TestOfferIconsFailureSaysHowToRetry(t *testing.T) {
	w := testWS()
	w.installIcons = func() (string, error) { return "", errors.New("offline") }
	w.offerIcons()
	got := w.dialog.act()().(iconsDoneMsg).note
	if !strings.Contains(got, "offline") || !strings.Contains(got, "ouija install --with-font") {
		t.Errorf("note: %q", got)
	}
}

func TestNoOfferWithoutAnInstaller(t *testing.T) {
	w := testWS()
	w.offerIcons()
	if w.dialog != nil || w.iconsAsked {
		t.Error("offered with nothing to install")
	}
}

func testWS() *workspace {
	w, _ := testWorkspace()
	return w
}
