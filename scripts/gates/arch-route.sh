#!/bin/bash
# Targeted check for the arch-engine rule (llm/engine/arch.go): a GGUF whose
# architecture the pinned opencoti lacks is served by stock llama-server on the
# DEFAULT engine, said once at Warn, 256 tokens; the same model pinned to
# engine=opencoti is refused by the engine (the control). Generalizes the
# release's one-off scripts (Flint, v0.40.19-xollama.2) to any row.
#
#   X=<xollama in an assembled rootfs> GGUF=<local .gguf> ARCH=<row name> \
#     [NAME=<model name>] [OUT=<dir>] [FROM=<Modelfile FROM>] scripts/gates/arch-route.sh
#
# A split GGUF: GGUF= its first shard (the architecture is read there) and
# FROM= a wildcard over every shard (`.../Model-*.gguf`), as upstream's create
# wants; a single shard is refused ("has 1 shards, expected N").
# Since an engine pin that declares the row's feature, both arms should show
# opencoti instead (Flint and Qwen4 with c14 r26).
#
# The side server (127.0.0.1:22498) runs as `ollama` and sets no
# XOLLAMA_ENGINE (scripts/gates/serve-side.sh forces opencoti, so it is not
# used). Run as root under a claim of the GPU it loads on.
set -uo pipefail
X=${X:?an assembled xollama}; GGUF=${GGUF:?a local .gguf}; ARCH=${ARCH:?the arch.go row}
NAME=${NAME:-arch-$ARCH}; OUT=${OUT:-/srv/ml/gates/run/arch-$ARCH}; H=127.0.0.1:22498
STORE=$OUT/store; HOMEDIR=$OUT/home; LOG=$OUT/serve.log
install -d -o ollama "$OUT" "$STORE" "$HOMEDIR"
[ -r "$GGUF" ] || { echo "no $GGUF"; exit 1; }
cli() { sudo -u ollama env HOME="$HOMEDIR" XOLLAMA_HOST=$H "$X" "$@"; }

got=$(python3 -I - "$GGUF" <<'EOF'
import struct, sys
b = open(sys.argv[1], 'rb').read(1 << 16); o = 24
l = struct.unpack_from('<Q', b, o)[0]; o += 8; k = b[o:o + l].decode(); o += l + 4
l = struct.unpack_from('<Q', b, o)[0]; o += 8
print(b[o:o + l].decode() if k == 'general.architecture' else '?')
EOF
)
echo "gguf: $GGUF architecture=$got"
[ "$got" = "$ARCH" ] || { echo "the GGUF is $got, not $ARCH"; exit 1; }

ss -ltn | grep -q "$H " && { echo "22498 busy"; exit 1; }
(setsid nohup sudo -u ollama env HOME="$HOMEDIR" OLLAMA_MODELS="$STORE" XOLLAMA_HOST=$H \
  OLLAMA_VULKAN=false OLLAMA_DEBUG=1 OLLAMA_KEEP_ALIVE=5m "$X" serve > "$LOG" 2>&1 &)
for i in $(seq 240); do curl -s --max-time 2 http://$H/api/version >/dev/null && break; sleep 0.5; done
echo "server: $(curl -s http://$H/api/version)"

gen() { # model prompt
  curl -s -m 1800 http://$H/api/generate -d "{\"model\":\"$1\",\"prompt\":\"$2\",\"stream\":false,\"think\":false,\"options\":{\"num_predict\":256,\"temperature\":0}}" |
    python3 -c '
import json,sys
r=json.load(sys.stdin)
if "error" in r: print("  ERROR:", r["error"][:300]); sys.exit(0)
tps=r["eval_count"]/(r["eval_duration"]/1e9) if r.get("eval_duration") else 0
print("  done=%s eval=%d tok/s=%.1f load=%.1fs text=%r" % (r.get("done_reason"), r.get("eval_count",0), tps, r.get("load_duration",0)/1e9, ((r.get("thinking") or "")+r["response"])[:160]))'
}
engine_now() {
  pgrep -f "$(dirname "$X")/../lib/ollama/llama-server" >/dev/null && echo "  engine: stock llama-server"
  pgrep -f 'opencoti-llamafile' >/dev/null && echo "  engine: opencoti"; true; }
unload() { curl -s http://$H/api/generate -d "{\"model\":\"$1\",\"keep_alive\":0}" >/dev/null; sleep 4; }

printf 'FROM %s\n' "${FROM:-$GGUF}" > "$OUT/Modelfile"; chown ollama "$OUT/Modelfile"
cli create "$NAME" -f "$OUT/Modelfile" > "$OUT/create.log" 2>&1 || { echo "  create failed: $(tail -1 "$OUT/create.log")"; }

echo "== 1. $ARCH on the default engine (want: stock llama-server, Warn once, 256 tokens)"
gen "$NAME" "Write a Python function that merges two sorted lists, with a short explanation."
engine_now
grep -a "does not serve its architecture" "$LOG" | sed 's/^/  log: /' | cut -c1-260 | head -3
gen "$NAME" "Explain the difference between a process and a thread."
echo "  warn lines: $(grep -a -c 'does not serve its architecture' "$LOG")"
unload "$NAME"

echo "== 2. control: $ARCH pinned engine=opencoti (want: refused, unknown architecture)"
cli cp "$NAME" "$NAME-oc" >/dev/null 2>&1
cli tweak model "$NAME-oc" --engine=opencoti -y >/dev/null 2>&1 || echo "  tweak failed"
gen "$NAME-oc" "Say hello."
grep -a -i "unknown model architecture" "$LOG" | cut -c1-220 | head -2 | sed 's/^/  log: /'

P=$(ss -ltnp | grep "$H " | grep -o 'pid=[0-9]*' | head -1 | cut -d= -f2); [ -n "$P" ] && kill "$P"
for i in $(seq 30); do ss -ltn | grep -q "$H " || break; sleep 1; done
rm -rf "$STORE"   # the created model's blob is a copy of the GGUF
echo "22498 open: $(ss -ltn | grep -c "$H ")"; echo ARCH-ROUTE-DONE
