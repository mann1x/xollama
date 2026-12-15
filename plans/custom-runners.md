# Custom runners

Owner request, 2026-12-11: "we need a new feature in xollama: custom runners".

- A command, `xollama runners`, lists the runners on the system, with their
  versions and the backends each supports. It has add, modify and remove
  actions.
- Runner artifacts are stored as assets in xOllama's GitHub.
- An interface lets a Go shim layer drive any runner.
- The first candidate is RustingStrata.

The background: llama.cpp becomes optional and is later dropped (memory
`llamacpp-becomes-optional`). MLX may be dropped upstream too. Custom runners
are how xOllama keeps serving what opencoti does not serve yet.

## Decisions (owner, 2026-12-11)

| Question | Decision |
|---|---|
| How a chat-only runner is driven | **Both.** Chat pass-through now, and a runner moves to prompt level when it declares a raw-prompt route. |
| Which runner serves a model | **Per model, then per architecture.** A model's own `engine: <runner>` always wins. Beyond that, an installed runner may claim architectures the pinned opencoti lacks, ahead of stock llama.cpp, in an order the user sets. |
| Where artifacts live | **One release per runner version** in mann1x/xollama, tagged `runner-<name>-<version>`. Never a `v*` tag. |
| Scope of the first pass | **The plan plus the full working path**: interface, `xollama runners`, and RustingStrata serving a chat end to end. |
| Sources for `add` | A release of ours, **a local archive, or a local directory** (owner, 20:24). |
| Release protocol | Every release cycle starts with a check of each runner's upstream (`docs/protocols/RELEASE.md` step 1, owner, 20:24). |

## What still needs stock llama.cpp, and who else serves it

These are the 38 architectures routed to stock on the c14 r30 pin
(`llm/engine/arch.go`, no feature in `engine.txt`), checked with opencoti in
mail #2796. r30 serves none of them.

| Architecture | opencoti | MLX (upstream v0.40.22) | RustingStrata 1.8.2 |
|---|---|---|---|
| `deepseek41` | c14 r31 (row 57.120) | yes (`DeepseekV41ForCausalLM`) | yes, CUDA |
| `inkling2`, `inkling2_loop` | roadmap 57.53 | yes | yes, CUDA/Vulkan |
| `muse-glimmer` | roadmap 57.70 | yes (`MuseGlimmerForConditionalGeneration`) | no |
| `glm5-next` | roadmap 57.70 | no | yes, CUDA |
| `hy_v4_flash` | roadmap 57.75 | no | yes, CUDA/Vulkan |
| `kolibri1` | roadmap 57.70 | no | yes, CUDA/Vulkan |
| `minicpm5_moe` | roadmap 57.76 | no | after 1.8.2 (1.8.2 refuses OpenBMB's GGUF: pre-tokenizer `minicpm5`) |
| `raon1` | roadmap 57.79 | no | yes, CUDA/Vulkan; measured: Raon-1 mini IQ4_XS 30.0 tok/s on the 3090, which stock b12973 cannot load |
| `hy_v4` | roadmap 57.75 | no | no |
| `clef-omni`, `ergo` | roadmap 57.78, 57.80 | no | no |
| `kimi-k31`, `domynedge`, `zaya1`, `kokoro`, `tiny-voca`, `zonos3`, `moshi` | roadmap 57.53 | no | no |
| `bailingmoe3`, `beam`, `dots3note`, `granite_swa`, `graniteswitch`, `hrm_text`, `k2-horizon`, `kimi-k3`, `maion-coder`, `maple`, `minimax-01`, `minimax-m3`, `muse-spark`, `nanbeige`, `pockettts`, `qwen3tts`, `sensenova_u1`, `spark2_5`, `vllm-decision2` | roadmap 57.70 | no | no |

- MLX runs safetensors imports, never a GGUF. Its runtime exists only for
  CUDA 13 (Linux, Windows) and Metal.
- RustingStrata takes the GGUF itself. Its greedy-only models (DeepSeek, GLM,
  Hy4, Kolibri, Raon) ignore sampling settings.

Devices with no opencoti payload, which also go to stock today:

| Device | Other servers |
|---|---|
| AMD on ROCm | RustingStrata HIP (experimental), MLX no |
| Linux arm64 Vulkan | none known |
| arm64 CUDA below sm_110 (Orin, GH200, GB200) | MLX (CUDA 13 arm64 is upstream's) |
| x86 sm_100/103 (B200, B300) | RustingStrata (NVRTC compiles for the card), MLX |
| CUDA below 5.2 | RustingStrata Vulkan |

## The runner interface

A runner is a program xOllama starts as a subprocess, one per loaded model,
that answers HTTP on a loopback port xOllama picks. Everything xOllama needs to
know about it is in its **manifest**, `runner.json`, at the root of the
runner's directory.

```json
{
  "schema": 1,
  "name": "rustingstrata",
  "version": "1.8.2",
  "protocol": "openai-chat",
  "upstream": "https://github.com/RustingStudio/RustingStrata",
  "license": {"file": "LICENSE.md", "credit": "Uses RustingStrata by Vasyl Trefilov."},
  "files": [
    {"platform": "linux-amd64", "path": "rustingstrata", "sha256": "…"},
    {"platform": "windows-amd64", "path": "rustingstrata.exe", "sha256": "…"}
  ],
  "backends": ["cuda", "vulkan", "hip"],
  "architectures": ["deepseek41", "glm5-next", "hy_v4_flash", "inkling2", "inkling2_loop", "kolibri1", "raon1"],
  "launch": {
    "args": ["serve", "--model", "{model}", "--addr", "127.0.0.1:{port}", "--gpu", "--backend", "{backend}",
             "--device", "{devices}", "--ctx", "{num_ctx}", "--parallel", "{parallel}", "--no-webui"],
    "env": {"XDG_CACHE_HOME": "{state}/cache", "XDG_DATA_HOME": "{state}/data"}
  },
  "routes": {
    "health": "/health", "chat": "/v1/chat/completions", "completion": "",
    "tokenize": "/tokenize", "detokenize": "/detokenize", "props": "/props", "unload": "/api/unload"
  },
  "reset": ["{state}/cache"],
  "version_args": ["--version"]
}
```

- **`protocol`** is one of:
  - **`openai-chat`**: the runner renders its own chat template and returns
    reasoning and tool calls parsed (`reasoning_content`, `tool_calls`). xOllama
    sends a model on such a runner down its native chat path, the one stock
    llama-server and opencoti already use for models without a Go renderer
    (`handleNativeChat`, `llm.LlamaServer.Chat`, POST `routes.chat`). xOllama's
    template, parser, think budget and notices don't apply.
  - **`llama-server`**: the runner speaks llama-server's API, `/completion`
    included. xOllama renders and parses as for its own engines. A runner
    whose `routes.completion` is set is driven at prompt level.
- **Capabilities are routes** (owner, 20:28: "refuse only if the runner
  doesn't support them, otherwise there must be the interface"). Each job
  xOllama has is one optional route with a fixed wire format. A runner that
  declares the route is driven through it, and a runner without the route gets
  a refusal by name for that job:

  | Job | Route | Wire format |
  |---|---|---|
  | chat (`/api/chat`, `/v1/chat/completions`, `/v1/messages`) | `chat` | OpenAI chat completions, SSE, `reasoning_content` and `tool_calls` |
  | raw prompt (`/api/generate`, every rendered chat) | `completion` | llama-server `/completion`: `prompt`, `n_predict`, sampling, `stream`, `stop`; SSE `content`, `stop`, `timings` |
  | embeddings (`/api/embed`, `/v1/embeddings`) | `embedding` | OpenAI embeddings: `input` (string or list), `data[].embedding` |
  | tokenize, detokenize | `tokenize`, `detokenize` | llama-server `/tokenize`, `/detokenize` |
  | context window | `props` | llama-server `/props` (`default_generation_settings.n_ctx`, `total_slots`) |
  | unload | `unload` | POST, any 2xx |

  A model whose Go renderer or parser xOllama owns goes to `completion` when
  the runner has it and to `chat` otherwise. RustingStrata 1.8.2 has `chat`,
  `tokenize`, `detokenize`, `props` and `unload`, so only raw generate and
  embeddings are refused for it.
- **Placeholders** in `launch` are filled by xOllama:
  - `{model}`: the model blob, its first shard for a split model.
  - `{port}`, `{num_ctx}`, `{parallel}`.
  - `{backend}`: one of `backends`, picked from the GPUs the load got.
  - `{devices}`: the backend's device indices, comma-separated.
  - `{state}`: the runner's per-user state directory.
  - `{mmproj}`: the projector blob, when the model has one; an argument that
    names an absent placeholder is dropped with its flag.
- **Health:** the runner is ready when `routes.health` answers 200. It is
  stopped by unloading through `routes.unload` when it has one, then by a
  terminate signal, then by a kill, as the engine is today.
- **Memory:** a custom runner places its own weights (RustingStrata keeps the
  experts that don't fit in VRAM in RAM). The scheduler gives it the GPUs it
  picks for the load and records what the runner used, read from the devices
  after the load.
- **`reset`** lists what `xollama runners modify --reset` deletes: cached
  kernels, calibration and benchmarks. For opencoti, reset is the engine's own
  records clear (`records_clear_v1`) plus the MoE profiles.

The Go side, in `runners/` (additive):

```go
type Manifest struct { /* the JSON above */ }

// Runner is one installed runner version.
type Runner interface {
    Name() string
    Version() string
    Kind() Kind                 // builtin (opencoti, llamacpp, mlx) or custom
    Backends() []Backend        // what it can run on, with installed/available
    Architectures() []string    // GGUF architectures it claims, empty = any
    Protocol() Protocol         // openai-chat or llama-server
}

// Launcher starts a custom runner for one load and returns the shim that
// implements llm.LlamaServer for it.
type Launcher interface {
    Launch(ctx context.Context, spec LaunchSpec) (llm.LlamaServer, error)
}
```

The shim (`llm/runner_custom.go`) implements `llm.LlamaServer`:

- `Load` starts the process and waits for health.
- `Chat` posts the OpenAI chat body xOllama already builds for llama-server
  (`llamaServerChatRequest`) and decodes the same SSE.
- `Tokenize` and `Detokenize` call their routes.
- `Completion` posts to `routes.completion` and `Embedding` to
  `routes.embedding`. When the manifest names no such route, each returns
  `ErrRunnerCannot{runner, job}`. The handlers turn that into a 400 naming the
  runner and the job. `ApplyChatTemplate` refuses the same way, since only
  the runner knows its template.

## Storage

- Installed runners: `<models>/../runners/<name>/<version>/`, the server's own
  directory beside the store, so a service install and the CLI agree on it.
  The `fsowner` wrappers are used throughout.
- The registry, `runners.json` beside them, holds per runner:
  - the active version;
  - the enabled backends;
  - the architecture claim order.
- Built-in runners are not installed this way. `list` describes them from what
  ships:
  - **opencoti:** the pin's engine version and components (CUDA 13, CUDA 12,
    sbsa, Vulkan, Metal, media). The records reset is the engine's.
  - **llama.cpp:** the runtime pin and the `lib/ollama/<backend>` directories.
  - **MLX:** `MLX_ID`, `mlx_cuda_v13` or `mlx_metal_*`.

## The command

`xollama runners` goes through the server: writes are loopback-only, as
settings are.

| Command | What it does |
|---|---|
| `xollama runners` / `list` | Every runner with its version, kind, protocol, backends (installed and available) and claimed architectures. |
| `add <name>[@version]` | Downloads `runner-<name>-<version>` from mann1x/xollama and checks `sha256sum.txt` and the manifest. |
| `add --file <archive>` / `add --dir <path>` | The same checks on a local `.tar.zst`/`.zip` or a directory holding `runner.json`. |
| `modify <name>` | Set the active version, enable or disable backends (opencoti: CUDA 12/Vulkan components; llama.cpp: backend directories), set the claim order, `--reset` (cached benchmarks and records). |
| `remove <name>[@version]` | Refused while a model runs on it. Built-in runners can only be modified. |

## Assets and builds

- Each runner version is a release `runner-<name>-<version>` in mann1x/xollama,
  holding:
  - one archive per platform (`runner-<name>-<version>-<platform>.tar.zst`,
    with `runner.json`, the binaries, `LICENSE.md` and `CREDITS.md`);
  - `sha256sum.txt`.
- Builds are ours, never upstream's binaries when those miss our floor.
  RustingStrata's Linux release needs glibc 2.34, so we build it in almalinux:8
  (glibc 2.28) with upstream's release flags (`RUSTFLAGS=-C
  target-cpu=x86-64-v3`, toolchain 1.95). Recipe: `scripts/runners/rustingstrata/build.sh`.
- Licence: RustingStrata License 1.0 allows redistribution with the licence,
  the copyright notice and credit to Vasyl Trefilov, and no sale of
  RustingStrata itself. Our docs carry "Uses RustingStrata by Vasyl Trefilov."

## Phases

1. **Interface and list.** DONE 2026-12-11.
   - The manifest, the registry and `runners/`.
   - Built-in descriptors.
   - `/api/xollama/runners` (GET) and `xollama runners list`.
2. **add, modify, remove.** DONE 2026-12-11.
   - Add from a release, an archive or a directory, with the same checks for all three.
   - Built-in backends listed. Turning one off is recorded, but routing does
     not act on it for built-ins yet.
   - `--reset`: opencoti's records and MoE profiles, a custom runner's `reset` paths.
   - Checked live on a side server 2026-12-11.
3. **The shim and routing.** DONE 2026-12-11.
   - One hook in `startLlamaServer`.
   - The shim: route mapping, named refusals, OpenAI dialect for `openai-chat`.
   - A model's engine takes a runner name (`IsCustomEngine`, the `tweak` row).
   - Claims ahead of stock (`runnerClaim`).
   - The native chat path for a chat-only runner.
   - In-use counts.
4. **RustingStrata.** Built and checked 2026-12-11; published 2026-12-12 as
   `runner-rustingstrata-1.8.2` (owner's go), assets replaced the same night
   with the `inline_reasoning` manifest, G13 re-run on it.
   - Recipe `scripts/runners/rustingstrata/build.sh` (per platform, built by `.github/workflows/runner-build.yaml`; 2026-12-15: every platform): Linux built in AlmaLinux 8, Windows upstream's binary.
   - G13 on the 3090: see `docs/protocols/VALIDATION.md`.
   - `minicpm5_moe` is claimed from the next upstream release (1.8.2 refuses OpenBMB's file).
5. **Docs and gates.** DONE 2026-12-11.
   - `docs/xollama/runners.mdx`, which documents the interface.
   - Registry row `runners`, CLAUDE.md.
   - G13.
   - The release round in RELEASE.md.

Open:
- Turning a built-in's backend off should reach its routing (opencoti
  `cuda12`/`vulkan`, llama.cpp backend dirs); refused by name until then.
- RustingStrata: report its Raon path upstream (no reasoning split, and
  `think` unset means off there, against its own `--think` default); the
  owner reports it. Drop `raon1` from `inline_reasoning` once fixed.
- A runner's measured memory (it reports none, so `ps` shows the estimate).
- Use `routes.unload` on stop.
- A Windows live check.

## Decision log

- 2026-12-11: plan written. The native chat path (`handleNativeChat` →
  `LlamaServer.Chat`) already carries messages, tools and think to the engine
  and takes back a parsed message, so a chat-only runner needs no new request
  type, only routing onto that path.
- 2026-12-11 (owner): refusals only for a route the runner lacks. Completion
  and embeddings are part of the interface with fixed wire formats, so a
  runner that has them is used for them.
- 2026-12-11: the shim, not per-call code, carries the runner's dialect
  (`toOpenAIChat`: llama-server's `n_predict`/`seed -1` to OpenAI's), found
  live: RustingStrata refuses a negative seed and ignores `n_predict`.
- 2026-12-11: `{nvrtc}` gives NVRTC-compiling runners the NVRTC of xOllama's
  own CUDA 13 payload (solidPC has no unversioned `libnvrtc.so` on the path).
- 2026-12-12: inline reasoning is declared per architecture in the manifest
  (`inline_reasoning`), never inferred: review found that splitting every
  reply that starts with content would move a whole answer into thinking on a
  runner that splits but answers a turn with no reasoning.
- 2026-12-12: runner releases share mann1x/xollama: `--latest=false`
  (install.sh reads `releases/latest`), `discord-announce` announces only
  `v*`, the updater reads 100 releases a page, the feed follows pages.
- 2026-12-12: review fixes: a runner's load is not priced as opencoti's,
  `XOLLAMA_ENGINE=llamacpp` claims nothing, the executable is re-hashed
  before every start, `add --force` waits for loaded models, `--prerelease`
  works, built-in backend switches are refused.
- 2026-12-12 (owner): claims reach only architectures in xOllama's table
  (stock has them, the pin lacks them); one neither engine knows goes to
  opencoti, refused by name, and is pinned to a runner with --engine. Kept.
- 2026-12-12 (owner): `ps` names the engine serving the model. Done as a new
  `engine` field (empty for stock llama.cpp), not by rewriting `runner`,
  upstream's manifest variant that a request may send back.
- 2026-12-12 (owner: "a simple way to update the runners we offer on github,
  an update command"): `xollama runners update [--check]` for users, and
  `scripts/runners/update.sh` (report, --build, --publish) for the round.
- 2026-12-12: the store answers per-request paths from an in-memory
  snapshot; the first version re-read the directory, the registry and every
  manifest several times per request.
