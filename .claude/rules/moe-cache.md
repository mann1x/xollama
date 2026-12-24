---
paths:
  - llm/engine_moe_cache.go
  - llm/engine_graceful_stop.go
  - server/xollama_moe_cache.go
  - types/xollama/moe_cache.go
  - cmd/tweak/moe_cache.go
  - docs/xollama/moe-cache.mdx
---

# The MoE expert cache (`moe-cache`, `engine-graceful-stop` hooks)

- opencoti c14 r19 (`moe_cache_v1`, `moe_cache_auto_v1`, `moe_cache_state_v1`;
  mails #2397, #2399, #2401, #2403). **The engine decides by default**: xOllama
  passes no `-ngl`, opencoti defaults to `--fit on` and `--moe-strategy auto`,
  so every single-GPU MoE model that overflows its card gets the automatic
  cache when the engine measures it to pay, loaded `--no-mmap` (pinned RAM,
  counted against the Windows commit limit). Nothing in xOllama turns it on.
- **Model settings in `fit`** (`types/xollama/moe_cache.go`, owner's request
  via opencoti #2397): `moe_cache` = `auto` | `off` | MiB, `moe_cache_cpu_share`
  0..1, `moe_cache_warm_start`. Also server defaults (`fit` is in
  `DefaultSections`). **No schema floor**: every older build ships an engine
  with no cache, so dropping the fields changes nothing there
  (`TestTheMoECacheRaisesNoSchemaVersion`). Refused: a share or warm start under
  `off`, `auto` with the fit off or another strategy, any of them on a model
  pinned to llamacpp.
- **Launch** (opencoti only): a size is `--moe-cache-mib`, a share
  `--moe-cache-cpu-share` (`appendMoECacheArgs` from `appendEnginePolicyArgs`);
  `off` is `OPENCOTI_MOE_CACHE_AUTO=0`, a stated `auto` is `=1` (the model beats
  an operator's 0), warm start off is `OPENCOTI_MOE_CACHE_PROFILE=0`
  (`withMoECacheEnvs`, one hook line after `WithVulkanCache`). Refused by name on
  a pin without `moe_cache_v1` (`enginePolicyRefusal`).
- **The verdict** is `/props` `opencoti.devices[].moe_cache`, read per `ps`
  (`MoECacheState`, `psMoECache`) into `ProcessModelResponse.MoECache` and
  printed under the `ps` table (`tweak.MoECacheText`; `off` prints nothing).
- **Forget the warm-start profile**: `POST /api/xollama/moe-cache/forget`
  (`MoECacheForgetHandler`), `xollama tweak model <m> --forget-moe-profile`.
  It unloads the model (busy: 409), then deletes
  `<payload root>/.llamafile/moe-cache/<key>.mcp` in every
  `engine.DefaultPayloadRoots`. The key is opencoti's `profile_init`: FNV-1a 64
  over `general.name` ("n/a" if absent), then block_count, expert_count and the
  sum of every tensor's elements as three LE u64 — **with the engine's offset
  basis `1469598103934665603`**, the standard one missing its last digit.
  `hash/fnv` gives another key (`moeKeyOffset`; checked against the file r19
  wrote: Qwen3.6 27B A3B Coder → `f335783fc163c1be`). It also deletes the
  model's **bench records** (c14 r20, mail #2423), `<bench key>-*.mcb` (one per
  engine build and device), and since c14 r22 the drafter's speed records
  `<bench key>-*.dcb`, auto-MTP verdicts `<bench key>-*.amr` and fit-probe
  memos `<bench key>-*.fpm` (`moeRecordExts`; the memo feeds the cache layout,
  so a forget keeping it is not a true first load, opencoti #2472), whose key is another hash (`moeBenchKey`): the same
  FNV-1a over `general.name`, then the tensor count, the tensors' bytes and the
  file size as three LE u64. An engine update purges the whole `.llamafile`
  tree, profiles and records included.
- **c14 r20 decides by a bench, not a model**: the first load of a model per
  engine build and GPU keeps the fit's placement (`bench_pending`), times it,
  reloads with the cache (`bench`), times that, and keeps the faster; later
  loads decide from the record. That first load is 2–3 loads plus 10–20 s of
  decode, inside `WaitUntilRunning`'s stall window (activity resets it).
  `OPENCOTI_MOE_BENCH=0|force` and `_MARGIN` / `_FILE` are the engine's own;
  xOllama sets none of them. Pinned since c14 r21 (2026-11-28, mail #2444):
  the bench also runs the drafter's round on both arms (0879, 0885). The docs
  table is opencoti's r21 run (Windows 3090, our launch line); xOllama's own
  quiet rows (solidPC 3090, `/srv/ml/xo-r21/`) are in STATE_SUMMARY. At a
  9000 MiB target Qwen3.6 27B A3B's NextN drafter is dropped by the fit
  (`fit_shortfall`, as on r20) and the bench measured the cache not to pay.
- **c14 r22 (2026-11-30, mail #2460) has no bench at load**: a first load
  serves the cache layout (verdict `live_pending`) and the served steps write
  the record the next load decides from (+2.4 / +2.9 s over a plain boot). The
  auto cache now runs on a layer split across GPUs, one budget per device;
  the `multi_gpu` verdict is gone (its `ps` text stays for older engines).
  The auto drafter is kept or dropped by measured speed (`fit_slower`,
  `/props` `drafter_bench`, `drafter_bench_v1`; `api.DrafterBench`;
  `decided` is bench, record, prior (a first load keeps it by default and
  measures it) or rule). **Known in r22 (mail #2471, fixed for r23):** the
  first load's cache is reported as verdict `explicit` / `--moe-cache-mib`
  instead of `live_pending`, so `ps` says "on (fixed size)"; not worked
  around here.
- **The profile is only written on a clean exit**, so `stopProcess` asks an
  opencoti engine to `POST /shutdown` first and waits up to 10 s
  (`engine-graceful-stop`, `graceful_shutdown_v1`; planned since 2026-10-04,
  0555). Before it, xOllama's SIGKILL meant no profile was ever written.
- Known at r19 (2026-11-27, mails #2411, #2417): the release bytes segfault in
  the auto-MTP warm-up whenever a NextN head is attached, MoE cache or not
  (dense qwen3.5:2b too, every KV type; r18 passes); and the automatic cache
  said "pays" yet halved decode on Qwen3.6 27B A3B under a 9000 MiB target
  (17 vs 34 tok/s; a fixed 2048 MiB 35.6). Engine fixes, never a workaround
  here. Crash
  cause (opencoti bug-4394, #2421): the warm-up thread built `/props`, whose
  per-device block calls CUDA from a non-main thread (glibc TLS fault, Linux +
  CUDA only). Both are fixed in the engine-only re-cut c14 r20; on Linux
  r20 names a GPU library entered off the main thread (`OPENCOTI_GPU_THREAD_CHECK`,
  0877): send such a line to opencoti.

- **The prompt chunk is the engine's** (`batch-bound` hook, opencoti 57.168,
  `fit_ubatch_batch_bound_v1`, c14 r35, mail #3232): `batchBoundArgs`
  (`llm/engine_batch_bound.go`) turns upstream's `-b N -ub N` into
  `-b max(N, 8192)` with no `-ub` for a MoE load (`expert_count` > 0) on
  opencoti whose `num_batch` was automatic (`LlamaServerConfig.BatchAuto`,
  set by the scheduler from `numBatchAuto`) and that our estimate puts on
  one GPU with part of the model in RAM (`ExpertsInRAM`, `expertsInRAM` in
  `server/xollama_batch_bound.go`: predicted weights and context above the
  GPU's free memory or `fit.vram_target_mib`, whichever is smaller). Where
  the engine does not choose (the model fits, two GPUs) it starts at 512,
  below our 1024 (opencoti #3234), so those keep `-b N -ub N`; an estimate
  wrong the other way only loses prefill speed (`/props` n_ubatch 512). The engine then picks 8192 /
  4096 / 2048 / 1024 from the expert cache's budget, never above `-b`. Kept
  forced: a stated `num_batch`, DCA (its chunk is a multiple of `num_batch`,
  `resolveDCAChunk`), `fit.moe_cache` off or a size, embedding and decision
  models, stock, a pin without the row. The estimate is unchanged: the
  chunk's buffer comes out of the cache inside `--vram-target` / `--fit`.
  Never send a `-b` from a per-token cost (it overbooks). Guards:
  `TestOnlyAnAutomaticMoEBatchIsLeftToTheEngine`,
  `TestTheLaunchKnowsAnAutomaticBatch`,
  `TestOnlyALoadThatSpillsToRAMOnOneGPULetsTheEngineChoose` (all
  mutation-checked).

```sh
go test ./llm/ -run 'MoECache|ShutDown|DoesNotExit|PCIAddress|AutomaticMoEBatch'
go test ./server/ -run 'TheLaunchKnowsAnAutomaticBatch|SpillsToRAM'
go test ./server/ -run 'ProfileKey|BenchKey|ForgettingTheProfile'
go test ./types/xollama/ -run MoECache
go test ./cmd/tweak/ -run MoECache
```
