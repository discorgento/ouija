#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT
# Takes the screenshots from the real app: opens ouija in a full-screen Ghostty
# window, on an empty state of its own, and copies the window to an image.
# Needs Linux with Ghostty, ImageMagick and xprop, on a 1920x1080 monitor
# (and python-gobject, which GNOME brings).
#
# Usage: scripts/screens.sh [out-dir]   (OUIJA=<binary> to choose the ouija)
set -euo pipefail

out=${1:-assets/screens}
title="ouija screens"
ouija=$(command -v "${OUIJA:-ouija}")
for c in ghostty import identify xprop; do
  command -v "$c" >/dev/null || { echo "missing: $c" >&2; exit 1; }
done

tmp=$(mktemp -d)
pid=
cleanup() {
  [ -n "$pid" ] && kill "$pid" 2>/dev/null || true
  rm -rf "$tmp"
}
trap cleanup EXIT
project=/tmp/online-store # a short path: the first screen shows it
mkdir -p "$tmp/state" "$tmp/config/ouija" "$project"
echo '{"update":"off"}' >"$tmp/config/ouija/config.json"

# Nothing of the session that runs this may show up in the window.
for v in $(compgen -e | grep -E '^(OUIJA_|CLAUDE|ANTHROPIC_|TMUX|NO_COLOR|FORCE_COLOR)' || true); do
  unset "$v"
done

# An X11 window, so that it can be copied. Ghostty keeps the user's own look.
GDK_BACKEND=x11 ghostty --gtk-single-instance=false --title="$title" --fullscreen=true \
  --background-opacity=1 --window-padding-color=background --confirm-close-surface=false \
  --working-directory="$project" \
  -e env XDG_STATE_HOME="$tmp/state" XDG_CONFIG_HOME="$tmp/config" DOCKER_HOST=unix:///nonexistent "$ouija" \
  >/dev/null 2>"$tmp/ghostty.log" &
pid=$!

sleep 4
GDK_BACKEND=x11 /usr/bin/python3 "$(dirname "$0")/screens-place.py" "$title"
sleep 5 # drawn again at the new size, and the fire grown
mkdir -p "$out"
import -silent -window "$title" "$tmp/shot.png"
size=$(identify -format '%wx%h' "$tmp/shot.png")
[ "$size" = 1920x1080 ] || { echo "the window is $size, not 1920x1080: run it on a 1920x1080 monitor" >&2; exit 1; }
cp "$tmp/shot.png" "$out/workspace-welcome.png"
echo "ok → $out/workspace-welcome.png ($size)"
