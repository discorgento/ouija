#!/usr/bin/env python3
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

"""Print the full license text of every Go module linked into ouija.

Used by `make dist`: the BSD and Apache-2.0 licenses (and MIT's notice
requirement) ask for the license text to travel with the binaries.

    python3 scripts/third-party-licenses.py [go-binary] > THIRD_PARTY_LICENSES.txt

Modules are collected for the three release operating systems, because some
(conpty, windows, landlock) only build on one of them.
"""
import os
import re
import subprocess
import sys

GO = sys.argv[1] if len(sys.argv) > 1 else "go"
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SELF = "github.com/discorgento/ouija"
FMT = "{{with .Module}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}"

mods = {}
for goos in ("linux", "darwin", "windows"):
    env = dict(os.environ, GOOS=goos, CGO_ENABLED="0")
    r = subprocess.run([GO, "list", "-deps", "-f", FMT, "./cmd/..."],
                       cwd=ROOT, env=env, capture_output=True, text=True)
    if r.returncode != 0:
        sys.exit(f"go list failed for {goos}: {r.stderr.strip()}")
    for line in r.stdout.splitlines():
        if not line:
            continue
        path, version, d = line.split("|")
        if path != SELF:
            mods[path] = (version, d)

print("Third-party licenses\n")
print("ouija links the Go modules below. Each is distributed under its own")
print("license, reproduced in full. ouija itself is MIT (see LICENSE).\n")
for path in sorted(mods):
    version, d = mods[path]
    names = sorted(n for n in os.listdir(d)
                   if re.match(r"(LICEN[CS]E|COPYING|UNLICENSE)", n, re.I)
                   and os.path.isfile(os.path.join(d, n)))
    if not names:
        sys.exit(f"{path} {version}: no license file found")
    print("=" * 78)
    print(f"{path} {version}")
    print("=" * 78 + "\n")
    for n in names:
        print(open(os.path.join(d, n), encoding="utf-8", errors="replace").read().rstrip())
        print()
