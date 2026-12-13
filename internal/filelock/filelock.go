// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package filelock locks a file between processes. The system lets go of the
// lock when the process holding it dies.
package filelock

import "errors"

// ErrHeld says that another holds the lock.
var ErrHeld = errors.New("the lock is held by another process")
