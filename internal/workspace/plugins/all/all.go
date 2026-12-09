// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package all lists the plugins of the toolbar.
package all

import (
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes"
	"github.com/discorgento/ouija/internal/workspace/plugins/docker"
	"github.com/discorgento/ouija/internal/workspace/plugins/files"
	"github.com/discorgento/ouija/internal/workspace/plugins/liber"
)

// Plugins makes the plugins of a workspace, in the order of their buttons.
func Plugins() []plugins.Plugin {
	return []plugins.Plugin{
		files.New(),
		changes.New(),
		docker.New(),
		liber.New(),
	}
}
