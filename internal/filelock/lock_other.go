// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows && (!unix || aix || solaris)

package filelock

import "os"

// Try does nothing: there is no way to lock here.
func Try(*os.File) error { return nil }
