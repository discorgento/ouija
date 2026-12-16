// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"fmt"
	"image/color"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// The workspace's side of the flow, a POC. The user draws in its card
// (plugins/flow) the flows between the agents of a project: an arrow from one
// to another says that the answers of the first go to the second. With the
// project in autonomous mode, once an agent with arrows out of it finishes, its
// answer is typed into each agent they go to, as soon as that one is idle.
// The conversation says when to stop, not a count: an answer that ends with
// doneMark goes no further, and the flow ends once nothing more moves; one that
// ends with askMark stops the flow and tells the user, as does an agent giving
// the same answer twice in a row, going in circles. A message of the user's
// starts it again. It runs only with
// OUIJA_FLOW=1 in the workspace's environment.

const (
	flowEnv = "OUIJA_FLOW"
	// flowHead comes before an answer typed into an agent: ouija's words, never
	// another agent's, say where it is from.
	flowHead = "[ouija] You are %s; the answer of %s comes to you along the flow:\n\n"
	// flowPart tells an agent, once, its part in the flow: who it is, where
	// its answers go, and that ouija carries them, so it never tries to.
	flowPart = "[ouija] You are %s in a flow of agents the user drew in ouija. %s %s " +
		"%s " +
		"ouija carries every answer along the flow by itself: just answer, and never send messages to other agents or sessions yourself. " +
		"Decide by yourself all you reasonably can. Only for what nobody but the user can decide, ask it once, in as few questions as you can, " +
		"and end your answer with the line " + askMark + ": the flow stops until the user answers you. " +
		"Your answer always goes on to those after you, so put in it what they need to do. " +
		"Only when nothing is left for anyone to do, or you have nothing new to add, end your answer with the line " + doneMark + ": your answer then goes no further, so never write it under work for others. " +
		"For now, reply only: ok"
	// doneMark, on the last line of an answer, ends that answer's way: it goes
	// no further, and the flow ends once nothing more moves.
	doneMark = "[ouija] done"
	// askMark, on the last line of an answer, stops the flow until the user
	// answers.
	askMark = "[ouija] ask"
	// screenAnswer is how much of a screen goes on when the answer cannot be
	// read from the agent's conversation.
	screenAnswer = 30
	// flowShown is how long the last answer passing is shown.
	flowShown = 15 * time.Second
)

// flowPlan is the flow of a project: kept while the workspace runs, since
// the ids of the terminals change when they open again.
type flowPlan struct {
	on    bool
	flows map[string][]string // a terminal's id → those its answers go to
	// stopped says why the flow stopped, "" while it runs; a message of the
	// user's starts it again.
	stopped string
	said    map[string]string // a terminal's id → the last answer it passed on
	roles   map[string]string // a terminal's id → the role the user gave it
	history []plugins.Happening
	told    map[string]bool // a terminal's id → told its part since the mode came on
	// later and laterRoles are the restored drawing whose terminals are not
	// open yet: they come into flows and roles once they are.
	later      []laterFlow
	laterRoles map[*terminal]string
}

// maxHistory is how many happenings a flow keeps.
const maxHistory = 50

// note keeps a happening of the flow.
func (c *flowPlan) note(head, said string, needs bool) {
	c.history = append(c.history, plugins.Happening{At: time.Now(), Head: termsafe.Clean(head), Gist: gist(said), Needs: needs})
	if len(c.history) > maxHistory {
		c.history = slices.Delete(c.history, 0, len(c.history)-maxHistory)
	}
}

// gist is the first words of an answer, without the marks and the Markdown:
// for a question, the question.
func gist(text string) string {
	lines := strings.Split(text, "\n")
	pick := ""
	for _, l := range lines {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "›") || strings.HasPrefix(l, "❯") {
			continue // the prompt, read off a screen: what was asked, not answered
		}
		l = strings.TrimSpace(strings.TrimLeft(l, "#>*-•● "))
		l = strings.NewReplacer("**", "", "`", "", "__", "").Replace(l)
		if l == "" || strings.HasPrefix(strings.ToLower(l), "[ouija]") {
			continue
		}
		if pick == "" {
			pick = l
		}
		if strings.HasSuffix(l, "?") { // a question says more than what led to it
			pick = l
		}
	}
	return termsafe.Clean(pick)
}

// flowAnswer is an answer on its way to an agent.
type flowAnswer struct {
	from, text string
	part       bool // not an answer: the agent's part in the flow, told once
}

// flowOn reports whether the flow runs in this workspace.
func flowOn() bool { return os.Getenv(flowEnv) == "1" }

// FlowDir is where the flow's files are kept, "" with no place for them.
func FlowDir() string {
	base := statePath()
	if base == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(base), "flow")
}

// PaneID is the terminal of the workspace this process runs in, "" out of one.
func PaneID() string { return os.Getenv(paneEnv) }

// idPane is a pane that knows the id it gives in paneEnv.
type idPane interface{ ID() string }

func paneOf(t *terminal) string {
	if p, ok := t.pane.(idPane); ok {
		return p.ID()
	}
	return ""
}

var stateWords = map[state]string{
	stateRunning: "running", stateIdle: "idle", stateWorking: "working",
	stateDone: "done", stateFailed: "failed", stateWaiting: "waiting",
}

// spiritsOf are the agents open in p, with a name unique in it, and their
// terminals by id.
func (w *workspace) spiritsOf(p *project) (all []plugins.Spirit, byID map[string]*terminal) {
	byID = map[string]*terminal{}
	taken := map[string]int{}
	for _, tab := range p.tabs {
		for _, t := range tab.terms {
			id := paneOf(t)
			if id == "" || !isAgent(t) {
				continue
			}
			name := cmp.Or(t.name, w.termName(t))
			if len(tab.terms) == 1 && tab.title != "" {
				name = tab.title
			}
			name = strings.ReplaceAll(termsafe.Clean(name), " ", "-")
			key := strings.ToLower(name)
			if taken[key]++; taken[key] > 1 {
				name = fmt.Sprintf("%s-%d", name, taken[key])
			}
			role, chosen := p.flow.roles[id]
			doing := ""
			if t.shown() == stateWorking {
				doing = doingNow(t)
			}
			all = append(all, plugins.Spirit{ID: id, Name: name, Agent: t.command, State: stateWords[t.shown()],
				Flows: slices.Clone(p.flow.flows[id]), Waiting: len(t.flowIn), Role: role, Chosen: chosen, Doing: doing})
			byID[id] = t
		}
	}
	suggestRoles(all)
	return all, byID
}

// suggestRoles gives the agents the user gave no role one from the drawing:
// one that splits the work among two or more, or sends it to one that plans,
// plans; any other builds. Arrows back, as a loop's, do not count.
func suggestRoles(all []plugins.Spirit) {
	ids := map[string]bool{}
	for _, s := range all {
		ids[s.ID] = true
	}
	forward := map[string][]string{}
	seen, onWay := map[string]bool{}, map[string]bool{}
	var walk func(i int)
	walk = func(i int) {
		id := all[i].ID
		seen[id], onWay[id] = true, true
		for _, to := range all[i].Flows {
			if !ids[to] || onWay[to] {
				continue // gone, or an arrow back
			}
			forward[id] = append(forward[id], to)
			if !seen[to] {
				walk(slices.IndexFunc(all, func(s plugins.Spirit) bool { return s.ID == to }))
			}
		}
		onWay[id] = false
	}
	for i, s := range all {
		if !seen[s.ID] {
			walk(i)
		}
	}
	plans := map[string]bool{}
	var plansOf func(id string) bool
	plansOf = func(id string) bool {
		if v, ok := plans[id]; ok {
			return v
		}
		plans[id] = len(forward[id]) >= 2
		for _, to := range forward[id] {
			plans[id] = plans[id] || plansOf(to)
		}
		return plans[id]
	}
	for i := range all {
		if all[i].Chosen {
			continue
		}
		all[i].Role = plugins.RoleBuilds
		if plansOf(all[i].ID) {
			all[i].Role = plugins.RolePlans
		}
	}
}

// maxRole bounds a role in the user's own words, in characters.
const maxRole = 160

// roleWords tell an agent what its role asks of it.
var roleWords = map[string]string{
	plugins.RolePlans: "Your part is to plan: split the work for those your answers go to, and say clearly what each must do. " +
		"Do not write, edit or run any file yourself.",
	plugins.RoleBuilds: "Your part is to build: do the work that comes to you, write the code and run the tests, and say what you did.",
	plugins.RoleReviews: "Your part is to review what comes to you: say what is wrong or missing, and what to change. " +
		"Do not write the code yourself.",
	plugins.RoleTests: "Your part is to test what comes to you: write and run the tests, and say what passes and what fails, with the output. " +
		"Do not change the code under test.",
}

// flowTick starts a stopped flow again after a message of the user's, and types
// the answers waiting into the agents that are idle. It runs at each read of
// the screens.
func (w *workspace) flowTick() {
	if !flowOn() {
		return
	}
	for _, p := range w.projects {
		openLater(p) // a restored drawing, as its agents come up
		for _, t := range p.terms() {
			if t.wrote {
				if p.flow.stopped != "" && p.flow.on {
					p.flow.note("you wrote to "+w.termName(t), "the flow goes on", false)
				}
				t.wrote, t.fromFlow, p.flow.stopped = false, false, ""
			}
		}
		if !p.flow.on {
			continue
		}
		w.tellParts(p) // those that came up, or into the flow, since the mode came on
		spirits, byID := w.spiritsOf(p)
		w.relock(p, spirits, byID)
		for _, t := range p.terms() {
			if len(t.flowIn) > 0 && (!isAgent(t) || !restful(t)) {
				flowDebug("holding for %s: agent %t, state %s, draft %q, unseen %t, queued %q",
					paneOf(t), isAgent(t), stateWords[t.shown()], string(t.draft), t.unseen, t.queued)
			}
			if len(t.flowIn) == 0 || !isAgent(t) || !restful(t) || p.flow.stopped != "" && !t.flowIn[0].part {
				continue
			}
			if t.flowIn[0].part {
				t.flowIn = t.flowIn[1:]
				t.pane.Paste(partOf(p, spirits, paneOf(t)))
			} else {
				// The answers of all that feed it come together: while one of
				// them is still at work, they wait for it.
				if feederBusy(p, byID, paneOf(t)) {
					continue
				}
				var all []string
				for len(t.flowIn) > 0 && !t.flowIn[0].part {
					a := t.flowIn[0]
					t.flowIn = t.flowIn[1:]
					all = append(all, fmt.Sprintf(flowHead, nameOf(spirits, paneOf(t)), a.from)+a.text)
				}
				t.pane.Paste(strings.Join(all, "\n\n"))
				t.fromFlow = true
			}
			t.pane.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter})
			t.asked = true // its answer is news, and goes on along its own flows
		}
	}
}

// feederBusy reports whether an agent whose answers go to id is still at work.
func feederBusy(p *project, byID map[string]*terminal, id string) bool {
	for from, to := range p.flow.flows {
		if f := byID[from]; f != nil && from != id && slices.Contains(to, id) && f.shown() == stateWorking {
			return true
		}
	}
	return false
}

// restful reports whether an agent may be typed into: idle, with nothing of
// the user's on its prompt.
func restful(t *terminal) bool {
	s := t.shown()
	return (s == stateIdle || s == stateDone) && len(t.draft) == 0 && !t.unseen && t.queued == ""
}

// flowNews sends the answer of an agent that finished along its flows, and
// says what the news is now for the user: news itself, stateWaiting when they
// are needed (the agent asks them, or the flow goes in circles), or no news
// (stateRunning) when the agent only read its part.
func (w *workspace) flowNews(t *terminal, news state) state {
	if needed, quiet := w.flowAnswered(t, news); quiet {
		t.done = false // it is ready, it did no work: idle, and no bell
		return stateRunning
	} else if needed {
		return stateWaiting
	}
	return news
}

// flowAnswered is flowNews: needed says the user is, quiet that the answer
// only says the agent read its part.
func (w *workspace) flowAnswered(t *terminal, news state) (needed, quiet bool) {
	if news != stateRunning {
		flowDebug("news %s %s: %s", paneOf(t), t.command, stateWords[news])
	}
	if !flowOn() || news != stateDone {
		return false, false
	}
	p := w.projectOf(t)
	if p == nil || !p.flow.on || p.flow.stopped != "" {
		return false, false
	}
	spirits, byID := w.spiritsOf(p)
	name := nameOf(spirits, paneOf(t))
	text := w.lastAnswer(t)
	flowDebug("answer of %s: %q", name, text[:min(len(text), 80)])
	switch {
	case partRead(text): // it says it read its part: that goes nowhere
		return false, true
	case endsWith(text, askMark):
		p.flow.stopped = name + " asks you"
		p.flow.note(name+" asks you", text, true)
	case endsWith(text, doneMark) && t.fromFlow && namesNext(text, spirits, p.flow.flows[paneOf(t)]):
		// Done under work for those after it: the work goes on, without the mark.
		flowDebug("%s said done under work for others: it passes on", name)
		text = strings.TrimSpace(text[:strings.LastIndex(strings.ToLower(text), doneMark)])
	case endsWith(text, doneMark) && t.fromFlow:
		flowDebug("%s is done: its answer goes no further", name)
		w.sawPassing(name + " is done")
		p.flow.note(name+" is done", text, false)
		return false, false
	case endsWith(text, doneMark): // on the user's own message, the flow has not begun
		text = strings.TrimSpace(text[:strings.LastIndex(strings.ToLower(text), doneMark)])
	case text == p.flow.said[paneOf(t)]:
		p.flow.stopped = name + " said the same again: the flow goes in circles"
		p.flow.note(name+" said the same again", "the flow stopped: write to an agent to go on", true)
	case endsInQuestion(text):
		// A question with no mark is still one: what the others cannot answer
		// is the user's, and a question passed along is lost on the way.
		p.flow.stopped = name + " asks you"
		p.flow.note(name+" asks you", text, true)
	}
	if p.flow.stopped != "" {
		flowDebug("stopped: %s", p.flow.stopped)
		w.sawPassing(p.flow.stopped)
		return true, false
	}
	if len(p.flow.flows[paneOf(t)]) == 0 {
		p.flow.note(name+" answered you", text, true)
		return false, false
	}
	if p.flow.said == nil {
		p.flow.said = map[string]string{}
	}
	p.flow.said[paneOf(t)] = text
	var to []string
	for _, id := range p.flow.flows[paneOf(t)] {
		if next := byID[id]; next != nil {
			next.flowIn = append(next.flowIn, flowAnswer{from: name, text: text})
			to = append(to, nameOf(spirits, id))
		}
	}
	w.sawPassing(name + " → " + strings.Join(to, ", "))
	p.flow.note(name+" → "+strings.Join(to, ", "), text, false)
	return false, false
}

// partOf is what an agent is told of its part in p's flow.
func partOf(p *project, spirits []plugins.Spirit, id string) string {
	var to, from []string
	for _, s := range spirits {
		if slices.Contains(p.flow.flows[id], s.ID) {
			to = append(to, s.Name)
		}
		if slices.Contains(p.flow.flows[s.ID], id) {
			from = append(from, s.Name)
		}
	}
	out := "Your answers go to no one: they are for the user."
	if len(to) > 0 {
		out = "Your answers go to " + strings.Join(to, " and ") + "."
	}
	in := "The user writes to you."
	if len(from) > 0 {
		in = "The answers of " + strings.Join(from, " and ") + " come to you."
	}
	role := plugins.RoleBuilds
	if i := slices.IndexFunc(spirits, func(s plugins.Spirit) bool { return s.ID == id }); i >= 0 {
		role = spirits[i].Role
	}
	words, ok := roleWords[role]
	if !ok {
		words = "Your part, in the user's words: " + role
	}
	if w := writersAfter(p, spirits, id); len(w) > 1 {
		words += " " + fmt.Sprintf(splitWords, strings.Join(w, " and "))
	}
	return fmt.Sprintf(flowPart, nameOf(spirits, id), in, out, words)
}

// splitWords tell an agent whose answers set two or more to write at once
// how to keep them off each other's files.
const splitWords = "%s get your answer at the same time and write in the same folder: " +
	"give each its own files, and say which, so no two of them write the same file."

// writersAfter names those id's answers go to that may write files: two or
// more of them work at once, in the same folder.
func writersAfter(p *project, spirits []plugins.Spirit, id string) []string {
	var out []string
	for _, s := range spirits {
		if s.ID != id && slices.Contains(p.flow.flows[id], s.ID) && !writesNothing(s.Role) {
			out = append(out, s.Name)
		}
	}
	return out
}

// splitting reports, for each agent of p, whether it sets two or more to
// write at once: when that changes, it is told its part again.
func (h host) splitting(p *project) map[string]bool {
	spirits, _ := h.w.spiritsOf(p)
	out := map[string]bool{}
	for _, s := range spirits {
		out[s.ID] = len(writersAfter(p, spirits, s.ID)) > 1
	}
	return out
}

// retellSplits tells its part again to each agent whose answers now set two
// or more to write at once, or no longer do.
func (h host) retellSplits(p *project, before map[string]bool) {
	for id, now := range h.splitting(p) {
		if now != before[id] {
			h.retell(p, id)
		}
	}
}

// tellParts puts, first in line for each agent in a flow of p, its part.
func (w *workspace) tellParts(p *project) {
	spirits, byID := w.spiritsOf(p)
	for _, s := range spirits {
		inFlow := len(s.Flows) > 0 || slices.ContainsFunc(spirits, func(o plugins.Spirit) bool {
			return slices.Contains(o.Flows, s.ID)
		})
		t := byID[s.ID]
		if inFlow && !p.flow.told[s.ID] {
			if p.flow.told == nil {
				p.flow.told = map[string]bool{}
			}
			p.flow.told[s.ID] = true
			t.flowIn = slices.Insert(t.flowIn, 0, flowAnswer{part: true})
		}
	}
}

// partRead reports whether an answer only says the agent read its part,
// as flowPart asks it to.
func partRead(text string) bool {
	for _, mark := range []string{doneMark, askMark} {
		if i := strings.LastIndex(strings.ToLower(text), mark); i >= 0 {
			text = text[:i]
		}
	}
	return strings.EqualFold(strings.Trim(strings.TrimSpace(text), ".!`*"), "ok")
}

// endsWith reports whether the last line of an answer has the mark.
func endsWith(text, mark string) bool {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return strings.Contains(strings.ToLower(lines[len(lines)-1]), mark)
}

// projectOf is the project that has t.
func (w *workspace) projectOf(t *terminal) *project {
	for _, p := range w.projects {
		if slices.Contains(p.terms(), t) {
			return p
		}
	}
	return nil
}

func nameOf(all []plugins.Spirit, id string) string {
	if i := slices.IndexFunc(all, func(s plugins.Spirit) bool { return s.ID == id }); i >= 0 {
		return all[i].Name
	}
	return "?"
}

// lastAnswer is the agent's last answer: from its conversation where it tells,
// and else the end of its screen.
func (w *workspace) lastAnswer(t *terminal) string {
	if p, ok := t.pane.(foregroundPane); ok && t.command == "claude" {
		if pid := p.Foreground(); pid > 0 {
			if _, _, file, _, ok := w.session(pid); ok {
				if text, ok := claudeAnswerText(file); ok {
					return text
				}
			}
		}
	}
	if p, ok := t.pane.(screenPane); ok {
		lines := p.Screen()
		end := len(lines)
		for end > 0 && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		return strings.Join(lines[max(end-screenAnswer, 0):end], "\n")
	}
	return "(no answer could be read)"
}

// flowDebug notes what the flow does, while it is a proof of concept, in
// the file OUIJA_FLOW_LOG names.
func flowDebug(format string, a ...any) {
	if path := os.Getenv("OUIJA_FLOW_LOG"); path != "" {
		if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			fmt.Fprintf(f, time.Now().Format("15:04:05 ")+format+"\n", a...)
			f.Close()
		}
	}
}

// sawPassing shows an answer passing for a while.
func (w *workspace) sawPassing(said string) {
	w.flowSaw, w.flowSawAt = termsafe.Clean(said), time.Now()
}

// passingNow is the last answer seen passing, "" once it is old news.
func (w *workspace) passingNow() string {
	if w.flowSaw == "" || time.Since(w.flowSawAt) >= flowShown {
		return ""
	}
	return w.flowSaw
}

// flowTitle is what the heading of the agents says of the flow: that it is
// on, and the last answer passing.
func (w *workspace) flowTitle() string {
	if !flowOn() || !slices.ContainsFunc(w.projects, func(p *project) bool { return p.flow.on }) {
		return ""
	}
	title := paint(theme.Pink).Bold(true).Render(" ◈")
	if s := w.passingNow(); s != "" {
		title += paint(theme.Pink).Render(" " + s)
	}
	return title
}

// flowMail is the mark of the answers waiting for t, "" with none.
func flowMail(t *terminal, bg color.Color) string {
	if !flowOn() || len(t.flowIn) == 0 {
		return ""
	}
	return ink(theme.Pink, bg).Bold(true).Render(fmt.Sprintf(" ✉%d", len(t.flowIn)))
}

// fedFromLeft reports whether an agent of t gets the answers of one in a tab
// to its left: the bar then reads in the order of the flow, and a loop back
// to the first does not mark it.
func fedFromLeft(p *project, t *tab) bool {
	i := slices.Index(p.tabs, t)
	return slices.ContainsFunc(t.terms, func(x *terminal) bool {
		if !isAgent(x) {
			return false // its agent is gone: the flows to it wait for nothing
		}
		id := paneOf(x)
		for _, left := range p.tabs[:max(i, 0)] {
			for _, y := range left.terms {
				if slices.Contains(p.flow.flows[paneOf(y)], id) {
					return true
				}
			}
		}
		return false
	})
}

// flowMark is put before the name of a tab fed by one to its left.
func flowMark(p *project, t *tab) string {
	if flowOn() && fedFromLeft(p, t) {
		return "↳ "
	}
	return ""
}

// tabAfter is where the tab of a new agent fed by after goes: after the tab of
// after and those it feeds already; at the end without one. Pinned tabs stay
// first.
func tabAfter(p *project, after string) int {
	at := len(p.tabs)
	for i, t := range p.tabs {
		if slices.ContainsFunc(t.terms, func(x *terminal) bool { return paneOf(x) == after }) {
			at = i + 1
			for at < len(p.tabs) && slices.ContainsFunc(p.tabs[at].terms, func(x *terminal) bool {
				return slices.Contains(p.flow.flows[after], paneOf(x))
			}) {
				at++
			}
			break
		}
	}
	pinned := 0
	for pinned < len(p.tabs) && p.tabs[pinned].pinned {
		pinned++
	}
	return max(at, pinned)
}

// The flow card's side of the host.

var _ plugins.Board = host{}

func (h host) Spirits() []plugins.Spirit {
	p := h.w.selected()
	if p == nil {
		return nil
	}
	all, _ := h.w.spiritsOf(p)
	return all
}

func (h host) Autonomous() bool {
	p := h.w.selected()
	return p != nil && p.flow.on
}

func (h host) SetAutonomous(on bool) {
	if p := h.w.selected(); p != nil {
		p.flow.on, p.flow.stopped, p.flow.told = on, "", nil
		if on {
			h.w.tellParts(p)
			p.flow.note("autonomous on", "each agent is told its part", false)
		} else {
			p.flow.note("autonomous off", "nothing passes on its own", false)
		}
	}
}

func (h host) Flow(from, to string) string {
	p := h.w.selected()
	switch {
	case p == nil:
		return "No project here."
	case from == to:
		return "An agent's answers cannot go to itself."
	}
	if p.flow.flows == nil {
		p.flow.flows = map[string][]string{}
	}
	defer h.retellSplits(p, h.splitting(p))
	if i := slices.Index(p.flow.flows[from], to); i >= 0 {
		p.flow.flows[from] = slices.Delete(p.flow.flows[from], i, i+1)
	} else {
		p.flow.flows[from] = append(p.flow.flows[from], to)
	}
	return ""
}

func (h host) Unflow(id string) {
	p := h.w.selected()
	if p == nil {
		return
	}
	defer h.retellSplits(p, h.splitting(p))
	delete(p.flow.flows, id)
	for from, to := range p.flow.flows {
		p.flow.flows[from] = slices.DeleteFunc(to, func(x string) bool { return x == id })
	}
}

func (h host) Team(agent string) (lead, why string) {
	if p := h.w.selected(); p != nil && (len(p.flow.later) > 0 || slices.ContainsFunc(slices.Collect(maps.Values(p.flow.flows)), func(to []string) bool { return len(to) > 0 })) {
		return "", "This project already has its flow: remove its arrows first for a new team."
	}
	type member struct {
		name  string
		fed   int  // the member it gets the answers of, -1 none
		plans bool // it plans, and leaves the doing to the others
	}
	team := []member{{"lider", -1, true}, {"pm", 0, true}, {"dev-1", 1, false}, {"dev-2", 1, false}}
	var ids []string
	for _, m := range team {
		after := ""
		if m.fed >= 0 {
			after = ids[m.fed]
		}
		line := agent
		if m.plans && agent == "claude" {
			line = claudePlans
		}
		if why := h.summon(agent, line, after); why != "" {
			return "", why
		}
		id := paneOf(h.w.focused())
		h.Rename(id, m.name)
		ids = append(ids, id)
	}
	h.Flow(ids[2], ids[0]) // the devs' work goes back to the lider
	h.Flow(ids[3], ids[0])
	// A team is drawn to work on its own: each is told its part once it is up.
	if !h.Autonomous() {
		h.SetAutonomous(true)
	}
	return ids[0], ""
}

func (h host) SetRole(id, role string) {
	p := h.w.selected()
	if p == nil {
		return
	}
	// One line, safe, and no longer than the card lets the user type.
	defer h.retellSplits(p, h.splitting(p)) // one that writes no more, or now does
	r := []rune(strings.Join(strings.Fields(termsafe.Clean(role)), " "))
	if role = strings.TrimSpace(termsafe.Clean(string(r[:min(len(r), maxRole)]))); role == "" {
		delete(p.flow.roles, id)
		h.retell(p, id)
		return
	}
	if p.flow.roles == nil {
		p.flow.roles = map[string]string{}
	}
	p.flow.roles[id] = role
	h.retell(p, id)
}

// retell tells id its part again, with the mode on: its role changed.
func (h host) retell(p *project, id string) {
	if !p.flow.on {
		return
	}
	_, byID := h.w.spiritsOf(p)
	if t := byID[id]; t != nil && !slices.ContainsFunc(t.flowIn, func(a flowAnswer) bool { return a.part }) {
		t.flowIn = slices.Insert(t.flowIn, 0, flowAnswer{part: true})
		if p.flow.told == nil {
			p.flow.told = map[string]bool{}
		}
		p.flow.told[id] = true
	}
}

func (h host) Rename(id, name string) {
	p := h.w.selected()
	if p == nil {
		return
	}
	for _, tab := range p.tabs {
		for _, t := range tab.terms {
			if paneOf(t) != id {
				continue
			}
			// The name of a tab of one agent is the tab's, as when the user
			// renames the tab; among others, the terminal's own.
			if len(tab.terms) == 1 {
				tab.title = cleanTitle(name)
			} else {
				t.name = cleanTitle(name)
			}
			return
		}
	}
}

func (h host) CloseAgent(id string) {
	p := h.w.selected()
	if p == nil {
		return
	}
	for ti, tab := range p.tabs {
		for i, t := range tab.terms {
			if paneOf(t) == id {
				h.w.closeCard()
				h.w.askCloseTerm(p, ti, i)
				return
			}
		}
	}
}

func (h host) Stopped() string {
	if p := h.w.selected(); p != nil {
		return p.flow.stopped
	}
	return ""
}

func (h host) GoTo(id string) {
	w := h.w
	for _, a := range w.agents() {
		if paneOf(a.project.tabs[a.tab].terms[a.term]) == id {
			w.closeCard()
			w.show(a)
			return
		}
	}
}

// Agents keeps the order they were found in, not that of use the board has:
// the number of each button must not change under the user's finger.
func (h host) Agents() []string {
	h.w.offered() // looks for them again now and then
	return slices.Clone(h.w.installed)
}

func (h host) Summon(agent, after string) string { return h.summon(agent, agent, after) }

// claudePlans starts a Claude Code that reads the project but can change
// nothing in it: no file written or edited, no command run. Asking it is not
// enough: an agent told to plan does the work itself when it can.
const claudePlans = "claude " + lockFlags

// lockFlags are the flags of a Claude Code that can change nothing.
const lockFlags = "--disallowedTools Write,Edit,NotebookEdit,Bash"

// locked reports whether t was started so that it can change nothing.
func locked(t *terminal) bool { return strings.Contains(t.entered, lockFlags) }

// writesNothing reports whether a role leaves the doing to others.
func writesNothing(role string) bool { return role == plugins.RolePlans || role == plugins.RoleReviews }

// relock starts again, in the same conversation, a Claude Code at rest whose
// lock does not match its role now: one that plans or reviews can change
// nothing, one that builds or tests can. An agent at work is left alone until
// it is done.
func (w *workspace) relock(p *project, spirits []plugins.Spirit, byID map[string]*terminal) {
	for _, s := range spirits {
		t := byID[s.ID]
		if t == nil || t.command != "claude" || !restful(t) || len(t.flowIn) > 0 || writesNothing(s.Role) == locked(t) {
			continue
		}
		fp, ok := t.pane.(foregroundPane)
		if !ok || fp.Foreground() <= 0 {
			continue
		}
		pid := fp.Foreground()
		a, _, _, _, ok := w.session(pid)
		if !ok || !sessionID.MatchString(a.Session) {
			continue // nothing to come back to: it waits for its next turn
		}
		line := "claude --resume " + a.Session
		if writesNothing(s.Role) {
			line = "claude " + lockFlags + " --resume " + a.Session
		}
		flowDebug("%s %s: started again as %s", s.Name, s.Role, line)
		t.pane.Paste("/exit")
		t.pane.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter})
		t.entered, t.ourLine = line, true
		t.queued, t.queuedAt, t.queuedGone = line, time.Now(), pid
		p.flow.note(s.Name+" started again", "to "+map[bool]string{true: "change nothing, as it " + s.Role, false: "work, as it " + s.Role}[writesNothing(s.Role)], false)
	}
}

// summon starts agent with line, as Summon does.
func (h host) summon(agent, line, after string) string {
	w := h.w
	if !slices.Contains(w.offered(), agent) {
		return agent + " is not installed."
	}
	// With no project yet, the agent starts one, in the folder ouija opened
	// in, as the board's own buttons do.
	if p := w.selected(); p != nil {
		w.newTabAt(p, p.current().current().dir, tabAfter(p, after))
	} else {
		w.newProject()
	}
	t := w.focused()
	t.entered, t.ourLine = line, false
	w.queue(t) // once its shell is ready
	if after != "" {
		return h.Flow(after, paneOf(t))
	}
	return ""
}

func (h host) Passing() string { return h.w.passingNow() }

func (h host) History() []plugins.Happening {
	if p := h.w.selected(); p != nil {
		return slices.Clone(p.flow.history)
	}
	return nil
}

// doingNow is what an agent at work says it does: the last step on its
// screen, such as Claude Code's "● Bash(go test ./...)". "" when none shows.
func doingNow(t *terminal) string {
	p, ok := t.pane.(screenPane)
	if !ok {
		return ""
	}
	lines := p.Screen()
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		for _, mark := range []string{"● ", "⏺ "} {
			if rest, ok := strings.CutPrefix(l, mark); ok && strings.TrimSpace(rest) != "" {
				return termsafe.Clean(strings.TrimSpace(rest))
			}
		}
	}
	return ""
}

// endsInQuestion reports whether the last line of an answer, marks left
// out, asks something.
func endsInQuestion(text string) bool {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(strings.Trim(strings.TrimSpace(lines[i]), "*_`"))
		if l == "" || strings.HasPrefix(strings.ToLower(l), "[ouija]") {
			continue
		}
		return strings.HasSuffix(l, "?")
	}
	return false
}

// namesNext reports whether an answer speaks to one of those it goes to, by
// name: it has work for them.
func namesNext(text string, spirits []plugins.Spirit, next []string) bool {
	low := strings.ToLower(text)
	for _, id := range next {
		name := strings.ToLower(nameOf(spirits, id))
		for i := strings.Index(low, name); i >= 0 && name != "?"; {
			end := i + len(name)
			before := i == 0 || !isWordByte(low[i-1])
			after := end == len(low) || !isWordByte(low[end])
			if before && after {
				return true
			}
			j := strings.Index(low[end:], name)
			if j < 0 {
				break
			}
			i = end + j
		}
	}
	return false
}

func isWordByte(b byte) bool {
	return b == '-' || b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z'
}
