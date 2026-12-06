#!/bin/bash
# The engine's granted window reaches the client (X-Context-Window) and a
# client's placement window is booked, on a model WITHOUT PolyKV pools too.
# opencoti c13's patch 0718 (bug-4140) tied window booking to the 429 gate, so
# from c13 to c14 r24 a plain model booked nothing: no header, placement
# silently ignored (bug-4471, fixed by opencoti c14 r25, elastic_window_unpooled_v1).
# No gate looked at a plain model, so it shipped for six weeks; this one does.
#
#   X=<xollama in an assembled rootfs> STORE=<store with qwen2.5:1.5b> [OUT=<dir>] scripts/gates/window-check.sh
#
# Arms (side server 127.0.0.1:22498 as `ollama`, 256 tokens each):
#   1. opencoti, plain model: the header on /api/chat streamed and not, and on
#      /v1/chat/completions.
#   2. opencoti, placement {num_ctx 8192, num_ctx_min 4096} with a session: a
#      header between 4096 and 8192.
#   3. opencoti, four requests at once on the plain model: none refused (429).
#      Without PolyKV a request that does not fit waits, as upstream (bug-4140).
#  3b. opencoti, plain model, num_ctx 512 and 700 tokens asked: all 700, the
#      context shifts (bug-4473: c14 r25 stopped the reply at its window).
#   4. opencoti, XOLLAMA_SESSION_POOL=1 (PolyKV pools): the header.
#   5. stock llama.cpp (XOLLAMA_ENGINE=llamacpp): no header (off means off).
# XENV adds server environment to every arm (CUDA_VISIBLE_DEVICES=-1: CPU only).
# Prints WINDOW-ALL-PASS or the failing arms. Run as root under a claim of the GPU.
set -uo pipefail
X=${X:?an assembled xollama}; STORE=${STORE:?a store with qwen2.5:1.5b}
OUT=${OUT:-/srv/ml/gates/run/window}; H=127.0.0.1:22498; M=${MODEL:-qwen2.5:1.5b}
HOMEDIR=$OUT/home; install -d -o ollama "$OUT" "$HOMEDIR"; fails=()
fail() { fails+=("$1"); echo "  FAIL: $1"; }

start() { # $1 arm name, rest: extra env
  local arm=$1; shift
  ss -ltn | grep -q "$H " && { echo "22498 busy"; exit 1; }
  (setsid nohup sudo -u ollama env HOME="$HOMEDIR" OLLAMA_MODELS="$STORE" XOLLAMA_HOST=$H OLLAMA_VULKAN=false \
    OLLAMA_DEBUG=1 OLLAMA_KEEP_ALIVE=5m ${XENV:-} "$@" "$X" serve > "$OUT/serve-$arm.log" 2>&1 &)
  for i in $(seq 240); do curl -s --max-time 2 http://$H/api/version >/dev/null && return; sleep 0.5; done
  echo "NO SERVER"; exit 1
}
stop() {
  local p; p=$(ss -ltnp | grep "$H " | grep -o 'pid=[0-9]*' | head -1 | cut -d= -f2); [ -n "$p" ] && kill "$p"
  for i in $(seq 40); do ss -ltn | grep -q "$H " || return 0; sleep 1; done; echo "SERVER STILL UP"; exit 1
}
# window <path> <body> -> prints "<http code> <X-Context-Window or ->"
window() {
  curl -s -m 600 -D "$OUT/h.txt" -o "$OUT/b.txt" "http://$H$1" -d "$2" >/dev/null
  echo "$(head -1 "$OUT/h.txt" | awk '{print $2}') $(grep -i '^x-context-window:' "$OUT/h.txt" | awk '{print $2}' | tr -d '\r' | grep . || echo -)"
}
q='"messages":[{"role":"user","content":"Explain how a hash map handles collisions, with an example in Go."}]'
o='"options":{"num_predict":256,"temperature":0}'
want_header() { # $1 label $2 "code window"
  echo "  $1: $2"; set -- "$1" $2
  [ "$2" = 200 ] && [ "$3" != - ] && [ "$3" -gt 0 ] 2>/dev/null || fail "$1 (want 200 and a window)"
}

echo "== 1-3. opencoti, plain model ($M, no pools)"
start oc XOLLAMA_ENGINE=opencoti
for s in false true; do want_header "/api/chat stream=$s" "$(window /api/chat "{\"model\":\"$M\",\"stream\":$s,$q,$o}")"; done
want_header "/v1/chat/completions" "$(window /v1/chat/completions "{\"model\":\"$M\",\"max_tokens\":256,\"temperature\":0,$q}")"
r=$(window /api/chat "{\"model\":\"$M\",\"session_id\":\"window-check-1\",\"placement\":{\"num_ctx\":8192,\"num_ctx_min\":4096},\"stream\":false,$q,$o}")
echo "  placement 8192/4096: $r"; set -- $r
[ "$1" = 200 ] && [ "$2" != - ] && [ "$2" -ge 4096 ] 2>/dev/null && [ "$2" -le 8192 ] || fail "placement (want 200 and 4096 <= window <= 8192)"
for k in 1 2 3 4; do
  curl -s -m 600 -o /dev/null -w '%{http_code}\n' http://$H/api/chat -d "{\"model\":\"$M\",\"stream\":false,$q,$o}" > "$OUT/c$k.txt" &
done; wait
codes=$(cat "$OUT"/c[1-4].txt | sort | uniq -c | tr -s ' ' | tr '\n' ' '); echo "  4 at once: $codes"
grep -q -v '^200$' "$OUT"/c[1-4].txt && fail "4 at once (want every one 200, no 429)"
grep -a -o -E -- "--admission-poolless [a-z]+|--polykv-max-pools [0-9]+|--kv-unified" "$OUT/serve-oc.log" | sort -u | sed 's/^/  args: /'
# 3b. Past the window: num_ctx 512, 700 tokens asked. xollama always passes
# --context-shift, so the reply shifts and runs to 700. r25 stopped it at its
# booked window (~500 tokens in all, "session allocation ... full"; bug-4473).
cq='"messages":[{"role":"user","content":"Count from 1 to 2000, one number per line, no other text."}]'
curl -s -m 900 -o "$OUT/b.txt" http://$H/api/chat -d "{\"model\":\"$M\",\"stream\":false,$cq,\"options\":{\"num_ctx\":512,\"num_predict\":700,\"temperature\":0}}"
n=$(grep -o '"eval_count":[0-9]*' "$OUT/b.txt" | cut -d: -f2); dr=$(grep -o '"done_reason":"[a-z]*"' "$OUT/b.txt" | cut -d'"' -f4)
echo "  past the window (num_ctx 512, 700 asked): ${n:-none} tokens, done_reason ${dr:-none}"
[ "${n:-0}" -ge 700 ] 2>/dev/null || fail "past the window (want 700 tokens: --context-shift)"
grep -a -m1 -o "session allocation '[^']*' full[^—]*" "$OUT/serve-oc.log" | sed 's/^/  engine: /'
stop

echo "== 4. opencoti, XOLLAMA_SESSION_POOL=1"
start pool XOLLAMA_ENGINE=opencoti XOLLAMA_SESSION_POOL=1
want_header "/api/chat with pools" "$(window /api/chat "{\"model\":\"$M\",\"stream\":false,$q,$o}")"
stop

echo "== 5. stock llama.cpp"
start lc XOLLAMA_ENGINE=llamacpp
r=$(window /api/chat "{\"model\":\"$M\",\"stream\":false,$q,$o}"); echo "  /api/chat: $r"; set -- $r
[ "$1" = 200 ] && [ "$2" = - ] || fail "stock (want 200 and no header)"
stop

rm -f "$OUT"/h.txt "$OUT"/b.txt "$OUT"/c[1-4].txt
if [ ${#fails[@]} -eq 0 ]; then echo WINDOW-ALL-PASS; else echo "WINDOW-FAILED: ${fails[*]}"; exit 1; fi
