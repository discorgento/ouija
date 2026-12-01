package update

import (
	"context"
	"os"
	"sync"
	"time"
)

// Every is how often an open ouija looks for a new release.
const Every = 4 * time.Hour

// checkTimeout bounds one look, with what it installs.
const checkTimeout = 10 * time.Minute

// Watch returns the checks of a program that stays open. check does one in the
// background, quietly: what fails is tried again next time, and `ouija update`
// shows why. stop ends the one under way and waits for it, so the program does
// not exit in the middle of an installation.
func (u *Updater) Watch() (check func() Status, stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	var busy sync.Mutex
	check = func() Status {
		busy.Lock()
		defer busy.Unlock()
		// CI runs the binary it was given.
		if ctx.Err() != nil || os.Getenv("CI") != "" {
			return Status{}
		}
		mode, _ := CurrentMode() // `ouija doctor` reports a bad one
		ctx, done := context.WithTimeout(ctx, checkTimeout)
		defer done()
		s, _ := u.Check(ctx, mode)
		return s
	}
	stop = func() {
		cancel()
		busy.Lock()
		defer busy.Unlock()
	}
	return check, stop
}
