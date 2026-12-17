// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"time"
)

// settleWait is how long settleTerminal waits for the terminal to answer.
const settleWait = 300 * time.Millisecond

// settleTerminal does nothing on Windows: the console does not hand mouse
// reports to the shell as text.
func settleTerminal(_, _ *os.File, _ time.Duration) {}
