#!/bin/bash
# Builds Magnitude's standalone engine (magnitude-engine, crate
# magnitude-engine-cli) in AlmaLinux 9 (glibc 2.34, upstream's own Linux floor:
# the engine calls glibc 2.33's mallinfo2 for its memory accounting, so it
# cannot be built for xOllama's 2.28 unmodified) with upstream's Linux release
# flags: no target-cpu, DWARF stripped.
set -eo pipefail
dnf -q -y install gcc gcc-c++ make cmake git perl clang >/dev/null
export CARGO_HOME=/cargo RUSTUP_HOME=/cargo/rustup PATH=/cargo/bin:$PATH
[ -x /cargo/bin/rustup ] || curl -sSf https://sh.rustup.rs | sh -s -- -y -q --profile minimal --default-toolchain none --no-modify-path
cd /src/inference && mkdir -p target
rustup toolchain install --profile minimal "${TOOLCHAIN:?}" 2>&1 | tail -1
CARGO_TARGET_DIR=/src/inference/target/xollama CARGO_ENCODED_RUSTFLAGS="-Cstrip=debuginfo" \
  cargo +"$TOOLCHAIN" build --release --locked -p magnitude-engine-cli --bin magnitude-engine > target/xollama-cargo.log 2>&1 ||
  { grep -E -A20 '^error' target/xollama-cargo.log | head -80; exit 1; }
tail -2 target/xollama-cargo.log
objdump -T target/xollama/release/magnitude-engine | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1
