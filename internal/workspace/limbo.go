// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
)

// A tab whose terminals all run agents can be laid to rest in Limbo: its
// terminals end, and what they took is free again. It waits there, from one run
// to the next, to be invoked back in its place, its agents in the conversations
// they were in. Unlike a closed tab, it stays until the user forgets it.

// resting is a tab in Limbo: what it ran, where it was, and since when.
type resting struct {
	project *project // it may have gone with its last tab
	at      int
	since   time.Time
	tab     savedTab
}

// restName is what Limbo calls the tab: the name the user gave it, or else the
// name given to its focused terminal, or else the agent of that terminal, or
// else its folder.
func restName(r resting) string {
	folder := ""
	if f := r.tab.Focus; f >= 0 && f < len(r.tab.Folders) {
		folder = filepath.Base(r.tab.Folders[f])
	}
	return cleanTitle(cmp.Or(r.tab.Name, restTitle(r), restAgent(r), folder))
}

// restTitle is the name the user gave the focused terminal of the tab, or "".
func restTitle(r resting) string {
	if f := r.tab.Focus; f >= 0 && f < len(r.tab.Titles) {
		return cleanTitle(r.tab.Titles[f])
	}
	return ""
}

// restAgent is the agent of the focused terminal of the tab, or "".
func restAgent(r resting) string {
	if f := r.tab.Focus; f >= 0 && f < len(r.tab.Agents) {
		return cleanTitle(r.tab.Agents[f].Name)
	}
	return ""
}

// restBlock is why p's tab i cannot rest, as the menu says it, or "" when it
// can. A pinned tab stays on the bar, and only agents that can be started again
// in their conversations rest: anything else would be lost.
func (w *workspace) restBlock(p *project, i int) string {
	t := p.tabs[i]
	if t.pinned {
		return "pinned: unpin it first"
	}
	k := slices.IndexFunc(t.terms, func(term *terminal) bool { return agentOf(term).Name == "" })
	if k < 0 {
		return ""
	}
	// The terminal is tagged as the agents list tags it.
	term, tag := t.terms[k], fmt.Sprintf("#%d", i+1)
	if len(t.terms) > 1 {
		tag += fmt.Sprintf("[%d]", k+1)
	}
	switch {
	case isAgent(term):
		return tag + " cannot be resumed"
	case term.command == "" || term.command == filepath.Base(w.shell[0]):
		return tag + " runs a shell"
	}
	return tag + " runs " + w.termName(term)
}

// busyAgent reports whether t runs an agent that works or waits for the user:
// resting its tab, or a restart, would stop it.
func busyAgent(t *terminal) bool {
	return isAgent(t) && (t.shown() == stateWorking || t.shown() == stateWaiting)
}

// askRest lays p's tab i to rest, asking first while one of its agents works or
// waits for the user. A tab that cannot rest stays, and the status line says why.
func (w *workspace) askRest(p *project, i int) {
	t := p.tabs[i]
	switch block := w.restBlock(p, i); {
	case t.pinned:
		w.note = "Pinned tabs stay on the bar: unpin it first."
		return
	case block != "":
		w.note = "Only agents rest in Limbo: " + block + "."
		return
	}
	k := slices.IndexFunc(t.terms, busyAgent)
	if k < 0 {
		w.rest(p, i)
		return
	}
	busy, doing := t.terms[k], "working"
	if busy.shown() == stateWaiting {
		doing = "waiting"
	}
	w.dialog = &dialog{
		title:  fmt.Sprintf("Rest tab %d (%s)?", i+1, w.tabName(t)),
		body:   []string{fmt.Sprintf("%s is %s: resting stops it.", w.termName(busy), doing), "Its conversation is kept."},
		action: "Rest",
		act:    func() tea.Cmd { w.rest(p, i); return nil },
	}
}

// rest lays p's tab i to rest at once: its terminals end, and it waits in Limbo
// to be invoked back where it was.
func (w *workspace) rest(p *project, i int) {
	// Where the agents are and which conversations they are in, as of now.
	w.locate()
	w.noteSessions(true)
	t := p.tabs[i]
	r := resting{project: p, at: i, since: time.Now(), tab: savedTabOf(t)}
	w.limbo = append(w.limbo, r)
	// What its agents told is no longer there to go to, nor is a question about it.
	// A reminder that came is kept, now about the tab at rest, for the user to read.
	for _, n := range slices.Clone(w.inbox) {
		switch {
		case n.remind == t:
			n.remind, n.atRest, n.rested, n.place = nil, true, r.since, p
		case n.idle == t || slices.Contains(t.terms, n.from):
			w.remove(n)
		}
	}
	w.dropTab(p, i)
	w.note = w.icons.limbo + " " + restName(r) + " rests in Limbo."
	w.moonFrame = moonFrames
}

// invoke brings back the tab at rest i, in its place, and goes into it. Its
// agents start again in the conversations they were in.
func (w *workspace) invoke(i int) {
	r := w.limbo[i]
	w.limbo = slices.Delete(w.limbo, i, i+1)
	w.note = restName(r) + " invoked from Limbo."
	// An agent left asleep, as another resumes its conversation, is said instead.
	t := w.bringBack(r.project, r.at, r.tab)
	// A reminder not read yet goes back to being about the tab on the bar.
	for _, n := range w.inbox {
		if t != nil && n.atRest && n.rested.Equal(r.since) {
			n.atRest, n.rested, n.remind, n.place = false, time.Time{}, t, r.project
		}
	}
}

// askForget asks before letting the tab at rest i go for good. The tab the keys
// act on stays in the list: the last one, if it was the one forgotten.
func (w *workspace) askForget(i int) {
	r := w.limbo[i]
	body := []string{"Its conversation stays with " + restAgent(r) + ", but ouija will not bring it back."}
	if r.tab.Note != "" {
		body = append(body, "Its liber page goes with it.")
	}
	w.dialog = &dialog{
		title:  "Forget " + restName(r) + "?",
		body:   body,
		action: "Forget",
		act: func() tea.Cmd {
			w.limbo = slices.Delete(w.limbo, i, i+1)
			w.limboSel = max(min(w.limboSel, len(w.limbo)-1), 0)
			return nil
		},
	}
}
