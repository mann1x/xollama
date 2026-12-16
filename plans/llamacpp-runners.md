# llama.cpp runners: any llama.cpp fork, added by the user

Owner request, 2026-12-16 09:30: "I want to add for the runners a generic
"llama.cpp" runner adapter. There are dozens and dozens of custom llama.cpp
forks, mostly almost identical to llama.cpp upstream. We need a way for the
user to add its own llama.cpp fork just answering questions and having xollama
query the llama-server the user points at. So that we don't have to add to the
runners we publish every single one. For this exercise use beellama and
ternarynet forks. Create the system around them, scope the changes that should
be supported to add them manually. For sure it needs to support additional KV
types that could be added and command line/env vars."

Builds on [Custom runners](custom-runners.md): the store, `runner.json`, the
registry, claims and `xollama runners` stay as they are. What is new is a
runner **kind**: a llama.cpp build that xOllama launches exactly as it launches
its own stock `llama-server`, not through a manifest's placeholder line.

## The two forks, read from source (2026-12-16)

| | BeeLlama.cpp v0.5.1 (Anbeeld) | TernaryNet llama.cpp `t-qwen4-v1.1-7e92780` |
|---|---|---|
| Upstream base | b12843 (242 behind our b13085) | b12973 (112 behind) |
| Binaries | prebuilt for every platform and backend | source only |
| `--version` | `version: 0.5.1 (build 14025, commit …)`, build = fork's commit count | upstream's format, build = commit count (b12990), cannot tell it apart |
| KV types added | `q6_0 q6_1 q3_0 q3_1 q2_0 q2_1` (32-blocks, 6.5/7/3.5/4/2.5/3 bits), `kvarn2..kvarn8` (b + 0.375 bits, flash attention forced, head dims 64/128/256/512) | none |
| Flags added | KVarN window and SWA ring, KV tail (`--kv-tail-tokens`, `--kv-tail-type`), reasoning loop guard (**on by default**), speculative DM controller; all with `LLAMA_ARG_*` twins; none removed | none |
| Env added | `GGML_KVARN_*`, `GGML_CUDA_DQ_*`, … | ~30 `GGML_CUDA_NO_*` kernel switches, `GGML_CUDA_TIER`, `GGML_CUDA_MMVF_F16_THIN_COLS`, `LLAMA_FILE_BUFFERS` |
| Weight types | Prism PQ2_0=142, PTQ1_0=143; on disk Q6_0=144 | ids 60, 63-69 (`p5_0 t3_1 p5_1 u9_1 u27_1 t3_2 u81_1 t3_3`); the `inkling` tag reuses 61/62 differently and lacks 66-69: **two builds** |
| GGUF keys | `beellama.qk_sinq.*` | `prism.hadamard.block_sizes` |
| Architectures | none new | none new (`qwen4exp`, upstream's) |
| HTTP | routes unchanged; extra completion fields (`loop_guard`, `cache_*` timings); `/props` names no KV type | unchanged |
| Backends with the new kernels | all of llama.cpp's | CUDA, Metal, CPU (AVX2/AVX-512); **no Vulkan** |

T-Qwen4-35B-A3B (the owner's link, HF discussion #2): two files, shard 1 the
model (10.1 GB, `split.count = 2`, 436 u27_1, 120 t3_2, 96 p5_1, 1 u81_1
tensors), shard 2 the per-layer engram table (21.8 GB, Q8_0). `--ple` is
upstream's alias of `--shard` and is not needed when both shards keep their
names, which xOllama's split launch already does (`llm/model_split.go`). The
table is placed in host memory with `-ot per_layer_token_embd=CPU`; the GPU then
holds ~10.5 GiB. Its CPU kernels were scalar until AVX2/AVX-512 landed
(discussion #2, 2.5 tok/s with `--n-cpu-moe`).

What the two say about forks in general:

1. **`--help` is the only reliable description.** Version strings do not name
   the fork or its base. The flag list, each flag's `env:` name and the
   `-ctk` "allowed values" line are all printed by `--help`.
2. **A fork lags upstream by weeks.** xOllama's stock command line is built for
   b13085; a fork of b12843 may lack flags we pass. The probe has to say which.
3. **Type ids collide between forks**, and between two builds of one fork. No
   global table of extra tensor types can be right.
4. **A fork can change behaviour by default** (BeeLlama's loop guard), so the
   user needs runner-wide default arguments.

## Design

### A. The runner kind `llama.cpp`

`runner.json` gets protocol `llama.cpp`. Such a runner is started **through the
stock launch path** in `startLlamaServer` with its own executable: every flag
xOllama builds for stock (context, slots, KV types, flash attention, layers,
batch, load mode, split, drafter, templates) reaches it, xOllama renders and
parses as for stock, and no shim sits in between. `usedOpencoti` is false.

A `llamacpp` block, written by the probe and the questions:

| Field | From | Use |
|---|---|---|
| `flags` | probe (`--help`) | every flag the build accepts, long and short |
| `env` | probe | its `LLAMA_ARG_*` names |
| `cache_types` | probe, sizes from a known table or asked | the KV types it accepts, each with bits per value and whether it needs flash attention |
| `args`, `env_set` | questions | runner-wide defaults, e.g. `--reasoning-loop-guard off`, `GGML_CUDA_MMVF_F16_THIN_COLS=1` |
| `model_settings` | questions | the fork's flags a model may set, each typed (bool, int range, enum); approved by the operator |
| `tensor_types` | questions (optional) | ids and names its build adds, for display and claims |
| `base` | probe (`/props` `build_info`) or stated | shown in `xollama runners` |

### B. The probe

`runners/llamacpp_probe.go`, run by the server (it is the one that will start
the binary) on a path the user names: `--version`, `--help`, `--list-devices`.
It returns the parsed flags, env names, cache types and devices, and the
difference from what xOllama's stock launch passes:

- a flag xOllama passes and the build lacks is **dropped at launch with a
  Warn naming it**; one the load cannot do without (`--model`, `--port`,
  `-c`, `-np`, the cache type of a stated KV) refuses the load by name;
- a cache type xOllama cannot price is priced as f16 (the high side) unless the
  user gives its bits.

### C. `xollama runners add --llama-cpp <llama-server | build dir>`

Asks, with defaults from the probe: name, version label, which of its extra KV
types to offer, their sizes when unknown, runner-wide arguments and
environment, which of its extra flags models may set, architectures or tensor
types it claims (default none: models name it). `--yes` takes every default.
Installs a copy of the build's executable and shared libraries in the store
with the generated `runner.json`, licence found beside the source or named.

### D. Launch (`runners` hook, `startLlamaServer`)

The fork's executable in place of the stock one; library path the runner's own
directory only, never xOllama's `lib/ollama` GGML libraries; KV types checked
against its `cache_types`, not `stockCacheTypes`; argv and env filtered by its
`flags` and `env`; its `args` then the model's settings appended before the
operator's `XOLLAMA_ENGINE_ARGS`.

### E. Model settings, never free arguments

The engine-args boundary stands (`llm/engine_args.go`: a pulled model never
appends to an engine's command line). A model may set only what the operator
approved in `model_settings`, as named, typed values, checked at create and at
load. One new general setting is needed for T-Qwen4 and is useful for stock
too: **tensor placement** (`placement.cpu_tensors`: name patterns kept in host
memory, `-ot <re>=CPU`), priced as host memory by the estimate.

### F. GGUF tensors of unknown type

`fs/gguf` sizes a tensor of a type it does not know from the file layout (the
next tensor's offset, or the end of the data), instead of 0. `create` no longer
refuses such a file; a load of it on an engine that cannot run it is refused by
name ("tensor types 64, 66, 67, 68 are not known to opencoti or stock
llama.cpp; pin a llama.cpp runner that has them: xollama tweak model --engine
<runner>").

### G. Estimates

`kvElemMilliBits` takes a runner's declared bits for its own types. Tensors the
placement keeps in host memory are not counted as VRAM.

## Phases

| # | Scope | Status |
|---|---|---|
| 1 | GGUF unknown-type sizing (F) | built 2026-12-16 (`gguf-layout-size`) |
| 2 | Manifest kind, probe, launch through the stock path (A, B, D) | built 2026-12-16 |
| 3 | `xollama runners add --llama-cpp` questions and install (C) | built 2026-12-16 |
| 4 | KV types and estimates (G), model settings and tensor placement (E) | built 2026-12-16; the stock prediction still prices the KV as f16 (the high side), only the placement is taken off it |
| 5 | Live: BeeLlama v0.5.1 from source (kvarn3, q6_0 KV, a SINQ GGUF); TernaryNet qwen4 from source (T-Qwen4-35B-A3B, table on CPU), 512 tokens on the 3090 | passed 2026-12-16: Bee kvarn3 63.6 tok/s, q6_0 64.6 (opencoti control 110.6), T-Qwen4 120.9 tok/s at 9.4 GB; the unpinned T-Qwen4 refused by name; 0 ERROR lines. Found and fixed on the way: BeeLlama's repeated `CUDA0 model` line (ps said 584 MB, now 5.9 GB, `sumRepeatedBuffer`), a server-wide KV type a fork lacks now falls back as on stock, a split GGUF needs `FROM` with a shard wildcard |
| 6 | Docs (`docs/xollama/runners.mdx`), rule, Registry rows | done 2026-12-16 |

| 7 | The follow-ups (task xo-57) | done 2026-12-16: a model claimed by its tensor types (`typeClaim`); `tweak model` rows `cpu-tensors` and `runner-settings`; a fork's KV bits in the stock prediction (`ForkKVSavings`: BeeLlama kvarn3 predicted 7.4 GiB, was 10.6, takes 5.5); an indexer's KV cache counted beside the attention cache on opencoti and forks (`indexer-kv` hook: T-Qwen4 `ps` 9.7 GB, was 9.4; opencoti c14 was 160 MiB low on qwen4exp). Live: the unpinned T-Qwen4 served by TernaryNet at 120.7 tok/s, refused by name before the runner is added |

Not done: opencoti's two `CPU_Mapped model` lines of a split model (shard 1, then the table) still overwrite each other in the host total (host memory, not VRAM; upstream's per-key reading).

Out of scope: downloading a fork's binaries for the user (xOllama does not run
third-party builds it has not been pointed at), forks that change llama-server's
HTTP API (they are `llama-server` protocol runners with a manifest), and a
running server the user starts themselves.
