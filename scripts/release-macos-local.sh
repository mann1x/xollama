#!/bin/bash
# Build a release's macOS app on the Mac mini and hand it to the release
# workflow, for when GitHub has no macOS runner (RELEASE.md, "When GitHub has
# no macOS runner"). Run on a host where `gh` is logged in (solidPC), after
# claiming the Mac: `claude-hooks-res acquire macmini ... --no-perf`.
#   scripts/release-macos-local.sh <release PR number> [--dispatch]
# 1. Names the commit, version and Go toolchain exactly as the workflow's plan
#    job does (merged PR: its merge commit; open PR: its head, a dry run).
# 2. Builds, signs, notarizes and checks that commit on the Mac
#    (scripts/build_darwin_local.sh, sent from this checkout).
# 3. Puts xOllama.dmg, xOllama-darwin.zip and macos-build.json on a holding
#    draft, macos-local-<tag> (a draft has no git tag). The workflow's plan job
#    recreates the release draft on every run, so the files cannot go there.
# 4. With --dispatch, starts the workflow with macos=local, from dev's
#    definition (`--ref dev`; the commit built is still the PR's). Its
#    macos-local job checks the files against its own plan, moves them to the
#    release draft and deletes the holding draft; the hosted macos job is
#    skipped.
set -euo pipefail
pr=${1:?usage: release-macos-local.sh <release PR number> [--dispatch]}
dispatch=${2:-}
repo=mann1x/xollama
host=${MAC_HOST:-macmini}
here=$(cd "$(dirname "$0")" && pwd)
gh pr view "$pr" --repo "$repo" --json title,state,headRefOid,mergeCommit > /dev/null
title=$(gh pr view "$pr" --repo "$repo" --json title -q .title)
state=$(gh pr view "$pr" --repo "$repo" --json state -q .state)
re='^release: v([0-9]+\.[0-9]+\.[0-9]+)-(rc\.([1-9][0-9]*)\.xollama|xollama(\.([1-9][0-9]*))?)$'
[[ "$title" =~ $re ]] || { echo "PR #$pr is not a release PR: $title"; exit 1; }
version="${BASH_REMATCH[1]}-${BASH_REMATCH[2]}"; tag="v$version"
case "$state" in
  MERGED) sha=$(gh pr view "$pr" --repo "$repo" --json mergeCommit -q .mergeCommit.oid) ;;
  OPEN) sha=$(gh pr view "$pr" --repo "$repo" --json headRefOid -q .headRefOid) ;;
  *) echo "PR #$pr is $state"; exit 1 ;;
esac
gomod=$(gh api "repos/$repo/contents/go.mod?ref=$sha" -q .content | base64 -d | awk '$1=="go" {print $2; exit}')
line=$(cut -d. -f1,2 <<< "$gomod")
want=$(curl -fsSL 'https://go.dev/dl/?mode=json&include=all' \
  | jq -r --arg l "go$line" '[.[] | select(.stable) | .version | select(. == $l or startswith($l + "."))] | first // empty')
[ -n "$want" ] || { echo "no stable Go release on the go$line line"; exit 1; }
echo "PR #$pr ($state): $tag at $sha, Go $want"

work="dev/xollama/local-release/$version"
out=${OUT:-/srv/ml/gates/macos-local/$version}
rm -rf "$out" && mkdir -p "$out"
ssh "$host" "mkdir -p ~/dev/xollama/local-release"
scp -q "$here/build_darwin_local.sh" "$here/verify_darwin_release.sh" "$host:dev/xollama/local-release/"
# The Mac's login shell is zsh; the build script is bash.
ssh "$host" "BUILD_HOST=$host SHA=$sha VERSION=$version WANT=$want bash ~/dev/xollama/local-release/build_darwin_local.sh ~/$work" 2>&1 \
  | tee "$out/build.log" | grep -E 'DARWIN-|^::error::|error:|accepted|source=|valid' || true
grep -q DARWIN-LOCAL-BUILD-OK "$out/build.log" || { echo "the Mac build failed; log: $out/build.log"; exit 1; }
for f in xOllama.dmg xOllama-darwin.zip macos-build.json; do
  scp -q "$host:$work/repo/dist/$f" "$out/$f"
done
jq -e --arg s "$sha" --arg v "$version" --arg g "$want" '.sha == $s and .version == $v and .go == $g and .verified' \
  "$out/macos-build.json" > /dev/null || { echo "macos-build.json does not name this build"; exit 1; }
for f in xOllama.dmg xOllama-darwin.zip; do
  [ "$(sha256sum "$out/$f" | cut -c1-64)" = "$(jq -r --arg f "$f" '.sha256[$f]' "$out/macos-build.json")" ] \
    || { echo "$f changed on the way from the Mac"; exit 1; }
done

hold="macos-local-$tag"
gh release delete "$hold" --repo "$repo" --yes 2> /dev/null || true
gh release create "$hold" --repo "$repo" --draft --title "macOS build of $tag (holding draft)" \
  --notes "Built on $host from $sha by scripts/release-macos-local.sh; the release workflow's macos-local job moves these files to the $tag draft and deletes this one." \
  "$out/xOllama.dmg" "$out/xOllama-darwin.zip" "$out/macos-build.json"
echo "holding draft $hold ready"
if [ "$dispatch" = --dispatch ]; then
  gh workflow run xollama-release.yaml --repo "$repo" --ref dev -f pr="$pr" -f macos=local
  echo "dispatched: release workflow, PR #$pr, macos=local"
else
  echo "next: gh workflow run xollama-release.yaml --repo $repo --ref dev -f pr=$pr -f macos=local"
fi
