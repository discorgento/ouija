package workspace

import "errors"

// canRestart is false on Windows: there is no exec, so a new version applies the
// next time ouija starts.
const canRestart = false

func restartSelf(string) error { return errors.New("restart is not supported on Windows") }
