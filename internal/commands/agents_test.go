// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"slices"
	"testing"

	"github.com/discorgento/ouija/internal/ouijaconfig"
)

func savedAgents(t *testing.T) []string {
	t.Helper()
	cfg, err := ouijaconfig.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg == nil {
		return nil
	}
	return cfg.Agents
}

func TestAgentsAddsAndRemovesFromTheGlobalConfig(t *testing.T) {
	isolateHome(t)

	if err := Agents([]string{"add", "my-agent", "other.one"}); err != nil {
		t.Fatal(err)
	}
	if got := savedAgents(t); !slices.Equal(got, []string{"my-agent", "other.one"}) {
		t.Fatalf("after add: %q", got)
	}
	// Twice adds it once.
	if err := Agents([]string{"add", "my-agent"}); err != nil {
		t.Fatal(err)
	}
	if got := savedAgents(t); !slices.Equal(got, []string{"my-agent", "other.one"}) {
		t.Fatalf("after adding twice: %q", got)
	}
	if err := Agents([]string{"remove", "my-agent", "never-added"}); err != nil {
		t.Fatal(err)
	}
	if got := savedAgents(t); !slices.Equal(got, []string{"other.one"}) {
		t.Fatalf("after remove: %q", got)
	}
	if err := Agents(nil); err != nil { // list
		t.Fatal(err)
	}
}

func TestAgentsRefusesWhatCannotBeAName(t *testing.T) {
	isolateHome(t)
	for _, args := range [][]string{
		{"add", "bad name"}, {"add", "$(x)"}, {"add", "-flag"}, {"add", "ok", "a;b"},
		{"add"}, {"remove"}, {"nope", "x"}, {"list", "extra"},
	} {
		if err := Agents(args); err == nil {
			t.Errorf("%q was taken", args)
		}
	}
	if got := savedAgents(t); len(got) != 0 {
		t.Errorf("a refused add saved %q", got)
	}
}

func TestStatusTakesTheWordAndLeavesTheRest(t *testing.T) {
	isolateHome(t)
	t.Setenv("OUIJA_PANE", "")
	// Codex adds a JSON argument to its notify command.
	if err := Status([]string{"done", `{"type":"agent-turn-complete"}`}); err != nil {
		t.Errorf("extra arguments: %v", err)
	}
	if err := Status(nil); err == nil {
		t.Error("no word was taken")
	}
	if err := Status([]string{"finished"}); err == nil {
		t.Error("an unknown word was taken")
	}
}
