// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// boxOpen is two projects, the second in sight with two tabs, under the box of
// files.
func boxOpen(t *testing.T) *workspace {
	t.Helper()
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 160, Height: 40}) // the box leaves the sidebar in sight
	press(w, keyEnter, keyCtrlQ)
	w.newProject()
	w.newTab(w.selected(), startDir)
	w.openPlugin(w.plugins[1])
	w.View()
	if !w.cardOpen() {
		t.Fatal("no box")
	}
	return w
}

// middle is a cell of r, clear of the buttons at its right.
func middle(r Rect) tea.Mouse { return tea.Mouse{X: r.X + 2, Y: r.Y, Button: tea.MouseLeft} }

func clickAt(w *workspace, m tea.Mouse) {
	w.Update(tea.MouseClickMsg(m))
	w.Update(tea.MouseReleaseMsg(m))
}

func TestClickOnAProjectClosesTheBoxAndGoesThere(t *testing.T) {
	w := boxOpen(t)
	clickAt(w, middle(Rect{X: 0, Y: listRow}))
	if w.cardOpen() || w.cursor != 1 {
		t.Errorf("box open %v, cursor %d; want closed, on the first project", w.cardOpen(), w.cursor)
	}
}

func TestClickOnATabClosesTheBoxAndGoesThere(t *testing.T) {
	w := boxOpen(t)
	l := w.tabLabels(w.selected())[0]
	clickAt(w, tea.Mouse{X: l.x + 1, Y: w.layout().tabs.Y, Button: tea.MouseLeft})
	if w.cardOpen() || w.selected().active != 0 {
		t.Errorf("box open %v, tab %d; want closed, on the first", w.cardOpen(), w.selected().active)
	}
}

// A click that would close or unpin something only closes the box.
func TestClickOnTheCrossOfATabOnlyClosesTheBox(t *testing.T) {
	w := boxOpen(t)
	l := w.tabLabels(w.selected())[0]
	clickAt(w, tea.Mouse{X: l.x + l.width() - 2, Y: w.layout().tabs.Y, Button: tea.MouseLeft})
	if w.cardOpen() || w.dialog != nil || len(w.selected().tabs) != 2 || w.selected().active != 1 {
		t.Errorf("box open %v, asked %v, %d tabs, on %d", w.cardOpen(), w.dialog != nil, len(w.selected().tabs), w.selected().active)
	}
}

func TestClickOnTheTerminalsOnlyClosesTheBox(t *testing.T) {
	w := boxOpen(t)
	if w.throughCard(tea.Mouse{X: w.width - 2, Y: w.layout().tabs.Y + 3, Button: tea.MouseLeft}) {
		t.Error("a click in the box goes through it")
	}
}

func TestBellAndMoonOpenTheirListsInPlaceOfTheBox(t *testing.T) {
	w := boxOpen(t)
	clickAt(w, middle(w.limboRect()))
	if w.cardOpen() || !w.limboOpen {
		t.Errorf("limbo: box open %v, list open %v", w.cardOpen(), w.limboOpen)
	}
	w = boxOpen(t)
	clickAt(w, middle(w.bellRect()))
	if w.cardOpen() || !w.inboxOpen {
		t.Errorf("bell: box open %v, list open %v", w.cardOpen(), w.inboxOpen)
	}
}

// News arrives in sight over a box, and a click on it goes to the agent.
func TestBalloonShowsOverTheBox(t *testing.T) {
	w := boxOpen(t)
	w.banner, w.bannerFrame = &note{from: w.focused(), news: stateDone}, bannerFrames
	b := w.bannerAt()
	if b.whole.W == 0 || !strings.Contains(textIn(w, b.whole), "×") {
		t.Fatalf("no balloon over the box:\n%s", text(w))
	}
	if !w.throughCard(middle(b.whole)) {
		t.Error("a click on it only closes the box")
	}
}

// The lists of the inbox and of Limbo close as a box does.
func TestClickOnAProjectClosesTheListAndGoesThere(t *testing.T) {
	for name, open := range map[string]func(*workspace){"inbox": (*workspace).openInbox, "limbo": (*workspace).openLimbo} {
		w := boxOpen(t)
		w.closeCard()
		open(w)
		w.View()
		clickAt(w, middle(Rect{X: 0, Y: listRow}))
		if w.inboxOpen || w.limboOpen || w.cursor != 1 {
			t.Errorf("%s: open %v %v, cursor %d; want closed, on the first project", name, w.inboxOpen, w.limboOpen, w.cursor)
		}
	}
}

func TestClickOnAPluginClosesTheListAndOpensIt(t *testing.T) {
	for name, open := range map[string]func(*workspace){"inbox": (*workspace).openInbox, "limbo": (*workspace).openLimbo} {
		w := boxOpen(t)
		w.closeCard()
		open(w)
		w.View()
		b := w.pluginButtons()[1]
		clickAt(w, middle(b.at))
		if w.inboxOpen || w.limboOpen || !w.cardOpen() || w.openedBy != b.plugin {
			t.Errorf("%s: list open %v %v, box open %v; want the box alone", name, w.inboxOpen, w.limboOpen, w.cardOpen())
		}
	}
}

func TestClickOnTheWelcomeButtonGoesThroughAList(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	w.openInbox()
	w.View()
	_, button, _ := w.welcome()
	clickAt(w, middle(button))
	if w.inboxOpen || len(w.projects) != 1 {
		t.Errorf("list open %v, %d projects; want closed, one", w.inboxOpen, len(w.projects))
	}
}
