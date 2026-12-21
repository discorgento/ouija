// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// missingPlugin is one whose tool is not installed.
type missingPlugin struct{ plugins.Plugin }

func (missingPlugin) Info() plugins.Info {
	return plugins.Info{Name: "docker", Help: "containers of Docker", Needs: "Docker installed", Icon: (&pluginManager{}).Info().Icon}
}

func (missingPlugin) Available(plugins.Project) bool { return false }

func TestManagerSaysAPluginIsUnavailable(t *testing.T) {
	w, _ := testWorkspace()
	c := &managerCard{w: w}
	row := func(full bool) string {
		return ansi.Strip(strings.Join(c.row(missingPlugin{}, false, false, 76, full, plugins.Project{}), "\n"))
	}
	for _, full := range []bool{true, false} {
		if got := row(full); !strings.Contains(got, "unavailable") {
			t.Errorf("full %v: %q", full, got)
		}
	}
	w.setOn(missingPlugin{}, false)
	if got := row(true); strings.Contains(got, "unavailable") || !strings.Contains(got, "it needs Docker installed") {
		t.Errorf("turned off it reads %q", got)
	}
}
