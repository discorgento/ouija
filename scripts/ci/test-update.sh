#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests the update people will get: the release published before TAG, as
# downloaded, runs `ouija update`, ends on TAG, and can go back. Run by
# release.yml on every system once TAG is out, and by hand the same way:
# TAG=v1.0.0 sh scripts/ci/test-update.sh (needs gh).
set -eu

repo=discorgento/ouija
: "${TAG:?TAG must name the release to update to, such as v1.0.0}"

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
ouija="$tmp/$name/ouija$exe"

mkdir "$tmp/home"
export HOME="$tmp/home" XDG_CACHE_HOME="$tmp/home/cache" XDG_CONFIG_HOME="$tmp/home/config" XDG_STATE_HOME="$tmp/home/state"
version() { "$ouija" version | tr -d '\r'; }

echo "→ $previous updates to $TAG"
# The updater asks GitHub with no token, and shared runners may be rate-limited.
tries=0
until "$ouija" update && [ "$(version)" = "ouija ${TAG#v}" ]; do
  tries=$((tries + 1))
  [ "$tries" -lt 5 ] || fail "$previous did not update to $TAG: it says '$(version)'"
  sleep 60
done

echo "→ and goes back"
"$ouija" update --rollback
[ "$(version)" = "ouija ${previous#v}" ] || fail "after a rollback it says '$(version)', want $previous"

echo "update from $previous to $TAG: ok"
