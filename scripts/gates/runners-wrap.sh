#!/bin/bash
# Root wrapper for scripts/gates/runners-live.sh on solidPC: the embedder off
# the iGPU for the run (.claude/rules/solidpc-igpu-embedder.md), always back
# after. Run under: claude-hooks-res run solidpc:exclusive --perf --ttl 1h -- ...
#   T=<scratch> PKG=<runner dir> X=<binary> CONTROL=<gguf> CLAIMED=<gguf> [RUNNER=<name>] runners-wrap.sh
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
claude-hooks-daemon-ctl embedder switch cpu --reason "xollama: custom runners gate"
trap 'claude-hooks-daemon-ctl embedder reset; claude-hooks-daemon-ctl embedder status | head -3' EXIT
rm -rf "$T/pkg" "$T/models" "$T/runners"; mkdir -p "$T/models" "$T/runners"
cp -r "$PKG" "$T/pkg"; cp "$HERE/runners-live.sh" "$T/live.sh"
chown -R ollama: "$T"
timeout 3000 runuser -u ollama -- env T="$T" X="$X" CONTROL="$CONTROL" CLAIMED="$CLAIMED" RUNNER="${RUNNER:-rustingstrata}" "$T/live.sh"
rm -rf "$T/models" "$T/runners" "$T/pkg"
