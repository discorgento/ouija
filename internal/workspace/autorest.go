// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"slices"
	"time"
)

// A tab left out of sight long enough, its agents quiet and with no news of
// theirs in the inbox, may as well rest in Limbo: ouija asks the user once it
// has been so for restAfter. A tab the user chose to keep is not asked about
// again until the next visit.

// restSteps are the choices of restAfter, in the order they go round; 0 is off.
var restSteps = []time.Duration{0, time.Hour, 2 * time.Hour, 4 * time.Hour, 8 * time.Hour}

// restDefault is restAfter until the user picks another.
const restDefault = 2 * time.Hour

// cycleRestAfter moves restAfter d steps along restSteps, round at the ends.
func (w *workspace) cycleRestAfter(d int) {
	n := len(restSteps)
	i := max(slices.Index(restSteps, w.restAfter), 0)
	w.restAfter = restSteps[((i+d)%n+n)%n]
}

// restLabel is d as the setting says it: off, or the hours.
func restLabel(d time.Duration) string {
	if d == 0 {
		return "off"
	}
	return fmt.Sprintf("%dh", int(d.Hours()))
}

// restStep is the step of restSteps that label names, or restDefault when none
// does, as with a file saved before the setting was.
func restStep(label string) time.Duration {
	for _, d := range restSteps {
		if restLabel(d) == label {
			return d
		}
	}
	return restDefault
}

// markSeen notes that the tab in sight is seen at now, which ends its keeping.
// A tab with no clock yet, new, restored or invoked, starts it now.
func (w *workspace) markSeen(now time.Time) {
	if p := w.selected(); p != nil {
		t := p.current()
		t.seen, t.kept = now, false
	}
	for _, p := range w.projects {
		for _, t := range p.tabs {
			if t.seen.IsZero() {
				t.seen = now
			}
		}
	}
}

// restCandidate is a tab that ouija may ask to rest.
type restCandidate struct {
	project *project
	tab     *tab
}

// idleTabs lists the tabs that have been out of sight for restAfter, none while
// it is off, and that would lose nothing by resting.
func (w *workspace) idleTabs(now time.Time) (idle []restCandidate) {
	if w.restAfter == 0 {
		return nil
	}
	for _, p := range w.projects {
		for i, t := range p.tabs {
			if w.idle(p, i, now) {
				idle = append(idle, restCandidate{project: p, tab: t})
			}
		}
	}
	return idle
}

// idle reports whether p's tab i is one of idleTabs: out of sight since long
// enough, not kept, able to rest, and with no agent of its working, waiting for
// the user or with news for them.
func (w *workspace) idle(p *project, i int, now time.Time) bool {
	t := p.tabs[i]
	switch {
	case p == w.selected() && i == p.active: // in sight
		return false
	case t.kept || t.seen.IsZero() || now.Sub(t.seen) < w.restAfter:
		return false
	case w.restBlock(p, i) != "":
		return false
	}
	busy := slices.ContainsFunc(t.terms, func(term *terminal) bool {
		return isAgent(term) && (term.shown() == stateWorking || term.shown() == stateWaiting)
	})
	told := slices.ContainsFunc(w.inbox, func(n *note) bool {
		return n.from != nil && slices.Contains(t.terms, n.from)
	})
	return !busy && !told
}
