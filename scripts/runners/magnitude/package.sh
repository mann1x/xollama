#!/bin/bash
# Builds and packages Magnitude's standalone engine as an xOllama custom runner
# (docs/xollama/runners.mdx, "Publishing one with xOllama").
#
#   scripts/runners/magnitude/package.sh <version> <work-dir>
#
# Upstream releases only its app (a self-updating service with its own model
# store and a fixed port), never the standalone `magnitude-engine`, so the
# runner is built from the release's tag: `cargo build -p magnitude-engine-cli`
# in AlmaLinux 9 with upstream's Linux release flags. glibc 2.34 is the floor,
# upstream's own: the engine calls mallinfo2 (glibc 2.33) for its memory
# accounting, above xOllama's 2.28. Its CUDA backend loads NVRTC 12 from `runtime/` beside `bin/`,
# so the archive carries the NVRTC redistributable upstream pins (its
# packages/release/src/targets.ts), checked by size and sha256.
# Linux amd64 only: upstream builds no Windows engine to take.
# Writes <work-dir>/dist/: the archive and sha256sum.txt, ready for
# `gh release create runner-magnitude-<version>`.
set -euo pipefail
V=${1:?version, e.g. 0.3.30}; W=${2:?work dir}
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(sed -n 1p "$HERE/upstream")
TAG=$(sed -n 2p "$HERE/upstream")$V
mkdir -p "$W/cargo" "$W/dist"
SRC=$W/src-$V
[ -d "$SRC" ] || git clone -q --depth 1 --branch "$TAG" "https://github.com/$REPO.git" "$SRC"
COMMIT=$(git -C "$SRC" rev-parse --short HEAD)
TOOLCHAIN=$(sed -n 's/^channel *= *"\(.*\)"/\1/p' "$SRC/inference/rust-toolchain.toml")

# NVRTC as upstream pins it; a change there stops the build until it is read.
NV_VERSION=12.9.86 NV_BYTES=114231976
NV_SHA=82913658363892dbc0f2638b070476234476e06e084fed60db861cb7e161a6af
grep -q "NVRTC_VERSION = \"$NV_VERSION\"" "$SRC/packages/release/src/targets.ts" &&
  grep -q "$NV_SHA" "$SRC/packages/release/src/targets.ts" ||
  { echo "upstream's NVRTC pin moved from $NV_VERSION; update package.sh" >&2; exit 1; }
NV_ROOT=cuda_nvrtc-linux-x86_64-$NV_VERSION-archive
NV_TAR=$W/$NV_ROOT.tar.xz
[ -f "$NV_TAR" ] || curl -sSfL -o "$NV_TAR" "https://developer.download.nvidia.com/compute/cuda/redist/cuda_nvrtc/linux-x86_64/$NV_ROOT.tar.xz"
[ "$(stat -c %s "$NV_TAR")" = "$NV_BYTES" ] && [ "$(sha256sum "$NV_TAR" | cut -d' ' -f1)" = "$NV_SHA" ] ||
  { echo "$NV_TAR: not the NVRTC upstream pins" >&2; exit 1; }

docker run --rm -v "$SRC":/src -v "$W/cargo":/cargo -v "$HERE/build-in-container.sh":/build.sh:ro \
  -e TOOLCHAIN="$TOOLCHAIN" almalinux:9 bash /build.sh
BIN=$SRC/inference/target/xollama/release/magnitude-engine
glibc=$(objdump -T "$BIN" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)
[ "$(printf '%s\nGLIBC_2.34\n' "$glibc" | sort -V | tail -1)" = GLIBC_2.34 ] ||
  { echo "linux build needs $glibc, above the 2.34 floor" >&2; exit 1; }

P=linux-amd64
D=$W/stage-$P/runner-magnitude-$V
rm -rf "$W/stage-$P"; mkdir -p "$D/bin" "$D/runtime"
cp "$BIN" "$D/bin/magnitude-engine"; chmod 755 "$D/bin/magnitude-engine"
cp "$SRC/LICENSE" "$D/LICENSE"
# The sonames are links in NVIDIA's archive, and a runner archive holds no
# links: write the files themselves under the names the engine opens.
tar -xJOf "$NV_TAR" "$NV_ROOT/lib/libnvrtc.so.$NV_VERSION" > "$D/runtime/libnvrtc.so.12"
tar -xJOf "$NV_TAR" "$NV_ROOT/lib/libnvrtc-builtins.so.$NV_VERSION" > "$D/runtime/libnvrtc-builtins.so.12.9"
chmod 755 "$D/runtime/"libnvrtc*
tar -xJOf "$NV_TAR" "$NV_ROOT/LICENSE" > "$D/runtime/NVRTC-LICENSE.txt"
[ -s "$D/runtime/libnvrtc.so.12" ] && [ -s "$D/runtime/libnvrtc-builtins.so.12.9" ] && [ -z "$(find "$D" -type l)" ]
S=$(sha256sum "$D/bin/magnitude-engine" | cut -d' ' -f1)
sed -e "s/@VERSION@/$V/" -e "s/@SHA_LINUX_AMD64@/$S/" "$HERE/runner.json.in" > "$D/runner.json"
cat > "$D/CREDITS.md" <<CRED
# Magnitude

Uses Magnitude's inference engine by Magnitude (https://github.com/$REPO).

magnitude-engine from Magnitude $V (tag $TAG, commit $COMMIT), unmodified,
distributed under the Apache License 2.0 (LICENSE).

- linux-amd64: \`magnitude-engine\` built by xOllama from that tag in AlmaLinux 9
  (glibc 2.34, the engine's floor) with upstream's Linux release flags (Rust $TOOLCHAIN,
  cargo build --release --locked -p magnitude-engine-cli, -C strip=debuginfo).
- runtime/: NVIDIA's NVRTC $NV_VERSION redistributable (libnvrtc.so.12 and
  libnvrtc-builtins.so.12.9), the release upstream pins, under NVIDIA's
  licence (runtime/NVRTC-LICENSE.txt).
CRED
rm -f "$W/dist/"*
tar -C "$W/stage-$P" --owner=0 --group=0 -cf - "runner-magnitude-$V" | zstd -19 -T0 -q -o "$W/dist/runner-magnitude-$V-$P.tar.zst"
(cd "$W/dist" && sha256sum runner-magnitude-*.tar.zst > sha256sum.txt && cat sha256sum.txt)
