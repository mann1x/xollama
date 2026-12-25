---
paths:
  - runners/**
  - llm/runner_custom*.go
  - server/xollama_runner*.go
  - cmd/tweak/runners*.go
  - api/xollama_runners.go
  - envconfig/xollama_runners.go
  - scripts/runners/**
  - scripts/gates/runners-*.sh
  - docs/xollama/runners.mdx
  - plans/custom-runners.md
---

# Custom runners (`runners` hook)

- **A runner is described only by its `runner.json`** (`runners/manifest.go`,
  schema 1). `Validate` and `VerifyDir` decide what may be installed: the host
  platform's executable must match its sha256 and the licence must be there.
  Every source (a release, `--file`, `--dir`) goes through `InstallDir`, and
  the copy is verified again after it lands. Archives refuse links, devices,
  `..` and more than 8 GiB.
- **One job, one route, one wire format** (owner, 2026-12-11: "refuse only if
  the runner doesn't support them, otherwise there must be the interface").
  `shimRoutes` in `llm/runner_custom.go` maps llama-server's paths, the ones
  xOllama's client calls, onto the manifest's routes. A missing route gets a
  400 naming the runner and the job, in llama-server's error shape, and the
  runner is never called. Add a job to the table, the manifest's `Routes` and
  docs/xollama/runners.mdx together. The message is `llm.RunnerNoRoute`.
- **A generate the runner cannot serve is refused before scheduling**
  (`runnerGenerateRefusal`, `server/xollama_runner_route.go`, one marked `if`
  in `GenerateHandler` before `scheduleRunnerForModel`): no `completion`
  route and a prompt. Refused only by the shim, a raw generate with other
  options reloaded Magnitude first and the client's 60 s timeout ran out
  before the refusal (G13, 2026-12-25). A prompt-less generate (a load) is
  kept. Embeddings likewise (`runnerEmbedRefusal`, no `embedding` route and
  input; marked `if`s in `EmbedHandler` before `scheduleRunnerForModel` and in
  `EmbeddingsHandler` before `scheduleRunner`, the latter looking the model up
  only with a runner installed). All three share `runnerRouteRefusal`. Guards:
  `TestAGenerateARunnerCannotServeIsRefusedBeforeItLoads`,
  `TestEmbeddingsARunnerCannotServeAreRefusedBeforeTheyLoad` (each fails with
  its `if` disabled).
- **`{mmproj}` is a projector file of its own** (`runnerProjector`,
  `llm/runner_custom.go`): upstream hands a GGUF that carries its own projector
  to the engine as both model and projector; a runner gets it once, as
  `{model}`. Magnitude refuses the same file twice ("target and projector must
  be distinct package components", qwen3.5:2b on the Mac mini, 2026-12-20).
  Guard: `TestARunnerGetsAModelsOwnProjectorOnlyAsTheModel` (fails without it).
- **The shim carries the dialect, not the callers.** `toOpenAIChat` turns
  llama-server's chat body into OpenAI's for an `openai-chat` runner
  (`n_predict` becomes `max_tokens`, a negative `seed` is dropped). Never
  special-case a runner in `llama_server.go`.
- **Health is the status code** (`runnerHealthResponse`,
  `llm/runner_health.go`): for an `openai-chat` runner the shim answers a 200
  from its health route as llama-server's `{"status":"ok"}`, whatever the
  body; xOllama's client took any other 200 body for an error and timed the
  load out (Magnitude's `{"ready":true}`, 2026-12-14). A `llama-server`
  runner's body is passed as it is. Guard:
  `TestTheShimReadsARunnersHealthByItsStatus` (fails without the rewrite).
- **Inline reasoning is the manifest's to declare** (`inline_reasoning`,
  `Manifest.ReasonsInline`, `llm/runner_reasoning.go`): for an architecture it
  lists and a request with `enable_thinking: true`, the shim splits content at
  `</think>` into `reasoning_content` (stream and whole reply), as llama-server
  does for a think block the prompt opened. Never guess it for other models:
  a runner that splits may answer a turn with no reasoning, and the answer
  would vanish into the thinking channel (review, 2026-12-12). RustingStrata
  1.8.2 lists `raon1`. Guard: `TestTheShimMovesInlineReasoningToTheThinkingChannel`
  (fails without `ModifyResponse`).
- **llama.cpp runners** (protocol `llama.cpp`, plan `plans/llamacpp-runners.md`):
  a fork's llama-server, added with `xollama runners add --llama-cpp <bin>`
  (server-side probe `runners/llamacpp_probe.go`: `--version`, `--help`,
  `--list-devices`; `ProbeReport`; install `InstallLlamaCpp`, one copy per
  library under its ELF SONAME, since the store holds no links). It takes
  **the stock launch path** with its own `exe` (`llamaCppRunnerFor` at the head
  of `startLlamaServer`), never the shim, never `engine.Launch`; its
  `cache_types` replace `stockCacheTypes` (`kvRefusal`, KVarN needs flash
  attention); a flag it lacks is dropped at Warn only when `missing` records it
  (stock has it), else the load is refused by name (`filterArgs`); its
  `args`/`env_set` and the model's `runner_settings` (bool, int range or enum,
  never a path) go before `XOLLAMA_ENGINE_ARGS`; no `lib/ollama` on its library
  path. Operator args are refused on the same flags `XOLLAMA_ENGINE_ARGS` is
  (`guardedFlags`, `runners/llamacpp.go`, mirrors `llm/engine_args.go`: keep
  the two lists together). Tensor types no engine of ours has: `fs/gguf` sizes
  them by layout (`gguf-layout-size`), a llama.cpp runner listing every one of
  them claims the model (`typeClaim`, `server/xollama_runner_type_claim.go`,
  after the architecture check in `runnerClaim`: the GGUF is read once per
  blob and only while some runner lists types, `ListsTensorTypes`; never a
  runner listing some), else the load is refused by name
  (`unknownTypesRefusal`). `placement.cpu_tensors`
  is `-ot <re>=CPU` on any non-opencoti load and comes off the stock eviction
  prediction (`PlacementHostBytes`), and so does what a fork's own KV bits save
  on its f16 (`ForkKVSavings`, `llm/runner_llamacpp_estimate.go`). Tweak rows
  `cpu-tensors` and `runner-settings` (`cmd/tweak/fields.go`, model only). A
  repeated buffer line within a run is added on a fork (`sumRepeatedBuffer`). Guards: `runners/llamacpp*_test.go`,
  `llm/runner_llamacpp_test.go`, `fs/gguf/xollama_layout_test.go`. Live:
  `scripts/gates/llamacpp-runners.sh`.
- **Draft length** (`draft_default`, `runners/draft.go`, `draft-default`
  hook): a launch with `{draft_tokens}` (`Manifest.TakesDraftTokens`) gets a
  stated length always (model, PARAMETER or request; 0 is off); with none,
  `server` (the default) gives the server's `xollama tweak server
  --draft-tokens`, `auto` drops the argument and leaves it to the runner
  (`runnerDraftTokens`, `llm/runner_custom_draft.go`). The operator's
  override beats the manifest's (`Registry.DraftDefaultOf`). The carrier is
  `api.DraftDefault` (`api/xollama_draft_default.go`), never serialized; on
  stock llama.cpp `applyDraftDefault` (`llm/engine_draft_default.go`) applies
  the server default, and opencoti is never forced one (owner, 2026-12-13).
- **`{nvrtc}` brings its directory** (`withNVRTCDir`, `runnerEnv` in
  `llm/runner_custom_nvrtc.go`): the payload's `cuda_v13` goes first on the
  runner's `LD_LIBRARY_PATH` (Linux) or `PATH` (Windows, any case of the
  name), only when the manifest takes `{nvrtc}` (`Manifest.TakesNVRTC`) and
  an NVRTC was found. `payloadNVRTC` never hands over NVIDIA's `.alt`
  variant: the Windows payload ships `nvrtc64_130_0.alt.dll` (sorted first)
  without the `nvrtc-builtins.alt64_130.dll` it opens, and every RustingStrata
  CUDA load on Windows failed (eleven2go, 2026-12-15; guards
  `TestThePayloadsNVRTCIsNotTheAltVariant`,
  `TestARunnerOnWindowsFindsTheBuiltinsThroughPath`). libnvrtc opens
  `libnvrtc-builtins.so.13.0` by name with no RUNPATH; without it every CUDA
  load failed on a host without CUDA 13.0's toolkit (bug-411, hidden on
  solidPC by a build tree with no payload NVRTC). Guard:
  `TestTheRunnersLaunchEnvironmentCarriesTheNVRTCDirectory`.
- **Every platform** (owner, 2026-12-15): a runner ships for linux-amd64,
  linux-arm64, windows-amd64 and darwin-arm64 unless the engine cannot run
  there, measured (it does not build or does not load), named with the
  reason in `scripts/runners/<name>/unsupported`. Upstream shipping no
  binary for a platform is not a reason: build it from the tag.
  `.github/workflows/runner-build.yaml` builds each platform on its own
  hosted machine when `scripts/runners/<name>/` changes on dev;
  `scripts/runners/package.sh` makes one archive per platform, each with a
  manifest naming only that platform's build (`.2` and older checked every
  row whose file exists, and linux-amd64, linux-arm64 and darwin-arm64 share
  `bin/<exe>`; `VerifyDir` now checks only the host's rows, guard
  `TestAnotherPlatformsRowAtTheSamePathIsNotChecked`), and refuses a platform with no build unless
  `unsupported` names it (a `- <platform>: <reason>` line). The `package`
  job runs after a failed build too (`!cancelled()`), so one runner's
  broken platform never holds back another. G13 runs on each platform
  before publishing.
- **Publishing a runner release**: `--latest=false` (install.sh reads
  `releases/latest`), `--target` a commit whose `discord-announce.yaml` skips
  non-`v*` tags; the updater reads 100 releases per page, `runners.Feed`
  follows `Link: next` (`maxFeedPages`).
- **Routing**: a model's own engine first; then opencoti for what its pin
  serves; then `runnerClaim` (before `archEngine` in `launchXollama`): the
  first runner in claim order that claims the architecture and has an enabled
  backend among the discovered ones; then stock. A claim is logged at Warn.
  A runner with only one of chat and raw prompt decides the chat path
  (`runnerChatMode` in `chatModeForModel`).
- **A runner's load is never opencoti's**: `wouldUseOpencoti` is false for a
  runner pin, so the estimate, eviction and slot rules are upstream's
  (`TestACustomRunnerIsNotPricedAsOpencoti`). `XOLLAMA_ENGINE=llamacpp`
  claims nothing (`TestNoClaimUnderTheStockEngineSelector`); `Store.Empty`
  makes every per-request check one directory read with no runner installed.
- **A runner given no GPU holds nothing in VRAM** (`runnerOnCPU`,
  `llm/runner_custom_memory.go`, one marked `if` in `MemorySize`'s file-size
  fallback): a runner prints none of llama-server's buffer lines, and
  upstream counted the file as VRAM, so `ps` said "100% GPU" on a host with
  no GPU (Magnitude on dietpi5, 2026-12-15). Stock llama.cpp and opencoti
  keep upstream's figures. Guard:
  `TestACustomRunnerOnTheCPUHoldsNothingInVRAM`.
- **The executable is checked before every start** (`VerifiedExecutable`,
  sha256 cached by size and mtime). `add --force` never replaces a version
  serving loaded models (`InstallOptions.Busy`, 409, `ErrBusy`); a release is
  checked to hold its name and version before anything is replaced.
- **Built-in backends are not switched here** until routing reads the
  switch: `modify opencoti --disable cuda` is refused, pointing at `xollama
  tweak server gpu`.
- **Per-request paths read memory**: `Store` keeps a snapshot (registry plus
  every manifest), rebuilt after its own writes; `Refresh` (the GET list does
  it) re-reads a change made by hand. `runnerClaim` asks the in-memory
  architecture table before the store. Never add a disk read to
  `runnerClaim`, `runnerChatMode` or `CustomRunnerManifest`: they run several
  times per request (`llamaServerConfigForModel`, `needsReload`,
  `chatModeForModel`). Guard: `TestTheStoreAnswersFromMemoryUntilItWrites`.
- **`ps` names the engine** (`Engine` on `ProcessModelResponse`, `psEngine`),
  never by rewriting `runner`, which is upstream's manifest variant a
  request may send back. Empty for stock llama.cpp.
- **Updates**: `xollama runners update [--check] [--prerelease] [name]`
  (`Store.Updates`, `updateRunners`) installs the newest published version
  beside the old one and moves an `--active` choice to it
  (`TestUpdateMovesARunnerToItsNewestRelease`). Publishing a new version:
  `scripts/runners/update.sh` (report, `--bump`, `--fetch DIR`, `--publish DIR`;
  each runner's `scripts/runners/<name>/upstream` names its repository and
  `version` the version built).
- **No silent fallback**: a runner that is not installed, or whose backends
  do not match the load's GPUs, refuses the load by name
  (`customLaunchPlan`). A manifest claims only what that version serves,
  checked on a real GGUF (1.8.2 listed MiniCPM5 but refused OpenBMB's file;
  1.8.4 serves it, 157 vs stock's 151 tok/s, so 1.8.4 claims `minicpm5_moe`).
  A runner version is published on its own (`runner-<name>-<version>`), never
  tied to or listed in an xOllama release (owner, 2026-12-14).
- **One store per directory** (`llm.CustomRunnerStore`, `runnerStoreFor`), so
  registry writes are serialized. Tests swap `llm.CustomRunnerStore`.
- Writes to `/api/xollama/runners` are loopback only and refuse proxied
  requests. Built-ins can be modified, never added or removed. Remove and
  reset are refused while the runner serves a loaded model (`runnerInUse`,
  through `EngineIntrospector.EngineName`, which names a custom runner).
- `xollama tweak model --engine=<runner>`: the clearing words (`unset`,
  `none`, ...) are tried before a runner name, since they match its pattern.
- Release round: every release cycle starts by checking each published
  runner against its upstream (`docs/protocols/RELEASE.md`). Build recipe:
  `scripts/runners/<name>/`. Live gate: G13
  (`scripts/gates/runners-wrap.sh`).
- Registry row `runners` in `docs/protocols/UPSTREAM-SYNC.md`. Plan:
  `plans/custom-runners.md`.

```sh
go test ./runners/
go test ./llm/ -run 'Shim|LaunchPlan|CustomRunner|Reasoning|DraftDefault'
go test ./server/ -run 'Runner|Claims|ChatOnly|DraftDefault'
go test ./cmd/tweak/ -run 'EngineSetting'
```
