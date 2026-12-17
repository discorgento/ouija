// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package termsettle

import (
	"os"
	"time"
)

// Settle does nothing on Windows: the leak has not been seen in its console,
// which hands the mouse to programs as events rather than as text.
func Settle(_, _ *os.File, _ time.Duration) {}
