// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/discorgento/ouija/internal/whisper"
	"github.com/discorgento/ouija/internal/workspace"
)

// The commands an agent runs in the flow (internal/whisper), in its own
// terminal of the workspace.

func veilHere() whisper.Veil { return whisper.At(workspace.FlowDir()) }

// Whisper implements `ouija whisper <name> <text…>`.
func Whisper(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: ouija whisper <name> <text>")
	}
	return veilHere().Send(workspace.PaneID(), args[0], strings.Join(args[1:], " "))
}

// Listen implements `ouija listen [--wait <duration>]`.
func Listen(args []string) error {
	var wait time.Duration
	switch {
	case len(args) == 0:
	case len(args) == 2 && args[0] == "--wait":
		d, err := time.ParseDuration(args[1])
		if err != nil {
			return err
		}
		wait = d
	default:
		return errors.New("usage: ouija listen [--wait <duration>]")
	}
	return veilHere().Listen(os.Stdout, workspace.PaneID(), wait)
}

// Flow implements `ouija flow`.
func Flow(args []string) error {
	if len(args) > 0 {
		return errors.New("usage: ouija flow")
	}
	return veilHere().Show(os.Stdout, workspace.PaneID())
}
