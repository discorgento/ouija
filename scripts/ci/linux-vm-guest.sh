#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Runs inside the VM linux-vm-tests.sh boots: linux-vm-guest.sh <results> <repo>
# Writes <results>/kernel first and <results>/passed only once every test ran
# and passed (testreport fails on a skipped one too).
set -euo pipefail

results=$1 repo=$2
uname -r >"$results/kernel"
# shellcheck source=/dev/null
. "$results/env"
# The files shared with the host cannot be mapped into memory, which the Go
# linker does with what it writes: builds and the tests' folders go to the
# guest's own /tmp, which virtme-ng mounts as a tmpfs.
if [ "$(stat -f -c %T /tmp)" != tmpfs ]; then
  echo "::error::/tmp in the VM is $(stat -f -c %T /tmp), not a tmpfs"
  exit 1
fi
export TMPDIR=/tmp
echo "Linux $(uname -r), Landlock and the rest as the tests need them"
cd "$repo"
go test -race -json ./... | go run ./internal/tools/testreport
touch "$results/passed"
