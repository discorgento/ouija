// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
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
	// footerLines are the same at the bottom: a status line there, with a clock,
	// a cost or a count of tokens, goes on changing once the work is done. An
	// agent at work moves above it, where it draws its answer and its spinner.
	footerLines = 3
	// minBody is how many lines must be left between them for the footer to
	// be left out: on a screen as small as that, every line counts.
	minBody = 8
	// callHush is how many reads after the user typed a bell or a notification
	// is not taken for a call: about a second.
	callHush = 5
	// staleReads is how long, a minute, an agent that says it works may show no
	// sign of it before its screen is read again.
	staleReads = 300
)

// activity is what is known about how an agent's screen moves.
type activity struct {
	screen  string // as last read
	changes uint   // a bit for each read, set if the screen had changed
	reads   int    // up to warmup
	moving  bool
	touched bool     // the user typed into it since the last read
	rows    []string // the screen as last read, kept only while debugging
	// called is set when the agent calls for the user, with a bell or a
	// notification, and cleared when the user types into it: a call says the
	// work is over, or waits on the user, whatever moves on the screen after it.
	called bool
	// hush is how many reads more a call is not heard: one that comes right
	// after the user typed is a program refusing a key, not the end of the work.
	hush int
	// still counts the reads with no sign of work, while the agent says it works.
	still int
}

// busy reports whether the screen moves by itself. What follows the user's own
// typing does not count, and changes nothing.
func (a *activity) busy(screen []string) bool {
	if len(screen) >= headerLines+footerLines+minBody {
		screen = screen[headerLines : len(screen)-footerLines]
	} else if len(screen) > headerLines {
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
	last := r.tail(screen)
	matches := func(patterns []*regexp.Regexp) bool { return anyLine(patterns, last) }
	// A question asks from below the work: one above the line that says the
	// agent works is in what it printed, such as a command or a diff that
	// quotes it.
	asking := last
	for i := len(last) - 1; i >= 0; i-- {
		if anyLine(r.working, last[i:i+1]) {
			asking = last[i+1:]
			break
		}
	}
	switch {
	case anyLine(r.waiting, asking):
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

// titleSpins reports whether a title starts with a braille spinner frame, which is
// how agents show that they work in the title of the terminal.
func titleSpins(title string) bool {
	for i, r := range title {
		if i >= 8 { // the first few characters: a frame comes before the name
			break
		}
		if r >= 0x2800 && r <= 0x28FF {
			return true
		}
	}
	return false
}

// tail is the last lines of a screen that are matched, up to the last one with
// text.
func (r rules) tail(screen []string) []string {
	end := len(screen)
	for end > 0 && strings.TrimSpace(screen[end-1]) == "" {
		end--
	}
	return screen[max(end-r.lines, 0):end]
}

// anyLine reports whether one of the patterns matches one of the lines.
func anyLine(patterns []*regexp.Regexp, lines []string) bool {
	return slices.ContainsFunc(patterns, func(p *regexp.Regexp) bool {
		return slices.ContainsFunc(lines, p.MatchString)
	})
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
	if debugState {
		t.debugState(screen, said, moving)
	}
	switch {
	// The agent said it itself, with `ouija status` from its hooks: nothing is
	// surer. Its screen is not read then: a phrase there may be in what it
	// printed, such as an approval quoted in a diff, and its hooks tell of
	// approvals themselves.
	case t.saying && !t.saidStale(moving):
		if t.said == stateWorking {
			t.asked = true // work it was given, even if not through ouija
		}
		return t.said
	// An agent that animates its title, or sets its progress, says by it that it
	// works: the same on every system, in every terminal, for every agent that
	// does it. Once it stops, the screen tells again, as for any agent.
	case said < stateWorking && (titleSpins(t.title) || t.progress):
		t.activity.called = false // at work again: an earlier call is over
		return stateWorking
	// It called for the user: done, or waiting on them, though its screen may
	// go on moving with a clock or a count until they come.
	case said < stateWorking && t.activity.called:
		return stateIdle
	// A screen may move for other reasons, such as what another window of the
	// same agent is doing: it tells of work only after the user asked for some.
	case moving && t.asked && said < stateWorking:
		return stateWorking
	case said == stateRunning && t.activity.reads >= warmup:
		return stateIdle
	}
	return said
}

// saidStale reports whether the agent said it works but has shown no sign of
// it for staleReads: no motion on its screen, no spinner in its title, no
// progress. It may have stopped without saying so, or be gone; what it said is
// then forgotten, and its screen tells again.
func (t *terminal) saidStale(moving bool) bool {
	if t.said != stateWorking || moving || titleSpins(t.title) || t.progress {
		t.activity.still = 0
		return false
	}
	t.activity.still++
	if t.activity.still < staleReads {
		return false
	}
	t.activity.still = 0
	t.interrupted()
	return true
}

// debugState is set with OUIJA_DEBUG_STATE: each read of an agent's screen is
// logged next to the saved workspace, with the numbers of the rows that
// changed and what was decided, never the text, to see what keeps an agent
// "working" after it has finished.
var debugState = os.Getenv("OUIJA_DEBUG_STATE") != ""

func (t *terminal) debugState(screen []string, said state, moving bool) {
	var changed []int
	for i, row := range screen {
		if i >= len(t.activity.rows) || t.activity.rows[i] != row {
			changed = append(changed, i)
		}
	}
	t.activity.rows = slices.Clone(screen)
	base := statePath()
	if base == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(base), 0o700)
	f, err := os.OpenFile(filepath.Join(filepath.Dir(base), "state-debug.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s rows=%d said=%d moving=%t asked=%t spins=%t progress=%t called=%t state=%d changed=%v\n",
		time.Now().Format("15:04:05.000"), t.command, len(screen), said, moving, t.asked,
		titleSpins(t.title), t.progress, t.activity.called, t.state, changed)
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
	t.draft, t.task, t.asked, t.answeredBy = nil, "", false, ""
	t.title, t.progress, t.said, t.saying = "", false, 0, false
}
