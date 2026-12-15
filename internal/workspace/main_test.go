// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"testing"
)

// TestMain runs the tests, or, with one of these in its environment, makes
// this test binary a program other tests start, instead of a test that would
// be skipped everywhere else: an agent (standInEnv), one that sends what agents
// send their terminal (signalsEnv), or one that tells each size it hears of
// (sizesEnv).
//
// sizesEnv's program is the same on every system and hears a size the way that
// system tells it.
const sizesEnv = "OUIJA_TEST_SIZES"

func TestMain(m *testing.M) {
	switch {
	case os.Getenv(sizesEnv) != "":
		tellSizes()
	case os.Getenv(standInEnv) != "":
		standInAgent()
	case os.Getenv(signalsEnv) == "1":
		signalsStandIn()
	default:
		// The helpers run the commands they get: the clocks of the effects
		// would make each wait.
		summonStep, fireStep, spellStep = 0, 0, 0
		summonLength = 0 // the tests read the screens at once
		// Nor do they make a sound: the audio of the system is never opened.
		audioOnce.Do(func() {})
		// The terminal the tests are run from decides nothing.
		_ = os.Unsetenv("TERM_PROGRAM")
		fallbackTerminal = func() bool { return false }
		otherTerminal = func() bool { return false }
		ownFont = func() bool { return false }
		machineGlyphs = func() func(rune) bool { return nil }
		os.Exit(m.Run())
	}
	os.Exit(0)
}
