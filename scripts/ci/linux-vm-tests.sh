#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Runs the tests, with the race detector, on the kernel build-test-kernel.sh
# built: booted under virtme-ng with KVM, on this machine's own files, as this
# user. The bash sandbox needs Landlock ABI 9 (Linux 7.1); on an older kernel
# every sandbox test could only fail.
#
#   scripts/ci/linux-vm-tests.sh <bzImage> <kernel release>
#
# The guest writes the release it booted first and a mark that the tests
# passed last; both are checked here, so a guest that stops early, or a VM on
# another kernel, fails even if virtme-ng says it went well.
set -euo pipefail

kernel=$1 want=$2
cd "$(dirname "$0")/../.."
results=$(mktemp -d "${RUNNER_TEMP:-/tmp}/vm.XXXXXX")

# The guest starts with an environment of its own: hand it what the tests and
# go need of this one.
{
  for name in PATH HOME GOROOT GOFLAGS GOTOOLCHAIN CI GITHUB_ACTIONS GITHUB_STEP_SUMMARY; do
    if [ -n "${!name-}" ]; then
      printf 'export %s=%q\n' "$name" "${!name}"
    fi
  done
  printf 'export GOCACHE=%q GOMODCACHE=%q\n' "$(go env GOCACHE)" "$(go env GOMODCACHE)"
} >"$results/env"

# ping sockets are closed to users by default; the sandbox test of them needs
# them open, to see the sandbox close them.
# The guest script starts as root, to set /dev up, and runs the tests as this
# user.
vng --run "$kernel" --cpus "$(nproc)" --memory 8G \
  --rwdir "$HOME" --rwdir "$results" \
  --append 'sysctl.net.ipv4.ping_group_range="0 2147483647"' \
  --exec "$PWD/scripts/ci/linux-vm-guest.sh $results $PWD $(id -u) $(id -g)"

got=$(cat "$results/kernel" 2>/dev/null || true)
if [ "$got" != "$want" ]; then
  echo "::error::the tests ran on kernel '$got', not $want"
  exit 1
fi
if [ ! -f "$results/passed" ]; then
  echo "::error::the tests did not pass on Linux $want"
  exit 1
fi
