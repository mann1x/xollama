#!/bin/bash
# The custom-runner round (docs/protocols/RELEASE.md, step 1): for every
# runner xOllama publishes (a directory scripts/runners/<name>/ with build.sh,
# version and upstream, which names the repository and, on a second line, its
# tag prefix when that is not v), compare upstream's newest release with the
# version xOllama builds and the newest runner-<name>-<version> release.
#
#   scripts/runners/update.sh [name...]                 report only
#   scripts/runners/update.sh --bump [name...]          write upstream's newest version into <name>/version
#   scripts/runners/update.sh --fetch DIR [name...]     download the built runner into DIR/<name>/dist
#   scripts/runners/update.sh --publish DIR [name...]   publish DIR/<name>/dist
#
# Builds run in .github/workflows/runner-build.yaml, one host per platform
# (linux-amd64, linux-arm64, windows-amd64, darwin-arm64): pushing a changed
# <name>/version (or recipe) to dev builds that runner. Between the bump and
# --publish: read upstream's changes, set runner.json.in's architectures and
# inline_reasoning to what the version serves, --fetch, and run G13 on every
# platform (docs/protocols/VALIDATION.md). --publish is outward-facing: the
# owner says go first. Publishing a version already released replaces its
# assets and notes (a platform added to it).
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=${XOLLAMA_RUNNERS_REPO:-mann1x/xollama}
MODE=report DIR=
case "${1:-}" in
  --bump) MODE=bump; shift ;;
  --fetch|--publish) MODE=${1#--}; DIR=${2:?$1 needs a directory}; shift 2 ;;
esac
names=("$@")
if [ ${#names[@]} -eq 0 ]; then
  for d in "$HERE"/*/; do [ -f "$d/build.sh" ] && [ -f "$d/version" ] && [ -f "$d/upstream" ] && names+=("$(basename "$d")"); done
fi

newest() { sort -V | tail -1; }
published=$(gh release list -R "$REPO" -L 500 --json tagName --jq '.[].tagName')
for n in "${names[@]}"; do
  [ -f "$HERE/$n/upstream" ] || { echo "$n: no scripts/runners/$n/upstream" >&2; exit 1; }
  up=$(sed -n 1p "$HERE/$n/upstream")
  pre=$(sed -n 2p "$HERE/$n/upstream"); pre=${pre:-v}
  theirs=$(gh api "repos/$up/releases/latest" --jq .tag_name); theirs=${theirs#"$pre"}
  pinned=$(cat "$HERE/$n/version")
  ours=$(printf '%s\n' "$published" | sed -n "s/^runner-$n-//p" | grep -v -- '-rc\|-beta\|-alpha' | newest || true)
  echo "$n: upstream $up $theirs, built $pinned, published ${ours:-nothing}"
  [ "$(printf '%s\n%s\n' "$pinned" "$theirs" | newest)" = "$pinned" ] ||
    echo "  newer upstream: https://github.com/$up/compare/$pre$pinned...$pre$theirs"
  case $MODE in
    report) ;;
    bump)
      if [ "$pinned" != "$theirs" ]; then
        echo "$theirs" > "$HERE/$n/version"
        echo "  version -> $theirs; check runner.json.in, commit and push to dev to build it"
      fi ;;
    fetch)
      # The first run holding the artifact; the loop stops there (a head
      # closing the pipe early is a SIGPIPE, fatal under pipefail).
      run=
      for id in $(gh run list -R "$REPO" --workflow runner-build.yaml --status success -L 50 --json databaseId --jq '.[].databaseId'); do
        if [ -n "$(gh api "repos/$REPO/actions/runs/$id/artifacts" --jq ".artifacts[] | select(.name==\"runner-$n-$pinned\" and (.expired|not)) | .id")" ]; then
          run=$id; break
        fi
      done
      [ -n "$run" ] || { echo "  no successful build of runner-$n-$pinned: push $n/version to dev" >&2; exit 1; }
      rm -rf "$DIR/$n/dist"; mkdir -p "$DIR/$n"
      gh run download "$run" -R "$REPO" -n "runner-$n-$pinned" -D "$DIR/$n/dist"
      (cd "$DIR/$n/dist" && sha256sum -c --quiet sha256sum.txt && ls)
      echo "  fetched from run $run. Next: G13 on every platform, then --publish." ;;
    publish)
      dist=$DIR/$n/dist
      ls "$dist"/runner-"$n"-"$pinned"-*.tar.zst "$dist/sha256sum.txt" >/dev/null
      (cd "$dist" && sha256sum -c --quiet sha256sum.txt)
      credits=$(tar --zstd -xOf "$(ls "$dist"/runner-"$n"-"$pinned"-*.tar.zst | head -1)" --wildcards '*/CREDITS.md')
      plats=$(cd "$dist" && ls runner-"$n"-"$pinned"-*.tar.zst | sed "s/^runner-$n-$pinned-//; s/\.tar\.zst$//" | paste -sd' ')
      notes=$(mktemp)
      {
        echo "**A custom runner for xOllama, not an xOllama release.** Install it with \`xollama runners add $n\`, or move to it with \`xollama runners update\`."
        echo
        echo "Platforms: $plats."
        echo
        echo "$credits" | sed '1{/^# /d}'
      } > "$notes"
      if printf '%s\n' "$published" | grep -qx "runner-$n-$pinned"; then
        gh release upload "runner-$n-$pinned" "$dist"/* -R "$REPO" --clobber
        gh release edit "runner-$n-$pinned" -R "$REPO" --notes-file "$notes"
        echo "  republished runner-$n-$pinned: $plats"
      else
        # --latest=false: install.sh reads releases/latest. The tag goes on
        # origin/dev, whose discord-announce.yaml skips tags that are not v*.
        gh release create "runner-$n-$pinned" "$dist"/* -R "$REPO" --target "$(git rev-parse origin/dev)" \
          --latest=false --title "Runner: $n $pinned" --notes-file "$notes"
        echo "  published runner-$n-$pinned: $plats"
      fi
      rm -f "$notes"
      echo "  latest stays $(gh api "repos/$REPO/releases/latest" --jq .tag_name)" ;;
  esac
done
