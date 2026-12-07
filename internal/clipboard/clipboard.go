// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package clipboard writes to the system's clipboard, with nothing for the user
// to install.
package clipboard

import "github.com/atotto/clipboard"

// WriteAll puts text on the system's clipboard. It uses the system's own means,
// or on Linux the tool installed for it (wl-clipboard, xclip, xsel), which keeps
// the text after ouija ends; with none, it holds the text itself.
func WriteAll(text string) error {
	err := clipboard.WriteAll(text)
	if err != nil && hold(text) == nil {
		return nil
	}
	return err
}
