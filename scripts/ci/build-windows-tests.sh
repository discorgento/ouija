#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Compiles one Windows test binary per package with tests into $1, with
# tests.tsv beside them: each binary and the folder it runs in, which
# scripts/ci/run-windows-tests.ps1 reads on Windows. Compiling and linking on
# the Windows runner took most of its job; on Linux it takes seconds.
#
# -s -w drops the symbol table and DWARF, about half the size to upload and
# download; stack traces keep their file and line.
set -euo pipefail

out="${1:?usage: build-windows-tests.sh <dir>}"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
cd "$(dirname "$0")/../.."
export GOOS=windows GOARCH=amd64

pkgs="$(mktemp)"
trap 'rm -f "$pkgs"' EXIT
go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{"\t"}}{{.Dir}}{{end}}' ./... | grep . > "$pkgs"

# go test -c -o dir/ names each binary after the last element of its import
# path: two packages ending alike would share one file.
dup="$(cut -f1 "$pkgs" | sed 's|.*/||' | sort | uniq -d)"
if [ -n "$dup" ]; then
  echo "::error::test binary name taken twice: $dup"
  exit 1
fi

# shellcheck disable=SC2046 # one argument per package
go test -c -ldflags='-s -w' -o "$out/" $(cut -f1 "$pkgs")

while IFS=$'\t' read -r pkg dir; do
  exe="${pkg##*/}.test.exe"
  if [ ! -f "$out/$exe" ]; then
    echo "::error::$exe was not built for $pkg" >&2
    exit 1
  fi
  printf '%s\t.%s\n' "$exe" "${dir#"$PWD"}"
done < "$pkgs" > "$out/tests.tsv"

summary="$(wc -l < "$out/tests.tsv") Windows test binaries built, $(du -sh "$out" | cut -f1) before compression"
echo "$summary"
# The run's summary page, for whoever opens it from the PR.
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  echo "$summary." >> "$GITHUB_STEP_SUMMARY"
fi
