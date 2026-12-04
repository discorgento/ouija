// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"testing"
)

func TestOnlyOneWorkspaceAtATime(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	release, err := lockState(statePath())
	if err != nil {
		t.Fatal(err)
	}
	if err := Run(); !errors.Is(err, errInUse) {
		t.Fatalf("a second one ran: %v", err)
	}
	release()
	again, err := lockState(statePath())
	if err != nil {
		t.Fatalf("after the first one: %v", err)
	}
	again()
}
