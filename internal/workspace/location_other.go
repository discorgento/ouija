// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !linux && !darwin && !windows

package workspace

// Location tells nothing on this system.
func (p *Pane) Location() (dir, command string) { return "", "" }
