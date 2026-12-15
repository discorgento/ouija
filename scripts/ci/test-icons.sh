#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests, in real terminals, that ouija never shows a box where an icon should be.
# A terminal reads the fonts of the machine when it starts: a font installed
# after it is not drawn, and ouija must keep the plain symbols until the terminal
# is opened again. For each terminal given (terminator, the same by the link x-terminal-emulator, gnome-terminal, alacritty, konsole, and xterm last), on a virtual
# display with only a plain font:
#
#   boxes   OUIJA_ICONS=always with no icon font      what a broken icon looks like
#   plain   OUIJA_ICONS=plain                       the symbols every terminal shows
#   stale   the terminal opened, then the font installed, then ouija run in it:
#           must look like "plain", never like "boxes"
#   fresh   the terminal opened after the font: must look like "icons"
#   noask   as fresh, for someone who was never offered the font: must look like
#           "icons" too, since who has the font is not asked to install it
#   icons   OUIJA_ICONS=always with the font        the real icons
#
# Each shot is the whole window of an ouija with projects, tabs and a split, so the
# terminal being tested is its own measure and no image is kept in the repository.
# Then every symbol ouija draws is put on the screen by itself, and the picture of its
# cell must be neither empty nor the box of before the font (see symbols). Run by screen.yml under xvfb-run, and by hand the same way:
#   OUIJA=./ouija xvfb-run -a dbus-run-session -- bash scripts/ci/test-icons.sh terminator x-terminal-emulator gnome-terminal alacritty konsole xterm
set -euo pipefail

: "${OUIJA:?set OUIJA to the ouija binary}"
OUIJA=$(realpath "$OUIJA")
source_go=$(realpath "$(dirname "$0")/../../internal/workspace/icons.go")
export LC_ALL=C.UTF-8
terms=("$@")
[ ${#terms[@]} -gt 0 ] || terms=(terminator gnome-terminal xterm)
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
# The rules of the system (the aliases that make "monospace" the DejaVu Sans Mono, and
# the reading of the fontconfig folder of the user, where ouija's file goes) but not its
# fonts: without them "monospace" is whatever font comes first, which is not any
# machine, and the font of the text of the terminal would change with every font put in.
printf '<?xml version="1.0"?><fontconfig><include ignore_missing="yes">/etc/fonts/conf.d</include><dir>%s</dir><dir>%s</dir><cachedir>%s</cachedir></fontconfig>' \
  "$work/base" "$work/home/data/fonts" "$work/cache" >"$work/fonts.conf"

# What the windows show: two projects, one of them a repository, with a pinned tab, a
# tab split in two, one at rest and a page of notes, so that most icons are on screen.
mkdir -p "$work/proj/shop/.git/objects" "$work/proj/shop/.git/refs/heads" "$work/proj/shop/src" "$work/proj/site"
echo 'ref: refs/heads/main' >"$work/proj/shop/.git/HEAD"
echo "PS1='$ '" >"$work/home/.bashrc"
# board [ASKED]: that state, with the font offered already (true) or never (false).
board() {
  local a="$work/proj/shop" b="$work/proj/site"
  cat >"$work/home/state/ouija/workspace.json" <<JSON
{"version":1,"iconsAsked":${1:-true},"projects":[
 {"name":"shop","pinned":true,"tabs":[
  {"name":"cart","pinned":true,"folders":["$a","$a/src"],"note":"check the totals"},
  {"name":"search","folders":["$a"]}]},
 {"name":"site","tabs":[{"name":"home","folders":["$b"]}]}],
 "limbo":[{"project":2,"since":"2026-01-01T00:00:00Z","tab":{"name":"old","folders":["$b"]}}]}
JSON
}
board
export HOME="$work/home" XDG_STATE_HOME="$work/home/state" XDG_CONFIG_HOME="$work/home/cfg" \
  XDG_DATA_HOME="$work/home/data" FONTCONFIG_FILE="$work/fonts.conf" SHELL=/bin/bash OUIJA_NO_ANIMATION=1
unset TERM_PROGRAM GHOSTTY_RESOURCES_DIR GHOSTTY_BIN_DIR KITTY_WINDOW_ID WEZTERM_PANE \
  WEZTERM_EXECUTABLE SSH_CONNECTION OUIJA_ICONS OUIJA_ROUND WT_SESSION
fc-cache -f
cd "$work/proj"

# crop is what a shot keeps of the screen: the whole window, from the first row to the
# last, without the title bar the terminal draws, whose text changes from one run to
# the next, nor the scroll bar.
crop="" # open sets it
terminator_crop="886x502+0+18"

# open TERMINAL COMMAND...: the terminal in the corner of the screen, running the
# command; its pid is in $tpid.
open() {
  local t=$1
  shift
  case $t in
    terminator | x-terminal-emulator) crop=$terminator_crop ;;
    gnome-terminal) crop="812x506+0+0" ;;
    alacritty) crop="880x500+0+0" ;;
    konsole) crop="880x500+6+44" ;; # under its tool bar
    *) crop="814x536+1+1" ;;
  esac
  case $t in
    xterm) xterm -T ouija-test -geometry 90x28+0+0 -fa "DejaVu Sans Mono" -fs 11 -e "$@" & ;;
    terminator) terminator --no-dbus -T ouija-test --geometry=900x520+0+0 -x "$@" & ;;
    x-terminal-emulator)
      # As Ctrl+Alt+T opens it on Debian and Ubuntu: by a link, which is then the name of
      # its process, and not one that ouija has in a list.
      mkdir -p "$work/bin"
      ln -sf "$(command -v terminator)" "$work/bin/x-terminal-emulator"
      "$work/bin/x-terminal-emulator" --no-dbus -T ouija-test --geometry=900x520+0+0 -x "$@" &
      ;;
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
      # Without its menu bar: that bar is drawn with the font of the interface of GTK,
      # not the one of the terminal, and a font put in the machine can change it. The
      # picture is of what ouija draws.
      gnome-terminal --wait --hide-menubar --title=ouija-test --geometry=90x28+0+0 -- "$@" &
      ;;
    alacritty)
      env -u WAYLAND_DISPLAY alacritty -o 'window.position={x=0,y=0}' -o 'window.dimensions={columns=90,lines=28}' \
        -o 'window.decorations="None"' -o 'font.normal.family="DejaVu Sans Mono"' -e "$@" &
      ;;
    konsole)
      # The font of its tool bar is given too: a font put in the machine must not move it.
      printf '[General]\nfont=DejaVu Sans Mono,10\ntoolBarFont=DejaVu Sans Mono,10\nmenuFont=DejaVu Sans Mono,10\n' >"$work/home/cfg/kdeglobals"
      QT_QPA_PLATFORM=xcb konsole --separate --nofork --hide-menubar --hide-tabbar \
        -p "Font=DejaVu Sans Mono,11" -p ScrollBarPosition=2 --geometry 900x560+0+0 -e "$@" &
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

# shot FILE: the window, once the board has drawn.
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
  n="${n%%.*}" # ImageMagick 7 counts with decimals (7722.04)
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

# ends NAME: "round" or "square", by the corner of the purple button of the first row:
# a square button has the colour of the button in its corner, a round one has the
# background of the terminal there. The ends are the first icons of the board to turn
# into boxes or to come out apart from the button, so the test looks at them.
ends() {
  local box x y p
  box=$(convert "$out/$1.png" -crop 480x80+0+0 +repage -fuzz 12% -fill red -opaque '#8700ff' -fill black +opaque red -format '%@' info: 2>/dev/null) || { echo unknown; return; }
  case "$box" in 0x0*) echo unknown; return ;; esac
  x=${box#*+}; x=${x%%+*}; y=${box##*+}
  case "$x$y" in *[!0-9]* | "") echo unknown; return ;; esac
  p=$(convert "$out/$1.png" -crop "1x1+$x+$y" +repage -format '%[fx:(u.r>0.4 && u.g<0.3 && u.b>0.8)?1:0]' info: 2>/dev/null) || { echo unknown; return; }
  if [ "$p" = 1 ]; then echo square; else echo round; fi
}
# ends_are NAME WANT WHY
ends_are() {
  local got
  got=$(ends "$1")
  echo "  $1: the ends of the buttons are $got (want $2)"
  [ "$got" = "$2" ] || fail "$TERM_UNDER_TEST: $3 ($1 has $got ends, want $2)"
}

# symbol_list SET: the symbols of nerdIcons (nerd) or plainIcons (plain), and the round
# ends with the first, one a line (of the plain ones, those that a font here has), read from the source so that none is forgotten.
symbol_list() {
  if [ "$1" = nerd ]; then
    local h
    for h in $(sed -n 's/^const nerdChars = "\(.*\)"/\1/p' "$source_go") e0b6 e0b4; do printf "\\u$h\\n"; done
  else
    sed -n '/plainIcons = icons{/,/}$/p' "$source_go" | grep -o '"[^" ]*"' | tr -d '"' | sort -u | while read -r c; do
      # One that no font here has never reaches the screen: ouija swaps it.
      [ -z "$(fc-list ":charset=$(printf '%s' "$c" | iconv -t UTF-32BE | od -An -tx1 | tr -d ' ')" file)" ] || printf '%s\n' "$c"
    done
  fi
}
# symbols TERMINAL SET FILE: the symbols in the terminal, each in cells of its own (eight
# a row, every fourth cell), between three marks of a colour that tell where the cells are.
symbols() {
  local i=0 c page="$work/page"
  {
    printf '\033[2J\033[?25l\033[48;2;255;0;255m\033[1;1H \033[1;61H \033[21;1H \033[0m'
    while read -r c; do
      printf '\033[%d;%dH%s' $((3 + i / 8 * 2)) $((5 + i % 8 * 4)) "$c"
      i=$((i + 1))
    done < <(symbol_list "$2")
  } >"$page"
  [ "$i" -ge 15 ] || fail "only $i symbols read from $source_go"
  open "$1" sh -c "cat '$page'; sleep 60"
  crop="900x600+0+0" # all of it: the marks say where the cells are
  shot "$3"
  shut
}
# symbols_drawn SET FILE [BOXES]: that no symbol of the picture is an empty cell nor,
# with the picture of before the font, the same box as there.
symbols_drawn() {
  local box w h x y i=0 c cell n bad=""
  box=$(convert "$2" -fuzz 2% -fill black +opaque '#ff00ff' -format '%@' info:)
  # From the first mark to the last: 61 cells by 21.
  w=${box%%x*}; h=${box#*x}; h=${h%%+*}; x=${box#*+}; x=${x%%+*}; y=${box##*+}
  [ $((w % 61)) = 0 ] && [ $((h % 21)) = 0 ] || fail "$TERM_UNDER_TEST: the marks of $2 are not where they should be ($box)"
  w=$((w / 61)); h=$((h / 21))
  while read -r c; do
    cell="$((w * 2))x$h+$((x + w * (4 + i % 8 * 4)))+$((y + h * (2 + i / 8 * 2)))"
    i=$((i + 1))
    convert "$2" -crop "$cell" +repage "$work/cell.png"
    if blank "$work/cell.png"; then bad="$bad $(printf '%s' "$c" | iconv -t UTF-16BE | od -An -tx1 | tr -d ' ')=empty"; continue; fi
    [ -n "${3:-}" ] || continue
    convert "$3" -crop "$cell" +repage "$work/box.png"
    n=$(apart "$work/cell.png" "$work/box.png")
    [ "$n" -gt 5 ] || bad="$bad $(printf '%s' "$c" | iconv -t UTF-16BE | od -An -tx1 | tr -d ' ')=box"
  done < <(symbol_list "$1")
  [ -z "$bad" ] || fail "$TERM_UNDER_TEST: symbols that are not drawn ($2):$bad"
  echo "  $i $1 symbols looked at, one by one: all drawn"
}

# sheet NAME: the five shots of a terminal side by side with their names, one
# picture to look at, whatever the test says; and a line of the job summary.
sheet() {
  local k args=()
  for k in boxes plain stale fresh icons; do args+=(-label "$k" "$out/$k.png"); done
  montage "${args[@]}" -tile 1x5 -geometry +6+6 -background '#222' -fill white \
    -pointsize 16 "$out/$1-sheet.png" || true
  if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    echo "- **$1**: boxes, plain, stale, fresh, icons: see the artifacts \`icon-shots-…\`, file \`$1-sheet.png\`" >>"$GITHUB_STEP_SUMMARY"
  fi
}

for t in "${terms[@]}"; do
  TERM_UNDER_TEST=$t
  echo "→ $t"
  n=${t}
  rm -rf "$work/home/data/fonts/ouija" "$work/home/cfg/fontconfig"
  fc-cache -f

  board
  open "$t" env OUIJA_ICONS=always "$OUIJA"
  shot "$out/$n-boxes.png"
  shut
  [ "$t" = xterm ] || symbols "$t" nerd "$out/$n-symbols-boxes.png"
  symbols "$t" plain "$out/$n-symbols-plain.png"
  symbols_drawn plain "$out/$n-symbols-plain.png"
  open "$t" env OUIJA_ICONS=plain "$OUIJA"
  shot "$out/$n-plain.png"
  shut

  # The terminal opens before the font exists, as the one of a user who installs it
  # from inside; it waits for the font, then runs ouija.
  go="$work/go-$n"
  rm -f "$go"
  # The font is installed from inside that terminal, as people do: ouija looks at which
  # one it runs in. In xterm, where it would change nothing, it must install nothing.
  open "$t" sh -c "while [ ! -e '$go' ]; do sleep 0.2; done; '$OUIJA' font install >'$work/install.log' 2>&1; touch '$go.done'; while [ -e '$go' ]; do sleep 0.2; done; exec '$OUIJA'"
  sleep 4
  fonts_report "before the font"
  touch "$go"
  for _ in $(seq 120); do [ ! -e "$go.done" ] || break; sleep 1; done
  [ -e "$go.done" ] || fail "$t: ouija font install did not end in two minutes"
  if [ "$t" = xterm ]; then
    [ ! -e "$work/home/data/fonts/ouija" ] || fail "xterm: a font was installed that it cannot draw"
    [ -d "$work/kept" ] || fail "xterm: give another terminal before it, which installs the font"
    mkdir -p "$work/home/data/fonts" && cp -r "$work/kept" "$work/home/data/fonts/ouija"
  else
    [ -s "$work/home/data/fonts/ouija/HackNerdFontMono-Regular.ttf" ] || { cat "$work/install.log" >&2; fail "$t: ouija font install installed no font"; }
    rm -rf "$work/kept" && cp -r "$work/home/data/fonts/ouija" "$work/kept"
  fi
  fc-cache -f
  fonts_report "after the font"
  rm -f "$go"
  shot "$out/$n-stale.png"
  shut

  if [ "$t" = xterm ]; then
    open "$t" "$OUIJA"
    shot "$out/$n-fresh.png"
    shut
  else
    open "$t" "$OUIJA"
    shot "$out/$n-fresh.png"
    shut
    # Nobody is asked about the icons, nor offered a font that is there: a box over the
    # window would show in this picture.
    board false
    open "$t" "$OUIJA"
    shot "$out/$n-noask.png"
    shut
    symbols "$t" nerd "$out/$n-symbols.png"
    symbols_drawn nerd "$out/$n-symbols.png" "$out/$n-symbols-boxes.png"
  fi
  open "$t" env OUIJA_ICONS=always "$OUIJA"
  shot "$out/$n-icons.png"
  shut

  # The names the assertions read are per terminal.
  extra=()
  [ "$t" = xterm ] || extra=(noask)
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
    same fresh icons "the icons were not drawn by a terminal that started after the font"
    same noask icons "ouija asked something, or drew no icons, with the font on the machine"
    # Whole Hack Nerd Font Mono on the machine, the font of the terminal as it was: the
    # icons come in the size of the text and the ends of the buttons are round, and
    # with the plain symbols they are square.
    ends_are plain square "the plain symbols have round ends"
    ends_are stale square "the ends were drawn round in a terminal that had not loaded the font"
    ends_are icons round "the ends of the buttons are not round with the font that ouija installs"
    ends_are fresh round "the ends of the buttons are not round in a terminal that started after the font"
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
    crop=$terminator_crop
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
    cp -r "$work/kept" "$work/home/data/fonts/ouija"
    fc-cache -f

    window "$out/$n-boxes.png" env OUIJA_ICONS=always "$OUIJA"
    window "$out/$n-plain.png" env OUIJA_ICONS=plain "$OUIJA"
    window "$out/$n-stale.png" "$OUIJA"
    board false
    window "$out/$n-noask.png" "$OUIJA"
    board
    shut

    differ "$n-boxes" "$n-plain" "forcing the icons in a running Terminator shows no boxes, so the test proves nothing"
    same "$n-stale" "$n-plain" "icons were drawn in a Terminator that was already running when the font was installed: boxes for the user"
    same "$n-noask" "$n-plain" "ouija offered a font that is on the machine already"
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

    open terminator env OUIJA_ICONS=always "$OUIJA"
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

    open terminator "$OUIJA"
    shot "$out/$n-fresh.png"
    shut
    open terminator env OUIJA_ICONS=always "$OUIJA"
    shot "$out/$n-icons.png"
    shut
    rm -f "$work/home/cfg/terminator/config"

    differ "$n-boxes" "$n-plain" "forcing the icons with the font missing shows no boxes, so the test proves nothing"
    same "$n-stale" "$n-plain" "icons were drawn that Terminator had not loaded (a Nerd Font installed by hand after it opened): boxes for the user"
    differ "$n-icons" "$n-boxes" "the picture does not tell the icons from boxes, so the test proves nothing"
    same "$n-fresh" "$n-icons" "the icons were not drawn in a Terminator opened after the Nerd Font was installed by hand"
    ends_are "$n-plain" square "the plain symbols have round ends"
    ends_are "$n-stale" square "the ends were drawn round in a Terminator that had not loaded the font"
    ends_are "$n-icons" round "the ends of the buttons are not round with the Nerd Font in the profile"
    echo "  $n: ok"

    ;;
esac
# Who had the icons already, from a Nerd Font of their own, and installed the one of
# ouija over it: the icons must stay, in the terminal that is open and after it.
case " ${terms[*]} " in
  *" terminator "*)
    TERM_UNDER_TEST=terminator-both
    n=terminator-both
    echo "→ $n"
    rm -rf "$work/home/data/fonts/ouija" "$work/home/cfg/fontconfig" "$work"/home/data/fonts/HackNerdFontMono-*
    sym_url="https://github.com/ryanoasis/nerd-fonts/releases/download/v3.5.1/NerdFontsSymbolsOnly.zip"
    sym_sha="fdca3682534f6f65e1ccb2345b0362ccf67d9b8eca7c8025330946e93e2473bc"
    curl -fsSL --retry 3 -o "$work/Symbols.zip" "$sym_url" || fail "cannot download the Symbols Nerd Font"
    echo "$sym_sha  $work/Symbols.zip" | sha256sum -c - >/dev/null || fail "the Symbols Nerd Font download is not the one expected"
    unzip -q -o -j "$work/Symbols.zip" 'SymbolsNerdFontMono-Regular.ttf' -d "$work/home/data/fonts"
    fc-cache -f

    go="$work/go-$n"
    rm -f "$go"
    board
    # ouija is stopped from aside, and not run under timeout: it goes by the program it
    # was started from, which has to be the terminal (or a shell in it), as it is for a user.
    pidf="$work/pid-$n"
    open terminator sh -c "(sleep 45; kill \$(cat '$pidf')) & sh -c 'echo \$\$ >\"\$1\"; exec \"\$2\"' sh '$pidf' '$OUIJA'; '$OUIJA' font install >'$work/install.log' 2>&1; touch '$go'; exec '$OUIJA'"
    shot "$out/$n-mine.png"
    for _ in $(seq 180); do [ ! -e "$go" ] || break; sleep 1; done
    [ -e "$go" ] || fail "ouija font install did not end in three minutes"
    shot "$out/$n-open.png"
    shut
    open terminator "$OUIJA"
    shot "$out/$n-after.png"
    shut
    symbols terminator nerd "$out/$n-symbols.png"
    symbols_drawn nerd "$out/$n-symbols.png" "$out/terminator-symbols-boxes.png"
    for k in mine open after; do
      differ "$n-$k" terminator-plain "the plain symbols came back"
      differ "$n-$k" terminator-boxes "boxes came where the icons were"
    done
    same "$n-open" "$n-mine" "the icons changed in the open terminal when ouija installed its font over the user's"
    # That small font has round ends that do not fit the button, so they stay square until
    # the terminal has the whole one.
    ends_are "$n-mine" square "the ends were drawn round with a font whose ends do not fit the button"
    ends_are "$n-open" square "the ends were drawn round with a font the open terminal had not loaded"
    ends_are "$n-after" round "the ends are not round with the font of ouija loaded"
    rm -f "$work/home/data/fonts/SymbolsNerdFontMono-Regular.ttf"
    echo "  $n: ok"
    ;;
esac
echo "icons: ok"
