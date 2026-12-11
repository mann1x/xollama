#!/bin/bash
# Builds RustingStrata in AlmaLinux 8 (glibc 2.28, xOllama's Linux floor) with upstream's release flags.
set -e
dnf -q -y install gcc gcc-c++ make git perl >/dev/null
export CARGO_HOME=/cargo RUSTUP_HOME=/cargo/rustup PATH=/cargo/bin:$PATH
[ -x /cargo/bin/cargo ] || curl -sSf https://sh.rustup.rs | sh -s -- -y -q --profile minimal --default-toolchain "${TOOLCHAIN:-1.95.0}" --no-modify-path
cd /src
RUSTFLAGS="-C target-cpu=x86-64-v3" cargo build --release --locked 2>&1 | tail -5
objdump -T target/release/rustingstrata | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1
