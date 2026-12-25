# CLAUDE.md — xollama

## OpenWolf

This project uses OpenWolf for context management. The always-on rules live in `.claude/rules/openwolf.md`; the hooks handle bookkeeping (anatomy index, memory log, read tracking) automatically.

For the full operating protocol (session handoff, memory discipline, bug logging), load the `openwolf` skill, or read `.wolf/OPENWOLF.md`. Regenerate the session handoff with `/handoff`. What is OpenWolf's and what is ours: `.claude/rules/wolf-project.md`.

Soft fork of ollama. `dev` = upstream release v0.40.24 + fork changes (`main` is v0.40.23 since `v0.40.23-rc.1.xollama`), carrying the full upstream history so every `git merge upstream/main` has a real merge-base.
Shared agent notes: @./AGENTS.md · Upstream contribution rules: @./CONTRIBUTING.md

## Standing rules

1. **Never rename the Go module path.** It stays upstream's, exactly as declared on the first line of `go.mod`.
   Renaming costs a ~33% conflict rate per sync (measured: 155 of the 474 files upstream touched between the
   v0.34.0 and v0.34.2 tags). The binary is xollama; the import path is upstream's.
2. **Off means off.** With `XOLLAMA_ENGINE=llamacpp` and no xollama flags, behaviour must be byte-identical
   to upstream. That is what keeps an A/B against vanilla honest.
3. **Keep the record current.** Every session that changes code, releases, pins or plans adds a dated entry to
   `STATE_SUMMARY.md` and, when a plan's status or phase moves, updates its row in `plans/MASTER_PLAN.md` and the
   plan itself, in the same commit as the change.

## Read before touching the upstream tree

- `STATE_SUMMARY.md` — where the work stands, newest entry first.
- `plans/MASTER_PLAN.md` — the index of every plan in `plans/`, with status and phase.
- `docs/protocols/UPSTREAM-SYNC.md` — every change is either an additive file or
  a marked surgical hook, and hooks go in the Registry in the same commit.
  Before any sync, `git worktree list --porcelain | awk '/^branch /{print $2}'
  | sort | uniq -d` must print nothing: a branch checked out in two worktrees
  shows its own commits as staged reversals in the stale one, and a commit
  there undoes them silently (`think-budget`, 2026-10-03; one branch, one
  worktree in `docs/protocols/FORK-SYNC.md`).
- `docs/protocols/CARRIED-PATCHES.md` — the open upstream PRs this fork carries.
  Each is its own `--no-ff` merge, retired the day upstream takes it.
- `docs/protocols/FORK-SYNC.md` — how patches reach this repo from
  `mann1x/ollama`. Consume by the sha in the fork's `PATCHES.json`, in
  `patches[]` order, each as its own `--no-ff` merge. **Never hand-copy a hunk
  from `think-budget`** — that is how `model/parsers/gemma4.go` ended up three
  different things across two trees. xollama never files upstream PRs, nor asks
  the fork to — that is the repository owner's call; `fork-only` entries stay so.
  The fork **supplies** llama.cpp: `LLAMA_CPP_VERSION`, `llama/server` and
  `llama/compat` (README included) change in the fork first, never here —
  enforced by `.github/workflows/compat-origin.yaml` running
  `scripts/check-compat-origin.sh origin/main..HEAD` (needs `git fetch fork`
  and `git fetch upstream` locally).
- `docs/protocols/RELEASE.md` — how a release is cut: a PR `dev`→`main` titled
  `release: v<upstream>-rc.<k>.xollama` (a candidate, never promoted), then
  `release: v<upstream>-xollama` (the last candidate's tree, short check), and
  `release: v<upstream>-xollama.<n>` for a re-release; the version always
  follows upstream's, plain semver orders the three, and the PR body is the notes; hosted CI
  (`.github/workflows/xollama-release.yaml`) builds and publishes a pre-release
  from pinned artifacts only — the Windows CPU runtime comes from
  `llama/runtime-pin.txt`, built once by `.github/workflows/xollama-runtime.yaml`
  and moved in the same PR that changes `LLAMA_CPP_VERSION`, `llama/server` or
  `llama/compat`; the Go binaries build with the newest patch release on the
  `go` line of `go.mod`, never `GOTOOLCHAIN: auto`; promote after the eleven2go
  install check — promotion (the `released` event, never a pre-release) posts
  the notes to Discord via `.github/workflows/discord-announce.yaml`.
  Never push a `v*` tag, never copy exes onto a host as an "update". A release
  leaves nothing on disk (step 9): artifact-check downloads, host assemble
  trees, older `.bak-<ts>` service backups, gate images and large run-dir files
  go, and `df -h /` plus `df -h /srv/ml` on solidPC end it.
- `docs/protocols/VALIDATION.md` — the gates of a release (G1 to G13): host,
  steps, expected result and the last measured baseline of each; the first
  release passes all, a later one the delta its changes touch, and a gate that
  is run updates its row. Scripts as run: `scripts/gates/`.
- `docs/features/engine-opencoti-llamafile.md` · `docs/features/rebrand.md` · `docs/features/store-ownership.md` ·
  `docs/features/windows-installer.md` · `docs/features/model-config.md` · `docs/features/modelfile-roundtrip.md` ·
  `docs/features/docker-release.md` · `docs/features/device-selection.md` · `docs/features/council.md` · `docs/features/system-settings.md`
- `docs/evaluations/phase0-engine-compat.md` — measured engine-compat baseline.

Remotes: `origin` = mann1x/xollama · `upstream` = ollama/ollama · `fork` = mann1x/ollama (where PRs to upstream are staged).

## Commands

Go-only iteration against an existing native payload:

```sh
go build -o xollama .
go run . serve
go test ./server/... ./model/... ./thinking/... ./llm/...
golangci-lint run
```

Full native build (prereqs and GPU notes in `docs/development.md`):

```sh
cmake -B build .
cmake --build build --parallel 8
cmake -B build . -DOLLAMA_LLAMA_BACKENDS="cuda_v13;vulkan"
cmake -B build . -DOLLAMA_MLX_BACKENDS=cuda_v13
```

End-to-end suites live in `integration/` and are build-tagged, so they are not part of the default sweep:

```sh
go test -tags integration ./integration/...
```

Secret scan — `.githooks/pre-commit` runs it locally, `.github/workflows/gitleaks.yml` in CI:

```sh
gitleaks protect --staged --config .gitleaks.toml
```

## Architecture

**Entry**: `main.go` → `cmd/cmd.go` (Cobra) · **HTTP**: `server/routes.go` (Gin),
scheduling `server/sched.go`, model IO `server/images.go` `server/create.go`
`server/prompt.go`.
**Runners**: GGUF as a `llama-server` subprocess via `llm/server.go` +
`llm/llama_server.go`, built from `llama/server/CMakePresets.json`; MLX via
`mlxrunner/` (`runner.go`, `pipeline.go`, `prefix_cache.go`, `cache/`, `model/`,
`tokenizer/`, `xgrammar/`). A missing stock `llama-server` is fatal only for a load bound for stock
llama.cpp: with `XOLLAMA_ENGINE=opencoti` or a model's `engine=opencoti` pin, `startLlamaServer` defers the miss
to `engine.Launch` (`stockless` hook), so a `go build` tree with the engine staged runs the council gate with no
stock binary — see `.claude/rules/stockless.md`. `llm/engine_args.go` appends the operator's
`XOLLAMA_ENGINE_ARGS` last on the engine command line. On opencoti,
`llm/engine_fit_target.go` drops upstream's vision-projector padding from
`LLAMA_ARG_FIT_TARGET` (`engine-fit` hook) — see `.claude/rules/engine-fit.md`.
A `/health` dial that fails against a live opencoti is tried again with backoff
(`retryHealth` in `llm/engine_health_retry.go`, `engine-health-retry` hook in
`getServerStatusRetry`); stock llama.cpp keeps upstream's single failure.
On Windows every runner joins upstream's kill-on-close job (`AddRunnerToJob`,
`llm/runner_job_windows.go`; the `engine-lifetime` hook was retired at v0.40.6); the media
engine is bound by `bindEngineLifetime` (`llm/engine_lifetime.go`, `engine.BindLifetime`). macOS ships no stock `llama-server`: a load there that does not get opencoti is refused (`engine.StockShipped`, `engine.StocklessRefusal` in `llm/engine/stockless.go`; `stockless` and `macos-stockless` hooks).
`llm/drafter.go` holds
the drafter rules (built-in vs attached head, `--spec-type`) as pure functions
shared by the launch and `show` (`server/drafter_show.go`), so the two cannot drift; `xollama tweak model --drafter` / `--draft-tokens` (`cmd/tweak/drafter.go`, `types/xollama/drafter.go`) attach the DRAFT layer and set its length through `server/xollama_drafter.go`, and a length of 0 starts opencoti with `--spec-type none` (`llm/engine_draft_off.go`; `drafter` hook, `docs/features/gemma4-drafter.md`); the server's default length (`xollama tweak server --draft-tokens`) is not a stated one: it rides in `api.DraftDefault` and only stock llama.cpp (`applyDraftDefault`, `llm/engine_draft_default.go`) and a custom runner taking `{draft_tokens}` with `draft_default` server take it, never opencoti (`draft-default` hook, owner 2026-12-13); a drafter the engine dropped at load (opencoti `drafter_state_v1`) is reported by `ps` and `show` (`llm/engine_drafter_state.go`, `server/drafter_state.go`; `DrafterState` in `api/types.go`), with what decided an auto drafter by speed since c14 r22 (`drafter_bench_v1`, reason `fit_slower`; `api.DrafterBench` in `api/xollama_drafter_bench.go`).
Only an embedding model is held to one sequence: upstream v0.40.15 dropped the
ollama#4165 architecture deny-list (#19545), and xollama's opencoti exemption
from it went with it — see `.claude/rules/dynamic-slots.md`.
`/api/engine` (`server/routes_engine.go` + `llm/engine_introspect.go`, the
`engine-introspect` hook) proxies the engine's own management routes — GET,
POST and DELETE, by name from `engineRoutes`, inference excluded — see
`.claude/rules/engine-introspect.md`.
opencoti's granted window (`X-Context-Window`) reaches the client through the
`llm.ContextWindow` collector (`llm/engine_context_window.go`) and
`server/context_window.go`; stock llama.cpp stays header-free — see
`.claude/rules/context-window.md`.
Generation notices (`notices` hook, opt-in per request): `ChatRequest.Notices` goes to an engine whose pin declares `generation_notice_v2` (`noticesFor` in `llm/engine_notice.go`, `engine.HasGenerationNotice`), and `generation_notice_v3` beside it (`engine.HasGenerationNoticeV3`) streams each planted line as `ChatResponse.Notice` on a chunk of its own before its text (`noticeChunk`, `server/notice.go`) and lists them in `Metrics.Notices`; a model's templates are its `xollama.MediaTypeNotices` layer (else `xollama.DefaultNoticeTemplates`), checked by the engine at create (`applyNoticeTemplates`, `server/xollama_notices.go`) and set by `xollama tweak model` (`cmd/tweak/notices.go`); the planted `[notice]` line stays in the content, and `POST /api/xollama/notice` is `NoticeHandler` (`server/notice.go`) — see `docs/xollama/notices.mdx` and `.claude/rules/notices.md`.
`tool_choice` none (`tool-choice` hook, `tool_choice_none_v1`): `api.ToolChoiceNone` (`api/xollama_tool_choice.go`) keeps the tools in the prompt; `noToolCallTag` (`server/xollama_tool_choice.go`) bans the parser's call tag through `banToolCall` (`llm/engine_tool_choice.go`), and `forbiddenToolCalls` drops a call written anyway — see `docs/xollama/tool-choice.mdx` and `.claude/rules/tool-choice.md`.
Message text that spells a control token (`prompt-segments` hook, upstream #20661): llama-server's mixed prompt list goes only to an engine that takes it (`takesMixedPrompt`, `llm/engine_prompt_segments.go`): stock and a `llama.cpp` runner, opencoti once its pin declares `prompt_mixed_tokens_v1` (pinned since c14 r33), never another custom runner; otherwise the prompt is one string as before; a council pool is tokenized from the same segments as its member's prompt (`poolTokens`; `renderedSegments`, `server/council_segments.go`) — see `.claude/rules/prompt-segments.md`.
Tool-call arguments that are not valid JSON (`tool-args` hook): on opencoti `badToolCallsAsContent` (`llm/engine_tool_args.go`) returns the call's raw text as content instead of upstream's error (an HTTP 500 that lost the generation); valid calls are still made — see `.claude/rules/tool-args.md`.
How the engine used its prompt cache (`prompt-cache` hook, `prompt_cache_reasons_v1`, c14 r27): `promptCache` (`llm/engine_prompt_cache.go`) turns opencoti's final timings into `Metrics.PromptCache` (`api/xollama_prompt_cache.go`: source, reason, matched, planned, reprocessed) on the done chunk of generate and chat; never in `ps`; stock llama.cpp stays upstream's — see `.claude/rules/prompt-cache.md`.
A SINQ GGUF (`beellama.qk_sinq.version`, `sinq` hook): on opencoti `sinqRefusal` (`llm/engine_sinq.go`) refuses it by name without `sinq_gguf_v1` in the pin, on a base other than qwen35, or with split mode row/tensor; stock keeps its own failure.
A looped-core adapter (`loop-adapter` hook): a Modelfile ADAPTER whose GGUF says `adapter.type = looped` is accepted at create (`server/xollama_loop.go`, `cmd/xollama_loop.go`; upstream refuses every other adapter), launched on opencoti as `--loop-adapter` with the model's `loop` block (`types/xollama/loop.go`, schema v12), refused elsewhere and without `loop_adapter_v1`, and its extra passes priced (`llm/engine_loop.go`) — see `.claude/rules/loop-adapter.md` and `docs/xollama/loop-adapter.mdx`.
**Custom runners** (`runners` hook, plan `plans/custom-runners.md`, `docs/xollama/runners.mdx`): a third-party engine installed beside the built-ins, described by its `runner.json` (`runners/manifest.go`: protocol `openai-chat` or `llama-server`, files by platform and sha256, backends, claimed architectures, launch args with placeholders, one route per job). `xollama runners` (`cmd/tweak/runners.go`) lists every runner (`runners.List`, built-ins from the pin and the payload in `runners/builtin.go`) and adds (a `runner-<name>-<version>` release of mann1x/xollama, `--file` archive or `--dir`; `runners/install.go`, `runners/feed.go`), modifies (active version, backends, claims, claim order, `--reset`: opencoti's records and MoE profiles, a runner's `reset` paths) and removes, through `/api/xollama/runners` (`server/xollama_runners.go`, writes loopback only); installed in `~/.ollama/runners` (`XOLLAMA_RUNNERS`). A model whose engine names a runner (`xollama.IsCustomEngine`), or whose architecture the pinned opencoti lacks and a runner claims (`runnerClaim` before `archEngine` in `launchXollama`, `server/xollama_runner_route.go`), starts in `startLlamaServer` through `startCustomRunner` (`llm/runner_custom.go`): the runner on a private port behind a shim that maps llama-server's routes onto the manifest's, speaks OpenAI to an `openai-chat` runner (`toOpenAIChat`), and refuses a job with no route by name; a chat-only runner's chats take the native path (`runnerChatOnly` in `chatModeForModel`). `xollama runners update` moves installed runners to the newest published release; `.github/workflows/runner-build.yaml` builds the ones we offer on every platform (linux-amd64, linux-arm64, windows-amd64, darwin-arm64; `scripts/runners/<name>/build.sh`, one archive per platform by `scripts/runners/package.sh`), and `scripts/runners/update.sh` checks, bumps (`scripts/runners/<name>/version`) and publishes them. `ps` names the serving engine in `engine` (`psEngine`), leaving upstream's `runner` alone. Per-request paths read the store's in-memory snapshot (`Store.Refresh` after a change by hand). RustingStrata is the first (`scripts/runners/rustingstrata/`, built in AlmaLinux 8); Magnitude's standalone engine the second (`scripts/runners/magnitude/`, built in AlmaLinux 9: glibc 2.34 floor, NVRTC 12 bundled, claims nothing). An `openai-chat` runner's ready health is its 200, answered to xOllama as `{"status":"ok"}` (`runnerHealthResponse`, `llm/runner_health.go`). A llama.cpp runner (protocol `llama.cpp`, plan `plans/llamacpp-runners.md`) is a fork's llama-server added with `xollama runners add --llama-cpp <bin>` (probe `runners/llamacpp_probe.go`, install `runners/llamacpp_install.go`, `cmd/tweak/runners_llamacpp.go`, `server/xollama_runners_llamacpp.go`): it takes the stock launch path with its own `exe` (`llamaCppRunnerFor` at the head of `startLlamaServer`, `llm/runner_llamacpp.go`), never the shim nor `engine.Launch`, with the model's `runner_settings` (`types/xollama/runner_settings.go`) before `XOLLAMA_ENGINE_ARGS`; tensor types no engine of ours has are sized by layout (`gguf-layout-size` hook, `fs/gguf/xollama_layout.go`) and refused by name unless the model pins such a runner; gate `scripts/gates/llamacpp-runners.sh` — see `.claude/rules/runners.md`.
**Default thinking level** (`think-default` hook): a model's `think_default` (its config, `xollama tweak model --think-default`, over its `PARAMETER think_default`, over the level its GGUF chat template defaults to, `templateThinkDefault`) replaces the renderer's hard-coded default (upstream: qwen3.8 medium, Qwen's template: xhigh) in `Model.Thinking()` (`withThinkDefault`, `server/xollama_think_default.go`), and a request's `think: true` takes it (`thinkTrueAsDefault`); a level the request names wins; the create refuses a level the renderer lacks. `xollama tweak make-agentic` (`cmd/tweak/agentic.go`) sets `think_default`, `think_budget` and `think_budget_message` as parameters, offering the cap messages in use — see `.claude/rules/think-default.md` and `docs/xollama/think-budget.mdx`.
**Decision scoring** (upstream v0.35.1, MLX scoring since v0.40.0): `/v1/systemone` (`SystemOneHandler` in
`server/routes.go`) compiles typed questions with `decision/` (`systemone.go`,
`clef.go`, `types.go`) and scores them through `llm.Scorer` (`llm/score.go`,
`llm/llama_server_systemone.go`: since v0.40.4 one `POST /v1/systemone` to the engine, llama.cpp's native
decision support); a model whose GGUF carries `decision.type` gets the
`decision` capability (`types/model/capability.go`) —
see `docs/capabilities/decision.mdx`. Every decision model whose config names no engine is served on stock
`llama-server` until the pin declares `systemone_v1` (`decisionEngine`,
`server/decision_engine.go`; `engine.HasSystemOne`). A Clef
model (`decision.type = clef`) is served by stock `llama-server` while the pinned opencoti declares no
`clef_score_v1` (`clefEngine`, `server/decision_engine.go`; `engine.HasClefHead`); `nimble` stays on opencoti.
A GGUF architecture stock llama.cpp has and the pinned opencoti lacks (`lfm3`, llama.cpp b11963) is served by stock
`llama-server` until the pin declares its feature (`archEngine`, `server/arch_engine.go`; table `llm/engine/arch.go`,
`engine.ServesArch`; macOS stays on opencoti); `scripts/check-engine-archs.sh` (run by `compat-origin.yaml`) fails a
`LLAMA_CPP_VERSION` move that adds an architecture with no row — see `.claude/rules/arch-engine.md`.
**Prompting**: `model/renderers/` (per-model `Render`) ↔ `model/parsers/`
(streaming output), plus `template/`, `thinking/`, `harmony/`; a model's named
thinking efforts are `types/model/thinking.go`, a `think_budget` `types/model/think_budget.go`;
a decoded tool and its call's arguments keep the client's key order for a renderer's tojson (`tool-key-order` hook, `api/xollama_tool_order.go`) — see `.claude/rules/model-prompting.md`.
**API shims**: `api/types.go`, `openai/openai.go`, `anthropic/anthropic.go`,
`middleware/` (`middleware/thinking.go` maps OpenAI/Anthropic efforts). **Config**: `envconfig/config.go` holds every `OLLAMA_*` var;
the listen address is `envconfig.DefaultPort` (22434), read from `XOLLAMA_HOST`
only — see `.claude/rules/default-port.md`. Where the CLI *connects* with no host
set is `api/xollama_host.go` (`ResolveHost`), run once from `cmd/xollama_host.go`;
it tells the fork apart via `/api/xollama` (`api/xollama_identity.go`,
`server/identity.go`), then the fork's name in `/api/version`, and refuses a
stock ollama found on the 11434 fallback rather than driving it.
**Local API key** (`api-key` hook, off unless a key is configured):
`XOLLAMA_API_KEY` or the key file (`envconfig/xollama_apikey.go`) is checked by
`apiKeyMiddleware` in `server/xollama_apikey.go`; the loopback-only admin route
`/api/xollama/api-key` is `server/xollama_apikey_admin.go`; the CLI sends it via
`api/xollama_apikey_client.go` and sets it with `xollama tweak server --api-key`
(`cmd/tweak/server.go`); the desktop UI via `app/ui/apikey.go` — see
`.claude/rules/api-key.md` and `docs/xollama/api-key.mdx`.
**Server settings** (`system-settings` hook, plan `plans/system-settings.md`): the
server's `~/.ollama/xollama-settings.json` overrides the environment — `Var`
reads its `envs` first (`envconfig/xollama_settings.go`), engines get it via
`envconfig.Environ()`; written only by `/api/xollama/settings`
(`server/xollama_settings.go`, loopback); CLI `xollama tweak envs` and
`xollama tweak show server|envs|model` (`cmd/tweak/envs.go`, `cmd/tweak/show.go`).
Its `defaults` section is the server's default for every `tweak model` setting
in `xollama.DefaultSections()`, merged under the model's own by
`WithDefaults` (`types/xollama/defaults.go`) in `launchXollama`; set with
`xollama tweak server` (`serverFields`, `cmd/tweak/server.go`).
Its `gpu` section (`types/xollama/gpu.go`) is `xollama tweak server gpu`
(`cmd/tweak/gpu.go`): allowed GPUs, priority (fill order), backend per GPU,
forced link (`OPENCOTI_LINK_GBPS=<pci>=<GB/s>,...`, one entry per forced GPU), split
auto/spread/single and split mode, applied in `server/xollama_gpu.go` via
`server/sched.go` hooks and `llm.DeviceEnvs`. Its menu shows each GPU's link as
the engine measures it: `/api/xollama/link-probe` (`api/xollama_linkprobe.go`,
`LinkProbeHandler` in `server/xollama_linkprobe.go`, loopback only) runs
`engine.LinkProbeCommand` (`llm/engine/linkprobe.go`) once per backend, never
on one with a model generating.
**Discovery** `discover/` · **Transfers** `transfer/` · **GGUF** `fs/gguf/`,
`fs/safetensors/` · **Types** `types/model/`.
**CLI support packages**: Modelfile parsing in `parser/` (`parser.go`,
`expandpath_test.go`), terminal progress bars and spinners in `progress/`
(`bar.go`, `spinner.go`, `progress.go`), human-readable sizes and durations in
`format/` (`bytes.go`, `time.go`), line editing in `readline/`.
**Registry and on-disk store**: `auth/auth.go` signs registry requests with the
local SSH keypair; `manifest/` holds the manifest/blob model (`manifest.go`,
`layer.go`, `paths.go`) that `server/images.go` reads and writes. Unless
`XOLLAMA_ENGINE=llamacpp`, `runnerPreferences` picks a manifest list's GGUF
children before `mlx` on every OS, for a pull and a model on disk
(`opencotiFirst` in `manifest/opencoti_first.go`, `opencoti-first` hook).
**Logging**: `logutil/logutil.go` — the shared `slog` handler and `LevelTrace`.
Every GGUF load is named before the engine starts (`load-log` hook in
`server/sched.go`, `server/load_log.go`): `loading model`, `model file` and
`model placement`, from what the estimator already parsed, on every engine.
**Preload and keep-alive**: `XOLLAMA_PRELOAD_MODELS` loads models at start (`preloadModels`, `server/xollama_preload.go`, `preload` hook in `Serve`); how long any model stays is its own `keep_alive` (`xollama tweak model --keep-alive`, `types/xollama/keep_alive.go`), read in `load()` after the request's (`modelKeepAlive`, `server/xollama_keep_alive.go`, `keep-alive` hook) and carried by the media twin — see `.claude/rules/preload.md` and `docs/xollama/preload.mdx`.
**MoE expert cache** (opencoti c14 r19, pinned at r35): the engine sizes it itself, on one GPU or per device of a layer split (r22), from a record its first load writes while serving (`live_pending`, no bench at load since r22); a model's `fit.moe_cache` / `moe_cache_cpu_share` / `moe_cache_warm_start` (`types/xollama/moe_cache.go`, `xollama tweak model --moe-cache`) reach it as flags and `OPENCOTI_MOE_CACHE_*` (`llm/engine_moe_cache.go`, `moe-cache` hook); `ps` shows the engine's verdict (`moe_cache_state_v1`), and `POST /api/xollama/moe-cache/forget` (`server/xollama_moe_cache.go`, `--forget-moe-profile`) deletes a warm-start profile and the model's engine records (`.mcb`, `.dcb`, `.amr`, `.fpm`); an opencoti runner is stopped with `POST /shutdown` before the kill so the profile is written (`llm/engine_graceful_stop.go`, `engine-graceful-stop` hook); with `fit_ubatch_batch_bound_v1` a MoE load whose `num_batch` was automatic and that our estimate puts on one GPU with part of the model in RAM (`expertsInRAM`, `server/xollama_batch_bound.go`) goes as `-b 8192` without `-ub`, so the engine chooses its prompt chunk inside the cache's budget (`batchBoundArgs`, `llm/engine_batch_bound.go`, `batch-bound` hook; `LlamaServerConfig.BatchAuto` from the scheduler) — see `.claude/rules/moe-cache.md` and `docs/xollama/moe-cache.mdx`.
**Archives** (`archive` hook): `xollama archive export|import model|system` (`cmd/tweak/archive.go`) writes one model (its manifest and every blob, `server/xollama_archive.go`; import sends missing blobs with `/api/blobs`, then names the manifest) or the server's system state (settings file, `OLLAMA_*`/`XOLLAMA_*` environment, secrets sealed with a password when one is given, runners; `server/xollama_archive_system.go`, loopback only) as a plain zip (`internal/xarchive`) — see `.claude/rules/archive.md` and `docs/xollama/archive.mdx`.
**MoE routed experts** (`moe-experts` hook, schema v14): a model's `experts` block (`types/xollama/experts.go`: count, add, norm, decay, threshold, layer range) is checked at create against the GGUF (`checkExperts`, `server/xollama_experts.go`), sent as opencoti's `--moe-experts` family from `appendEnginePolicyArgs`, and refused by name on stock llama.cpp or a pin without `moe_expert_norm_v1` (`expertsRefusal`, `llm/engine_experts.go`); `xollama tweak model --experts …` — see `.claude/rules/moe-experts.md` and `docs/xollama/moe-experts.mdx`.
**Internal-only packages** under `internal/`: `internal/cloud` (cloud host
policy), `internal/modelref` (model reference parsing), `internal/onboarding`
(first-run app state; on Windows it, the app/server logs, `ollama.pid` and the
settings database live under `%LOCALAPPDATA%\xOllama`, on macOS under `~/Library/Application Support/xOllama`, not upstream's `Ollama`,
and the tray's window class is `xOllamaClass` —
`app-state` hook, also in `app/store/store.go`, `app/wintray/menus.go`,
`app/wintray/tray.go`, `app/cmd/app/app_windows.go`, `app/server/server_windows.go` and `app/server/server_unix.go`),
`internal/orderedmap` (insertion-ordered maps behind the
tool schemas), `internal/fsowner` (hands files a root run creates to the owner
of the model store; `create.go` wrappers, `preflight.go` warning — see
`.claude/rules/store-ownership.md`), plus `internal/testutil` and `internal/proxy`.
**Integration tests**: `integration/` — build-tagged end-to-end suites
(`basic_test.go`, `tools_test.go`, `vision_test.go`, `concurrency_test.go`) with
fixtures in `integration/testdata/`; they need a running server and pulled models.
**Launchers**: `cmd/launch/` (`claude.go`, `opencode.go`, `codex_app_profile.go`…)
with the Bubble Tea menu in `cmd/tui/tui.go`.
**Model settings**: `xollama tweak model` lives in `cmd/tweak/` (`tweak.go`,
`fields.go`, `prompt.go`, `reconcile.go`, `devices.go`, `council.go`), registered
from `cmd/cmd.go` under the `model-config` hook. It reads the model's config
layer through `/api/show` (`api.ShowResponse.Xollama`), validates against
`types/xollama/config.go` (schema v12, engine policies in `engine_policy.go`; the `council` block is
`types/xollama/council.go`; the `media` block — image/stt/tts/video/sfx engines, components by digest as
`application/vnd.xollama.media` layers written by `create/xollama_media.go`, template-owned `defaults`
and `fixed` — is `types/xollama/media.go`, its tweak rows and uploads `cmd/tweak/media.go`; it is served by a media-only opencoti
process, `llm/engine_media.go`, scheduled as `media:<digest>` from `server/media.go` (`media` hook; every component goes to the engine as its blob path, each extra voice its own layer passed as `--tts-voice NAME=<blob>`, and an engine lacking a needed `/health` feature is refused at load, `MediaFeatures`); `hf.co` components are resolved by
`internal/mediahub` and fetched by `/api/xollama/media/pull`, `server/media_pull.go`; catalog and discovery are `xollama media`,
`cmd/tweak/mediacmd.go`, with a local mirror (`media fetch`, `create --dir`, `internal/mediahub/mirror.go`); the OpenAI media routes,
per-engine queue and template fill-in are `server/media_routes.go`, an edit without a size keeps its source's (`editSize`, `server/media_edit_size.go`), a speech model's voices `server/media_voices.go`, the operator's default model per kind `server/media_defaults.go` (`XOLLAMA_MEDIA_DEFAULTS`), video jobs (`/v1/videos`, the engine held per job) `server/media_video.go`, sound effects (`/v1/audio/generations`, `media.sfx`, CPU only, `engine.HasSoundEffects`) `server/media_sfx.go`, the Realtime websocket proxy `server/media_realtime.go`, a GGUF LLM's media in the LLM's process on opencoti (`server/media_combined.go`, `llm/engine_media_combined.go`), the load cap per kind, decision models too (`XOLLAMA_MAX_LOADED_*_MODELS`, default 1, apart from `OLLAMA_MAX_LOADED_MODELS`) `server/load_caps.go`, see `docs/xollama/media.mdx` and `.claude/rules/media.md`), and replaces only that layer — see
`docs/xollama/tweak.mdx`. `xollama show` lists the stated settings in an
`xOllama` table via `tweak.SettingRows` (same hook, in `showInfo`); unstated ones
are omitted. A council's settings stay out of the launch: `llamaServerConfigForModel`
in `server/routes.go` passes `LaunchConfig()`. The one thing a council adds to the
launch is its PolyKV pool seats (`CouncilPools`, from `councilPoolSeats`), and
only when `polykv` is not `off`. A council tag and its `FROM` base swap the
runner anyway, as any two tags do: upstream's `ManifestDigest` is in the launch
config. A council turn is served by `internal/council/` (the
errgroup runner: route-only decision, researchers and critics in parallel,
synthesizer; `internal/council/build.go`: the builder, on its own `~builder` session (on `council.builder`'s model and host, else the planner's) and reading only the user's messages,
shapes each role's instructions, think budget and check cycles for the work;
`internal/council/tasks.go`: the planner's task list, carried in every plan's JSON;
`internal/council/stuck.go`: tells the next cycle whether a failed check's output moved;
`internal/council/cut.go`: a writer's cap on a tool turn has room for an edit, and a reply cut before its call is asked again;
`internal/council/quote.go`: a change whose quote the member's last read does not bear out is answered in place with the read's text;
`internal/council/directive.go`: the owner's and a client's instructions by slot, and a harness's directive (`ChatRequest.Council`: mode, stated build, evidence, check tool; `council_directive_v1`);
`internal/council/checkcall.go`: a directive's `check_call` is the turn's check, made for a synthesizer that ends with a change unchecked (`council_check_call_v1`), and a synthesizer's cycle lasts while that check's output moves (`cycleSteps`);
`internal/council/loops.go`: Cerebriline's loop guards, a no-op edit refused in place
and a write repeated with the same result struck until the member's steps end) and `server/council.go` (members as in-process chat turns, each
on its own engine session; on opencoti with PolyKV, `server/council_polykv.go`
builds the turn's pool tree — the planner attached to the conversation's root
pool, kept between turns — and `llm/engine_council.go` is its client;
`llm/engine_council_slots.go` launches a council with the engine's parallel ceiling live
(never below its local width; cloud members are counted apart, `council.cloud_parallel`,
`server/council_cloud.go`)
(its `--kv-unified` is never repeated by `appendSlotArgs` in `llm/engine_launch.go`);
`server/council_layers_kept.go` keeps a turn's stage layers across its tool round trips;
a worker's layer ends at its own instruction (`council.OwnPart`), and `server/council_layer_log.go` logs each layer's text;
a member refused for a full owner is answered at once (`llm.ErrOwnerFull`), and the turn compacts and resumes (`server/council_owner_full.go`);
`server/council_retry.go` asks a failed or stalled member call again (`councilRetries`, backoff), never a 4xx refusal or a full owner;
`server/council_room.go` has the owner give back cells a member booked beside it (the builder, a reviewer) needs; a role with
`council.<role>.host` is sent to that server by `server/council_remote.go`, only
when `XOLLAMA_COUNCIL_HOSTS` allows it; `server/council_compaction.go` folds the
conversation before a turn and after its answer, Cerebriline's agentic compaction
ported, prompts in `server/council_compaction_prompts.go`; `server/council_state.go`
seals the `council_chat_state` resume point a client sends back; `server/council_continue.go`
keeps a turn's deliberation so the next message can `continue` the same council,
`internal/council/continue.go`; `server/council_usage.go` adds up what each role
spent, reported on the done chunk as `ChatResponse.CouncilUsage`, `council_usage_v1`; the done chunk's
`prompt_eval_count` is the whole conversation the client sent, measured (`sentTokens`), else the front's or planner's prompt (`carriesConversation`), never the members' sum), reached from one
`councilServes` line in
`ChatHandler` (`council` hook); a `format` bypasses it, and tools without
`council_chat_state` are a generic harness's, the resume point held server side
(`server/council_held.go`; read-only and check inferred, `internal/council/generic.go`; a new task on a derived session starts clean, `server/council_fresh.go`) (`internal/council/tools.go`: read-only tools for
researchers and critics, writes by the synthesizer; `internal/council/evidence.go`:
the server-answered `council_evidence` tool that reads a large result back by ref;
`internal/council/reads.go`: shared reads, a repeated read-only call answered in place;
`internal/council/broadcast.go`: the opt-in `council_post` notes between same-role members;
`internal/council/review.go`: the synthesizer's `council_review` checks, queued for critics
in the background, a per-conversation desk in `server/council_review.go`; a refutation stands
until a change answers it (`refutedUnchanged`, DONE refused up to `maxStanding`);
`internal/council/report.go`: a member's result as a typed tool call (`council_report`, `council_verdict`, `council_done`, `council_retest`), added by `WithReports`;
`internal/council/replay.go`: a member's last step replays its reasoning, and capped reasoning is condensed to a note by the `Condenser`;
`server/council_tools.go`), and a one-shot
`xollama run <council> "…"` goes through chat (`cmd/council_run.go`) — see
`.claude/rules/model-config.md` and `.claude/rules/council.md`.
**Device selection**: a model's device pin (`types/xollama/devices.go`) is
applied by `selectModelDevices` in `server/device_select.go`, hooked from
`server/sched.go` — a missing pinned device refuses the load, never falls back,
and unpinned models are kept off an integrated Vulkan GPU when a discrete GPU
exists. `/api/xollama/devices` (`api/xollama_devices.go`, `XollamaDevicesHandler`
in `server/identity.go`) feeds the `tweak` device menu (`cmd/tweak/devices.go`)
with the server's view; `/api/xollama/system` (`api/xollama_system.go`, `SystemHandler` in `server/xollama_system.go`, `system-telemetry` hook) reads host, process tree and every GPU in process (`internal/systel/`) into one cached snapshot, never starting a discovery, engine or probe (`discover/known_devices.go`, `server/xollama_system_models.go`, `TryLock`) — see `docs/xollama/system.mdx`; a GPU CUDA/ROCm and Vulkan both reach (same PCI ID) keeps its Vulkan copy apart (`backend-copies` hook, `discover/backend_copies.go`): `GPUDevices` stays one entry per GPU, the device menus and link probe read `GPUDevicesAllBackends`, and `withBackendCopies` (`server/backend_copies.go`) adds the copies only to a load whose pin or `gpu` policy names a backend. Where opencoti serves a backend, discovery takes the
engine's own device list (`discover/opencoti.go`, `llm/engine/enumerate.go`;
CUDA is also asked of the CUDA 12 engine, `discover/opencoti_cuda12.go`),
and refreshes free memory from it before a load (`discover/refresh_opencoti.go`); a listing that fails or a refresh that finds nothing is said at Warn with the engine's last output (`outputTail`), never Debug.
A model whose own `kv.k` / `kv.v` only opencoti runs (`llm.NeedsOpencoti`,
`llm/engine_placement.go`) is placed only on the GPUs opencoti serves:
`opencotiPlacement` in `server/placement_opencoti.go` (`opencoti-placement`
hook in `server/sched.go`) — see `docs/features/device-selection.md` and
`.claude/rules/engine-kv-cache.md`.
**Desktop UI**: `app/ui/app/src/routes/` (React 19 + TanStack Router + Vite),
sibling to the `app` workspace (`vite.config.ts`, `vitest.config.ts`). A council
model gets a badge and a Deliberation toggle (`hooks/useCouncil.ts`,
`components/CouncilBadge.tsx`, `components/DeliberationButton.tsx`);
`councilThink` in `app/ui/council.go` (the `council` hook in `app/ui/ui.go`)
keeps its explicit `think:false`. The app names itself xOllama (`app-brand`
hook): `AppName` in `app/wintray/brand_xollama.go` for the tray, notifications
and window title, and the build-time Vite plugin `xollamaBrand()`
(`app/ui/app/xollama-brand.ts`) for the UI's strings; its icons in `app/assets/`
are made by `scripts/xollama-icon.py` — see `.claude/rules/app-brand.md`.
**Desktop updates**: `app/updater/fork.go` reads this fork's GitHub releases
(`XOLLAMA_UPDATE_FEED`, `XOLLAMA_UPDATE_PRERELEASE`) instead of `ollama.com`,
hooked from `app/updater/updater.go` / `app/updater/updater_windows.go`; on macOS the staged update, the backup and the upgrade marker live in
`~/Library/Caches/xOllama`, never upstream's `Caches/ollama` (`app/updater/fork_stage.go`, which also removes our own leftovers from the old folder); its logs are in `~/Library/Logs/xOllama`, not `~/.ollama/logs`;
`app/updater/fork_payload_windows.go` picks the small `xOllamaUpdate.exe` (no `lib\ollama`) over the full `xOllamaSetup.exe` when the installed `lib\ollama\PAYLOAD_ID` matches the release's `payload-id.txt` (`payloadId` in `scripts/build_windows.ps1`). The installer is `app/xollama.iss` (setup pages
for Ollama-found, port, API key and KV cache in `app/xollama-setup-pages.iss`,
full installer only); both installers download the MLX runtime pinned in `llama/runtime-pin-windows-mlx.txt`, sha256-checked and kept across installs by `MLX_ID` (`app/xollama-mlx.iss`, `windows-mlx` hook; NVIDIA only unless `/MLX=always`); both also offer the PawnIO driver (pinned 2.2.0, sha256) and opencoti's RAM-bandwidth service (`oc-membw-svc.exe` as LocalSystem in `%ProgramFiles%\xOllama\membw`, publishing read-only numbers in `Global\opencoti-membw-v1`, read by `internal/membw` into `/api/xollama/system`'s `host.mem_bw`), offered since the c14 r31 pin, which carries the service as component `membw` (`#define PawnIOOffered 1`; owner 2026-12-19), not optional (owner 2026-12-25: no task to untick, both installers install them and put back a service that is not automatic or not running, `MemBWServiceHealthy`; one elevated `app/xollama-membw.ps1`, the only admin step; a refused prompt installs without them and the next install asks again), never blocking the install; removed on uninstall only if xOllama installed it (`app/xollama-pawnio.iss`, `pawnio` hook); before an install (`PrepareToInstall`) or uninstall
(`[UninstallRun]`) it runs `app/xollama-stop.ps1`, which stops only xOllama's
own processes and engines, never a stock Ollama's `llama-server.exe`; it always
registers `xollama://` and registers `ollama://` only when nobody already owns
it (`OllamaSchemeUnclaimed`). macOS declares both schemes and
`app/cmd/app/app_darwin.m` handles both, because ollama.com picks the sign-in
redirect scheme; `app/cmd/app/app.go` accepts either — see
`docs/features/windows-installer.md`.
**Container image**: `.github/workflows/docker-release.yaml` ASSEMBLES the image
on `ubuntu-latest` from pinned artifacts — nothing native is compiled:
`scripts/docker-assemble.sh` stages the fork's CPU runtime and upstream's GPU
tarballs (`llama/runtime-pin-linux.txt`, sha256 + a README-excluded inputs
digest), the engine (`llm/engine/pin/`, with its CUDA 13, CUDA 12 and Vulkan
libraries and media sidecars beside it) and a Go-only `xollama`, and
`Dockerfile.xollama` sets `XOLLAMA_HOST=0.0.0.0:22434`, installs `mesa-vulkan-drivers` (an AMD or Intel GPU through `--device /dev/dri/renderD12x`) and prebuilds the engine's
dlopen helper from `scripts/cosmo-dlopen-helper.c` (cosmo's own compile command,
both files given an old mtime), since the runtime image has no compiler (upstream's `Dockerfile` now sets it too and `EXPOSE 22434`, `docker-release` hook, but the published
image still comes from `Dockerfile.xollama`). Publishes to Docker Hub and GHCR,
per architecture (`ARCH=amd64|arm64`, `:<version>-<arch>` joined by the `manifest`
job); the arm64 CPU runtime is the fork's too, pinned in `llama/runtime-pin-linux-arm64.txt`
and moved with the amd64 pin; see `docs/features/docker-release.md`. The channel is the GitHub
pre-release flag of the tag's release: a full release moves `:latest`, a
pre-release or any branch run (`gh workflow run docker-release.yaml --ref dev`)
moves `:dev`, never `:latest`.
Upstream's `.github/workflows/latest.yaml` job is guarded to `ollama/ollama`
(`docker-release` hook), since `docker-release.yaml` already pushes `:latest`;
`release.yaml`'s `darwin-build` job is guarded off on the fork and dropped from
the `release` job's `needs`.
Pinned natives: `LLAMA_CPP_VERSION`, `MLX_VERSION`, `MLX_C_VERSION`, orchestrated by `CMakeLists.txt` / `CMakePresets.json`; the opencoti engine artifact is pinned in `llm/engine/pin/`, opencoti's pin format 2: our own `index.txt` (channel, tag, one line per component with its pin's sha256) and the component pins it names, vendored byte-identical (`engine`, `cuda`, `cuda12`, `sbsa`, `vulkan`, `macos`, `media`, `membw`: `abi`, `engine-min`, `sass`, `feature` and `file <platform> <kind> <path> <sha256> <bytes>` rows). Every file is staged beside the engine under its published name: the GPU libraries (CUDA 13 and the legacy CUDA 12 one side by side; a load on cards only CUDA 12 serves starts the engine with `OPENCOTI_CUDA_LEGACY=1`, `engine.LegacyCUDA`; on Linux aarch64 the `sbsa` CUDA library, with its own sass list, `Pin.CUDASASSOn`), the media libraries oc-codec, oc-audiocpp and oc-espeak with their licence texts, and on Apple silicon (`macos-aarch64`) the loader the engine is started through (`ape`) and the Metal library, staged and signed by `scripts/build_darwin.sh` with `app/darwin/engine-loader.entitlements`
(`macos-engine` hook). It is read by both `llm/engine/pin.go` (`LoadPin`) and `cmake/opencoti-fetch.cmake`, which refuse a vendored pin that is not the one the index names and a component whose `abi` or `engine-min` the engine does not meet. Moving that pin
retires only the rows in `llm/engine_defects.go` the new bytes are *measured* to fix — a changelog is not a measurement; the measurement is `scripts/phase2-engine-ab.py`, run as the `ollama` user (`.claude/rules/solidpc-testing.md`).

## Tooling and conventions

- MCP servers available: `pgvector` (persistent memory + KG — store fork
  decisions there), `lsp` (gopls/clangd, wired through `cclsp.json`),
  `code-graph`, `gitnexus`, `context7`, `github-mcp`, `filesystem`, `searxng`.
- Compile-aware LSP engine config: `.claude-hooks/lsp-engine.toml`.
- Commit subjects follow `CONTRIBUTING.md`: `<package>: <short description>`,
  lowercase, a continuation of "This changes Ollama to…".
- Docs are Mintlify `.mdx` under `docs/`, indexed by `docs/docs.json`.
  `docs/README.md` and `docs/docker.mdx` stay upstream's except for one
  xollama block at the top (`docs-entry` hook).

## Before Committing

**IMPORTANT:** Before every git commit, you MUST ensure Caliber syncs agent configs with the latest code changes.

First, check if the pre-commit hook is already installed:
```bash
grep -q "caliber" .git/hooks/pre-commit 2>/dev/null && echo "hook-active" || echo "no-hook"
```

- If **hook-active**: the hook handles sync automatically — just commit normally. Tell the user: "Caliber will sync your agent configs automatically via the pre-commit hook."
- If **no-hook**: run Caliber manually before committing:
  1. Tell the user: "Caliber: Syncing agent configs with your latest changes..."
  2. Run: `caliber refresh && git add CALIBER_LEARNINGS.md CLAUDE.md .claude/ 2>/dev/null`
  3. After it completes, briefly tell the user what Caliber updated. Then proceed with the commit.

**Valid `caliber refresh` options:** `--quiet` (suppress output) and `--dry-run` (preview without writing). Do not pass any other flags — options like `--auto-approve`, `--debug`, or `--force` do not exist and will cause errors.

**`caliber config`** takes no flags — it runs an interactive provider setup. Do not pass `--provider`, `--api-key`, or `--endpoint`.

If `caliber` is not found, tell the user: "This project uses Caliber for agent config sync. Run /setup-caliber to get set up."
## Session Learnings

Read `CALIBER_LEARNINGS.md` for patterns and anti-patterns learned from previous sessions.
These are auto-extracted from real tool usage — treat them as project-specific rules.
## Model Configuration

Recommended default: `claude-sonnet-4-6` with high effort (stronger reasoning; higher cost and latency than smaller models).
Smaller/faster models trade quality for speed and cost — pick what fits the task.
Pin your choice (`/model` in Claude Code, or `CALIBER_MODEL` when using Caliber with an API provider) so upstream default changes do not silently change behavior.

## Context Sync

This project uses [Caliber](https://github.com/caliber-ai-org/ai-setup) to keep AI agent configs in sync across Claude Code, Cursor, Copilot, and Codex.
Configs update automatically before each commit via `caliber refresh`.
If the pre-commit hook is not set up, run `/setup-caliber` to configure everything automatically.
