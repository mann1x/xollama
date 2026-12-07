---
paths:
  - llm/engine_prompt_cache*.go
  - api/xollama_prompt_cache.go
  - server/xollama_prompt_cache_test.go
  - docs/features/engine-opencoti-llamafile.md
---

# The engine's prompt-cache report (`prompt-cache` hook)

- opencoti c14 r27 (patch 0969, mail #2648, feature `prompt_cache_reasons_v1`)
  adds `cache_source` (slot|ram|none), `cache_reason`, `cache_lcp_n`,
  `cache_planned_n` and `cache_reprocessed_n` to the final `timings`.
  xOllama passes them to the client's done chunk as `prompt_cache`
  (`api.PromptCache`, `Metrics.PromptCache`) on `/api/generate` and
  `/api/chat`.
- **In the response metrics, not in `ps`** (owner, 2026-12-07). Do not add it
  to `ps`, `show` or the system snapshot.
- **Off means off.** `promptCache` (`llm/engine_prompt_cache.go`) returns nil
  unless all three hold: opencoti served the request (`usedOpencoti`), the pin
  declares the feature (`promptCacheReported`, a var for the tests), and the
  timings carry a source. Stock llama.cpp's done chunk stays upstream's.
- The OpenAI and Anthropic shims don't carry it. Their usage objects already
  map `prompt_eval_cached_count`.
- Guards: `llm/engine_prompt_cache_test.go` and
  `server/xollama_prompt_cache_test.go`. Each hook line was verified by
  removing it. Registry row `prompt-cache`. Prose:
  `docs/features/engine-opencoti-llamafile.md`, "How the prompt cache was
  used".

```sh
go test ./llm/ ./server/ -run PromptCache
```
