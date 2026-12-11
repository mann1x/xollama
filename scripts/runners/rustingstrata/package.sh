#!/bin/bash
# Builds and packages RustingStrata as an xOllama custom runner
# (docs/xollama/runners.mdx, "Publishing one with xOllama").
#
#   scripts/runners/rustingstrata/package.sh <version> <work-dir>
#
# Linux: built from upstream's tag in AlmaLinux 8 (glibc 2.28, xOllama's Linux
# floor) with upstream's release flags. Windows: upstream's own release
# binary (its CI, x86-64-v3), checked against the release's digest.
# Writes <work-dir>/dist/: one archive per platform and sha256sum.txt, ready
# for `gh release create runner-rustingstrata-<version>`.
set -euo pipefail
V=${1:?version, e.g. 1.8.2}; W=${2:?work dir}
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=RustingStudio/RustingStrata
mkdir -p "$W/cargo" "$W/dist"
SRC=$W/src-$V
[ -d "$SRC" ] || git clone -q --depth 1 --branch "v$V" "https://github.com/$REPO.git" "$SRC"
COMMIT=$(git -C "$SRC" rev-parse --short HEAD)
TOOLCHAIN=$(sed -n 's/^rust-version *= *"\(.*\)"/\1/p' "$SRC/Cargo.toml")

docker run --rm -v "$SRC":/src -v "$W/cargo":/cargo -v "$HERE/build-in-container.sh":/build.sh:ro \
  -e TOOLCHAIN="$TOOLCHAIN" almalinux:8 bash /build.sh
glibc=$(objdump -T "$SRC/target/release/rustingstrata" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)
[ "$glibc" = GLIBC_2.28 ] || [ "$(printf '%s\nGLIBC_2.28\n' "$glibc" | sort -V | tail -1)" = GLIBC_2.28 ] ||
  { echo "linux build needs $glibc, above the 2.28 floor" >&2; exit 1; }

stage() { # platform, binary name, source binary
  local d=$W/stage-$1/runner-rustingstrata-$V
  rm -rf "$W/stage-$1"; mkdir -p "$d"
  cp "$3" "$d/$2"; chmod 755 "$d/$2"
  cp "$SRC/LICENSE.md" "$d/"
  echo "$d"
}
L=$(stage linux-amd64 rustingstrata "$SRC/target/release/rustingstrata")
objcopy --strip-debug "$L/rustingstrata"
gh release download "v$V" -R "$REPO" -p rustingstrata-windows-x86_64.exe -D "$W" --clobber
want=$(gh api "repos/$REPO/releases/tags/v$V" --jq '.assets[] | select(.name=="rustingstrata-windows-x86_64.exe") | .digest' | sed 's/^sha256://')
got=$(sha256sum "$W/rustingstrata-windows-x86_64.exe" | cut -d' ' -f1)
[ -z "$want" ] || [ "$want" = "$got" ] || { echo "windows binary: sha256 $got, the release says $want" >&2; exit 1; }
Wd=$(stage windows-amd64 rustingstrata.exe "$W/rustingstrata-windows-x86_64.exe")

SL=$(sha256sum "$L/rustingstrata" | cut -d' ' -f1)
SW=$(sha256sum "$Wd/rustingstrata.exe" | cut -d' ' -f1)
for d in "$L" "$Wd"; do
  sed -e "s/@VERSION@/$V/" -e "s/@SHA_LINUX_AMD64@/$SL/" -e "s/@SHA_WINDOWS_AMD64@/$SW/" "$HERE/runner.json.in" > "$d/runner.json"
  cat > "$d/CREDITS.md" <<CRED
# RustingStrata

Uses RustingStrata by Vasyl Trefilov (https://github.com/$REPO).

RustingStrata $V (tag v$V, commit $COMMIT), unmodified, distributed under the
RustingStrata License 1.0 (LICENSE.md). RustingStrata itself is not sold.

- linux-amd64: built by xOllama in AlmaLinux 8 (glibc 2.28) with upstream's
  release flags (RUSTFLAGS=-C target-cpu=x86-64-v3, Rust $TOOLCHAIN,
  cargo build --release --locked), debug information stripped.
- windows-amd64: upstream's release binary rustingstrata-windows-x86_64.exe.
CRED
done
rm -f "$W/dist/"*
for p in linux-amd64 windows-amd64; do
  tar -C "$W/stage-$p" --owner=0 --group=0 -cf - "runner-rustingstrata-$V" | zstd -19 -q -o "$W/dist/runner-rustingstrata-$V-$p.tar.zst"
done
(cd "$W/dist" && sha256sum runner-rustingstrata-*.tar.zst > sha256sum.txt && cat sha256sum.txt)
