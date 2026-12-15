// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// mouse acts on the dialog, the sidebar, the tab bar and the terminals.
func (w *workspace) mouse(msg tea.MouseMsg) tea.Cmd {
	m := msg.Mouse()
	_, click := msg.(tea.MouseClickMsg)
	left := click && m.Button == tea.MouseLeft
	right := click && m.Button == tea.MouseRight
	w.mouseAt = Rect{X: m.X, Y: m.Y, W: 1, H: 1}
	if _, wheel := msg.(tea.MouseWheelMsg); wheel || click && !right {
		w.forgetCopy() // the screen is not as it was, or the click is for something else
	}
	if cmd, taken := w.dragMouse(msg); taken {
		return cmd
	}
	if w.sideBarMouse(msg) {
		return nil
	}
	if w.agentSizeMouse(msg) {
		return nil
	}
	if w.sizeMouse(msg) {
		return nil
	}
	if cmd, taken := w.selectMouse(msg); taken {
		return cmd
	}
	if w.passMouse(msg) || w.barMouse(msg) {
		return nil
	}
	if w.selected() == nil && w.dialog == nil && !w.help {
		w.stir(m.X, m.Y, left)
	}
	// The mouse moving on its own only lights what it is over.
	if _, motion := msg.(tea.MouseMotionMsg); motion && m.Button == tea.MouseNone {
		if c, ok := w.openCard.(plugins.Dragger); ok {
			c.LetGo()
		}
		return nil
	}
	if click {
		w.note = ""
	}
	if w.help {
		if click {
			w.help = false
		}
		return nil
	}
	if click && w.throughCard(m) {
		w.closeCard() // and the click goes on, to where it was aimed
	}
	// Before the dialog: an item may open one, and the release is still the menu's.
	if cmd, taken := w.tabMenuMouse(msg); taken {
		return cmd
	}
	// The release of a click on the inbox or Limbo is theirs, even once the click
	// opened a dialog; the rest is the dialog's while it is open.
	_, release := msg.(tea.MouseReleaseMsg)
	if (release || w.dialog == nil) && (w.noticeMouse(msg) || w.limboMouse(msg)) {
		return nil
	}
	// The toolbar is in sight under a card, so it takes its clicks first.
	if _, click := msg.(tea.MouseClickMsg); click && msg.Mouse().Button == tea.MouseLeft &&
		w.dialog == nil && w.tabMenu == nil && !w.help {
		if t, ok := w.pluginAt(msg.Mouse().X, msg.Mouse().Y); ok {
			return w.clickPlugin(t)
		}
		if w.creditRect().Has(msg.Mouse().X, msg.Mouse().Y) {
			return w.openCredit()
		}
		if w.feedbackRect().Has(msg.Mouse().X, msg.Mouse().Y) {
			return w.askFeedback()
		}
	}
	if w.openCard != nil && w.dialog == nil {
		return w.openCard.Update(msg)
	}
	if w.dialog != nil {
		box, yes, no := w.dialogLayout()
		if p := w.dialog.pick; left && p != nil {
			if i := m.Y - box.Y - pickRow; i >= 0 && i < p.rows && p.first+i < len(p.shown) &&
				m.X > box.X && m.X < box.X+box.W-1 {
				p.at = p.first + i
				return w.answer(true)
			}
		}
		switch {
		case left && yes.Has(m.X, m.Y):
			return w.answer(true)
		case left && no.Has(m.X, m.Y):
			return w.answer(false)
		}
		return nil
	}
	a := w.layout()
	switch p := w.selected(); {
	case a.side.Has(m.X, m.Y):
		return w.sidebarMouse(msg)
	case w.railShown() && m.X <= railW:
		return w.railMouse(msg)
	case left && w.collapsed && m.Y == w.logoRow() && m.X < w.expanderWidth():
		w.toggleSidebar()
	case p == nil:
		_, button, agents := w.welcome()
		switch {
		case !left:
		case button.Has(m.X, m.Y):
			w.newProject()
		case w.logoAt.Has(m.X, m.Y):
			w.answerClick() // the board answers
		default:
			for _, a := range agents {
				if a.place.Has(m.X, m.Y) {
					name := a.name
					if !w.spell(strings.ToUpper(name), 0, func() { w.startAgent(name) }) {
						w.startAgent(name)
					}
					break
				}
			}
		}
	case a.tabs.Has(m.X, m.Y):
		if _, wheel := msg.(tea.MouseWheelMsg); wheel {
			w.wheelBar(p, m.Button)
		}
		if left || right {
			return w.barClick(p, m.X, m.Button)
		}
	case left && w.grabDivider(p.current(), m.X, m.Y):
	default:
		return w.paneMouse(p, msg)
	}
	return nil
}

// handScroll is what was selected when the wheel scrolled a list of the sidebar:
// moving to another one makes the list follow the selection again.
type handScroll struct {
	cursor  int
	focused *terminal
}

func (w *workspace) byWheel(h *handScroll) bool {
	return h != nil && h.cursor == w.cursor && h.focused == w.focused()
}

// wheelSidebar scrolls the list under the mouse by one, whether typing or not,
// and reports whether it had anything out of sight.
func (w *workspace) wheelSidebar(y, by int) bool {
	s := w.sidebarRows()
	hand := &handScroll{w.cursor, w.focused()}
	if s.showAgents && y >= s.agentTop-3 {
		last := len(w.agentLines()) - s.agents
		if last <= 0 {
			return false
		}
		w.agentFrom, w.agentHand = min(max(s.agentFirst+by, 0), last), hand
		return true
	}
	last := len(w.projects) - s.count
	if s.count == 0 || last <= 0 {
		return false
	}
	w.top, w.listHand = min(max(s.first+by, 0), last), hand
	return true
}

// wheelStep is which way a turn of the wheel moves a list of the sidebar.
func wheelStep(b tea.MouseButton) int {
	switch b {
	case tea.MouseWheelUp:
		return -1
	case tea.MouseWheelDown:
		return 1
	}
	return 0
}

// sidebarMouse acts on the sidebar. The right button only renames projects.
func (w *workspace) sidebarMouse(msg tea.MouseMsg) tea.Cmd {
	m := msg.Mouse()
	if _, wheel := msg.(tea.MouseWheelMsg); wheel {
		by := wheelStep(m.Button)
		// With everything in sight, the wheel moves the selection in the menu.
		if by != 0 && !w.wheelSidebar(m.Y, by) && !w.typing {
			w.cursor = min(max(w.cursor+by, 0), len(w.projects))
		}
		return nil
	}
	if _, click := msg.(tea.MouseClickMsg); !click || m.Button != tea.MouseLeft && m.Button != tea.MouseRight {
		return nil
	}
	side := w.layout().side
	s := w.sidebarRows()
	project, agentAt := s.first+(m.Y-listRow)/cardRows, s.agentFirst+m.Y-s.agentTop
	onCard := m.Y >= listRow && project < s.first+s.count
	if m.Button == tea.MouseRight {
		if onCard {
			return w.askRenameProject(w.projects[project])
		}
		return nil
	}
	if cmd, hit := w.soundClick(side.W, m.X, m.Y); hit {
		return cmd
	}
	switch {
	case w.grabSideBar(m):
	case w.grabAgentRule(m.X, m.Y):
	case w.muteButton(side.W).Has(m.X, m.Y):
		w.toggleMute()
	case w.searchButton(side.W).Has(m.X, m.Y):
		return w.askSwitch()
	case m.Y == w.logoRow() && m.X >= side.W-closeWidth-1:
		w.toggleSidebar()
	case (w.canApply() || w.hasProblem()) && w.updatePlace().Has(m.X, m.Y):
		return w.actOnUpdate()
	case m.Y == buttonRow:
		w.newProject()
	case onCard:
		y := listRow + (project-s.first)*cardRows
		switch {
		case w.cardPin(side.W, y).Has(m.X, m.Y):
			w.pinProject(w.projects[project])
		case deleteButton(side.W, y).Has(m.X, m.Y):
			w.askDelete(w.projects[project])
		default:
			w.cursor, w.typing = project+1, true
			w.held = &drag{project: w.projects[project]}
		}
	case s.agents > 0 && m.Y >= s.agentTop && agentAt < s.agentFirst+s.agents:
		if l := w.agentLines()[agentAt]; l.folder {
			w.cursor, w.typing = slices.Index(w.projects, l.project)+1, true
			w.held = &drag{project: l.project, header: true} // a drag moves it
		} else {
			held := &drag{project: l.project, agent: l.project.tabs[l.tab].terms[l.term]}
			w.show(l.agent)
			w.held = held // a drag moves it
		}
	default:
		w.typing = false
	}
	return nil
}

// barClick acts on a click at the column x of the tab bar. The right button only
// opens the menu of a tab.
func (w *workspace) barClick(p *project, x int, button tea.MouseButton) tea.Cmd {
	for _, l := range w.tabLabels(p) {
		end := l.x + l.width()
		switch {
		case x < l.x || x >= end:
		case button == tea.MouseRight:
			if l.tab >= 0 {
				w.openTabMenu(p, l.tab)
			}
		case l.tab == addTab:
			w.newTab(p, p.current().current().dir)
		case l.tab == addSplit:
			w.split(p)
		case l.tab == reopenTab:
			return w.clickReopen()
		case l.tab == moreLeft:
			w.scrollBar(p, -1)
		case l.tab == moreRight:
			w.scrollBar(p, 1)
		case x == end-2:
			w.askCloseTab(p, l.tab)
		case x == w.icons.pinAt(end):
			w.pinTab(p, p.tabs[l.tab])
		default:
			p.active, w.typing = l.tab, true
			w.held = &drag{project: p, tab: p.tabs[l.tab], from: l.tab}
		}
	}
	return nil
}

// paneMouse acts on the terminals: a click goes into one, or closes it, a drag
// may select its text, and what else happens over its screen is passed on. A
// right click on a header, short of the ×, asks for the terminal's name, and
// leaves the focus where it is.
func (w *workspace) paneMouse(p *project, msg tea.MouseMsg) tea.Cmd {
	m := msg.Mouse()
	t := p.current()
	_, click := msg.(tea.MouseClickMsg)
	_, wheel := msg.(tea.MouseWheelMsg)
	for i, box := range w.boxes(t) {
		if !box.Has(m.X, m.Y) {
			continue
		}
		if click {
			if m.Button == tea.MouseLeft && headerButton(box).Has(m.X, m.Y) {
				w.askCloseTerm(p, p.active, i)
				return nil
			}
			if m.Button == tea.MouseRight && m.Y == box.Y+1 && m.X > box.X && m.X < box.X+box.W-1 &&
				!headerButton(box).Has(m.X, m.Y) {
				return w.askRenamePane(p, p.active, i)
			}
			t.focus, w.typing = i, true
		}
		screen := inside(box)
		if click && m.Button == tea.MouseRight && screen.Has(m.X, m.Y) && w.openTextMenu(p, t, t.terms[i], screen, m) {
			return nil
		}
		if click && m.Button == tea.MouseLeft && w.grabBar(t, i, box, m) {
			t.focus, w.typing = i, true
			return nil
		}
		if click && m.Button == tea.MouseLeft && screen.Has(m.X, m.Y) && selectable(t.terms[i]) {
			w.selecting = startSelection(t.terms[i], screen, m.X, m.Y)
			return nil
		}
		if click && m.Button == tea.MouseLeft && screen.Has(m.X, m.Y) && keepsDrag(t.terms[i]) {
			w.passing = &passing{term: t.terms[i], screen: screen, from: cell{m.X - screen.X, m.Y - screen.Y}}
		}
		// With shift the wheel scrolls the output of ouija, though the program
		// asked for the mouse, as in the terminals that hold the history.
		if r, ok := t.terms[i].pane.(rollPane); ok && wheel && m.Mod.Contains(tea.ModShift) && screen.Has(m.X, m.Y) {
			switch m.Button {
			case tea.MouseWheelUp:
				r.Roll(wheelLines)
			case tea.MouseWheelDown:
				r.Roll(-wheelLines)
			}
			return nil
		}
		pane, ok := t.terms[i].pane.(mousePane)
		// Only the wheel reaches a terminal the keys do not go to.
		if !ok || !screen.Has(m.X, m.Y) || !(wheel || w.typing && i == t.focus) {
			return nil
		}
		event := uv.Mouse{X: m.X - screen.X, Y: m.Y - screen.Y, Button: m.Button, Mod: m.Mod}
		switch msg.(type) {
		case tea.MouseClickMsg:
			pane.SendMouse(uv.MouseClickEvent(event))
		case tea.MouseReleaseMsg:
			pane.SendMouse(uv.MouseReleaseEvent(event))
		case tea.MouseWheelMsg:
			pane.Wheel(uv.MouseWheelEvent(event))
		case tea.MouseMotionMsg:
			pane.SendMouse(uv.MouseMotionEvent(event))
		}
		return nil
	}
	return nil
}

// scrollKey scrolls the focused terminal back through its output by a page with
// shift+pgup, and forward with shift+pgdown, whether it is typed into or not, and
// whatever the program does with the mouse and the wheel: it is the way to the
// history when they go elsewhere. It reports whether it took the key.
func (w *workspace) scrollKey(msg tea.KeyPressMsg) bool {
	dir := 0
	switch msg.String() {
	case "shift+pgup":
		dir = 1
	case "shift+pgdown":
		dir = -1
	default:
		return false
	}
	p, t := w.selected(), w.focused()
	if p == nil || t == nil {
		return false
	}
	if r, ok := t.pane.(rollPane); ok {
		page := 1
		if boxes := w.boxes(p.current()); p.current().focus < len(boxes) {
			page = max(inside(boxes[p.current().focus]).H-1, 1)
		}
		r.Roll(dir * page)
	}
	return true // the terminal never sees it: it is not a key of the program
}
