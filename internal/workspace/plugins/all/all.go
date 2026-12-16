// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package all lists the plugins of the toolbar.
package all

import (
	"os"
	"path/filepath"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes"
	"github.com/discorgento/ouija/internal/workspace/plugins/docker"
	"github.com/discorgento/ouija/internal/workspace/plugins/files"
	"github.com/discorgento/ouija/internal/workspace/plugins/flow"
	"github.com/discorgento/ouija/internal/workspace/plugins/liber"
)

// Plugins makes the plugins of a workspace, in the order of their buttons.
func Plugins() []plugins.Plugin {
	peek := files.New()
	if state := stateDir(); state != "" {
		peek.KeepIn(filepath.Join(state, "ouija", "drafts"))
	}
	return []plugins.Plugin{
		peek,
		changes.New(),
		docker.New(),
		liber.New(),
		flow.New(),
	}
}

// stateDir is where the system keeps the state of apps, as the workspace does.
func stateDir() string {
	if dir := os.Getenv("XDG_STATE_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "state")
}
