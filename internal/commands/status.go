// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"errors"

	"github.com/discorgento/ouija/internal/workspace"
)

// Status implements `ouija status <working|waiting|done|idle>`: an agent's hook
// tells the workspace what the agent does. What follows the word is left alone,
// such as the JSON that Codex adds to its notify command. Out of a terminal of
// the workspace it does nothing.
func Status(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: ouija status <working|waiting|done|idle>")
	}
	return workspace.Signal(args[0])
}
