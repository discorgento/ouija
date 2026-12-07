// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !linux

package clipboard

import "errors"

// hold is for Linux, where the system has no clipboard of its own to give the
// text to.
func hold(string) error { return errors.ErrUnsupported }
