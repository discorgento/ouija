// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// A tab can carry a reminder: the user asks, from its menu, to be told after a
// while to come back to it. It is always a wait ("in 30 minutes"), never a time of
// day. It is saved with the tab, so it outlives ouija, and goes on while the tab
// rests in Limbo.

// reminder is when to tell the user about a tab, and what they wrote for it.
type reminder struct {
	due  time.Time // by the wall clock: a timer stands still while the machine sleeps
	text string    // one line, as a tab name is; may be empty
}

// maxRemind is the longest wait a reminder takes.
const maxRemind = 30 * 24 * time.Hour

// parseWait reads how long the user wants to wait: a bare number is minutes,
// anything else is a duration as Go writes them, "45m" or "1h30m". It is not ok for
// no time, a wait that is not a positive one, or one past maxRemind.
func parseWait(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	var d time.Duration
	if n, err := strconv.Atoi(s); err == nil {
		if n < 0 || n > int(maxRemind/time.Minute) {
			return 0, false
		}
		d = time.Duration(n) * time.Minute
	} else if d, err = time.ParseDuration(s); err != nil {
		return 0, false
	}
	return d, d > 0 && d <= maxRemind
}

// leftText says how long is left, rounded up to the minute and as short as it
// can be: "now", "12m", "1h" or "1h5m".
func leftText(d time.Duration) string {
	if d <= 0 {
		return "now"
	}
	m := int((d + time.Minute - 1) / time.Minute)
	switch {
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m%60 == 0:
		return fmt.Sprintf("%dh", m/60)
	}
	return fmt.Sprintf("%dh%dm", m/60, m%60)
}
