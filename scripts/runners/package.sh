#!/bin/bash
# Packages a custom runner from its per-platform builds (one archive per
# platform, each with a runner.json naming only that platform's executable and
# its sha256: xOllama up to v0.40.22-xollama.2 checked every row whose path
# exists, and linux-amd64, linux-arm64 and darwin-arm64 share bin/<exe>), for
# `gh release create runner-<name>-<version>`:
#
#   scripts/runners/package.sh <name> <src-dir> <builds-dir> <dist-dir>
#
# <builds-dir>/<platform>/ is what scripts/runners/<name>/build.sh wrote. A
# platform with no build dir is left out; a platform the engine cannot run on
# is named, with the reason, in scripts/runners/<name>/unsupported.
set -euo pipefail
N=${1:?name}; SRC=${2:?src dir}; B=${3:?builds dir}; DIST=${4:?dist dir}
HERE=$(cd "$(dirname "$0")" && pwd)
. "$HERE/$N/runner.conf"
V=$(cat "$HERE/$N/version")
COMMIT=$(git -C "$SRC" rev-parse --short HEAD)
plats=()
for p in linux-amd64 linux-arm64 windows-amd64 darwin-arm64; do
  if [ -d "$B/$p" ]; then plats+=("$p")
  elif ! grep -q -- "^- $p:" "$HERE/$N/unsupported" 2>/dev/null; then
    echo "$p: no build, and scripts/runners/$N/unsupported does not name it" >&2; exit 1
  fi
done
[ ${#plats[@]} -gt 0 ] || { echo "no builds in $B" >&2; exit 1; }
rm -rf "$DIST"; mkdir -p "$DIST"
W=$(mktemp -d "$DIST/../stage.XXXX")
{ credits_head "$V" "$COMMIT"; for p in "${plats[@]}"; do cat "$B/$p/CREDIT"; done
  if [ -s "$HERE/$N/unsupported" ]; then printf '\nNot built:\n\n'; cat "$HERE/$N/unsupported"; fi; } > "$W/CREDITS.md"
for p in "${plats[@]}"; do
  e=$(exe "$p"); [ -f "$B/$p/$e" ] || { echo "$B/$p/$e missing" >&2; exit 1; }
  s=$(sha256sum "$B/$p/$e" | cut -d' ' -f1)
  d=$W/$p/runner-$N-$V; mkdir -p "$d"
  (cd "$B/$p" && tar -cf - --exclude=CREDIT .) | tar -xf - -C "$d"
  cp "$SRC/$LICENSE_FILE" "$W/CREDITS.md" "$d/"
  sed -e "s/@VERSION@/$V/" -e "s|@FILES@|[{\"platform\":\"$p\",\"path\":\"$e\",\"sha256\":\"$s\"}]|" "$HERE/$N/runner.json.in" |
    python3 -I -m json.tool > "$d/runner.json"
  # A workflow artifact drops the mode bits: the executable and the libraries beside it get them back.
  find "$d" -type f -exec chmod 644 {} +
  chmod 755 "$d/$(exe "$p")"; find "$d" -type f \( -name '*.so*' -o -name '*.dll' -o -name '*.dylib' \) -exec chmod 755 {} +
  [ -z "$(find "$d" -type l)" ] || { echo "$p: the archive would hold a link" >&2; exit 1; }
  tar -C "$W/$p" --owner=0 --group=0 -cf - "runner-$N-$V" | zstd -19 -T0 -q -o "$DIST/runner-$N-$V-$p.tar.zst"
done
rm -rf "$W"
(cd "$DIST" && sha256sum runner-"$N"-*.tar.zst > sha256sum.txt && cat sha256sum.txt)
