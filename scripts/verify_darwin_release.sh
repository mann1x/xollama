#!/bin/bash
# What a Mac decides on when the file is opened, and what the app's own
# updater decides on: both files, not only the one that was built last.
# Run on a Mac, from the repository root, after `scripts/build_darwin.sh build
# sign app`. The release workflow's macos job and scripts/build_darwin_local.sh
# (the Mac mini, when GitHub has no macOS runner) both run this, so a release
# built on either passes the same checks.
#   VERSION=<version> WANT=<go toolchain, e.g. go1.26.8> scripts/verify_darwin_release.sh [dist]
set -euo pipefail
: "${VERSION:?the release version}" "${WANT:?the planned Go toolchain}"
D=${1:-dist}
err() { echo "::error::$*"; exit 1; }
W=$(mktemp -d); trap 'rm -rf "$W"' EXIT
codesign --verify --deep --strict --verbose=2 "$D/xOllama.app"
spctl -a -vv "$D/xOllama.app" 2>&1 | tee "$W/spctl-app.txt"
grep -q 'source=Notarized Developer ID' "$W/spctl-app.txt" || err "Gatekeeper does not accept the app as notarized"
xcrun stapler validate "$D/xOllama.app"
xcrun stapler validate "$D/xOllama.dmg"
spctl -a -t open --context context:primary-signature -vv "$D/xOllama.dmg" 2>&1 | tee "$W/spctl-dmg.txt"
grep -q 'source=Notarized Developer ID' "$W/spctl-dmg.txt" || err "Gatekeeper does not accept the DMG as notarized"
# The zip is the only file the updater takes: the app inside it.
ditto -x -k "$D/xOllama-darwin.zip" "$W/unzipped"
xcrun stapler validate "$W/unzipped/xOllama.app"
codesign --verify --deep --strict "$W/unzipped/xOllama.app"
R=$W/unzipped/xOllama.app/Contents
"$R/Resources/xollama" --version 2>&1 | tee "$W/version.txt"
grep -q "$VERSION" "$W/version.txt" || err "the bundled xollama does not report $VERSION"
[ "$(plutil -extract CFBundleShortVersionString raw "$R/Info.plist")" = "$VERSION" ] \
  || err "Info.plist does not carry $VERSION"
for exe in "$R/Resources/xollama" "$R/MacOS/xOllama"; do
  got=$(go version "$exe" | awk '{print $NF}')
  echo "$exe: $got"
  [ "$got" = "$WANT" ] || err "$exe was built with $got, not $WANT"
  lipo "$exe" -verify_arch arm64
done
# If the app does not ask this fork's releases, it asks ollama.com and
# replaces the install with a stock ollama.
grep -qa "repos/mann1x/xollama/releases" "$R/MacOS/xOllama" \
  || err "the app does not name the fork's releases endpoint"
# The engine and its loader, as the pin names them for this platform.
test -f "$R/Resources/engines/ape-macos-aarch64" || err "no engine loader in the bundle"
codesign -d --entitlements - "$R/Resources/engines/ape-macos-aarch64" 2>/dev/null | grep -qa 'allow-unsigned-executable-memory' \
  || err "the engine loader lost its entitlement; under the hardened runtime it is killed at start"
ls -l "$R/Resources/engines"
# macOS ships no stock engine: one in the bundle would be a fallback nobody is
# told about.
if ls "$R/Resources" | grep -Eqx 'llama-server|llama-quantize'; then
  err "the bundle carries a stock llama.cpp binary; macOS runs opencoti only"
fi
for f in "$D/xOllama.dmg" "$D/xOllama-darwin.zip"; do
  size=$(stat -f %z "$f")
  [ "$size" -lt 2147483648 ] || err "$f is $size bytes, over GitHub's 2 GiB asset cap"
done
echo DARWIN-RELEASE-VERIFIED
