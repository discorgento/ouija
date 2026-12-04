// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows && (!unix || aix || solaris)

package workspace

import "os"

// lockFile does nothing: there is no way to lock here.
func lockFile(*os.File) error { return nil }
