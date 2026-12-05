#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Builds the Linux kernel the Linux tests run on, from kernel.org's tarball
# checked against its SHA-256: virtme-ng's minimal config plus
# scripts/ci/kernel.config. Writes <out>/bzImage.
#
#   scripts/ci/build-test-kernel.sh <version> <sha256> <out>
#
# Needs virtme-ng (vng), and what building a kernel needs (flex, bison, bc,
# libelf, libssl headers).
set -euo pipefail

version=$1 sum=$2 out=$3
fragment=$(realpath "$(dirname "$0")/kernel.config")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

curl --fail --silent --show-error --location --retry 3 --output "$work/linux.tar.xz" \
  "https://cdn.kernel.org/pub/linux/kernel/v${version%%.*}.x/linux-$version.tar.xz"
echo "$sum  $work/linux.tar.xz" | sha256sum --check --strict
tar -xJf "$work/linux.tar.xz" -C "$work"
cd "$work/linux-$version"

vng --kconfig
cat "$fragment" >>.config
make olddefconfig
# olddefconfig drops an option whose dependencies are missing: fail on one the
# tests need that it dropped or changed.
while IFS= read -r line; do
  case $line in
  CONFIG_*)
    grep --quiet --line-regexp --fixed-strings "$line" .config ||
      { echo "::error::the kernel's .config lacks $line"; exit 1; }
    ;;
  "# CONFIG_"*" is not set")
    name=${line#"# "}
    name=${name%" is not set"}
    if grep --quiet "^$name=" .config; then
      echo "::error::the kernel's .config sets $name"
      exit 1
    fi
    ;;
  esac
done <"$fragment"

make -j"$(nproc)" bzImage
mkdir -p "$out"
cp arch/x86/boot/bzImage "$out/bzImage"
