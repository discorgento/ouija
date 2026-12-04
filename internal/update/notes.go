// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"regexp"
	"strings"

	"github.com/discorgento/ouija/internal/termsafe"
)

// maxHighlights bounds the changes kept to tell about.
const maxHighlights = 20

var (
	// reference is what release-please puts after a change: " ([#40](url))".
	reference = regexp.MustCompile(`\s*\(\[[^\]]*\]\([^)]*\)\)`)
	link      = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
)

// highlights are the changes a release's notes list, one plain line each.
func highlights(notes string) (list []string) {
	for line := range strings.Lines(notes) {
		change, listed := strings.CutPrefix(strings.TrimSpace(line), "* ")
		if !listed {
			continue
		}
		change, _, _ = strings.Cut(change, ", closes ")
		change = link.ReplaceAllString(reference.ReplaceAllString(change, ""), "$1")
		// It is written by whoever wrote the commit, and shown on the terminal.
		change = strings.TrimSpace(termsafe.Clean(strings.ReplaceAll(change, "**", "")))
		if change != "" {
			list = append(list, change)
		}
	}
	return list
}
