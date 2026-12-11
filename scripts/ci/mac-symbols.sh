#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# What the tests of Terminal.app and of iTerm2 share: pictures compared, and every icon
# looked at by itself. Read by test-icons-macos.sh and test-icons-iterm.sh, which set
# out, source_go, app (the name in the messages) and fail.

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

# symbols_page FILE: a page with every icon in a cell of its own, $sym_per_row a row. The
# first two cells are characters no font has (what a missing one looks like: a Mac draws
# it one way where the icons are, and another way in the last plane). Two blocks, in the
# corners of $sym_cols by $sym_rows cells, say where the cells are.
sym_per_row=${sym_per_row:-8}
sym_cols=$((sym_per_row * 4 + 8))
sym_rows=${sym_rows:-14}
symbols_page() {
  local i=0 h
  sym_list="10fffd f8f0 $(sed -n 's/^const nerdChars = "\(.*\)"/\1/p' "$source_go") e0b6 e0b4"
  {
    printf '\033[2J\033[?25l'
    printf '\033[1;1H\033[38;5;201m\xe2\x96\x88\033[%d;%dH\xe2\x96\x88\033[0m' "$sym_rows" "$sym_cols"
    for h in $sym_list; do
      printf '\033[%d;%dH%b' $((3 + i / sym_per_row * 2)) $((5 + i % sym_per_row * 4)) "$(utf8 "$h")"
      i=$((i + 1))
    done
  } >"$1"
  [ "$i" -ge 15 ] || fail "only $i symbols read from $source_go"
}
# symbols_drawn FILE: each icon of that picture has something in its cell, and not what
# the terminal draws for a character that no font has.
symbols_drawn() {
  local box w h x y i=0 c cx cy ink miss other empty="" boxed=""
  box=$(magick "$1" -alpha off -fuzz 30% -fill black +opaque '#ff00ff' -format '%@' info:)
  w=${box%%x*}; h=${box#*x}; h=${h%%+*}; x=${box#*+}; y=${x#*+}; x=${x%%+*}
  echo "  the cells: $sym_cols by $sym_rows in $box"
  [ "$w" -ge $((sym_cols * 4)) ] && [ "$h" -ge $((sym_rows * 8)) ] || fail "the blocks that mark the cells were not found in $1 ($box): the test proves nothing"
  # Two cells wide: an icon may go over the one after it, which is empty.
  for c in $sym_list; do
    cx=$((x + (4 + i % sym_per_row * 4) * w / sym_cols))
    cy=$((y + (2 + i / sym_per_row * 2) * h / sym_rows))
    magick "$1" -alpha off -crop "$((2 * w / sym_cols))x$((h / sym_rows))+$cx+$cy" +repage "$out/cell.png"
    if [ "$i" -le 1 ]; then
      cp "$out/cell.png" "$out/cell-missing$i.png"
    else
      # How far its lightest pixel is from its darkest, out of 100: 0 is an empty cell.
      ink=$(magick "$out/cell.png" -colorspace Gray -format '%[fx:int(100*(maxima-minima))]' info:)
      miss=$(apart "$out/cell.png" "$out/cell-missing0.png")
      other=$(apart "$out/cell.png" "$out/cell-missing1.png")
      [ "$other" -ge "$miss" ] || miss=$other
      if [ "$ink" -lt 15 ]; then empty="$empty $c"; elif [ "$miss" -le 5 ]; then boxed="$boxed $c"; fi
    fi
    i=$((i + 1))
  done
  rm -f "$out/cell.png" "$out/cell-missing0.png" "$out/cell-missing1.png"
  [ -z "$empty" ] || wrong_note "$app draws nothing for:$empty"
  [ -z "$boxed" ] || wrong_note "$app draws the box of a missing character for:$boxed"
  if [ -z "$empty$boxed" ]; then echo "  $((i - 2)) symbols looked at, one by one: all drawn"; fi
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
