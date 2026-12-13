// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/discorgento/ouija/internal/filelock"
)

// errInUse says that another ouija holds the workspace.
var errInUse = errors.New("the workspace is already open in another ouija: use that one, or quit it first")

// lockState keeps the workspace saved at path for this run: a second one would
// start the same agents again and save over the first. It returns what lets go
// of it, which the system also does when the process dies. Where it cannot lock,
// as on a file system without locks, the run goes ahead.
func lockState(path string) (release func(), err error) {
	free := func() {}
	if path == "" || os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return free, nil // saving says what is wrong
	}
	// The file stays: removing it would let two runs lock different ones.
	f, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return free, nil
	}
	if err := filelock.Try(f); errors.Is(err, filelock.ErrHeld) {
		_ = f.Close()
		return free, errInUse
	}
	return func() { _ = f.Close() }, nil
}
