#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests, for iTerm2, that ouija sees the font of the profile: the plain symbols until a
# Nerd Font is chosen there, and the icons, really drawn, once it is. The profile runs a
# script of the test instead of a shell, so nothing has to drive iTerm2, and what ouija
# says is read from a file.
#
# Run by screen.yml on macos-latest, after test-icons-macos.sh, and by hand:
#   OUIJA=./ouija bash scripts/ci/test-icons-iterm.sh
# (it replaces the preferences of iTerm2: run it on a spare Mac).
set -euo pipefail

: "${OUIJA:?set OUIJA to the ouija binary}"
OUIJA="$(cd "$(dirname "$OUIJA")" && pwd)/$(basename "$OUIJA")"
out="${SHOTS:-$(mktemp -d)}"
mkdir -p "$out"
fonts="$HOME/Library/Fonts"
run="$out/iterm-run.sh"

fail() {
  echo "::error::iTerm2: $1" >&2
  # What is on the screen tells why: a question nobody answers, or no iTerm2 at all. It
  # must not hang as well.
  screencapture -x "$out/iterm-failed.png" 2>/dev/null &
  sleep 5
  pgrep -lf -i iterm >&2 || true
  exit 1
}
[ -d /Applications/iTerm.app ] || fail "it is not installed"

mkdir -p "$HOME/.local/state/ouija"
echo '{"version":1,"iconsAsked":true,"projects":[{"name":"shop","pinned":true,"tabs":[{"name":"cart","folders":["/tmp"]}]}]}' >"$HOME/.local/state/ouija/workspace.json"

# profile FONT: the preferences of iTerm2, with one profile in that font.
profile() {
  cat >"$out/iterm.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Default Bookmark Guid</key><string>ouija-test</string>
  <key>SUEnableAutomaticChecks</key><false/>
  <key>PromptOnQuit</key><false/>
  <key>OnlyWhenMoreTabs</key><false/>
  <key>NoSyncTipsDisabled</key><true/>
  <key>NoSyncPermissionToShowTip</key><false/>
  <key>NoSyncOnboardingWindowHasBeenShown</key><true/>
  <key>New Bookmarks</key><array><dict>
    <key>Name</key><string>Default</string>
    <key>Guid</key><string>ouija-test</string>
    <key>Normal Font</key><string>$1 12</string>
    <key>Custom Command</key><string>Yes</string>
    <key>Command</key><string>/bin/bash $run</string>
    <key>Columns</key><integer>100</integer>
    <key>Rows</key><integer>30</integer>
    <key>Close Sessions On End</key><false/>
  </dict></array>
</dict></plist>
PLIST
  defaults import com.googlecode.iterm2 "$out/iterm.plist"
}
shut() {
  pkill -f "$OUIJA" 2>/dev/null || true
  killall iTerm2 2>/dev/null || true
  pkill -f iTermServer 2>/dev/null || true
  sleep 3
}
# start_iterm: open waits for the app to say it is up, which it never does behind a
# question on the screen, so it is not waited for.
start_iterm() { open -a iTerm & }
# in_iterm COMMAND: runs it in a window of an iTerm2 just started, and waits for its end.
in_iterm() {
  local i
  rm -f "$out/iterm.done"
  printf '#!/bin/bash\nexport OUIJA_NO_ANIMATION=1 SHELL=/bin/zsh\nunset OUIJA_ICONS\n%s\ntouch "%s"\nsleep 120\n' "$1" "$out/iterm.done" >"$run"
  start_iterm
  for i in $(seq 120); do [ ! -e "$out/iterm.done" ] || return 0; sleep 1; done
  fail "what runs in its window did not end: $1"
}
# want TEXT: what ouija doctor says of the icons there.
want() {
  local got
  in_iterm "'$OUIJA' doctor >'$out/iterm-doctor.txt' 2>&1"
  shut
  got=$(grep ' icons ' "$out/iterm-doctor.txt" || true)
  echo "  doctor: $got"
  case "$got" in *"$1"*) ;; *) fail "ouija doctor says '$got', want '$1'" ;; esac
}
# shot NAME ICONS: a picture of ouija there.
shot() {
  printf '#!/bin/bash\nexport OUIJA_NO_ANIMATION=1 %s\nexec "%s"\n' "$2" "$OUIJA" >"$run"
  start_iterm
  sleep 12
  screencapture -x "$out/$1.png"
  shut
}

rm -f "$fonts"/HackNerdFontMono-*.ttf
shut
echo "-> iTerm2 in Monaco, with no Nerd Font"
profile Monaco
want "the icon font is not installed"

echo "-> ouija font install, in iTerm2"
in_iterm "'$OUIJA' font install >'$out/iterm-install.txt' 2>&1"
shut
cat "$out/iterm-install.txt"
[ -f "$fonts/HackNerdFontMono-Regular.ttf" ] || fail "the font is not in ~/Library/Fonts"
grep -q "Profiles > Text > Font" "$out/iterm-install.txt" || fail "the installer does not say where to choose the font"
want "a Nerd Font is installed, but not in use here"

echo "-> the user chooses it"
profile HackNFM-Regular
want "Nerd Font icons"
shot iterm-after "OUIJA_TEST=1"
shot iterm-icons "OUIJA_ICONS=always"
shot iterm-plain "OUIJA_ICONS=plain"
apart() { n=$(compare -metric AE -fuzz 12% "$out/$1.png" "$out/$2.png" null: 2>&1 || true); n="${n%% *}"; echo "${n%%.*}"; }
same=$(apart iterm-after iterm-icons)
other=$(apart iterm-after iterm-plain)
echo "  after vs icons: $same pixels apart, after vs plain: $other pixels apart"
case "$same$other" in '' | *[!0-9]*) fail "pictures that cannot be compared" ;; esac
[ "$other" -gt "$((same + 50))" ] || fail "the pictures do not tell the icons from the plain symbols"

echo "-> the user goes back to Monaco"
profile Monaco
want "a Nerd Font is installed, but not in use here"
"$OUIJA" font remove
echo "icons (iTerm2): ok"
