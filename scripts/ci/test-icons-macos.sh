#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests, for Terminal.app, that ouija never shows a box, or nothing, where an icon
# should be, and that `ouija font install` makes the icons show. Terminal reads the fonts
# when it starts: one that was open during the install keeps the plain symbols, and the
# icons come when it is quit and opened again.
#
# Two parts. The first always runs: what `ouija font install` leaves on the machine, and
# that `ouija font remove` takes it away. The second draws: shots of the window, each
# compared with another taken in the same Terminal, so no picture is kept in the
# repository. A hosted Mac asks leave to record the screen, which nobody is there to
# give, so a probe tries a capture first and the second part runs only if it works: the
# job says so in its log, never in silence.
#
#   boxes       OUIJA_ICONS=always before any font: what a broken icon looks like
#   plain       OUIJA_ICONS=plain
#   before      ouija as it is, before the font: must look like "plain"
#   open-plain  OUIJA_ICONS=plain, in the Terminal that was open during the install
#   open        ouija as it is, there too: must look like "open-plain"
#   open-icons  OUIJA_ICONS=always there: what Terminal does with a font it did not load
#               when it started, for whoever reads it
#   icons       OUIJA_ICONS=always in a Terminal opened after the install
#   hack-plain  OUIJA_ICONS=plain there
#   after       ouija as it is, there: must look like "icons"
#   symbols     every icon by itself, there: none empty, none a box
#
# Run by icons.yml on macos-latest, and by hand: OUIJA=./ouija bash scripts/ci/test-icons-macos.sh
# (it changes the font of your Terminal's default profile: run it on a spare Mac).
set -euo pipefail

: "${OUIJA:?set OUIJA to the ouija binary}"
OUIJA="$(cd "$(dirname "$OUIJA")" && pwd)/$(basename "$OUIJA")"
out="${SHOTS:-$(mktemp -d)}"
mkdir -p "$out"
unset OUIJA_ICONS OUIJA_ROUND TERM_PROGRAM SSH_CONNECTION
export SHELL=/bin/zsh OUIJA_NO_ANIMATION=1 LC_ALL=en_US.UTF-8
source_go="$(cd "$(dirname "$0")/../.." && pwd)/internal/workspace/icons.go"

fail() {
  echo "::error::$1" >&2
  echo "pictures kept in $out" >&2
  exit 1
}

# What the windows show: two projects, with a pinned tab and one split in two, so that
# most icons are on screen; and the font offered already, so that no box covers them.
mkdir -p "$HOME/.local/state/ouija"
mkdir -p "$out/proj/shop/src" "$out/proj/site"
cat >"$HOME/.local/state/ouija/workspace.json" <<JSON
{"version":1,"iconsAsked":true,"projects":[
 {"name":"shop","pinned":true,"tabs":[
  {"name":"cart","pinned":true,"folders":["$out/proj/shop","$out/proj/shop/src"],"note":"check the totals"},
  {"name":"search","folders":["$out/proj/shop"]}]},
 {"name":"site","tabs":[{"name":"home","folders":["$out/proj/site"]}]}]}
JSON
cp "$HOME/.local/state/ouija/workspace.json" "$out/state.json"

# want_icons TEXT: what ouija doctor says in a window of Terminal. It has to run inside
# one: ouija looks at the terminal it was started from, and at the font of its window.
want_icons() {
  local got="" i
  rm -f "$out/doctor.txt" "$out/doctor.done"
  open_win "'$OUIJA' doctor >'$out/doctor.txt' 2>&1; touch '$out/doctor.done'"
  for i in $(seq 60); do [ ! -e "$out/doctor.done" ] || break; sleep 1; done
  [ -e "$out/doctor.done" ] || fail "ouija doctor did not end in a window of Terminal"
  got=$(grep ' icons ' "$out/doctor.txt" || true)
  echo "  doctor: $got"
  case "$got" in *"$1"*) ;; *) fail "ouija doctor says '$got', want '$1'" ;; esac
}

# open COMMAND: a Terminal window running the command. It is opened as a .command
# file with `open`, not driven by AppleScript: a hosted Mac leaves Apple Events to
# Terminal unanswered (they time out), and the test must not depend on them. Every
# window opens at the same place, and the shots are only compared with each other.
n_win=0
open_win() {
  n_win=$((n_win + 1))
  local f="$out/win$n_win.command"
  cp "$out/state.json" "$HOME/.local/state/ouija/workspace.json"
  printf '#!/bin/zsh\nexport OUIJA_NO_ANIMATION=1\n[ -f "$HOME/.zshrc" ] && . "$HOME/.zshrc"\n%s\n' "$1" >"$f"
  chmod +x "$f"
  open -a Terminal "$f"
  sleep 3
  # Always the same place, whatever windows were open before: a window opened by
  # `open` cascades from the last one.
  osascript -e 'with timeout of 20 seconds' -e 'tell application "Terminal" to set bounds of front window to {0, 40, 900, 600}' -e 'end timeout' >/dev/null 2>&1 || true
}
shut() {
  pkill -f "$OUIJA" 2>/dev/null || true
  killall Terminal 2>/dev/null || true
  sleep 3
}
# stop: ends the ouija of the last window, and leaves Terminal open.
stop() {
  pkill -f "$OUIJA" 2>/dev/null || true
  sleep 2
}
shot() {
  sleep 10
  # Inside the window, below its title (whose text changes from one window to the
  # next) and to the right of the window of an earlier start that may be behind it: the
  # sidebar with the projects, the tabs and the terminals below them.
  screencapture -x -R10,84,560,280 "$1"
}

apart() {
  local n sa sb
  # compare takes pictures of two sizes for the same, and says 0: look at the size.
  sa=$(magick identify -format '%wx%h' "$1" 2>/dev/null || echo "?")
  sb=$(magick identify -format '%wx%h' "$2" 2>/dev/null || echo "?")
  [ "$sa" = "$sb" ] && [ "$sa" != "?" ] || fail "pictures of another size ($1 is $sa, $2 is $sb)"
  n=$(compare -metric AE -fuzz 12% "$1" "$2" null: 2>&1 || true)
  n="${n%% *}"
  n="${n%%.*}" # ImageMagick 7 counts with decimals (7722.04)
  case $n in
    '' | *[!0-9]*) fail "pictures that cannot be compared ($1, $2): $n" ;;
  esac
  echo "$n"
}
# A comparison that fails is written down and the test goes on, so that one run
# shows every picture that is wrong; the test still ends with an error (see the end).
wrong=0
wrong_note() {
  echo "::error::$1" >&2
  wrong=$((wrong + 1))
}
# The limit is 10 pixels, both ways: the same window twice measures 0 here, and the icons
# of this Terminal are small (the one icon that changes between plain and icons is 15
# pixels), so a limit of 50 would not tell the icons from the plain symbols.
same() {
  local n
  n=$(apart "$out/$1.png" "$out/$2.png")
  echo "  $1 vs $2: $n pixels apart (want few)"
  [ "$n" -le 10 ] || wrong_note "$3 ($1 differs from $2 by $n pixels)"
}
differ() {
  local n
  n=$(apart "$out/$1.png" "$out/$2.png")
  echo "  $1 vs $2: $n pixels apart (want many)"
  [ "$n" -gt 10 ] || wrong_note "$3 ($1 and $2 look the same: $n pixels apart)"
}

# The probe: can this machine take a picture of its screen, and is it a picture?
visual=0
if screencapture -x -R0,0,700,160 "$out/probe.png" 2>/dev/null && [ -s "$out/probe.png" ] &&
  [ "$(magick "$out/probe.png" -format '%[fx:minima!=maxima?1:0]' info: 2>/dev/null)" = 1 ]; then
  visual=1
  echo "screen capture works here: the pictures part runs"
else
  echo "::warning::screen capture does not work on this machine (no leave to record the screen): only the state of the install is tested, not what Terminal draws"
fi

# terminal_ready: Terminal started and answering Apple Events. One that was just
# started, or closed and started again by an AppleScript, does not answer for a while,
# and the AppleScript of the installer would time out. Waits up to two minutes, then
# stops the test: it never goes on as if it were ready.
terminal_ready() {
  local i said
  open -a Terminal
  for i in $(seq 1 24); do
    if said=$(osascript -e 'with timeout of 10 seconds' -e 'tell application "Terminal" to get name of default settings' -e 'end timeout' 2>&1); then
      return 0
    fi
    echo "  Terminal does not answer yet ($i/24): $said"
    sleep 5
  done
  # What the machine looks like, for whoever reads the failure: a dialog in front of
  # Terminal, or Terminal not running at all, would explain the silence.
  screencapture -x "$out/terminal-stuck.png" 2>/dev/null || true
  pgrep -lf Terminal | head -5 >&2 || true
  log show --last 3m --predicate 'process == "tccd" OR process == "Terminal"' --style compact 2>/dev/null | tail -25 >&2 || true
  fail "Terminal does not answer Apple Events after two minutes"
}
terminal_ready

# set_font NAME: the font of Terminal's default profile, asked back of Terminal itself:
# its preferences file is written late.
set_font() {
  local face i
  # A font that was only just copied is not known to the system for a moment, and
  # Terminal then keeps its own without a word.
  for i in 1 2 3 4 5 6 7 8 9 10; do
    osascript -e 'with timeout of 30 seconds' -e "tell application \"Terminal\" to set font name of default settings to \"$1\"" -e 'end timeout' >/dev/null 2>&1 || fail "could not set the font of Terminal to $1"
    face=$(osascript -e 'with timeout of 30 seconds' -e 'tell application "Terminal" to get font name of default settings' -e 'end timeout' 2>&1 || true)
    echo "  the font of Terminal's default profile: $face"
    case "$face" in *"${1%%-*}"*) return 0 ;; esac
    sleep 2
  done
  fail "the font of Terminal's default profile is '$face', not $1: the test proves nothing"
}
fonts="$HOME/Library/Fonts"

# symbols FILE: a picture of every icon in cells of its own, eight a row, in the font
# Terminal has now. The first cell is a character no font has (what a missing one looks
# like). Two blocks, in the corners of $sym_cols by $sym_rows cells, say where the cells are.
sym_cols=40
sym_rows=14
symbols() {
  local i=0 h
  sym_list="10fffd $(sed -n 's/^const nerdChars = "\(.*\)"/\1/p' "$source_go") e0b6 e0b4"
  {
    printf '\033[2J\033[?25l'
    printf '\033[1;1H\033[38;5;201m\xe2\x96\x88\033[%d;%dH\xe2\x96\x88\033[0m' "$sym_rows" "$sym_cols"
    for h in $sym_list; do
      printf '\033[%d;%dH%b' $((3 + i / 8 * 2)) $((5 + i % 8 * 4)) "$(utf8 "$h")"
      i=$((i + 1))
    done
  } >"$out/page"
  [ "$i" -ge 15 ] || fail "only $i symbols read from $source_go"
  open_win "clear; cat '$out/page'; sleep 60"
  sleep 10
  screencapture -x -R0,40,900,560 "$1"
  shut
}
# symbols_drawn FILE: each icon of that picture has something in its cell, and not what
# Terminal draws for a character that no font has.
symbols_drawn() {
  local box w h x y i=0 c cx cy ink miss empty="" boxed=""
  box=$(magick "$1" -alpha off -fuzz 30% -fill white -opaque '#ff00ff' -fill black +opaque white -format '%@' info:)
  w=${box%%x*}; h=${box#*x}; h=${h%%+*}; x=${box#*+}; y=${x#*+}; x=${x%%+*}
  echo "  the cells: $sym_cols by $sym_rows in $box"
  [ "$w" -ge $((sym_cols * 4)) ] && [ "$h" -ge $((sym_rows * 8)) ] || fail "the blocks that mark the cells were not found in $1 ($box): the test proves nothing"
  # Two cells wide: an icon may go over the one after it, which is empty.
  for c in $sym_list; do
    cx=$((x + (4 + i % 8 * 4) * w / sym_cols))
    cy=$((y + (2 + i / 8 * 2) * h / sym_rows))
    magick "$1" -alpha off -crop "$((2 * w / sym_cols))x$((h / sym_rows))+$cx+$cy" +repage "$out/cell.png"
    if [ "$i" = 0 ]; then
      cp "$out/cell.png" "$out/cell-missing.png"
    else
      # How far its lightest pixel is from its darkest, out of 100: 0 is an empty cell.
      ink=$(magick "$out/cell.png" -colorspace Gray -format '%[fx:int(100*(maxima-minima))]' info:)
      miss=$(apart "$out/cell.png" "$out/cell-missing.png")
      if [ "$ink" -lt 15 ]; then empty="$empty $c"; elif [ "$miss" -le 5 ]; then boxed="$boxed $c"; fi
    fi
    i=$((i + 1))
  done
  rm -f "$out/cell.png" "$out/cell-missing.png"
  [ -z "$empty" ] || wrong_note "Terminal draws nothing for:$empty"
  [ -z "$boxed" ] || wrong_note "Terminal draws the box of a missing character for:$boxed"
  if [ -z "$empty$boxed" ]; then echo "  $((i - 1)) symbols looked at, one by one: all drawn"; fi
}
# utf8 HEX: the character, as printf %b takes it: the bash of a Mac (3.2) has no \u. Every
# icon is in the range of three bytes, and the character no font has in that of four.
utf8() {
  local n=$((16#$1))
  if [ "$n" -gt 65535 ]; then
    printf '\\x%02x\\x%02x\\x%02x\\x%02x' $((0xf0 | n >> 18)) $((0x80 | (n >> 12 & 0x3f))) $((0x80 | (n >> 6 & 0x3f))) $((0x80 | (n & 0x3f)))
    return
  fi
  printf '\\x%02x\\x%02x\\x%02x' $((0xe0 | n >> 12)) $((0x80 | (n >> 6 & 0x3f))) $((0x80 | (n & 0x3f)))
}

echo "-> before the font"
want_icons "plain symbols"
shut
if [ "$visual" = 1 ]; then
  open_win "env OUIJA_ICONS=always '$OUIJA'"; shot "$out/boxes.png"; shut
  open_win "env OUIJA_ICONS=plain '$OUIJA'"; shot "$out/plain.png"; shut
  open_win "'$OUIJA'"; shot "$out/before.png"; shut
fi

echo "-> ouija font install, with Terminal open"
terminal_ready
TERM_PROGRAM=Apple_Terminal "$OUIJA" font install
[ -f "$fonts/HackNerdFontMono-Regular.ttf" ] || fail "the font is not in ~/Library/Fonts"
grep -q "OUIJA_ICONS=nerd" "$HOME/.zshrc" || fail "the installer did not turn OUIJA_ICONS=nerd on in ~/.zshrc"
face=$(osascript -e 'with timeout of 30 seconds' -e 'tell application "Terminal" to get font name of default settings' -e 'end timeout' 2>&1 || true)
echo "  the font of Terminal's default profile: $face"
case "$face" in *Hack*) ;; *) fail "the font of Terminal's default profile is '$face', not Hack" ;; esac
# The Terminal that was open then: a new window of it is not enough.
want_icons "plain symbols"
if [ "$visual" = 1 ]; then
  open_win "env OUIJA_ICONS=plain '$OUIJA'"; shot "$out/open-plain.png"; stop
  open_win "'$OUIJA'"; shot "$out/open.png"; stop
  open_win "env OUIJA_ICONS=always '$OUIJA'"; shot "$out/open-icons.png"; stop
fi
shut

echo "-> Terminal quit and opened again"
want_icons "Nerd Font icons"
shut
if [ "$visual" = 1 ]; then
  open_win "env OUIJA_ICONS=always '$OUIJA'"; shot "$out/icons.png"; shut
  open_win "env OUIJA_ICONS=plain '$OUIJA'"; shot "$out/hack-plain.png"; shut
  open_win "'$OUIJA'"; shot "$out/after.png"; shut
  symbols "$out/symbols.png"
  args=()
  for k in boxes plain before open-plain open open-icons icons hack-plain after; do args+=(-label "$k" "$out/$k.png"); done
  # A font for the names: montage finds none by itself on a Mac, and leaves them out.
  label_font=()
  for f in /System/Library/Fonts/Helvetica.ttc /System/Library/Fonts/Supplemental/Arial.ttf /Library/Fonts/Arial.ttf; do
    if [ -f "$f" ]; then label_font=(-font "$f"); break; fi
  done
  magick montage ${label_font[@]+"${label_font[@]}"} "${args[@]}" -tile 3x3 -geometry +6+6 -background '#222' -fill white -pointsize 16 "$out/terminal-app-sheet.png" || true
  if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    echo '- **Terminal.app**: see the artifact `icon-shots-macos`: `terminal-app-sheet.png`, and `symbols.png` for every icon by itself' >>"$GITHUB_STEP_SUMMARY"
  fi
  symbols_drawn "$out/symbols.png"
  differ boxes plain "forcing the icons with the font of Terminal as it was shows no boxes, so the test proves nothing"
  differ icons boxes "Terminal draws the icons the same as boxes: the font was not set, or the test proves nothing"
  differ icons hack-plain "icons and plain symbols look the same"
  same before plain "icons were drawn before the font was there: boxes for the user"
  same open open-plain "icons were drawn in a Terminal that was open before the font was there"
  same after icons "a Terminal opened after the install does not draw the icons"
fi

# Who set a Nerd Font in Terminal by hand has the icons with nothing to install or set.
echo "-> a Nerd Font in the profile, and nothing of ouija in ~/.zshrc"
cp "$HOME/.zshrc" "$out/zshrc"
grep -v OUIJA_ICONS "$out/zshrc" >"$HOME/.zshrc" || true
want_icons "Nerd Font icons"
shut
cp "$out/zshrc" "$HOME/.zshrc"

# OUIJA_ICONS=nerd stays in ~/.zshrc: the user can pick another font in Terminal, and
# every icon is then a box, so ouija reads the font of the window and goes back to the
# plain symbols; the installer sets the Nerd Font again.
echo "-> the user picks Menlo in Terminal, OUIJA_ICONS=nerd still on"
terminal_ready
set_font Menlo-Regular
want_icons "plain symbols"
shut
if [ "$visual" = 1 ]; then
  open_win "env OUIJA_ICONS=plain '$OUIJA'"; shot "$out/menlo-plain.png"; shut
  open_win "'$OUIJA'"; shot "$out/menlo.png"; shut
  same menlo menlo-plain "ouija drew icons with Menlo as the font of Terminal: boxes for the user"
fi
echo "-> ouija font install sets the Nerd Font again"
terminal_ready
TERM_PROGRAM=Apple_Terminal "$OUIJA" font install
shut
want_icons "Nerd Font icons"

echo "-> the font is removed by hand, OUIJA_ICONS=nerd still on"
rm -f "$fonts/HackNerdFontMono-Regular.ttf"
want_icons "plain symbols"

echo "-> ouija font remove"
TERM_PROGRAM=Apple_Terminal "$OUIJA" font remove
[ ! -f "$fonts/HackNerdFontMono-Regular.ttf" ] || fail "ouija font remove left the font in ~/Library/Fonts"
if grep -q "OUIJA_ICONS=nerd" "$HOME/.zshrc" 2>/dev/null; then fail "ouija font remove left OUIJA_ICONS=nerd in ~/.zshrc"; fi
want_icons "plain symbols"
shut
if [ "$wrong" -gt 0 ]; then
  echo "pictures kept in $out" >&2
  fail "$wrong picture comparison(s) failed, see above"
fi
echo "icons (Terminal.app): ok"
