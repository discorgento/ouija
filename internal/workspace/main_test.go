// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"testing"
)

// sizesEnv makes this test binary, started in a pane, the program there that
// tells each size it hears of (tellSizes), instead of running the tests: the
// same program on every system, which hears a size the way that system tells
// it.
const sizesEnv = "OUIJA_TEST_SIZES"

func TestMain(m *testing.M) {
	if os.Getenv(sizesEnv) != "" {
		tellSizes()
		os.Exit(0)
	}
	os.Exit(m.Run())
}
