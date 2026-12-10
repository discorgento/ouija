// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package liber

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// page is a tab with a note.
type page struct{ name, note string }

func (p *page) Name() string     { return p.name }
func (p *page) Note() string     { return p.note }
func (p *page) SetNote(s string) { p.note = s }

// desk is a host with a tab in sight, and room for the card.
type desk struct {
	tab    *page
	area   ui.Rect
	closed int
}

func (d *desk) Area() ui.Rect                   { return d.area }
func (d *desk) Height() int                     { return d.area.H }
func (d *desk) Look() ui.Look                   { return ui.Look{} }
func (d *desk) Dir() string                     { return "/" }
func (d *desk) Home() string                    { return "/" }
func (d *desk) Short(path string) string        { return path }
func (d *desk) Terminal(int) (string, []string) { return "/", nil }
func (d *desk) CanSend() bool                   { return false }
func (d *desk) Send(string, bool, int) string   { return "no" }
func (d *desk) Edit(string, int, string) tea.Cmd {
	return nil
}
func (d *desk) OpenOutside(string) string { return "" }
func (d *desk) Start([]string, string, int, int) plugins.Program {
	return nil
}
func (d *desk) Keep(plugins.Program, string, string) {}
func (d *desk) Close()                               { d.closed++ }
func (d *desk) Tab() plugins.Tab {
	if d.tab == nil {
		return nil // a nil *page is not a nil Tab
	}
	return d.tab
}

func open(t *testing.T, d *desk) plugins.Card {
	t.Helper()
	if d.area.W == 0 {
		d.area = ui.Rect{W: 140, H: 30}
	}
	card, _ := New().Open(d)
	return card
}

func typeIn(card plugins.Card, keys ...string) {
	for _, k := range keys {
		switch k {
		case "enter":
			card.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		case "esc":
			card.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		default:
			card.Update(tea.KeyPressMsg{Code: rune(k[0]), Text: k})
		}
	}
}

func shown(card plugins.Card) string { return ansi.Strip(strings.Join(card.Draw(), "\n")) }

func TestTypingWritesTheNote(t *testing.T) {
	d := &desk{tab: &page{name: "front"}}
	card := open(t, d)
	typeIn(card, "a", "b", "enter", "c")
	if d.tab.note != "ab\nc" {
		t.Errorf("note = %q, want %q", d.tab.note, "ab\nc")
	}
}

func TestEmptyPageSaysWhatItIs(t *testing.T) {
	card := open(t, &desk{tab: &page{name: "front"}})
	got := shown(card)
	for _, want := range []string{"liber · front", "Notes for this tab, only for you.", "esc close · kept with the tab"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

func TestTheNoteFollowsTheTabInSight(t *testing.T) {
	a, b := &page{name: "a"}, &page{name: "b", note: "b"}
	d := &desk{tab: a}
	card := open(t, d)
	typeIn(card, "x")
	d.tab = b // the user went to another tab with the card open
	card.(plugins.Settler).Settle()
	typeIn(card, "y")
	if a.note != "x" || !strings.Contains(b.note, "y") {
		t.Errorf("a = %q, b = %q", a.note, b.note)
	}
	if !strings.Contains(shown(card), "liber · b") {
		t.Errorf("the title did not follow:\n%s", shown(card))
	}
}

func TestEscClosesAndSaves(t *testing.T) {
	d := &desk{tab: &page{name: "front"}}
	card := open(t, d)
	typeIn(card, "k", "esc")
	if d.closed != 1 || d.tab.note != "k" {
		t.Errorf("closed %d times, note %q", d.closed, d.tab.note)
	}
}

func TestBoxFitsANarrowWindow(t *testing.T) {
	card := open(t, &desk{tab: &page{name: "front"}, area: ui.Rect{W: 30, H: 10}})
	placer := card.(plugins.Placer)
	if got := placer.Place(ui.Rect{W: 30, H: 10}); got.W != 30 || got.H != 10 {
		t.Errorf("narrow: %+v", got)
	}
	if got := placer.Place(ui.Rect{X: 5, W: 140, H: 30}); got != (ui.Rect{X: 5 + 140 - width, W: width, H: 30}) {
		t.Errorf("wide: %+v", got)
	}
	rows := card.Draw()
	if len(rows) != 10 || !strings.Contains(ansi.Strip(rows[len(rows)-2]), "esc close") {
		t.Errorf("%d rows:\n%s", len(rows), shown(card))
	}
	for _, r := range rows {
		if w := ansi.StringWidth(r); w != 30 {
			t.Errorf("row %d wide: %q", w, ansi.Strip(r))
		}
	}
}

func TestNoTabSaysSo(t *testing.T) {
	card := open(t, &desk{})
	typeIn(card, "a", "enter")
	if !strings.Contains(shown(card), "No tab here.") {
		t.Errorf("no word of it:\n%s", shown(card))
	}
}

// byteBound is a page that keeps at most n bytes, as the workspace does.
type byteBound struct {
	page
	n int
}

func (p *byteBound) SetNote(s string) { p.note = s[:min(len(s), p.n)] }

func TestThePageShowsWhatIsKept(t *testing.T) {
	tab := &byteBound{page{name: "front"}, 64}
	d := &desk{area: ui.Rect{W: 140, H: 30}}
	opened, _ := New().Open(&boundDesk{d, tab})
	opened.Update(tea.PasteMsg{Content: strings.Repeat("ab ", 40)})
	if v := opened.(*card).input.Value(); v != tab.note {
		t.Errorf("shown %d bytes, kept %d", len(v), len(tab.note))
	}
}

// boundDesk is a desk whose tab is a byteBound.
type boundDesk struct {
	*desk
	tab *byteBound
}

func (d *boundDesk) Tab() plugins.Tab { return d.tab }

func TestEnterGoesOnPastNinetyNineLines(t *testing.T) {
	d := &desk{tab: &page{name: "front"}}
	card := open(t, d)
	for range 120 {
		typeIn(card, "a", "enter")
	}
	if n := strings.Count(d.tab.note, "\n"); n != 120 {
		t.Errorf("%d lines", n)
	}
}

func TestAClickAwayCloses(t *testing.T) {
	d := &desk{tab: &page{name: "front"}, area: ui.Rect{W: 140, H: 30}}
	card := open(t, d)
	card.Update(tea.MouseClickMsg{X: 140 - width + 2, Y: 5, Button: tea.MouseLeft})
	if d.closed != 0 {
		t.Fatal("a click inside closed the box")
	}
	card.Update(tea.MouseClickMsg{X: 10, Y: 5, Button: tea.MouseLeft})
	if d.closed != 1 {
		t.Error("a click away did not close the box")
	}
}

func TestTheMenuKeyCloses(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{{Code: 'q', Mod: tea.ModCtrl}, {Code: 'c', Mod: tea.ModCtrl}} {
		d := &desk{tab: &page{name: "front"}}
		card := open(t, d)
		card.Update(k)
		if d.closed != 1 {
			t.Errorf("%s did not close the box", k)
		}
	}
}

func TestATinyWindowWithNoTabDrawsNothingBroken(t *testing.T) {
	for h := 0; h <= 6; h++ {
		card := open(t, &desk{area: ui.Rect{W: 30, H: h}})
		card.Draw() // must not panic
	}
}
