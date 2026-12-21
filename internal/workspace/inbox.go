// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// What agents tell the user is kept in an inbox until the user goes to them. A
// bell at the end of the tab bar is always there and counts what is in it. News
// that comes in rings the bell and shows for a while as a balloon under it, which
// slides in, waits while the mouse is over it and leaves by itself, but stays in
// the inbox. The inbox opens under the bell, from the keyboard or a click, and
// lists all that has not been opened.
const (
	bannerFor    = 8 * time.Second       // how long the balloon stays
	bannerStep   = 40 * time.Millisecond // a frame of its slide
	bannerFrames = 8                     // how many frames the slide takes
	balloonH     = 4                     // the frame and two lines
	inboxWidth   = 48
	inboxMin     = 34 // narrower than this, on a small screen, it does not open
	inboxKept    = 30
	noteRows     = 3 // lines of an entry of the inbox
)

// note is news from an agent that the user has not gone to, or a suggestion: a
// question about a tab left idle, whether to lay it to rest. Which agent or tab
// it is and where is read when the note is shown: see about and aboutTab.
type note struct {
	from *terminal // the agent; nil on a suggestion
	news state
	task string // the one it was given, as taskLine has it
	at   time.Time
	// The tab a suggestion is about, and its project; nil on news.
	idle  *tab
	place *project
	// A reminder is about a tab on the bar (remind), or one at rest in Limbo (atRest),
	// which rested at rested; place is its project and memo what the user wrote for it.
	remind *tab
	atRest bool
	rested time.Time
	memo   string
}

// isReminder reports whether n is a reminder the user asked for, which is not
// news from an agent nor a suggestion.
func (n *note) isReminder() bool { return n.remind != nil || n.atRest }

// noteMsg is a turn of the clock of the balloon.
type noteMsg struct{}

func noteTick(delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(time.Time) tea.Msg { return noteMsg{} })
}

// addNote keeps news from the agent t and shows it in the balloon. News from an
// agent takes the place of what was told of it before. It returns the command
// that starts the clock, or nil when it already runs.
func (w *workspace) addNote(t *terminal, news state, at time.Time) tea.Cmd {
	w.inbox = slices.DeleteFunc(w.inbox, func(o *note) bool { return o.from == t })
	return w.post(&note{from: t, news: news, task: taskLine(t.task), at: at})
}

// suggest asks about each tab of idleTabs that it has not asked about yet, with
// a note in the inbox. It asks quietly: no bell, no sound, and coming back to
// the window does not go to it. As addNote does, it shows the newest in the
// balloon, unless news is there, and returns the command that starts the clock.
func (w *workspace) suggest(now time.Time) tea.Cmd {
	var cmds []tea.Cmd
	for _, c := range w.idleTabs(now) {
		asked := slices.ContainsFunc(w.inbox, func(n *note) bool { return n.idle == c.tab })
		// A full inbox has no room for it: it would push out the oldest, which
		// may be one of its kind, to come back on the next read and push out
		// another.
		if asked || len(w.inbox) >= inboxKept {
			continue
		}
		cmds = append(cmds, w.post(&note{idle: c.tab, place: c.project, at: now}))
	}
	return tea.Batch(cmds...)
}

// post keeps n in the inbox and shows it in the balloon. A suggestion does not
// take the balloon from news, and waits in the inbox. It returns the command
// that starts the clock, or nil when it already runs.
func (w *workspace) post(n *note) tea.Cmd {
	w.inbox = append(w.inbox, n)
	// The oldest goes first, but a reminder was asked for: news goes before it.
	for len(w.inbox) > inboxKept {
		i := slices.IndexFunc(w.inbox[:len(w.inbox)-1], func(o *note) bool { return !o.isReminder() })
		i = max(i, 0)
		w.inbox = slices.Delete(w.inbox, i, i+1)
	}
	news := w.banner != nil && w.banner.idle == nil
	if !w.inboxOpen && (n.idle == nil || !news) {
		w.banner, w.bannerLeft, w.bannerFrame = n, bannerFor, 0
	}
	if w.noting || w.banner == nil {
		return nil
	}
	w.noting, w.noteDelay = true, bannerStep
	return noteTick(bannerStep)
}

// dropStaleNotes takes away what is not news any more: the agent went on, the
// user is at it, or it ended. A suggestion goes once its tab is no longer one of
// idleTabs: it closed or rested, the user went into it or kept it, or an agent of
// it works, waits or has news. That news is looked for once the news gone stale
// has left, so that it does not take a suggestion along with it.
func (w *workspace) dropStaleNotes() {
	live := map[*terminal]bool{} // an agent whose terminal was closed is not there to go to
	for _, a := range w.agents() {
		live[a.project.tabs[a.tab].terms[a.term]] = true
	}
	w.inbox = slices.DeleteFunc(w.inbox, func(o *note) bool {
		return !o.isReminder() && o.idle == nil && (!live[o.from] || !isAgent(o.from) || o.from.shown() != o.news || w.watching(o.from))
	})
	idle := w.idleTabs(time.Now())
	w.inbox = slices.DeleteFunc(w.inbox, func(o *note) bool {
		return o.idle != nil && !slices.Contains(idle, restCandidate{project: o.place, tab: o.idle})
	})
	// A reminder goes with its tab: closed, or forgotten from Limbo.
	w.inbox = slices.DeleteFunc(w.inbox, func(o *note) bool {
		switch {
		case o.remind != nil:
			return !slices.Contains(w.projects, o.place) || !slices.Contains(o.place.tabs, o.remind)
		case o.atRest:
			return w.restingBy(o.rested) < 0
		}
		return false
	})
	if w.banner != nil && !slices.Contains(w.inbox, w.banner) {
		w.banner = nil
	}
	w.inboxTop = max(min(w.inboxTop, len(w.inbox)-1), 0)
	w.inboxSel = max(min(w.inboxSel, len(w.inbox)-1), 0)
}

// stepNote moves the balloon one turn of the clock: it slides in, then runs out.
// It returns the next turn, or nil once the balloon is gone.
func (w *workspace) stepNote() tea.Cmd {
	w.dropStaleNotes()
	delay := time.Second
	if w.banner != nil {
		switch {
		case w.bannerFrame < bannerFrames:
			w.bannerFrame++
			delay = bannerStep
		case w.hovered(w.bannerAt().whole):
			// Under the mouse it waits: there may be a click coming.
		default:
			w.bannerLeft -= w.noteDelay
			if w.bannerLeft <= 0 {
				w.banner = nil
			}
		}
	}
	if w.banner == nil {
		w.noting = false
		return nil
	}
	w.noteDelay = delay
	return noteTick(delay)
}

// remove takes a note out of the inbox.
func (w *workspace) remove(n *note) {
	w.inbox = slices.DeleteFunc(w.inbox, func(o *note) bool { return o == n })
	if w.banner == n {
		w.banner = nil
	}
	w.inboxTop = max(min(w.inboxTop, len(w.inbox)-1), 0)
}

// dismiss takes a note out of the inbox at the user's word. The tab of a
// suggestion is kept, as Keep does, or it would be asked about again on the next
// read. News let go of unread starts the time of its agent's tab again: with it
// gone, the tab would be asked about on the next read. It is not kept, so a tab
// the user does not go back to is still asked about later.
func (w *workspace) dismiss(n *note) {
	w.readReminder(n)
	switch {
	case n.idle != nil:
		n.idle.kept = true
	case n.from != nil:
		for _, p := range w.projects {
			for _, t := range p.tabs {
				if slices.Contains(t.terms, n.from) {
					t.seen = time.Now()
				}
			}
		}
	}
	w.remove(n)
}

// clearInbox dismisses every note.
func (w *workspace) clearInbox() {
	for _, n := range slices.Clone(w.inbox) {
		w.dismiss(n)
	}
	w.banner, w.inboxSel = nil, 0
}

// openNote goes to the agent of a note, or into the tab of a suggestion, which
// clears it.
func (w *workspace) openNote(n *note) {
	w.readReminder(n)
	switch {
	case n.remind != nil:
		w.goToTab(n.place, n.remind)
	case n.atRest:
		if i := w.restingBy(n.rested); i >= 0 {
			w.invoke(i)
		}
	case n.idle != nil:
		w.goToTab(n.place, n.idle)
	default:
		w.goTo(n.from)
	}
	w.remove(n)
}

// restIdle lays the tab of a suggestion to rest, by the path the menu takes,
// which clears it.
func (w *workspace) restIdle(n *note) {
	w.remove(n)
	if i := slices.Index(n.place.tabs, n.idle); i >= 0 && slices.Contains(w.projects, n.place) {
		w.askRest(n.place, i)
	}
}

// ago says how long it has been, as short as it can.
func ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// noteText is what a note says, in room columns: first who it comes from and
// what it wants, as "#2 auth-fix needs you", with the tab faint, the name in the
// style given and what it wants plain, the name giving way first when it does
// not fit; then, unstyled, its project and the task. A suggestion says which tab
// and project, as "auth-fix · api", and how long the tab had been idle when it
// was asked about, as "idle for 2h, rest it?", or "idle 2h, rest it?" where
// that does not fit in wide columns.
func (w *workspace) noteText(n *note, style lipgloss.Style, room, wide int) (headline, detail string) {
	if n.isReminder() {
		// "auth-fix · api", and what the user wrote, or "Reminder".
		name, project := w.remindAbout(n)
		where := " · " + project
		name = ansi.Truncate(name, max(room-ansi.StringWidth(where), 1), "…")
		headline = ansi.Truncate(style.Render(name)+paint(theme.Text).Render(where), room, "…")
		return headline, cmp.Or(n.memo, "Reminder")
	}
	if n.idle != nil {
		name, project := w.aboutTab(n.place, n.idle)
		where := " · " + project
		name = ansi.Truncate(name, max(room-ansi.StringWidth(where), 1), "…")
		headline = ansi.Truncate(style.Render(name)+paint(theme.Text).Render(where), room, "…")
		idle := ago(n.at.Sub(n.idle.seen))
		if detail = "idle for " + idle + ", rest it?"; ansi.StringWidth(detail) > wide {
			detail = "idle " + idle + ", rest it?"
		}
		return headline, detail
	}
	tag, name, project := w.about(n.from)
	if tag != "" {
		tag += " "
	}
	what := " " + wants(n.news)
	name = ansi.Truncate(name, max(room-ansi.StringWidth(tag+what), 1), "…")
	headline = ansi.Truncate(paint(theme.Muted).Render(tag)+style.Render(name)+paint(theme.Text).Render(what), room, "…")
	return headline, strings.Join(slices.DeleteFunc([]string{project, n.task}, func(s string) bool { return s == "" }), " — ")
}

// glyph is the mark of a note, in the color that says what it wants: the moon of
// Limbo on a suggestion.
func (w *workspace) glyph(n *note) string {
	switch {
	case n.isReminder():
		return paint(theme.Lavender).Bold(true).Render(w.icons.remind)
	case n.idle != nil:
		return paint(theme.Lavender).Bold(true).Render(w.icons.limbo)
	case n.news == stateDone:
		return paint(softGreen).Bold(true).Render(w.icons.done)
	case n.news == stateFailed:
		return paint(theme.Red).Bold(true).Render(w.icons.failed)
	}
	return paint(theme.Amber).Bold(true).Render("!")
}

// accent is the color that says what a note wants.
func accent(n *note) color.Color {
	switch {
	case n.isReminder():
		return theme.Lavender
	case n.idle != nil:
		return theme.Lavender
	case n.news == stateDone:
		return softGreen
	case n.news == stateFailed:
		return theme.Red
	}
	return theme.Amber
}

// suggestButtons are the Rest and Keep of a suggestion whose lines start at
// at: on its second line, at its right.
func suggestButtons(at Rect) (rest, keep Rect) {
	keep = Rect{X: at.X + at.W - 1 - len(" Keep "), Y: at.Y + 1, W: len(" Keep "), H: 1}
	return Rect{X: keep.X - 1 - len(" Rest "), Y: keep.Y, W: len(" Rest "), H: 1}, keep
}

// detailRoom is how wide the second line of a suggestion whose lines start at
// at is before its buttons, past the mark of its side.
func detailRoom(at Rect) int {
	rest, _ := suggestButtons(at)
	return max(rest.X-at.X-6, 0)
}

// overlayButtons draws the Rest and Keep of a suggestion, lit under the mouse.
func (w *workspace) overlayButtons(rows []string, rest, keep Rect) {
	for _, b := range []struct {
		at      Rect
		label   string
		resting color.Color
	}{{rest, " Rest ", theme.Lavender}, {keep, " Keep ", theme.Silver}} {
		s := w.pill(b.label, b.resting, highlight)
		if w.hovered(b.at) {
			s = w.pill(b.label, theme.Bright, theme.Purple)
		}
		w.put(rows, b.at.Y, b.at.X, s)
	}
}

// ── the bell ─────────────────────────────────────────────────────────

// bellLabel is the bell of the tab bar with what is in the inbox.
func (w *workspace) bellLabel() string {
	if n := len(w.inbox); n > 0 {
		return fmt.Sprintf(" %s%s%d ", w.icons.inbox, w.icons.envelopeGap, n)
	}
	return "  " + w.icons.inbox + "  " // centered, with round ends or square
}

// bellRect is where the bell is: at the end of the tab bar, always. It is empty
// when the screen is too narrow for it.
func (w *workspace) bellRect() Rect {
	t := w.layout().tabs
	n := ansi.StringWidth(w.bellLabel())
	if t.W < 40 {
		return Rect{}
	}
	return Rect{X: t.X + t.W - 1 - n, Y: t.Y, W: n, H: 1}
}

func (w *workspace) overlayBell(rows []string) {
	b := w.bellRect()
	if b.W == 0 {
		return
	}
	// No fill behind it: its color alone tells what there is.
	var ink color.Color = theme.Muted
	switch {
	case len(w.inbox) > 0 && w.bannerFrame < bannerFrames && w.banner != nil && w.banner.idle == nil && w.bannerFrame%2 == 1:
		ink = theme.Pink // it rings, for news only
	case w.hovered(b):
		ink = theme.Pink
	case len(w.inbox) > 0:
		ink = theme.Amber
	case w.inboxOpen:
		ink = theme.Pink
	}
	w.put(rows, b.Y, b.X, paint(ink).Bold(ink != theme.Muted).Render(w.bellLabel()))
}

// ── the balloon ──────────────────────────────────────────────────────

// bar is the places of the balloon: all of it, the count of what else is in the
// inbox, the ×, and the Rest and Keep of a suggestion.
type bar struct{ whole, more, cross, rest, keep Rect }

func (w *workspace) bannerAt() (b bar) {
	bell := w.bellRect()
	a := w.layout()
	width := min(44, max(w.width, 0)/2)
	if w.banner == nil || w.dialog != nil || w.help || w.limboOpen || w.editing() || bell.W == 0 || width < 30 ||
		a.status.Y-a.tabs.Y < balloonH+4 {
		return b
	}
	behind := (bannerFrames - min(w.bannerFrame, bannerFrames)) * (width/bannerFrames + 1)
	b.whole = Rect{X: bell.X + bell.W - width + behind, Y: a.tabs.Y + 1, W: width, H: balloonH}
	if b.whole.X >= max(w.width, 0) {
		return bar{}
	}
	b.cross = headerButton(b.whole)
	if n := len(w.inbox) - 1; n > 0 {
		label := fmt.Sprintf(" +%d more ", n)
		b.more = Rect{X: b.whole.X + b.whole.W - 1 - len(label), Y: b.whole.Y + 2, W: len(label), H: 1}
	}
	if w.banner.idle != nil {
		// The buttons take the second line, and the count goes up beside the ×.
		b.rest, b.keep = suggestButtons(Rect{X: b.whole.X + 1, Y: b.whole.Y + 1, W: b.whole.W - 2, H: 2})
		if b.more.W > 0 {
			b.more.X, b.more.Y = b.cross.X-b.more.W, b.cross.Y
		}
	}
	return b
}

func (w *workspace) overlayBanner(rows []string) {
	b := w.bannerAt()
	if b.whole.W == 0 {
		return
	}
	n, r := w.banner, b.whole
	side := paint(accent(n)).Render("▎")
	room, wide := max(r.W-8-closeWidth, 0), max(r.W-8-b.more.W, 0)
	if n.idle != nil {
		room, wide = max(room-b.more.W, 0), detailRoom(Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: 2})
	}
	head, detail := w.noteText(n, paint(theme.Bright).Bold(true), room, wide)
	w.overlay(rows, r, []string{
		" " + side + " " + w.glyph(n) + " " + head,
		" " + side + "   " + paint(theme.Gray).Render(ansi.Truncate(detail, wide, "…")),
	})
	if n.idle != nil {
		w.overlayButtons(rows, b.rest, b.keep)
	}
	cross := paint(theme.Muted)
	if w.hovered(b.cross) {
		cross = paint(theme.Red).Bold(true)
	}
	w.put(rows, b.cross.Y, b.cross.X, cross.Render(w.icons.closeLabel()))
	if b.more.W > 0 {
		more := paint(theme.Muted)
		if w.hovered(b.more) {
			more = paint(theme.Pink).Bold(true)
		}
		w.put(rows, b.more.Y, b.more.X, more.Render(fmt.Sprintf(" +%d more ", len(w.inbox)-1)))
	}
	// A tail points to the bell, and the line along the bottom shortens with the
	// time left.
	bell := w.bellRect()
	w.put(rows, r.Y, bell.X+bell.W/2, paint(theme.Lavender).Render("▲"))
	inner := r.W - 2
	left := min(max(int(int64(inner)*int64(w.bannerLeft)/int64(bannerFor)), 0), inner)
	w.put(rows, r.Y+r.H-1, r.X+1,
		paint(theme.Lavender).Render(strings.Repeat("━", left))+paint(theme.Muted).Render(strings.Repeat("─", inner-left)))
}

// put draws s over row y from column x.
func (w *workspace) put(rows []string, y, x int, s string) {
	if y >= 0 && y < len(rows) && x >= 0 {
		after := ansi.TruncateLeft(rows[y], x+ansi.StringWidth(s), "")
		rows[y] = fit(ansi.Truncate(rows[y], x, "")+ansi.ResetStyle+s+ansi.ResetStyle+after, w.width, 1)
	}
}

// ── the inbox ────────────────────────────────────────────────────────

// inboxRect is where the inbox opens: under the bell, at the right, down to the
// status line. It is empty when the screen is too small.
func (w *workspace) inboxRect() Rect {
	a := w.layout()
	width := min(inboxWidth, max(w.width, 0)/2)
	y := a.tabs.Y + 1
	if width < inboxMin || a.status.Y-y < 8 {
		return Rect{}
	}
	return Rect{X: max(w.width, 0) - width - 1, Y: y, W: width, H: a.status.Y - y}
}

// listed is the inbox from the newest.
func (w *workspace) listed() []*note {
	l := slices.Clone(w.inbox)
	slices.Reverse(l)
	return l
}

// entries are the notes in sight in the inbox, each with its place: under the
// header and its rule, three lines each.
func (w *workspace) entries() (list []*note, places []Rect) {
	r := w.inboxRect()
	if r.W == 0 {
		return nil, nil
	}
	all := w.listed()
	room := max((r.H-4)/noteRows, 0)
	first := min(w.inboxTop, max(len(all)-1, 0))
	for i, n := range all[first:min(first+room, len(all))] {
		list = append(list, n)
		places = append(places, Rect{X: r.X + 1, Y: r.Y + 3 + i*noteRows, W: r.W - 2, H: noteRows})
	}
	return list, places
}

// inboxButtons are the × that closes the inbox and the button that clears it.
func inboxButtons(r Rect) (shut, wipe Rect) {
	shut = headerButton(r)
	const label = " clear all "
	return shut, Rect{X: shut.X - len(label), Y: shut.Y, W: len(label), H: 1}
}

// entryCross is the × of an entry.
func entryCross(at Rect) Rect { return Rect{X: at.X + at.W - closeWidth, Y: at.Y, W: closeWidth, H: 1} }

func (w *workspace) openInbox() {
	if w.inboxRect().W == 0 {
		w.note = "the screen is too small for the notifications"
		return
	}
	w.inboxOpen, w.inboxTop, w.inboxSel, w.inboxKeyed, w.banner = true, 0, 0, false, nil
	w.limboOpen = false // one list at a time
}

func (w *workspace) overlayInbox(rows []string) {
	r := w.inboxRect()
	if !w.inboxOpen || r.W == 0 {
		return
	}
	title := " " + w.icons.inbox + w.icons.envelopeGap + paint(theme.Bright).Bold(true).Render("Notifications")
	if n := len(w.inbox); n > 0 {
		title += " " + paint(theme.Amber).Bold(true).Render(fmt.Sprint(n))
	}
	content := []string{title, " " + paint(theme.Muted).Render(strings.Repeat("─", r.W-4))}
	list, places := w.entries()
	room := max(r.W-8-closeWidth-5, 0)
	for i, n := range list {
		side := paint(accent(n)).Render("▎")
		head := paint(theme.Bright).Bold(true)
		picked := w.picked(i, places[i])
		if picked {
			head = paint(theme.Pink).Bold(true)
		}
		wide := max(r.W-8, 0)
		if n.idle != nil {
			wide = detailRoom(places[i])
		}
		headline, detail := w.noteText(n, head, room, wide)
		rows := []string{
			" " + side + " " + w.glyph(n) + " " + headline,
			" " + side + "   " + paint(theme.Gray).Render(ansi.Truncate(detail, wide, "…")),
		}
		content = append(content, append(rows, "")...)
	}
	if len(w.inbox) == 0 {
		content = append(content, "", "   "+paint(theme.Muted).Render("You are all caught up."),
			"   "+paint(theme.Muted).Render("Agents that need you show up here."))
	}
	for len(content) < r.H-2 {
		content = append(content, "")
	}
	if hidden := len(w.inbox) - w.inboxTop - len(list); hidden > 0 {
		content[r.H-3] = "   " + paint(theme.Muted).Render(fmt.Sprintf("↓ %d more · ↑↓ enter x", hidden))
	}
	w.overlay(rows, r, content[:r.H-2])
	shut, wipe := inboxButtons(r)
	cross, label := paint(theme.Muted), paint(theme.Gray)
	if w.hovered(shut) {
		cross = paint(theme.Red).Bold(true)
	}
	if w.hovered(wipe) {
		label = paint(theme.Pink).Bold(true)
	}
	if len(w.inbox) > 0 {
		w.put(rows, wipe.Y, wipe.X, label.Render(" clear all "))
	}
	w.put(rows, shut.Y, shut.X, cross.Render(w.icons.closeLabel()))
	for i, n := range list {
		x := entryCross(places[i])
		c := paint(theme.Muted)
		if w.hovered(x) {
			c = paint(theme.Red).Bold(true)
		}
		age := paint(theme.Muted).Render(ago(time.Since(n.at)))
		w.put(rows, x.Y, x.X-ansi.StringWidth(age)-1, age)
		w.put(rows, x.Y, x.X, c.Render(w.icons.closeLabel()))
		if n.idle != nil {
			rest, keep := suggestButtons(places[i])
			w.overlayButtons(rows, rest, keep)
		}
	}
}

// ouijaKey reports whether k is a key of ouija itself, the ones that work from a
// terminal too: Ctrl+Q and the Alt+Shift chords. The inbox does not hold on to
// them, and closes to let them through. Alt+Shift+I is its own.
func ouijaKey(k tea.KeyPressMsg) bool {
	k.Mod &^= lockMods
	s := k.Keystroke()
	return s == "ctrl+q" || strings.HasPrefix(s, "alt+shift+") && s != "alt+shift+i"
}

// inboxKey takes the keys while the inbox is open. On a suggestion, o rests its
// tab, and x, which takes it away, keeps it.
func (w *workspace) inboxKey(msg tea.KeyPressMsg) tea.Cmd {
	all := w.listed()
	switch msg.String() {
	case "esc", "i", "q", "alt+shift+i":
		w.inboxOpen = false
	case "c":
		w.clearInbox()
	case "o":
		if w.inboxSel < len(all) && all[w.inboxSel].idle != nil {
			w.restIdle(all[w.inboxSel])
			w.pick(w.inboxSel)
		}
	case "up", "k":
		w.pick(w.inboxSel - 1)
	case "down", "j":
		w.pick(w.inboxSel + 1)
	case "enter":
		if w.inboxSel < len(all) {
			w.inboxOpen = false
			w.openNote(all[w.inboxSel])
		}
	case "x", "delete", "backspace":
		if w.inboxSel < len(all) {
			w.dismiss(all[w.inboxSel])
			w.pick(w.inboxSel)
		}
	}
	return nil
}

// picked reports whether the i-th entry in sight stands out: the mouse is on it,
// or a key picked it.
func (w *workspace) picked(i int, at Rect) bool {
	return w.hovered(at) || w.inboxKeyed && w.inboxTop+i == w.inboxSel
}

// pick moves the entry the keys act on, and scrolls to keep it in sight.
func (w *workspace) pick(to int) {
	w.inboxKeyed = true
	room := max((w.inboxRect().H-4)/noteRows, 1)
	w.inboxSel = max(min(to, len(w.inbox)-1), 0)
	w.inboxTop = max(min(w.inboxTop, w.inboxSel), w.inboxSel-room+1)
	w.inboxTop = max(min(w.inboxTop, len(w.inbox)-1), 0)
}

// ── the mouse ────────────────────────────────────────────────────────

// noticeMouse takes the mouse messages for the bell, the balloon and the inbox,
// and reports whether the message was for them. The mouse is theirs only where
// they are, and while the inbox is open, a click away from it closes it. The
// release of a click they took is theirs; any other, such as the end of a drag
// that began in a terminal, goes on to where the drag is.
func (w *workspace) noticeMouse(msg tea.MouseMsg) bool {
	if _, release := msg.(tea.MouseReleaseMsg); release {
		held := w.noticeHeld
		w.noticeHeld = false
		return held
	}
	took := w.noticeClick(msg)
	if _, click := msg.(tea.MouseClickMsg); click && took {
		w.noticeHeld = true
	}
	return took
}

func (w *workspace) noticeClick(msg tea.MouseMsg) bool {
	m := msg.Mouse()
	_, click := msg.(tea.MouseClickMsg)
	_, wheel := msg.(tea.MouseWheelMsg)
	if bell := w.bellRect(); click && m.Button == tea.MouseLeft && bell.Has(m.X, m.Y) {
		if w.inboxOpen {
			w.inboxOpen = false
		} else {
			w.openInbox()
		}
		return true
	}
	if w.inboxOpen {
		r := w.inboxRect()
		switch {
		case r.W == 0:
			w.inboxOpen = false
			return false
		case wheel && r.Has(m.X, m.Y):
			if m.Button == tea.MouseWheelUp {
				w.inboxTop = max(w.inboxTop-1, 0)
			} else {
				w.inboxTop = max(min(w.inboxTop+1, len(w.inbox)-1), 0)
			}
			return true
		case !click:
			return false
		case !r.Has(m.X, m.Y):
			w.inboxOpen = false
			// On what takes the user somewhere it goes on, the moon included.
			return !w.pastList(m)
		}
		shut, wipe := inboxButtons(r)
		if m.Button == tea.MouseLeft && shut.Has(m.X, m.Y) {
			w.inboxOpen = false
		} else if m.Button == tea.MouseLeft && wipe.Has(m.X, m.Y) && len(w.inbox) > 0 {
			w.clearInbox()
		}
		list, places := w.entries()
		for i, at := range places {
			if !at.Has(m.X, m.Y) {
				continue
			}
			rest, keep := suggestButtons(at)
			idle := list[i].idle != nil
			switch {
			case m.Button == tea.MouseRight || m.Button == tea.MouseLeft && entryCross(at).Has(m.X, m.Y):
				w.dismiss(list[i])
			case m.Button == tea.MouseLeft && idle && rest.Has(m.X, m.Y):
				w.restIdle(list[i])
			case m.Button == tea.MouseLeft && idle && keep.Has(m.X, m.Y):
				w.dismiss(list[i])
			case m.Button == tea.MouseLeft:
				w.inboxOpen = false
				w.openNote(list[i])
			}
		}
		return true
	}
	b := w.bannerAt()
	if !click || b.whole.W == 0 || w.bannerFrame < bannerFrames || !b.whole.Has(m.X, m.Y) {
		return false
	}
	switch {
	case m.Button == tea.MouseRight || m.Button == tea.MouseLeft && b.cross.Has(m.X, m.Y):
		w.banner = nil
	case m.Button == tea.MouseLeft && b.more.W > 0 && b.more.Has(m.X, m.Y):
		w.openInbox()
	case m.Button == tea.MouseLeft && b.rest.Has(m.X, m.Y):
		w.restIdle(w.banner)
	case m.Button == tea.MouseLeft && b.keep.Has(m.X, m.Y):
		w.dismiss(w.banner)
	case m.Button == tea.MouseLeft:
		w.openNote(w.banner)
	}
	return true
}

// noticeHand reports whether the cell at x, y is clicked on in the bell, the
// balloon or the inbox.
func (w *workspace) noticeHand(x, y int) bool {
	if w.bellRect().Has(x, y) {
		return true
	}
	if w.inboxOpen {
		r := w.inboxRect()
		shut, wipe := inboxButtons(r)
		if shut.Has(x, y) || len(w.inbox) > 0 && wipe.Has(x, y) {
			return true
		}
		_, places := w.entries()
		return slices.ContainsFunc(places, func(at Rect) bool { return at.Has(x, y) })
	}
	b := w.bannerAt()
	return b.whole.W > 0 && w.bannerFrame >= bannerFrames && b.whole.Has(x, y)
}
