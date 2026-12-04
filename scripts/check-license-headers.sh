#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Fails when a source file the project owns has no SPDX license header.
# Run by `make license-check` and by CI. What is left out on purpose:
# generated code, the totems templates (they become the user's own output) and
# golden files, and the sitemap.
set -eu

cd "$(dirname "$0")/.."

missing=0
for f in $(git ls-files '*.go' '*.js' '*.sh' '*.ps1' '*.yml' '*.svg' '*.html' '*.tape'); do
  case "$f" in
    totems/imports_gen.go | totems/*/testdata/* | totems/*/template.* | totems/doc/template.html) continue ;;
  esac
  if ! head -c 600 "$f" | grep 'SPDX-License-Identifier' >/dev/null; then
    echo "no license header: $f"
    missing=1
  fi
done

if [ "$missing" -ne 0 ]; then
  echo "add the two-line header (see docs/how-to/contribute.md#go-style)"
  exit 1
fi
