// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package flow

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// flow is claude feeding codex and opencode, codex feeding a reviewer, the
// reviewer back to claude (a loop), and gemini on its own.
func flow() []plugins.Spirit {
	return []plugins.Spirit{
		{ID: "m", Name: "claude", Agent: "claude", State: "working", Flows: []string{"a", "b"}},
		{ID: "a", Name: "codex", Agent: "codex", State: "done", Flows: []string{"c"}, Waiting: 2},
		{ID: "b", Name: "opencode", Agent: "opencode", State: "idle"},
		{ID: "c", Name: "reviewer", Agent: "claude", State: "idle", Flows: []string{"m"}},
		{ID: "d", Name: "gemini", Agent: "gemini", State: "idle"},
	}
}

func byID(c *chart) map[string]*node {
	at := map[string]*node{}
	for _, n := range c.nodes {
		at[n.spirit.ID] = n
	}
	return at
}

func TestLayoutPutsEachBoxBelowWhatFeedsIt(t *testing.T) {
	c := layout(flow())
	at := byID(c)
	for _, pair := range [][2]string{{"m", "a"}, {"m", "b"}, {"a", "c"}} {
		if at[pair[1]].y <= at[pair[0]].y {
			t.Errorf("%s is not below %s", pair[1], pair[0])
		}
	}
	for i, n := range c.nodes {
		for _, o := range c.nodes[i+1:] {
			if n.x < o.x+boxW && o.x < n.x+boxW && n.y < o.y+boxH && o.y < n.y+boxH {
				t.Errorf("%s and %s overlap", n.spirit.ID, o.spirit.ID)
			}
		}
	}
	lines := c.paint("m", "", nil).render()
	for i, l := range lines {
		if w := ansi.StringWidth(l); w != c.w {
			t.Errorf("line %d is %d wide, not %d", i, w, c.w)
		}
	}
	t.Log("\n" + ansi.Strip(strings.Join(lines, "\n")))
}

func TestALoopGoesAroundTheRight(t *testing.T) {
	c := layout(flow())
	for _, e := range c.edges {
		loop := e.from.spirit.ID == "c" && e.to.spirit.ID == "m"
		if loop == e.down {
			t.Errorf("%s → %s: down = %t", e.from.spirit.ID, e.to.spirit.ID, e.down)
		}
	}
	if c.w <= c.boxesW {
		t.Error("no room at the right for the loop")
	}
}

func TestLayoutOfNoFlows(t *testing.T) {
	c := layout([]plugins.Spirit{{ID: "a", Name: "claude"}, {ID: "b", Name: "codex"}})
	at := byID(c)
	if at["a"].y != at["b"].y || len(c.edges) != 0 {
		t.Fatal("agents with no flows are not side by side")
	}
}

func TestLayoutOfNothing(t *testing.T) {
	c := layout(nil)
	if c.w < boxW || c.h < boxH || len(c.paint("", "", nil).render()) != c.h {
		t.Fatalf("w = %d, h = %d", c.w, c.h)
	}
}

func TestTwoThatAnswerEachOtherAreOneLine(t *testing.T) {
	c := layout([]plugins.Spirit{
		{ID: "a", Name: "claude", Flows: []string{"b"}},
		{ID: "b", Name: "codex", Flows: []string{"a"}},
	})
	if len(c.edges) != 1 || !c.edges[0].both || !c.edges[0].down {
		t.Fatalf("edges = %+v", c.edges)
	}
	if c.w != c.boxesW {
		t.Error("room was left at the right for an arrow that does not go around")
	}
	t.Log("\n" + ansi.Strip(strings.Join(c.paint("", "", nil).render(), "\n")))
}
