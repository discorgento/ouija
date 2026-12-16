// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// spiritFake is an agent's terminal: it has an id for the flow and a screen
// its answer is read from.
type spiritFake struct {
	fakePane
	id    string
	lines []string
}

func (p *spiritFake) ID() string       { return p.id }
func (p *spiritFake) Screen() []string { return p.lines }

// flowing is a project of two agents, a and b, with the answers of a going to
// b, in autonomous mode, and both idle.
func flowing(t *testing.T) (w *workspace, a, b *terminal, pb *spiritFake) {
	t.Helper()
	t.Setenv(flowEnv, "1")
	w, _ = testWorkspace()
	pa := &spiritFake{id: "a", lines: []string{"› fix the bug", "", "Fixed: the loop was off by one."}}
	pb = &spiritFake{id: "b"}
	a = &terminal{pane: pa, command: "codex", state: stateIdle}
	b = &terminal{pane: pb, command: "codex", state: stateIdle}
	p := &project{tabs: []*tab{{terms: []*terminal{a}}, {terms: []*terminal{b}}}}
	p.flow = flowPlan{on: true, flows: map[string][]string{"a": {"b"}}, told: map[string]bool{"a": true, "b": true}}
	w.projects, w.cursor = []*project{p}, 1
	return w, a, b, pb
}

func TestAnAnswerGoesAlongItsFlowByItself(t *testing.T) {
	w, a, b, pb := flowing(t)
	w.flowNews(a, stateDone)
	if len(b.flowIn) != 1 {
		t.Fatalf("%d answers wait for b, not 1", len(b.flowIn))
	}
	w.flowTick()
	if len(pb.pastes) != 1 || !strings.Contains(pb.pastes[0], "Fixed: the loop was off by one.") ||
		!strings.HasPrefix(pb.pastes[0], "[ouija] You are codex-2; the answer of codex comes") {
		t.Fatalf("pasted into b: %q", pb.pastes)
	}
	if !slices.Contains(pb.keys, "enter") || !b.asked || len(b.flowIn) != 0 {
		t.Fatalf("keys %q, asked %t, waiting %d", pb.keys, b.asked, len(b.flowIn))
	}
	if why := (host{w}).Stopped(); why != "" {
		t.Errorf("the flow stopped: %s", why)
	}
}

func TestAnAnswerWaitsForABusyAgent(t *testing.T) {
	w, a, b, pb := flowing(t)
	b.state = stateWorking
	w.flowNews(a, stateDone)
	w.flowTick()
	if len(pb.pastes) != 0 || len(b.flowIn) != 1 {
		t.Fatalf("typed into a busy agent: %q", pb.pastes)
	}
	b.draft, b.state = []rune("half a message"), stateIdle
	w.flowTick()
	if len(pb.pastes) != 0 {
		t.Fatal("typed over what the user was writing")
	}
}

func TestNothingFlowsOutOfAutonomousMode(t *testing.T) {
	w, a, b, _ := flowing(t)
	w.projects[0].flow.on = false
	w.flowNews(a, stateDone)
	if len(b.flowIn) != 0 {
		t.Fatal("an answer flowed with the mode off")
	}
}

func TestDoneEndsTheWayOfAnAnswer(t *testing.T) {
	w, a, b, _ := flowing(t)
	a.pane.(*spiritFake).lines = []string{"All tests pass.", "[ouija] done"}
	a.fromFlow = true // it answers what came along the flow
	if w.flowNews(a, stateDone) == stateWaiting {
		t.Error("the user was called for an answer that is done")
	}
	if len(b.flowIn) != 0 {
		t.Fatal("an answer went on after its agent was done")
	}
	if why := (host{w}).Stopped(); why != "" {
		t.Fatalf("the flow stopped: %s", why)
	}
}

func TestAQuestionForTheUserStopsTheFlowUntilTheyAnswer(t *testing.T) {
	w, a, b, _ := flowing(t)
	a.pane.(*spiritFake).lines = []string{"Keep the punctuation, or drop it?", "[ouija] ask"}
	if w.flowNews(a, stateDone) != stateWaiting {
		t.Error("the user was not called for a question")
	}
	if len(b.flowIn) != 0 {
		t.Fatal("the question went along the flow")
	}
	if why := (host{w}).Stopped(); !strings.Contains(why, "asks you") {
		t.Fatalf("stopped: %q", why)
	}
	a.wrote = true // the user answers it
	w.flowTick()
	if why := (host{w}).Stopped(); why != "" {
		t.Fatalf("still stopped after the user answered: %s", why)
	}
}

func TestAnAgentFedByTwoGetsBothAnswersAtOnce(t *testing.T) {
	w, a, _, pb := flowing(t)
	c := &terminal{pane: &spiritFake{id: "c", lines: []string{"The tests."}}, command: "codex", state: stateWorking}
	p := w.projects[0]
	p.tabs = append(p.tabs, &tab{terms: []*terminal{c}})
	p.flow.flows["c"] = []string{"b"}
	p.flow.told["c"] = true
	w.flowNews(a, stateDone)
	w.flowTick()
	if len(pb.pastes) != 0 {
		t.Fatal("b got one answer while the other was still being written")
	}
	c.state = stateDone
	w.flowNews(c, stateDone)
	w.flowTick()
	if len(pb.pastes) != 1 || !strings.Contains(pb.pastes[0], "Fixed: the loop") || !strings.Contains(pb.pastes[0], "The tests.") {
		t.Fatalf("b got: %q", pb.pastes)
	}
}

func TestTheFlowStopsWhenItGoesInCircles(t *testing.T) {
	w, a, b, _ := flowing(t)
	w.flowNews(a, stateDone)
	w.flowNews(a, stateDone) // the same answer again
	if len(b.flowIn) != 1 {
		t.Fatalf("%d answers passed, not 1", len(b.flowIn))
	}
	if why := (host{w}).Stopped(); !strings.Contains(why, "circles") {
		t.Fatalf("stopped: %q", why)
	}
}

func TestALoopHasNoLimitOfItsOwn(t *testing.T) {
	w, a, b, _ := flowing(t)
	pa := a.pane.(*spiritFake)
	for i := range 100 {
		pa.lines = []string{fmt.Sprintf("PING-%d", i)}
		w.flowNews(a, stateDone)
	}
	if len(b.flowIn) != 100 {
		t.Fatalf("%d of 100 answers passed", len(b.flowIn))
	}
}

func TestFlowsToggleAndNeverToItself(t *testing.T) {
	w, _, _, _ := flowing(t)
	h := host{w}
	if why := h.Flow("a", "a"); why == "" {
		t.Error("an agent's answers went to itself")
	}
	h.Flow("b", "a")
	h.Flow("a", "b") // there already: undone
	got := w.projects[0].flow.flows
	if !slices.Equal(got["b"], []string{"a"}) || len(got["a"]) != 0 {
		t.Fatalf("flows = %v", got)
	}
	h.Unflow("a")
	if len(w.projects[0].flow.flows["b"]) != 0 {
		t.Fatal("a flow to a removed agent is left")
	}
}

func TestSummonWithNoProjectStartsOneWithTheAgent(t *testing.T) {
	t.Setenv(flowEnv, "1")
	w, opened := testWorkspace()
	w.installed = []string{"claude"}
	if why := (host{w}).Summon("claude", ""); why != "" {
		t.Fatal(why)
	}
	p := w.selected()
	if p == nil || len(p.tabs) != 1 || len(*opened) != 1 {
		t.Fatalf("project %v, %d terminals opened", p, len(*opened))
	}
	if got := p.tabs[0].terms[0].queued + strings.Join((*opened)[0].pastes, ""); got != "claude" {
		t.Fatalf("the first tab got %q to type, not claude", got)
	}
}

func TestEachAgentIsToldItsPartOnceTheModeIsOn(t *testing.T) {
	w, a, b, pb := flowing(t)
	w.projects[0].flow.on = false
	(host{w}).SetAutonomous(true)
	w.flowTick()
	if len(pb.pastes) != 1 || !strings.Contains(pb.pastes[0], "You are codex-2 in a flow") ||
		!strings.Contains(pb.pastes[0], "The answers of codex come to you") ||
		!strings.Contains(pb.pastes[0], "never send messages to other agents") {
		t.Fatalf("b was told: %q", pb.pastes)
	}
	pa := a.pane.(*spiritFake)
	if len(pa.pastes) != 1 || !strings.Contains(pa.pastes[0], "Your answers go to codex-2") {
		t.Fatalf("a was told: %q", pa.pastes)
	}
	// Its "ok" goes nowhere, even when too quick to be seen at work; its next
	// answer goes on.
	for _, ok := range [][]string{{"Ok."}, {"ok", "", "[ouija] done"}} {
		pa.lines = ok
		w.flowNews(a, stateDone)
	}
	if len(b.flowIn) != 0 {
		t.Fatal("the reply to its part went along the flow")
	}
	pa.lines = []string{"The real answer."}
	w.flowNews(a, stateDone)
	if len(b.flowIn) != 1 {
		t.Fatal("the answer after its part did not go on")
	}
}

func TestDoneOnTheUsersOwnMessageDoesNotStopTheFlow(t *testing.T) {
	w, a, b, _ := flowing(t)
	a.pane.(*spiritFake).lines = []string{"Here is all of it.", "[ouija] done"}
	w.flowNews(a, stateDone)
	if why := (host{w}).Stopped(); why != "" {
		t.Fatalf("stopped before the flow began: %s", why)
	}
	if len(b.flowIn) != 1 || b.flowIn[0].text != "Here is all of it." {
		t.Fatalf("passed on: %+v", b.flowIn)
	}
}

// drawn are agents with the flows given as "from>to" pairs.
func drawn(names []string, arrows ...string) []plugins.Spirit {
	all := make([]plugins.Spirit, len(names))
	for i, n := range names {
		all[i] = plugins.Spirit{ID: n, Name: n}
	}
	for _, a := range arrows {
		from, to, _ := strings.Cut(a, ">")
		i := slices.IndexFunc(all, func(s plugins.Spirit) bool { return s.ID == from })
		all[i].Flows = append(all[i].Flows, to)
	}
	return all
}

func TestRolesAreSuggestedByTheDrawing(t *testing.T) {
	for _, c := range []struct {
		name   string
		all    []plugins.Spirit
		planns []string
	}{
		{"a team", drawn([]string{"lider", "pm", "dev-1", "dev-2"},
			"lider>pm", "pm>dev-1", "pm>dev-2", "dev-1>lider", "dev-2>lider"), []string{"lider", "pm"}},
		{"a line", drawn([]string{"writes", "reviews", "tests"}, "writes>reviews", "reviews>tests"), nil},
		{"a pair", drawn([]string{"dev", "reviewer"}, "dev>reviewer", "reviewer>dev"), nil},
		{"side by side", drawn([]string{"lider", "a", "b", "c"}, "lider>a", "lider>b", "lider>c"), []string{"lider"}},
		{"alone", drawn([]string{"solo"}), nil},
	} {
		suggestRoles(c.all)
		for _, s := range c.all {
			want := plugins.RoleBuilds
			if slices.Contains(c.planns, s.Name) {
				want = plugins.RolePlans
			}
			if s.Role != want {
				t.Errorf("%s: %s %s, not %s", c.name, s.Name, s.Role, want)
			}
		}
	}
}

func TestARoleTheUserChoseStays(t *testing.T) {
	all := drawn([]string{"lider", "a", "b"}, "lider>a", "lider>b")
	all[1].Role, all[1].Chosen = "only review security", true
	suggestRoles(all)
	if all[1].Role != "only review security" || all[0].Role != plugins.RolePlans {
		t.Fatalf("roles: %s, %s", all[0].Role, all[1].Role)
	}
}

func TestEachAgentIsToldWhatItsRoleAsks(t *testing.T) {
	w, a, b, pb := flowing(t)
	w.projects[0].flow.on = false
	h := host{w}
	h.SetRole("b", plugins.RoleReviews)
	h.SetAutonomous(true)
	w.flowTick()
	if !strings.Contains(pb.pastes[0], "Your part is to review") {
		t.Errorf("b was told: %q", pb.pastes[0])
	}
	if pa := a.pane.(*spiritFake); !strings.Contains(pa.pastes[0], "Your part is to build") {
		t.Errorf("a was told: %q", pa.pastes[0])
	}
	h.SetRole("b", "  only look at\x1b[31m the tests  ")
	if got := w.projects[0].flow.roles["b"]; strings.ContainsRune(got, 0x1b) || !strings.HasPrefix(got, "only look at") {
		t.Errorf("a role in the user's words kept as %q", got)
	}
	h.SetRole("b", "")
	if _, ok := w.projects[0].flow.roles["b"]; ok {
		t.Error("the role the user gave stayed after going back to the drawing's")
	}
	if len(b.flowIn) != 1 || !b.flowIn[0].part {
		t.Errorf("b was not told its part again: %+v", b.flowIn)
	}
}

func TestAnAgentIsToldAgainWhenItsRoleChanges(t *testing.T) {
	w, _, b, pb := flowing(t)
	(host{w}).SetRole("b", plugins.RoleTests)
	w.flowTick()
	if len(pb.pastes) != 1 || !strings.Contains(pb.pastes[0], "Your part is to test") {
		t.Fatalf("b was told: %q", pb.pastes)
	}
	w.projects[0].flow.on = false
	(host{w}).SetRole("b", plugins.RoleBuilds)
	if len(b.flowIn) != 0 {
		t.Fatal("told its part with the mode off")
	}
}

func TestATeamStartsDrawnReady(t *testing.T) {
	t.Setenv(flowEnv, "1")
	w, opened := testWorkspace()
	w.installed = []string{"claude"}
	lead, why := (host{w}).Team("claude")
	if why != "" {
		t.Fatal(why)
	}
	p := w.selected()
	var names []string
	for _, tab := range p.tabs {
		names = append(names, tab.title)
	}
	if !slices.Equal(names, []string{"lider", "pm", "dev-1", "dev-2"}) {
		t.Fatalf("tabs: %q", names)
	}
	for i, x := range *opened {
		if got := x.pastes; len(got) == 0 && p.tabs[i].terms[0].queued != "claude" {
			t.Errorf("%s does not start claude", names[i])
		}
	}
	id := func(i int) string { return (*opened)[i].id }
	if lead != id(0) {
		t.Errorf("the lead is %q, not the lider's %q", lead, id(0))
	}
	want := map[string][]string{
		id(0): {id(1)},
		id(1): {id(2), id(3)},
		id(2): {id(0)},
		id(3): {id(0)},
	}
	for from, to := range want {
		got := slices.Clone(p.flow.flows[from])
		slices.Sort(got)
		slices.Sort(to)
		if !slices.Equal(got, to) {
			t.Errorf("flows of %s: %v, not %v", from, got, to)
		}
	}
}

func TestATeamIsDrawnOncePerProject(t *testing.T) {
	t.Setenv(flowEnv, "1")
	w, _ := testWorkspace()
	w.installed = []string{"claude"}
	h := host{w}
	if _, why := h.Team("claude"); why != "" {
		t.Fatal(why)
	}
	if _, why := h.Team("claude"); why == "" {
		t.Error("a second team was drawn over the first")
	}
}

func TestTheCardTellsWhatHappensInTheFlow(t *testing.T) {
	w, a, b, _ := flowing(t)
	h := host{w}
	w.flowNews(a, stateDone)
	b.pane.(*spiritFake).lines = []string{"**Plan**", "", "Keep the accents, or drop them?", "[ouija] ask"}
	w.flowNews(b, stateDone)
	got := h.History()
	if len(got) != 2 {
		t.Fatalf("history: %+v", got)
	}
	if got[0].Head != "codex → codex-2" || !strings.Contains(got[0].Gist, "Fixed: the loop") || got[0].Needs {
		t.Errorf("the pass is told as %+v", got[0])
	}
	if got[1].Head != "codex-2 asks you" || got[1].Gist != "Keep the accents, or drop them?" || !got[1].Needs {
		t.Errorf("the question is told as %+v", got[1])
	}
}

func TestTheCardTellsWhatAnAgentDoesNow(t *testing.T) {
	w, a, _, _ := flowing(t)
	a.state = stateWorking
	a.pane.(*spiritFake).lines = []string{"● I will add the package.", "", "● Bash(go test ./...)", "  ⎿  Running…", "", "✻ Thinking…"}
	all, _ := w.spiritsOf(w.projects[0])
	if all[0].Doing != "Bash(go test ./...)" {
		t.Errorf("doing %q", all[0].Doing)
	}
	if all[1].Doing != "" {
		t.Errorf("an idle agent does %q", all[1].Doing)
	}
}

func TestAnAgentThatComesUpLaterIsToldItsPart(t *testing.T) {
	w, _, _, _ := flowing(t)
	c := &terminal{pane: &spiritFake{id: "c"}, command: "codex", state: stateIdle}
	p := w.projects[0]
	p.tabs = append(p.tabs, &tab{terms: []*terminal{c}})
	p.flow.flows["b"] = []string{"c"}
	w.flowTick()
	w.flowTick()
	if pc := c.pane.(*spiritFake); len(pc.pastes) != 1 || !strings.Contains(pc.pastes[0], "For now, reply only: ok") {
		t.Fatalf("c was told: %q", pc.pastes)
	}
}

func TestATeamPlansWithClaudesThatCannotEdit(t *testing.T) {
	t.Setenv(flowEnv, "1")
	w, opened := testWorkspace()
	w.installed = []string{"claude"}
	if _, why := (host{w}).Team("claude"); why != "" {
		t.Fatal(why)
	}
	if !(host{w}).Autonomous() {
		t.Error("a team starts with the autonomous mode off")
	}
	p := w.selected()
	for i, want := range []string{claudePlans, claudePlans, "claude", "claude"} {
		if got := p.tabs[i].terms[0].entered; got != want {
			t.Errorf("%s starts as %q, not %q", p.tabs[i].title, got, want)
		}
	}
	_ = opened
}

func TestReadingItsPartIsNoNewsForTheUser(t *testing.T) {
	w, a, _, _ := flowing(t)
	a.done = true
	a.pane.(*spiritFake).lines = []string{"ok"}
	if got := w.flowNews(a, stateDone); got != stateRunning {
		t.Errorf("the ok to its part is news: %v", stateWords[got])
	}
	if a.shown() == stateDone {
		t.Error("an agent that only read its part shows done")
	}
}

func TestAQuestionWithNoMarkIsStillForTheUser(t *testing.T) {
	w, a, b, _ := flowing(t)
	a.pane.(*spiritFake).lines = []string{"The plan is ready.", "", "**Should the accents stay, or go?**"}
	if w.flowNews(a, stateDone) != stateWaiting {
		t.Error("the user was not called for a question with no mark")
	}
	if len(b.flowIn) != 0 {
		t.Error("the question went along the flow")
	}
	w.projects[0].flow.stopped = ""
	a.pane.(*spiritFake).lines = []string{"Is it done? Yes: the tests pass."}
	if w.flowNews(a, stateDone) == stateWaiting || len(b.flowIn) != 1 {
		t.Error("an answer with a question inside, not at its end, stopped the flow")
	}
}

func TestDoneUnderWorkForOthersDoesNotEndIt(t *testing.T) {
	w, a, b, _ := flowing(t)
	a.fromFlow = true
	a.pane.(*spiritFake).lines = []string{"Plan:", "- codex-2: write the slug package.", "", "[ouija] done"}
	w.flowNews(a, stateDone)
	if len(b.flowIn) != 1 || strings.Contains(b.flowIn[0].text, "[ouija] done") {
		t.Fatalf("the work for codex-2 did not reach it, or came with the mark: %+v", b.flowIn)
	}
	a.pane.(*spiritFake).lines = []string{"All finished, nothing more to do.", "", "[ouija] done"}
	w.flowNews(a, stateDone)
	if len(b.flowIn) != 1 {
		t.Error("done with no work for others went on")
	}
	if namesNext("codex-20 did it", nil, nil) {
		t.Error("named with no one next")
	}
}

func TestAnAgentThatOnlyReadsIsNotStartedAgainWithNoConversation(t *testing.T) {
	w, a, _, _ := flowing(t)
	a.command = "claude"
	p := w.projects[0]
	p.flow.roles = map[string]string{"a": plugins.RoleReviews}
	w.flowTick()
	if pa := a.pane.(*spiritFake); slices.Contains(pa.pastes, "/exit") {
		t.Error("a claude with no conversation known was stopped")
	}
	if !writesNothing(plugins.RoleReviews) || !writesNothing(plugins.RolePlans) || writesNothing(plugins.RoleBuilds) || writesNothing(plugins.RoleTests) {
		t.Error("the roles that change nothing are wrong")
	}
	if !locked(&terminal{entered: claudePlans}) || locked(&terminal{entered: "claude"}) {
		t.Error("the lock is read wrong")
	}
}

// three draws a, b and c, all idle, with only a → b, each already told its part.
func three(t *testing.T) (w *workspace, a, c *terminal) {
	t.Helper()
	w, a, _, _ = flowing(t)
	c = &terminal{pane: &spiritFake{id: "c"}, command: "codex", state: stateIdle}
	p := w.projects[0]
	p.tabs = append(p.tabs, &tab{terms: []*terminal{c}})
	p.flow.told["c"] = true
	return w, a, c
}

func TestOneThatSetsTwoToWriteAtOnceSplitsTheFiles(t *testing.T) {
	w, a, _ := three(t)
	p, h := w.projects[0], host{w}
	part := func(id string) string { s, _ := w.spiritsOf(p); return partOf(p, s, id) }
	h.Flow("b", "c") // in a line: one writes after the other
	if strings.Contains(part("a")+part("b"), "own files") {
		t.Errorf("told to split the files in a line: %q", part("a"))
	}
	h.Unflow("c")
	h.Flow("a", "c") // a sets b and c to work at once
	if got := part("a"); !strings.Contains(got, "codex-2 and codex-3 get your answer at the same time") ||
		!strings.Contains(got, "its own files") {
		t.Errorf("a was told: %q", got)
	}
	if len(a.flowIn) != 1 || !a.flowIn[0].part {
		t.Fatalf("a was not told its part again when it came to split: %+v", a.flowIn)
	}
	a.flowIn = nil
	h.SetRole("c", plugins.RoleReviews) // one only reads: nobody to keep apart
	if strings.Contains(part("a"), "own files") {
		t.Errorf("told to split the files with a reviewer: %q", part("a"))
	}
	if len(a.flowIn) != 1 || !a.flowIn[0].part {
		t.Fatalf("a was not told its part again when it no longer splits: %+v", a.flowIn)
	}
}

func TestTheDrawingComesBackWithTheProject(t *testing.T) {
	w, a, b, _ := flowing(t)
	p := w.projects[0]
	p.flow.roles = map[string]string{"b": plugins.RoleReviews}
	data, err := json.Marshal(savedDrawingOf(p))
	if err != nil {
		t.Fatal(err)
	}
	var s savedDrawing
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	// Next run: the same tabs, asleep, and new ids once they are open.
	a2, b2 := &terminal{pane: asleepPane{}}, &terminal{pane: asleepPane{}}
	q := &project{tabs: []*tab{{terms: []*terminal{a2}}, {terms: []*terminal{b2}}}}
	restoreDrawing(q, &s)
	if !q.flow.on {
		t.Error("the autonomous mode did not come back")
	}
	openLater(q)
	if len(q.flow.flows) != 0 {
		t.Fatalf("an arrow drawn to an agent not open yet: %v", q.flow.flows)
	}
	a2.pane, a2.command, a2.state = &spiritFake{id: "a2"}, a.command, stateIdle
	openLater(q)
	if len(q.flow.flows) != 0 || len(q.flow.later) != 1 {
		t.Fatalf("drawn with one end shut: %v", q.flow.flows)
	}
	b2.pane, b2.command, b2.state = &spiritFake{id: "b2"}, b.command, stateIdle
	openLater(q)
	if !slices.Equal(q.flow.flows["a2"], []string{"b2"}) || q.flow.roles["b2"] != plugins.RoleReviews || len(q.flow.later) != 0 {
		t.Fatalf("came back as %v, roles %v", q.flow.flows, q.flow.roles)
	}
	// Saved again while still asleep, nothing is lost.
	b3 := &terminal{pane: asleepPane{}}
	r := &project{tabs: []*tab{{terms: []*terminal{a2}}, {terms: []*terminal{b3}}}}
	restoreDrawing(r, &s)
	if got := savedDrawingOf(r); got == nil || len(got.Flows) != 1 || len(got.Roles) != 1 {
		t.Errorf("a drawing still asleep saved as %+v", got)
	}
}
