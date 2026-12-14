// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package liber is the plugin of the toolbar that keeps a page of notes for
// each tab: the user's own, sent to an agent only when they ask. The page is the tab's, and
// goes where the tab goes; the plugin only shows it.
package liber

import (
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// Name is the plugin's, on its button and in the saved choice of plugins.
const Name = "liber"

// Plugin is the button of liber.
type Plugin struct{}

// New is the plugin.
func New() *Plugin { return &Plugin{} }

// Info names it.
func (*Plugin) Info() plugins.Info {
	return plugins.Info{
		Name:   Name,
		Icon:   func(i ui.Icons) string { return i.Liber },
		Letter: "B", // L moves the tab in the menu
		Chord:  "alt+shift+l",
		Hint:   "Notes of this tab",
		Help:   "notes of this tab, only for you; kept when turned off",
		Notes:  true,
	}
}

// Available is always so: any tab may have notes.
func (*Plugin) Available(plugins.Project) bool { return true }

// Open opens the page of the tab in sight.
func (*Plugin) Open(host plugins.Host) (plugins.Card, tea.Cmd) {
	c := newCard(host)
	return c, c.input.Focus()
}
