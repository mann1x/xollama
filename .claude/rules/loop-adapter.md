---
paths:
  - llm/engine_loop*.go
  - server/xollama_loop*.go
  - cmd/xollama_loop*.go
  - types/xollama/loop*.go
  - docs/xollama/loop-adapter.mdx
---

# Looped-core adapters (`loop-adapter` hook)

- A looped-core adapter (opencoti row 57.68, patch 0921; Looped-Qwen3.8-27B,
  OmnimergeLoop) is a GGUF with `general.type = adapter` and
  `adapter.type = looped`. Its own keys (`looped.core_start`, `core_end`,
  `default_passes`) are written **without** the architecture prefix, so
  `gguf.File.KeyValue` (which adds the prefix) cannot read them. Iterate
  `KeyValues()` instead, and note that `gguftest` prefixes them too, which is
  why the tests write their own headers. It is not a LoRA. Owner go-ahead:
  2026-12-07.
- **Create.** Upstream refuses every adapter: the CLI before it reads the
  Modelfile, the server on `r.Adapters`. xOllama lets an ADAPTER through only
  when its header says looped (`loopAdapterLines`, `loopAdaptersOnly`), and
  never on a safetensors import. It writes the adapter as upstream's
  `application/vnd.ollama.image.adapter` layer, replacing any adapter the
  `FROM` model carried, so `Model.AdapterPaths` holds it as on any old model.
  A LoRA keeps upstream's 400.
- **Launch.** `llamaServerConfigForModel` resolves `LlamaServerConfig.LoopAdapter`
  (`NewLoopAdapter`: the model's `loop` block over the adapter's defaults).
  The launch skips that adapter in upstream's `--lora` loop and adds
  `--loop-adapter <blob> --loop-passes N [--loop-cd-omega] [--loop-cd-ref]`
  after DCA. A load that cannot run it as a looped adapter is **refused, never
  degraded**: stock llama.cpp, a pin without `loop_adapter_v1`, or a base
  that isn't `qwen35`. `NeedsOpencoti` places it only where opencoti serves.
- **The feature is the pin's word.** The r26 engine accepts the flags (since
  r23) but declares no row. Never infer the feature from the cut. It goes live
  with the first pin whose `engine.txt` lists `loop_adapter_v1` (asked for r27,
  opencoti #2643).
- **Price every extra pass** (`loopShare`, the `Loop` part of
  `PredictOpencotiVRAM`): the core's full-attention layers' share of the K/V,
  plus the core's recurrent layers' share of the state, per pass past the
  first, plus the adapter file. The test holds it to opencoti's measured
  1024 → 1536 MiB at 16k f16 for T = 1 → 3. The MTP draft context is assumed
  not to grow with T; opencoti hasn't measured that yet.
- **The CLI's safetensors probe runs on every create.** `safetensorsCreateOptions`
  calls upstream's `configFromModelfile`, which refuses any ADAPTER, so it is
  given the Modelfile without the (already checked) looped lines
  (`withoutLoopAdapters`). Unit tests of `loopAdapterLines` alone missed it;
  the first live create did (2026-12-09). Guard
  `TestALoopedAdapterCreateReachesTheServer` (fails with the hook removed).
- **Live on r27** (solidPC 3090, 2026-12-09): Omnimerge-v6 Q4_K_M + the v3.1
  adapter, T = 3: "looped core ENGAGED: layers 24..39 x T=3 (96 effective
  layers)", 384 greedy tokens at 32.8 tok/s, coherent; predicted 18.9 GiB,
  used about 18.1 GiB.
- Per-request pass counts don't exist: the engine takes T at load (each pass
  keeps its own KV). A different T is a reload or another tag.
- KVarN with T > 1: r27 and r28 abort at load with kvarn3 (bug-4506); c14 r29
  loads it, measured 2026-12-10 on the 3090 (`OLLAMA_KV_CACHE_TYPE=kvarn3`,
  T = 3, ENGAGED, 384 greedy tokens at 31.3 tok/s, 0 asserts; r28 aborted).
- `--mmproj` with T > 1 works: measured 2026-12-11 on the 3090 with the
  published `mannix/omnimergeloop-v6:vision-Q4_K_M` pulled from ollama.com
  into a clean store (released `.3` binary, r29): ENGAGED x T=3, a correct
  description of a login screenshot, 384 tokens at 28.8 tok/s, MTP drafter
  kept (51.6 % accepted). The text tag: 34.9 tok/s, 69.0 % accepted.
- A pushed adapter layer survives the registry: the pull brings the
  `image.adapter` blob, and the launch finds it by its header.
- Registry row `loop-adapter`; user docs `docs/xollama/loop-adapter.mdx`.

```sh
go test ./llm/ ./server/ ./cmd/ ./types/xollama/ -run 'Loop|Looped'
```
