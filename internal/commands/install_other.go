// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package commands

import "errors"

// addToUserPath is the Windows registry PATH: nothing to do on other systems,
// which use the shell's rc file.
func addToUserPath(string) error { return errors.New("the user PATH in the registry is Windows only") }

// removeFromUserPath is the Windows registry PATH, likewise.
func removeFromUserPath(string) error {
	return errors.New("the user PATH in the registry is Windows only")
}
