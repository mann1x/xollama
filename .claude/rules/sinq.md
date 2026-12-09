---
paths:
  - llm/engine_sinq.go
  - llm/engine_sinq_test.go
  - llm/llama_server.go
  - docs/features/engine-opencoti-llamafile.md
---

# SINQ GGUFs (`sinq` hook)

- A SINQ-conditioned GGUF (Bee's `qk_sinq`, such as the Bartowski-SINQ Qwen3.5
  and Qwen3.8 quants) has a second scale tensor for each conditioned weight.
  It marks itself with the exact key `beellama.qk_sinq.version` (`sinqKey`).
  `isSINQ` reads that key with `ExactKeyValue`, never with a prefixed lookup.
- opencoti loads it from c14 r27 (patch 0970, feature `sinq_gguf_v1`,
  `FeatureSINQ`), on qwen35 only, and refuses row and tensor split for it.
  An older engine fails with "wrong number of tensors", which does not say
  why, so xOllama refuses the load first and names the reason (opencoti
  #2649/#2651).
- **`sinqRefusal`** (`llm/engine_sinq.go`) returns an error on opencoti in
  three cases: the pin lacks `sinq_gguf_v1` (`sinqServed`, a var for the
  tests), the base is not `qwen35`, or `LLAMA_ARG_SPLIT_MODE` is `row` or
  `tensor`. That variable comes from the server's GPU policy.
- **Off means off.** For a file that is not SINQ, or a load opencoti does not
  serve, it returns nil. Stock llama.cpp keeps its own failure.
- The feature comes from the pin. Never infer it from the cut.
- Hooks in `llm/llama_server.go`:
  - the `llamaServerLaunchConfig.sinq` field, set from `isSINQ(f)` in
    `NewLlamaServerRunner`;
  - the `sinqRefusal(...)` check in `startLlamaServer`, before
    `appendLoopAdapterArgs`.
- The Registry row is `sinq` in `docs/protocols/UPSTREAM-SYNC.md`. The prose
  is in `docs/features/engine-opencoti-llamafile.md`, "SINQ GGUFs".
- Live on r27 (2026-12-09, 3090): a Bartowski-SINQ Qwen3.5-9B Q4_K_M loads
  (200 input diagonals) and passes `bench.sh`, 103.8 to 110.0 tok/s.
- Guards: `TestASINQFileIsToldApartByItsDeclaration` and
  `TestASINQModelIsRefusedByNameWhereOpencotiCannotLoadIt`. The launch lines
  need a running engine, so they were checked only by reading the code.

```sh
go test ./llm/ -run SINQ
```
