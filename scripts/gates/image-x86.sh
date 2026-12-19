#!/bin/bash
# G10 on amd64: the published image on solidPC with the GPU. IMG=<image>,
# default :dev; LOCAL=1 for an image that exists only on this host. LLM and MEDIA are the standing
# stores themselves (/srv/ml/gates/store, /srv/ml/media-store/models), mounted
# read-only: the container runs as root, and a gate store is never copied or
# hard-linked into a run dir (RELEASE.md step 9). Both already have
# manifests-v2, so a read-only store lists its models (v0.40.24-rc.1, 2026-12-18).
# The image is removed when the gate ends, and so is the one its tag pointed at
# before the pull: each is about 6 GB and a left-over filled solidPC's root
# disk (2026-10-11). KEEP=1 keeps the image for a gate that follows on it.
IMG=${IMG:-mannixita/xollama:dev}; N=xollama-image-gate; H=http://127.0.0.1:22498
LLM=${LLM:?a scratch model store with llama3}; MEDIA=${MEDIA:?a scratch media store}
ss -ltnp | grep -q '127.0.0.1:22498 ' && { echo "22498 busy"; exit 1; }
OLD=$(docker image inspect $IMG --format '{{.Id}}' 2>/dev/null)
[ -n "${LOCAL:-}" ] || docker pull -q $IMG || exit 1   # LOCAL=1: an image built here (the published one with this tree's engine), never pulled
NEW=$(docker image inspect $IMG --format '{{.Id}}')
[ -n "$OLD" ] && [ "$OLD" != "$NEW" ] && docker rmi "$OLD" >/dev/null 2>&1
trap 'docker rm -f $N >/dev/null 2>&1; [ -n "${KEEP:-}" ] || docker rmi $IMG >/dev/null 2>&1' EXIT
docker image inspect $IMG --format '{{.Architecture}}/{{.Os}} {{.Id}}'
up() { docker rm -f $N >/dev/null 2>&1; docker run -d --name $N --gpus all -p 127.0.0.1:22498:22434 -e OLLAMA_MODELS=/models -e OLLAMA_DEBUG=1 "$@" $IMG >/dev/null || exit 1
  for i in $(seq 60); do curl -s --max-time 2 $H/api/version >/dev/null && return; sleep 0.5; done; echo "server did not come up"; docker logs $N 2>&1 | tail -20; exit 1; }
gen() { for i in 1 2 3 4; do curl -s $H/api/generate -d "{\"model\":\"llama3:latest\",\"prompt\":\"Write a detailed essay about the history of the printing press, its inventors, and its effects on European society.\",\"stream\":false,\"options\":{\"num_predict\":512,\"seed\":$i,\"temperature\":0.7}}" | python3 -c "import sys,json; d=json.load(sys.stdin); e=d.get('error'); print('  $1 run $i', e if e else '%d tok %.1f tok/s load %.1fs'%(d['eval_count'], d['eval_count']/d['eval_duration']*1e9, d['load_duration']/1e9))"; done; }
echo "== opencoti, llama3, 512 tokens"
up -v $LLM:/models:ro
curl -s $H/api/xollama; echo; curl -s $H/api/version; echo
docker exec $N sh -c 'cat /usr/lib/ollama/PAYLOAD' | cut -c1-150
gen opencoti
curl -s $H/api/ps | python3 -c "import sys,json
for m in json.load(sys.stdin)['models']: print('  ps', m['name'], 'vram %.1f of %.1f GB'%(m['size_vram']/1e9, m['size']/1e9))"
docker logs $N 2>&1 | grep -a -E "using opencoti|falling back|using stock" | cut -c1-200 | sort | uniq -c | tail -2
echo "== llama.cpp (XOLLAMA_ENGINE=llamacpp)"
up -v $LLM:/models:ro -e XOLLAMA_ENGINE=llamacpp
gen llamacpp
docker logs $N 2>&1 | grep -a -E "using opencoti|using stock" | cut -c1-160 | sort | uniq -c | tail -2
echo "== speech, each clip transcribed back"
up -v $MEDIA:/models:ro
OUT=${OUT:-/srv/ml/xc9/out}; mkdir -p $OUT
for m in mannix/kokoro:82m mannix/kittentts:mini-0.8 mannix/supertonic:3 mannix/outetts:0.3; do f=$OUT/img_$(echo $m | tr '/:.' '___').mp3
  code=$(curl -s -o $f -w '%{http_code}' $H/v1/audio/speech -d "{\"model\":\"$m\",\"input\":\"The first ship came in at dawn.\"}")
  echo "  $m http=$code [$(file -b $f | cut -c1-30)] -> $(curl -s $H/v1/audio/transcriptions -F model=mannix/whisper:large-v3-turbo -F file=@$f | cut -c1-120)"; done
# A crash line is an engine that died: not a server stopping its engine
# ("stopped as asked"), nor a free-memory refresh whose listing was complete
# (refreshed=N) when its caller stopped waiting and the helper was killed.
crashes() { docker logs $N 2>&1 | grep -a -i "signal: \|unexpectedly\|panic" | grep -a -v 'stopped as asked\|free-memory refresh" .*refreshed=[1-9]\|refresh cut short by its caller'; }
crashes | grep -c "" | sed 's/^/crash lines: /'
crashes | cut -c1-400 | sed 's/^/  crash: /'
docker rm -f $N >/dev/null; echo IMAGE-X86-DONE
