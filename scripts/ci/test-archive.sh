#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests the release archive of this system: both programs say TAG's version and
# ouija opens (internal/shipped). Run by release.yml on the archives before they
# are published, and by installers.yml on the latest release, so that a break in
# it shows on a pull request: TAG=v1.0.0 sh scripts/ci/test-archive.sh <folder>
set -eu

: "${TAG:?TAG must name the release of the archive, such as v1.0.0}"
dist=$(cd "${1:?the folder of the archives}" && pwd)
cd "$(dirname "$0")/../.."

fail() {
  echo "::error::$1" >&2
  exit 1
}

case "$(uname -s)" in
  Darwin) os=darwin ext=tar.gz exe= ;;
  Linux) os=linux ext=tar.gz exe= ;;
  MINGW* | MSYS* | CYGWIN*) os=windows ext=zip exe=.exe ;;
  *) fail "no release for $(uname -s)" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) fail "no release for $(uname -m)" ;;
esac

v=${TAG#v}
name="ouija_${v}_${os}_${arch}"
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
if [ "$ext" = zip ]; then
  # Windows' own tar reads a zip; Git's bash may have no unzip.
  "$SYSTEMROOT/System32/tar.exe" -xf "$dist/$name.$ext" -C "$out"
else
  tar -xzf "$dist/$name.$ext" -C "$out"
fi
bin="$out/$name"

got=$("$bin/ouija$exe" version | tr -d '\r')
[ "$got" = "ouija $v" ] || fail "the $os/$arch binary says '$got', want 'ouija $v'"
got=$("$bin/ouija-mcp$exe" --version | tr -d '\r')
[ "$got" = "ouija-mcp $v" ] || fail "the $os/$arch ouija-mcp says '$got', want 'ouija-mcp $v'"
SHIPPED_OUIJA="$bin/ouija$exe" go test -count=1 -tags shipped ./internal/shipped

echo "$name: ok"
