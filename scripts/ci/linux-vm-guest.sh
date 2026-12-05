#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Runs inside the VM linux-vm-tests.sh boots, as root:
#   linux-vm-guest.sh <results> <repo> <uid> <gid>
# Writes <results>/kernel first and <results>/passed only once every test ran
# and passed (testreport fails on a skipped one too). The tests run as the
# given user.
set -euo pipefail

results=$1 repo=$2 uid=$3 gid=$4

if [ "$(id -u)" = 0 ] && [ "$uid" != 0 ]; then
  # virtme-ng points /dev/stdout and /dev/stderr at the serial ports that
  # carry the output to the host; on Linux they are links to the process's
  # own descriptors, which the sandbox tests write to.
  for i in 0:stdin 1:stdout 2:stderr; do
    ln -sfn "/proc/self/fd/${i%%:*}" "/dev/${i#*:}"
  done
  exec setpriv --reuid="$uid" --regid="$gid" --init-groups -- "$0" "$@"
fi
if [ "$(id -u)" != "$uid" ]; then
  echo "::error::the tests would run as $(id -u), not $uid"
  exit 1
fi
if [ "$(readlink /dev/stderr)" != /proc/self/fd/2 ]; then
  echo "::error::/dev/stderr in the VM is $(readlink /dev/stderr), not /proc/self/fd/2"
  exit 1
fi
uname -r >"$results/kernel"
# shellcheck source=/dev/null
. "$results/env"
# The folders shared with the host (--rwdir) cannot be mapped into memory,
# which the Go linker does with what it writes: builds and the tests' folders
# go to the guest's own /tmp, an overlay kept in the guest's memory.
export TMPDIR=/tmp
echo "Linux $(uname -r), Landlock and the rest as the tests need them"
cd "$repo"
go test -race -json ./... | go run ./internal/tools/testreport
touch "$results/passed"
