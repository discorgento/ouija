// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"fmt"
	"os"
	"testing"
)

// asOuijaEnv makes the test binary stand in for an installed ouija: asked for
// its version, it answers as ouija does. A program, unlike a shell script,
// runs on every system.
const asOuijaEnv = "OUIJA_TEST_AS_OUIJA"

func TestMain(m *testing.M) {
	if os.Getenv(stayEnv) != "" {
		stayRunning()
		os.Exit(0)
	}
	if v := os.Getenv(asOuijaEnv); v != "" {
		if os.Args[len(os.Args)-1] != "version" {
			os.Exit(2)
		}
		fmt.Println("ouija " + v)
		os.Exit(0)
	}
	os.Exit(m.Run())
}
