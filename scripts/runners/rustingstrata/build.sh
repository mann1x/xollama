#!/bin/bash
# Builds RustingStrata for one platform, on that platform's host
# (.github/workflows/runner-build.yaml), from upstream's release tag:
#
#   scripts/runners/rustingstrata/build.sh <platform> <src-dir> <out-dir>
#
# <out-dir> gets the platform's executable and CREDIT, the platform's line for
# CREDITS.md. Linux runs inside AlmaLinux 8 (the job's container; glibc 2.28,
# xOllama's Linux floor) with upstream's release flags: x86-64-v3 on amd64,
# the generic arm64 target on arm64 (upstream ships no arm64 build). Windows:
# upstream's own release binary, checked against the release's digest. macOS:
# built from the tag (upstream ships none).
set -euo pipefail
P=${1:?platform}; SRC=$(cd "${2:?src dir}" && pwd); OUT=${3:?out dir}
mkdir -p "$OUT"; OUT=$(cd "$OUT" && pwd)
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(sed -n 1p "$HERE/upstream")
V=$(cat "$HERE/version")
TOOLCHAIN=$(sed -n 's/^rust-version *= *"\(.*\)"/\1/p' "$SRC/Cargo.toml")

if [ "$P" = windows-amd64 ]; then
  gh release download "v$V" -R "$REPO" -p rustingstrata-windows-x86_64.exe -D "$OUT" --clobber
  want=$(gh api "repos/$REPO/releases/tags/v$V" --jq '.assets[] | select(.name=="rustingstrata-windows-x86_64.exe") | .digest' | sed 's/^sha256://')
  got=$(sha256sum "$OUT/rustingstrata-windows-x86_64.exe" | cut -d' ' -f1)
  [ -z "$want" ] || [ "$want" = "$got" ] || { echo "windows binary: sha256 $got, the release says $want" >&2; exit 1; }
  mv "$OUT/rustingstrata-windows-x86_64.exe" "$OUT/rustingstrata.exe"
  echo "- windows-amd64: upstream's release binary rustingstrata-windows-x86_64.exe." > "$OUT/CREDIT"
  exit 0
fi

case $P in
  linux-*)
    dnf -q -y install gcc gcc-c++ make git perl binutils >/dev/null
    export CARGO_HOME=${CARGO_HOME:-/cargo} RUSTUP_HOME=${RUSTUP_HOME:-/cargo/rustup}
    export PATH=$CARGO_HOME/bin:$PATH
    [ -x "$CARGO_HOME/bin/rustup" ] || curl -sSf https://sh.rustup.rs | sh -s -- -y -q --profile minimal --default-toolchain none --no-modify-path ;;
  darwin-arm64)
    export MACOSX_DEPLOYMENT_TARGET=14.0 ;;
  *) echo "unknown platform $P" >&2; exit 1 ;;
esac
rustup toolchain install --profile minimal "$TOOLCHAIN" 2>&1 | tail -1
flags=; [ "$P" = linux-amd64 ] && flags="-C target-cpu=x86-64-v3"
cd "$SRC"
RUSTFLAGS="$flags" cargo +"$TOOLCHAIN" build --release --locked > "$SRC/xollama-cargo.log" 2>&1 ||
  { grep -E -A20 '^error' "$SRC/xollama-cargo.log" | head -80; tail -30 "$SRC/xollama-cargo.log"; exit 1; }
tail -2 "$SRC/xollama-cargo.log"
cp target/release/rustingstrata "$OUT/rustingstrata"; chmod 755 "$OUT/rustingstrata"

case $P in
  linux-*)
    objcopy --strip-debug "$OUT/rustingstrata"
    glibc=$(objdump -T "$OUT/rustingstrata" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)
    [ "$(printf '%s\nGLIBC_2.28\n' "$glibc" | sort -V | tail -1)" = GLIBC_2.28 ] ||
      { echo "$P build needs $glibc, above the 2.28 floor" >&2; exit 1; }
    echo "glibc floor: $glibc"
    if [ "$P" = linux-amd64 ]; then cpu="release flags (RUSTFLAGS=-C target-cpu=x86-64-v3"; else cpu="generic arm64 target (upstream ships no arm64 build"; fi
    printf -- "- %s: built by xOllama in AlmaLinux 8 (glibc 2.28) with upstream's\n  %s, Rust %s,\n  cargo build --release --locked), debug information stripped.\n" "$P" "$cpu" "$TOOLCHAIN" > "$OUT/CREDIT" ;;
  darwin-arm64)
    strip -S "$OUT/rustingstrata"
    printf -- "- darwin-arm64: built by xOllama on macOS (deployment target 14.0; upstream\n  ships no macOS build), Rust %s, cargo build --release --locked.\n" "$TOOLCHAIN" > "$OUT/CREDIT" ;;
esac
cat "$OUT/CREDIT"
