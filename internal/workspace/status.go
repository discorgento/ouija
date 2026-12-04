// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"math/bits"
	"regexp"
	"slices"
	"strings"
	"time"
)

// state is what an agent is doing, from the least to the most worth showing: a
// tab shows the highest one inside it.
type state int

const (
	stateRunning state = iota // it runs, and ouija cannot tell more yet
	stateIdle                 // its screen is quiet
	stateWorking              // it is generating or running tools
	stateDone                 // it stopped working, and the user has not been back
	stateFailed               // its last message is an error
	stateWaiting              // it needs an approval or an answer
)

const (
	// readEvery is how often the agents' screens are read, and how long a
	// frame of the spinner lasts.
	readEvery = 200 * time.Millisecond
	// settle is how long a new state has to hold before an agent stops being
	// shown as working: between two steps its screen may look idle.
	settle = time.Second

	// A screen that moves by itself shows an agent at work. It starts to count
	// after warmup reads, so that an agent drawing itself does not; it takes
	// burst changes in a row to begin, and goes on while lively of the last
	// recent reads changed, more than a clock on the screen would.
	warmup = 15
	burst  = 3
	recent = 10
	lively = 3
	// headerLines are the lines at the top of a screen whose changes do not
	// count: a bar there, of tabs or titles, moves with no work being done in
	// this terminal.
	headerLines = 3
)

// activity is what is known about how an agent's screen moves.
type activity struct {
	screen  string // as last read
	changes uint   // a bit for each read, set if the screen had changed
	reads   int    // up to warmup
	moving  bool
	touched bool // the user typed into it since the last read
}

// busy reports whether the screen moves by itself. What follows the user's own
// typing does not count, and changes nothing.
func (a *activity) busy(screen []string) bool {
	if len(screen) > headerLines {
		screen = screen[headerLines:]
	}
	text := strings.Join(screen, "\n")
	changed := text != a.screen
	a.screen = text
	switch {
	case a.reads < warmup:
		a.reads++
		a.touched = false
	case a.touched:
		a.touched = false
	default:
		a.changes <<= 1
		if changed {
			a.changes |= 1
		}
		const last, window = 1<<burst - 1, 1<<recent - 1
		a.moving = a.changes&last == last || a.moving && bits.OnesCount(a.changes&window) >= lively
	}
	return a.moving
}

// rules are the phrases that tell a state on a screen. Only its last lines are
// matched, so that what an agent printed earlier does not count.
type rules struct {
	lines                  int // how many, up to the last one with text
	waiting, working, idle []*regexp.Regexp
	// A failure is told by the last line that starts a message, so that an
	// error the agent got over does not count.
	message, failed *regexp.Regexp
}

// screenRules are the same for every agent. Whatever they miss still shows in
// how the screen moves; see activity. They are not yet checked against captured
// screens.
var screenRules = rules{
	lines: 15,
	waiting: patterns(
		`[❯›]\s*\d\. Yes`, // an approval, or the question to trust a folder
		`Enter to (select|confirm) ·`,
		`Permission required`,
		`Allow once\s+Allow always`,
		`(?i)[(\[]y/n[)\]]\s*[?:]?\s*$`,
	),
	working: patterns(`(^\s*|\(|· )esc to interrupt`, `\besc (again to )?interrupt\b`),
	idle:    patterns(`^\s*\? for shortcuts`),
	message: regexp.MustCompile(`^\s*[●⏺⎿•■]`),
	failed:  regexp.MustCompile(`^\s*[●⏺⎿•■]\s*(API Error\b|Error:|stream error\b)`),
}

func patterns(exprs ...string) (all []*regexp.Regexp) {
	for _, e := range exprs {
		all = append(all, regexp.MustCompile(e))
	}
	return all
}

// detect is what the phrases on an agent's screen say it does. The screen is
// untrusted: it is only matched.
func detect(screen []string) state {
	r := screenRules
	end := len(screen)
	for end > 0 && strings.TrimSpace(screen[end-1]) == "" {
		end--
	}
	last := screen[max(end-r.lines, 0):end]
	matches := func(patterns []*regexp.Regexp) bool {
		return slices.ContainsFunc(patterns, func(p *regexp.Regexp) bool {
			return slices.ContainsFunc(last, p.MatchString)
		})
	}
	switch {
	case matches(r.waiting):
		return stateWaiting
	case matches(r.working):
		return stateWorking
	case r.lastFailed(last):
		return stateFailed
	case matches(r.idle):
		return stateIdle
	}
	return stateRunning
}

// lastFailed reports whether the last message on those lines is an error.
func (r rules) lastFailed(lines []string) bool {
	if r.failed == nil {
		return false
	}
	for _, line := range slices.Backward(lines) {
		if r.message.MatchString(line) {
			return r.failed.MatchString(line)
		}
	}
	return false
}

// see is what t does, judging by the phrases on its screen and by how it moves.
func (t *terminal) see(screen []string) state {
	said, moving := detect(screen), t.activity.busy(screen)
	switch {
	// A screen may move for other reasons, such as what another window of the
	// same agent is doing: it tells of work only after the user asked for some.
	case moving && t.asked && said < stateWorking:
		return stateWorking
	case said == stateRunning && t.activity.reads >= warmup:
		return stateIdle
	}
	return said
}

// observe takes note of the state seen at now. Leaving "working" takes a state
// that holds; every other change shows at once, and so does "waiting". It
// returns the news to tell the user, stateDone, stateFailed or stateWaiting, or
// else stateRunning.
func (t *terminal) observe(seen state, now time.Time) (news state) {
	was := t.state
	switch {
	case seen == t.state || t.state != stateWorking || seen == stateWaiting:
		t.state, t.since = seen, time.Time{}
	case t.since.IsZero() || seen != t.next:
		t.next, t.since = seen, now
	case now.Sub(t.since) >= settle:
		t.state, t.since = seen, time.Time{}
	}
	switch {
	case t.state == was:
	case t.state == stateWaiting || t.state == stateFailed:
		t.done = false
		return t.state
	case t.state == stateWorking:
		t.done = false
	case was == stateWorking && t.asked:
		t.done, t.asked = true, false
		return stateDone
	}
	return stateRunning
}

// shown is the state to draw: "done" stays until the user is back, unless the
// agent has something newer to say.
func (t *terminal) shown() state {
	if t.done && t.state < stateWorking {
		return stateDone
	}
	return t.state
}

// forget drops what was known about the state.
func (t *terminal) forget() {
	t.state, t.since, t.done, t.activity = stateRunning, time.Time{}, false, activity{}
	t.draft, t.task, t.asked = nil, "", false
}
