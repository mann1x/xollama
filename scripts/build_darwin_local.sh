#!/bin/bash
# The release's macOS app built on the Mac mini, for when GitHub has no macOS
# runner (the hosted job is "not acquired by Runner of type hosted" and
# cancelled after 15 minutes: 2026-12-24, v0.40.25-xollama.1). Run by
# scripts/release-macos-local.sh, never by hand: it is given the release commit,
# version and Go toolchain the workflow's plan job would name, builds that
# commit from a fresh clone of GitHub (never the working checkout), signs and
# notarizes it as the workflow does, and runs the workflow's own checks
# (scripts/verify_darwin_release.sh). No GitHub token is needed here.
#   SHA=<commit> VERSION=<version> WANT=<go toolchain> build_darwin_local.sh <work dir>
# Signing comes from the Mac's own file (default ~/dev/xollama/release-signing.env,
# XOLLAMA_SIGNING_ENV), never from the repository: APPLE_IDENTITY,
# APPLE_NOTARY_KEY (a path), APPLE_NOTARY_KEY_ID, APPLE_NOTARY_ISSUER, and
# SIGNING_KEYCHAIN with SIGNING_KEYCHAIN_PASS_FILE to unlock it.
set -euo pipefail
export PATH=/opt/homebrew/bin:$PATH
here=$(cd "$(dirname "$0")" && pwd)
: "${SHA:?}" "${VERSION:?}" "${WANT:?}"
W=${1:?a work directory}
[[ "$SHA" =~ ^[0-9a-f]{40}$ ]] || { echo "SHA must be a full commit id"; exit 1; }
env_file=${XOLLAMA_SIGNING_ENV:-$HOME/dev/xollama/release-signing.env}
# shellcheck source=/dev/null
. "$env_file"
for v in APPLE_IDENTITY APPLE_NOTARY_KEY APPLE_NOTARY_KEY_ID APPLE_NOTARY_ISSUER SIGNING_KEYCHAIN SIGNING_KEYCHAIN_PASS_FILE; do
  [ -n "${!v:-}" ] || { echo "$v is not set in $env_file"; exit 1; }
done
export APPLE_IDENTITY APPLE_NOTARY_KEY APPLE_NOTARY_KEY_ID APPLE_NOTARY_ISSUER
security unlock-keychain -p "$(cat "$SIGNING_KEYCHAIN_PASS_FILE")" "$SIGNING_KEYCHAIN"
n=$(security find-identity -v -p codesigning "$SIGNING_KEYCHAIN" | grep -c 'Developer ID Application' || true)
[ "$n" -ge 1 ] || { echo "no Developer ID Application identity in $SIGNING_KEYCHAIN"; exit 1; }

rm -rf "$W" && mkdir -p "$W" && cd "$W"
git init -q repo && cd repo
git remote add origin https://github.com/mann1x/xollama
git fetch -q --depth 1 origin "$SHA" && git checkout -q --detach FETCH_HEAD
[ "$(git rev-parse HEAD)" = "$SHA" ] || { echo "checked out $(git rev-parse HEAD), not $SHA"; exit 1; }
git log -1 --oneline
# The planned toolchain, fetched by the go command (checked against the Go
# checksum database), as the hosted job installs it from go.dev.
export GOTOOLCHAIN=$WANT
[ "$(go env GOVERSION)" = "$WANT" ] || { echo "go reports $(go env GOVERSION), not $WANT"; exit 1; }
sw_vers; xcodebuild -version; xcrun --sdk macosx --show-sdk-version; xcrun --find metal
export VERSION VOL_NAME=xOllama XOLLAMA_DMG_HEADLESS=1 APPLE_NOTARY_TIMEOUT=60m
export OLLAMA_BUILD_PARALLEL=${OLLAMA_BUILD_PARALLEL:-6} OLLAMA_BUILD_LOAD=${OLLAMA_BUILD_LOAD:-8}
# Downloads of the pinned engine, sha256-checked by cmake/opencoti-fetch.cmake.
export XOLLAMA_OPENCOTI_ENGINE_CACHE=${XOLLAMA_OPENCOTI_ENGINE_CACHE:-$HOME/dev/xollama/engine-cache}
sh scripts/build_darwin.sh build sign app
# The checks travel with this script (release-macos-local.sh sends both): a
# release commit made before they existed has none in its tree.
VERSION=$VERSION WANT=$WANT bash "$here/verify_darwin_release.sh" dist
# What the workflow's macos-local job checks against its own plan.
# The host as the driver names it (its ssh alias), never the Mac's own name:
# a Mac's computer name usually carries its owner's.
host=${BUILD_HOST:-mac}
jq -n --arg sha "$SHA" --arg version "$VERSION" --arg go "$WANT" --arg host "$host" \
  --arg macos "$(sw_vers -productVersion)" --arg xcode "$(xcodebuild -version | head -1)" \
  --arg built "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --arg dmg "$(shasum -a 256 dist/xOllama.dmg | cut -c1-64)" \
  --arg zip "$(shasum -a 256 dist/xOllama-darwin.zip | cut -c1-64)" \
  '{sha: $sha, version: $version, go: $go, host: $host, macos: $macos, xcode: $xcode, built: $built,
    verified: true, sha256: {"xOllama.dmg": $dmg, "xOllama-darwin.zip": $zip}}' > dist/macos-build.json
cat dist/macos-build.json
echo DARWIN-LOCAL-BUILD-OK
