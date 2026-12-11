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
  docs/xollama/runners.mdx together.
- **The shim carries the dialect, not the callers.** `toOpenAIChat` turns
  llama-server's chat body into OpenAI's for an `openai-chat` runner
  (`n_predict` becomes `max_tokens`, a negative `seed` is dropped). Never
  special-case a runner in `llama_server.go`.
- **Inline reasoning is split in the shim** (`llm/runner_reasoning.go`): for a
  request with `enable_thinking: true` whose reply starts with `content`, the
  text up to `</think>` becomes `reasoning_content` (stream and whole reply),
  as llama-server does for a think block the prompt opened. A reply that
  starts with `reasoning_content` is passed through. RustingStrata 1.8.2's
  Raon path needs it. Guard: `TestTheShimMovesInlineReasoningToTheThinkingChannel`
  (fails without `ModifyResponse`).
- **Publishing a runner release**: `--latest=false` (install.sh reads
  `releases/latest`), `--target` a commit whose `discord-announce.yaml` skips
  non-`v*` tags; the updater reads 100 releases per page, `runners.Feed`
  follows `Link: next` (`maxFeedPages`).
- **Routing**: a model's own engine first; then opencoti for what its pin
  serves; then `runnerClaim` (before `archEngine` in `launchXollama`): the
  first runner in claim order that claims the architecture and has an enabled
  backend among the discovered ones; then stock. A claim is logged at Warn.
  A chat-only runner's chats take the native path (`runnerChatOnly` in
  `chatModeForModel`).
- **No silent fallback**: a runner that is not installed, or whose backends
  do not match the load's GPUs, refuses the load by name
  (`customLaunchPlan`). A manifest claims only what that version serves,
  checked on a real GGUF (RustingStrata 1.8.2 lists MiniCPM5 but refuses
  OpenBMB's file, so its manifest does not claim it).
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
go test ./llm/ -run 'Shim|LaunchPlan|CustomRunner|Reasoning'
go test ./server/ -run 'Runner|Claims|ChatOnly'
go test ./cmd/tweak/ -run 'EngineSetting'
```
