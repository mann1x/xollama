#!/bin/bash
# Builds Magnitude's standalone engine for one platform, on that platform's
# host (.github/workflows/runner-build.yaml), from upstream's release tag:
#
#   scripts/runners/magnitude/build.sh <platform> <src-dir> <out-dir>
#
# <out-dir> gets the platform's files as they go in the archive (bin/,
# runtime/) and CREDIT, the platform's line for CREDITS.md. Linux runs inside
# AlmaLinux 9 (the job's container): glibc 2.34 is the engine's own floor, it
# calls mallinfo2 for its memory accounting. Flags are upstream's release ones
# (packages/release/src/targets.ts): no target-cpu, DWARF stripped, macOS
# deployment target 15.0. CUDA loads NVRTC from runtime/ beside bin/, so the
# Linux and Windows archives carry the NVRTC redistributable upstream pins,
# checked by size and sha256 (a change upstream stops the build here).
set -euo pipefail
P=${1:?platform}; SRC=$(cd "${2:?src dir}" && pwd); OUT=${3:?out dir}
mkdir -p "$OUT/bin"; OUT=$(cd "$OUT" && pwd)
TOOLCHAIN=$(sed -n 's/^channel *= *"\(.*\)"/\1/p' "$SRC/inference/rust-toolchain.toml")
T=$SRC/packages/release/src/targets.ts

NV_VERSION=12.9.86
case $P in
  linux-amd64)   NV=linux-x86_64; NV_BYTES=114231976; NV_SHA=82913658363892dbc0f2638b070476234476e06e084fed60db861cb7e161a6af ;;
  linux-arm64)   NV=linux-sbsa;   NV_BYTES=53265740;  NV_SHA=fb2d50c791465f333fc2236d2419170cf7a7886f48dd9b967a10f8233c686029 ;;
  windows-amd64) NV=windows-x86_64; NV_BYTES=314608748; NV_SHA=1aa0644fa53c8ca34cdc73db17bcc73530557bdd3f582c7bfdbd7916c8b48f65 ;;
  darwin-arm64)  NV= ;;
  *) echo "unknown platform $P" >&2; exit 1 ;;
esac
if [ -n "$NV" ]; then
  grep -q "NVRTC_VERSION = \"$NV_VERSION\"" "$T" && grep -q "$NV_SHA" "$T" ||
    { echo "upstream's NVRTC pin for $NV moved from $NV_VERSION; update build.sh" >&2; exit 1; }
fi
grep -q 'MACOS_DEPLOYMENT_TARGET = "15.0"' "$T" || { echo "upstream's macOS deployment target moved from 15.0; update build.sh" >&2; exit 1; }

# Toolchain: rustup, upstream's pinned Rust.
case $P in
  linux-*)
    dnf -q -y install gcc gcc-c++ make cmake git perl clang xz binutils >/dev/null
    export CARGO_HOME=${CARGO_HOME:-/cargo} RUSTUP_HOME=${RUSTUP_HOME:-/cargo/rustup}
    export PATH=$CARGO_HOME/bin:$PATH
    [ -x "$CARGO_HOME/bin/rustup" ] || curl -sSf https://sh.rustup.rs | sh -s -- -y -q --profile minimal --default-toolchain none --no-modify-path ;;
  darwin-arm64)
    export MACOSX_DEPLOYMENT_TARGET=15.0 CMAKE_OSX_DEPLOYMENT_TARGET=15.0 ;;
esac
rustup toolchain install --profile minimal "$TOOLCHAIN" 2>&1 | tail -1

cd "$SRC/inference"; mkdir -p target
EXE=magnitude-engine; [ "$P" = windows-amd64 ] && EXE=magnitude-engine.exe
CARGO_TARGET_DIR=$SRC/inference/target/xollama CARGO_ENCODED_RUSTFLAGS="-Cstrip=debuginfo" \
  cargo +"$TOOLCHAIN" build --release --locked -p magnitude-engine-cli --bin magnitude-engine > target/xollama-cargo.log 2>&1 ||
  { grep -E -A20 '^error' target/xollama-cargo.log | head -80; tail -30 target/xollama-cargo.log; exit 1; }
tail -2 target/xollama-cargo.log
cp "target/xollama/release/$EXE" "$OUT/bin/$EXE"; chmod 755 "$OUT/bin/$EXE"

case $P in
  linux-*)
    glibc=$(objdump -T "$OUT/bin/$EXE" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)
    [ "$(printf '%s\nGLIBC_2.34\n' "$glibc" | sort -V | tail -1)" = GLIBC_2.34 ] ||
      { echo "$P build needs $glibc, above the 2.34 floor" >&2; exit 1; }
    echo "glibc floor: $glibc" ;;
esac

# NVRTC: the files themselves under the names the engine opens (a runner
# archive holds no links).
if [ -n "$NV" ]; then
  mkdir -p "$OUT/runtime"
  root=cuda_nvrtc-$NV-$NV_VERSION-archive
  case $P in windows-*) ext=zip ;; *) ext=tar.xz ;; esac
  A=$SRC/../$root.$ext
  curl -sSfL -o "$A" "https://developer.download.nvidia.com/compute/cuda/redist/cuda_nvrtc/$NV/$root.$ext"
  bytes=$(wc -c < "$A" | tr -d ' ')
  sha=$( (sha256sum "$A" 2>/dev/null || shasum -a 256 "$A") | cut -d' ' -f1)
  [ "$bytes" = "$NV_BYTES" ] && [ "$sha" = "$NV_SHA" ] || { echo "$A: not the NVRTC upstream pins ($bytes bytes, $sha)" >&2; exit 1; }
  if [ "$ext" = zip ]; then
    # Git Bash on the hosted Windows image has 7z, not unzip.
    zcat1() { if command -v unzip >/dev/null; then unzip -p "$1" "$2"; else 7z e -so "$1" "$2"; fi; }
    zcat1 "$A" "$root/bin/nvrtc64_120_0.dll" > "$OUT/runtime/nvrtc64_120_0.dll"
    zcat1 "$A" "$root/bin/nvrtc-builtins64_129.dll" > "$OUT/runtime/nvrtc-builtins64_129.dll"
    zcat1 "$A" "$root/LICENSE" > "$OUT/runtime/NVRTC-LICENSE.txt"
    libs="nvrtc64_120_0.dll and nvrtc-builtins64_129.dll"
  else
    tar -xJOf "$A" "$root/lib/libnvrtc.so.$NV_VERSION" > "$OUT/runtime/libnvrtc.so.12"
    tar -xJOf "$A" "$root/lib/libnvrtc-builtins.so.$NV_VERSION" > "$OUT/runtime/libnvrtc-builtins.so.12.9"
    tar -xJOf "$A" "$root/LICENSE" > "$OUT/runtime/NVRTC-LICENSE.txt"
    chmod 755 "$OUT/runtime/"libnvrtc*
    libs="libnvrtc.so.12 and libnvrtc-builtins.so.12.9"
  fi
  rm -f "$A"
  for f in "$OUT/runtime/"*; do [ -s "$f" ] || { echo "$f is empty" >&2; exit 1; }; done
fi

case $P in
  linux-*) how="built by xOllama in AlmaLinux 9 (glibc 2.34, the engine's floor)" ;;
  windows-amd64) how="built by xOllama on Windows (MSVC)" ;;
  darwin-arm64) how="built by xOllama on macOS (deployment target 15.0, Metal)" ;;
esac
{
  printf -- '- %s: `magnitude-engine` %s with upstream'"'"'s release flags (Rust %s,\n' "$P" "$how" "$TOOLCHAIN"
  printf '  cargo build --release --locked -p magnitude-engine-cli, -C strip=debuginfo)'
  [ -n "$NV" ] && printf ';\n  runtime/: NVIDIA'"'"'s NVRTC %s redistributable (%s),\n  under NVIDIA'"'"'s licence (runtime/NVRTC-LICENSE.txt)' "$NV_VERSION" "$libs"
  printf '.\n'
} > "$OUT/CREDIT"
cat "$OUT/CREDIT"
