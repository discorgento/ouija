// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"strings"
	"testing"

	"github.com/discorgento/ouija/internal/iconfont"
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
	msg := w.dialog.act()().(iconsDoneMsg)
	if msg.err == nil || !strings.Contains(msg.err.Error(), "offline") {
		t.Fatalf("msg: %+v", msg)
	}
	// The end is told in a box, which has the reason and the way to try again.
	w.dialog = nil
	w.iconsDone(msg)
	if w.dialog == nil || !w.dialog.notice || !strings.Contains(strings.Join(w.dialog.body, " "), "offline") ||
		!strings.Contains(strings.Join(w.dialog.body, " "), "ouija font install") {
		t.Errorf("box: %+v", w.dialog)
	}
}

// Going ahead opens a box that says it is under way, and the end replaces it with
// one that says how it went: the status line alone went unseen.
func TestOfferIconsTellsInABox(t *testing.T) {
	w := testWS()
	w.installIcons = func() (string, error) { return "Icon font installed: open ouija again.", nil }
	w.offerIcons()
	if !w.dialog.onAction {
		t.Error("Enter does not give the wanted answer, yes")
	}
	w.answer(true)
	if w.dialog == nil || !w.dialog.notice || !strings.Contains(w.dialog.title, "Installing") {
		t.Fatalf("no box while it installs: %+v", w.dialog)
	}
	w.iconsDone(iconsDoneMsg{note: "Icon font installed: open ouija again."})
	if w.dialog == nil || !strings.Contains(w.dialog.title, "installed") ||
		!strings.Contains(strings.Join(w.dialog.body, " "), "open ouija again") {
		t.Errorf("no box at the end: %+v", w.dialog)
	}
	// A box about something else is not covered: the status line says it then.
	w.dialog = &dialog{title: "Quit?"}
	w.iconsDone(iconsDoneMsg{note: "done"})
	if w.dialog.title != "Quit?" || w.note != "done" {
		t.Errorf("covered another box: %+v note=%q", w.dialog, w.note)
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

// Where the font is all it takes, the end offers to start ouija again, which is
// what shows the icons; where it is not (a window of the terminal is), it only
// tells.
func TestIconsDoneTellsToCloseTheTerminalOnLinux(t *testing.T) {
	// A terminal that needs the font reads the fonts when it starts: restarting
	// ouija in it shows nothing, so the box says to close the terminal, and has no
	// button to restart.
	w := testWS()
	w.iconKind, w.restartable = iconfont.Symbols, true
	w.iconsDone(iconsDoneMsg{note: "Icon font installed"})
	if w.dialog == nil || !w.dialog.notice || !strings.Contains(strings.Join(w.dialog.body, " "), "Close this terminal") {
		t.Fatalf("a restart of ouija would not help here: %+v", w.dialog)
	}
	if w.dialog.action == "Restart now" {
		t.Error("it offers to restart ouija, which would draw squares")
	}

	w = testWS()
	w.iconKind, w.restartable = iconfont.WindowsTerminal, true
	w.iconsDone(iconsDoneMsg{note: "open a new window"})
	if w.dialog == nil || !w.dialog.notice {
		t.Errorf("a restart would not help here: %+v", w.dialog)
	}
}

// Whoever has a font with the icons, from anywhere, is not asked to install one, even
// if the terminal that is open has not loaded it yet.
func TestAnyFontWithTheIconsIsEnough(t *testing.T) {
	old := anyFont
	t.Cleanup(func() { anyFont = old })
	home := t.TempDir() // without the font of ouija
	for _, there := range []bool{true, false} {
		anyFont = func() bool { return there }
		if got := HaveFont(iconfont.Symbols, home); got != there {
			t.Errorf("a font on the machine: %v, and HaveFont says %v", there, got)
		}
	}
	// Windows Terminal draws only the font of its profile: another one is no use there.
	anyFont = func() bool { return true }
	if HaveFont(iconfont.WindowsTerminal, home) {
		t.Error("a font that Windows Terminal does not use was taken for enough")
	}
}
