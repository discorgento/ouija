#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests the update people will get: the release published before TAG, as
# downloaded, runs `ouija update`, ends on TAG, and can go back. Run by
# installers.yml on every system once TAG is out, and by hand the same way:
# TAG=v1.0.0 sh scripts/ci/test-update.sh (needs gh and go; on macOS and
# Windows also TRUST_SYSTEM=1, on a throwaway machine only).
set -eu

repo=discorgento/ouija
cd "$(dirname "$0")/../.."
: "${TAG:?TAG must name the release to update to, such as v1.0.0}"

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
gh release download "$previous" --repo "$repo" --dir "$tmp" --pattern "$name.$ext"
if [ "$ext" = zip ]; then
  # Windows' own tar reads a zip; Git's bash may have no unzip.
  "$SYSTEMROOT/System32/tar.exe" -xf "$tmp/$name.$ext" -C "$tmp"
else
  tar -xzf "$tmp/$name.$ext" -C "$tmp"
fi

echo "→ $previous updates to $TAG, and goes back"
OLD_OUIJA="$tmp/$name" NEW_VERSION="${TAG#v}" \
  go test -run '^TestThePublishedOuijaUpdatesFromGitHub$' -count=1 -v -timeout 12m -tags shipped ./internal/shipped/upgrade

echo "update from $previous to $TAG: ok"
