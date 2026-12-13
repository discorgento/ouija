// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"
)

const (
	// every is how often an open ouija looks for a new release.
	every = 15 * time.Minute
	// retry is how soon it looks again after a look that failed. The wait
	// doubles while it keeps failing, up to every.
	retry = 90 * time.Second
	// installRetry and installEvery replace them after an installation that
	// failed: trying one again downloads the whole archive.
	installRetry = 15 * time.Minute
	installEvery = 4 * time.Hour
)

// pause is how long to wait for the next look, after that many failures in a
// row.
func pause(failures int) time.Duration {
	if failures == 0 {
		return every
	}
	return min(retry<<min(failures-1, 10), every)
}

// installPause is pause after an installation that failed.
func installPause(failures int) time.Duration {
	return min(installRetry<<min(failures-1, 10), installEvery)
}

// installError is a failure to install, which costs a download to try again.
type installError struct{ error }

func (e installError) Unwrap() error { return e.error }

// checkTimeout bounds one look, with what it installs.
const checkTimeout = 10 * time.Minute

// Watch returns the checks of a program that stays open. check does one in the
// background, quietly, and says when to do the next: what fails is tried again
// sooner, and `ouija update` shows why. stop ends the one under way and waits
// for it, so the program does not exit in the middle of an installation.
func (u *Updater) Watch() (check func() (Status, time.Duration), stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	var busy sync.Mutex
	failures := 0 // in a row; guarded by busy
	check = func() (Status, time.Duration) {
		busy.Lock()
		defer busy.Unlock()
		// CI runs the binary it was given.
		if ctx.Err() != nil || os.Getenv("CI") != "" {
			return Status{}, every
		}
		mode, _ := CurrentMode() // `ouija doctor` reports a bad one
		ctx, done := context.WithTimeout(ctx, checkTimeout)
		defer done()
		s, err := u.Check(ctx, mode)
		if err != nil {
			failures++
		} else {
			failures = 0
		}
		var install installError
		if errors.As(err, &install) {
			return s, installPause(failures)
		}
		return s, pause(failures)
	}
	stop = func() {
		cancel()
		busy.Lock()
		defer busy.Unlock()
	}
	return check, stop
}
