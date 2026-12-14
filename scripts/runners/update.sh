#!/bin/bash
# The custom-runner round (docs/protocols/RELEASE.md, step 1): for every
# runner xOllama publishes (a directory scripts/runners/<name>/ with
# package.sh and upstream, which names the repository and, on a second
# line, its tag prefix when that is not v), compare upstream's newest release with the newest
# runner-<name>-<version> release of mann1x/xollama.
#
#   scripts/runners/update.sh [name...]                     report only
#   scripts/runners/update.sh --build DIR [name...]         package each newer version into DIR/<name>
#   scripts/runners/update.sh --publish DIR [name...]       publish what --build left in DIR/<name>/dist
#
# Between --build and --publish: read upstream's changes and set the
# manifest's architectures and inline_reasoning to what the version serves
# (runner.json.in), then run G13 on DIR/<name>/dist (docs/protocols/VALIDATION.md).
# --publish is outward-facing: the owner says go first.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=${XOLLAMA_RUNNERS_REPO:-mann1x/xollama}
MODE=report DIR=
case "${1:-}" in
  --build|--publish) MODE=${1#--}; DIR=${2:?$1 needs a directory}; shift 2 ;;
esac
names=("$@")
if [ ${#names[@]} -eq 0 ]; then
  for d in "$HERE"/*/; do [ -f "$d/package.sh" ] && [ -f "$d/upstream" ] && names+=("$(basename "$d")"); done
fi

newest() { sort -V | tail -1; }
published=$(gh release list -R "$REPO" -L 500 --json tagName --jq '.[].tagName')
for n in "${names[@]}"; do
  [ -f "$HERE/$n/upstream" ] || { echo "$n: no scripts/runners/$n/upstream" >&2; exit 1; }
  # upstream: the repository, then optionally its tag prefix (default v).
  up=$(sed -n 1p "$HERE/$n/upstream")
  pre=$(sed -n 2p "$HERE/$n/upstream"); pre=${pre:-v}
  theirs=$(gh api "repos/$up/releases/latest" --jq .tag_name)
  theirs=${theirs#"$pre"}
  ours=$(printf '%s\n' "$published" | sed -n "s/^runner-$n-//p" | grep -v -- '-rc\|-beta\|-alpha' | newest || true)
  if [ -n "$ours" ] && [ "$(printf '%s\n%s\n' "$ours" "$theirs" | newest)" = "$ours" ]; then
    echo "$n: up to date ($ours; upstream $up $theirs)"
    continue
  fi
  echo "$n: upstream $up has $theirs, xOllama publishes ${ours:-nothing}"
  echo "  changes: https://github.com/$up/compare/$pre${ours:-$theirs}...$pre$theirs"
  case $MODE in
    report) ;;
    build)
      mkdir -p "$DIR/$n"
      "$HERE/$n/package.sh" "$theirs" "$DIR/$n"
      echo "  built: $DIR/$n/dist. Next: check runner.json.in against $theirs, run G13, then --publish." ;;
    publish)
      dist=$DIR/$n/dist
      ls "$dist"/runner-"$n"-"$theirs"-*.tar.zst "$dist/sha256sum.txt" >/dev/null
      (cd "$dist" && sha256sum -c --quiet sha256sum.txt)
      credits=$(tar --zstd -xOf "$(ls "$dist"/runner-"$n"-"$theirs"-*.tar.zst | head -1)" --wildcards '*/CREDITS.md')
      notes=$(mktemp)
      {
        echo "**A custom runner for xOllama, not an xOllama release.** Install it with \`xollama runners add $n\`, or move to it with \`xollama runners update\`."
        echo
        echo "$credits" | sed '1{/^# /d}'
      } > "$notes"
      # --latest=false: install.sh reads releases/latest. The tag goes on
      # origin/dev, whose discord-announce.yaml skips tags that are not v*.
      gh release create "runner-$n-$theirs" "$dist"/* -R "$REPO" --target "$(git rev-parse origin/dev)" \
        --latest=false --title "Runner: $n $theirs" --notes-file "$notes"
      rm -f "$notes"
      echo "  published runner-$n-$theirs (latest stays $(gh api "repos/$REPO/releases/latest" --jq .tag_name))" ;;
  esac
done
