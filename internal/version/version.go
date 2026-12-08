// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package version holds ouija's version string.
//
// Version is a var, not a const, so release builds can inject it at link time:
//
//	make build VERSION=v1.0.0     # the Makefile strips the "v" → 1.0.0
//
// Resolution order:
//
//  1. The git tag (`git describe --tags`), injected by the Makefile (local
//     builds) and by .github/workflows/release.yml (release builds). The tag
//     is created automatically by release-please — never edit a version by
//     hand.
//  2. The fallback below, used by plain `go build` / `go run` where no tag is
//     available. release-please keeps it equal to the latest release through
//     the x-release-please-version annotation.
//
// The value is what both binaries print, and what the MCP `serverInfo` and
// the TUI header show.
package version

// Version is the ouija release version. Overridable with `-ldflags -X`.
var Version = "0.20.0" // x-release-please-version

// Release is "true" in the binaries a release publishes (`make dist` sets it
// with `-ldflags -X`), the only ones that update themselves. The version alone
// does not tell: a plain `go build` says the last release's.
var Release = ""
