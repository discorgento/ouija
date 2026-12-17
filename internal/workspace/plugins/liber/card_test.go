// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package liber

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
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
	copied []string // what the card asked to copy
	agent  bool     // there is an agent to send to
	shell  bool     // or a shell at its prompt
	sent   []string // what the card asked to type into it
}

func (d *desk) Area() ui.Rect                   { return d.area }
func (d *desk) Height() int                     { return d.area.H }
func (d *desk) Look() ui.Look                   { return ui.Look{} }
func (d *desk) Dir() string                     { return "/" }
func (d *desk) Home() string                    { return "/" }
func (d *desk) Short(path string) string        { return path }
func (d *desk) Terminal(int) (string, []string) { return "/", nil }
func (d *desk) CanSend() bool                   { return d.agent }
func (d *desk) TextTarget() string {
	switch {
	case d.agent:
		return "agent"
	case d.shell:
		return "terminal"
	}
	return ""
}
func (d *desk) Send(string, bool, int, int) string { return "no" }
func (d *desk) SendText(text string) string {
	d.sent = append(d.sent, text)
	d.closed++ // as Send, it closes the card
	return ""
}
func (d *desk) Edit(string, int, string) tea.Cmd {
	return nil
}
func (d *desk) OpenOutside(string) string { return "" }
func (d *desk) Start([]string, string, int, int) plugins.Program {
	return nil
}
func (d *desk) Keep(plugins.Program, string, string) {}
func (d *desk) Close()                               { d.closed++ }
func (d *desk) Copy(text string) tea.Cmd {
	d.copied = append(d.copied, text)
	return nil
}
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
	for _, want := range []string{"liber · front", "Notes for this tab, only for you.", "drag to copy · esc close · kept with tab"} {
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

// With the box at the right of a window 140 wide, the text of the page starts at
// this cell.
const fieldX, fieldY = 140 - width + 2, 2

// at is a cell of the text of the page.
type at struct{ x, y int }

func press(card plugins.Card, a at) {
	card.Update(tea.MouseClickMsg{X: fieldX + a.x, Y: fieldY + a.y, Button: tea.MouseLeft})
}

func moveTo(card plugins.Card, a at) tea.Cmd {
	return card.Update(tea.MouseMotionMsg{X: fieldX + a.x, Y: fieldY + a.y, Button: tea.MouseLeft})
}

func release(card plugins.Card, a at) {
	card.Update(tea.MouseReleaseMsg{X: fieldX + a.x, Y: fieldY + a.y, Button: tea.MouseLeft})
}

func dragOver(card plugins.Card, from, to at) {
	press(card, from)
	moveTo(card, to)
	release(card, to)
}

// noted opens the card of a tab with a page.
func noted(t *testing.T, note string) (*desk, plugins.Card) {
	t.Helper()
	d := &desk{tab: &page{name: "front", note: note}}
	return d, open(t, d)
}

func TestDragCopiesFromThePage(t *testing.T) {
	const note = "first line\nsecond line\nthird"
	for _, tt := range []struct {
		name     string
		from, to at
		want     string
	}{
		{"within a line", at{0, 0}, at{4, 0}, "first"},
		{"over lines", at{6, 0}, at{5, 1}, "line\nsecond"},
		{"backwards", at{5, 1}, at{6, 0}, "line\nsecond"},
		{"past the text", at{0, 1}, at{39, 20}, "second line\nthird"},
		{"past the left edge", at{4, 0}, at{-1, 0}, "first"},
		{"from past a line", at{30, 0}, at{0, 0}, "first line"},
		{"blank", at{30, 0}, at{35, 0}, ""},
	} {
		d, card := noted(t, note)
		dragOver(card, tt.from, tt.to)
		if got := strings.Join(d.copied, "|"); got != tt.want {
			t.Errorf("%s: copied %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestWideCharactersAreCopiedWhole(t *testing.T) {
	for _, drag := range [][2]at{{{0, 0}, {2, 0}}, {{3, 0}, {0, 0}}} {
		d, card := noted(t, "日本語 ok")
		dragOver(card, drag[0], drag[1])
		if got := strings.Join(d.copied, "|"); got != "日本" {
			t.Errorf("%v: copied %q", drag, got)
		}
	}
}

// A line cut by the width of the box is still one line.
func TestAWrappedLineIsCopiedAsOne(t *testing.T) {
	const note = "the token of the staging server expires on friday afternoon"
	for _, tt := range []struct {
		to   at
		want string
	}{
		{at{18, 1}, note},
		// The cell of the space it wraps at; the host leaves a last space out.
		{at{39, 0}, "the token of the staging server expires "},
	} {
		d, card := noted(t, note)
		dragOver(card, at{0, 0}, tt.to)
		if got := strings.Join(d.copied, "|"); got != tt.want {
			t.Errorf("to %v: copied %q, want %q", tt.to, got, tt.want)
		}
	}
}

func TestTheMarkShowsWhileDragging(t *testing.T) {
	_, card := noted(t, "hello there")
	marked := ui.Paint(theme.Bright).Background(theme.Purple).Render("hello")
	press(card, at{0, 0})
	moveTo(card, at{4, 0})
	if got := strings.Join(card.Draw(), "\n"); !strings.Contains(got, marked) {
		t.Errorf("no mark while dragging:\n%q", got)
	}
}

// What was copied stays marked, so that it is plain what a right click sends,
// until the page is touched: a key, a paste or a click.
func TestTheMarkStaysAfterTheCopyUntilThePageIsTouched(t *testing.T) {
	marked := ui.Paint(theme.Bright).Background(theme.Purple).Render("hello")
	for name, touch := range map[string]func(plugins.Card){
		"a key":   func(c plugins.Card) { typeIn(c, "!") },
		"a paste": func(c plugins.Card) { c.Update(tea.PasteMsg{Content: "!"}) },
		"a click": func(c plugins.Card) { press(c, at{9, 0}) },
	} {
		d, card := noted(t, "hello there")
		dragOver(card, at{0, 0}, at{4, 0})
		if got := strings.Join(card.Draw(), "\n"); !strings.Contains(got, marked) {
			t.Fatalf("%s: the mark went with the release:\n%q", name, got)
		}
		if len(d.copied) != 1 || d.copied[0] != "hello" {
			t.Fatalf("%s: copied %q", name, d.copied)
		}
		touch(card)
		if got := strings.Join(card.Draw(), "\n"); strings.Contains(got, marked) {
			t.Errorf("%s: the mark stayed:\n%q", name, got)
		}
	}
}

// Marked, a right click on it sends it; away from it, the line.
func TestRightClickOnTheMarkSendsItAndElsewhereTheLine(t *testing.T) {
	d, card := noted(t, "first line\nsecond line")
	d.agent = true
	dragOver(card, at{0, 0}, at{4, 0})
	if got := strings.Join(card.Draw(), "\n"); !strings.Contains(got, ui.Paint(theme.Bright).Background(theme.Purple).Render("first")) {
		t.Fatal("not marked")
	}
	rightClick(card, at{8, 0}) // on the same line, off the mark
	clickItem(card, at{8, 0})
	if got := strings.Join(d.sent, "|"); got != "first line" {
		t.Errorf("off the mark: sent %q", got)
	}
}

// The mark goes on the release, so that typing adds to the page, never replaces
// what was just copied.
func TestTypingAfterADragKeepsWhatWasCopied(t *testing.T) {
	d, card := noted(t, "hello")
	dragOver(card, at{0, 0}, at{4, 0})
	typeIn(card, "!")
	if d.tab.note != "hello!" {
		t.Errorf("note = %q", d.tab.note)
	}
}

// A release that never came must not leave a mark for the next key to replace.
func TestAKeyOrAPasteGivesUpTheDrag(t *testing.T) {
	for name, send := range map[string]func(plugins.Card){
		"key":   func(c plugins.Card) { typeIn(c, "x") },
		"paste": func(c plugins.Card) { c.Update(tea.PasteMsg{Content: "x"}) },
	} {
		d, card := noted(t, "hello")
		press(card, at{0, 0})
		moveTo(card, at{4, 0})
		send(card)
		release(card, at{4, 0})
		if !strings.Contains(strings.Replace(d.tab.note, "x", "", 1), "hello") || len(d.copied) != 0 {
			t.Errorf("%s: note %q, copied %q", name, d.tab.note, d.copied)
		}
	}
}

func TestADragDoesNotGoOnToAnotherTab(t *testing.T) {
	d, card := noted(t, "hello")
	press(card, at{0, 0})
	d.tab = &page{name: "back", note: "other"}
	card.(plugins.Settler).Settle()
	moveTo(card, at{4, 0})
	release(card, at{4, 0})
	if len(d.copied) != 0 {
		t.Errorf("copied %q", d.copied)
	}
}

func TestAClickPutsTheCursorThere(t *testing.T) {
	d, card := noted(t, "ac")
	press(card, at{1, 0})
	release(card, at{1, 0})
	typeIn(card, "b")
	if d.tab.note != "abc" || len(d.copied) != 0 {
		t.Errorf("note %q, copied %q", d.tab.note, d.copied)
	}
}

// Only the left button on the text selects, or moves the cursor.
func TestOtherPressesSelectNothing(t *testing.T) {
	d, card := noted(t, "hello")
	press(card, at{0, -1}) // the title
	moveTo(card, at{4, 0})
	release(card, at{4, 0})
	card.Update(tea.MouseClickMsg{X: fieldX + 1, Y: fieldY, Button: tea.MouseRight})
	release(card, at{1, 0})
	typeIn(card, "!")
	if d.tab.note != "hello!" || len(d.copied) != 0 || d.closed != 0 {
		t.Errorf("note %q, copied %q, closed %d", d.tab.note, d.copied, d.closed)
	}
}

// Held past the top or the bottom of the text, the page scrolls on, as a
// terminal does.
func TestADragPastTheEdgeScrolls(t *testing.T) {
	var lines []string
	for i := range 40 {
		lines = append(lines, fmt.Sprintf("line %02d", i))
	}
	d := &desk{tab: &page{name: "front", note: strings.Join(lines, "\n")}, area: ui.Rect{W: 140, H: 10}}
	opened := open(t, d)
	c := opened.(*card)

	press(opened, at{0, 0})
	if moveTo(opened, at{6, 8}) == nil {
		t.Fatal("nothing set to scroll the page")
	}
	for range 100 {
		opened.Update(edgeMsg{c.drag})
	}
	release(opened, at{6, 8})
	if want := strings.Join(lines, "\n"); len(d.copied) != 1 || d.copied[0] != want {
		t.Fatalf("down: copied %q", d.copied)
	}

	d.copied = nil
	press(opened, at{6, 5}) // on "line 39", at the bottom
	moveTo(opened, at{0, -1})
	for range 100 {
		opened.Update(edgeMsg{c.drag})
	}
	release(opened, at{0, -1})
	if want := strings.Join(lines, "\n"); len(d.copied) != 1 || d.copied[0] != want {
		t.Errorf("up: copied %q", d.copied)
	}
}

// The card is over the status line, so what came of a copy is said in its
// footer, until the user goes on.
func TestWhatIsSaidTakesTheFooterUntilTheNextKeyOrClick(t *testing.T) {
	for name, goOn := range map[string]func(plugins.Card){
		"key":   func(c plugins.Card) { typeIn(c, "x") },
		"paste": func(c plugins.Card) { c.Update(tea.PasteMsg{Content: "x"}) },
		"click": func(c plugins.Card) { press(c, at{0, 0}) },
	} {
		_, card := noted(t, "hello")
		card.(plugins.Sayer).Say("✓ copied 1 line")
		if got := shown(card); !strings.Contains(got, "✓ copied 1 line") || strings.Contains(got, "esc close") {
			t.Errorf("%s: not said in the footer:\n%s", name, got)
		}
		goOn(card)
		if got := shown(card); strings.Contains(got, "copied") || !strings.Contains(got, "drag to copy") {
			t.Errorf("%s: still said:\n%s", name, got)
		}
	}
}

// Spaces typed at the end of a line are of the page, and the cursor goes past
// them.
func TestAClickKeepsTheSpacesOfALine(t *testing.T) {
	for _, tt := range []struct {
		note string
		on   at
		want string
	}{
		{"- ", at{2, 0}, "- x"},
		{"- ", at{20, 0}, "- x"},
		{"a\n    \nb", at{4, 1}, "a\n    x\nb"},
	} {
		d, card := noted(t, tt.note)
		press(card, tt.on)
		release(card, tt.on)
		typeIn(card, "x")
		if d.tab.note != tt.want {
			t.Errorf("%q at %v: note %q, want %q", tt.note, tt.on, d.tab.note, tt.want)
		}
	}
}

// A word longer than the box is cut where the box ends, with no space to take
// the cursor to: its last character is dragged over like any other.
func TestAWordLongerThanTheBoxIsCopiedWhole(t *testing.T) {
	word := strings.Repeat("abcdefghij", 5)
	for _, drag := range [][2]at{{{0, 0}, {39, 0}}, {{39, 0}, {0, 0}}} {
		d, card := noted(t, word)
		dragOver(card, drag[0], drag[1])
		if got := strings.Join(d.copied, "|"); got != word[:40] {
			t.Errorf("%v: copied %q", drag, got)
		}
	}
}

// Past the end of a line the box wraps, the cursor stays on that line.
func TestPastAWrappedLineIsItsEnd(t *testing.T) {
	const first = "the token expires on the"
	note := first + " " + strings.Repeat("x", 30)
	d, card := noted(t, note)
	dragOver(card, at{0, 0}, at{35, 0})
	if got := strings.Join(d.copied, "|"); got != first {
		t.Errorf("copied %q", got)
	}
	press(card, at{35, 0})
	release(card, at{35, 0})
	typeIn(card, "!")
	if want := first + "!" + note[len(first):]; d.tab.note != want {
		t.Errorf("note %q, want %q", d.tab.note, want)
	}
}

// The arrows go on from where the click was, not from where they were before.
func TestTheArrowsGoOnFromAClick(t *testing.T) {
	long := strings.Repeat("a", 25)
	d, card := noted(t, long+"\n"+long+"\n"+long)
	card.Update(tea.KeyPressMsg{Code: tea.KeyUp}) // keeps column 25 for the next
	press(card, at{2, 0})
	release(card, at{2, 0})
	card.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	typeIn(card, "x")
	if want := long + "\naax" + long[2:] + "\n" + long; d.tab.note != want {
		t.Errorf("note %q", d.tab.note)
	}
}

// rightClick is the right button down on a cell of the text of the page.
func rightClick(card plugins.Card, a at) {
	card.Update(tea.MouseClickMsg{X: fieldX + a.x, Y: fieldY + a.y, Button: tea.MouseRight})
	card.Update(tea.MouseReleaseMsg{X: fieldX + a.x, Y: fieldY + a.y, Button: tea.MouseRight})
}

// menuItem is the cell of the item of the menu opened at a: under the click, past
// the frame.
func menuItem(a at) (x, y int) { return fieldX + a.x + 2, fieldY + a.y + 2 }

func clickItem(card plugins.Card, a at) {
	x, y := menuItem(a)
	card.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	card.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
}

// Without a selection, the line under the click is what goes to the agent. The
// card is closed by the host, as the files card is, so the user's Enter is next.
func TestRightClickOffersToSendTheLineToTheAgent(t *testing.T) {
	d, card := noted(t, "first line\nsecond line")
	d.agent = true
	rightClick(card, at{3, 1})
	if got := shown(card); !strings.Contains(got, "Send to agent") {
		t.Fatalf("no menu:\n%s", got)
	}
	clickItem(card, at{3, 1})
	if got := strings.Join(d.sent, "|"); got != "second line" {
		t.Errorf("sent %q", got)
	}
	if d.closed != 1 {
		t.Errorf("closed %d times", d.closed)
	}
}

// What was dragged over, and copied, is what goes.
func TestRightClickSendsWhatWasDraggedOver(t *testing.T) {
	d, card := noted(t, "first line\nsecond line")
	d.agent = true
	dragOver(card, at{0, 0}, at{4, 0})
	rightClick(card, at{2, 0}) // over it
	clickItem(card, at{2, 0})
	if got := strings.Join(d.sent, "|"); got != "first" {
		t.Errorf("sent %q", got)
	}
}

// Away from what was dragged over, a click is on its own line, as in a terminal.
func TestRightClickAwayFromWhatWasDraggedOverSendsItsLine(t *testing.T) {
	d, card := noted(t, "first line\nsecond line")
	d.agent = true
	dragOver(card, at{0, 0}, at{4, 0})
	rightClick(card, at{2, 1})
	clickItem(card, at{2, 1})
	if got := strings.Join(d.sent, "|"); got != "second line" {
		t.Errorf("sent %q", got)
	}
}

// A mark is of the moment: once the page changes, the line is what goes.
func TestTypingForgetsWhatWasDraggedOver(t *testing.T) {
	d, card := noted(t, "first line")
	d.agent = true
	dragOver(card, at{0, 0}, at{4, 0})
	typeIn(card, "!")
	rightClick(card, at{2, 0})
	clickItem(card, at{2, 0})
	if got := strings.Join(d.sent, "|"); got != "first! line" { // the cursor stayed where the drag ended
		t.Errorf("sent %q", got)
	}
}

func TestTheMenuSendsWithItsKeys(t *testing.T) {
	for _, key := range []string{"enter", "s"} {
		d, card := noted(t, "first line")
		d.agent = true
		rightClick(card, at{2, 0})
		typeIn(card, key)
		if got := strings.Join(d.sent, "|"); got != "first line" {
			t.Errorf("%s: sent %q", key, got)
		}
	}
}

func TestEscClosesTheMenuNotTheCard(t *testing.T) {
	d, card := noted(t, "first line")
	d.agent = true
	rightClick(card, at{2, 0})
	typeIn(card, "esc")
	if got := shown(card); strings.Contains(got, "Send to agent") {
		t.Errorf("menu still open:\n%s", got)
	}
	if d.closed != 0 || len(d.sent) != 0 {
		t.Errorf("closed %d, sent %q", d.closed, d.sent)
	}
	typeIn(card, "esc")
	if d.closed != 1 {
		t.Errorf("the card did not close on the next Esc")
	}
}

// A click away, or any other key, closes the menu and does what it would have.
func TestAnythingElseClosesTheMenu(t *testing.T) {
	d, card := noted(t, "first line")
	d.agent = true
	rightClick(card, at{2, 0})
	typeIn(card, "!")
	if got := shown(card); strings.Contains(got, "Send to agent") || d.tab.note != "first line!" {
		t.Errorf("note %q:\n%s", d.tab.note, got)
	}
	rightClick(card, at{2, 0})
	press(card, at{0, 0}) // a click on the text
	if got := shown(card); strings.Contains(got, "Send to agent") || len(d.sent) != 0 {
		t.Errorf("sent %q:\n%s", d.sent, got)
	}
}

func TestMenuSaysWhyItCannotSend(t *testing.T) {
	d, card := noted(t, "first line")
	rightClick(card, at{2, 0})
	if got := shown(card); !strings.Contains(got, "No agent or shell here") {
		t.Fatalf("no reason:\n%s", got)
	}
	clickItem(card, at{2, 0})
	typeIn(card, "enter")
	if len(d.sent) != 0 || d.closed != 0 {
		t.Errorf("sent %q, closed %d", d.sent, d.closed)
	}
}

func TestMenuSaysThereIsNothingToSend(t *testing.T) {
	d, card := noted(t, "first line\n\nthird")
	d.agent = true
	rightClick(card, at{2, 1}) // a blank line
	if got := shown(card); !strings.Contains(got, "Nothing to send") {
		t.Fatalf("no reason:\n%s", got)
	}
	clickItem(card, at{2, 1})
	if len(d.sent) != 0 {
		t.Errorf("sent %q", d.sent)
	}
}

// A line the box only wraps goes whole.
func TestAWrappedLineIsSentAsOne(t *testing.T) {
	long := strings.Repeat("word ", 20) + "end"
	d, card := noted(t, long)
	d.agent = true
	rightClick(card, at{2, 2})
	clickItem(card, at{2, 2})
	if got := strings.Join(d.sent, "|"); got != long {
		t.Errorf("sent %q, want %q", got, long)
	}
}

// The menu is drawn inside the box, whatever the window.
func TestTheMenuFitsAtTheEdgeOfTheBox(t *testing.T) {
	d, card := noted(t, "first line")
	d.agent = true
	rightClick(card, at{width - 5, 0})
	for i, row := range card.Draw() {
		if w := ansi.StringWidth(row); w != width {
			t.Errorf("row %d is %d wide, want %d", i, w, width)
		}
	}
	if got := shown(card); !strings.Contains(got, "Send to agent") {
		t.Errorf("no menu:\n%s", got)
	}
}

// A shell at its prompt is a place to send to as well, and is called so.
func TestTheMenuNamesWhereItSends(t *testing.T) {
	d, card := noted(t, "make test")
	d.shell = true
	rightClick(card, at{2, 0})
	if got := shown(card); !strings.Contains(got, "Send to terminal") {
		t.Fatalf("no such item:\n%s", got)
	}
	clickItem(card, at{2, 0})
	if got := strings.Join(d.sent, "|"); got != "make test" {
		t.Errorf("sent %q", got)
	}
}
