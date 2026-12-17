#!/bin/bash
# Live check of llama.cpp runners (plans/llamacpp-runners.md): a side server
# built from this tree, as `ollama`, on 22499, with its own store and runners
# directory, so the service on 11434 is never touched. Each fork is added with
# `xollama runners add --llama-cpp` exactly as a user would, its model created
# and asked for 512 tokens on the 3090.
#
#   BEE=<beellama build/bin> TNET=<ternarynet build/bin> \
#   MODELS=/srv/ml/gates/runners-models scripts/gates/llamacpp-runners.sh
#
# Claim solidpc/gpu0 --perf first. The work dir is removed at the end.
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd); repo=$(git -C "$here" rev-parse --show-toplevel)
W=${W:-/srv/ml/llamacpp-forks/gate}
MODELS=${MODELS:-/srv/ml/gates/runners-models}
PORT=22499
export XOLLAMA_HOST=127.0.0.1:$PORT
rm -rf "$W"; mkdir -p "$W/bin" "$W/lib" "$W/store" "$W/runners" "$W/home"
ln -s /usr/local/lib/ollama "$W/lib/ollama"
(cd "$repo" && go build -o "$W/bin/xollama" .) || exit 1
chown -R ollama:ollama "$W"
X="$W/bin/xollama"

sudo -u ollama env HOME="$W/home" OLLAMA_MODELS="$W/store" XOLLAMA_RUNNERS="$W/runners" \
  XOLLAMA_HOST=$XOLLAMA_HOST OLLAMA_VULKAN=false OLLAMA_DEBUG=1 OLLAMA_KEEP_ALIVE=5m \
  "$X" serve > "$W/serve.log" 2>&1 &
sleep 1
SERVER=$(pgrep -u ollama -f "^$X serve" | head -1)
cleanup() { [ -n "${SERVER:-}" ] && kill "$SERVER" 2>/dev/null; sleep 3; }
trap cleanup EXIT
for _ in $(seq 1 60); do curl -sf -m 2 "http://$XOLLAMA_HOST/api/version" >/dev/null && break; sleep 1; done
echo "server pid $SERVER: $(curl -s "http://$XOLLAMA_HOST/api/version")"

as() { sudo -u ollama env HOME="$W/home" XOLLAMA_HOST=$XOLLAMA_HOST "$X" "$@"; }

gen() { # model prompt [options json]
  curl -s -m 900 "http://$XOLLAMA_HOST/api/generate" -d "{\"model\":\"$1\",\"prompt\":\"$2\",\"stream\":false,\"think\":false,\"options\":{\"num_predict\":512,\"temperature\":0${3:+,$3}}}" |
    python3 -c 'import json,sys
d=json.load(sys.stdin)
if "error" in d: print("  ERROR", d["error"]); sys.exit(1)
print("  %d tok %.1f tok/s prompt %.0f tok/s  %r" % (d["eval_count"], d["eval_count"]/d["eval_duration"]*1e9, d["prompt_eval_count"]/max(d["prompt_eval_duration"],1)*1e9, d["response"][:60]))'
}
ps() { curl -s "http://$XOLLAMA_HOST/api/ps" | python3 -c 'import json,sys
for m in json.load(sys.stdin)["models"]: print("  ps:", m["name"], m.get("engine",""), "vram", m.get("size_vram"), "of", m["size"])'; }
unload() { curl -s "http://$XOLLAMA_HOST/api/generate" -d "{\"model\":\"$1\",\"keep_alive\":0}" >/dev/null; sleep 3; }

if [ -n "${BEE:-}" ]; then
  echo "### BeeLlama: add"
  as runners add --llama-cpp "$BEE" --name beellama --yes \
     --arg=--reasoning-loop-guard --arg=off \
     --model-setting kv_tail_tokens=--kv-tail-tokens:int:0..4096 || exit 1
  as runners | sed -n '1,40p'
  printf 'FROM %s\nXOLLAMA {"version":13,"engine":"beellama","kv":{"k":"kvarn3","v":"kvarn3"}}\n' \
    "$MODELS/Qwen3.5-9B-Q4_K_M-SINQ-w32-s0.5.gguf" > "$W/Modelfile.bee"
  as create bee-sinq-kvarn3 -f "$W/Modelfile.bee" || exit 1
  for i in 1 2; do gen bee-sinq-kvarn3 "Explain how a hash map works, in detail."; done
  ps
  grep -E 'starting llama.cpp runner|predates flags|starting llama-server' "$W/serve.log" | tail -3 | cut -c1-600
  unload bee-sinq-kvarn3
  printf 'FROM %s\nXOLLAMA {"version":13,"engine":"beellama","kv":{"k":"q6_0","v":"q6_0"},"runner_settings":{"kv_tail_tokens":"256"}}\n' \
    "$MODELS/Qwen3.5-9B-Q4_K_M-SINQ-w32-s0.5.gguf" > "$W/Modelfile.bee6"
  as create bee-sinq-q6 -f "$W/Modelfile.bee6" || exit 1
  gen bee-sinq-q6 "Explain how a hash map works, in detail."
  ps
  unload bee-sinq-q6
  echo "### the same SINQ file on opencoti (control: the pinned engine)"
  printf 'FROM %s\n' "$MODELS/Qwen3.5-9B-Q4_K_M-SINQ-w32-s0.5.gguf" > "$W/Modelfile.oc"
  as create oc-sinq -f "$W/Modelfile.oc" || exit 1
  gen oc-sinq "Explain how a hash map works, in detail."
  ps
  unload oc-sinq
fi

if [ -n "${TNET:-}" ]; then
  T="$MODELS/t-qwen4-35b-a3b"
  printf 'FROM %s\nXOLLAMA {"version":13,"flash_attention":"on","placement":{"cpu_tensors":["per_layer_token_embd"]}}\n' \
    "$T/T-Qwen4-35B-A3B-*-of-00002.gguf" > "$W/Modelfile.tq0"
  as create tqwen4-plain -f "$W/Modelfile.tq0" || exit 1
  echo "### T-Qwen4, no engine, no runner listing its types: refused by name"
  gen tqwen4-plain "Hello"
  echo "### TernaryNet: add"
  as runners add --llama-cpp "$TNET" --name ternarynet --yes \
     --tensor-type 60=p5_0 --tensor-type 63=t3_1 --tensor-type 64=p5_1 --tensor-type 65=u9_1 \
     --tensor-type 66=u27_1 --tensor-type 67=t3_2 --tensor-type 68=u81_1 --tensor-type 69=t3_3 || exit 1
  echo "### T-Qwen4, no engine: claimed by ternarynet, which lists its tensor types"
  gen tqwen4-plain "Explain how a hash map works, in detail." '"num_ctx":16384'
  ps
  unload tqwen4-plain
  echo "### T-Qwen4 on ternarynet, table in host memory"
  printf 'FROM %s\nXOLLAMA {"version":13,"engine":"ternarynet","flash_attention":"on","placement":{"cpu_tensors":["per_layer_token_embd"]}}\n' \
    "$T/T-Qwen4-35B-A3B-*-of-00002.gguf" > "$W/Modelfile.tq"
  as create tqwen4 -f "$W/Modelfile.tq" || exit 1
  for i in 1 2; do gen tqwen4 "Explain how a hash map works, in detail." '"num_ctx":16384'; done
  ps
  grep -E 'starting llama.cpp runner|predates flags|starting llama-server' "$W/serve.log" | tail -3 | cut -c1-700
  unload tqwen4
fi

echo "### errors in the log"
grep -c -E 'level=ERROR' "$W/serve.log"
cp "$W/serve.log" "/srv/ml/llamacpp-forks/gate-serve-$(date +%H%M).log"
cleanup; trap - EXIT
rm -rf "$W"
