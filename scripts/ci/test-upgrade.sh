#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests that the ouija published before TAG installs TAG's real archives, on
# this system (internal/shipped/upgrade). TAG may still be a pre-release, which
# is how release.yml asks before users get it; installers.yml asks it of the
# latest release. Needs gh and go: TAG=v1.0.0 sh scripts/ci/test-upgrade.sh
# On macOS and Windows it changes the system's certificates, so it needs
# TRUST_SYSTEM=1: set it on a throwaway machine only.
set -eu

repo=discorgento/ouija
: "${TAG:?TAG must name the new release, such as v1.0.0}"
cd "$(dirname "$0")/../.."

fail() {
  echo "::error::$1" >&2
  exit 1
}

case "$(uname -s)" in
  Darwin) os=darwin ext=tar.gz ;;
  Linux) os=linux ext=tar.gz ;;
  MINGW* | MSYS* | CYGWIN*) os=windows ext=zip ;;
  *) fail "no release for $(uname -s)" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) fail "no release for $(uname -m)" ;;
esac

previous=$(gh release list --repo "$repo" --exclude-drafts --exclude-pre-releases --limit 10 \
  --json tagName --jq "[.[].tagName | select(. != \"$TAG\")][0]")
[ -n "$previous" ] && [ "$previous" != null ] || fail "no release before $TAG"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
name="ouija_${previous#v}_${os}_${arch}"
gh release download "$previous" --repo "$repo" --dir "$tmp/old" --pattern "$name.$ext"
if [ "$ext" = zip ]; then
  "$SYSTEMROOT/System32/tar.exe" -xf "$tmp/old/$name.$ext" -C "$tmp/old"
else
  tar -xzf "$tmp/old/$name.$ext" -C "$tmp/old"
fi
gh release download "$TAG" --repo "$repo" --dir "$tmp/new" --pattern "ouija_*_${os}_${arch}.$ext" --pattern SHA256SUMS

echo "→ $previous installs $TAG"
OLD_OUIJA="$tmp/old/$name" NEW_DIST="$tmp/new" NEW_VERSION="${TAG#v}" \
  go test -run '^TestThePublishedOuijaInstallsTheNewOne$' -count=1 -v -timeout 12m -tags shipped ./internal/shipped/upgrade
