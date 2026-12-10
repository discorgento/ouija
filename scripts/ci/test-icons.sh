#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests, in real terminals, that ouija never shows a box where an icon should be.
# A terminal reads the fonts of the machine when it starts: a font installed
# after it is not drawn, and ouija must keep the plain symbols until the terminal
# is opened again. For each terminal given (xterm, terminator, gnome-terminal), on a virtual
# display with only a plain font:
#
#   boxes   OUIJA_ICONS=nerd with no icon font      what a broken icon looks like
#   plain   OUIJA_ICONS=plain                       the symbols every terminal shows
#   stale   the terminal opened, then the font installed, then ouija run in it:
#           must look like "plain", never like "boxes"
#   fresh   the terminal opened after the font: must look like "icons"
#   icons   OUIJA_ICONS=nerd with the font          the real icons
#
# Each shot is the corner of the screen with the first button of the board, so
# the terminal being tested is its own measure and no image is kept in the
# repository. Run by icons.yml under xvfb-run, and by hand the same way:
#   OUIJA=./ouija xvfb-run -a dbus-run-session -- bash scripts/ci/test-icons.sh xterm terminator gnome-terminal
set -euo pipefail

: "${OUIJA:?set OUIJA to the ouija binary}"
OUIJA=$(realpath "$OUIJA")
terms=("$@")
[ ${#terms[@]} -gt 0 ] || terms=(xterm terminator gnome-terminal)
: "${DISPLAY:?needs a display: run it under xvfb-run}"

# ImageMagick 7 (brew, Arch) has one command, magick; 6 (Ubuntu 24.04) has the old ones.
if command -v magick >/dev/null; then
  identify() { magick identify "$@"; }
  montage() { magick montage "$@"; }
fi

work=$(mktemp -d)
out="${SHOTS:-$work/shots}"
mkdir -p "$out"
tpid=""
gtpid=""
cleanup() {
  [ -z "$tpid" ] || kill "$tpid" 2>/dev/null || true
  [ -z "$gtpid" ] || kill "$gtpid" 2>/dev/null || true
  rm -rf "$work/home" "$work/base" "$work/cache"
}
trap cleanup EXIT

fail() {
  echo "::error::$1" >&2
  echo "pictures kept in $out" >&2
  exit 1
}

# The machine of a user with no icon font: one plain font, a home of its own, and
# the question about the font already answered, so that no box covers the board.
mono=$(fc-list "DejaVu Sans Mono" file | cut -d: -f1 | head -4)
[ -n "$mono" ] || fail "no DejaVu Sans Mono on this machine"
mkdir -p "$work/home/data/fonts" "$work/home/state/ouija" "$work/home/cfg" "$work/base" "$work/cache" "$work/proj"
# shellcheck disable=SC2086
cp $mono "$work/base/"
printf '<?xml version="1.0"?><fontconfig><dir>%s</dir><dir>%s</dir><cachedir>%s</cachedir></fontconfig>' \
  "$work/base" "$work/home/data/fonts" "$work/cache" >"$work/fonts.conf"
echo '{"iconsAsked":true}' >"$work/home/state/ouija/workspace.json"
export HOME="$work/home" XDG_STATE_HOME="$work/home/state" XDG_CONFIG_HOME="$work/home/cfg" \
  XDG_DATA_HOME="$work/home/data" FONTCONFIG_FILE="$work/fonts.conf" SHELL=/bin/bash
unset TERM_PROGRAM GHOSTTY_RESOURCES_DIR GHOSTTY_BIN_DIR KITTY_WINDOW_ID WEZTERM_PANE \
  WEZTERM_EXECUTABLE SSH_CONNECTION OUIJA_ICONS OUIJA_ROUND WT_SESSION
fc-cache -f
cd "$work/proj"

# crop is the corner of the screen a shot keeps, below the title bar the terminal
# draws, whose text changes from one run to the next.
crop="480x80+0+0"

# open TERMINAL COMMAND...: the terminal in the corner of the screen, running the
# command; its pid is in $tpid.
open() {
  local t=$1
  shift
  case $t in
    terminator) crop="480x80+0+26" ;;
    *) crop="480x80+0+0" ;;
  esac
  case $t in
    xterm) xterm -T ouija-test -geometry 90x28+0+0 -fa "DejaVu Sans Mono" -fs 11 -e "$@" & ;;
    terminator) terminator --no-dbus -T ouija-test --geometry=900x520+0+0 -x "$@" & ;;
    gnome-terminal)
      # One server holds every window, and it reads the fonts when it starts: it
      # is the terminal that makes the bug, so it is started by hand here and
      # stopped by shut.
      server=$(command -v gnome-terminal-server || echo /usr/libexec/gnome-terminal-server)
      [ -x "$server" ] || fail "no gnome-terminal-server"
      if [ -z "$gtpid" ]; then
        "$server" &
        gtpid=$!
        sleep 2
      fi
      gnome-terminal --wait --title=ouija-test --geometry=90x28+0+0 -- "$@" &
      ;;
    *) fail "no way to open $t yet" ;;
  esac
  tpid=$!
}

# shut: closes the terminal opened.
shut() {
  kill "$tpid" 2>/dev/null || true
  wait "$tpid" 2>/dev/null || true
  tpid=""
  # A server left running would keep the fonts it read when it started: only the
  # one this script started is stopped, never one of the person running it.
  if [ -n "$gtpid" ]; then
    kill "$gtpid" 2>/dev/null || true
    wait "$gtpid" 2>/dev/null || true
    gtpid=""
  fi
  sleep 1
}

# shot FILE: the corner of the screen, once the board has drawn.
shot() {
  sleep 8
  import -window root -crop "$crop" +repage "$1"
  # A picture of one colour is a terminal that has not drawn yet, or drew nothing: it
  # would pass every "differs from" below, and prove nothing. The first start of a
  # terminal is slow, so it gets one more try before the test says so.
  if blank "$1"; then
    echo "  $1 is blank: the terminal had not drawn yet? trying once more"
    sleep 12
    import -window root -crop "$crop" +repage "$1"
    blank "$1" && fail "$TERM_UNDER_TEST: nothing was drawn in the terminal ($1 is one colour), so the test proves nothing"
  fi
  return 0
}

# blank FILE: whether the picture is of one colour.
blank() {
  local sd
  sd=$(convert "$1" -colorspace gray -format '%[fx:standard_deviation]' info: 2>/dev/null) || return 1
  awk -v s="$sd" 'BEGIN { exit !(s < 0.005) }'
}

# fonts_report LABEL: which font fontconfig gives to the generic monospace, bold and
# not: the font that installing ours must not change, since the text of the terminal
# is drawn with it.
fonts_report() {
  echo "  fonts $1: monospace=$(fc-match monospace family style) bold=$(fc-match monospace:bold family style)"
  echo "  fonts $1: order=$(fc-match -s monospace family | head -4 | tr '\n' ',')"
}

# fresh_state: no answer to "do you see icons?" yet, as for someone who has just
# installed the font.
fresh_state() { echo '{"iconsAsked":true}' >"$work/home/state/ouija/workspace.json"; }

# answer KEY: types the key in the terminal in the corner. Xvfb has no window manager,
# so the keys go to the window under the pointer.
answer() {
  command -v xdotool >/dev/null || fail "no xdotool to answer the question of ouija"
  xdotool mousemove 200 150
  sleep 1
  xdotool key "$1"
  sleep 2
}

# apart A B: how many pixels differ between two pictures. A picture that cannot be
# compared (another size, a file that is not there) stops the test: it would read as
# no difference at all, and the test would pass without proving anything.
apart() {
  local n sa sb
  # compare takes pictures of two sizes for the same, and says 0: look at the size.
  sa=$(identify -format '%wx%h' "$1" 2>/dev/null || echo "?")
  sb=$(identify -format '%wx%h' "$2" 2>/dev/null || echo "?")
  [ "$sa" = "$sb" ] && [ "$sa" != "?" ] || fail "pictures of another size ($1 is $sa, $2 is $sb)"
  n=$(compare -metric AE -fuzz 12% "$1" "$2" null: 2>&1 || true)
  n="${n%% *}"
  case $n in
    '' | *[!0-9]*) fail "pictures that cannot be compared ($1, $2): $n" ;;
  esac
  echo "$n"
}

# same A B WHAT / differ A B WHAT: the assertions, with the picture names.
same() {
  local n
  n=$(apart "$out/$1.png" "$out/$2.png")
  echo "  $1 vs $2: $n pixels apart (want few)"
  [ "$n" -le 50 ] || fail "$TERM_UNDER_TEST: $3 ($1 differs from $2 by $n pixels)"
}
differ() {
  local n
  n=$(apart "$out/$1.png" "$out/$2.png")
  echo "  $1 vs $2: $n pixels apart (want many)"
  [ "$n" -gt 50 ] || fail "$TERM_UNDER_TEST: $3 ($1 and $2 look the same: $n pixels apart)"
}

# sheet NAME: the five shots of a terminal side by side with their names, one
# picture to look at, whatever the test says; and a line of the job summary.
sheet() {
  local k args=()
  for k in boxes plain stale fresh icons; do args+=(-label "$k" "$out/$k.png"); done
  montage "${args[@]}" -tile 1x5 -geometry +6+6 -background '#222' -fill white \
    -pointsize 16 "$out/$1-sheet.png" || true
  if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    echo "- **$1**: boxes, plain, stale, fresh, icons: see the artifact \`icon-shots\`, file \`$1-sheet.png\`" >>"$GITHUB_STEP_SUMMARY"
  fi
}

# fontconfig_lab: only reports. Installing the whole Hack Nerd Font Mono made it the
# first font of "monospace" here, so the text of every terminal that uses the system
# monospace font was drawn with it. This tries rules of fontconfig on a copy, to find
# the one that keeps Hack as a font to take icons from and nothing more.
fontconfig_lab() {
  local d="$work/lab" v
  rm -rf "$d"
  mkdir -p "$d/fonts" "$d/cache"
  curl -fsSL --retry 3 -o "$d/Hack.zip" "https://github.com/ryanoasis/nerd-fonts/releases/download/v3.5.1/Hack.zip" || return 0
  unzip -q -o -j "$d/Hack.zip" 'HackNerdFontMono-*.ttf' -d "$d/fonts" || return 0
  lab_rules() { # NAME -> the rules of the variant
    case $1 in
      none) ;;
      append) echo '<match target="pattern"><test name="family"><string>monospace</string></test><edit name="family" mode="append"><string>Hack Nerd Font Mono</string></edit></match>' ;;
      proportional) echo '<match target="scan"><test name="family"><string>Hack Nerd Font Mono</string></test><edit name="spacing" mode="assign"><const>proportional</const></edit></match>' ;;
      proportional-font) echo '<match target="font"><test name="family"><string>Hack Nerd Font Mono</string></test><edit name="spacing" mode="assign"><const>proportional</const></edit></match>' ;;
      family) echo '<match target="scan"><test name="family"><string>Hack Nerd Font Mono</string></test><edit name="family" mode="assign"><string>Nerd Icons Fallback</string></edit></match>' ;;
    esac
  }
  for v in none append proportional proportional-font family; do
    {
      echo '<?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd"><fontconfig>'
      echo '<include ignore_missing="yes">/etc/fonts/fonts.conf</include>'
      echo "<dir>$d/fonts</dir><cachedir>$d/cache-$v</cachedir>"
      lab_rules "$v"
      echo '</fontconfig>'
    } >"$d/$v.conf"
    echo "  lab $v: $(FONTCONFIG_FILE=$d/$v.conf fc-match -s monospace family 2>&1 | head -3 | tr '\n' ',') bold=$(FONTCONFIG_FILE=$d/$v.conf fc-match monospace:bold family 2>&1)"
  done
  echo "  lab Hack: $(fc-query "$d/fonts/HackNerdFontMono-Regular.ttf" 2>&1 | grep -E '^\s+(family|spacing|foundry|fontformat|width|weight|lang):' | tr -s ' ' | tr '\n' ';' | cut -c1-600)"
  echo "  lab DejaVu: $(fc-match -v 'DejaVu Sans Mono' 2>&1 | grep -E '^\s+(family|spacing|foundry|fontformat|width|weight|lang):' | tr -s ' ' | tr '\n' ';' | cut -c1-600)"
}
fontconfig_lab || true

for t in "${terms[@]}"; do
  TERM_UNDER_TEST=$t
  echo "→ $t"
  n=${t}
  rm -rf "$work/home/data/fonts/ouija" "$work/home/cfg/fontconfig"
  fc-cache -f

  open "$t" env OUIJA_ICONS=nerd "$OUIJA"
  shot "$out/$n-boxes.png"
  shut
  open "$t" env OUIJA_ICONS=plain "$OUIJA"
  shot "$out/$n-plain.png"
  shut

  # The terminal opens before the font exists, as the one of a user who installs it
  # from inside; it waits for the font, then runs ouija.
  go="$work/go-$n"
  rm -f "$go"
  open "$t" sh -c "while [ ! -e '$go' ]; do sleep 0.2; done; exec '$OUIJA'"
  sleep 4
  fonts_report "before the font"
  "$OUIJA" install --with-font --no-path --no-chat >/dev/null
  fc-cache -f
  fonts_report "after the font"
  touch "$go"
  shot "$out/$n-stale.png"
  shut

  if [ "$t" = xterm ]; then
    open "$t" "$OUIJA"
    shot "$out/$n-fresh.png"
    shut
  else
    # A guess that a terminal draws the icons is only a guess: ouija asks whether the
    # user sees them, and keeps the plain symbols until the answer is yes.
    fresh_state
    open "$t" "$OUIJA"
    shot "$out/$n-ask.png"
    answer y
    shot "$out/$n-fresh.png"
    shut
    # The answer is kept: the next window draws the icons with no question.
    open "$t" "$OUIJA"
    shot "$out/$n-again.png"
    shut
    # And the answer no keeps the plain symbols, in the same terminal and fonts.
    fresh_state
    open "$t" "$OUIJA"
    sleep 8
    answer n
    shot "$out/$n-no.png"
    shut
    open "$t" "$OUIJA"
    shot "$out/$n-no-again.png"
    shut
  fi
  open "$t" env OUIJA_ICONS=nerd "$OUIJA"
  shot "$out/$n-icons.png"
  shut

  # The names the assertions read are per terminal.
  extra=()
  [ "$t" = xterm ] || extra=(ask again no no-again)
  for k in boxes plain stale fresh icons "${extra[@]}"; do mv "$out/$n-$k.png" "$out/$k.png"; done
  sheet "$n"
  differ boxes plain "forcing the icons with no font on screen shows no boxes, so the test proves nothing"
  same stale plain "icons were drawn that the terminal had not loaded: boxes for the user"
  if [ "$t" = xterm ]; then
    # xterm draws only the font it was given: a symbol that font lacks is a box, however
    # many fonts the machine has, so ouija must keep the plain symbols there even with
    # the font installed and loaded.
    same fresh plain "ouija drew icons in a terminal that draws only its own font: boxes for the user"
  else
    differ icons boxes "the picture of the terminal does not tell icons from boxes, so the test proves nothing"
    differ icons plain "icons and plain symbols look the same"
    same fresh icons "the icons were not drawn after the user answered that they see them"
    same again icons "the answer of the user was not kept: the next window does not draw the icons"
    same no plain "icons were drawn after the user answered that they see boxes"
    same no-again plain "the answer no was not kept: the next window draws the icons"
  fi
  for k in boxes plain stale fresh icons "${extra[@]}"; do mv "$out/$k.png" "$out/$n-$k.png"; done
  echo "  $t: ok"
done

# The case of a Terminator that is already running, as it is for most people: it is
# one process, every window is opened inside it, and closing a window does not stop
# it. It read the fonts when it started, so a font installed afterwards is not
# drawn in any window it opens later, and ouija must keep the plain symbols there.
# The loop above starts a new Terminator each time (--no-dbus), so it cannot see this.
case " ${terms[*]} " in
  *" terminator "*)
    TERM_UNDER_TEST=terminator-running
    n=terminator-running
    echo "→ $n"
    crop="480x80+0+26"
    rm -rf "$work/home/data/fonts/ouija" "$work/home/cfg/fontconfig"
    fc-cache -f

    # window: a window of the running Terminator, which hands the command to it and
    # leaves; it is closed by ending the command.
    window() { # FILE COMMAND...
      local f=$1
      shift
      terminator -T ouija-test --geometry=900x520+0+0 -x "$@" &
      shot "$f"
      pkill -f "$OUIJA" 2>/dev/null || true
      sleep 2
    }

    # The Terminator opens before the font exists, and stays open with a window of its own.
    terminator -T keeper --geometry=300x150+1000+500 -x sleep 600 &
    tpid=$!
    sleep 5
    "$OUIJA" install --with-font --no-path --no-chat >/dev/null
    fc-cache -f

    window "$out/$n-boxes.png" env OUIJA_ICONS=nerd "$OUIJA"
    window "$out/$n-plain.png" env OUIJA_ICONS=plain "$OUIJA"
    window "$out/$n-stale.png" "$OUIJA"
    shut

    differ "$n-boxes" "$n-plain" "forcing the icons in a running Terminator shows no boxes, so the test proves nothing"
    same "$n-stale" "$n-plain" "icons were drawn in a Terminator that was already running when the font was installed: boxes for the user"
    echo "  $n: ok"
    ;;
esac

# A Terminator whose profile uses a whole Nerd Font, which the user installed by hand,
# not the small font of icons that ouija installs: what many people do. Opened after
# the font, it must draw the icons; opened before, it must show the plain symbols.
case " ${terms[*]} " in
  *" terminator "*)
    TERM_UNDER_TEST=terminator-nerd
    n=terminator-nerd
    echo "→ $n"
    hack_url="https://github.com/ryanoasis/nerd-fonts/releases/download/v3.5.1/Hack.zip"
    hack_sha="fa24da7de7cefe7766614d27762570b20453c852fc1d5b657111666df9a5e449"
    curl -fsSL --retry 3 -o "$work/Hack.zip" "$hack_url" || fail "cannot download the Hack Nerd Font"
    echo "$hack_sha  $work/Hack.zip" | sha256sum -c - >/dev/null || fail "the Hack Nerd Font download is not the one ouija expects"
    mkdir -p "$work/hack"
    unzip -q -o -j "$work/Hack.zip" 'HackNerdFontMono-*.ttf' -d "$work/hack"
    ls "$work"/hack/HackNerdFontMono-Regular.ttf >/dev/null || fail "no HackNerdFontMono-Regular.ttf in the download"
    mkdir -p "$work/home/cfg/terminator"
    printf '[global_config]\n[profiles]\n  [[default]]\n    use_system_font = False\n    font = Hack Nerd Font Mono 11\n' \
      >"$work/home/cfg/terminator/config"
    rm -rf "$work/home/data/fonts/ouija" "$work/home/cfg/fontconfig" "$work"/home/data/fonts/HackNerdFontMono-*
    fc-cache -f

    open terminator env OUIJA_ICONS=nerd "$OUIJA"
    shot "$out/$n-boxes.png"
    shut
    open terminator env OUIJA_ICONS=plain "$OUIJA"
    shot "$out/$n-plain.png"
    shut

    # Terminator opens before the font, which the user then puts in the folder of
    # fonts by hand; it waits for it, then runs ouija.
    go="$work/go-$n"
    rm -f "$go"
    open terminator sh -c "while [ ! -e '$go' ]; do sleep 0.2; done; exec '$OUIJA'"
    sleep 4
    cp "$work"/hack/HackNerdFontMono-*.ttf "$work/home/data/fonts/"
    fc-cache -f
    touch "$go"
    shot "$out/$n-stale.png"
    shut

    fresh_state
    open terminator "$OUIJA"
    shot "$out/$n-ask.png"
    answer y
    shot "$out/$n-fresh.png"
    shut
    open terminator env OUIJA_ICONS=nerd "$OUIJA"
    shot "$out/$n-icons.png"
    shut
    rm -f "$work/home/cfg/terminator/config"

    differ "$n-boxes" "$n-plain" "forcing the icons with the font missing shows no boxes, so the test proves nothing"
    same "$n-stale" "$n-plain" "icons were drawn that Terminator had not loaded (a Nerd Font installed by hand after it opened): boxes for the user"
    differ "$n-icons" "$n-boxes" "the picture does not tell the icons from boxes, so the test proves nothing"
    same "$n-fresh" "$n-icons" "the icons were not drawn in a Terminator opened after the Nerd Font was installed by hand"
    echo "  $n: ok"

    # The font ouija installs on Linux is the whole Hack Nerd Font Mono, and a Terminal
    # with the profile as it is (its own font) must draw the icons and the round ends as
    # well as one that has Hack in the profile: that is what makes the buttons right for
    # whoever installs the font through ouija, in any terminal that takes the fonts of
    # the machine as a fallback. The shots of the loop above are of that Terminator.
    echo "→ terminator-fallback"
    same "terminator-icons" "terminator-nerd-icons" "the font that ouija installs does not draw the icons and the ends of the buttons as the Hack Nerd Font Mono in the profile does"
    same "terminator-fresh" "terminator-nerd-icons" "after the answer yes the icons are not drawn as with the Hack Nerd Font Mono in the profile"
    echo "  terminator-fallback: ok"
    ;;
esac
echo "icons: ok"
