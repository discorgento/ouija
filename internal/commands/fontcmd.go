// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"fmt"
	"os"
	"runtime"

	"github.com/charmbracelet/colorprofile"

	"github.com/discorgento/ouija/internal/app"
)

// Font installs or removes the icon font, and nothing else: the same two commands on
// Linux, macOS and Windows.
func Font(args []string) error {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ouija font install | ouija font remove")
		return app.ErrUsage
	}
	switch args[0] {
	case "install":
		return Install([]string{"--with-font", "--no-path", "--no-chat"})
	case "remove":
		return removeIconFont(colorprofile.NewWriter(os.Stdout, os.Environ()), runtime.GOOS, os.Getenv("SHELL"))
	}
	fmt.Fprintf(os.Stderr, "unknown argument %q (usage: ouija font install | ouija font remove)\n", args[0])
	return app.ErrUsage
}
