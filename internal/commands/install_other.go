//go:build !windows

package commands

import "errors"

// addToUserPath is the Windows registry PATH: nothing to do on other systems,
// which use the shell's rc file.
func addToUserPath(string) error { return errors.New("the user PATH in the registry is Windows only") }
