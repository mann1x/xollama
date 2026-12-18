#!/bin/bash
# The engine-gap routing, live (T1 and T3 of v0.40.24-rc.1.xollama, STATE_SUMMARY 2026-12-18;
# fixtures in /srv/ml/gates/runners-models: d1/d1-2B-Q4_K_M.gguf, f8/Hy-MT3-1.8B-FP8.gguf):
#  T1 a decision type the pin lacks (LiquidAI d1-2B, lfm3-d1): stock at Warn,
#     scored; pinned engine=opencoti refused by r30 by name.
#  T3 an F8_E4M3 GGUF on an architecture opencoti serves (Hy-MT3 1.8B FP8,
#     hunyuan-dense): stock at Warn, 256 tokens; pinned engine=opencoti refused
#     by xOllama naming type_f8_e4m3_v1; XOLLAMA_ENGINE=llamacpp loads it with
#     no Warn and no refusal.
#   X=<xollama in an assembled rootfs> D1=<d1 .gguf> F8=<F8 .gguf> [OUT=] engine-gaps.sh
# Side server 127.0.0.1:22498 as `ollama`; run as root under a claim of the GPU.
set -uo pipefail
X=${X:?}; D1=${D1:?}; F8=${F8:?}; OUT=${OUT:-/srv/ml/gates/run/gaps}; H=127.0.0.1:22498
REQ=$(dirname "$0")/decision/req.json
STORE=$OUT/store; HOMEDIR=$OUT/home
install -d -o ollama "$OUT" "$STORE" "$HOMEDIR"
cli() { sudo -u ollama env HOME="$HOMEDIR" XOLLAMA_HOST=$H "$X" "$@"; }
up() { # up <log> [ENV=VAL...]
  LOG=$OUT/$1; shift
  ss -ltn | grep -q "$H " && { echo "22498 busy"; exit 1; }
  (setsid nohup sudo -u ollama env HOME="$HOMEDIR" OLLAMA_MODELS="$STORE" XOLLAMA_HOST=$H \
    OLLAMA_VULKAN=false OLLAMA_DEBUG=1 OLLAMA_KEEP_ALIVE=5m "$@" "$X" serve > "$LOG" 2>&1 &)
  for i in $(seq 240); do curl -s --max-time 2 http://$H/api/version >/dev/null && break; sleep 0.5; done
  echo "server ($*): $(curl -s http://$H/api/version)"
}
down() {
  P=$(ss -ltnp | grep "$H " | grep -o 'pid=[0-9]*' | head -1 | cut -d= -f2); [ -n "$P" ] && kill "$P"
  for i in $(seq 30); do ss -ltn | grep -q "$H " || break; sleep 1; done
}
gen() {
  curl -s -m 1800 http://$H/api/generate -d "{\"model\":\"$1\",\"prompt\":\"$2\",\"stream\":false,\"think\":false,\"options\":{\"num_predict\":256,\"temperature\":0}}" |
    python3 -c '
import json,sys
r=json.load(sys.stdin)
if "error" in r: print("  ERROR:", r["error"][:400]); sys.exit(0)
tps=r["eval_count"]/(r["eval_duration"]/1e9) if r.get("eval_duration") else 0
print("  done=%s eval=%d tok/s=%.1f text=%r" % (r.get("done_reason"), r.get("eval_count",0), tps, r["response"][:140]))'
}
score() { sed "s/\"model\":\"[A-Za-z-]*\"/\"model\":\"$1\"/" "$REQ" | curl -s -m 900 -w ' http=%{http_code}' http://$H/v1/systemone -H 'Content-Type: application/json' -d @- | cut -c1-300; echo; }
engines() { echo "  loads: stock $(grep -a 'starting llama-server' "$LOG" | grep -c 'lib/ollama/llama-server'), opencoti $(grep -a -c 'opencoti build' "$LOG")"; }
unload() { curl -s http://$H/api/generate -d "{\"model\":\"$1\",\"keep_alive\":0}" >/dev/null; sleep 4; }
mk() { printf 'FROM %s\n' "$2" > "$OUT/$1.Modelfile"; chown ollama "$OUT/$1.Modelfile"; cli create "$1" -f "$OUT/$1.Modelfile" > "$OUT/create-$1.log" 2>&1 || echo "  create $1 failed: $(tail -1 "$OUT/create-$1.log")"; }
pin() { cli cp "$1" "$1-oc" >/dev/null 2>&1; cli tweak model "$1-oc" --engine=opencoti -y >/dev/null 2>&1 || echo "  tweak $1-oc failed"; }

up serve-default.log
mk d1 "$D1"; mk f8 "$F8"; pin d1; pin f8
echo "== T1a d1 (lfm3-d1) default engine (want: stock, Warn, scored)"
score d1; engines
grep -a "decision model is served by stock" "$LOG" | cut -c1-260 | sed 's/^/  log: /' | head -2
unload d1
echo "== T1b d1 pinned engine=opencoti (want: refused by name, lfm3-d1)"
score d1-oc
grep -a -i "unsupported decision model type" "$LOG" | cut -c1-200 | sed 's/^/  log: /' | head -2
unload d1-oc
echo "== T3a F8 hunyuan-dense default engine (want: stock, Warn once, 256 tokens)"
gen f8 "Translate into French: The weather is lovely today and we are going to walk along the river."
gen f8 "Translate into German: A small bookshop opened on the corner of our street last week."
engines
grep -a "reads its tensor types or projector differently" "$LOG" | cut -c1-300 | sed 's/^/  log: /' | head -2
echo "  warn lines: $(grep -a -c 'reads its tensor types or projector differently' "$LOG")"
unload f8
echo "== T3b F8 pinned engine=opencoti (want: refused, names type_f8_e4m3_v1)"
gen f8-oc "Say hello."
down

up serve-llamacpp.log XOLLAMA_ENGINE=llamacpp
echo "== T3c F8 with XOLLAMA_ENGINE=llamacpp (want: stock, no Warn, no refusal, 256 tokens)"
gen f8 "Translate into Italian: The train leaves at seven and arrives just before noon."
engines
echo "  warn lines: $(grep -a -c 'reads its tensor types or projector differently' "$LOG")"
down
rm -rf "$STORE"
echo "22498 open: $(ss -ltn | grep -c "$H ")"; echo ENGINE-GAPS-DONE
