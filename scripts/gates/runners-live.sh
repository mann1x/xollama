#!/bin/bash
# Custom runners, live (docs/xollama/runners.mdx): a runner pinned by a model
# (CONTROL, a GGUF opencoti also serves) and a runner claiming an architecture
# the pinned opencoti lacks (CLAIMED), on a side server :22999 with a scratch
# store. Run as the `ollama` user through scripts/gates/runners-wrap.sh, which
# claims solidpc and keeps the iGPU embedder off the iGPU while it runs.
#   T=<scratch dir holding pkg/> X=<xollama binary> CONTROL=<gguf> CLAIMED=<gguf> runners-live.sh
T=${T:?scratch dir}; X=${X:?xollama binary}; CONTROL=${CONTROL:?gguf}; CLAIMED=${CLAIMED:?gguf}
RUNNER=${RUNNER:-rustingstrata}
export XOLLAMA_HOST=127.0.0.1:22999 OLLAMA_MODELS=$T/models XOLLAMA_RUNNERS=$T/runners OLLAMA_NOPRUNE=1 HOME=$T CUDA_VISIBLE_DEVICES=0
H=http://127.0.0.1:22999
$X serve > $T/serve.log 2>&1 & SP=$!
trap 'kill $SP; wait $SP 2>/dev/null' EXIT
for i in $(seq 30); do curl -sf -m 2 $H/api/version >/dev/null && break; sleep 1; done
$X runners add --dir $T/pkg --force
chat() { # model, json-extra
  curl -s -m 900 $H/api/chat -d "{\"model\":\"$1\",\"stream\":false,\"options\":{\"temperature\":0,\"num_predict\":320,\"num_ctx\":8192}$2}" ; echo; }
summ() { python3 -I -c '
import json,sys
d=json.loads(sys.stdin.read() or "{}")
m=d.get("message",{})
print("error:",d.get("error")) if "error" in d else None
print("eval_count",d.get("eval_count"),"tok/s %.1f"%(d.get("eval_count",0)/max(d.get("eval_duration",1),1)*1e9),"done",d.get("done_reason"))
print("thinking:",len(m.get("thinking") or ""),"chars; content:",repr((m.get("content") or "")[:160]))
print("tool_calls:",json.dumps(m.get("tool_calls"))[:300])'; }
mk() { printf 'FROM %s\n' "$2" > $T/Modelfile.$1; $X create $1 -f $T/Modelfile.$1 >/dev/null 2>&1 || { echo "create $1 failed"; $X create $1 -f $T/Modelfile.$1; }; }
TOOLS=',"tools":[{"type":"function","function":{"name":"get_weather","description":"Weather for a city","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}}}]'

echo "=== control: $(basename "$CONTROL") pinned to $RUNNER"
mk control "$CONTROL"
$X tweak model control --engine=$RUNNER 2>&1 | tail -2
$X show control | grep -i -A1 engine; $X show control | grep -q $RUNNER || { echo "engine not set: stop"; exit 1; }
chat control ',"think":false,"messages":[{"role":"user","content":"Write a detailed explanation of how a hash map works, with collisions and resizing."}]' | summ
chat control ',"think":true,"messages":[{"role":"user","content":"What is 17*23? Answer briefly."}]' | summ
chat control ',"think":false,"messages":[{"role":"user","content":"What is the weather in Rome?"}]'"$TOOLS" | summ
$X ps; $X runners | head -6
grep -c "starting custom runner" $T/serve.log
echo "--- raw generate (must be refused by name)"
curl -s -m 60 $H/api/generate -d '{"model":"control","prompt":"hi","raw":true,"stream":false}'; echo
echo "--- embed (must be refused by name)"
curl -s -m 60 $H/api/embed -d '{"model":"control","input":"hi"}'; echo
echo "--- remove while loaded (must be refused)"
$X runners remove $RUNNER
$X stop control; sleep 3

for n in claimed; do
  f=$CLAIMED
  echo "=== claimed: $n ($f), no engine stated"
  mk $n "$f"
  chat $n ',"messages":[{"role":"user","content":"Write a detailed explanation of how a hash map works, with collisions and resizing."}]' | summ
  # Thinking on, room to finish: the reasoning must arrive as thinking and
  # the answer as content (inline_reasoning, when the manifest lists it).
  chat $n ',"think":true,"messages":[{"role":"user","content":"What is 17*23? Answer briefly."}],"options":{"temperature":0,"num_predict":1024,"num_ctx":8192}' | summ
  $X ps
  $X stop $n; sleep 3
done
echo "=== claims off: the claimed model goes back to stock"
$X runners modify $RUNNER --claims=false
chat claimed ',"messages":[{"role":"user","content":"Say hello in five words."}],"options":{"num_predict":16}' | summ
$X ps; $X stop claimed
grep -E 'custom runner|starting llama-server|served by' $T/serve.log | cut -c1-400 | head -20
