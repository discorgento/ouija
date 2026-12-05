#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests scripts/install.sh end to end, against the latest published release,
# in the POSIX sh it is written for: download, checksum, provenance, install,
# `ouija version`; then the pin ouija's updater reads (internal/update): a
# version asked for by number is pinned, and installing the latest lets go of
# it. Any release that exists does for the number. Run by installers.yml on
# Linux and macOS, and by hand the same way: sh scripts/ci/test-install.sh
set -eu

cd "$(dirname "$0")/../.."
base="${RUNNER_TEMP:-}"
[ -n "$base" ] || base="$(mktemp -d)"
dir="$base/ouija-install"
pin="$base/ouija-pin"
rm -rf "$dir" "$pin"

fail() {
  echo "::error::$1" >&2
  exit 1
}

echo "→ install the latest release"
sh scripts/install.sh --require-provenance --dir "$dir"
"$dir/ouija" version
[ -x "$dir/ouija-mcp" ] || fail "no ouija-mcp in $dir"

echo "→ a version asked for by number is pinned"
sh scripts/install.sh --version 0.9.1 --require-provenance --dir "$pin"
[ "$(cat "$pin/.ouija-pin")" = v0.9.1 ] || fail "pinned '$(cat "$pin/.ouija-pin")', want v0.9.1"

echo "→ installing the latest lets go of the pin"
sh scripts/install.sh --require-provenance --dir "$pin"
[ ! -e "$pin/.ouija-pin" ] || fail "the pin is still there after installing the latest"

echo "install.sh: ok"
