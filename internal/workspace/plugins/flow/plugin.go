// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package flow is the plugin of the toolbar that shows the agents of the
// project as a flow: who is under whom, what each does, and whether the
// project works on its own. The user builds it here, with the mouse or the
// keys; the workspace carries the whispers (internal/whisper).
//
// A POC: on only with OUIJA_FLOW=1.
package flow

import (
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// Name is the plugin's, on its button and in the saved choice of plugins.
const Name = "flow"

// Plugin is the button of the flow.
type Plugin struct{}

// New is the plugin.
func New() *Plugin { return &Plugin{} }

// Info names it.
func (*Plugin) Info() plugins.Info {
	return plugins.Info{
		Name:   Name,
		Icon:   func(ui.Icons) string { return "◈" },
		Letter: "V",
		Chord:  "alt+shift+c",
		Hint:   "Agents that work together",
		Help:   "the flow: who is under whom, and the autonomous mode",
	}
}

// Available is so while the POC is on.
func (*Plugin) Available(plugins.Project) bool { return os.Getenv("OUIJA_FLOW") == "1" }

// Open shows the flow of the project in sight.
func (*Plugin) Open(host plugins.Host) (plugins.Card, tea.Cmd) {
	return newCard(host), nil
}
