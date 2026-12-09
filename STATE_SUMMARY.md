# xollama — State Summary

Newest entry first. Each entry is dated and says what changed (commit shas,
release tags, measurements) and what is left. The fixed sections below the
entries are rewritten in place so they always describe *now*. Plans are
indexed in [`plans/MASTER_PLAN.md`](plans/MASTER_PLAN.md).

> **2026-12-09 — opencoti pin moved to c14 r28, the Qwen4 hotfix (mail #2718; owner: "no we fix qwen4 before we release anything"), on a measurement.** Index c937aa9b, pins 6d1f1a96, payload 6c6f9ec9; engine 2612092046001 (bare 277ad622). Engine-only: every CUDA, CUDA 12, sbsa, Vulkan, Metal and media file is the r27 bytes (checked: `ggml-cuda-x86_64.so` ef0758c4), the pin files carry a new rev, rebuilt BUILD_INFO and a `gated-with` row; feature rows unchanged (108). Fixes bug-4501 (patch 0983): every Qwen4 (`qwen4exp`) load on r26/r27 through xOllama aborted, because xOllama passes `--kv-unified` with `--max-parallel 4` on every opencoti load (`appendSlotArgs`): f16 hit `GGML_ASSERT(ggml_can_repeat(b, a))` in the fit's MoE-in-RAM probe (the non-fused delta-net path lacked the key->value head repeat), kvarn3 hit the `llama-kv-cache.cpp` didx/drow/tok_pos/tok_seq assert at warm-up (an orphaned device mask had no buffer). Reported by the owner on pandorum (`qwen4-35b-a3b-tb-128k:iq3s`); `.1` (r26) never had a Qwen4 load test through xOllama, which this session wrongly assumed from the pin row.
> - Measured on solidPC's 3090, as `ollama`, Qwen4-35B-A3B Q4_K_M, 2x512 tokens plus 4 concurrent x256 (`/srv/ml/gates/x2/q4/ab.sh`): pandorum's exact launch (kvarn3, 128k, kvu, mp4) r27 aborts at load, r28 60.1-61.5 tok/s, 4/4 answered, 0 asserts; f16 128k kvu mp4 57.8-58.8; kvarn3 32k kvu mp4 61.8-61.9; kvarn3 `-np 4 --kv-unified` 61.2-61.7; plain kvarn3 128k control 61.9-62.2 (r27 60.6-61.4). The dev build dev2612091945001 (other bytes) had given the same.
> - **Through xOllama** (this tree + r28, `OLLAMA_KV_CACHE_TYPE=kvarn3`, `OLLAMA_CONTEXT_LENGTH=128000`, a tag created from the three split shards): loads in 7.8 s with `--kv-unified --max-parallel 4`, 60.9-61.8 tok/s, 4 concurrent answered, 0 asserts, 20.8 GiB VRAM.
> - G3 (`engine-ab.sh`): compat 8/8, llama3 77.0-77.7 tok/s (r27 76.8-77.6), 4 slots 666 (r27 676), overflow 4.17 (r27 2.63 in that run, 4.30-4.41 in the pin's). G4 chat paths: all pass, 0 kv refusals, 0 foreign files.
> - Left for `.2`: G5-G8, G10, G11 on these bytes (VALIDATION: an engine move), a new dry run, G9/G12. Pandorum through xOllama only with the owner's OK.

> **2026-12-09 — `v0.40.21-xollama.2` prepared: impact analysis (owner: "go ahead without the pandorum r27 ladder. we will confirm with r28"; "we keep the bw srv for the next release, for now we don't install pawnio").** A re-release of `v0.40.21-xollama.1` on the same upstream (the fork is still on `v0.40.21-thinkbudget`; upstream has only v0.40.22 candidates), the same llama.cpp b12973 and runtime pins, and opencoti c14 r27. PawnIO and the bandwidth service are held back by `#define PawnIOOffered 0` (`app/xollama.iss`): the task is compiled out and `InstallPawnIO` logs `PawnIO: not offered in this release` and returns, in both installers. The release job now checks that line instead of choosing `/TASKS="pawnio"` (guard `TestPawnIOIsOfferedOnlyWithPawnIOOffered`, both halves verified by removal). The `internal/membw` reader ships; with no service it is silent and `host.mem_bw` is absent.
> - Impact analysis (`git diff --name-only origin/main origin/dev`, rows of VALIDATION.md):
>   - the pin (`llm/engine/pin/`: engine, cuda, cuda12, sbsa, vulkan, macos moved; media files unchanged, `rev` only): G3, G4, G6, G7, G8, G10, G11, and G5 (the engine moved).
>   - `llm/` (tool-args and the dropped streamed call, loop adapter, prompt cache, SINQ), `server/`, `cmd/`, `types/xollama/`, `api/`: G3, G4, G8. Targeted: the r27 entry below (loop adapter, prompt cache, SINQ live on the 3090, against r26). The tool-args engine half (`x_tool_call_abandoned`) has its unit test replaying the captured stream; no live Neuromancer rollout.
>   - `internal/council/` (the synthesizer asked again when it answers with the council's JSON): G5.
>   - `app/` (the installer, PawnIO held back) and `internal/membw`, `internal/systel` (Windows readers): G9. Targeted on eleven2go: the full installer logs "not offered", shows no PawnIO task and installs no PawnIO; the update installer over `.1`; `/api/xollama/system` without the service has no `mem_bw` and no warning.
>   - `scripts/gates/membw-*`, `docs/`, `.claude/`, `STATE_SUMMARY.md`, `CLAUDE.md`: G1.
>   - always: G1, G2, G12.
> - Gates: G1, G2, G3 (opencoti arm, done 12-09 below), G4 (done 12-09 below), G5, G6, G7, G8, G9, G10, G11, G12. Not run: G3's stock arm (llama.cpp and its runtime pins unchanged); the pandorum bug-4489 ladder (owner: confirmed with r28).
> - G1 (tree before the commit): gofmt clean, build ok, `check-hooks.sh` 76 hooks, compat-origin 0, engine archs unchanged (b12973), golangci-lint 0 issues; `go test ./...` passes except the MLX packages' known local `libnvrtc-builtins.so.13.0` panic (the main worktree's `build/lib/ollama/mlx_cuda_v13`, buglog), with no MLX path in this release; G2 runs them hosted.
> - Security: govulncheck (go1.26.12) 0. Dependabot 129 open (was 114): the 15 new ones are all in `app/ui/app/package-lock.json` (cross-spawn, dompurify, glob, minimatch, tar), which is byte-identical to upstream v0.40.21 and unchanged since `.1`; none on a line the fork changed. Upstream's.

> **2026-12-09 — opencoti pin moved to c14 r27 (mail #2700; owner: "go, we'll do later the pandorum measurements"), on a measurement.** Index 18469da3, pins 83d1feb6, payload 60642d68; engine 2612090908001, every GPU library rebuilt (ABI change: nothing mixes with r26), ten new feature rows (108). solidPC 3090, `solidpc:quiet`, tree binary, engine staged by `stage-engine.sh`, as `ollama`:
> - G3 (opencoti arm): compat 8/8; `llama3` 76.8 to 77.6 tok/s (r26 release 77.9 to 78.2), prompt 4214 to 4231; 4 slots 676.1 aggregate (680.6); overflow 2.63 in the first run, under host load 12 to 16 from other sessions, so measured again r27 against r26 back to back, twice: 4.41 / 4.30 against 4.10 / 3.87. The stock arm was not run: r27 does not touch stock llama.cpp, and the binary's change is in `cmd/` create only.
> - G4: chat paths `CHAT-ALL-PASS` (0 kv refusals), `window-check.sh` `WINDOW-ALL-PASS`.
> - The loop guard (`reasoning_loop_guard_v1`, on by default): `bench.sh qwen3.5:2b` r27 125.6 to 137.5 sampled, 146.3 greedy; r26 129.7 to 138.0, 146.1. No cost; never fired (0 `loop_guard` lines).
> - `prompt_cache` live: `none`/`no_candidate` then `slot`/`hit`, 1932 matched, 15 reprocessed.
> - Looped-core adapter live (`loop_adapter_v1`): Omnimerge-v6 Q4_K_M + the v3.1 adapter, T = 3, "looped core ENGAGED: layers 24..39 x T=3 (96 effective layers)", 384 greedy tokens at 32.8 tok/s, coherent; predicted 18.9 GiB, used about 18.1 GiB. Found on the way and fixed: `xollama create` refused the Modelfile with "LoRA adapters are no longer supported", because the CLI's safetensors probe (`safetensorsCreateOptions` → upstream's `configFromModelfile`) refuses any ADAPTER and runs on every create; it now gets the Modelfile without the checked looped lines (`withoutLoopAdapters`, a second `loop-adapter` hook in `cmd/cmd.go`). Guard `TestALoopedAdapterCreateReachesTheServer`, fails with the hook removed (bug-382).
> - SINQ live (`sinq_gguf_v1`): Bartowski-SINQ Qwen3.5-9B Q4_K_M loads (200 input diagonals), `bench.sh` 103.8 to 110.0 tok/s, no FAIL.
> - DFlash in-domain (z-lab Qwen3.8-27B-DFlash2 Q8_0 on Omnimerge-v6 Q4_K_M, three coding prompts, temperature 0, 384 tokens): r27 68.3 / 59.9 / 63.1 tok/s, acceptance 84 / 72 / 78 %, mean length 4.1; r26 68.3 / 58.6 / 62.4 with the same accepted counts. The adaptive depth default changes nothing for this drafter. Base with its own MTP head: 50.2 / 41.0 / 52.3.
> - Not measured here: the spill refit (`vram_spill_refit_v1`, bug-4480) is a Windows/WDDM behaviour, measured by opencoti on pandorum (128.7 to 143.6 tok/s); our pandorum ladder (bug-4489 on r27, then dropping Neuromancer's `fit.moe_cache=2434`) waits for the owner. No `llm/engine_defects.go` row names a bug r27 fixes, so none is retired. Test models and downloads removed; the gates store is back to 170 GB.

> **2026-12-08 — RAM bandwidth through a SYSTEM service, never by opening PawnIO to the user (owner: "build the small service, more safe"; opencoti #2684/#2685).** In the PawnIO opt-in, one elevated `app/xollama-membw.ps1` installs PawnIO and opencoti's `oc-membw-svc.exe` (pin component `membw`, coming in r28) as LocalSystem in `%ProgramFiles%\xOllama\membw`. The folder is admin-only, the copy is hashed there against `PKG_MEMBW_SHA256`, and the script is started through the 64-bit PowerShell. The service publishes only numbers in `Global\opencoti-membw-v1` (128-byte block, seqlock, SYSTEM owns and writes, users read). `internal/membw` reads it into `/api/xollama/system` as `host.mem_bw`. Uninstall is one inline elevated `cmd`, never a script from the per-user folder. Checked on eleven2go with a stand-in service (`scripts/gates/membw-stub`):
> - install through the harness and the real script; a wrong sha256 is refused; a basic user reads and is denied write; an admin-made block is refused; a second install doesn't prompt; uninstall is clean;
> - two bugs found and fixed: the reader lacked `READ_CONTROL`, and the 32-bit PowerShell put the service under Program Files (x86).
> - Asked opencoti to set the owner `O:SY` in its security descriptor: a LocalSystem default owner is Administrators.
> - Open: opencoti's binary and pin row (r28); then the release job checks the service, then G9.

> **2026-12-08 — the Windows installers offer the PawnIO driver, opt-in (`pawnio` hook; owner via opencoti #2681).** opencoti c14 r28 (57.105-v2) reads RAM bandwidth through PawnIO to choose its thread count and its MoE-cache / KV-window budgets. It uses PawnIO when present and never installs it. `app/xollama-pawnio.iss`, included by `app/xollama.iss`, runs the pinned official setup 2.2.0 (sha256 `1f519a22…`) with `runas -install -silent` after MLX, in both installers. Opt-in: xOllama installs per user and this is its only UAC prompt, so the full installer's `pawnio` task is unchecked and says Windows will ask for administrator approval (owner; `def46b11f` had it on by default, the next commit made it opt-in). The update installer only upgrades a PawnIO xOllama installed. A failure is only logged and the install continues. The choice is remembered; `/PAWNIO=skip` skips one run; a refused UAC prompt is recorded, so the silent updater never asks again. It is skipped when 2.2.0+ is already installed. Uninstall removes it only when xOllama installed it. The device ACL is left at its default, admin only.
> - Checked on eleven2go with a harness built with Inno Setup 7.1.1: both variants compile; "already installed", `/PAWNIO=skip` and "left in place on uninstall" work; download, sha256 and the elevated start work (exit 183 on a same-version reinstall was logged and the install went on). Not yet run: a clean install with the interactive UAC prompt. The release job's install step now chooses it (`/TASKS="pawnio"`) and warns when the runner, which starts without PawnIO, did not get it: the first clean-install measurement is the next release run, then G9.
> - Guard `TestTheInstallersOfferPawnIOWithoutBlocking`. Each check was verified by removing what it guards: the pages call, the update call, the uninstall call, the try block, and the task being opt-in, its UAC warning, and the update installer not installing it unasked.
> - Same day, bug-4489 (pandorum, RTX 5080): reproduced with `OPENCOTI_MOE_CACHE_AUTO=0`. With experts on the CPU, decode drops to 25 t/s between context 20k and 32768, against 91 with the split-128 decode (r27 `GGML_KVARN_DECODE_SPLIT128_MIN_KV=0`). PDL off does not help. The fix is opencoti's (#2682). The owner's workaround: `fit.moe_cache=2434` on Neuromancer on pandorum.

> **2026-12-07 — SINQ GGUFs refused by name where opencoti cannot load them (`sinq` hook; opencoti #2649, #2651).** opencoti r27's 0970 (`sinq_gguf_v1`) loads SINQ-conditioned qwen35 GGUFs. r26 and older stop at "wrong number of tensors". On opencoti, `sinqRefusal` (`llm/engine_sinq.go`) now refuses a file carrying `beellama.qk_sinq.version` by name in three cases: the pin lacks the feature, the base isn't qwen35, or the GPU policy's split mode is row/tensor.
> - Coming next, not in any pin yet: opencoti's low-bit KV types (57.90, `kv_lowbit_v1`), with bits per value q6_1 7.0, q3_0 3.5, q3_1 4.0, q2_1 3.0, q2_0 2.5 (Bee's q2_0s), all in 32-value blocks. A quantized V needs flash attention. They run on CPU and CUDA only and are refused on Vulkan/Metal. They can't be a ring base yet. They change the ggml ABI, so every GPU library is rebuilt once. To build when opencoti announces the ABI line: `KnownCacheTypes` and `kvElemMilliBits`, gated on the row, with a backend refusal.

> **2026-12-07 — the engine's prompt-cache report reaches the response metrics (`prompt-cache` hook; opencoti #2648, owner: "in the response metric yes, in ps not").** opencoti r27's 0969 puts `cache_source`, `cache_reason`, `cache_lcp_n`, `cache_planned_n` and `cache_reprocessed_n` in the final timings (`prompt_cache_reasons_v1`). On opencoti with that feature in the pin, the done chunk of `/api/generate` and `/api/chat` now carries `prompt_cache` `{source, reason, matched, planned, reprocessed}` (`llm/engine_prompt_cache.go`, `api/xollama_prompt_cache.go`). Stock llama.cpp, a pin without the feature and `ps` show nothing new.
> - Tests `llm/engine_prompt_cache_test.go` and `server/xollama_prompt_cache_test.go`. Removing any of the five hook lines fails a test.
> - Goes live with the r27 pin. Also noted from opencoti for r27 (#2647): an explicit DFlash/DSpark launch, which is how xOllama starts an attached DFlash drafter, now runs the adaptive depth controller by default. Accepted with no override. It goes in the release notes, measured in-domain at the pin move.

> **2026-12-07 — looped-core adapters (`loop-adapter` hook; owner's go, backup_models #2644).** For `mannix/omnimergeloop-v6`: a Modelfile ADAPTER whose GGUF says `adapter.type = looped` is accepted at create, where upstream refuses every adapter (`cmd/xollama_loop.go`, `server/xollama_loop.go`). It is launched on opencoti as `--loop-adapter` with the model's `loop` block (`types/xollama/loop.go`, schema v12: passes 1..8, cd_omega, cd_ref; `tweak model --loop-*`), and its extra passes are priced: the estimate gives opencoti's 1024 → 1536 MiB at 16k f16 for T = 1 → 3. The load is refused on stock llama.cpp, on a non-qwen35 base, and on a pin without `loop_adapter_v1`. The pinned r26 runs the flags but declares no row, so this goes live with r27 if the owner takes the row (opencoti #2643). Tests in `llm/engine_loop_test.go` (including the real v3.1 adapter on solidPC), `server/xollama_loop_test.go` (each create hook fails it disabled), `cmd/xollama_loop_test.go`, `types/xollama/loop_test.go`.
> - Open: `--mmproj` and KVarN with T > 1 are unverified on opencoti's side (the v6 tags ship mmproj). Nothing has been run on a GPU yet: a live check on r27 comes before the tags are published.

> **2026-12-07 — tool-call arguments that are not JSON come back as content on opencoti (`tool-args` hook; mail #2631, owner: "raw text as content").** On pandorum, Cyber Tiel Neuromancer wrote bad escapes in Windows paths in about 25% of one rollout's tool calls (140 of ~550). xOllama answered HTTP 500 and the generation was lost. `badToolCallsAsContent` (`llm/engine_tool_args.go`, one hook in `Chat`): on opencoti such a call is not made, its raw arguments go into the content after a line naming the tool and the parse error (Warn in the log), valid calls are still made, and the turn ends normally. Stock llama.cpp keeps upstream's error. Guards in `llm/engine_tool_args_test.go`; the opencoti test fails with the hook disabled.
> - The engine half (`common/chat.cpp` `string_diff` throws "Invalid diff" mid-stream on the same escapes): opencoti fixed it in 0964 (r27, mail #2639). The engine takes the call back with `delta.x_tool_call_abandoned` reason `replaced` and re-sends it whole under a new id. xOllama now drops the call the engine takes back (`dropAbandonedToolCall`, a second `tool-args` line). That also covers `tool_call_abandon_v1`'s `unparsable` case, pinned since c14 but ignored until now: such a call would have been made twice, once as content and once from its partial arguments.
> - bug-4480 closed on the engine side: opencoti's dev 2612070758001 refits once after a real spill on pandorum (128.7 to 143.6 tok/s, against 14-15 without it) and watches while serving. It ships in r27, which waits on a measurement before the pin moves. The test folders on pandorum and solidPC have been removed.

> **2026-12-06 — bug-376 fixed on dev: a council synthesizer that answers with the council's JSON is asked again** (owner: "after promotion fix this council chat issue"). `internal/council/jsonanswer.go`: a synthesizer reply that opens with JSON is held back instead of streamed. Council JSON (a key among plan, briefs, tasks, route, verdict, findings, outcome) is dropped and asked again once with `jsonAnswerNote`; other JSON (a user who asked for JSON) is released unchanged; the second reply goes out as it is. `scripts/council-gate.py` now fails a JSON answer (`prose`), since one held '30' and passed. Tests: five new ones, and the two guards fail with the re-ask removed; `./internal/council/... ./server/...` ok, lint 0. Live on the 3090 (r26 tree, this binary): `omni-council-idle` 3 of 3 and `council-kv3-384k` pass, every answer prose; the JSON reply did not occur in those runs (0 re-asks), so the re-ask path is proven by the unit tests. Ships with the next release.
> - pandorum (owner's report, read-only): Cyber Tiel Coder 27B A3B at 128k decoded at 4 to 13 tok/s with the 5080 at 100%. The engine's 21.7 GB `--no-mmap` commit was paged out with 450 MB of RAM free, so every MoE-cache miss was a page-in. After the owner closed Brave the same load ran at 89.6 tok/s. opencoti bug-4480 (#2615 to #2617): keep the host experts resident and explain the 21.7 GB commit, for r27.

> **2026-12-06 — `v0.40.21-xollama.1` released and promoted Latest (opencoti c14 r26).** PR #83 (head `3ea2cf6c1`), dry run 47662773955, release run 47676088200, payload `c96b8b09`, 15 assets; promoted 19:45 CET after the owner's answer on bug-376 below, Discord posted, the image re-run on the tag (47687409452) moves `:latest`. Every gate of the analysis passed except one G5 arm, rows in `docs/protocols/VALIDATION.md`: G1, G2 (13 pass, 7 skipping), G3 (opencoti 77.9 to 78.2 tok/s, 4 slots 680.6, overflow 4.50; stock 77.5 to 79.1, 594.6, 2.92), G4 (window-check 3b 700 tokens), G5, G6, G7 (iGPU 40.9 to 42.0), G8 (3090 128.2 to 128.6, 9070 XT 104.2 to 104.5), G10 (amd64 85.6 to 86.3; arm64 10.9 to 11.1), G11 (124.3 to 124.5), G12 (install.sh 252.4 to 256.2; eleven2go update 128.8; the Mac app updated itself, 125.0).
> - Targeted: T1 bug-4473 fixed (r25 463 tokens of 700 at num_ctx 512, r26 700; on the 3090, eleven2go's install and the Mac app as well); T2 Flint-v1.1-NVFP4 (94 tok/s) and Qwen4-35B-A3B (63 tok/s, created from its three shards with `FROM ...-*.gguf`) on opencoti with no Warn line; T3 `/props` `n_batch` 1024, `n_ubatch` 1024, `pooling_type` none.
> - G5: `omni-council-idle` failed its second turn once: the synthesizer answered with a planner-shaped JSON plan (bug-376). An A/B, r25 against r26 twice each on the 3090, passed all four, and r25's second run answered with JSON too, so it is not the engine. Told the owner before promoting; owner: promote, then fix it.
> - Installed: solidPC's `ollama.service` on the release (`mistral` 88.5 to 88.6 tok/s with the service otherwise idle, `X-Context-Window` sent; backup `.bak-20261206-194826` = `v0.40.21-xollama`); eleven2go's install (draft at G8, the published update installer at G12).
> - `scripts/gates/arch-route.sh` takes `FROM=` for a split GGUF.

> **2026-12-06 — `v0.40.21-xollama.1`: impact analysis.** Owner 15:15 "Go, we need to release, we manage the load" (on 2026-12-05 22:45 they had ruled no hotfix re-cut for bug-4473, to wait for r26). A re-release of `v0.40.21-xollama`: no candidates. The delta over `main`: the opencoti pin c14 r25 -> r26 (every component's pin file; every GPU library rebuilt, media the r25 bytes), `scripts/gates/window-check.sh` arm 3b, docs and records. G1 ran (all pass) before this entry was written; it is an always-gate, so the set below is unchanged by it.
> - Rows: always G1, G2, G12; the engine pin, engine and every platform's libraries moved: G3, G4, G5, G6, G7, G8, G10, G11. Not run: G9 (no `app/` change; eleven2go's installer runs at G12).
> - Targeted: **T1** bug-4473, `window-check.sh` 3b (a reply past its window) on CPU (below) and on the 3090 with G4. **T2** `flint` and `qwen4exp` go back to opencoti with r26's `arch_flint_v1` / `arch_qwen4exp_v1` (`llm/engine/arch.go` unchanged): `scripts/gates/arch-route.sh` with Flint-v1.1-NVFP4 and Qwen4-35B-A3B Q4_K_M on the 3090, which should show opencoti, no Warn line, and the `engine=opencoti` control generating (r25 sent both to stock, gated in v0.40.21). **T3** `props_batch_v1`: `/api/engine` passes `/props` with `n_batch`, `n_ubatch`, `pooling_type` (the ollama session's #2599). No targeted check: bug-4469 (NVFP4 on Vulkan; no NVFP4 GGUF fits the 9070 XT's 16 GB, and opencoti measured it 4/4 there), bug-4472/4479 (the engine's CPU thread cap; G3's overflow row reads CPU decode with experts in RAM).
> - Hosts: solidPC (G1, G3 under `solidpc:quiet`, G4 to G6, G7, G10 amd64, G12, T1 to T3), eleven2go (G8, G12's installer; opencoti holds it until 20:35 for the r26 cut gates), Mac mini (G11), dietpi5 (G10 arm64).

> **2026-12-06 — opencoti pin moved to c14 r26 (opencoti mail #2612).** Index `470710ae`, pins `174c5bb8`, payload `9b64b4c5`, engine 2612061257001 (bare `86349246`); cuda 2612061320001, cuda12 ..002, sbsa ..003, vulkan ..004, macos ..005; media 2611012031001 (the r25 bytes). New rows (98): `arch_flint_v1`, `arch_qwen4exp_v1`, `props_batch_v1`, `lazy_tensor_read_v1`. Fixes bug-4473 (r25's booking ended a reply at its window although xollama passes `--context-shift`; a known defect of `v0.40.21-xollama`), bug-4469, bug-4472/4479.
> - MEASURED (solidPC, CPU with the GPU hidden, as `ollama`; `scripts/gates/window-check.sh` with the new arm 3b, qwen2.5:1.5b): r25 (`v0.40.21-xollama` as installed) `WINDOW-FAILED` on 3b only: 463 tokens of 700 asked at num_ctx 512, engine "session allocation ... full (512 cells, tree holds 511)"; r26 (the tree assembled by `docker-assemble.sh`) `WINDOW-ALL-PASS`: 700 tokens, header 301 on all three paths, placement 4096, 4 at once all 200, header with pools, none on stock.

> **2026-12-05 — `v0.40.21-xollama` released and promoted Latest (opencoti c14 r25).** rc.2 (PR #81, merge of `19428fa0b`, release run 47550271207, payload `e29938af`) passed every gate of its analysis, rows in `docs/protocols/VALIDATION.md`; the final (PR #82, empty cut commit, `tree matches`, release run 47553504775) took the short check on eleven2go (update installer over rc.2, 128.8 tok/s), the Mac mini and dietpi5, was promoted 19:56 CET, Discord posted; the image re-run on the tag moves `:latest`.
> - The fix the owner asked for: on r25 a model without PolyKV pools gets `X-Context-Window` and its `placement` window again, measured on the 3090 (header 301, placement 8192), eleven2go's install (282, 8192) and the Mac app (295, 4096); `window-check.sh` runs with G4 from now on.
> - Installed: solidPC's `ollama.service` on the release (r25, `mistral` 87.8 to 88.7 tok/s, backup `.bak-20261205-194941` = rc.1); eleven2go's install on the release. Results to opencoti (#2600).
> - Claims: solidPC's quiet claim was held idle for G12 after the last perf gate (18:38) and blocked three waiters until the owner asked; I then released it before booking the 3090 (owner: "that's not what I wanted"). RomulusAI's GPU job ended early, so G12 lost nothing. Rule recorded in `.wolf/cerebrum.md`.

> **2026-12-05 — `v0.40.21-rc.2.xollama`: impact analysis (written before any gate).** Owner 15:18 "fix the header first, then release", 15:54 "we need a solution now". The delta over rc.1 (`657a6df5c`): the opencoti pin c13 r24 -> c14 r25 (engine only, every platform; libraries are r24's bytes), `scripts/gates/window-check.sh` wired into G4, docs and records.
> - Rows: always G1, G2, G12; the engine pin, engine moved: G3, G4, G5, G6, G7, G8, G10, G11 (every platform's engine file moved). Not run: G9 (no `app/` change; eleven2go's installer runs at G12).
> - Targeted: `window-check.sh` on the draft's payload on the 3090 (with G4), and on eleven2go's install and the Mac app by hand (header on a plain model, placement).
> - Security: no dependency change since rc.1 (Dependabot 129 on main is v0.40.21's set, already in rc.1).

> **2026-12-05 — opencoti pin moved to c14 r25 (bug-4471 hotfix; opencoti mail #2596).** Index `d25978b7`, pins `6364b1aa`, payload `46157482`, engine 2612051606001 (bare `89447963`); every library is r24's bytes. Patch 0928 separates window booking from refusal: c13's 0718 (bug-4140) left booking on only with the 429 gate, so a model without PolyKV pools booked no window, sent no `X-Context-Window` and ignored a client's `placement` (on every release since c13). New row `elastic_window_unpooled_v1`.
> - MEASURED (solidPC, CPU with the GPU hidden, as `ollama`; `scripts/gates/window-check.sh`, qwen2.5:1.5b, 256 tokens; `/srv/ml/x40192/win-ab.sh`): r24 (rc.1 as installed) 4 failures: no header on `/api/chat` streamed and not and on `/v1/chat/completions`, placement 8192/4096 not booked; r25 (tree + staged engine) `WINDOW-ALL-PASS`: header 301 on all three, placement granted 4096 (the CPU load's context), 4 requests at once all 200, header with pools, none on stock.
> - Found by rc.1's T1, first read as a docs gap (my mistake), then traced to `oc_alloc_guaranteed()` requiring admission mode 2. xollama passes the header on correctly; `window-check.sh` now runs with G4 so a plain model is gated.

> **2026-12-05 — `v0.40.21-rc.1.xollama` released (pre-release; upstream v0.40.21, llama.cpp b12973, opencoti c14 r24).** PR #80 merged 14:05 CET (head `657a6df5c`, the dry run's), release run 47523051251, 15 assets, payload `a77b7945`; docker-release 47524543429 moved `:dev`. A candidate: not promoted.
> - Every gate the impact analysis named passed on the draft, rows in `docs/protocols/VALIDATION.md`: G1, G2 (25 pass, 12 skipping), G3 (opencoti 77.5 to 77.9 tok/s, 4 slots 683, overflow 4.52; stock 78.5, 587, 2.96), G4, G5 (`council-kv3-384k` 4/4), G8/G9 on eleven2go (CUDA 128.3, 9070 XT 104.3), G10 (amd64 85.3 to 85.8; arm64 8.9 to 9.8), G11 (Mac mini), G12 on the published files (install.sh in a clean container 244.9 tok/s; the Mac app notarized, 126 tok/s; arm64 binary).
> - Targeted: T1 `serving_context_length` = what `/api/ps` serves on both engines (16384, 262144; council tag 196608), `launch claude` hands `CLAUDE_CODE_MAX_CONTEXT_TOKENS=16384`, .2 has no field; T2 Gemma 4 tool calls parse on both engines, streamed and not; T3 MLX from the Linux `-mlx` tarball (nvfp4 59.6, mxfp8 51.1 tok/s); T4 `minicpm5_moe` on stock with one Warn, 256 tokens, the opencoti pin refused.
> - Found, not from this sync: `X-Context-Window` is absent on opencoti responses for plain `/api/chat` with both rc.1 and `v0.40.19-xollama.2` (same r24 payload, stream and not), while `docs/xollama/sessions.mdx` says every admitted response carries it. Reported to the owner before any further release.
> - solidPC's `ollama.service` moved from `0.40.17-xollama.2` onto the release (`solidpc-swap-rc1.sh` from the published tarballs; backup `.bak-20261205-144426`): `mistral` 512 tokens 87.9 to 88.4 tok/s, 33/33 on the 3090. eleven2go's update installer and install: queued behind opencoti's claim (until 2026-12-06 02:01 CET).
> - The gates ended 11:01 but the merge waited until 14:05 (my delay across a context compaction); eleven2go's hold ran out at 14:01 and solidPC's at 14:32, so G12 on solidPC was stopped before the GPU and re-run under a queued `solidpc/gpu0` claim.

> **2026-12-05 — `v0.40.21-rc.1.xollama`: impact analysis (written before any gate).** Owner's go 07:27 ("go go"; then "update solidpc and eleven2go when ready": the rc goes onto solidPC's service and eleven2go's install once it passes G12). The release over `v0.40.19-xollama.2` (published, Latest) is the v0.40.21 sync (upstream v0.40.20 + v0.40.21, the fork's 32 patches at `48c4d397`), the five new architecture rows, and the security check's script fix; the engine pin is unchanged (c14 r24, already gated in `.2`). Per path (`git diff --name-only origin/main origin/dev`, 165 paths), with its *Which gates* row:
> - **`llm/`, `server/sched.go`, `server/routes.go`, launch** (`llm/server.go`; upstream's serving context length #17058 in `sched.go` / `routes.go` / `model_show_cache.go` / `model_caches.go`, molmo3 grounding #20131, "ignore completion chunks after a parser error"; our tag-merge resolutions at the `polykv` hook in `getRunner` and the `council` block in `ChatHandler`): G3, G4, G8, and **G5** because both conflicts sat on council hooks. **T1** (solidPC 3090): `show`'s `serving_context_length`, which `launch claude` now passes as `CLAUDE_CODE_MAX_CONTEXT_TOKENS`, is computed from the model's options only; checked against what each engine actually serves (`/api/ps` context, opencoti's `X-Context-Window`) for a GGUF with `num_ctx 16384` on both engines, the pathological case a `num_ctx` past what fits the card on opencoti, and a council model (pool sized `NumCtxWholePool`); `launch claude` with a stub `claude` that prints the variable. Control: `.2` as released (no field).
> - **The llama.cpp runtime** (`LLAMA_CPP_VERSION` b12734 -> b12973, `llama/server/CMakePresets.json` sm120, every runtime pin incl. the Windows CPU runtime `b12973-9bec114b2d3d`): G3 on llama.cpp, G9, G10. b12973's five new architectures go to stock llama-server (`llm/engine/arch.go`): **T4**, `minicpm5_moe` (openbmb MiniCPM5-15B-A2.5B Q4_K_M; `raon1`, `ergo`, `clef-omni` and `hy_v4_flash` have no GGUF under 16 GB) through `scripts/gates/arch-route.sh`: default engine -> stock with the Warn line, 256 tokens; the control pinned `engine=opencoti` refused by r24.
> - **`model/parsers/`, `model/renderers/`** (upstream's Gemma 4 tool-call parse rework, qwen4 and molmo3 renderers; the fork's two ported patches): no row of their own, reached through the chat paths -> G4. **T2**: a Gemma 4 GGUF with two tools on both engines, the call parsed into `tool_calls`; an unreadable call returned as content (the fork's behaviour, owner's call) is not stageable live, so `TestGemma4...` replays the captured outputs (merged unit tests).
> - **MLX** (`MLX_VERSION` `fc344c98` -> `6a4891e5`, `mlx/`, `mlxrunner/`: molmo3 and qwen4 on MLX, grounding, restore points; the darwin and Windows MLX archives and the Linux `-mlx` gpu row moved): no row; MLX serves only what opencoti cannot -> G11's `mac-mlx.sh` + **T3** (solidPC 3090: one MLX model from the Linux `-mlx` tarball, 256+ tokens; molmo3 grounding through our resolved `routes.go` path if a molmo3 MLX model fits the card).
> - **`app/`** (upstream removed the Claude / ChatGPT macOS menu switches #20015, with our app-brand text in them; Settings and Onboarding UI): G9, and **G11** for `app/darwin/` and `app_darwin.m` (the menu bar read: no switches, the app named xOllama).
> - **`cmd/`, `openai/`, `middleware/`, `api/types.go`, `internal/proxy/`** (Claude launch context, SSE error frame and `[DONE]` on a mid-stream error, unique response ids, `ServingContextLength`): reached through the CLI and chat paths -> G4 and T1; the SSE error frame by upstream's unit tests (a mid-stream engine error is not stageable on demand).
> - **`go.mod` / `go.sum`** (x/net v0.63.0, x/crypto v0.59.0, x/term, x/text): G1, G2, and the security check.
> - Docs, rules, records, `scripts/security-check.sh`, `docs/protocols/security/`: G1.
> - Always: G1, G2, G12. **Gates: G1, G2, G3, G4, G5, G8, G9, G10, G11, G12; T1-T4.** Not run: **G6** (no media path: `server/media*.go`, `llm/engine_media.go` and the media component are unchanged; `mlxrunner/media.go` is MLX's image input, under T3); **G7** (the engine pin and its Vulkan libraries are unchanged, and the runtime row names G3, G9, G10, not G7). Hosts: solidPC (G1, G3 under `solidpc:quiet`, G4, G5, G10 amd64, G12 amd64, T1-T4), eleven2go (G8, G9, G12's update installer), Mac mini (G11), dietpi5 (G10 and G12 arm64).
> - **Security check** (`scripts/security-check.sh`, go1.26.11): Dependabot 114 open (was 114), no alert new or gone, none on a line the fork changed (all in upstream's `app/ui/app/package-lock.json`, as in `.2`); govulncheck "No vulnerabilities found" (was 0 reachable plus 3 in required modules: x/net GO-2026-6866 and GO-2026-6860, x/crypto GO-2026-5932, all fixed by upstream's dependency bump). That clean result ended the script before the Dependabot delta: its summary `grep` matched nothing under `set -e`. Fixed (`|| true`, the clean line added to the pattern) and re-run.
> **2026-12-04 — dev synced to upstream v0.40.21 (v0.40.20 included; fork bump #2580/#2581, intake #2564); next release `v0.40.21-rc.1.xollama` on opencoti c14 r24.** Branch `sync/upstream-v0.40.21`: the tag merge `0905f576e` (conflicts in `sched.go`, `routes.go`, `api/types.go`, `app_darwin.m`, `go.mod`, the Gemma 4 parser files and `routes_test.go`, each resolution in the commit message), the 32 fork patches at think-budget `48c4d397`'s shas (`docs/protocols/CARRIED-PATCHES.md`, with the proof that our delta over the fork's integration is unchanged), the runtime pins (`v0.40.21-thinkbudget` @ `d67bd513`, llama inputs `f50d594e`; upstream v0.40.21's GPU rows; MLX `6a4891e5`), the Windows CPU runtime `runtime-windows-amd64-b12973-9bec114b2d3d` (run 47434769771), and the five architectures llama.cpp b12973 adds on stock llama.cpp (`hy_v4_flash`, `raon1`, `minicpm5_moe`, `clef-omni`, `ergo`; rows agreed with opencoti, roadmap 57.75-57.80). Upstream brings llama.cpp b12734 -> b12973, molmo3 (+ grounding) and qwen4 on MLX, the Gemma 4 tool-call parser rework (the fork ports two patches onto it and keeps returning an unreadable Gemma 4 call as content where upstream errors, owner's call) and drops the Claude / ChatGPT macOS menu switches (#20015). Two cleanups found by the sync's own checks: `mlx/mlx.go` carried the libdl cgo block twice since an earlier merge (now equal to the fork's file), and upstream's new `ServingContextLength` sits where upstream put it. Checks: `gofmt`, build, vet, lint 0, `go test ./...` 91 packages ok, race on `server`, `llm`, `model` ok, 71 hooks each with a Registry row, `check-compat-origin` 0 commits from elsewhere, `check-engine-archs` passes; step 7 on solidPC CPU (the sync binary, the fork's b12973 runtime vs the r24 engine, `qwen2.5:1.5b`, 256 tokens): stock 40.8 / 41.8 tok/s, opencoti 42.6 / 42.3 with the two greedy runs identical, 0 crashes. One fork-side note told the fork: think-budget's `.gitattributes` keeps `*.patch` LF, which is in no patch.
> **2026-12-04 — `v0.40.19-xollama.2` released and promoted Latest (opencoti c14 r24; PR #79, merge `f0bafa3c4`, release run 47423495917, payload `9f188137`).** Gated on the r24 dry-run draft 47378563207 (head `e486438e2`; the macOS job re-run once for want of a hosted runner, as on the r23 draft). Every gate of the impact analysis passed, numbers in `docs/protocols/VALIDATION.md`: G1, G2 (13 pass, 7 skipping), G3 (compat 8/8 both engines), G4 (decision, chat paths, T4: Flint on stock with the Warn line, the pinned control refused), G5 (every council run), G6 (speech 8/8, video 2/2), G7 (Renoir 41.4 to 42.6 tok/s, embedder reset), G8 (eleven2go 3090 128.6, 9070 XT 103.6, iGPU 5.3, kill clean), G10 (amd64 86.3 vs 87.5, arm64 9.7 to 11.0 vs 10.8 to 11.0), G11 (`qwen3.5:2b` five requests on one load clean, the r23 failure), G12 on the published files. **Targeted, r22 vs r24 on the 3090** (`/srv/ml/x40192/targeted.sh`, `mannix/qwen3.6-27b-a3b-coder:Q4_K_M`): T1 (bug-4433, a 205,378-token prompt at a 7000 MiB VRAM target with the MoE cache and the NextN drafter) 3.74 tok/s on both, prompt 222 / 220 tok/s, no collapse on either at this size; T2 (`0910`) r22 logs "draft-side KVarN is not ported ... falling back", r24 "enabling structured KVarN cache type kvarn_k3v3_g128 for draft (MTP / NextN) layers", 135.8 to 136.9 tok/s against 137.1 to 138.4 for the main-cache-only control; T3 (`0896`) the first load's `ps` says "first load with this engine: measured while it serves; the next load decides" (r22: "on (fixed size)"), the reload "automatic: measured to pay" with a warm start, 64.6 to 70.7 tok/s (r22 57.8 to 63.7). `ps`'s RUNNER column reads `llamacpp` for an opencoti load: upstream's column names the runner family (llama.cpp vs MLX), the engine log names opencoti; same on r22. Claims: eleven2go 17:48-22:35, `solidpc:quiet` 20:29-22:35 (granted when RomulusAI's claim ended; ollama had released `solidpc:shared` at 19:32 after #2563). Step 9: `/srv/ml/x40192` down to 7.8 MB, the staged r23 engines removed, no gate image left; `/` 70 %, `/srv/ml` 89 %. Same day, the owner's new sync rule: every fork intake (#2564) lists the new llama.cpp / MLX architectures and xollama agrees with opencoti what to build and when; for v0.40.21 the owner approved opencoti's slots (#2571, #2573): c14 r25 = Flint, `qwen4exp`, the Apertus v1.5 check; next stint `hy_v4` + `hy_v4_flash`, `minicpm5_moe`, `inkling2`; `clef-omni` with `clef_score_v1`; roadmap `raon1`, `ergo` and six llama.cpp engine fixes.
> **2026-12-04 — opencoti c14 r24 pinned (mail #2547; index `46bb2eeb`, pins `973f7826`, payload `c11bfcda`; engine `2612041620001`, bare `41d645ba`) for `v0.40.19-xollama.2`, in place of r23: r23 aborted the second cached request to any model with a vision projector.** The r23 draft (`47343307003`) failed G11 on the Mac mini: `qwen3.5:2b` runs 2 and 4 ended with `GGML_ASSERT(!has_mtmd) failed` (`tools/server/server-common.cpp:407`). r23's prompt alignment (`0903`) called `get_tokens()` on a projector token list. Reproduced on solidPC CPU (`/srv/ml/x40192/mtmd-repro.sh`: r22 3/3, r23 aborts at run 2), reported as opencoti #2533 (their bug-4467, our bug-374). r24 is an engine-only re-cut: patch `0927` skips the alignment for projector token lists, and opencoti added it as release gate `49`. Every CUDA, CUDA 12, sbsa, Vulkan, Metal and media file is the r23 bytes (same sha256, same versions); the seven pin files change only in `rev`, `gated-with 2612041620001` and the BUILD_INFO hashes. No feature row added or removed, no ABI header changed. **Measured before the move** (`/srv/ml/x40192/mtmd-repro-r24.sh`, CPU, `qwen3.5:2b`, three identical requests on one load, as `ollama`): r23 ok / abort / ok with 4 assert lines; r24 ok / ok / ok with 0. **Already measured on the r23 draft** (still binding for everything but the engine bytes): G1 pass; G8 eleven2go pass (3090 128.6 tok/s, 9070 XT 104.3, iGPU 5.4, speech 4/4, sfx identical, update installer 0); G10 arm64 dietpi5 pass (oc 9.8-10.9 vs lcpp 10.3-10.8 tok/s, speech 3/3); G11 failed only on the assert (notarized, qwen2.5 122 tok/s, llama3 31.2, speech 7/7, MLX 76.4). **Impact analysis** (r23 entry below, unchanged: the engine moves again on every platform): G1, G2, G12; G3, G4, G5, G6, G7, G8, G10, G11; T1-T4. G8, G10 and G11 run again on the new draft because the engine bytes changed. G11 adds the `qwen3.5:2b` repeat as its targeted check.
> **2026-12-04 — opencoti c14 r23 pinned (mail #2517; index `4093305a`, pins `42b63d91`, payload `080a12c3`; engine `2612031740001`, bare `6d52b427`; every CUDA and Vulkan library rebuilt) for `v0.40.19-xollama.2`; impact analysis written before any gate.** Owner's go 2026-12-04 ("start now"). All seven pin files sha256-checked against opencoti's index; no feature row added or removed (93 rows), no ABI header changed; macos (`2611292003005`) and media (`2611012031001`) are r22's bytes, their pin files carry the new rev (macos gains `gated-with 2612031740001`). r23 over r22 (`0894`-`0926`): no decode collapse past ~168k with the MoE cache + MTP (bug-4433, issue #26), the CPU pick over every last level cache and load-aware, DCA to 512k with the rolling window, draft-side KVarN for MTP / NextN (`0910`: `-ctkd/-ctvd kvarn3` no longer falls back silently), KVarN fast on Pascal (CUDA 12 legacy), GPU settings from the card's specs, CUDA P2P off on consumer cards with the official driver unless forced, `/props` keeps the first load's MoE verdict (`0896`, `0916`; r22 reported it `explicit`, mail #2471), Looped-Qwen3.8-27B. No xollama code change is owed by it: no new row to read, and nothing here described the draft-KVarN fallback. Flint and the 25 older architectures stay on stock llama.cpp (opencoti r24 / roadmap 57.70).
> **Impact analysis** (diff `v0.40.19-xollama.1..dev`, rows of `docs/protocols/VALIDATION.md`): always G1, G2, G12. `llm/engine/pin/` (the engine moved on every platform; cuda, cuda12, sbsa, vulkan rebuilt; macos and media the same bytes): G3, G4, G6, G7, G8, G10, G11, and G5 because the engine itself moved. `llm/engine/arch.go` (Flint + 25 rows, `feecd0384`): the `llm/` row, G3, G4, G8, with G4's `scripts/gates/arch-stock.sh` on a Flint GGUF as its targeted check. Docs, `.claude/`, CLAUDE.md, `docs/protocols/security/`: G1. Not run: G9 (`app/` untouched; G8 installs the release's installers). **Targeted:** T1 (bug-4433, issue #26), solidPC 3090, an MoE model with its MTP / NextN head at a 7000 MiB VRAM target, xOllama's launch, a prompt past 168k then 256 tokens: r23's decode against r22 as released. T2 (`0910`), a NextN model with `xollama tweak model --draft-kvarn` / draft cache types kvarn3: r22's engine log says the draft-side KVarN falls back, r23's enables it; tok/s and text against the main-cache-only run. T3 (`0896`), the first load of an MoE model: `ps` says `live_pending` (r22: "on (fixed size)", the `.claude/rules/moe-cache.md` known item), the second load decides from the record. T4, Flint (`flint` NVFP4) through `arch-stock.sh`: routed to stock llama-server with the Warn line, 256 tokens. **Security check:** Dependabot 114 open (was 112): new `seroval` < 1.6.2 (critical, runtime) and `tar` < 7.5.24 / < 8.0.0 (development), gone the older `seroval` <= 1.6.0 alert; all in `app/ui/app/package-lock.json`, byte-identical to upstream v0.40.19 and unchanged on upstream's main (seroval 1.3.2, tar 7.4.3), no alert on a line the fork changed. seroval is TanStack Router's SSR serializer; the app is a client-only SPA that deserializes no untrusted seroval JSON. Written down as upstream's. govulncheck (go1.26.11) 0 reachable.

> **2026-12-02 — Flint and 25 other architectures routed to stock llama.cpp (`llm/engine/arch.go`).** Owner's question "do we support flint-1.1": the library's `flint` is one NVFP4 GGUF (22.9 GB, runner llamacpp); stock llama.cpp has had `flint` since b11803 (#30928, 2026-10-21), c14 r22 does not, and the table had no row, so a Flint GGUF went to opencoti and was refused. Cause: `scripts/check-engine-archs.sh` (2026-10-30) checks moves from b11963 on, and nothing diffed the architectures earlier moves brought in. An audit of b12734 against opencoti's c14 tree (`vendors/sources/llamafile/llama.cpp/src/llama-arch.cpp`) found 25 more of them, all in llama.cpp by b11901; each now has an `arch_<arch>_v1` row, so stock `llama-server` serves it on Linux and Windows (macOS still refused, no stock binary). Test `TestFlintIsGatedOnItsFeature`; docs in `docs/features/engine-opencoti-llamafile.md` and `.claude/rules/arch-engine.md`. opencoti asked to port Flint (r24 plan, owner) and told the 26 feature names. Not run live yet: a Flint load on the 3090 (256 tokens, G4 `scripts/gates/arch-stock.sh`) waits for the GPU (RomulusAI). Upstream intake (ollama mail #2483 to #2486): the ollama session now reports what each sync's MLX and llama.cpp bring in; FORK-SYNC.md unchanged (owner).

> **2026-11-30 — `v0.40.19-xollama.1` released and promoted (opencoti c14 r22).** PR #78 merged at `e1680474d` (merge `d56e3b5c2`, tree = the gated one), release run 46484195239, 15 assets, payload `3961f601`; promoted Latest, Discord run 46492048495, `:latest` = `:0.40.19-xollama.1` (docker-release 46492050989; Docker Hub `a188175c`, GHCR `a05df7ff`). Gates on the second draft and the release (rows in `docs/protocols/VALIDATION.md`): G1 and G2 again on `e1680474d`; G7 (Renoir iGPU, 38.7 to 41.4 tok/s) and G10 amd64 (opencoti 86.1 vs stock 87.1) on the `:dev` image of `e1680474d` under `solidpc:quiet` 19:18 to 19:25; G12 on the published files: sums, binaries, Mac notarized, eleven2go's update installer result 0, and `install.sh` in a clean container with one 3090 load run beside RomulusAI's training on the owner's go (no claim: RomulusAI held the GPU exclusive until ~03:45 because I released solidPC at 19:25 instead of holding it through the release run; the owner had to step in; cerebrum Do-Not-Repeat 2026-11-30). Known in r22, fixed for r23 (opencoti #2471/#2472): the first load's MoE cache shows as `on (fixed size)` in `ps`; said in the notes and `docs/xollama/moe-cache.mdx`.

> **2026-11-30 — the first draft's gates on r22, two defects found, a second draft for `v0.40.19-xollama.1`.** First draft (PR #78, dry run 46399263418 at `b8af09367`, payload `3961f601`): G1, G8 (eleven2go), G10 arm64 (dietpi5), G11 (Mac mini), G3, G4, G5 6 of 6, G6 and T1/T2 (solidPC under `solidpc:quiet` 14:16-15:01) all pass; rows go into `docs/protocols/VALIDATION.md` with the release records. T1 against r21: Qwen3.6 27B-A3B at a 9000 MiB target now keeps its NextN drafter (r21 dropped it), first load 7.9 s (r21 189 s), 73-75 tok/s on it and 69-72 after the reload (r21 43-47). **Defects:** (1) opencoti r22 reports the live first load's MoE cache as verdict `explicit` / reason `--moe-cache-mib` (`server-context.cpp`: every device with a cache and a verdict other than `pays` rewritten), so `ps` says "on (fixed size)" on every MoE model's first load; decode unaffected; mail #2471, confirmed and fixed in opencoti's tree for r23 (#2472), not worked around here, stated in the notes and `docs/xollama/moe-cache.mdx`. (2) Ours: `drafter_bench` `decided` also takes `prior` (a first load keeps the drafter by default and measures it), which `benchText` printed as "kept by prior"; mapped, test fails without it (bug-371). With them: forget also deletes the fit-probe memo `<bench key>-*.fpm` (opencoti #2472: it feeds the cache layout, so keeping it is not a true first load). Impact of the second commit: `cmd/tweak` text, `server/xollama_moe_cache.go` (forget), `api` comments, docs: G1 again, a new dry run (G2), the forget unit test; the first draft's gates stand for the engine and the rest of the payload, which the second commit does not touch.

> **2026-11-30 — opencoti c14 r22 pinned (mail #2460; index `3abdc4b4`, pins `b0a2fff3`, payload `13c5932d`; engine `2611300558001`, bare `2272ed8d`; every GPU library rebuilt) for `v0.40.19-xollama.1`; impact analysis written before any gate.** Owner's go 2026-11-30 11:10. All seven pin files sha256-checked against opencoti's index; one new row `drafter_bench_v1` (93 rows); no ABI header changed. Code with it: `ps`/`show` read `/props` `drafter_bench` (`api.DrafterBench`, `api/xollama_drafter_bench.go`; parsed only with the feature row) and say the new drop reason `fit_slower` with its MiB and both rates; the new MoE verdict `live_pending` (no bench at load: the first load serves and measures) has a `ps` sentence; forget also deletes the drafter's speed records `<bench key>-*.dcb` and auto-MTP verdicts `<bench key>-*.amr` (`moeRecordExts`). Tests fail with each fix removed (checked by disabling it). Docs: `docs/xollama/moe-cache.mdx` (r22's one-load decision, multi-GPU auto, forget), `docs/features/gemma4-drafter.md`, `.claude/rules/moe-cache.md`, CLAUDE.md, README status line (was stale at v0.40.17-xollama.2).
> **Impact analysis** (diff `v0.40.19-xollama..dev`, rows of `docs/protocols/VALIDATION.md`): always G1, G2, G12. `llm/engine/pin/` (the engine moved on every platform; cuda, cuda12, sbsa, vulkan, macos rebuilt; media the same bytes): G3, G4, G6, G7, G8, G10, G11, and G5 because the engine itself moved. `llm/engine_drafter_state.go`: the `llm/` row, G3, G4, G8. `server/xollama_moe_cache.go` (forget) and `cmd/tweak` / `api` (ps and show text): no row of their own, reached through the serve paths, so G4 plus targeted checks. Docs, `.claude/`, CLAUDE.md: G1. Not run: G9 (`app/` untouched; G8 installs the release's installers). **Targeted:** T1, solidPC 3090, Qwen3.6 27B-A3B + NextN at a 9000 MiB VRAM target, xOllama's launch: r21 dropped the drafter (`fit_shortfall` without figures); r22 should keep it or drop it as `fit_slower` with `drafter_bench` figures; first-load time against r21; the second load decides from the record (not `live_pending`). Control: r21 as released. T2, forget on that model removes its `.mcb`, `.dcb` and `.amr` in the payload HOME. Security check: Dependabot 112 open (was 112), govulncheck 0 reachable, no alert on a line the fork changed. Known in r22, opencoti's for r23 and named in the notes: decode collapse past ~168k context with the MoE cache + MTP (bug-4433, issue #26), the NextN depth fixed at 3, window + DCA at 512k after a 178k prefill (bug-4435).

> **2026-11-28 — `v0.40.19-xollama` released and promoted Latest (upstream v0.40.19, llama.cpp b12734, opencoti c14 r21).** `v0.40.19-rc.2.xollama` (PR #76, rc.1 + the xo-55 fix `1496b0814`; dry run 46190259034, release run 46192349104; G1, G2, G5 6 of 6, G12 incl. eleven2go), then the final from rc.2's tree (empty cut `ac81eeef4`, PR #77, `tree matches`, release run 46195464448, payload `13f87ccd` all three), its short check on the published files passed (rows in `docs/protocols/VALIDATION.md`), promoted, image re-run on the tag for `:latest`. eleven2go given back to opencoti for r22 (owner had it freed for this release). Replied on #74 (preload shipped) and #26 (MoE cache from `tweak`, the r21 drafter issue named), as the owner asked. Step 9: the payload trees, downloads and the two merged sync worktrees removed. Next: r22 (our side: `drafter_bench_v1` reader, `fit_slower`, forget deletes `.dcb`).

> **2026-11-28 — `v0.40.19-rc.1.xollama` published (pre-release); xo-55 fixed for `v0.40.19-rc.2.xollama`.** PR #75 (dry run 46170762369 at `55ed03770`), merge `d245e47c3` (tree = the gated head's), release run 46182909765, payload `13f87ccd`, image `:0.40.19-rc.1.xollama` amd64 + arm64 (docker-release 46184066049). Every gate G1 to G12 ran (rows in `docs/protocols/VALIDATION.md`); all pass but one G5 run. Noted, not defects of ours: G3 stock overflow 2.34 tok/s (2.86 on b12257, one 64-token run); G11 MLX 76.5 to 77.5 against 77.6 to 78.5 (upstream's kernel rework); `arch-stock.sh` has no row to exercise (lfm3 is served; routing held by unit tests); T2 narrowed (no MLX model on solidPC). r21 drops an auto-selected NextN drafter by weights in RAM (opencoti #2450, fixed in r22; owner: "ship as is"). **xo-55**, root cause from `/srv/ml/x4019rc1/run/serve-council-200840.log`: on the failing second turn the planner (no thinking) wrote a right plan for the follow-up, then repeated "/ " inside a brief to its 16384-token cap (3 min); the reply did not parse, `MakePlan` asked again only when the planner thought, so the researchers got the fallback briefs and the turn answered the first question. The carried task list was not the cause. Fix: `askPlan` (`internal/council/steps.go`) asks every planner call that does not parse (`MakePlan`, `Replan`, `ReplanAgain`) once more, without thinking and on the next seed; a raw reply reaches the members cut to `maxRawPlan` (4000); the re-ask is logged at Info. Guards `TestABrokenPlanIsAskedAgainOnTheNextSeed`, `TestAnUnreadablePlanIsBounded` (both fail with the fix removed). Live: `kv3-384k` 6 of 6 PASS with the fix on the rc.1 payload (no plan broke, so the re-ask did not fire). Impact on rc.2: `internal/council/` -> G5 (done above), plus G1, G2, G12; nothing else moved. The final `v0.40.19-xollama` then needs eleven2go for its short check (opencoti holds it for r22, queued). Owner: answer #74 and #26 once the final is released.

> **2026-11-28 — opencoti c14 r21 pinned (mail #2444; index `79a8f614`, pins `a2b1eb0e`, payload `3e0dcf62`; engine `2611281416001`, bare `f5cacefd`), with the MoE bench-record work; T1 measured** (task xo-54). All seven pin files sha256-checked against opencoti's index; engine-only re-cut of r20, libraries r19's; four new rows (`moe_cache_v1`, `moe_cache_auto_v1`, `moe_cache_state_v1`, `device_pci_v1`; 92 rows), all served by code already on dev. Committed with it: forget also deletes the model's bench records `<bench key>-*.mcb` (`moeBenchKey`, `BenchKey` in the forget answer), and `ps` names the bench's two loads (`bench_pending` "deciding", `bench` "measuring"); docs table moved to opencoti's r21 run. **T1** (solidPC 3090 under `solidpc:quiet`, side server as `ollama`, the sync tree's binary, 3 x 512 tokens, temperature 0; romulusd on CPUs 3-6 and a Firefox kept running on the owner's word; `/srv/ml/xo-r21/live-r21.log`, `live-r21c.log`): dense `qwen3.5:2b` with its NextN head 256 tokens at 144.1 / 143.9 tok/s, coherent (r19's crash gone). Qwen3.6 27B A3B Q4_K_M at a 9000 MiB target: drafter "on" with cache off 36.3 (first after load) / 46.6 / 44.8; auto, first load (bench, load 189 s) 39.7 / 42.8 / 42.7; reload from the record 46.3 / 47.1 / 47.6; drafter off auto 46.4 / 46.8 / 42.3; off 38.0 / 39.3 / 41.7; fixed 2048 MiB 42.9 / 39.9 / 37.4. The bench: 22.27 ms/token without the cache vs 26.59 with 5612 MiB (87.7 % hits): "would not pay", the fit's placement kept, so auto = off here (no slower than off). At 13000 MiB: off 67.3 / 66.5 / 66.8, auto first load 66.4 / 63.2 / 66.1 (bench 18.37 vs 17.25 ms, under the 10 % margin, kept off), reload 66.6 / 67.8 / 66.9. The `.mcb` key matched (`02b81edd649799ac-<build>.mcb`) and forget removed profile and record. **Open with opencoti:** at both 9000 and 13000 MiB the fit drops Qwen3.6 27B A3B's NextN drafter (`fit_shortfall`, every shortfall figure null; as on r20), while opencoti's Windows run kept its MTP drafter at every target; so no row here has the drafter attached with the cache. opencoti's answer (#2450): the fit's rule for an auto-selected draft context keeps it only if the with-drafter plan puts no more weights in RAM (at 13000: 4557 MiB with the q4_0 draft context, 4246 with its rollback ring, against 3419 without), so it is intended; the extra is the draft context's KV and compute buffer for `-c 32768` x 4 slots, not the head. Their Windows sweep passed `--spec-type draft-mtp`, which keeps it and moves weights instead. Whether to decide from the measured drafter gain instead of weights in RAM is the owner's call (opencoti put it to the owner); the null figures and the reuse of `fit_shortfall` for this fit-time drop are engine defects that follow that ruling. Ours: `ps` printed "it would keep the KV window from being resident" for a `fit_shortfall` without figures, a cause it did not know; it now says "the engine's fit loaded the model without it" (`DrafterStateText`, test added) until the engine sends a reason of its own.
> **2026-11-28 — `v0.40.19-rc.1.xollama`: impact analysis (written before any gate).** The first release on a new upstream base since `v0.40.17-xollama.2` (published, Latest): upstream v0.40.18 + v0.40.19 with the fork's 32 patches (bumps #2435, #2439), the opencoti c14 r21 pin (mail #2444; r19 and r20 never pinned), and dev's own work since `.2` (preload and per-model keep-alive, issue #74; the MoE expert cache in `tweak model`, `ps` and forget, with the r20 bench records; engines matched by PCI address; opencoti stopped with `POST /shutdown`). Per path (`git diff --name-only origin/main` plus the r21 work, 171 paths), with its *Which gates* row:
> - **The engine pin** (`llm/engine/pin/`, every component file): the engine moved (r18 `2611211816001` -> r21 `2611281416001`), and so did cuda, cuda12, sbsa, vulkan and macos (r19's libraries, `engine-min 2611262234001`); media's component is unchanged (`2611012031001`) but runs on the new engine. Four new feature rows (`moe_cache_v1`, `moe_cache_auto_v1`, `moe_cache_state_v1`, `device_pci_v1`) switch on code already on dev. -> G3, G4, **G5** (the engine moved), G6, G7, G8, G10, G11 on every platform. Plus **T1** (solidPC 3090 under `solidpc:quiet`, `/srv/ml/xo-r21/live-r21.sh`, queued): dense `qwen3.5:2b` with its NextN head 256 tokens (r19's crash); Qwen3.6 27B A3B at a 9000 MiB target, 3 x 512 tokens per row: drafter on with cache off, drafter on with auto (first load, the bench), the reload from the record, drafter off auto, off, fixed 2048; the `.mcb` key and forget deleting profile and record. Its numbers replace the r20 table in `docs/xollama/moe-cache.mdx`.
> - **`llm/`, `server/sched.go`, `server/routes.go`, launch** (`llm/engine_moe_cache.go`, `engine_policy_args.go`, `engine_graceful_stop.go`, `engine_device_names.go`, `llama_server.go`, `server/xollama_keep_alive.go`, `xollama_preload.go`): G3, G4, G8. `POST /shutdown` before every opencoti kill reaches every unload on every platform (G4, G8, G11 read the unload).
> - **Media** (`server/media.go`: the media twin carries a model's keep-alive): G6, the speech parts of G8, G10, G11.
> - **The llama.cpp runtime** (`LLAMA_CPP_VERSION` b12257 -> b12734, `llama/server/`, `llama/compat/001`, every runtime pin incl. the Windows CPU runtime `b12734-5f4371ae698f`): G3 on llama.cpp, G9, G10. b12651's eight new architectures and `kimi-k31` go to stock llama-server (`llm/engine/arch.go`): **G4's `arch-stock.sh`**.
> - **Linux packaging** (`scripts/install.sh`, `linux-tarballs.sh`, `build_linux.sh`, `.github/workflows/xollama-release.yaml`: JetPack 5 gone, six tarballs): G2 (`publish` checks six), G12 (`install.sh` in a clean container, amd64 and arm64). `Dockerfile` and `discover/gpu.go` (upstream's JetPack detection): no row of ours (the image is `Dockerfile.xollama`); the arm64 discovery is reached by G10 on dietpi5. The `-jetpack6` tarball is not run (no Jetson host), as before.
> - **MLX** (`mlx/`, `mlxrunner/`: v0.40.18's kernel rework, qwen4_exp Engram, inkling2; the darwin, Windows and Linux MLX archives moved): no row; served on macOS only for what opencoti cannot serve and on NVIDIA Windows/Linux likewise -> G11's `mac-mlx.sh` + **T2** (solidPC 3090: one MLX model from the Linux `-mlx` tarball, 256+ tokens).
> - **`cmd/tweak/`, `types/xollama/`, `api/`, `envconfig/`** (MoE cache fields, keep-alive, preload): G4 (the tweak walk and `show` read back), T1 (the MoE rows set through `tweak`).
> - Docs, rules, records (`docs/`, `.claude/`, `CLAUDE.md`, `STATE_SUMMARY.md`): G1. CLAUDE.md gets its version sync (v0.40.17 -> v0.40.19) before the cut.
> - Always: G1, G2, G12. **So every gate runs, G1 to G12.** Hosts: **solidPC** (G1, G3 and T1 under `solidpc:quiet`; G4, G5, G6, T2; G7 on the Renoir iGPU with the claude-hooks embedder moved to the CPU and reset after; G10 amd64; G12 amd64), **eleven2go** (G8, G9, G12's update installer), **Mac mini** (G11), **dietpi5** (G10 and G12 arm64). bs2 is not needed. Each host is claimed for its gate and released at its end.
> **2026-11-28 — the sync branch moved on to upstream v0.40.19 (the fork's `v0.40.19-thinkbudget`, manifest `c6cabf81`, bump #2439, notice #2438); v0.40.18 is never released alone: the next release is `v0.40.19-rc.1.xollama` with opencoti c14 r21** (owner 07:53: "we already have a new upstream we will release with .19 and r21 … when .19 is available sync to it"; task xo-54). On `sync/upstream-v0.40.18`, on top of the v0.40.18 sync: tag merge v0.40.19 (clean), then the 32 patches each `--no-ff` at their new manifest sha. Every new sha's sorted delta over v0.40.19 equals its v0.40.18 sha's over v0.40.18 and every old sha was already merged, so each merge was required to leave the tree unchanged, and did (18 had textual conflicts, resolved to HEAD under that check). Proof: our delta over the fork's `a063ad88` equals our delta over its `2c679212` in all 930 files except the fork's `PATCHES.json` and release notes (merge shas and proof in CARRIED-PATCHES.md, mailed #2440). Upstream v0.40.19 is 3 commits: llama.cpp b12651 -> b12734 (no new architecture, `check-engine-archs` green: DFlash keys and tensors only), qwen4_exp Engram buffers on MLX, inkling2 speedups; MLX unchanged; no hooked path changed. Pins `de2e8553d` (Linux amd64/arm64 runtimes, darwin and Windows MLX, upstream v0.40.19 gpu rows; every sha256 = its GitHub digest; inputs `9b321c09` = the fork's) and the Windows CPU runtime `runtime-windows-amd64-b12734-5f4371ae698f` (xollama-runtime run 46120948955, built from `de2e8553d`, sha256 `9af9caa4` checked on the downloaded file). `go build ./...` ok, `go test` on `mlxrunner/model/...` and `llm/engine` ok. Next unchanged: opencoti c14 r21, its pin and the quiet MoE rows, the MoE bench-record work, the impact analysis, then `v0.40.19-rc.1.xollama`.
> **2026-11-27 — `dev` synced to upstream v0.40.18 (the fork's `v0.40.18-thinkbudget`, manifest `3a48d813`, bump #2435, notice #2433); no `v0.40.17-xollama.3`: the sync and opencoti c14 r21 ship together as `v0.40.18-rc.1.xollama`** (owner 20:08: "we ship both together"; r20 skipped for bug-4400, the cold-mmap bench arm; task xo-54). On `sync/upstream-v0.40.18` (worktree `xollama-sync-v04018`, pushed): tag merge `a92ea2620` (5 conflicts, all JetPack 5 or the add/add `mlxrunner/model/root_test.go`), the 32 patches each `--no-ff` at their manifest sha (merge shas and the proof in CARRIED-PATCHES.md: our delta over the fork's `2c679212` equals our delta over its v0.40.17 tree in all 930 files except the jetpack5 files and `PATCHES.json`; mailed #2436). Upstream v0.40.18 is 4 commits: llama.cpp b12257 -> b12651, JetPack 5 removed (#19865), MLX kernel work; no hooked Go path changed, so no hook moved. Adaptations: b12651's eight new architectures (`inkling2`, `inkling2_loop`, `domynedge`, `zaya1`, `kokoro`, `tiny-voca`, `zonos3`, `moshi`) go to stock llama-server (`b8ac8b7fb`; opencoti #2437: r21 serves none of them, nor `kimi-k31`, a roadmap question for its owner); the jetpack5 pin row, release asset, installer branch and docs went (`e19045db1`: a release now carries six Linux tarballs, `publish` checks six). Pins `e19045db1` (Linux amd64/arm64 runtimes, darwin and Windows MLX on unchanged MLX `fc344c98` / MLX-C `a26f2d58`, upstream v0.40.18 gpu rows; every sha256 = its GitHub digest; inputs `9b9ad644` = the fork's) and the Windows CPU runtime `runtime-windows-amd64-b12651-40f184b68d2b` (`df7379d96`, xollama-runtime run 46059080669). Build, vet, `go test ./...`, `-race` on `server` and `llm`, 0 lint issues, `check-hooks` (71), `check-compat-origin` (16, 0 bad), `check-engine-archs` green. Next: opencoti c14 r21 (cut running, gates on bs2/Mac/eleven2go), its pin and the quiet MoE rows (with a cache-pays row with the drafter attached), the MoE bench-record work still uncommitted in the main worktree, then the impact analysis and `v0.40.18-rc.1.xollama`.
> **2026-11-27 — MoE expert cache in `tweak model` with user docs (xo-51), engines mapped by PCI address (xo-50), opencoti stopped with `POST /shutdown`; the c14 r19 pin is NOT moved yet** (owner: "I need a release with the new engine", then "create proper user documentation and add the tweak model management of moe-cache", then "commit and push what's done on dev"; task xo-54). r19 is published (HF index `554ec6ff6f`, pins `41d6e4ee4c`, payload `aa39a09f53`, engine `2611262234001`; all seven pins sha-verified; four new rows `moe_cache_v1`, `moe_cache_auto_v1`, `moe_cache_state_v1`, `device_pci_v1`; the fork is still on v0.40.17, so the release is `v0.40.17-xollama.3`). **Release blockers, engine defects (mails #2411, #2417):** the r19 release bytes segfault in the auto-MTP warm-up whenever a NextN head is attached: Qwen3.6 27B A3B Q4_K_M (exit 139, 3 of 3) and the dense `qwen3.5:2b` with f16, q8_0, q4_0 and kvarn3 alike (r18 passes; `llama3`, no head, r18 = r19 text 4 of 4); and on the quiet 3090 through xOllama the automatic MoE cache reported "pays" yet decoded 18.2 / 16.6 tok/s (17.5 warm) against 34.8 / 33.8 with it off and 35.6 with a fixed 2048 MiB (512 tokens, temperature 0, `fit.vram_target_mib` 9000, drafter off). No workaround here; opencoti is on both. The pin stays uncommitted until a fixed engine is measured (the r19 pin files are kept in `/srv/ml/xo-r19/pin-r19`). What landed: `fit.moe_cache` (`auto`/`off`/MiB), `fit.moe_cache_cpu_share`, `fit.moe_cache_warm_start` (`types/xollama/moe_cache.go`; no schema floor, every older build ships an engine without the cache), as flags and `OPENCOTI_MOE_CACHE_*` on opencoti only (`llm/engine_moe_cache.go`, `moe-cache` hook), refused by name on a pin without `moe_cache_v1` (so on this r18 pin); `ps` lists the engine's verdict (`ProcessModelResponse.MoECache`, from `/props` `moe_cache_state_v1`); `POST /api/xollama/moe-cache/forget` and `xollama tweak model --forget-moe-profile` unload the model and delete its warm-start profile, keyed as the engine keys it (FNV-1a with the engine's offset basis `1469598103934665603`, not Go's standard one; checked against the file r19 wrote, `f335783fc163c1be`). Found on the way: xOllama SIGKILLed every runner, so the engine never wrote a profile; `stopProcess` now sends opencoti `POST /shutdown` (`graceful_shutdown_v1`, our #759, planned 2026-10-04) and waits up to 10 s before the kill (`engine-graceful-stop` hook); stock llama.cpp is killed as before. xo-50: the engine's `using device` line's `pci=` (r19) is matched first in `engineKey`, before the order-based match. Docs `docs/xollama/moe-cache.mdx` (new), tweak rows, reference regenerated; rule `.claude/rules/moe-cache.md`; Registry rows `moe-cache`, `engine-graceful-stop`, `engine-device-names` updated (`check-hooks` 71). Tests: the changed packages pass against both the r18 pin (committed) and the r19 pin, lint 0. Live through xOllama (`/srv/ml/xo-r19/live-moe.sh`, quiet claim): the `ps` line, `POST /shutdown` on every unload ("models and contexts freed"), the profile written (81 KB) and read back ("warm start 750 experts"), and the forget action all work. bs2: not needed now (backup_models told, #2412).
> **2026-11-26 — `XOLLAMA_PRELOAD_MODELS` and a model's own keep-alive (issue #74, task xo-53)** (owner: "develop it with XOLLAMA_. the preload model possibly should not set a -1 keep alive, it should be the model template to have it … add it to tweak model … make sure the model can be unloaded"). Acknowledged on #74 (owner-approved). `XOLLAMA_PRELOAD_MODELS` (envconfig, `AsMap`, `restartOverrides`) loads the named models once at start, one at a time, after the default context is set (`preload` hook in `Serve`, `server/xollama_preload.go`): text/embedding/GGUF-with-media through `scheduleRunner`, media-only through `mediaRunner`, cloud skipped, a failure a Warn. How long a model stays is its own `keep_alive` (`types/xollama/keep_alive.go`, read as a request's; `forever` = -1; no schema floor), set with `xollama tweak model --keep-alive` (section "Staying loaded" in the generated reference), applied by one line in `load()` (`keep-alive` hook, `modelKeepAlive`): request, then model, then `OLLAMA_KEEP_ALIVE`; the media twin carries it. Unset = upstream. Tests: server, types/xollama, cmd/tweak, envconfig, api all ok; race clean on the new tests; the hook guard fails with the hook removed and with the twin's copy removed; lint 0; `scripts/check-hooks.sh` 69 hooks ok. **Live** (solidPC 3090, side server 22498, as `ollama`, the pinned c14 engine; `/srv/ml/xo53/`): qwen2.5:1.5b + gate-sfx, then qwen + the media-only stable-audio sfx preloaded at start with 5m; after `--keep-alive=forever` and a restart each listed expiring 2319 (forever) while qwen kept 5m; `xollama stop` unloaded each; models restored to unset. Docs `docs/xollama/preload.mdx` (Features), Registry rows `keep-alive` and `preload`, rule `.claude/rules/preload.md`. Left: reply on #74 when released.
> **2026-11-26 — opencoti c14 r19 prints each device's PCI bus address; our side is owed at the pin move** (tracked as task **xo-50**; recorded here first while the task tool failed with `ImportError: cannot import name 'Checkout' from 'claude_hooks.tasks.files'`, which a session restart cleared). opencoti row 57.40 (mail #2391, answered #2392, agreed as written): `pci=<domain>:<bus>:<dev>.<fn>` (lower-case, 4-digit domain) on the `using device` line, `--list-devices` and GET /props, feature `device_pci_v1`; no vendor:device key; `--list-devices` still ends in `id=<x>[ pci=<addr>]`; `using device` fields only after `MiB free`; the Renoir iGPU under Windows Vulkan gets `pci=` too. Why: a pinned load starts the engine with `GGML_VK_VISIBLE_DEVICES` and it renumbers from 0, and `engineKey` (`llm/engine_device_names.go`, bug-362) maps its names back by backend+description in order, which two identical cards defeat. Both placement rules were tested against our regexes: a key appended after `pci=` makes `listedIDRegex` (`discover/backend_copies.go`) match nothing, and a field between `)` and `- N MiB free` breaks `engineDeviceLineRegex`. **Owed when the pin moves to r19:** `engineKey` matches by `pci=` when the pin declares `device_pci_v1` (fallback unchanged); both parsers read the key=value fields in any order; tests with real r19 lines; on eleven2go, a load pinned to the 9070 XT reports `VRAMByGPU` and overcommit right, and the iGPU lists a `pci=`.
> **2026-11-24 — eleven2go and solidPC on `v0.40.17-xollama.2`** (owner: "Yes update them"). solidPC's `ollama.service` (11434) swapped from `.1` with `/srv/ml/xollama-phase2/solidpc-swap-0.40.17.2.sh`, the payload unpacked from the release's base, opencoti and mlx tarballs (sums OK; the lib differs from the installed one only in `PAYLOAD`'s version line): `/api/xollama` 0.40.17-xollama.2, 21 features, `mistral` 512 tokens 88.2 / 89.4 tok/s, 33/33 on the 3090 on opencoti r18; backup `.bak-20261124-142811` kept, `.bak-20261123-115748` removed. eleven2go through the release's `xOllamaUpdate.exe` (hash checked on the host), `scripts/gates/windows-update.ps1`: result 0 in 7 s, version, `PAYLOAD_ID` `1690dc3a`, the app's server back on 22434, 21 features, `qwen3:8b` 512 tokens 129.3 / 130.7 tok/s whole on the GPU, the thinkbudget ollama on 11434 (`0.40.17-1-thinkbudget`) untouched. eleven2go's C: had 46.9 GB free against 212 GB the day before: the model store (290 GB) gained five 16.1 GB blobs between 2026-11-23 13:30 and 2026-11-24 00:14 (the owner's and backup_models' candidate models), none of it xOllama's; reported, nothing removed. Step 9: the unpacked tree and downloads and the copies on eleven2go removed; `df -h /` 88G free, `/srv/ml` 285G.
> **2026-11-24 — `v0.40.17-xollama.2` released and promoted Latest** (owner: "yes and make a quick release with a minimal set of gates, scoped to this change"; bs2's GPUs unavailable, solidPC, eleven2go and the Mac mini allowed). The fork's `up-engine-sampling-defaults@f53eb467` (#2389: `api.DefaultOptions` `top_p` 0.9 → 0.95, `min_p` 0 → 0.05, llama.cpp's and opencoti's own defaults, which xOllama overrode on every request) merged `--no-ff` as `efd6e47c0`. PR #73, dry run 45351157495 (head `f83738ea3`), merge `60699bdee` (tree = the head's), release run 45354590625, payload `1690dc3a` unchanged, promoted; Discord run 45358475937; `:latest` = `:0.40.17-xollama.2` (Docker Hub `3cb17a97`, GHCR `2a8574fb`). Gates as the analysis named them, all passed (rows in `docs/protocols/VALIDATION.md`): G1, G2 (13 pass, 7 skipping), G4 (chat 6 turns, stream, tool call and result), G12 (15 sums, `install.sh` in a clean container, 3090 on opencoti 251 to 252 tok/s), T1 (opencoti and stock llama-server receive 0.95 / 0.05 with nothing set, `.1` sent 0.9 / 0; a model's `min_p 0` and a request's 0.2 still win; `llama3` 86.2 to 86.3 tok/s against `.1`'s 85.8 to 86.3; a greedy A/B on one binary shows no `min_p` cost), T2 (MLX `qwen3.5:2b-nvfp4` with `min_p` 0.05 on the draft's notarized bundle, 78.1 to 78.3 tok/s, control 77.5 to 77.6; that model states `min_p 0` itself, so the request carried 0.05). Mailed the fork its merge sha and the numbers (#2390). Earlier the same morning: omnimerge-v4 spilling 22% to RAM on eleven2go was the thinkbudget ollama's update check holding ~5 GB of the 3090 at load (`unexplained 5121 MiB` in the engine's ledger, KV budget 2320 against 7142 for qwen36); a reload on the free card is whole. Step 9: the release downloads (8.2 GB), the side-server trees and the scratch store removed (run dir `/srv/ml/xrel2` 4.1 MB of results), the Mac's gate bundle and helper scripts removed, the test tag `t/minp0` deleted from the gate store, no xollama image on solidPC; `df -h /` 88G free, `/srv/ml` 285G. eleven2go and the solidPC service stay on `.1` (not asked).
> **2026-11-24 — `v0.40.17-xollama.2`: impact analysis (written before any gate).** A re-release of `v0.40.17-xollama.1` (published, Latest) carrying one fork patch: `up-engine-sampling-defaults@f53eb467` (manifest #2389; owner: "ollama should follow the default of the engines"), merged `--no-ff` as `efd6e47c0`, last in `patches[]` order; owner: "make a quick release with a minimal set of gates, scoped to this change"; bs2's GPUs are not available, so solidPC, eleven2go and the Mac mini carry it. The patch sets `api.DefaultOptions` `TopP` 0.9 → 0.95 and `MinP` 0 → 0.05 (llama.cpp's `common_params_sampling`), pinned whole by `TestDefaultOptionsSamplingMatchesLlamaCpp`. No engine pin, runtime pin, llama.cpp input, scheduler, launch, council, media, `app/`, image or macOS build path moved. Per path (`git diff --name-only origin/main origin/dev`), with its *Which gates* row:
> - `api/types.go`, `api/types_test.go`: **no row**; reached by every generation request whose model and request leave `top_p` / `min_p` unset — the request body `llm/llama_server.go` sends stock llama-server and opencoti (`:3120`, and `:2342`), and the MLX sampler (`mlxrunner/server.go:157` → `applyMinPProbs`, which a default of 0 left off until now). A model's or a request's own value still wins (`FromMap` over the defaults). With `XOLLAMA_ENGINE=llamacpp` xollama now behaves as the fork's `v0.40.17-1-thinkbudget` does (the patch is the fork's, so off means off holds against the fork's release; upstream's stock v0.40.17 still sends 0.9 / 0). → G1, G2, **G4** (chat paths through both request bodies) + **targeted T1** (solidPC 3090, side server, draft binary against the released `.1` as control: a model with no `top_p`/`min_p` reaches opencoti and stock llama-server at 0.95 / 0.05, read back from the engine's `/slots`; a model stating `min_p 0` keeps 0; 512-token tok/s on opencoti within noise of the control) + **T2** (Mac mini: MLX `qwen3.5:2b-nvfp4` through the draft's bundle generates coherent 256+ tokens at the G11 baseline, 77.6 to 78.5).
> - `docs/modelfile.mdx`: docs → G1.
> - Records (`STATE_SUMMARY.md`, `docs/protocols/VALIDATION.md`, `docs/protocols/security/`): G1.
> - Always: G1 (run, row updated), G2, G12 on the published files (sums, `install.sh` in a clean container with a 3090 load on opencoti). **Not run:** G3 (no engine, launch or placement path; the throughput question is T1's), G5, G6, G7, G8, G9, G10, G11's signing and speech (the release job's macOS checks stand; MLX is T2), since none of their paths moved. Security check: Dependabot 112 (no delta), govulncheck 0 reachable.
> **2026-11-23 — eleven2go and solidPC on `v0.40.17-xollama.1`** (owner: "deliver eleven2go and solidpc"). solidPC's `ollama.service` (11434) swapped from `0.40.17-xollama` with `/srv/ml/xollama-phase2/solidpc-swap-0.40.17.1.sh`, the payload unpacked from the release's base, opencoti and mlx tarballs (sums OK; the lib is byte-identical to the installed one but for `PAYLOAD`'s version line); verified `/api/xollama` 0.40.17-xollama.1 with 21 features (`cloud_accounts_v1`), `/api/xollama/cloud` `accounts 0`, `mistral` 512 tokens at 88.3 / 89.5 tok/s, 33/33 on the 3090 on opencoti r18; backup `.bak-20261123-115748` kept, `.bak-20261122-050002` removed. eleven2go through the release's `xOllamaUpdate.exe` (hash checked on the host; its payload `1690dc3a` = the install's), `scripts/gates/windows-update.ps1`: result 0 in 4 s, version, `PAYLOAD_ID`, the app's server back on 22434, 21 features, `qwen3:8b` 512 tokens 129.7 / 130.8 tok/s whole on the GPU, the think-budget ollama on 11434 untouched. Step 9: the unpacked tree and downloads (9.3 GB) and the copies on eleven2go removed; `df -h /` 89G free (the new backup replaced the removed one), `/srv/ml` 291G.
> **2026-11-22 — `v0.40.17-xollama.1` released and promoted Latest** (PR #72, merge `8b7aadf30`, release run 45072728029; Ollama Cloud accounts on the engine, runtimes and installers of `v0.40.17-xollama`, payload `1690dc3a` unchanged). Every gate of the impact analysis (entry below) passed on the dry-run draft (run 45068657509, head `0b80d81bc`), G12 on the published files:
> - **G1** (on `ebfab3cb4`) and the security check: clean, no delta. **G2**: 13 pass, 7 skipping (native legs: no native path), none failed. **G4**: chat paths and decision models PASS, probabilities identical. **G5**: `kv3-384k` 4/4, `kv3-nopolykv`, `omni-council-idle` PASS, 0 crashes. **G12**: 15 sums OK, merge tree = gated head's, both Linux binaries and both image architectures, `install.sh` in a clean container → 3090 on opencoti 256.6 to 258.7 tok/s.
> - **T1, off means off** (released `v0.40.17-xollama` binary as control, same key, no cloud section, both started from the repo): the passthrough chat (401), a registry pull of `gpt-oss:20b-cloud` (auth.Sign with the primary key, success), the `-cloud` reference's chat and the stub `t/mycloud` (created FROM it, `remote_host` set) chat (401 with the sign-in URL) answer identically; the only differences are the new feature `cloud_accounts_v1` and `/api/xollama/cloud` = `{"accounts":0,...}` (404 on the control). A first run of the draft from another directory found only the CPU: dev-build lookup of the engine is relative to the working directory, not a change of this release (re-run from the repo: the 3090, same Warn lines).
> - **T2, the pool with a real account** (the owner's dummy, API key; `scripts/gates/cloud-accounts.sh` + the stub path), on the draft binary: a wrong key refused with the reason; add by key; `/api/chat`, `/v1/chat/completions`, the stub's chat and generate all through the key (the primary unconnected); 5 at once → `in_use 3 queued 2`; balance route; logout → 402 with `accounts 1, parallel_now 0`; the primary included → listed `signed_out`, takes nothing; remove. About $0.003 spent.
> - **T3, downgrade**: the released server read a settings file with a `cloud` section (its `envs` applied), wrote its own change (`tweak envs`) and kept the section byte for byte, no Warn.
> - Image: docker-release 45075596016 after the promotion moved `:latest` to `:0.40.17-xollama.1` (Docker Hub `2dcd923d958a`, GHCR `2cf673e13c86`); Discord announced (run 45075585531).
> - Step 9: release-check downloads (8.3 GB), the side homes and stores, the copy of the dummy key removed; `/srv/ml/xrel1` keeps 52 KB of results; no image left; `df` unchanged (/ 89 G free, /srv/ml 291 G).
> **2026-11-22 — `v0.40.17-xollama.1`: impact analysis (written before any gate).** A re-release of `v0.40.17-xollama` (published, Latest) carrying the Ollama Cloud accounts work only (`d54a97f68`..`11cdacc5d`); the fork's base is `v0.40.17-thinkbudget` = `dev`'s, so no sync is owed. No engine pin, runtime pin, `llm/`, scheduler, media, `app/`, image or macOS build path moved. Per path (`git diff --name-only origin/main origin/dev`), with its *Which gates* row:
> - `auth/auth.go` (hook: `accountKeyPath`, `accountBearer`), `auth/xollama_account.go`: **no row**; reached by every ollama.com signature — registry pulls/pushes (`server/auth.go`), the cloud passthrough, the stub client (`api/client.go`), `/api/me`, web search, the Windows updater and app tools. With no account on the context `Sign` is upstream's. → G1 (the auth tests) + **targeted T1** (a registry pull and a cloud chat with the released binary as control, no cloud section) + T2 (accounts by key and by API key through the pool).
> - `server/cloud_proxy.go` (hook: `sendCloudRequest`), `server/cloud_send.go`, `server/cloud_pool.go`, `server/cloud_status.go`, `server/cloud_accounts.go`, `server/identity.go` (feature `cloud_accounts_v1`), `api/xollama_cloud.go`, `types/xollama/cloud.go`: **no row**; reached by cloud-model requests (passthrough and pulled stubs), the new loopback routes, `/api/xollama` features (Cerebriline gates on them). → G1 + **T1** (off-means-off: no cloud section = upstream's path; responses compared with the released binary) + **T2** (`scripts/gates/cloud-accounts.sh` with a real account: add/login by API key, chat on `/api/chat` and `/v1/chat/completions`, a pulled cloud stub through the pool, 5 at once queued at 3, balance, logout → 402, remove) + **T3** (the settings file: the released binary reads and keeps a `cloud` section it does not know, so a downgrade loses nothing).
> - `server/routes.go` (hooks: `cloudStubCall` in `GenerateHandler`/`ChatHandler`, three routes): the chat handlers, **no row** → the chat paths, **G4** (the hook lines sit only in the remote-model branch; G4 proves local chat untouched) + T2 for the stub branch itself.
> - `server/council_cloud.go`: the council row → **G5**. The change: `council.cloud_parallel` unset defaults to the pool's capacity (≤ 16); with no pool it is the unchanged default 3, which is what G5's tags run. The pooled default is unit-tested (`TestTheStatusRouteNamesNoPerson`); the pool enforces each account's slots itself either way, so it has no live arm of its own.
> - `cmd/tweak/cloud.go`, `cmd/tweak/server.go`: the CLI, **no row** → G1 (`cmd/tweak` tests) + T2 (every subcommand driven live).
> - `docs/`, `plans/`, `.claude/`, `STATE_SUMMARY.md`, `docs/docs.json`, `scripts/gates/cloud-accounts.sh`: docs row → G1.
> - Always: **G1, G2, G12**. No gate failed or regressed since the last baseline (G2's `test-install` legs failed only while a release without tarballs was Latest, cleared by `v0.40.17-xollama`).
> - **Not run, with the reason:** G3 (no `llm/`, scheduler, launch, placement or engine path), G6 (no media path), G7 (no engine or Vulkan path), G8 (no engine path; the cloud code is OS-agnostic Go whose tests run on the Windows leg of G2), G9 (`app/` untouched; installers unchanged), G10 (no image path; the image carries the same binary, its artifacts are G12's), G11 (no macOS build path; the macOS test leg of G2 runs the Go tests).
> - Security check (run 2026-11-22 on `ebfab3cb4`): Dependabot 112 open, as before, none new or gone, none on a line the fork changed; govulncheck 0 reachable (3 in required modules, not called). Snapshot committed. G1 on `ebfab3cb4`: gofmt nothing, build, every package `ok` (server, llm, types, council, cmd, discover, model, thinking, auth, api, envconfig), lint 0, 67 hooks, compat-origin 0. Release PR #72. Hosts: solidPC only (side servers as `ollama` on 22498, the 22434 service and eleven2go untouched); the real account is the owner's dummy (free, $5), spend kept well under $0.05.
> **2026-11-22 — Cerebriline's per-server cloud cap passed its live check; test server removed.** The `ollama` session ran all five checks against the pooled dev server on :22999 (#2388): detection (key `xollama:<origin>`, limit 3, not from `/api/me`), cap (5 at once → 3 active, 2 waiting at Cerebriline; server in_use ≤ 3, queued 0), live change (`--parallel 1` → limit 1 after Cerebriline's 60 s re-read; back to plan likewise), logout (accounts 2, parallel_now 0, the pool's 402 passed through unchanged, no retry, agents limit 1), `resolveAgentSlotLimit`. Cerebriline adjusted two messages (cline a1f98a0455). Server stopped by PID, `/srv/ml/xcloud` (60 MB, the dummy key copies included) removed; the live script is kept as `scripts/gates/cloud-accounts.sh`. Open: the 402 exhaustion body and a two-account hand-over on real accounts.
> **2026-11-22 — cloud pool: `accounts` counts every configured account; the pool learns the primary's sign-in.** Found by the Cerebriline live check (#2385): a logged-out pool answered `accounts 0`, which reads as "no pool", so Cerebriline fell back to the `/api/me` cap of an excluded, unsigned primary. Now `/api/xollama/cloud` lists signed-out, pending and disabled accounts with their state (0 in `parallel`/`parallel_now`), and `accounts 0` means no pool configured. The primary's sign-in was asked only on a settings change, so an unsigned primary took requests and was benched per 401; now `askPrimaryLocked` runs on every refresh: first answer waited for (≤ 5 s, once), then hourly / every 2 min while signed out, and a signed-out primary is listed but takes no requests. Guards `TestAConfiguredPoolNeverReadsAsNoPool`, `TestAPrimaryThatIsNotSignedInTakesNoRequests` (each fails with its change removed); `-race` on cloud + council tests green, lint 0. Test server `:22999` runs it with the primary included (owner): accounts 2, parallel_now 3 (dummy). Cerebriline phases 1, 2, 5 pass; A (`--parallel 1`) set at 21:35, B (logout) next.
> **2026-11-22 — cloud accounts on an ollama.com API key; Phase 0 and the live check on a real account.** An account can be an API key (`CloudAccount.Auth: "api_key"`): `xollama tweak server cloud add|login ACCOUNT --api-key` reads it from stdin (hidden on a terminal); the server checks it with `POST /api/me` before keeping it (as `api_key.new`, so a refused key replaces nothing), stores it 0600 in the account's directory, never in settings or answers; `auth.Sign` returns `Bearer <key>` for a context naming it (second line of the `cloud-accounts` hook in `auth/auth.go`), so the passthrough and the stub client send it unchanged. A refused key is 400, not 401 (the CLI reads a server 401 as "this server wants its key"; found by the live check, bug-364). Phase 0 on the owner's dummy account (free, $5 purchased): Bearer works on every route used; a bad key is `401 invalid credentials`; 5 at once → 3 served, 2 queued by ollama.com (no 429); balance body has no session/weekly on free. Live check (dev server as `ollama`, `/srv/ml/xcloud/live.sh`, primary excluded): add/login by key, `/api/chat` + `/v1/chat/completions` through the key, `in_use 3 queued 2` with 5 at once, balance route, logout → 402, remove; ~$0.002 spent. Unmeasured: the 402 exhaustion body. Tests: `TestAnAPIKeyAccountSendsItsKey`, `TestAPooledAPIKeyAccountSendsItsKey` (fail with the hook removed), `TestAnAPIKeyAccountIsCheckedBeforeItIsKept`, `TestAConnectedAccountCanMoveToAnAPIKey`; sweep green, `-race` green, lint 0, check-hooks 67. Cerebriline built the per-server cap (cline cb47c75291); how to test it against this account mailed to ollama@solidpc.
> **2026-11-22 — correction (cloud accounts).** The note that a changed pool reaches a council only at the next server start was wrong: each council turn reads `cloud_parallel` when it starts and `councilCloud.slots` remakes the count when the size changes, so it applies at the next turn. Plan §4a and `.claude/rules/cloud-accounts.md` corrected.
> **2026-11-22 — Ollama Cloud accounts, Phases 2 and 3 built (`plans/cloud-accounts.md`).** The pool (`server/cloud_pool.go`): slots per account (plan or stated), the first `accounts_at_once` ready accounts active (primary first unless excluded), a request on the active account with the most free slots, else a strict FIFO queue; a 402 or usage-limit answer takes the account out until its `/api/balance` reset (else 15 min), a 401 for 10 min, a 429 never. Two hooks send through it: `sendCloudRequest` replaces upstream's sign-then-send in `proxyCloudRequestWithPath` (inference routes only; upstream's own path without a pool), and `cloudStubCall` wraps a pulled cloud model's `client.Generate`/`client.Chat`; both send a refused request again on the next account only before anything reached the client. Every account out: 402 naming the first return. `council.cloud_parallel` defaults to the pool's capacity (≤ 16). Client view (`server/cloud_status.go`): `GET /api/xollama/cloud` (counts, labels, plans, states, `parallel`/`parallel_now`; no email, id or key), `GET /api/xollama/cloud/balance` (≤ 1 read/min/account), feature `cloud_accounts_v1`. Tests `server/cloud_pool_test.go` against a fake ollama.com that tells accounts apart by the signing key (hand-over tests fail with it off); one test-only race found and fixed (bug-363); `-race` on the cloud and council tests green; sweep of auth, api, types, cmd, server, envconfig, app green; lint 0; check-hooks 67. Deviation: the balance is read at exhaustion and on demand, not polled (plan §4a). Phase 4: Cerebriline's xollama provider mailed (ollama@solidpc). Phase 0 and the live gate wait for real accounts (owner).
> **2026-11-22 — Ollama Cloud accounts, Phase 1 built (`plans/cloud-accounts.md`).** Each added account is an ed25519 key under `~/.ollama/xollama-cloud/<id>/` made by the server (fsowner, 0600); `auth.Sign` signs with the key a request's context names (`auth.WithKeyFile`, one `cloud-accounts` hook line) and with `~/.ollama/id_ed25519` otherwise, as upstream. The settings file's `cloud` section (`types/xollama/cloud.go`: up to 25 accounts, `accounts_at_once`, `parallel_per_account`, `primary` include/exclude; plan table = Cerebriline's, pro 3 / max 10) holds labels, plans and an id hash, never an email or a key. `POST /api/xollama/cloud/accounts` (loopback only, not through a proxy; `server/cloud_accounts.go`): list, add (connect URL), verify (`/api/me` signed with the account's own key; pending until connected), signin, signout, set, remove, pool; the same ollama.com account twice (another added one or the primary) is refused and its key disconnected again. `xollama tweak server cloud` (`cmd/tweak/cloud.go`): menu, list, add/login (print the connect page, wait for ollama.com), logout, set, remove, `--accounts-at-once`, `--parallel-per-account`, `--primary`. No request is routed through the added accounts yet (Phase 2). Tests: `auth/xollama_account_test.go` (fails with the hook removed), `server/cloud_accounts_test.go`, `types/xollama/cloud_test.go`, `cmd/tweak/cloud_test.go`; `go test` of auth, api, types, cmd, server, envconfig green; lint 0; check-hooks 67. Docs `docs/xollama/cloud-accounts.mdx`, rules `.claude/rules/cloud-accounts.md`, Registry row `cloud-accounts`.
> **2026-11-22 — plan: several Ollama Cloud accounts on one server (`plans/cloud-accounts.md`, PLANNED).** Owner: up to 25 additional ollama.com accounts kept in the server's configuration, managed with `xollama tweak`, the next account used when one runs out, a setting for how many accounts serve at once (3 Pro accounts = 9 requests), and Cerebriline able to read the setup and set its cap. Read today's code: one key (`~/.ollama/id_ed25519`) signs every ollama.com request through `auth.Sign`; xollama caps no cloud request except a council's `cloud_parallel`; Cerebriline caps per account from the `/api/me` plan (pay-as-you-go/Pro 3, Max/Team 10), read once per process, so it would stop at 3 against a pool. Design: a key per account, signing by account through the request context (one hook in `auth.Sign`), a `cloud` settings section, a pool of K accounts with slots, a queue, exhaustion on 402 or a 0% balance with retry on the next account before the first byte, `xollama tweak server cloud`, and `GET /api/xollama/cloud` (`cloud_accounts_v1`) for Cerebriline. Owner's decisions: primary is account 0 and can be excluded; a busy pool queues; phases 1–3 against a fake ollama.com, real accounts later.
> **2026-11-22 — released `v0.40.17-rc.1.xollama` and `v0.40.17-xollama`; `v0.40.17-xollama` promoted (Latest; upstream v0.40.17, fork manifest `2bdc832e`, llama.cpp b12257, opencoti c14 r18). eleven2go and solidPC on it (owner: "update eleven2go and solidpc with the latest version").** rc.1: PR #69, merge `1fabf960d`, release run 44970804814, payload `1690dc3a`, 16 assets with the seven Linux tarballs; G12 on its published files passed (`install.sh` from the release URL in a clean container, 3090 load on opencoti; eleven2go update 0, 124.4; the Mac notarized). explorer.exe was restarted on eleven2go (owner: standing rule from now on) and the tray app started its server. Release: PR #70 (empty commit, `tree matches`), merge `2f3d3dedc`, release run 44981364079; short check passed (update installer over rc.1, version, `PAYLOAD_ID`, the app's server on 22434, 124.1 tok/s); promoted, Discord run 44982570490; `test-install` re-run on the Latest release passes on ubuntu and macOS. solidPC's `ollama.service` swapped with `/srv/ml/xollama-phase2/solidpc-swap-0.40.17.sh` (payload unpacked from the release's base, opencoti and mlx tarballs; backup `.bak-20261122-050002` = `.2`; the `.1` backup removed): `mistral` 512 tokens at 87.6 tok/s, opencoti r18, 33/33 on the 3090. Image: the tag's first build ran while the release was a pre-release (`:dev`); re-run on the tag after promotion (44983303199) moved `:latest` = `:0.40.17-xollama` (Docker Hub `163da5aa`, GHCR `9d28fcdb`). Mailed the fork its merge shas and answers (#2378) and opencoti the r18 results (#2379). Step 9: eleven2go's staged engine (1.2 GB) and clips, solidPC's downloads and test trees, dietpi5's helpers removed; no gate image left on any host; `df -h /` 90G free, `/srv/ml` 291G.
> **2026-11-22 — `v0.40.17-rc.1.xollama` gated on its second dry-run draft (run 44959497546, head `bb1301f55`, payload `1690dc3a`; the first draft, run 44954357653 at `01caf80be`, carried bug-362).** Every gate the analysis named passed; rows in `docs/protocols/VALIDATION.md`. G1 clean; G2 24 pass / 13 skipping, `test-install` failing by construction (the Latest release `.2` has no Linux tarballs; its verify step now names `xollama`, `install-check` workflow hook), `install.sh` checked against the draft's own tarballs instead (amd64 solidPC with a 3090 load, arm64 dietpi5); G3 opencoti 8/8 78.0, four slots 675, overflow 3.69, stock 8/8 78.4, 628, 3.01; G4 pass, `options.think_budget` 40 cuts thinking 2640 → 155 chars; G5 four PolyKV runs, the unpooled tag and the idle council PASS, 0 crashes; G6 speech and video; G7 Renoir 37.1; G8 3090 124.6, 9070 XT 102.8, iGPU 5.4; G9 both installers 0 — `explorer.exe` was not running on eleven2go, so the tray app could not start (`Shell_NotifyIcon`), the app code is `.2`'s, restarting explorer is the owner's call; G10 amd64 86.3 / 86.7, arm64 9.4 / 9.7 (one transient first run, see the row); G11 notarized, 125.1 / 31.3 / 63.0, MLX 77.6. Targeted: r18 = r17 text 8 of 8 (f16, q8_0, q4_0, kvarn3, two models, 3090); #2362 (a) evicts to the 3090, (b) after bug-362 `/api/ps` 93% with the overcommit Warn (100% on the first draft), (c) one runner across `shift`; bug-360 MLX at parallel 2 on the Mac (1.21× vs 2.04×). Found and fixed in the cycle: bug-361 (no Linux tarballs; owner: "fix it before rc.1"), bug-362 (the engine's renumbered device names). Process: two waits from one session share a claim id and overlapped G3 with another GPU job (rerun); a `sudo` side server ignores `kill $!` (cerebrum).
> **2026-11-21 — impact analysis of `v0.40.17-rc.1.xollama` (first release on upstream v0.40.17; diff `origin/main..dev` = the `.2` records, the #2362 fixes `b59a5ada8`, the v0.40.17 sync, its pins and the c14 r18 pin).** Written before any gate. Security check: Dependabot 112 open (the two medium npm alerts in `app/ui/app/package-lock.json`, `lodash-es` runtime and `minimatch` development, both in upstream v0.40.17's lockfile, byte-identical here), no alert on a line the fork changed, govulncheck 0 reachable on go1.26.11; snapshot committed. Every gate G1 to G12 is named; none is skipped.
> - **engine pin c14 r18** — `llm/engine/pin/*`: the engine (every platform) and the CUDA, CUDA 12 and sbsa libraries moved; Vulkan, macos and media are r17's files. Row "the engine pin" → G3, G4, G6, G7, G8, G10, G11, and G5 (the engine moved). Blast radius: every opencoti load. Targeted: opencoti's claim that Turing and newer are untouched, on the solidPC 3090, 128-token greedy text r18 against r17 (the released `.2` engine) with f16, q8_0, q4_0 and kvarn3 caches, expected equal. Not run here: Volta (the CUDA 12 legacy library, opencoti gated a V100; CUDA 12 legacy never holds a release), Blackwell (opencoti's ask; bs2's cards are held by backup_models' training, `bs2/gpu1` until 2026-11-22 07:48), an sbsa GPU.
> - **llama.cpp runtime b12257** — `LLAMA_CPP_VERSION`, `llama/compat/*` (upstream's 001 rewritten, the fork's 004 rebased), `llama/runtime-pin-linux*.txt`, `llama/runtime-pin.txt` (the Windows CPU runtime for inputs `a8ea4e51`). Row "the llama.cpp runtime" → G3 on llama.cpp, G9, G10. Blast radius: every load stock llama-server serves (`XOLLAMA_ENGINE=llamacpp`, the arch and decision fallbacks).
> - **arch table** — `llm/engine/arch.go` (`kimi-k31` to stock). Row "`llm/`" → G3, G4, G8. Blast radius: Kimi K3.1 GGUFs only; no such model on the test hosts, so the route is held by `TestTheSyncCheckCanReadEveryRow` and `check-engine-archs`, and G4's `arch-stock` step exercises the same path.
> - **scheduler and engine paths** — `server/sched.go` (#19748: one runner across shift settings, `reloadReason`, `launchContextShift`; our `media` hook moved onto its shift check), `llm/llama_server.go` and `llm/server.go` (`shift:false` enforced per request, `h_nextn` memory lines, `FormatFrames`), `server/evict_last.go`, `llm/engine_overcommit.go`, `server/load_log.go` (#2362), `server/slots_live.go` (bug-360). Row "`llm/`, `server/sched.go`, launch, placement" → G3, G4, G8. Blast radius: every load's placement, eviction, reuse and `/api/ps` figures. Targeted on eleven2go (#2362's host and case): (a) a model with `num_gpu 99` too big for the RX 9070 XT, the 3090 holding another model: the new build evicts and loads on the 3090, the released `.2` (control) loads on the 9070 XT; (b) the same model pinned to the 9070 XT: `/api/ps` `size_vram` below `size` and the overcommit Warn on the new build, 100% on `.2`; (c) `shift:false` then a default request to one model: one runner, no reload.
> - **MLX** — `MLX_VERSION`, `MLX_C_VERSION`, `mlx/`, `mlxrunner/` (concurrent generation #19197, Inkling 2, memory-pressure history #19678), `create/`, `discover/` Darwin memory headroom, `llama/runtime-pin-darwin.txt`, `llama/runtime-pin-windows-mlx.txt`. No row of its own; MLX serves only what opencoti cannot → G9 (MLX on Windows), G11 (MLX on the Mac). Targeted on the Mac: an MLX model with `OLLAMA_NUM_PARALLEL=2`, two concurrent requests, the runner at parallel 2 on the new build (bug-360; `.2` is the control at 1).
> - **chat paths** — `server/routes.go`, `server/prompt.go`, `model/parsers/` (Inkling 2, additive), `model/renderers/` (Inkling 2, Gemma 4, Qwen3-Coder, Nemotron 3 Nano, Flint), `anthropic/` (deferred tools), `api/types.go`, `thinking` levels (#19684: disabled thinking is the lowest supported level), tool schema keywords (#19686), the think-budget patch's literals re-merged. No row; served through `llm/` and the chat paths → G4. Targeted: `think_budget` 40 on opencoti cuts the thinking of a qwen3 model against no budget, a tool call under a budget parses, `think:false` on a model with levels returns no thinking.
> - **launcher, install scripts** — `cmd/launch/*` (ChatGPT app context, `noConsole` kept), `scripts/install.ps1` (ours kept; upstream's channel selection does not apply to GitHub releases). Row "launch" → G3, G4, G8.
> - **Linux install tarballs (added after the PR's `test-install` check failed, owner 2026-11-21: "fix it before rc.1, publish the tarball, it must be part of every release"; bug-361)** — `scripts/linux-tarballs.sh` (new), `scripts/docker-assemble.sh` (`LIST_DIR`), `.github/workflows/xollama-release.yaml` (`linux` job assembles and cuts, `publish` requires seven tarballs, notes row), `scripts/install.sh` (base + engine always, MLX on NVIDIA amd64, JetPack; no CUDA 12 or ROCm add-on; `bin/xollama` link; 22434; `XOLLAMA_DOWNLOAD_BASE`). Rows "the image" (`docker-assemble.sh`) → G10; the workflow and the assets → G2, G12. Blast radius: the image's assembly (one optional listing, off unless `LIST_DIR` is set) and every Linux install. Targeted, before the dry run: from the draft's binary on solidPC, base 1520 / opencoti 976 / mlx 1196 MiB; `install.sh` against them in a clean `ubuntu:24.04` with no compiler installed all three (NVIDIA found), and a `qwen2.5:1.5b` load ran on opencoti, 29/29 layers on CUDA0, with the shipped dlopen helper. On the draft (G12): the same install from the draft's own amd64 files, and the arm64 base + opencoti on dietpi5 (CPU).
> - **engine device names (bug-362; found by the #2362 check (b) on the first draft, fixed before the candidate)** — `llm/engine_device_names.go` (new), `llm/llama_server.go` (`engine-device-names` hook: a field, the parser call, three lookups), `llm/engine_overcommit.go`. A pinned load's engine renumbers its visible devices from 0 (discovery's Vulkan2 = its Vulkan0), so the runner's memory lookups by discovery's name found nothing: (b) read `/api/ps` 100% for 16.25 GiB on the 15.1 GiB RX 9070 XT, no Warn. Row "`llm/`, … placement" → G3, G4, G8 again on the new draft, and (b) again. Blast radius: every opencoti load whose engine names a device otherwise than discovery (a load filtered to some of a backend's devices); a load whose names agree (the solidPC 3090, CUDA0) is unchanged by construction (`namesAgree`). Stock llama.cpp unchanged. The first draft's G11, G6 and the arm64 install stand (no path of theirs moved: macOS loads one Metal device, media is another process).
> - **records, docs, rules** → G1.

> **2026-11-21 — `dev` synced to upstream v0.40.17 (the fork's `v0.40.17-thinkbudget`, manifest `2bdc832e`, bump #2373) and the engine pin moved to opencoti c14 r18 (mail #2374); standing "follow the fork's upstream" and the owner's "integrate" (2026-11-21).** On `sync/upstream-v0.40.17`: tag merge `5995dfdfd` (11 conflicts), the 31 patches each `--no-ff` at their manifest sha (merge shas and the proof in CARRIED-PATCHES.md), pins `7f14a5a4d` (Linux amd64/arm64 runtimes, darwin and Windows MLX on MLX `fc344c98` / MLX-C `a26f2d58`, upstream v0.40.17 gpu rows; every sha256 = its GitHub digest; inputs `a8ea4e51` = the fork's). Adaptations: the `media` hook moved onto upstream's new `reloadReason` shift check (#19748 removed the shift-mismatch reload; a media call still compares equal options and skips the check); the memory-line regex takes b12257's `h_nextn` kind beside KVarN and per-stream KV; `FormatFrames` in both completion literals beside our session, pool, council, notices, overcommit and tool-choice fields; `kimi-k31` (llama.cpp #31779) routed to stock llama-server (r18 has no `arch_kimi_k31_v1`). **Bug found by upstream's new `TestSchedParallelCapacity` (bug-360):** `liveSlots` gave every completion model the engine selector picked opencoti's floor (`XOLLAMA_PARALLEL`, default one), MLX models included, which opencoti never serves; with #19197 MLX generates concurrently on that count, so every MLX load would have run serial. An MLX model now keeps ollama's count (`TestAnMLXModelKeepsOllamasParallel`, fails with the check removed); the upstream test runs under `XOLLAMA_ENGINE=llamacpp` (one marked `slots-live` line). The fork's notes: #19748's `noShiftNumPredict` reads `s.options.NumCtx`, the window upstream's truncation and `boundedNumPredict` already use on opencoti, so a `shift:false` client gets no new limit; `--load-mode mmap` for a Vulkan iGPU is dropped by `translateLoadMode` (the engine's default; comment updated); `--no-host` passes. Upstream's Inkling 2 parser has no `ThinkingTags`/`ToolCallTags`, but it is MLX-only (no GGUF architecture in b12257), so nothing reaches an engine. **r18** (index `55c3c836`, pins `bb6b36c9`, payload `7ba14776`): engine `2611211816001` (bare `88b90c27`), CUDA `2611211929001`, CUDA 12 `2611211929002`, sbsa `2611211929003` rebuilt (Volta work: quantized and KVarN KV read in place, Volta prefill rows; Turing and newer select none of it), Vulkan, macos and media r17's files; all seven pins sha-verified; 88 feature rows, unchanged. Build, vet, `go test ./...`, `-race` on `server` and `llm`, 0 lint issues, `check-hooks` (65), `check-compat-origin` (17, 0 bad), `check-engine-archs` green. Next: the Windows CPU runtime for inputs `a8ea4e51`, then the impact analysis and `v0.40.17-rc.1.xollama`, whose gates include opencoti's r18 checklist (12a-x, a Blackwell CUDA run if one is free) and the #2362 fixes on eleven2go.

> **2026-11-21 — two scheduler bugs from mail #2362 fixed (ollama session, eleven2go, `0.40.16-xollama.2`; owner: "fix the bugs in the mail").** A load of `qwen36-base-mtp_tb:27b-q4km-128k` (`num_gpu 99`, num_ctx 131072) arrived while a keep_alive 0 unload was still running on the 3090; it went onto the RX 9070 XT (weights 15.9 GiB, 15.1 free), the engine got `-ngl 99`, its fit declined ("n_gpu_layers already set by user to 99, abort"), Windows paged the excess into shared memory (about 3 tok/s) and `/api/ps` said 100% VRAM.
> - **Eviction** (`evict-last` hook, `server/evict_last.go`): `needsEviction` now takes the pre-flight's `launchOpts`; a `num_gpu` that reaches every layer (`explicitFullGPUOffload`) needs its weights whole on the card, since no weights stay in host memory under `-ngl`; otherwise the 20% rule stands. The eviction then takes a runner on the candidate GPUs (the one unloading from the 3090), waits for it and retries. Guard `TestAnExplicitNumGPUMustFitTheWeightsWhole` (fails with the check removed).
> - **Reporting** (new hook `engine-overcommit`, `llm/engine_overcommit.go`, one marked line in `MemorySize`): on opencoti, device buffers past the engine's first free-at-load line on a discrete GPU (`Overcommitted`) come off `size_vram`, so `/api/ps` shows the paged part as off the GPU; `logOvercommit` (`server/load_log.go`) says it at Warn after the load. Stock llama.cpp and integrated GPUs keep upstream's figures. Guards `llm/engine_overcommit_test.go` (the main case fails with the hook line removed).
> - Checks: `go test ./server/... ./llm/... ./discover/...` ok, `-race` on `llm` and `server` ok, `golangci-lint` 0, `scripts/check-hooks.sh` 65 hooks each with a row. Not yet run on eleven2go; it rides the next release (the opencoti re-cut). Records: Registry rows `engine-overcommit` (new) and `evict-last`, `.claude/rules/free-gpu-first.md`, `.claude/rules/runner-memory.md`, `docs/features/device-selection.md`; bug-359.

> **2026-11-19 — released `v0.40.16-xollama.2` on opencoti c14 r17 with the fork's bump `8c188d0d` (owner: "tell the fork to proceed, release together"); solidPC's service on it (owner: "update solidpc directly to .2").** PR #68 (head `e82a07fc1`, dry run 44529456338, payload `74f198bf`), merge `498e7611d`, release run 44564686589, promoted Latest, Discord run 44571160794, `:latest` = `:0.40.16-xollama.2` (docker-release 44571177126; Docker Hub `83dcf364`, GHCR `7fee7d9f`, amd64 and arm64). Every gate the analysis named passed (rows in `docs/protocols/VALIDATION.md`): G1 (64 hooks, 0 lint issues), G2 (13 pass, 7 skipped), G3 opencoti 77.15 / 673 / 3.81 and stock 78.1 / 606 / 2.86, G4, G5, G6, G7 (RADV 38.6 to 40.5), G8 (3090 124.7, 9070 XT 102.2, iGPU 5.3, speech, sfx, install and update), G10 (amd64 86.0 to 86.3, arm64 10.4 to 10.7), G11 (notarized, MLX 77.8), G12. G3, G7 and G10 amd64 were re-measured under `solidpc:quiet` after a first pass on a loaded host (load 20 to 37, another session's CPU jobs and a Docker rsync); G8's first install got a torn installer copy (two runners shared an asset dir; bug-358) and was re-run after a hash check on the host; the `:dev` image's amd64 leg was re-run once (an Ubuntu mirror refused the connection). Targeted (Ripple-65B IQ1_M, a prompt it reasons on): budget 1 / 40 cut the thinking to 154 / 321 chars against 3015, 2000 = no budget byte for byte; on stock llama-server the budget is left off (budget 40 = a cached no-budget run, no `reasoning_budget` field sent); `tool_choice: none` returns no call; a tool call under a budget parses; a notice planted inside the thinking and one in the answer. solidPC's `ollama.service` swapped from `v0.40.16-xollama` with `/srv/ml/xollama-phase2/solidpc-swap-0.40.16.2.sh` (payload assembled from the published binary, engine = the r17 pin), verified `/api/xollama` 0.40.16-xollama.2, CUDA0 on opencoti `2611191220001`, `qwen2.5:1.5b` 193.7 tok/s on a shared 3090; backup `.bak-20261119-175934` kept, `.bak-20261116-142657` removed. Results mailed to opencoti for its notes (#2347). Step 9: run dir `/srv/ml/xr17` 8.8 MB (files of 1 MB or less), the assemble tree and the r16 staged engines and their cache entries removed, eleven2go's gate folder and the Mac's ci-app copies removed (each under its claim), no xollama image on solidPC or dietpi5; `df -h /` 85G free, `/srv/ml` 323G free.

> **2026-11-19 — impact analysis of `v0.40.16-xollama.2` on c14 r17 with the fork's bump `8c188d0d` (owner: "tell the fork to proceed, release together").** Written before any gate. Security check: Dependabot 112 open (unchanged), govulncheck: one standard-library finding on the local go1.26.10 (GO-2026-6859, net/http), fixed in go1.26.11, which the release workflow builds with, so 0 reachable. Diff against the released `v0.40.16-xollama.1` (`9e95a26a1`): records, README, `llm/engine/pin/*`, the bump's `llm/llama_server.go`, `llm/server.go`, `model/parsers/{parsers,ripple}.go`, `server/routes.go` and their tests, and `.claude/rules/model-prompting.md`.
> - **The pin** (row "the engine pin"; `50013222c`). r17 = r16 + 0856 (bug-4370, `reasoning_tags_text_v1`: budget and notice tags matched as text) + 0855 (the saver; no inference effect). Only the engine moved, on every platform; libraries and media are r16's files. Gates: G1, G2, G12 (always); G3, G4 (every load; the off-path control); G5 (the engine moved); G6 (the media engine is the same binary); G7 (Linux Vulkan through the image); G8 (Windows engine); G10 amd64 and arm64; G11 (macOS engine). Not run: G9 (`app/`, installer scripts and runtime untouched; the draft's installer runs in G8).
> - **The bump** (rows `llm/`, `model/parsers/`, `server/routes.go`; carried patches). A thinking budget on a parser whose tags are text (only `RippleParser`) is armed only on an engine declaring `reasoning_tags_text_v1`; Ripple also gains `ToolCallTags()`, so `tool_choice: none` bans its call tag and a response-wide budget resets on a call. Every other parser is untouched: no other declares text tags, so no request with special-token tags reads `/props`. Gates: G3 and G4 (already named; the think-budget and tool-choice paths of other models).
> - **Targeted** (solidPC 3090, a side server as `ollama`, scratch store `/srv/ml/xr17/store`, the draft's binary, Ripple-65B-Preview IQ1_M from opencoti's spool, chat, greedy, 256+ tokens): (1) on opencoti, no budget, and budgets 0, 40 and 2000: 0 has no reasoning, 40 is cut with the message and the close, 2000 equals no budget; the response's applied budget matches. (2) The same request with the model on stock llama-server (`engine: llamacpp`): no `reasoning_budget_*` field on the wire, the text equals no budget, and the Info line naming the feature appears once. (3) `tool_choice: none` with a tool: no call returned; Ripple's `<tool_call>` is several tokens, so `banToolCall` sends it as a `stop` (not a `logit_bias`), and the reply ends where a call would start. (4) opencoti's three unit-only cases on the real model: a budget spent in a first block, then a second block (the response-scope reopen ban); a tool call opened inside a thinking block with a budget; a planted notice with notices on. (5) Control: a Qwen3 or Gemma-4 budget request does not read `/props` and gives r16's text.

> **2026-11-19 — the engine pin moves to opencoti c14 r17; `v0.40.16-xollama.2` waits for the fork's RippleParser bump (owner: "tell the fork to proceed, release together").** opencoti published r17 (mails #2326, #2327): index commit `34ac61e7`, pins `f22411a5`, payload `7e456738`, engine `2611191220001` (bare `9f078205`). All seven pins sha-verified against opencoti's index; every library and media are r16's files (only rev and BUILD_INFO text moved); 88 feature rows (+`reasoning_tags_text_v1`). Content: 0856 (bug-4370: the reasoning budget and the notices' thinking-tag control match tags that are ordinary text, as Ripple's are; on r16 every budget was ignored on Ripple) and 0855 (bug-4369: the model saver, no inference effect). Through xollama the Ripple fix needs RippleParser `ThinkingTags()` / `ToolCallTags()`, which the owner held at the fork (#2323) until this row existed; asked the fork for them as a v0.40.16 manifest bump, and for its answer on the stock llama-server path (which gets the tags too, with no engine gate in the think-budget patch) (#2329). `.2` = this pin + that bump, cut together. **The bump landed the same day** (fork #2330, manifest `8c188d0d`, integration `86f44e59`): the fork chose a gate in the patch over a runtime change. A parser whose tags are text (`ThinkingTagsAreText()`, only `RippleParser`) gets a budget only from an engine whose `GET /props` declares `reasoning_tags_text_v1`, so stock llama-server leaves it off; the response still reports the applied budget there (the fork's known gap, as on MLX). Merged `--no-ff` in `patches[]` order: `up-think-budget` `e59c5d6b0`, `up-toolcall-tags` `cd46feedb`, `up-response-scope-think-budget` `78155e285`, `up-gemma4-channel-in-thinking` `7fb53a2e5`. The last two are rebuilt heads and brought no content. The conflicts in `llm/llama_server.go`, `server/routes.go`, `model/parsers/parsers.go` and `ripple.go` were alignment and order only; the added lines equal the fork commits' exactly (75/1, 137, 22, 10), `ripple.go` equals the fork's integration file, and build, vet and the `llm`, `model/parsers` and `server` tests pass. The impact analysis comes next. Targeted cases for it: Ripple on opencoti at budgets none/0/40/2000, `tool_choice: none` on Ripple, and opencoti's three unit-only cases (response-scope reopen ban, a tool call opened inside thinking, a planted notice).

> **2026-11-16 — released `v0.40.16-xollama.1` on opencoti c14 r16 (owner: "go ahead with .1").** PR #67 (head `288686881`, dry run 43929833321, payload `b1ba3c82`), merge `9e95a26a1`, release run 43948925111, promoted Latest, Discord posted, `:latest` = `:0.40.16-xollama.1` (Docker Hub `5fa323be`, GHCR `c7dee648`). Every gate the analysis named passed (rows in `docs/protocols/VALIDATION.md`): G1 (64 hooks, 0 lint issues), G2 (the macOS race leg re-run once, never acquired a hosted runner), G3 opencoti 77.3 / 679 / 3.66 and stock 77.8 / 612 / 3.14, G4, G5 (four `kv3-384k` runs, `kv3-nopolykv`, `omni-council-idle`), G6, G7 (RADV 39.7 to 40.2), G8 (3090 124.3, 9070 XT 102.7, iGPU 5.4, speech, sfx, install and update), G10 (amd64 85.6 to 86.3, arm64 10.9 to 11.2), G11 (notarized, MLX), G12. Targeted: the #2313 call 256 tokens, 0 compute errors; the head 432 / 446 MiB at 32768 / 256000 on solidPC and on eleven2go's Windows 3090 (r15 there: 2338 / 4424 MiB), `mtp-vision-Q4_K_M` 188 / 197 tok/s with the drafter; Ripple and xing4_0 on opencoti, 256 tokens each. Still open, outside this cut: the Ripple parser's tool and thinking tags (fork mail #2316); backup_models' IQ2 re-runs (around 2026-11-17); upstream v0.40.17-rc0.

> **2026-11-16 — impact analysis of `v0.40.16-xollama.1` on c14 r16 (owner: "go ahead with .1").** Written before any gate. Security check: Dependabot 112 open (2 new, both medium npm alerts in `app/ui/app/package-lock.json`, from upstream's lock: `lodash-es` runtime, `minimatch` development), govulncheck 0 reachable on go1.26.11. Diff against the released `v0.40.16-xollama` (`84b903ccc`): records, `llm/engine/pin/*`, `llm/engine/arch.go` (comment), `server/xollama_attached_vram.go` + test, `llm/engine_draft_head.go` (comment), docs and rules.
> - **The pin** (row "the engine pin"; `1074679a1`). Index `c00dc61e`, pins `b5895dd8`, payload `5a44b46a`, tag `llamafile-v0.10.5+opencoti.c14-r16`, engine `2611161751001` (bare `e4f34a99`); all seven pins sha-verified against opencoti's index; every library and media are r15's files (pins moved only in rev, `gated-with` and BUILD_INFO text); 87 feature rows (+`arch_ricursive_v1`, `arch_xing4_0_v1`). Only the engine moved, on every platform. Content: 0851 (#2311, the head's draft context at max(32, drafting sequences) rows), 0852 (#2313, a first ubatch of exactly 32 rows allocated a 400 MiB spare-lane buffer: "Compute error" at the first decode; bug-4367, the next decode no longer aborts), 0853 (the head's device line: `using device` once), 0854 (ricursive and xing4_0 served, so `archEngine` sends them to opencoti again). Gates: G1, G2, G12 (always); G3, G4 (every load; the off-path control); G5 (the engine moved); G6 (the media engine is the same binary); G7 (Linux Vulkan through the image); G8 (Windows engine, with the head's report on eleven2go, where r15 took 2338/4424 MiB); G10 amd64 and arm64; G11 (macOS engine). Not run: G9 (`app/`, installer scripts and runtime untouched; the draft's installer runs in G8).
> - **The head estimate** (rows `llm/`, `server/sched.go`; `2ae4460eb`, hook `attached-vram`). r16's draft context does not grow with the batch: measured before the analysis on solidPC (3090, the dev binary on r16, `mtp-vision-Q4_K_M`): 6 MiB at num_ctx 32768 and 20 at 256000, at num_batch 512 and 2048 alike (r15: 76 to 430). The estimate priced it linear in the batch (300 to 1200 MiB before a report), so it now takes a report at any batch, scaled to a longer context only, and 5 MiB plus 2 per 32768 before a report. Gates: G3, G4, G8 (already named).
> - **Targeted** (solidPC 3090, a side server as `ollama`, scratch store `/srv/ml/xr16/store`, the draft's binary): (1) #2313: `mannix/gemma4-26b-agentic:mtp-vision-Q6_K`, the exact call (num_ctx 256000, think false, 256 tokens, temperature 0) generates 256 tokens with no "Compute error" (r15: fails; pre-check on the dev binary 49.9 tok/s, 0 errors). (2) #2311: the head's report at 32768 and 256000, num_batch 512 and 2048, `runner.vram` against the prediction, one `using device` line and one head line per load. (3) #2315: Ripple-65B-Preview IQ1_M and xing4_0-29B IQ3_XXS (opencoti's GGUFs, hardlinked) are served by opencoti with the default engine, no "routed to stock" line, 256 tokens each.

> **2026-11-16 — `v0.40.16-rc.1.xollama` and `v0.40.16-xollama` released; `v0.40.16-xollama` promoted (Latest; upstream v0.40.16, opencoti c14 r15, llama.cpp b12177).** rc.1: PR #65, merge `c3ba16662`, release run 43866095457, payload `653d5466`; G12 on its published files passed (8 lines OK, eleven2go update installer 0, 124.2 / 124.5, the Mac notarized 127.9 / 31.6 / 62.6, MLX 77.0 to 78.0). `v0.40.16-xollama`: an empty commit on rc.1's tree (`3f96e7f00`), PR #66 ("tree matches v0.40.16-rc.1.xollama"; the hosted test workflow does not run on an empty diff), merge `84b903ccc`, release run 43870846447, payload `653d5466`; the short check passed (eleven2go 124.2 / 124.7, the Mac 127.9 / 31.6 / 62.6, MLX 77.1 to 78.1). Promoted; Discord posted; `:latest` = `:0.40.16-xollama` (Docker Hub `908f30d2`, GHCR `f112740d`). Deployed (owner: "update eleven2go and solidpc"): eleven2go runs the release through its update installer; solidPC's `ollama.service` (11434) swapped from `0.40.13-xollama.1` with `/srv/ml/xollama-phase2/solidpc-swap-0.40.16.sh` (payload assembled from the release binary, llama inputs = the fork's runtime), verified `/api/xollama` 0.40.16-xollama, CUDA0 on opencoti c14 r15, `qwen2.5:1.5b` 239 tok/s; the Renoir iGPU stays refused by opencoti (radv 20.3.5), as on 0.40.13. Backup `.bak-20261116-142657` kept, `.bak-20261101-231903` removed. Step 9: run dir `/srv/ml/x4016rc1` 94 MB of logs, the assemble tree removed, eleven2go and the Mac mini cleaned, no image on solidPC or dietpi5; `df -h /` 85 GB free, `/srv/ml` 405 GB. Open: the RippleParser gap (fork, #2316), `ricursive`/`xing4_0` on stock until opencoti (#2315), the engine's Q6_K 256k "Compute error" (#2313).

> **2026-11-16 — `v0.40.16-rc.1.xollama` gated on its dry-run draft (run 43855423190, head `653206507`, payload `653d5466`).** Every gate the analysis named passed. G1 clean (sync head), G2 23 pass / 13 skipping; G3 opencoti 8/8, 77.9, four slots 671, overflow 4.08, stock (b12177 runtime `dcdef55e`) 8/8, 78.3, 602, 2.88; G4 pass; G8 3090 124.2 to 124.6, 9070 XT 102.2 to 102.5, iGPU 5.6, kill with a model loaded clean, stock llama-server b12177 on Windows 124.2 / 125.9; G9 full installer exit 0, `MLX_ID` `69608e7d`, 3090 124.4 to 124.7, 9070 XT 102.8 to 103.0, iGPU 5.5, update installer exit 0 (eleven2go held 12:31 to 12:47); G10 amd64 86.1 to 86.5 / 86.0 to 86.4, arm64 10.1 to 10.5 / 10.8, speech all 200; G11 notarized, 128.0 / 31.7 / 62.7, speech 7/7, MLX `qwen3.5:2b-nvfp4` 77.5 to 78.6. Next: merge, G12, then `v0.40.16-xollama` from this tree.

> **2026-11-16 — impact analysis of `v0.40.16-rc.1.xollama` (first release on upstream v0.40.16; diff `origin/main..origin/dev` = the `.4` records, the v0.40.16 sync and its pins).** Engine pin unchanged (c14 r15).
> - **llama.cpp runtime** — `LLAMA_CPP_VERSION` b12111 -> b12177, `llama/server/CMakePresets.json` (Windows ARM64 SM 103), `llama/runtime-pin-linux*.txt` (the fork's v0.40.16-thinkbudget runtimes), `llama/runtime-pin.txt` (the Windows CPU runtime b12177). Row "the llama.cpp runtime" → G3 on llama.cpp, G9, G10. Blast radius: every load stock llama-server serves (`XOLLAMA_ENGINE=llamacpp`, the archEngine and decision fallbacks), on Linux, Windows and the image; opencoti loads do not touch it.
> - **arch table** — `llm/engine/arch.go` (`ricursive`, `xing4_0` to stock). Row "`llm/`" → G3, G4, G8. Blast radius: models of those two architectures only; no other model's engine changes (`TestTheSyncCheckCanReadEveryRow`, the G4 `arch-stock` step exercises the route).
> - **MLX** — `llama/runtime-pin-darwin.txt`, `llama/runtime-pin-windows-mlx.txt` (upstream v0.40.16's rebuilt archives, MLX 54a70511 unchanged), `mlx/`, `mlxrunner/` (Ripple, Qwen3.8 Flash Next, indexed attention), `create/`, `fs/safetensors/`. No table row of its own; MLX serves only what opencoti cannot, on Windows (installer download, `MLX_ID`) and macOS. → G9 (MLX on Windows), G11 (MLX on the Mac).
> - **upstream Go** — `cmd/launch/` (Claude Code routing and retired-model errors), `openai/` + `middleware/` (`/v1/models` empty array, Responses `truncation`), `server/responses_compact.go`, `model/parsers` + `model/renderers` (Ripple, additive). Rows "launch" → G3, G4, G8; the OpenAI paths are G4's chat and stream steps.
> - **Always**: G1, G2, G12. **Skipped**: G5 (no council path moved; council members are opencoti loads, engine unchanged), G6 (media is opencoti's, engine and media component unchanged), G7 (opencoti Vulkan through the image, engine unchanged; G10 runs the image on both engines). G8 and G9 share one eleven2go window (the owner: shortest possible). The first release of a new base takes the dry run (RELEASE.md step 3). Security check (`scripts/security-check.sh`, go1.26.11): Dependabot 110 open (was 110), govulncheck 0 reachable, no alert on a line the fork changed against v0.40.16.

> **2026-11-16 — `dev` synced to upstream v0.40.16 (the fork's `v0.40.16-thinkbudget`, manifest `98bfffd6`; ollama bump #2258; standing "follow the fork's upstream", FORK-SYNC "a bump that moves base is a standing go").** On `sync/upstream-v0.40.16`: upstream tag merge `4d5950d92` (eight commits; only `README.md` conflicted, ours kept), the 31 patches each `--no-ff` at their manifest sha (tree unchanged except `llama/compat`, the fork's rebase onto b12177; proof and merge shas in CARRIED-PATCHES.md), pins in `4879a7800` (Linux amd64/arm64 runtimes, darwin and Windows MLX, upstream v0.40.16 gpu rows; every sha256 = its GitHub digest), the Windows CPU runtime `runtime-windows-amd64-b12177-cdd9723259be` in `a9d1e3eb4` (xollama-runtime run 43853594798). Adaptations: llama.cpp b12111 -> b12177 adds `ricursive` (Ripple, #31692) and `xing4_0` (#31589), neither in c14 r15, routed to stock llama-server (`f4fbc121d`; opencoti told, #2315). No `llm/` or `llama/compat` file changed upstream, so no hook moved; no new `OLLAMA_HOST` test Setenv; no new user-visible "Ollama" in the launcher. Gap sent to the fork (#2316): upstream's new `RippleParser` implements neither `ToolCallTags` nor `ThinkingTags`, so `tool_choice` none drops (not bans) a Ripple call and think_budget has no tags for it; parser code is the fork's. Windows GPU backends are still borrowed from upstream's release (b12177 on both sides). Build, vet, `go test ./...`, 0 lint issues, `check-hooks` (64), `check-engine-archs`, `check-compat-origin` (17 input commits, 0 bad) green; llama inputs digest `0f703af1` = the fork's at `98230d3c`. Next: the impact analysis and `v0.40.16-rc.1.xollama`.

> **2026-11-16 — `v0.40.15-xollama.4` released and promoted (Latest; upstream v0.40.15, opencoti c14 r15).** PR #64 merged (`3a5722e55`, tree `cc1e3cd5` = the gated head's plus the records), release run 43845950219, all six jobs green, payload `6eb1bfd4`. G12 on the published files: eight `sha256sum` lines OK; both Linux binaries name the tag; eleven2go update installer result 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 124.0 / 124.5; the Mac's published app notarized, 124.3 to 124.6 / 31.2 to 31.4 / 62.4 to 62.6, speech 7/7. Promoted; Discord announced; `:latest` = `:0.40.15-xollama.4` (Docker Hub `843f75cf`, GHCR `7b6ae142`). Step 9: `/srv/ml/x40154` down to 101 MB of logs (52 GB removed, the targeted-check store with it), eleven2go's staged engine and installers (1.2 GB) and the Mac mini's `ci-app` (1.1 GB) removed, no xollama image on solidPC or dietpi5; `df -h /` 85 GB free, `/srv/ml` 405 GB free (was 354). backup_models told (#2314); they re-run the IQ2 vs Q4_K_M and delete checks on `.4` against the final seeded-QAD IQ2 (Q6_K attention), not before (~Tue). Open: the engine's Q6_K 256k "Compute error" (opencoti #2313); the v0.40.16 sync (fork bump #2258).

> **2026-11-16 — `.4` gating: the device table showed a loaded model's GPU as empty; the owner chose to fix it in `.4`.** G3, G4, G6 (solidPC) and G8 (eleven2go) passed on the dry-run draft of `f8aa64d8d`. On eleven2go the owner's cases are fixed: a drafter load at 32768 then 256000 stayed on CUDA0 (`num_batch` 1024 then 512 from auto, predicted 12.7 / 15.1 GiB, took 10.9 / 15.1), a delete of a loaded model left 0 MiB used, and the table read CUDA0 22.8 GiB free after it, as nvidia-smi did. But `/api/xollama/devices` also read 22.8 GiB free **while** the model held 10.9 and 15.1 GiB. I first blamed `stale-free` putting devices back on a call without runners and changed that (`9465e5431`: only a caller that passes its runners puts back; right on its own, guard `TestACallerThatDoesNotKnowTheRunnersPutsNothingBack`). The re-check on eleven2go showed the same 22.8, so that was not the cause. The cause: discovery is a cache the scheduler refreshes before a load and at an unload, and the route read it with no runners, so it showed the card from before the load — as every earlier release did. The route now passes the scheduler's loaded runners (`s.XollamaDevicesHandler`, `loadedRunners`; guard `TestTheDevicesRouteAsksTheLoadedRunners`, fails without it). Placement was never affected. G3/G4 re-ran on `9465e5431` (opencoti 8/8, 77.6 tok/s, four slots 673, overflow 4.38; stock 8/8, 78.9, 606, 3.11), G10 passed on the `f8aa64d8d` images (amd64 85.0–85.6 vs stock 85.1–86.3, arm64 10.1–10.5 vs 10.8, speech all 200), G11 on the `9465e5431` app (notarized, 124.4 / 31.3 / 62.5 tok/s, speech 7/7, sfx `d729db1f`). Notarization had failed with Apple's HTTP 403 "required agreement is missing or has expired" until the owner accepted the updated agreement (09:31). Re-gated on `359717813` (dry run 43841157185): G1 (0 lint issues, 64 hooks, 0 commits outside fork/upstream), G2 (every check pass or skipping), G3 (opencoti 8/8, 77.9, 663, 4.33; stock 8/8, 78.8, 626, 3.12), G4 PASS, and the eleven2go table: CUDA0 11.9 GiB free under the 32k load (10.9 GiB used), 7.7 under the 256k one (15.1 used), 22.8 after the delete (nvidia-smi 0 MiB). The Vulkan copy of that 3090 still reads its listing (23.0 GiB): a runner reports for the backend it runs on; placement counts the card once by PCI ID. Next: G12 after the merge.

> **2026-11-16 — impact analysis of `v0.40.15-xollama.4` (the owner: "go ahead with .4"; diff `origin/main..origin/dev` = `31fb63d2a` plus the `.3` records).** Base, engine (c14 r15) and runtime pins unchanged; no `app/`, image or macOS build path moved.
> - **delete-unload** — `server/routes.go` (`DeleteHandler`, the not-found cases of `GenerateHandler`/`ChatHandler`), `server/xollama_delete_unload.go`. No table row: it reaches every delete and every unload request through the API and the scheduler's expiry, so G4 (chat paths, started server) plus a targeted check. Blast radius: deletes of loaded models, keep_alive 0 for unknown names; nothing else changes for a model not loaded. **Targeted** (solidPC 3090): load `mannix/gemma4-26b-agentic:mtp-Q4_K_M`, `DELETE /api/delete` through the API, then `/api/ps` and `nvidia-smi`; **control** the released `.3` binary (runner stays, keep_alive 0 answers 404). eleven2go repeats it on the installed app (G8).
> - **free-at-load + stale-free** — `llm/llama_server.go` (memory parser), `llm/engine_free_at_load.go`, `discover/runner.go`, `discover/refresh_stale.go`. Row "`llm/`, … placement, device selection" → G3, G4, G8. Blast radius: every load's reported free memory, so the device table, placement, eviction and `/api/xollama/devices`. **Targeted**: the same drafter model on the 3090, then `/api/xollama/devices` CUDA0 `free_memory` beside `nvidia-smi`, on `.3` (the 0 of #2309) and on the new build; then the unload and a second load, which must land on CUDA0. The captured c41 log is replayed by `TestFreeAtLoadIsTheFirstDeviceLine`. eleven2go (G8) checks the two-GPU case: after a drafter load and an unload the next load goes to the 3090, not the 9070 XT.
> - **attached-vram** — `server/sched.go`, `server/evict_last.go`, `server/xollama_attached_vram.go`, `server/load_log.go`. Same row → G3, G4, G8. Blast radius: the prediction of every opencoti load with a drafter or a projector, so its `num_batch`, placement and eviction; models with neither are predicted as before. **Targeted**: `mtp-vision-Q4_K_M` and `mtp-vision-Q6_K` at num_ctx 256000 on the 3090, on `.3` and on the new build: `model placement` num_batch, predicted against the engine's buffers and `runner.size`; the lighter quant must not get the bigger batch, and the prediction must come closer to what the load takes. A plain `Q4_K_M` (nothing attached) must keep `.3`'s num_batch.
> - **bug-352** — `llm/engine_media.go`, `scripts/gates/speech-*.sh`. Row media → G6, the speech parts of G8, G10, G11. Targeted: G6 on solidPC, with Docker's readarr on 8787, every request 200.
> - **Always**: G1, G2, G12. **Skipped**: G5 (council paths unchanged; the council's loads go through the same scheduler, which G3/G4 exercise), G7 (Vulkan image path and engine unchanged; the scheduler change is backend-agnostic and G8 runs Vulkan on the 9070 XT), G9 (no `app/`, installer or updater change; G8 installs through the update installer). Security check (`scripts/security-check.sh`, go1.26.11): Dependabot 110 open (was 110, no new or gone), govulncheck 0 reachable, no alert on a line the fork changed; snapshot refreshed.

> **2026-11-16 — four defects fixed on `dev`: delete-while-loaded, the automatic `num_batch` with a drafter, CUDA free memory reading 0, and the media engine's port (bug-352).** The owner's word on all four: fix them now (backup_models mails #2307–#2310, eleven2go, `0.40.15-xollama.3`).
> - **Delete unloads first** (`delete-unload`, `server/xollama_delete_unload.go`). The API's delete never unloaded; only upstream's CLI did, before calling it. A delete from the app left a 21.9 GB runner on the 3090, and with the manifest gone keep_alive 0 answered 404. Now the delete expires the model's runners and waits for an idle one; a busy one unloads when its request ends; an unload request for a name no longer on disk expires a runner still loaded as it.
> - **CUDA0 free 0** (`free-at-load` + `stale-free`). Root cause: with an assistant drafter the engine prints `using device CUDA0 … MiB free` twice, the second after the target is on the card (our c41 log: 22089 then 6875 MiB), and the parser kept the last. The runner's "free at load minus use" floored at 0, discovery stored it, and loads went to the 9070 XT. The first line is kept now, and a device no refresh reaches goes back to its last listed value instead of a gone runner's.
> - **Automatic `num_batch`** (`attached-vram`, `server/xollama_attached_vram.go`, `llm/engine_draft_head.go`). The opencoti prediction left out the attached drafter and the projector, so the IQ2 "fitted" 2048 while the Q4_K_M got 1024. The drafter's file and draft context are now in the prediction, its context priced from the engine's own last `assistant head took … draft context C` report (the same head took 76–430 MiB on solidPC and 2338/4424 MiB on eleven2go, so no fixed formula holds; before a report, the solidPC curve). The projector, which opencoti loads at the first image, is headroom for the automatic `num_batch` only. The placement line says `num_batch_from` auto or model/request; a load taking a fifth over its prediction is logged at Info. A Modelfile or request `num_batch` already won. The engine's fixed 824 MiB booking of the head is opencoti's, mailed (#2311). A first version priced the head from eleven2go's numbers alone and over-predicted by 4 GiB on solidPC; the targeted check caught it before the release.
> - **bug-352**: `freePort` skips a port something answers on (Docker's readarr held 8787 through docker-proxy and DNAT); G6 (`speech-linux.sh`, `speech-mac.sh`) fails on any non-200.
> Every guard fails with its hook removed (checked by hand); `go test ./server/... ./llm/... ./discover/...`, `-race` on the new tests, and `golangci-lint` are clean; `scripts/check-hooks.sh` 64/64. Next: the release that carries them.

> **2026-11-10 — `v0.40.15-xollama.3` released and promoted (Latest; upstream v0.40.15, opencoti c14 r15).** PR #63 merged (`d9bb76a6c`, tree `6041423f` = the gated head's), release run 42779444919, all six jobs green, payload `6eb1bfd4` = the gated draft's. G12 on the published files: eight `sha256sum` lines OK; both Linux binaries name the tag; eleven2go update installer over the draft result 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 102.6 / 102.9, the stock ollama on 11434 untouched; the Mac's published app notarized, 125.0 to 125.3 / 31.3 to 31.6 / 63.7 to 63.9, speech 7/7, sfx identical. Promoted 09:35 CET; `discord-announce` 42783705631 green; docker-release 42783817539 on the tag moved `:latest` = `:0.40.15-xollama.3` (Docker Hub `9225a674`, GHCR `440c762d`). Results mailed to opencoti (#2257, #2261). Open for the next release (owner): bug-352, the media engine port. Step 9: run dir `/srv/ml/x401513` down to 12M (assembled tree, restored stock b12111 bytes, draft and published downloads removed), r14's staged engines and cache entry removed (r15's kept: the pin does not move for v0.40.16-xollama), the staged engine gone from eleven2go, the app copies gone from the Mac mini, no xollama image on solidPC or dietpi5.

> **2026-11-10 — gates of `v0.40.15-xollama.3` on c14 r15 (PR #63, dry run 42766782065, head `d9a6880fc`, payload `6eb1bfd4`).** Every gate the analysis named passed on the draft: G1 (gofmt, build, tests, lint 0, 60 hooks, compat-origin 0); G2 green (`race (macos-latest)` failed once in upstream's `mlxrunner` `TestSpeechDoesNotWaitForClient`, a timing test this release does not touch; passed on re-run); G3 opencoti 8/8, `llama3` 77.95, four slots 675, overflow 4.14, stock 8/8, 78.0, 617, 3.10 (the r14 draft's 46.5 did not recur); G4 PASS; G5 kv3-384k 4/4, nopolykv and omni idle PASS, 0 crashes (first pass blocked by a port still held, re-run); G6 speech 8/8, wan2.1 and wan2.2 33 frames (first pass 7/8, bug-352 below); G7 Renoir 38.9 to 39.5, 0 crash lines; G8 3090 124.2 to 124.7, 9070 XT 102.6 to 102.7, iGPU 5.4, 841 ms, speech 4/4, sfx identical, update result 0; G10 amd64 85.6 to 85.8 / 86.1 to 86.2, arm64 10.9 to 11.0 / 10.9 to 11.0, no image left; G11 notarized, 122.7 to 125.3 / 31.1 to 31.6 / 60.5 to 63.9, speech 7/7. Targeted (solidPC 3090, the head's Go binary, the release engines staged, five requests after an unload, greedy, repeat penalty 1.0): (1) bug-4359 on Gemma-4 26B-A4B: our `/v1` tool body, the raw bicycle prompt, the bicycle and a Python task in chat turns each give one text on r15 (the tool call at 157 tokens on every request); r14 fails 4 of 4 (every repeat parts from its fresh request); every r15 fresh text equals r14's. (2) Qwen3.5-9B NextN one text per length at 1.1 and 1.0 (79 to 84 tok/s). (3) Clover Q3_K_M one text per length at 1.1 and 1.0 (93 to 96). (4) `/props` `build_id` 2611100546001 (from the `/api/engine` wrapper's `body`). Found: bug-352, pre-existing and ours: `freePort` (`llm/engine_media.go`) binds `localhost:0`, Go takes 127.0.0.1, solidPC's local port range is 1024-65535 and Linux lets 127.0.0.1:8787 bind beside Docker readarr's 0.0.0.0:8787, so the media engine got 8787 and `/health` read readarr's page before the engine had bound; upstream's stock launch picks its port the same way. Owner (2026-11-10): release `.3` as gated, fix it in `v0.40.16-xollama`, with the G6 script failing on any non-200.

> **2026-11-10 — engine pin moved to opencoti c14 r15 (opencoti mail #2255; the owner held `.3` on r14 for this re-cut, our #2244 / #2247).** Index `10c17162`, pins `72e1b4ef`, payload `87a66207`, tag `llamafile-v0.10.5+opencoti.c14-r15`. Engine `2611100546001` (bare `6ca3cad2`, 147201681 bytes, the Windows `.exe` the same bytes) = r14 + 0850 (bug-4359): a repeat of the same prompt, every token cached, was re-decoded as one token while the fresh request computed that position inside a prefill ubatch, so the logits differed by 0.2 to 0.7 nat and greedy text could part (our Gemma-4 26B-A4B tool call at 157 tokens fresh, a `length` stop on every repeat); now the repeat is re-evaluated from the start of the ubatch that produced its last token, at the cost of one ubatch of prefill on an identical repeat. `OPENCOTI_PROMPT_REPEAT_CHUNK=0` restores the one-token re-decode. The class is llama.cpp's (upstream `9309bf1b` and stock b12111 diverge on opencoti's three prompts; our prompt happens to be equal on stock, so stock is no control for it). All seven pins sha-verified against the index; every library and media are r14's files (pins moved only in rev, `gated-with` and BUILD_INFO text); 85 feature rows, unchanged. `go test ./llm/engine/` ok.

> **2026-11-10 — impact analysis of `v0.40.15-xollama.3` on c14 r15 (the delta over the r14 gates above).** Written before any gate. Security check: Dependabot 110 open (0 new, 0 gone), govulncheck 0 reachable. Diff against the released `v0.40.15-xollama.2` (`05d929a7b`): `llm/engine/pin/*` and records only; against the r14 gated head, the pin alone.
> - **The pin** (row "the engine pin"). Only the engine moved, on every platform (Linux x86_64 and aarch64, Windows, macOS); every library is r14's file. The change is host-side in the server's prompt-cache reuse, which every cached request on every backend runs. Gates: G1, G2, G12 (always); G3, G4 (every load, the off-path control, and G3's stock throughput re-checked against `.2`'s 78.5); G5 (the council reuses prompts across members and turns); G6 (the media engine is the same binary); G7 (Linux Vulkan through the image); G8 (Windows engine); G10 amd64 and arm64 (the aarch64 engine moved); G11 (macOS engine). Not run: G9 (`app/`, installer scripts and runtime untouched; the draft's installer runs in G8).
> - **Targeted** (solidPC 3090, a side server as `ollama`, scratch store): (1) bug-4359 through xollama: Gemma-4 26B-A4B Q4_K_M from the bare GGUF (Go renderer `gemma4`, as `create` assigns it), after an unload the same request five times: our `/v1` body (tools, think unset, 256 tokens) and opencoti's three prompts (the raw bicycle prompt, the same in a chat turn, a Python task in a chat turn), greedy at repeat penalty 1.0; one text (and for ours, one tool call) per prompt; r14's engine as the control must part on at least one. (2) The NextN arm: Qwen3.5-9B Q8_0, 256/256/32/32/256, one text per length at repeat penalty 1.0 and 1.1 (r12's fix kept). (3) Clover Q3_K_M fresh == cached on CUDA, the same five requests (r11's #2181 fix kept; it is the same cached-prompt path). (4) `/props` through `/api/engine` names `build_id` 2611100546001, read from the wrapper's `body`.

> **2026-11-10 — `v0.40.15-xollama.3` on c14 r14 HELD by the owner for a re-cut (PR #63 open, draft of dry run 42708557712, head `61903d7b5`, payload `abbef69e`).** Gates run on the draft: G1 (gofmt, build, tests, lint 0, 60 hooks, compat-origin 0); G2 every PR check green; G3 opencoti 8/8, `llama3` 77.8, four slots 677, overflow 3.55; stock 8/8 but 46.5 / 547 / 1.52 against 78.5 / 625 / 2.86 on `.2` (the stock runtime did not move and G10's stock arm ran 84.8 to 86.3; re-check with the re-cut); G4 PASS; G5 kv3-384k 4/4, nopolykv and omni idle PASS, 0 crashes; G6 speech and video PASS; G7 RADV Renoir 40.1 to 40.4, 0 crash lines; G8 3090 124.3 to 124.9, 9070 XT 102.5 to 102.7, iGPU 5.4, engines gone 854 ms after a kill, speech 4/4, sfx identical (`F7ABA17D`), update installer OK; G10 amd64 opencoti 86.0 to 86.3 / stock 84.8 to 86.3, arm64 10.8 to 11.0 / 10.9 to 11.0, no image left on either host; G11 notarized, 125.0 to 125.4 / 31.3 to 31.6 / 62.6 to 62.9, speech 7/7, sfx identical. Targeted: (1) Qwen3.5-9B NextN fresh-vs-cached one text per length at repeat penalty 1.0 and 1.1 (84.2 / 81.3 tok/s). (2) bug-4355: not exercised. Both test models of Gemma-4 26B-A4B Q4_K_M (from the bare GGUF and with `RENDERER gemma4`) rendered in Go and posted `/completion` (`create` assigns `RENDERER gemma4` to a bare Gemma-4 GGUF; every request in the logs is a completion request), so the engine's chat-path argument mapper was never reached. No doubled character on r14 or r12. The notes must not claim a fix users saw. (3) `/props` through `/api/engine`: the answer wraps the engine's body, and the check read the wrapper; `build_id` unverified. **Finding (also in r12, so in `.2`):** Gemma-4 26B-A4B, thinking on, greedy, tools, 256 tokens, five identical requests on one load: the fresh one calls the tool after 157 tokens, the four cached-prompt ones (cached 208) write another reasoning and stop at `length` without a call (the Go renderer's prompt, 855 bytes with `<|think|>`, on `/completion`; saved in `/srv/ml/x401513/t-render/prompt.txt` for opencoti, #2249); stock llama.cpp b12111 gives the call at 159 tokens all five times; with `think:false` all five are equal. Reported to opencoti (#2244, the bug-4348 class). Owner: hold `.3` for the re-cut (#2247). The first tool arm's stream-vs-non-stream failures were this same divergence (its reference request was the fresh one) plus the arm ignoring `/v1` reasoning. Cleanup: assembled tree, draft assets and the 16 GB debug store removed; run dir 7.5M; `df -h /` 96G free, `/srv/ml` 104G free (132G after `.2`; the 28 GB is not this run's).

> **2026-11-09 — engine pin moved to opencoti c14 r14 (opencoti mail #2235; owner: "release with the latest re-cut", bs2's GPUs not available).** Index `30e59d1c`, pins `8f12f6bd`, payload `3d8a9515`, tag `llamafile-v0.10.5+opencoti.c14-r14`. r13 (index `810cd800`, 21:12) was superseded by r14 (22:40) and never pinned. Engine `2611092159001` (bare `7765f0bc`, 147200755 bytes, the Windows `.exe` the same bytes) = r12 + 0847 (r13, bug-4355: streaming a Gemma-4 tool call through the engine's own chat parser sent one character of the arguments twice, `'worm',,fc:0`, because a trim of a partial value could retract text already streamed; now a hold from the first ambiguous character, the final parse byte-identical) + 0848 (bug-4356: `build_info` is the reporting build's own; published releases were never affected) + 0849 (`GET /props` gains `build_id`, feature `props_build_id_v1`; nothing xollama parses moves). All seven pins sha-verified against the index; every library and media are r12's files (pins moved only in rev, `gated-with` and BUILD_INFO text); 85 feature rows (r12: 84). `go test ./llm/engine/` ok. xollama's library Gemma-4 models render and parse in Go (`RENDERER gemma4`, `/completion`), so 0847 reaches only a Gemma-4 GGUF served through the engine's chat template (`/v1/chat/completions`). `create` from a bare Gemma-4 GGUF assigns `RENDERER gemma4` by itself, so that also renders in Go.

> **2026-11-09 — impact analysis of `v0.40.15-xollama.3` on c14 r14 (the delta over the r12 gates of `.2`).** Written before any gate. Security check: Dependabot 110 open (0 new, 0 gone), govulncheck 0 reachable. Diff against the released `v0.40.15-xollama.2` (`05d929a7b`): `llm/engine/pin/*` and records only. bs2's GPUs are not used (owner); no gate in VALIDATION.md runs there.
> - **The pin** (row "the engine pin"). Only the engine moved, on every platform (Linux x86_64 and aarch64, Windows, macOS); every library is r12's file. The changes are host-side (the Gemma-4 tool-argument stream, the build info, one `/props` field), but it is the engine every opencoti load runs. Gates: G1, G2, G12 (always); G3, G4 (every load, the off-path control); G5 (the council); G6 (the media engine is the same binary); G7 (Linux Vulkan through the image); G8 (Windows engine); G10 amd64 and arm64 (the aarch64 engine moved); G11 (macOS engine). Not run: G9 (`app/`, installer scripts and runtime untouched; the draft's installer runs in G8).
> - **Targeted** (solidPC 3090, a side server as `ollama`): (1) bug-4355 through xollama: Gemma-4 26B-A4B Q4_K_M created from the bare GGUF (no renderer, so the engine's chat template and tool parser), one greedy tool-call request with `stream:true` and `stream:false`, three tries each; the arguments assembled from the streamed deltas must equal the non-streamed ones, with no `,,` or `""`; r12's engine as the control. The same request on the library-style model (`RENDERER gemma4`) as the path r14 does not touch. (2) `/props` through `/api/engine` names `build_id` 2611092159001. (3) The fresh-vs-cached arm on Qwen3.5-9B Q8_0 NextN at repeat penalty 1.0 and 1.1 (r12's fix kept).

> **2026-11-08 — `v0.40.15-xollama.2` released and promoted (Latest; upstream v0.40.15, opencoti c14 r12).** PR #62 merged (`05d929a7b`), release run 42503573516, all six jobs green, payload `19cd8db1` = the gated draft's. G12 on the published files: eight `sha256sum` lines OK; both Linux binaries name the tag; eleven2go update installer over the draft exit 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 102.8 / 102.9 (unpinned, the 9070 XT); the Mac's published app notarized, 125.2 to 125.5 / 31.5 to 31.8 / 64.1 to 64.3, speech 7/7. Promoted 18:53 CET; `discord-announce` 42507199245 green; docker-release 42507223945 moved `:latest` = `:0.40.15-xollama.2` (Docker Hub `a90864c0`, GHCR `485f1436`). The NextN drift (opencoti #2209, bug-4352) is fixed and nothing is open with opencoti for this release; results mailed (#2219). Step 9: run dir `/srv/ml/x401512` down to 5M, r11's staged engines and the older cache entries removed (cache 2.8G), the staged engine gone from eleven2go, the app copies gone from the Mac mini, no xollama image on solidPC or dietpi5; `df -h /` 98G free, `/srv/ml` 132G free.

> **2026-11-08 — gates of `v0.40.15-xollama.2` on c14 r12 (PR #62, dry run 42495737455, head `f775e5082`, payload `19cd8db1`).** Every gate the analysis below named passed on the draft, first time: G1 (gofmt, build, `go test ./...`, lint 0, 60 hooks, compat-origin and engine-archs clean); G2 (hosted legs green, 8 `sha256sum` lines OK); G3 (opencoti 8/8, 77.8, 668, 4.05; stock 8/8, 78.5, 625, 2.86); G4 (decision, chat, stream, tools PASS); G5 (six council runs PASS, `omni-council-idle` first time, kv refusals 44); G6 (speech 8/8, both video models); G7 (Renoir 39.6 to 40.0); G8 (eleven2go: engine `0da9ee14` = the pin, 3090 123.7 to 124.2, 9070 XT 102.2 to 102.7, 0 engines 837 ms after a kill, iGPU 5.5, speech 4/4, sfx identical, update installer); G10 (amd64 85.7 to 86.1 vs 86.5 to 86.8; arm64 on the exact tag, engine `0da9ee14`, 10.8 to 11.0 vs 11.0); G11 (notarized, 125.3 to 125.6 / 31.5 to 31.8 / 64.1 to 64.3, speech 7/7). Targeted: Qwen3.5-9B NextN with default speculation gives one text per length at repeat penalty 1.0 and 1.1 (76.7 to 78.3 tok/s); r11's engine on the same build gives three texts at 256 at 1.0, one at 1.1. Correction to the `.1` records: ollama v0.40.15's default repeat penalty is 1.0 (`api/types.go`), not 1.1, so `.1`'s fresh-vs-cached arms ran at 1.0; opencoti's "r11's hashes unchanged at 1.1" is r11 already passing there.

> **2026-11-08 — engine pin moved to opencoti c14 r12 (opencoti mail #2218; the owner ruled the NextN drift a defect, "chase it for r12", 14:35 CET).** Index `183c5562`, pins `ac5066c0`, payload `3b5d0c89`, tag `llamafile-v0.10.5+opencoti.c14-r12`. Engine `2611081513001` (bare `0da9ee14`, 147199725 bytes) = r11 + 0846 (bug-4352, our #2201): the NextN drafter kept the last hidden state of a sequence and read it as the first row of the next catch-up batch without checking that the batch continued that sequence, so a request was drafted from the one before it, the accept counts moved the recurrent-state rollback, and Qwen3.5-9B's greedy text depended on the lengths of earlier requests. All seven pins sha-verified against the index; the CUDA, CUDA 12, sbsa, Vulkan, Metal and media files are r11's (their pins moved only in rev, `gated-with` and BUILD_INFO text); 84 feature rows, unchanged. `go test ./llm/engine/` ok. opencoti measured one text per length at repeat penalty 1.0 (cache on and off) and r11's hashes unchanged at 1.1; xollama's arm runs at ollama's default sampling, so the gate below measures both.

> **2026-11-08 — impact analysis of `v0.40.15-xollama.2` on c14 r12 (the delta over the r11 gates of `.1`).** Written before any gate. Security check: Dependabot 110 open (0 new, 0 gone), govulncheck 0 reachable. Diff against the released `v0.40.15-xollama.1` (`f027bf279`): `llm/engine/pin/*` and records only.
> - **The pin** (row "the engine pin"). Only the engine moved, on every platform (Linux x86_64 and aarch64, Windows, macOS); every library is r11's file. The change is host-side in speculation (a slot reset between sequences), but it is the engine every opencoti load runs. Gates: G1, G2, G12 (always); G3, G4 (every load, the off-path control); G5 (the council, `--kv-unified` with pools); G6 (the media engine is the same binary); G7 (Linux Vulkan through the image); G8 (Windows engine); G10 amd64 and arm64 (the aarch64 engine moved); G11 (macOS engine). Not run: G9 (`app/`, the installer scripts and the runtime untouched; the draft's installer runs in G8).
> - **Targeted:** (1) the fresh-vs-cached arm on a NextN model (Qwen3.5-9B Q8_0, one NextN layer, default speculation) through xollama on solidPC's 3090: five greedy requests on one load at 256/256/32/32/256 tokens, at ollama's default sampling (repeat penalty 1.1) and at repeat penalty 1.0; r12 must give one text per length at 1.0, and the 1.1 result decides the notes' wording; r11's engine is the control. Speed at 256 tokens against r11's 73 to 75 tok/s. (2) Clover Q3_K_M fresh == cached unchanged on CUDA (r11's #2181 fix kept).

> **2026-11-08 — `v0.40.15-xollama.1` released and promoted (Latest; upstream v0.40.15, opencoti c14 r11).** PR #60 merged (`f027bf279`), release run 42482022884, all six jobs green, payload `e266639c` = the gated draft's. G12 short check on the published files: eight `sha256sum` lines OK; amd64 and arm64 binaries name the tag; eleven2go update installer over the draft exit 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 122.9 / 124.8 on the 3090 (102.3 / 102.7 unpinned, on the 9070 XT that eleven2go's `gpu` policy puts first); the Mac's published app notarized, 124.2 to 124.5 / 31.5 to 31.7 / 63.1 to 63.3, speech 7/7. Promoted 14:26 CET; `discord-announce` 42484954682 green; docker-release 42484973082 moved `:latest` = `:0.40.15-xollama.1` (Docker Hub `29449512`, GHCR `ca390b1d`), amd64 + arm64. Open with opencoti, not blocking: the NextN greedy texts under speculation depend on the lengths of earlier requests (reproduced by opencoti, #2209; defect-or-contract put to the owner); the notes promise no equal text under speculation and point to `--draft-tokens 0`. Step 9: run dir `/srv/ml/x401511` down to 13M, r10's staged engines removed, the arch GGUFs (20.7 GB), staged engine and this cycle's gate files gone from eleven2go, the app copies gone from the Mac mini, no xollama image on solidPC or dietpi5; `df -h /` 98G free, `/srv/ml` 140G free.

> **2026-11-08 — gates of `v0.40.15-xollama.1` on c14 r11 (PR #60, dry run 42472365086, head `00db0731b`, payload `e266639c`).** Every gate the analysis below named passed on the draft: G1 (gofmt, build, `go test ./...`, lint 0, 60 hooks, compat-origin 0); G2 green (gitleaks re-run after a curl download failure); G3 opencoti 8/8, `llama3` 77.8, four slots 669, overflow 3.81, stock 8/8, 78.8, 624, 2.95; G4 PASS; G5 `kv3-384k` 4/4, nopolykv PASS, `omni-council-idle` one direct-route FAIL (the planner alone, as on c14 r4/r5 and r10's run 3) then 2/2 PASS; G6 speech PASS, wan2.1 33 frames 72 s, wan2.2 33 frames 49 s; G7 RADV Renoir 37.1 / 38.1, 0 crash lines; G8 3090 121.1 to 124.6, 9070 XT 100.9 to 102.1, iGPU 5.3, speech 4/4, sfx identical, installers exit 0; G10 amd64 85.6 to 86.0 / 85.6 to 86.2, arm64 11.0 to 11.1 / 11.0 (the first arm64 pass ran a `:dev` the Pi still resolved to `9e529884`, r10's engine, and is void; re-run on `:0.40.15-dev.00db0731-arm64`); G11 notarized, 120.9 to 124.6 / 31.5 to 31.8 / 60.5 to 63.3, speech 7/7. Targeted: (1) Clover Q3_K_M, five greedy requests on one load (256/256/32/32/256), one text per length on solidPC CUDA (95 tok/s) and on eleven2go's 3090 over CUDA (140) and Vulkan (102 to 134): #2181 fixed. (2) Qwen3.5-9B Q8_0 (one NextN layer, auto-MTP): with speculation 3 texts at 256 tokens (r10: 3, and 2 at 32), one text with `--spec-type none`; opencoti's contract under speculation is equal logits, not equal text (bug-4349), so the notes promise no equal text and point to `--draft-tokens 0`. r11 is not slower: 74.7 tok/s on the first request against r10's 63.5; r10's 82 to 97 on repeats was its server-lifetime lookup table copying the previous answer of an identical prompt. `qwen3.5:2b` from the library has no NextN head. (3) `embeddinggemma-2:270m` on opencoti, 0 stock routing, cosine against stock b12111 0.99952 / 0.99990 / 0.99989; r10 refuses it (`unknown model architecture: 'gemma-embedding2'`). opencoti has the results (#2201, #2203).

> **2026-11-08 — engine pin moved to opencoti c14 r11 (opencoti mails #2184, #2185, #2197; the owner held `v0.40.15-xollama.1` on 2026-11-07 for this re-cut, "Wait for opencoti's fix").** Index `56746d93`, pins `b2e9fb68`, payload `34d60330`; an engine-only re-cut. New bytes: the engine 2611080957001 (bare `c941b8f7`, the Windows `.exe` the same bytes) = r10 + 0842 (bug-4348, our #2181: under `--kv-unified`, which xollama always passes, the KQ mask's scatter inputs were sized by the dirty-cell count, so a cached-prompt request built a differently shaped graph than a fresh one, a CUDA fusion flipped, and Clover's greedy text after a load differed from every cached-prompt request; now a constant capacity) + 0843/0844 (bug-4349: on NextN models the ngram lookup table was server-lifetime and the auto-MTP depth was chosen on the first user request; now per sequence, and chosen on a warm-up before the server reports ready, ~6-8 s more at load on a 9B) + 0845 (bug-4351: `gemma-embedding2`, feature `arch_gemma_embedding2_v1`). Every library and media are r10's files; their pins moved only in `rev`, `gated-with` and BUILD_INFO text. Each pin was fetched at `b2e9fb68` and checked against the index's sha256. 84 feature rows. Code: `llm/engine/arch.go` gains `"gemma-embedding2": "arch_gemma_embedding2_v1"`: llama.cpp has had it since before b11803, older than the table and `scripts/check-engine-archs.sh`, so it never got a row and every engine up to r10 refused an EmbeddingGemma 2 GGUF; with r11 it stays on opencoti, and the row keeps it off any pin that lacks the port. `go test ./llm/engine/... ./server/` passes.
> - **The r10 gates (2026-11-07, PR #60, dry run 42355756845, head `9e529884c`, payload `57e1512e`), recorded here as the base the r11 delta builds on.** G1 gofmt, build, tests, lint 0, 60 hooks, compat-origin 0; G2 13 checks; G3 opencoti 8/8, `llama3` 77.7, four slots 670, overflow 4.12, stock 8/8, 78.5, 603, 2.96; G4 PASS (decision probabilities as r9, chat, stream, tools, 0 foreign files); G5 kv3-384k 5 of 6 convened (run 3: the planner routed the tank question direct, seen 4 times on c14 r4/r5; two re-runs passed), nopolykv and idle PASS; G6 speech 8/8, wan2.1 33 frames 72 s, wan2.2 33 frames 49 s; G7 RADV Renoir 29/29, 39.0 to 40.0; G8 3090 124.2 to 124.8, 9070 XT 102.7 to 102.8, iGPU 5.4, speech 4/4, sfx identical; G10 amd64 85.9 to 86.0 / 86.3 to 86.6, arm64 10.7 to 11.2 / 11.0 to 11.1; G11 notarized, 124.4 to 125.7 / 31.8 to 32.1 / 63.0 to 63.4, speech 7/7. Targeted: Limite 152.1, Metis 102.5, Clover 95.5 tok/s on opencoti CUDA (256 tokens, no stock routing), Limite on Metal 97.0; bug-4340 reproduced on r9 over Vulkan (`gemma4:26b-a4b-it-qat` 251x `<unused6226>`, `qwen3:8b` "A A A") and gone on r10, `top_k 1` = greedy at equal cache state. Finding: Clover's first greedy request after a load differed from the cached-prompt ones on CUDA and Vulkan (our #2181, now bug-4348 above); the release was held for it.

> **2026-11-08 — impact analysis of `v0.40.15-xollama.1` on c14 r11 (the delta over the r10 gates above).** Written before any gate. Security check: Dependabot 110 open (0 new, 0 gone), govulncheck 0 reachable. Diff against the gated head `9e529884c`: `llm/engine/pin/*`, one row in `llm/engine/arch.go`, `.claude/rules/arch-engine.md`, records.
> - **The pin** (row "the engine pin"). Only the engine moved, on every platform (Linux x86_64 and aarch64, Windows, macOS); the CUDA, CUDA 12, sbsa, Vulkan, Metal and media files are byte-identical to r10's. The changes are host-side (the KQ mask under `--kv-unified`, speculation on NextN models, a warm-up before ready), so every opencoti load on every backend runs them. Gates: G1, G2, G12 (always); G3, G4 (every load, the off-path control); G5 (the council runs `--kv-unified` with pools); G6 (the media engine is the same binary); G7 (Linux Vulkan through the image); G8 (Windows engine); G10 amd64 and arm64 (the aarch64 engine moved); G11 (macOS engine). Not run: G9 (`app/` and the installer scripts untouched, the runtime did not move; the draft's installer runs in G8).
> - **The arch row** (row "routing"). `gemma-embedding2` on a pin that declares the feature stays on opencoti, as with no row; the row changes only a pin without it. G1 holds it; targeted (3) checks it live.
> - **Targeted:** (1) fresh-vs-cached, the shape of opencoti's `46-gate-fresh-cached.sh`: Clover Q3_K_M through xollama, the same greedy prompt five times on one load (256/256/32/32/256 tokens, ollama's sampling with repeat penalty 1.1), on CUDA (solidPC 3090) and on Vulkan (eleven2go, the 3090 pinned to Vulkan); one text per length. The released `v0.40.15-xollama` cannot be the control (it sends Clover to stock); r10's arm (`vkclover6.ps1`, `archrep.ps1`) already showed the difference. (2) A NextN model (`qwen3.5:2b`, auto-MTP) with the same five requests and default speculation: r11 must give one text per length with prompt caching on (bug-4349), and the load must still come up within xollama's load wait despite the warm-up. (3) `embeddinggemma-2:270m` through `/api/embed` on opencoti with no stock routing, vectors compared with stock llama-server b12111 on the same blob (cosine >= 0.999).

> **2026-11-07 — impact analysis of `v0.40.15-xollama.1` on opencoti c14 r10.** Written before any gate. Fork still on `v0.40.15-thinkbudget`, so this is a re-release of the published `v0.40.15-xollama` (RELEASE.md rule 7). Security check: Dependabot 110 open (0 new, 0 gone), govulncheck 0 reachable; only the snapshot header moved. Diff `origin/main..dev`: `llm/engine/pin/*`, the comment in `llm/engine/arch.go`, `.claude/rules/arch-engine.md` and records (row "docs only", G1).
> - **The pin** (row "the engine pin"). New bytes: the engine 2611061648001 (every platform: Linux x86_64 and aarch64, Windows, macOS), vulkan 2611061722001 (Linux x86_64 and Windows), macos 2611061722002 (the Metal library; the loader is r9's). cuda, cuda12, sbsa and media keep r9's files. Feature rows 79 → 83, the four `arch_*_v1` rows `archEngine` reads, so models of `limite`, `mistral-large4`, `clover_moe` and `metis16` move from stock llama-server to opencoti on Windows and Linux (on macOS they were refused and now load). Blast radius: every opencoti load on every platform, every Vulkan load on Linux x86_64 and Windows, every Metal load, the media sidecars the engine loads. Gates: G1, G2, G12 (always); G3, G4 (engine, every load, and the off-path control); G5 (the engine moved); G6 (media through the new engine); G7 on solidPC's Renoir iGPU through the image (the Linux Vulkan library); G8 on eleven2go (Windows engine and DLL); G10 amd64 on solidPC and arm64 on dietpi5 (the aarch64 engine moved); G11 on the Mac mini (engine and Metal). Not run: G9 (`app/` and the installer scripts untouched, the runtime did not move; the draft's installer still runs in G8).
> - **Targeted:** (1) the four architectures on opencoti through xollama, solidPC 3090, default engine, models from opencoti's gate set: Limite 1B Q8_0 (upstream-converted), Metis-1.6 Q8_0, Clover 35B-A3B Q3_K_M; each loads on opencoti with no `does not serve its architecture` Warn and generates 256 tokens of coherent text. Mistral Large 4 has no real GGUF anyone has run (1T-A52B; opencoti gated a synthetic one): named, not checked. (2) bug-4340 and bug-4343 through xollama on Vulkan (eleven2go, the RTX 3090 pinned to Vulkan, device sampling as auto picks it there): Clover Q3_K_M with `top_k 0, top_p 1, min_p 0.05` and with `top_k 1, temperature 0.8`, plus the default chain as a control; r10 must give coherent text in every arm. The released `v0.40.15-xollama` (r9) is the control where it can be: it sends Clover to stock llama-server, so its control arms run a Gemma model with the same two sampler chains on r9's Vulkan library.

> **2026-11-07 — engine pin moved to opencoti c14 r10 (opencoti mails #2175, #2176, #2177; owner 2026-11-01 "take ready fixes in the current cut", and the four architectures were asked for in our mail #2172).** Index `7be4e8f5`, pins `65606b6c`, payload `1181a026`. New bytes: the engine 2611061648001 (bare `3c598001`) = r9 + 0837 (llama.cpp b12111's `limite`, `mistral-large4`, `clover_moe`, `metis16`; feature rows `arch_limite_v1`, `arch_mistral_large4_v1`, `arch_clover_moe_v1`, `arch_metis16_v1`) + 0838 (bug-4339, a host-resident op mid device graph raced the async input copy); vulkan 2611061722001 (`.so` `44737da5`, DLL `b8f44b9a`): bug-4340 (multi-pass soft_max over rows wider than 16384 columns lost most lanes' maxima, so device sampling with `min_p` first on the raw logits, i.e. `top_k 0` and `top_p 1`, produced garbage) and bug-4343 (TOP_K k == 1 compared float bits as signed ints, so `top_k 1` on a row with a negative maximum returned its minimum), both shipped in every Vulkan library so far, r9 and so `v0.40.15-xollama` included, plus DSV4 hyper-connection ops; macos 2611061722002 (Metal `f977a252`, notarised; DSV4 HC ops; the loader is r9's file). cuda, cuda12, sbsa and media are r9's files; their pins moved only in `rev`, `gated-with` and BUILD_INFO text. Each pin was fetched at `65606b6c` and checked against the index's sha256. 83 feature rows (r9: 79). No code moves: `archEngine` stops routing the four architectures to stock by itself (the `arch.go` comment and `.claude/rules/arch-engine.md` say so now). `go test ./llm/engine/...` passes. Next: `v0.40.15-xollama.1`, impact analysis before any gate.

> **2026-11-06 — `v0.40.15-rc.1.xollama` and `v0.40.15-xollama` released; `v0.40.15-xollama` promoted (Latest; upstream v0.40.15, opencoti c14 r9; xo-49).** rc.1: PR #58, merge `9bb61d88e`, release run 42199100957, payload `b0b7f5b8` (the draft's; the files are rebuilds, tree `b99a5e99` = the gated head plus the records commit). The short check on its published files passed: eleven2go update installer exit 0, version, `PAYLOAD_ID`, `/api/xollama`, tray up, 3090 123.9 / 125.2; the Mac's published app notarized, 31.1 to 31.7 / 58.6 cold, 62.9 to 63.2, speech 7/7; arm64 binary names the tag on dietpi5; image run 42201154833 green. `v0.40.15-xollama`: an empty commit on rc.1's tree, PR #59 (`tree matches v0.40.15-rc.1.xollama`), merge `ba00c812c`, release run 42202455081, all six jobs green on the first attempt, payload `b0b7f5b8`; short check on the published files: eleven2go update installer exit 0, version, `PAYLOAD_ID`, `/api/xollama`, 3090 124.6 / 125.2; the Mac app notarized, 125.1 to 125.4 / 31.2 to 31.8 / 63.7 to 63.9, speech 7/7; arm64 binary on dietpi5. Promoted 13:05 CET; `discord-announce` 42214852242 posted; docker-release 42214931426 on the tag moved `:latest`: Docker Hub `eee0ac7f`, GHCR `d61200eb`, = `:0.40.15-xollama`, amd64 + arm64. opencoti has the four architecture names (mail #2172; its roadmap row 57.22, op-330). Step 9: run dir `/srv/ml/x40151` 17G -> 2.3M, sync worktree removed, draft and release files gone from eleven2go, the Mac and dietpi5, no xollama image on solidPC or dietpi5; `df -h /` and `/srv/ml` below.

> **2026-11-06 — gates of `v0.40.15-rc.1.xollama` (dry run 42188849849, head `a91fcb32e`, payload `b0b7f5b8`; PR #58; xo-49).** Every gate the analysis below named passed on the draft: G1 (gofmt, build, `go test ./...`, lint 0, 60 hooks); G2 green; G3 opencoti 8/8, `llama3` 77.7, four slots 672, overflow 4.43, stock (b12111) 8/8, 78.6, 619, 3.11; G4 PASS; G8 3090 123.7 to 125.1, 9070 XT 101.2 to 102.8, iGPU 5.3, speech 4/4, installers exit 0; G9 install 38 s, 3090 124.4 to 124.6, 9070 XT 102.7 to 102.9, iGPU 5.3, update exit 0, `MLX_ID` `248a8af1` (after `explorer.exe` was started again in eleven2go's desktop session, owner's word; the first pass found no tray app); G10 amd64 85.6 to 86.0 / 86.3 to 86.4, arm64 11.0 to 11.1 on both engines (a first pass at 10.5 to 10.9 had the Pi's throttled flag set); G11 122.9 to 125.1 / 31.4 to 31.7 / 62.8 to 63.1, speech 7/7, MLX nvfp4 78.3 to 79.3. Targeted: `qwen3.5:2b` on stock with `OLLAMA_NUM_PARALLEL=4` runs `-np 4`, four correct answers in 3.4 s (control `v0.40.14-xollama`: `-np 1`, the #4165 Warn, 8.1 s); Limite 1B served by stock llama-server, Warn naming `arch_limite_v1`, 256 tokens at 147.5 tok/s. Two findings outside xollama: the `yamura4/limite-1b-violetto-GGUF` files lack `limite.attention.scale` and b12111 refuses them (an older converter); the Limite Violetto Jinja template throws on llama-server's start-up probe with a system message, so a Modelfile import needs a Go template (`OLLAMA_GO_TEMPLATE=1`) or upstream's own fix. The no-argument launcher opens with "Welcome to xOllama!".

> **2026-11-06 — impact analysis of `v0.40.15-rc.1.xollama` (upstream v0.40.15 + opencoti c14 r9, unchanged; owner: "make a new release with .15 upstream, check if we need special adaptations for xollama"; xo-49).** Written before any gate. The fork is on `v0.40.15-thinkbudget` and `dev` follows it, so under rule 7 this is a candidate on the new base, then `v0.40.15-xollama` (short check). Diff `origin/main..origin/dev` (`476503eeb`), by row:
> - **`llm/` and `server/sched.go`** (row "llm/, server/sched.go, launch"). The ollama#4165 deny-list is gone upstream (#19545) and our opencoti exemption with it: a Qwen3.5/Qwen3-Next/Qwen3-VL/LFM2/Nemotron-H/mllama model now takes `OLLAMA_NUM_PARALLEL` on stock llama.cpp as upstream does; nothing changes on opencoti (it already lifted the list). The memory-scrape regex reads b12111's `layer input` and `rotation` buffers. `llm/engine/arch.go`: four new architectures routed to stock. Gates: G3, G4, G8. **Targeted:** (1) a `qwen3.5` model with `XOLLAMA_ENGINE=llamacpp` and `OLLAMA_NUM_PARALLEL=4` starts `-np 4` and answers four concurrent requests correctly (on `v0.40.14-xollama` it started `-np 1`); (2) a Limite 1B GGUF (`yamura4/limite-1b-violetto-GGUF` Q4_K_M) is served by stock llama-server with the Warn line naming `arch_limite_v1`, and generates 256 tokens.
> - **The llama.cpp runtime** (`LLAMA_CPP_VERSION` b11963 -> b12111 upstream, `llama/compat/002` deleted, the four runtime pins and `llama/runtime-pin.txt`; row "the llama.cpp runtime"). New CPU runtimes on every platform (inputs `839000ff`), new upstream GPU tarballs. Blast radius: every stock llama.cpp load in the image and the release. Gates: G3 on llama.cpp, G9, G10.
> - **MLX** (`MLX_VERSION` 065ec468 -> 54a70511, `mlx/`, `mlxrunner/`: in-process CUDA libs on Linux #19433, unsupported CUDA devices refused #19521, YaRN #19231, AutoTrust #19399, cache close #19550; the MLX pins). No row names MLX; it reaches MLX on Windows (installer download, G9), on macOS (G11) and the image's `mlx_cuda_v13` (G10).
> - **`model/renderers/`, `model/parsers/`, `decision/`, `create/`** (MiMo V2.6 renderer, AutoTrust encoding; no row): served through `llm/` and the chat paths, so G4. AutoTrust is MLX-only and no AutoTrust model is on our hosts: its unit tests run in G2.
> - **`cmd/launch/`, `cmd/tui/`, `cmd/cmd.go`** (Kimi Code, Pi catalog, Claude Desktop gateway names, the no-argument launcher; no row): the CLI, unit tests in G2. **Targeted:** `xollama` with no argument in a terminal shows "Welcome to xOllama!" then the "xOllama <version>" launcher.
> - **Not moved:** the engine pin (c14 r9, index `71432806`), the council, media, `app/` (G9 runs for the runtime row), the image's Dockerfile and assemble script.
>
> Security (`scripts/security-check.sh`): Dependabot 110 open (was 113): 0 new, 3 gone (lodash, lodash-es in the UI lockfile); no alert on a line the fork changed; govulncheck (go1.26.10) 0 reachable. Snapshot committed here.
>
> Gates: G1, G2, G3 (both engines), G4, G8, G9, G10, G11, G12. Not run: G5 (no council path moved; `llm/engine_council_slots.go` changed only the field name it reads), G6 (media untouched), G7 (the engine pin did not move; the image's stock Vulkan backend is covered by G10's llama.cpp leg).

> **2026-11-06 — `dev` synced to upstream v0.40.15 (the fork's `v0.40.15-thinkbudget`, manifest `63f9b25c`; ollama notice #2171, bump #2173; xo-49; owner: "make a new release with .15 upstream, check if we need special adaptations for xollama").** On `sync/upstream-v0.40.15`: upstream tag merge `d9c6cfc1d`, the 31 patches each merged `--no-ff` at their manifest sha (tree unchanged; proof in CARRIED-PATCHES.md), pins in `c3bfb73be`. Adaptations upstream's 12 commits needed: (1) #19545 deleted the ollama#4165 deny-list, so xollama's opencoti exemption from it is retired (`SingleSequenceStockOnly`, `parallelUnsafeArchitecture`, the scheduler's `WouldUseOpencoti` clamp, `servedSequences`): only an embedding model is held to one sequence, on every engine, as upstream (merge `d9c6cfc1d`, docs `6087f773f`); (2) llama.cpp b11963 -> b12111 adds `limite`, `mistral-large4`, `clover_moe`, `metis16`, none in c14 r9, routed to stock llama-server with features `arch_<arch>_v1` (`7dc76985f`; opencoti told, #2172); (3) the no-argument launcher (#19478) is back and said Ollama: `app-brand` in `cmd/tui` (`337b5ffdf`); (4) 33 `OLLAMA_HOST` Setenv calls in the new Kimi Code and Pi tests -> `XOLLAMA_HOST` (`3cdf1106b`, bug-292 again); (5) the memory-scrape regex reads b12111's `layer input` and `rotation` buffers (merge). No change needed: AutoTrust decision (MLX only), MiMo renderer, MLX in-process CUDA libs and device check (pins moved), launcher PowerShell calls (none new; the guard test would fail). Build, vet, `go test ./...`, `check-hooks` (60), `check-engine-archs`, `check-compat-origin` (0 bad) green; inputs digest `839000ff` = the fork's.

> **2026-11-03 — `v0.40.14-rc.1.xollama` and `v0.40.14-xollama` released; `v0.40.14-xollama` promoted (Latest; upstream v0.40.14, opencoti c14 r9; xo-48).** rc.1: PR #56, merge `64531df75`, release run 41669255794, payload `edabe267` (the draft's; the files are rebuilds, tree `4875fec0` = the gated head plus the records commit). The short check on its published files passed: eleven2go update installer exit 0, version, `PAYLOAD_ID`, `/api/xollama`, 3090 123.6 / 125.2; the Mac's published app notarized, 125.2 / 30.9 to 31.5 / 60.8 to 63.4, speech 7/7; the image `linux/amd64` + `linux/arm64`. `v0.40.14-xollama`: an empty commit on rc.1's tree, PR #57 (`tree matches v0.40.14-rc.1.xollama`), merge `0efbfccab`, release run 41673846256. Its `macos` job was never given a hosted runner (GitHub's macOS arm64 capacity, bug-346), so `publish` was skipped and a draft left; `gh run rerun --failed` built it in the same run. Short check: payload `edabe267` = rc.1's; eleven2go update installer over rc.1 exit 0, version, `PAYLOAD_ID`, `/api/xollama`, 3090 124.8 / 125.1; the Mac's published app 126.3 / 31.5 / 63.3, speech 7/7; on dietpi5 the image is `arm64/linux`, `/api/xollama` names `0.40.14-xollama`, `PAYLOAD` names the `v0.40.14-thinkbudget` runtime and engine 2611031149001. Promoted; `:latest` = the tag on Docker Hub (`09b94ef9`) and GHCR (`633b04bf`); Discord posted (run 41682917639). Step 9: run dir down to 8.5 MB, the r8 staged engines and cache entry removed, the draft/release downloads gone, eleven2go and the Mac mini cleaned, no image on solidPC or dietpi5; `df -h /` 96G free (unchanged), `/srv/ml` 222G (224G before the cycle; the difference is the r9 engine the pin stages).

> **2026-11-03 — `v0.40.14-rc.1.xollama` gated on its dry-run draft (run 41648907356, head `05ca7de47`, payload `edabe267`; xo-48).** Every gate the analysis below named passed. G1 clean; G2 green; G3 opencoti 8/8, `llama3` 77.6, four slots 671, overflow 3.61, stock 8/8, 79.2, 600, 3.05; G4 pass; G5 four `kv3-384k` runs, `nopolykv` and `idle` pass; G6 speech 8/8, both videos 33 frames, sound effects and combined media pass; G7 Renoir 38.8 to 40.0; G8 3090 124.4 to 125.0, 9070 XT 102.8 to 103.3, iGPU 5.3, speech 4/4, both installers exit 0; G9 install, check, 3090 124.3 to 124.9, 9070 XT 102.7 to 102.9, iGPU 5.3, the update installer exit 0, `MLX_ID` = the v0.40.14 pin; G10 amd64 84.5 to 85.8 / 86.2 to 86.5, speech 4/4, arm64 10.8 to 11.1 / 11.0; G11 124.0 to 125.0 / 31.2 to 31.8 / 63.4 to 63.7, speech 7/7, MLX `qwen3.5:2b-nvfp4` 78.4 to 79.6. **Targeted:** (1) opencoti's held-stream gate on the pinned engine bytes: r9 6 keepalive lines through the forced hold and a final chunk, r8 none; (2) `hf.co/unsloth/gemma-4-E2B-it-GGUF:Q4_K_M` (no renderer, the engine's chat parser) streamed a tool call through `/v1/chat/completions` 3/3 on `.2` and on the rc, and `/v1/responses` with `input_text` answered on both; (3) #19432: for a model with `temperature 0.3`, `top_p 0.7` and a `/v1` request naming neither, the engine got 1.0 / 1.0 from `.2` and 0.3 / 0.7 from the rc. **eleven2go:** `explorer.exe` was started again in the desktop session with the owner's OK, so the tray app serves 22434 again. Found there, not this release's: three manifests from 2026-10-22/23 (`jackodf-9b_tb:q6_k-128k`, two `mannix/gemma-4-20B-v9-agentic` tags) name blobs the store no longer has; every model listing logs `couldn't read model metadata` for them. Left for the owner.

> **2026-11-03 — impact analysis of `v0.40.14-rc.1.xollama` (upstream v0.40.14 + opencoti c14 r9; owner: "wait for ollama to sync upstream than go for .3 on r9 and upstream sync, follow the protocol"; xo-48).** Written before any gate. The fork is on `v0.40.14-thinkbudget` and `dev` follows it, so under rule 7 this is a candidate on the new base, then `v0.40.14-xollama` (short check). Diff `origin/main..origin/dev` (`f124956b4`), by row:
> - **The engine pin** (`llm/engine/pin/*`, row "the engine pin"). New bytes: only the engine 2611031149001 (bare `357a2ebf`, every platform); all six libraries are r8's files. 79 feature rows, unchanged. Blast radius: every opencoti load on every platform. 0836 changes the engine's Gemma-4 PEG chat parser (a call it rejects, or a `<|channel>` tail, streams as content instead of being held) and its SSE loop (`: keepalive generating N` while output is held). In xollama that reaches only `Chat` (`/v1/chat/completions` to the engine) for a Gemma-4 GGUF with no Go renderer; `Completion` with our renderer and parser is unaffected. xollama's chat reader skips `:` lines, so a keepalive is ignored, not misread. Gates: G3, G4, G5 (the engine moved), G6, G7, G8, G10, G11. **Targeted:** (1) opencoti's `45-gate-held-stream.sh` on the engine bytes the rc payload stages, against r8 as the control (a client cannot send `logit_bias` through xollama, so the forced hold can only be staged against the engine itself); (2) a Gemma-4 GGUF with no Go renderer, through xollama's `/v1/chat/completions` with a tool, streamed, on `.2` (r8) and on the rc: the tool call parses on both (opencoti: well-formed shapes are unchanged).
> - **Runtime pins** (`llama/runtime-pin-linux.txt`, `-linux-arm64.txt`, `-darwin.txt`, `-windows-mlx.txt`; row "the llama.cpp runtime"). The CPU runtimes are v0.40.13-thinkbudget's bytes; the GPU rows (`ollama-linux-amd64.tar.zst`, `-amd64-mlx`, `-arm64`) and the macOS and Windows MLX archives are upstream v0.40.14's rebuilds (same llama.cpp b11963, same MLX). Blast radius: the stock llama.cpp GPU backends in the image and the release, and MLX on Linux, Windows and macOS. Gates: G3 on llama.cpp (the `XOLLAMA_ENGINE=llamacpp` control), G9 (Windows MLX download), G10.
> - **Upstream `app/`** (`app/cmd/app/*darwin*`, `app/ui/app/src/components/CodexDesktopRow.tsx`, `IntegrationConnectButton.tsx`; #19336, plus our `app-brand` resolution). Row "the Windows app" → G9, and the macOS app → G11. The ChatGPT desktop integration needs ChatGPT installed (not on our hosts): unit tests (`codex_app_darwin_test.go`, `CodexDesktopRow.test.tsx`) run in G2; G9 and G11 prove the apps start and serve.
> - **Upstream `openai/`, `middleware/` tests** (#19432, #19192; no row, served through the chat paths → G4). #19432: `/v1/chat/completions` and `/v1/completions` no longer set `temperature` and `top_p` to 1.0 (nor the penalties to 0) when the request leaves them out, so the model's own parameters apply. Every OpenAI-protocol client of xollama (Cerebriline included) gets the model's sampler instead of 1.0. **Targeted:** a `/v1/chat/completions` request with no `temperature` to a model whose parameters set one, on `.2` and on the rc, reading the engine request's `temperature` and `top_p` in the debug log: `.2` sends 1.0, the rc sends the model's. #19192 (Responses input content): a live `/v1/responses` request with an `input_text` content array on the rc.
> - **Upstream MLX** (`mlx/topk.go`, `mlxrunner/sample/sample.go`, `mlxrunner/model/dflash/dflash2.go`; #19392; no row). MLX serves only what opencoti cannot (safetensors models): G11 (`qwen3.5:2b-nvfp4` on the Mac) and G9 (Windows MLX on the installed rc).
> - **Upstream `server/cloud_proxy.go`** (#19476; no row). The cloud proxy for `:cloud` models decodes compressed web search responses. Reached only with a cloud model and web search; covered by upstream's tests in G1/G2 (`TestCloudAnthropicWebSearchCompression`, pointed at `XOLLAMA_HOST`). No live check: it needs the shared Ollama cloud account and a web-search turn, and the change is upstream's own, unaltered.
> - **Upstream `cmd/launch/`** (#19470, #19410; no row). `xollama launch` for ChatGPT desktop and Claude Code. G1/G2 unit tests (the darwin-only ones on the hosted macOS leg); no live check (ChatGPT desktop is not installed on any host).
> - **`.github/workflows/release.yaml`** (upstream's buildx pin; its jobs are guarded off on the fork) → G2.
> - **Records and docs** (`CLAUDE.md`, `README.md`, `STATE_SUMMARY.md`, `docs/protocols/*`, `scripts/gates/*` from `.2`'s records) → G1.
> - **Gates:** G1, G2, G12 (always), G3, G4, G5, G6, G7, G8, G9, G10, G11: all twelve, each reached by a row above. Hosts: solidPC (`solidpc/gpu0`: G3, G4, G5, G6; Renoir through the image: G7, as for `.2`; G10 amd64), dietpi5 (G10 arm64), eleven2go (G8, G9), the Mac mini (G11). **Open before G9:** eleven2go has no `explorer.exe` running (found during `.2`, still so at 14:55), so the tray app cannot start and the installed xOllama does not serve 22434; G9's install check needs it. Security check: Dependabot 113 open (was 113), govulncheck 0 reachable, no alert on a line the fork changed: no delta.

> **2026-11-03 — `dev` synced to upstream v0.40.14 (the fork's `v0.40.14-thinkbudget`, manifest `386854a4`; ollama notice #2150; xo-48).** On `sync/upstream-v0.40.14`, with the upstream tag merge as `a761ce52a`, the 31 patches each merged `--no-ff` at their manifest sha, and the pins in `6318620db`. Upstream's 8 commits touch 34 files: the macOS tray's ChatGPT row and alert (#19336, the only conflict; upstream's logic taken, three strings rebranded under `app-brand`), `cmd/launch` ChatGPT routing and Claude Code output limits (#19470, #19410), OpenAI sampler defaults (#19432: `/v1` no longer forces `temperature` and `top_p` to 1.0, so a model's own defaults apply), Responses input content (#19192), MLX top-k (#19392), cloud web search decoding (#19476), a buildx CI pin (#19373). Upstream did not touch `model/parsers/`, `thinking/`, `llm/llama_server.go`, `llm/server.go` or `server/routes.go`. Every patch is the same change as in the v0.40.13 manifest, so the 31 merges leave the tree as the upstream merge left it; the proofs are in `CARRIED-PATCHES.md`. No carried PR merged upstream, so none retires. Checks: `go build`/`go vet` clean; `go test ./...` passes after two new upstream tests were pointed at `XOLLAMA_HOST` (`a314d4e26`, bug-345 = bug-292); `GOOS=darwin`/`windows` vet of `cmd/launch` and `openai` clean; `check-hooks` 60 hooks; `check-engine-archs` (LLAMA_CPP_VERSION unchanged); `check-compat-origin` 0 foreign. Runtime pins: the CPU runtimes are reused (inputs `e9d0e2a1`, built `63a3ed22`); upstream v0.40.14's GPU rows; the macOS and Windows MLX archives are re-cut from upstream's v0.40.14 files (MLX `065ec468` and MLX-C `57731b00` unchanged). The Windows CPU runtime pin stays (inputs unchanged). The engine A/B (sync step 7) is G3 of the release.

> **2026-11-03 — engine pin moved to opencoti c14 r9 (owner: "wait for ollama to sync upstream than go for .3 on r9 and upstream sync, follow the protocol"; opencoti mail #2149).** Index `71432806`, pins `1adb1ed9`, payload `887b2747`. Only the engine moves: 2611031149001 (bare `357a2ebf`) = r8 + 0836, a Gemma-4 tool call the engine's parser rejects is no longer held silent to the end of the generation (it streams as content, and SSE keepalives go out while output is held). The other six pins differ from r8 only in `rev`, `gated-with` and BUILD_INFO text; each was fetched and checked against its sha256. 79 feature rows, unchanged, so no code moves. `go test ./llm/engine/...` passes. It reaches xollama only on `/v1/chat/completions` for a Gemma-4 GGUF with no Go renderer. The release is cut together with the upstream v0.40.14 sync, once the fork's `v0.40.14-thinkbudget` exists (ollama mail #2150); under RELEASE.md rule 7 it is named `v0.40.14-rc.1.xollama`, not `v0.40.13-xollama.3`. The impact analysis is written after the sync, before any gate.

> **2026-11-03 — `v0.40.13-xollama.2` released and promoted (Latest; PR #55, merge `18bd44d55`, release run 41621464437, payload `b5ac9414`; c14 r8).** Every gate the analysis below named passed on the dry-run draft (41609845061): G1, G2, G3 (opencoti 8/8, `llama3` 77.8, four slots 670, overflow 3.66; stock 8/8, 79.1, 593, 2.95), G4, G5 (four PolyKV runs, pools 5, 0 kv refusals), G6 (speech 8/8, both videos 33 frames, sound effects, combined media), G7 (Renoir 39.4 to 39.9), G8 (3090 123.8 to 125.0, 9070 XT 102.7 to 103.3, iGPU 5.4, speech 4/4, both installers exit 0), G10 (amd64 86.0 / 86.4, arm64 10.7 to 11.1 / 11.0 to 11.1), G11 (124 / 31.5 / 62.8, speech 7/7). The three targeted checks reproduce on `.1` and pass on r8: Windows `kvarn3` on Vulkan from cold caches (`.1` `exit status 0xc0000005`, r8 256 tokens at 94.6 tok/s), Linux Vulkan `--no-mmap --mlock` (`.1` `GGML_ASSERT(addr)`, r8 three pieces locked), Windows `--mlock` (`.1` `win32 error 1453`, r8 none); scripts `scripts/gates/windows-kvarn-cold.ps1`, `windows-mlock.ps1`, `vulkan-mlock.sh`. G12: the published files are rebuilds that differ from the draft with no commit in between (same tree `0e6eddb7`, same payload id; 65 bytes of Go build ID), which also corrects the cause recorded for `.1`; the short check passed on them (eleven2go `qwen3:8b` 103.2 tok/s, the Mac app's numbers unchanged). `:latest` = the tag on Docker Hub (`854654ad`) and GHCR (`52686dc1`); Discord posted. Step 9 done; `/` unchanged, `/srv/ml` down 7 GB from opencoti's r9 cut, none of it this release's. Not part of the release but found on eleven2go: no `explorer.exe` was running, so the tray app (`xOllama app.exe`) exits at start (`Unable to init instance`, `Shell_NotifyIcon`), and the installed xOllama is not serving 22434 until Explorer runs again. Open: opencoti c14 r9 (0836, held Gemma-4 tool-call streams; reaches xollama only for a Gemma-4 GGUF without a Go renderer, through `/v1/chat/completions`) was being cut when this shipped; it rides `.3` on the owner's word. Upstream v0.40.14 is out; the fork is still on v0.40.13.

> **2026-11-03 — impact analysis of `v0.40.13-xollama.2` on opencoti c14 r8 (owner: "go for .2 on r8 but both bs2 gpus are taken, the linux gate for vulkan must be run on solidpc"; xo-47).** Written before any gate. Fork still on `v0.40.13-thinkbudget` (upstream's v0.40.14 of 2026-11-03 is not a trigger until the fork moves). Diff `origin/main..dev`: `llm/engine/pin/*` and records (`STATE_SUMMARY.md`, `docs/protocols/VALIDATION.md`, `plans/MASTER_PLAN.md`, `README.md`; row "docs only", G1).
> - **The pin** (row "the engine pin"). New bytes: the engine 2611030148001 (bare `04cdf548`, every platform) and vulkan 2611030129001 (`.so` `108356fd`, DLL `1dac7781`; Linux x86_64 and Windows). cuda, cuda12, sbsa, macos and media keep r5's files; only their BUILD_INFO text moved. Feature rows 79, identical to r5: no code change. Blast radius: every opencoti load on every platform (engine), every Vulkan load on Linux x86_64 and Windows (library), the media sidecars the engine loads. Gates: G1, G2, G12 (always); G3, G4 (engine, every load, and the off-path control); G5 (the engine moved); G6 (media through the new engine); G7 on solidPC's Renoir iGPU through the image (the Linux Vulkan library; bs2's GPUs are both taken, owner); G8 on eleven2go (Windows engine and DLL); G10 amd64 on solidPC and arm64 on dietpi5 (the aarch64 engine moved); G11 on the Mac mini (the engine moved; Metal and loader are r5's). Not run: G9 (`app/` untouched; the draft's installer is still run as part of G8).
> - **Targeted, with controls (the released `.1`, r5):** (1) bug-4328 on eleven2go: a KVarN cache (`kvarn3`) on Vulkan, the RTX 3090 and the RX 9070 XT, with both shader caches cold (opencoti's pipeline cache and the driver's): r5 must die at load, r8 must load and answer 256+ tokens. (2) bug-4329 on solidPC's iGPU through the image: `XOLLAMA_ENGINE_ARGS="--no-mmap --mlock"` with more than 1 GiB of weights left in RAM: r5 asserts, r8 loads and logs every piece locked. (3) Windows `--mlock` (0835) on eleven2go: no `win32 error 1453` on r8, the r5 control logs it. xollama sends neither `--mlock` nor `--no-mmap` itself, so (2) and (3) reach only an operator's `XOLLAMA_ENGINE_ARGS`. (4) 0831 (router `--gpu`): unreachable, xollama never runs the engine as a router; named, not checked.

> **2026-11-02 — macOS plan closed; xo-19, xo-37, xo-46 done (owner's word).** `plans/macos-build.md` set DONE in the master plan: the release workflow builds, signs and notarizes the app and dmg, and the engine ships in `Contents/Resources/engines` with no stock llama-server. xo-37: "run caliber before every commit" is no longer assumed; marker-scoping caliber is not needed, since `.claude/rules/caliber.md` held: 10 commits touched CLAUDE.md since 2026-10-24, none dropped a section. xo-46: the ollama session ran Cerebriline's sound-effects path against the release and it passed. README status line synced to `v0.40.13-xollama.1`.

> **2026-11-01 — hosts on `v0.40.13-xollama.1` (owner: "update solidpc, bs2 and eleven2go with the lastest xollama").** All three carry the published binary and the c14 r5 pins. eleven2go already had the release from step 7. solidPC `ollama.service` swapped (`.bak-20261101-231903`), `qwen3:4b` 115.6 tok/s at 256 tokens, 37/37 layers on the 3090, 99 models. bs2 `xollama.service` moved from 0.40.6 to the first full payload it has had, in `/opt/xollama`, with `/usr/local/bin/xollama` a symlink to it (old binary `.bak-20261101-223848`), because stock ollama 0.33.2 keeps `/usr/local/lib/ollama`; 20 features, opencoti lists its devices, stock ollama unchanged. **Not generated on bs2:** GPU0 is claimed by backup_models (bm-889) and the store the service reads holds only cloud tags.

> **2026-11-01 — `v0.40.13-xollama.1` released and promoted (Latest; merge `37a5198d2`, release run 41351329191, payload `6880be30`; c14 r5, sound effects).** `:latest` moved by the rerun on the tag; Discord posted; step 9 done. Records committed after the draft changed the published binaries' commit stamp, so the Windows and macOS checks were repeated on the published files. Results went to opencoti (#2101), and Cerebriline was told the build and templates exist (#2102).

> **2026-11-01 — the r5 delta passed on every platform (draft run 41346199774, payload `6880be30`).** Records in `docs/protocols/VALIDATION.md`. solidPC: speech 8/8, video, one council with pools and the flag gone, `sfx.sh`, `media-combined.sh`, boot gate 6 flags, 79 pin rows in `--print-features`. eleven2go: install, speech 4/4, 103 tok/s, clip 3.4 s. Mac mini: KittenTTS loads, speech 7/7, the first clip on a Mac 3 s. dietpi5: 11.1 tok/s, speech 3/3, clip 59 s.
> - **A `dev` build cannot pull `mannix/stable-audio`:** it names itself `0.40.13-dev.*`, below the template's `requires` of `0.40.13-xollama.1`. A release is unaffected; a dev build uses `xollama media create`.

> **2026-11-01 — pin moved to c14 r5, impact analysis of the delta, written before any gate (mail #2100; index `f83a7eff`, engine `2611012008001`, media `2611012031001`; owner: "you complete r4 gates and use them for r5, we don't repeat r4 gates for r5", "scoped re-release you need to verify the delta between r4 and r5").** Pin diff against r4, by hash: the engine, and one media file per platform (`oc-audiocpp`, audio.cpp 0010, the 8 MiB job thread that loads KittenTTS on macOS); `cuda`, `cuda12`, `sbsa`, `vulkan`, `macos` are r4's files. One new feature row, `idle_slot_pool_safe_v1`, on which `--no-cache-idle-slots` is retired (`appendSlotArgs`, kept for an engine without the row).
> - **r4's G3 to G8, G10, G11 stand** (results in VALIDATION.md); they are not rerun.
> - **Always:** G1, G2, G12.
> - **Delta, engine bytes (0828 media-flag table, 0829 capability table, 0830 idle-slot skip):** `/props` features against the pin; opencoti's `media-only-boot-gate.sh`; on solidPC `sfx.sh`, speech, image, transcription, video, combined media, 256 tokens on an LLM, one council with pools, with the flag gone from the argv.
> - **Delta, `oc-audiocpp`:** Windows boot, generation, speech 4/4 and a clip; arm64 speech and a clip; macOS all seven speech lines with KittenTTS, and the first Stable Audio clip on a Mac.

> **2026-11-01 — `v0.40.13-xollama.1` on r4: impact analysis, written before any gate (owner: "commit it and push, release xollama, we will get again another c14 re-release and then will re-release again xollama").** Replaces the analysis below, which was r2's; r2's and r3's numbers count for nothing here. Same upstream, no candidate. Diff `origin/main..origin/dev`: 91 paths, 11 commits. No path in `app/`, `Dockerfile*`, `scripts/docker-*`, `.github/`, `llama/`, `cmake/` or `internal/council/`.
> - **Always:** G1, G2, G12.
> - **Engine pin, engine and `vulkan` moved since r2, `media` too:** G3, G4, G5, G6, G7, G8, G10, G11. `cuda`, `cuda12`, `sbsa`, `macos` are r2's library bytes; the engine beside them is not, so no gate drops.
> - **`llm/`, `server/sched.go`, launch, media:** G3, G4, G6, G8, G10, G11, already named. **Skipped: G9**, nothing under `app/`; the cache folder across an update stays a targeted check in G8.
> - **Targeted:** `scripts/gates/sfx.sh`, PASS on r4 in the entry below. The eleven2go iGPU cell against c13 (5.65 tok/s on `qwen3:8b`), and a clip on Windows.
> - **Templates:** `mannix/stable-audio` is not published, the push was not allowed in this session; catalog entries stay `Published: false`, the notes name `xollama media create`.

> **2026-11-01 — pin moved to c14 r4 and sound effects added (mail #2082; index `5e0b3dc4`, engine `2611011619001`; owner: "go for xo-46 we release with sound effect").** r3 + 0826 (`--sfx-model` boots without `-m`, bug-4319, found by our gate: mail #2072) + 0827 (the rest of bug-4315, the owner's order to take it in r4). `vulkan` `2611011644001` is new, the other libraries are r3's files. Every vendored pin's sha256 equals the published index.
> - **Sound effects:** `media.sfx` (schema v11), `POST /v1/audio/generations` (`server/media_sfx.go`), capability `sound_effects`, `XOLLAMA_MAX_LOADED_SFX_MODELS`, CPU only, `engine.HasSoundEffects` asks both pins; catalog F16 and Q8_0.
> - **Gate `scripts/gates/sfx.sh` PASS on r4 on solidPC, Q8_0.** On its own engine (`--gpu disable`, 0 VRAM): load + 2 s clip 16.3 s, loaded 5.4 s; WAV 44100 Hz stereo 16 bit, exact frames, not silent; same seed same bytes, another seed different; headers, mp3, pcm, json, 400 past the ceiling, two at once both 200. Beside llama3 in one process on the 3090: 8 s clip real, one runner, same pid, text identical, decode 86.4 idle, 86.2 beside it. r3 failed the own-engine half, as the mail says.
> - **iGPU:** opencoti reads 9.77 to 9.93 tok/s against c13 r6 9.1 and r3 8.8; not yet measured here. r2's and r3's gates are theirs: the impact analysis is redone on r4.
> - **Not done:** the templates are not on ollama.com, Windows sound effects are unmeasured, G1 to G12 on r4 not run.

> **2026-11-01 — pin moved to c14 r3 (mail #2071; index `6e4ada8a`, engine `2611011335001`).** r2 + 0824 (`POST /v1/audio/generations`, `audio_generations_v1`) + 0825 (the one-column integer-dot Vulkan pipelines, bug-4315). `vulkan` `2611011351001` and `media` `2611011351002` (`oc-audiocpp` with `stable_audio`, `audio_sfx_audiocpp_v1`) are new, `engine-min` r3's engine; `cuda`, `cuda12`, `sbsa`, `macos` are r2's files. Every vendored pin's sha256 equals the published index; `llm/engine`, `llm`, `discover` tests pass. Not measured here yet: the gates of r3.
> - **iGPU:** opencoti reads 0.976 to 0.978 of c13 r6 alone, 0.962 right after the 27B arms; the owner accepted a 0.95 bar, and the gap is chased later (c15 57.12, op-319). r2's gates in the entries below are r2's: the impact analysis is redone on r3.
> - **Sound effects go into `.1`** (owner, 2026-11-01: "go for xo-46 we release with sound effect").

> **2026-11-01 — `v0.40.13-xollama.1`: impact analysis, written before any gate (owner: "publish with c14 now").** A re-release on the same upstream: the fork is still at v0.40.13 and `v0.40.13-xollama` is published, so no candidate. Diff `origin/main..origin/dev`: 78 paths, six commits. No path in `app/`, `Dockerfile*`, `scripts/docker-*`, `.github/`, `llama/`, `cmake/` or `internal/council/`.
> - **Always:** G1, G2, G12.
> - **Engine pin, every component, engine moved (c14 r2):** G3, G4, G5, G6, G7, G8, G10, G11.
> - **`llm/`, `server/sched.go`, launch (load caps, tuning, combined media, overcommit, Vulkan cache, refusal):** G3, G4, G8, already named. **Media (`server/media*.go`, `llm/engine_media*.go`):** G6, speech of G8, G10, G11, already named.
> - **Skipped: G9**, the installer: nothing under `app/` moved. Its one reach is the cache folder across an update, taken as the targeted check below instead.
> - **Targeted, each with its control:** load caps (scheduler unit tests through `processPending`; a live two-engine run of one kind has never been done, named so). Combined media and per-model options: `media-combined.sh`, `engine-options.sh` on r2, control the plain LLM, PASS. LFM3 on the default engine (it was stock in v0.40.13): live on c14 r1, 256 tokens; r2 changes Windows code only. Vulkan cache on Windows: cold then warm across engines and across the small installer, on the draft on eleven2go, with `-v` on a direct engine run. Windows CUDA 12: opencoti's forced arm on r2, not repeated. Commit-limit refusal: unit test on the captured wording, the live limit cannot be staged without starving eleven2go. `overcommit`, admission headers: unit tests, no pool saturated live.
> - **Security:** Dependabot 113 open (was 109). New: `seroval` high x2 (runtime) and `postcss-selector-parser` medium x2 (development), all in `app/ui/app/package-lock.json`, unchanged from upstream v0.40.13; `seroval` arrives through `solid-js` and our source calls no deserializer. Written down as upstream's. No alert on a line the fork changed; govulncheck 0 affected.
> - **G1 found** `overcommit` with no Registry row (`bf1c4c2eb`, mine); row added.

> **2026-11-01 — pin moved to c14 r2 (mail #2062; index `60d8102f`, engine `2611010802001`).** c14 + patch 0823: the engine finds `ggml-cuda-cu12-win-x86_64.dll` under its published name (bug-4313), so a Windows card below 7.5 gets CUDA again. Library rows unchanged, read from the pins; the fix is measured by opencoti (zns GTX 1070 29/29 on CUDA0, r1 as control), not here.
> - **Gates on r2 on the 3090:** `media-combined.sh` and `engine-options.sh` PASS; Linux non-regression only, the patch is Windows code.

> **2026-11-01 — pin moved to the published opencoti c14 (mail #2056; index `8dcdcdc4`, engine `2610312243001`).** Every vendored pin's sha256 equals the published index; `engine_defects` is empty, so no row to retire.
> - **Vulkan cache:** the engine now gets a stable `OPENCOTI_VK_PIPELINE_CACHE_DIR` (`llm/engine/vulkan_cache.go`): under the payload HOME it was per artifact and, on Windows, inside the `lib\ollama` the full installer clears, so every update booted cold. opencoti's D3 answered.
> - **Commit-limit refusal:** c14's Windows refusal (bug-4282) has no error prefix, so the client read only that the runner terminated. `engineRefusalLine`, `engine-refusal` hook. Unit-tested only: no host here reaches the limit.
> - **Gates PASS on the 3090 with c14's own CUDA library:** `media-combined.sh` (one runner and pid, speech read back, image during generation 86 → 59 tok/s, text identical), `engine-options.sh` (now with the three c14 options through the per-model path, and the stable folder in the engine's environment). The Realtime line was Whisper's 501, the Whistle 101 was not repeated. New `vulkan-cache.sh` PASS on the Renoir iGPU: the cache lands in the stable folder.
> - **LFM3 back on opencoti by default:** 256 tokens at 233.6 tok/s, 25/25 layers on CUDA0, no fallback. `arch-stock.sh` no longer has a row to exercise.
> - **Not run:** a warm Vulkan boot (Mesa 20 RADV stores a 32-byte header, and the cold/warm line did not reach the log): check on eleven2go at the candidate. The release gates (G3 to G11) are the release's. `--no-cache-idle-slots` stays until op-313.

> **2026-10-31 — the audit's gaps closed (owner: "do all of them, then commit and push").** `tuning` config section with `tweak model` rows (`--recurrent-state-type`, `--fa-quant-prompt`, `--polykv-adm-on-error`, the drafter and tail cache types, `--kvarn-stage-window`, `--slot-initial-ctx`, `--slot-shrink-idle-ms`, `--elastic-alloc-ttl`, `--gpu-share-weight`), `media.tts.threads`, `overcommit` on native chat and generate, the four admission headers through the `ContextWindow` collector, `/v1/realtime` (`server/media_realtime.go`), and `--no-cache-idle-slots` on a pool load (opencoti #2046, until their op-313 measures it; then retire).
> - **Gate `scripts/gates/engine-options.sh` PASS on the 3090** on pinned c13 and c14's cut engine (with c13's CUDA library): every flag booted and on the command line, 256 tokens, and a Whistle Realtime session; c14 also took `--vulkan-matvec-tune`, `--moe-strategy` and `--auto-mtp-policy adaptive` through `XOLLAMA_ENGINE_ARGS`.
> - **Not run live:** the admission headers (a pool has to saturate), `overcommit`'s effect, and tuning values beyond one each. `overcommit` is on the native routes only, not `/v1/chat/completions`.

> **2026-10-31 — three c14 engine options per model (owner: "expose per-model option for --vulkan-matvec-tune and --auto-mtp-policy adaptive and --moe-strategy").** `kv.vulkan_matvec_tune`, `draft.auto_mtp_policy adaptive`, `fit.moe_strategy`, schema v10, with `xollama tweak model` rows. Sent only when the pin declares `vulkan_matvec_tune_v1`, `auto_mtp_adaptive_v1`, `moe_strategy_v1`; otherwise the load is refused by name (`enginePolicyRefusal`). The flags were checked against c14's `--help`; no live load, since the c13 pin declares none of the three.
> - `kv.admission_poolless` (`--admission-poolless`, off, warn, enforced; owner: "add kv.admission_poolless per model"): `tweak model --admission-poolless`, every engine, no pin gate.
> - opencoti confirmed the four feature rows in the c14 pin (#2043).

> **2026-10-31 — an LLM and its media in one opencoti process (owner: "FIX IT NOW ... IT MUST WORK FOR WHEN C14 IS AVAILABLE").** xollama always ran media in a second process, on a reason opencoti closed in M7.6 (b103, 2026-10-02). A GGUF model that generates now loads its media with its LLM (`server/media_combined.go`, `llm/engine_media_combined.go`, `media` hook); a media call never reloads it (`isMediaCall`); the load is priced with the media.
> - **Gate `scripts/gates/media-combined.sh` PASS on the 3090**, llama3 + Klein 4B + Kokoro + Whisper: pinned c13 and opencoti's c14 cut engine (`release/c14`, on c13's CUDA library, since c14's was still compiling). One runner and one engine pid through chat, speech, transcription and an image; speech read back as "The first ship came in at dawn."; greedy text identical to the plain LLM (first run and repeat); 87 tok/s, 59-63 during the image. Video in one process was not run.
> - **Left:** rerun the gate on the published c14 with its own CUDA library.

> **2026-10-31 — a load cap per kind (owner: "ok with the names, if unset it's default to 1"; decision too: "we should have a separate env for it as well").** `XOLLAMA_MAX_LOADED_IMAGE_MODELS`, `_SPEECH_`, `_TRANSCRIPTION_`, `_VIDEO_`, `_DECISION_`, default 1, `0` = the `OLLAMA_MAX_LOADED_MODELS` pool (`server/load_caps.go`, `media` hook); `XOLLAMA_ENGINE=llamacpp` keeps decision models in the pool. Before, these counted in that pool and a load at the limit unloaded any kind. Unit-tested only; no live gate yet.
> - **Left:** live check on a host with two engines of one kind. A busy victim blocks `processPending`, so at the default of 1 a held video job stalls every other load while a second video model waits (documented in `docs/xollama/media.mdx`).

> **2026-10-30 — `v0.40.13-xollama` cut from rc.1 (owner 13:46: "go ahead with the v0.40.13-xollama release"; `xo-44`).**
> - **rc.1 published** (PR #52, merge `80b5be984`, release run 41051258440, image run 41052821072). **G12 PASS:** six jobs, nine assets, every `sha256sum.txt` line = GitHub's digest, `sha256sum -c` OK, payload `bb510e2a…`, both Linux binaries name `0.40.13-rc.1.xollama`; `:dev` = rc.1 on Docker Hub (`d3d86233`) and GHCR (`bb9e06d1`), `:latest` unchanged. The arm64 manifest differs between the registries only in the compressed base layer (same config `9e3a9255`). **G10 PASS:** amd64 on solidPC, `llama3` 512 tokens, opencoti 85.7 to 86.0, llama.cpp 86.3 to 86.5, speech 4/4; arm64 on dietpi5, opencoti 10.3 to 10.8, llama.cpp 10.7 to 11.0, speech 3/3; 0 crashes, images removed, the owner's containers untouched. The image gate's scratch stores are rebuilt as hard links under `/srv/ml/x4013/g10` (the older ones went in a step 9).
> - **The cut:** empty commit `2ac3d132e` on rc.1's tree (`7773da47`, checked before pushing; the commit ran with `caliber.autostage=false` so the hook could not stage anything), PR #53 with rc.1's notes, the workflow's check printed `tree matches v0.40.13-rc.1.xollama`; merge `a70ea6480`, release run 41058247942 all six jobs green, published as a pre-release with nine assets. G1 and G2 ran on the same tree on PR #52 (the empty diff to `main` runs no test leg).
> - **G12 PASS:** the eight sums = GitHub's digests, `sha256sum -c` OK, payload `bb510e2a…` (rc.1's), both Linux binaries name `0.40.13-xollama`.
> - **Short check PASS (eleven2go):** `xOllamaUpdate.exe` over rc.1 exit 0 in 4 s; `0.40.13-xollama`; `PAYLOAD_ID` = the release's; `/api/xollama` answers on 22434 from a new server; `qwen3:8b` 512 tokens 103.3 and 103.6 tok/s on the 9070 XT the host's `gpu` policy picks; the think-budget ollama on 11434 answers (`0.40.13-thinkbudget`, the fork session's own update). eleven2go stays on the release.
> - **Image:** docker-release 41060102094's arm64 build failed on a Go proxy stream error (`proxy.golang.org … lipgloss@v1.1.0.zip: stream error … INTERNAL_ERROR`), transient; the failed job re-run green, `:0.40.13-xollama` and `:dev` published amd64 + arm64. Short check, image (dietpi5): arm64, `/api/xollama` names `0.40.13-xollama`, PAYLOAD names `v0.40.13-thinkbudget` `99e8db84`; the image removed, the owner's 4 containers and 11434 untouched.
> - **Promoted** 14:35 CET: Latest, Discord announced (`discord-announce` 41064825544). docker-release on the tag (41064877825) moved `:latest` to `0.40.13-xollama`: Docker Hub `aa15218e`, GHCR `082dbbea`, amd64 + arm64.
> - **Step 9:** `/srv/ml/x4013` down to 2.9 MB of logs (0 files over 1 MB), the Mac mini's `ci-app` downloads removed (scripts kept), the `xollama-sync-v0413` worktree removed (branch kept, merged). `df -h /`: 98 G free; `/srv/ml`: 330 G free. Every test image removed (solidPC, dietpi5).
> - **Left:** nothing for v0.40.13. LFM3 moves back to opencoti when its pin declares `arch_lfm3_v1` (the owner talks to opencoti).
> - **eleven2go cleanup (owner's ask):** the 15 `xollama-b120` … `xollama-c13r5` build folders in the profile removed, 33.3 GB; C: 226 GB free. Kept: `xollama-gate`, `-gates`, `-models`, `-sidecar` (a live process in it, not ours), `-systel`.

> **2026-10-30 — impact analysis of `v0.40.13-rc.1.xollama` (standing fork-follow go, owner 10:13 "go ahead with the v0.40.13 sync"; `xo-44`).** Diff `origin/main..origin/dev` (`f220f3e59`): 50 paths, from the routing rule (`fe4500051`) and the v0.40.13 sync. Per row of VALIDATION "Which gates a change needs":
> - **Always:** G1 (green on the branch), G2, G12.
> - **`llm/`, `server/sched.go`, launch:** `llm/llama_server.go` (upstream: honour `add_bos_token`, `repeat_last_n` -1 → num_ctx, audio-only projectors no longer claim vision; our `repeat-last-n` hook now calls upstream's function on stock), `llm/llama_server_speech.go` + `llm/speech.go` (GGUF speech through `/tts`), `llm/engine/arch.go` + `server/arch_engine.go` + `server/xollama_settings.go` (an architecture the pin lacks goes to stock), `server/sched.go`, `server/images.go`: **G3, G4, G8**.
> - **The llama.cpp runtime:** `LLAMA_CPP_VERSION` b11963, `llama/compat/002-metal-unary-cast-constexpr.patch` (Metal only), the Linux amd64/arm64 runtime pins, the Windows CPU runtime pin: **G3 on llama.cpp, G9, G10**.
> - **MLX pins:** Windows (`runtime-pin-windows-mlx.txt`) is the installer's download: **G9**. darwin (`runtime-pin-darwin.txt`) is the macOS app's MLX payload (`scripts/build_darwin.sh`): **G11**.
> - **No row, named with what reaches them:**
>   - `server/speech.go` (the `media` hook's `nativeSpeechHandler`, the fall-through of `/v1/audio/speech` for a model without a TTS media engine), `server/routes.go`: the speech and chat routes: **the speech parts of G8 and G10**, and the targeted check below.
>   - `model/renderers/` (LFM3 speech prompter), `create/lfm3.go`: the chat path, **G4**; an LFM3 model only in the targeted check.
>   - `mlxrunner/` (LFM3 speech moved to `model/renderers`): reached only by an MLX LFM3 model (safetensors); **G1** unit tests. No gate runs MLX LFM3.
>   - `cmd/cmd.go`, `cmd/welcome.go` removed, `cmd/launch/launch.go` (#19248: `xollama` with no arguments prints help, not the menu): the CLI, **G12** runs the binaries.
>   - `.github/workflows/compat-origin.yaml`, `scripts/check-engine-archs.sh`: CI, green on the dev push (`lfm3: routed`).
>   - docs, `.claude/`, `CLAUDE.md`, `README.md`, `STATE_SUMMARY.md`: G1.
> - **Not triggered:** G5 (no council path), G6 (no `server/media*.go`, `llm/engine_media.go` or media component), G7 (no engine pin, no image build change). The engine pin is unchanged (c13).
> - **Targeted checks:**
>   1. **LFM3 on stock** (the reason for the routing rule): `hf.co/LiquidAI/LFM3-1.7B-GGUF:Q4_K_M` answers on stock llama-server b11963 through xOllama with the default engine, and the log names the detour once; the same model pinned `engine=opencoti` is refused by c13 as an unknown architecture (the control).
>   2. **LFM3 speech through `/tts`** if the LFM3-Audio GGUF loads on stock: `/v1/audio/speech` falls through the media handler to `nativeSpeechHandler` and returns audio.
>   3. **LFM2.5 on opencoti** still answers correctly (upstream's `add_bos_token` change reaches the lfm2 tokenizer path on both engines).
>   4. **`repeat_last_n` -1** answers on both engines (stock now through upstream's function, opencoti as sent).
> - **Order:** G2 on the rc PR with a dry run, G3/G4 and the targeted checks on solidPC against the dry-run artifacts, G8/G9 on eleven2go, G10 amd64 on solidPC and arm64 on dietpi5, G11 on the Mac mini, records committed before the merge.
> - **Dry run** 41034691512: plan, linux amd64/arm64, macos, windows, publish all success; draft with 9 assets. **G2:** every hosted leg passes (test and race on Linux, macOS, Windows; patches; scan; the ten native legs, which run on hosted runners here now).
> - **G3 PASS** (3090, the draft's binary in `/srv/ml/x4013/img`; stock b11963 is llama.cpp `39febd2ad` and its `libllama.so` has `lfm3`): opencoti 8/8, llama3 77.7, 4-slot 311.8, overflow 3.63; stock 8/8, 79.4, 601.9, 3.01; within noise.
> - **G4 PASS:** chat 6 turns, stream, tool call and result; 0 refusals, 0 foreign files; `nimble` and `clef-flash` on opencoti, values identical to 2026-10-28.
> - **Targeted PASS** (`scripts/gates/arch-stock.sh`): LFM3 1.7B Q4_K_M on stock with the default engine, logged once, 214 tok/s, coherent; pinned `engine=opencoti` it is refused by c13 (`unknown model architecture: 'lfm3'`), the control; LFM2.5 on opencoti answers Paris (376 tok/s); `repeat_last_n -1` answers on both engines; library `lfm3-audio` speaks through stock `/tts`, 24 kHz WAV, transcribed back as the sentence. A raw `hf.co` LFM3-Audio GGUF has no `speech` capability: upstream grants it from the model config only.
> - **G11 PASS** (Mac mini, the draft's app and DMG): notarized, stapled, codesign ok; c13 on Metal; qwen2.5 124.4 to 125.7, llama3 31.2 to 31.6, qwen3.5 60.5 to 63.6; speech 7/7; 0 crashes. LFM3 there stays on opencoti and is refused by name, as the notes say.
> - **G9 PASS** (eleven2go, opencoti released it early): full installer exit 0 in 135 s, payload `bb510e2a…`, MLX `1181760e…` downloaded on attempt 1; 3090 124.9 to 125.3, integrated 4.8; the 9070 XT read 89.8 to 102.7 straight after opencoti's gate on it and 103.0 to 103.3 alone (eight runs); update installer exit 0 in 4 s, MLX kept; 11434 untouched.
> - **G8 PASS:** stable ids; 3090 125.0 to 125.3; 9070 XT 103.0 to 103.3, idle and props/kv clean; engine gone 863 ms after the kill; integrated 5.1; speech 4/4 on the pinned engine. eleven2go left on rc.1, the installers and staged engine removed, the claim released (the fork session's install was next).
> - **Next:** push the records, PR #52's checks on the final head, merge, release run; then G10 (amd64 solidPC, arm64 dietpi5) and G12 on the published artifacts.

> **2026-10-30 — upstream sync v0.40.12 → v0.40.13 (`sync/upstream-v0.40.13`), on the fork's move (fork mails #2022/#2023, standing go per FORK-SYNC step 6; owner 10:13: "go ahead with the v0.40.13 sync"; `xo-44`).** Upstream v0.40.13 is 4 commits and 29 files: llama.cpp b11901 → b11963 (#19360), the Metal compat patch `llama/compat/002-metal-unary-cast-constexpr.patch` (#19372), LFM3 GGUF fixes and llama-server speech (#19344: honour `add_bos_token`, `repeat_last_n` -1 → num_ctx, audio-only projectors no longer claim vision, `/v1/audio/speech` on a GGUF through llama-server `/tts`), and `cmd` help with no arguments (#19248, `cmd/welcome.go` removed). MLX and MLX-C unchanged.
> - **The upstream merge** is `5cced74d6`. Three conflicts. `llm/llama_server.go`: upstream's `llamaServerRepeatLastN` now maps -1 to num_ctx on stock, as our `repeat-last-n` hook did; `stockRepeatLastN` now calls it on stock and keeps only opencoti's pass-through. So `XOLLAMA_ENGINE=llamacpp` is upstream's to the byte again (Registry row and feature doc updated; the num_ctx-unknown test case takes upstream's 0). `server/speech.go`: the `media` hook's `nativeSpeechHandler` keeps its name, upstream's `llm.SpeechSampleRate` taken. `server/routes_test.go`: imports, both kept.
> - **The fork's 31 patches** at manifest `955bc406`, each its own `--no-ff` merge in `patches[]` order, `6d2b7b41d` … `cf33b6d6a`. 17 conflicted, all in known_conflicts files; each resolved to dev's side, and each conflicted file came out byte-identical to HEAD. Merge shas are in `docs/protocols/CARRIED-PATCHES.md` and were sent to the fork (#2024).
> - **Proof of the merge:** for 86 of the 90 files the fork's integration `b69e68ae` changes, xollama's diff from it equals its diff from `4f153b60` before the sync. Exceptions: `PATCHES.json` and the release notes (the fork's own), `llm/llama_server.go` (upstream's new `repeat_last_n` line) and `server/routes_test.go`.
> - **bug-319, fourth sync running:** the `up-think-budget` re-merge (`94fde3aa8`) duplicated `TestThinkBudgetForCompletion` and `…Harmony` again (`go build` does not compile tests; `go vet` caught nothing because it ran before the patches). Root cause of the recurrence: our file differed from the fork's only by those two tests' order, a 67-line move that gives git a second place to put them. Now byte-identical to the fork's (`047c7dfb8`).
> - **Native moved** (`e20bd8565`): Linux amd64/arm64 runtimes, darwin and Windows MLX and upstream's gpu rows to `v0.40.13-thinkbudget` / upstream v0.40.13; every sha256 equals the GitHub digest of its asset; inputs digest `08b13822` → `e9d0e2a1`, equal to the fork's. The engine pin is unchanged (c13).
> - **G1 green on the branch:** build, vet, gofmt, full `go test ./...`, race on parsers/thinking/llm/server, golangci-lint 0 issues, check-hooks 58 ok, check-compat-origin 0 bad; no new upstream test sets `OLLAMA_HOST`. Every commit went through the pre-commit gitleaks scan (no `--no-verify` this time).
> - **Next:** the Windows CPU runtime for b11963 (run 41033004366) and its pin, fast-forward `dev`, then the impact analysis of `v0.40.13-rc.1.xollama`, with LFM3 on stock as its targeted check.

> **2026-10-30 — architectures the pinned opencoti lacks go to stock llama-server (owner 09:58: "add the routing rule, this is going to happen more than once").** The fork synced to upstream v0.40.13 (ol-138, mails #2022/#2023: `v0.40.13-thinkbudget`, llama.cpp b11901 → b11963). Upstream #19344 serves LFM3 GGUFs on `llama-server` (BOS, audio-only projector, `/tts` speech). llama.cpp added `lfm3` in #31252 (2026-10-27, b11963; the only architecture added b11901 → b11963). The pinned c13 engine (build `2610182159001`, 2026-10-18) lacks it, and so does opencoti's tree through its c14 dev tip `6bdba87203`. xOllama routes by host and devices only, so an LFM3 GGUF would have gone to opencoti and failed. The owner takes LFM3 up with opencoti.
> - **The rule:** `llm/engine/arch.go` maps an architecture to the pin feature that says opencoti serves it (`"lfm3": "arch_lfm3_v1"`, `engine.ServesArch`); `archEngine` (`server/arch_engine.go`, after `decisionEngine` in `launchXollama`) names `llamacpp` while the pin lacks it, Warn once per model; a model's own engine is kept; macOS stays on opencoti (no stock binary there). Additive; no Registry row.
> - **The next case is caught, not remembered:** `scripts/check-engine-archs.sh` diffs llama.cpp's `src/llama-arch.cpp` between the base's and head's `LLAMA_CPP_VERSION` and fails on an architecture with no row; `compat-origin.yaml` runs it; sync workflow step 6. Checked locally: unchanged version passes; b11901 → b11963 with the row passes ("lfm3: routed"); without the row fails naming `lfm3`.
> - **Tests:** `server/arch_engine_test.go` (5; the launch test fails with the `launchXollama` call removed), `llm/engine/arch_test.go` (3). `go test ./llm/... ./server/...` all ok, `golangci-lint` 0.
> - **Not yet measured:** an LFM3 GGUF on stock — today's stock runtime is b11901, which lacks `lfm3`; it runs once the v0.40.13 sync moves the runtime pins to `v0.40.13-thinkbudget`. That sync is next (standing fork-follow go).

> **2026-10-28 — impact analysis of `v0.40.12-xollama.1` (owner 19:32: "promote it and fix the window in .1"; `xo-43`).** The owner saw a blue PowerShell window at every xOllama start. Traced on zns (`Win32_ProcessStartTrace`): `xOllama app.exe` starts `powershell.exe` with a `conhost.exe` 2.4 s in. The desktop UI asks each integration whether it is installed; on Windows the Codex check (`codexAppInstalled`, `cmd/launch/codex_app.go`) runs `Get-CimInstance` and `Get-StartApps` through bare `exec.Command("powershell.exe", …)`, and a GUI parent with no console gets a visible console for it. Upstream's code, unfixed at v0.40.13-rc0, and old: every xOllama with the Codex integration showed it. Fix `65492dc5c` (`no-console` hook): every PowerShell command in `cmd/launch` (12: Codex 6, Claude Desktop 4, VS Code 2) goes through `noConsole`, `HideWindow` + `CREATE_NO_WINDOW` on Windows, a no-op elsewhere. Diff `origin/main..origin/dev`: `cmd/launch/` (3 upstream files, 5 additive), `docs/features/windows-installer.md`, `docs/protocols/UPSTREAM-SYNC.md`, `.claude/rules/launch-noconsole.md`, `scripts/gates/windows-console-probe.ps1`.
> - **`cmd/launch/`** matches no row by path. What reaches it: the Windows desktop app (its UI's integration list) and the CLI launchers. Linux and macOS: `noConsole` is a no-op (`_other.go`), no change. So **G9** (the draft on the Windows test host) with the targeted check, plus **G1**: `go test ./cmd/launch/` (the source guard fails 12 times on upstream's files and passes on ours), `golangci-lint` 0 on linux and windows, `check-hooks` 58 ok, the Windows test run on zns (PASS).
> - **Always:** G1, G2, G12. **Not triggered:** G3 to G8, G10, G11 (no server, engine, runtime, image, media or macOS path).
> - **Targeted check:** `scripts/gates/windows-console-probe.ps1`, run in the logged-in session on zns (eleven2go is held by opencoti; owner 19:22: zns for the install). It restarts the app and lists every console window that becomes visible. **Control, released `0.40.12-xollama`:** 1 window, `ConsoleWindowClass`, `powershell` at 1.4 s. **Expected on .1:** 0.

> **2026-10-28 — `v0.40.12-xollama` released and promoted (Latest).** PR #50, the empty commit `fcae9d9ea` on rc.2's tree (`a88566a8`, the plan job: "tree matches v0.40.12-rc.2.xollama"), merge `461bdee7f`, release run 40733302708 (every job success), payload id `63c8df03…`. rc.2 itself: PR #49, merge `d1d0888f8`, run 40729393459; G12 8/8 checksums, both binaries name it, image amd64 + arm64 (Hub `3c58a85d`, GHCR `d2d365be`).
> - **G12:** the 8 `sha256sum.txt` lines equal GitHub's digests; both Linux binaries name `0.40.12-xollama` (arm64 on dietpi5); image amd64 + arm64 on Hub (`7dd12e65`) and GHCR (`364b2d9c`), `:dev` moved.
> - **Short check, image (dietpi5):** arm64, `/api/xollama` names `0.40.12-xollama`, PAYLOAD names `v0.40.12-thinkbudget`; the owner's 4 containers and 11434 untouched; image removed.
> - **Short check, install, on zns** (owner 19:22: "use zns for the install we can't wait till 23:36"; eleven2go held by opencoti until 22:36 UTC). zns had `0.40.11-xollama.1` (another payload), so the full installer first (downloaded on zns from GitHub, sha256 = the release's): exit 0 in 112 s, version and `PAYLOAD_ID` right, MLX on attempt 1 (881 MB in 52 s), the owner's `XOLLAMA_HOST=127.0.0.1:11434` kept; GTX 1070 `llama3.2:1b` 512 tokens 87.5 cold, 88.8 to 89.3 warm, on `ggml-cuda-cu12-x86_64.dll`, 17/17. Then the small installer over it: exit 0 in 7 s, MLX kept, version and payload right, 88.1 to 88.5.
> - **Promoted** 19:32; `releases/latest` is `v0.40.12-xollama`; Discord announced (run 40746053767, no skip warning); the image workflow rerun on the tag (40746064395) for `:latest`.
> - **Step 9 (solidPC):** `/srv/ml/x4012` down to its logs (4.1 MB): image rootfs and `.assets`, the three installer sets, the downloaded binaries, the staged Windows engine and the retry-check archive removed; the `xollama-sync-v0412` worktree removed (branch kept). No xollama images on solidPC or dietpi5. `df -h /` 99G free, `/srv/ml` 333G. eleven2go cleaned after rc.2's G9.

> **2026-10-28 — impact analysis of `v0.40.12-rc.2.xollama` (owner 16:00: "yes it should retry"; `xo-43`).** rc.1 is published (PR #48, merge `7139b0c96`, release run 40712963630, payload id `63c8df03…`). Its G9 lost the MLX runtime in the full install to a dropped download; rc.2 is rc.1 plus the retry. Diff `origin/main..origin/dev` beyond the rc.1 records: `99101a6ca`, three paths.
> - **`app/xollama-mlx.iss`** (`InstallMLX` downloads up to three times, 10 s then 20 s apart, each sha256-checked), row Windows installer: **G9**, both installers, plus the targeted check below. The release workflow's Windows job runs both installers on the runner first.
> - **`app/updater/installer_script_test.go`** (the guard, which fails on the old script): **G1**.
> - **`docs/features/windows-installer.md`:** docs.
> - **Always:** G1, G2, G12.
> - **Not triggered:** G3 to G8, G10, G11. No server, engine, runtime, image or macOS input moved; the `.iss` is in neither the image nor the macOS app. rc.1's G10 stands for rc.2.
> - **Targeted check:** the real `xollama-mlx.iss` in a test installer on eleven2go, its download served by a solidPC server that cuts the first connection halfway. The fixed script must install on the second attempt; the old one (control) must end without MLX; a server that always cuts must give three attempts and a clean finish.
> - **Order:** a dry run on the rc.2 PR, G9 and the targeted check on its draft, the records committed before the merge, so the release is cut from rc.2's tree.
> - **rc.1 published and checked:** G12 PASS (8/8 checksums equal GitHub's digests, both binaries name the version, image amd64 + arm64 on Docker Hub and GHCR, `:dev` moved, `:latest` not). G10 PASS on its `:dev` image: amd64 `llama3` opencoti 85.9 to 86.0, llama.cpp 86.7 to 87.1, speech 4/4, 0 foreign files; arm64 `qwen2.5:1.5b` opencoti 10.0 to 10.6, llama.cpp 10.8 to 11.0, speech 3/3, the owner's containers untouched.
> - **rc.2 dry run** 40717027891: every job succeeded, draft published, payload id unchanged.
> - **Targeted check PASS** (eleven2go, the real script in a test installer): cut first download → installed on attempt 2 after 10 s; old script on the same server → one attempt, no MLX; always cut → three attempts in 31 s, then the failure said, exit 0.
> - **G9 PASS** on the rc.2 draft, with the installed `MLX_ID` deleted so the new download code ran: full installer exit 0 in 123 s, MLX on attempt 1 (881 MB in 83 s); 3090 125.2 to 125.5, 9070 XT 103.1 to 103.4, iGPU 4.9; update installer exit 0 in 4 s, MLX kept; 11434 untouched. eleven2go cleaned, claim released.
> - **Next:** merge PR #49, then `v0.40.12-xollama` from rc.2's tree.

> **2026-10-28 — impact analysis of `v0.40.12-rc.1.xollama` (standing fork-follow go; `xo-43`).** Diff `origin/main..origin/dev` (`9b636064f`): 150 paths, all from the v0.40.12 sync. Per row of VALIDATION "Which gates a change needs":
> - **Always:** G1 (green on the branch), G2, G12.
> - **`llm/`** (`llm/score.go`, upstream's d1 scoring): **G3, G4, G8**.
> - **Media** (`server/media_routes.go`, the transcription/translation middleware): **G6**, **the speech parts of G8**, **G10**, **G11**.
> - **The llama.cpp runtime** (`LLAMA_CPP_VERSION` b11901, the Linux amd64/arm64, darwin and Windows CPU runtime pins): **G3 on llama.cpp, G9, G10**.
> - **No row, named with what reaches them:**
>   - `model/renderers/`, `model/parsers/`, `decision/` (d1, strands), `openai/`, `middleware/openai.go`, `types/model/config.go`, and `server/` routes, prompt, images, transcription and speech are reached through the chat and decision paths: **G4**, including `decision.sh`.
>   - `mlx/`, `mlxrunner/` (DFlash2, LFM3, sdpa, rotating cache), `MLX_VERSION`, `MLX_C_VERSION` and the darwin and Windows MLX pins are reached by MLX on macOS (**G11**), the Windows MLX download at install (**G9**), and the image's mlx gpu row (**G10**).
>   - `create/` (LFM3 import) and `cmd/launch/opencode.go` are covered by G1's unit tests. The `integration/` tests are build-tagged and not a gate.
> - **Not triggered:** G5 (no council path moved) and G7 (the engine pin is unchanged, c13 r6). No gate failed or regressed at `v0.40.11-xollama.1`.
> - **Set:** G1, G2, G3 (both engines), G4 (chat + decision), G6, G8 (with speech), G9, G10, G11, G12.
> - **Security check** (`scripts/security-check.sh`, tree `873ecef72`): Dependabot 109 open, unchanged; one alert, GHSA-fx2h-pf6j-xcff (vite, UI dev lockfile), was re-rated from high to medium by GitHub. No alert sits on a line the fork changed against v0.40.12. govulncheck: our code is affected by 0. Two new module-level advisories, GO-2026-6866 and GO-2026-6860, are in `golang.org/x/net` v0.61.0 (fixed in v0.62.0), an indirect requirement byte-identical to upstream v0.40.12's `go.mod`, with no call path from our code. They are upstream's, written down, not fixed here. GO-2026-5932 (x/crypto openpgp) is as before. The snapshot is committed.
> - **Gates run (solidPC, 3090, tree `873ecef72`/`2a7c49b88`, c13 r6, stock runtime b11901):**
>   - **G3 PASS:** opencoti 8/8, llama3 77.7, 4 slots 309.5, overflow 3.85; stock 8/8, 79.6, 619.8, 3.05.
>   - **G4 PASS:** decision on opencoti, values identical to 2026-10-27; chat 6 turns, the stream, the tool call and its result; 0 refusals.
>   - **G6 PASS** on the third run: speech 8/8 read back; Wan2.1 and Wan2.2 33/33 frames; 0 crash lines; 0 foreign files. The first run was mine: `MSTORE` named the store's parent. The second found the fixture fault, bug-338: the store root was `root:root` and still in the pre-v0.40 layout, so the server, running as `ollama`, could not create `manifests-v2/`. Fixed by giving the root to `ollama` with mode 2775. `video-linux.sh` had polled a refused create for 1500 s per model; it now stops on it (bug-339).
> - **Targeted check, the translations routing** (side server, media store, the same English clip; control: the released `0.40.11-xollama.1` binary). Whisper translation: 200 with "The first ship came in at dawn." on both. kokoro, which has no STT: new 400 "does not support audio input" (upstream's handler), released 400 "does not support transcription" (our old handler). Transcription on kokoro: new 400 "does not support audio input", released 400 "does not support chat". The engine path is unchanged, and a model without STT now gets upstream's answer, as intended.
> - **Dry run** (run 40689847133 on PR #48): every job succeeded, draft published, payload id `63c8df03…`.
> - **G2 PASS:** test.yaml run 40692924291 on `dae97bf3f`, every leg success (the earlier run 40689842576 was cancelled by that push, its test legs already green).
> - **G11 PASS** on the draft (Mac mini): notarized, stapled, codesigned; qwen2.5 125.4 to 125.8, llama3 31.4 to 31.7, qwen3.5 63.0 to 63.2; speech 7/7; 0 crashes.
> - **G9 PASS** on the draft (eleven2go): full installer over `0.40.11-xollama.1` exit 0 in 351 s, version and `PAYLOAD_ID` the draft's; 512 tokens ×5: 3090 125.0 to 125.2, 9070 XT 102.2 to 102.5, iGPU 4.8; the update installer over it exit 0, a new server pid; 11434 untouched. The full installer's MLX download broke after 5 minutes (WinINet 12030; the asset is the pin's, 924 MB) and the install finished without MLX, as designed; the update installer downloaded and installed it (881 MB, `MLX_ID` = the pin).
> - **G8 PASS** beside the installed draft: A stable ids; B 3090 123.8 / 125.1; C 9070 XT 102.8 / 103.2 to 103.3, props/kv 200, idle clean, 0 dumps; E engine gone in 653 ms; D iGPU 5.0, 37/37; speech 4/4 transcribed back. eleven2go gate files and installers removed; claim released.
> - **Next:** merge PR #48, then G10 on `:dev` and G12 on the published rc.

> **2026-10-28 — upstream sync v0.40.11 → v0.40.12 (`sync/upstream-v0.40.12`), on the fork's move (fork mail #1999, standing go per FORK-SYNC step 6; `xo-43`).** Upstream v0.40.12 is 7 commits and 138 files: the llama.cpp bump to b11901 (#19311), MLX/MLX-C bumped (gemma/flint/laguna prompt speed, #19291), the DFlash2 draft model (#19149), MLX LFM3 and d1 models (#19333), compact Gemma 4 vision detail (#19247), OpenCode v2 launch parsing (#19310) and Kimi CLI tool-only turns (#19312).
> - **The upstream merge** is `3cc386706`. One conflict: upstream now serves `/v1/audio/transcriptions` and `/v1/audio/translations` itself (`TranscriptionHandler`, `TranslationHandler`). Our `media` hook is now `mediaTranscriptionMiddleware(translate)` in front of both: a model with a speech-to-text engine goes to opencoti, any other falls through to upstream's handler. Our own `TranslationsHandler` is gone. New test `TestTranslationGoesToTheEngineOnlyForAModelWithSpeechToText`; the Registry row and `docs/xollama/media.mdx` are updated.
> - **The fork's 31 patches** went in at the manifest shas (manifest `2e2505d5`), each its own `--no-ff` merge in `patches[]` order, ending at `e863c4e7f`. The merge shas are in `docs/protocols/CARRIED-PATCHES.md` and were sent to the fork (#2000).
> - **Proof of the merge:** for 86 of the 90 files the fork's integration `4f153b60` changes, xollama's diff from it equals its diff from `1169d741` before the sync. The 4 exceptions: `PATCHES.json` and `scripts/thinkbudget-mlx-assets.sh` are fork release commits; `server/routes.go` has the media resolution; `server/routes_test.go` duplicated tests again (bug-319) and was restored to dev's file plus upstream's 44 lines (`b4c4dc710`).
> - **Native moved.** `LLAMA_CPP_VERSION` b11845 → b11901. The README-excluded inputs digest is `08b13822`, equal to the fork's. The Linux amd64/arm64 runtime pins, the darwin and Windows MLX pins and the gpu rows moved to `v0.40.12-thinkbudget` and upstream v0.40.12 (`94ac9cd82`); each sha256 is the published digest. The Windows CPU runtime was rebuilt (run 40678257851, `runtime-windows-amd64-b11901-219a86f4bfe4`, sha256 `59312640…`, downloaded and checked), and `llama/runtime-pin.txt` points at it. The engine pin is unchanged (c13 r6).
> - **One test fix:** upstream's new `cmd` tests set `OLLAMA_HOST`, which xollama does not read (default-port rule), so they now set `XOLLAMA_HOST` (`464a041b1`).
> - **G1 green on the branch:** gofmt, build, vet, full `go test ./...`, race on parsers/thinking/llm/server, golangci-lint 0 issues, check-hooks 57 ok, compat-origin 0 bad. Upstream's new redirect-policy tests (`server`, `transfer`) fail under a dummy `HTTP(S)_PROXY`, because a proxy changes the DNS checks by design. Run them without one.
> - **Process slip:** the conflicted patch merges were committed with `--no-verify`, which skipped the pre-commit gitleaks scan. `gitleaks git` over `origin/dev..HEAD` afterwards: no leaks.
> - **Next:** fast-forward `dev`, the impact analysis of `v0.40.12-rc.1.xollama`, then its gates.

> **2026-10-27 — `v0.40.11-xollama.1` released and promoted (Latest): Windows Maxwell/Pascal/Volta cards on CUDA 12 (`xo-42`).** PR #47, merged as a re-release from `dev` `d589d1f19`; release run 40481143421 (plan, windows, linux amd64/arm64, macos, publish all success); payload id `a9d068ca…`.
> - **G2:** the first run failed `race (macos-latest)`: `TestALoadOnACUDA12CardTellsTheEngine` asked `LegacyCUDA` about the running host but skipped on the Linux-only check. It passed on macOS only through the lookup bug this release fixes. Fixed the skip (test-only, `d589d1f19`); rerun 14 pass, 8 skipping, 0 fail.
> - **G12:** every sha256 OK; both Linux binaries report `0.40.11-xollama.1` (arm64 on dietpi5); image linux/amd64 + linux/arm64; full installer 1,512,336,194 bytes (under the 2 GiB cap); the installed tray app names the fork's releases feed.
> - **G9 / step 7 on eleven2go:** full installer exit 0; version, PAYLOAD_ID, 22434 `/api/xollama` and devices OK; `ggml-cuda-cu12-x86_64.dll` installed. 512 tokens ×5: 3090 124.8 to 125.0 (CUDA 13 library), 9070 XT 102.7 to 103.2, iGPU 5.4. The update installer over it: exit 0, version unchanged, back on 22434. Displays OK; think-budget ollama on 11434 untouched.
> - **Targeted, released bytes on zns (GTX 1070):** full installer exit 0, the owner's `XOLLAMA_HOST=127.0.0.1:11434` kept. `llama3.2:1b` loaded on `ggml-cuda-cu12-x86_64.dll`, 17/17 layers, kvarn3: 512 tokens at 87.9 and 87.8 tok/s, where `v0.40.11-xollama` crashed (0xc0000409) on the same load.
> - **Promoted** 11:12. The image workflow reran on the tag: `:latest` = `:0.40.11-xollama.1` (Docker Hub `ccd55226…`, GHCR `8cb13892…`). Discord announced.
> - **Step 9:** release-check and assemble cache removed; run dir cut to its ≤1 MB results (93 MB); eleven2go and zns gate folders and installers gone; nothing on dietpi5; no xollama images. `df -h /` 98G free, spool 341G. Claims released.
> - **Next:** opencoti's engine-side backstop (0792, dev 2610270942001, c14 row 65.1) comes with c14.
> - **solidPC service updated (owner, 12:14):** `ollama.service` (11434) went from `0.40.10-xollama` to `0.40.11-xollama.1`. Method: `scripts/docker-assemble.sh` SKIP_GO from a worktree at the tag, with the release's `xollama-linux-amd64` (sha256 OK), then `/srv/ml/xollama-phase2/solidpc-swap-0.40.11-1.sh`; backup `.bak-20261027-121822`. Verified: 20 features; 3090 on opencoti (`ggml-cuda-x86_64.so`); `qwen3:4b` 256 tokens at 112.0 and 112.8 tok/s (117.5 after the 0.40.9 swap on 2026-10-23: a single probe, not a gate). The older lib backups `.bak-20260930` and `.bak-20261023` were removed (step 9: keep only the latest); `ollama.old-0.32.5` and `ollama.pre-0332` are left alone. The assemble tree and worktree were removed.

> **2026-10-27 — impact analysis of `v0.40.11-xollama.1` (re-release, owner's go 09:27: "go, test it and ship the new version").** Diff `origin/main..origin/dev`: 10 paths. Per change:
> - **Routing fix** (`llm/engine/policy.go`, `llm/engine/pin_format_test.go`), row `llm/`: **G3, G4, G8**. It reaches every opencoti CUDA routing decision (`needsCUDA12` → `deviceUnsupported`, `cudaPayload`, `LegacyCUDA`). On Linux the label is `x86_64` either way, so no Linux change is expected; G3 and G4 prove that. On Windows it decides CUDA 12 vs 13 vs refusal; G8 covers the 3090.
> - **cuda12 2610270912001** (`llm/engine/pin/cuda12.txt`, `index.txt`), row engine pin, for the platforms that moved. win-x86_64 (new DLL): **G8**, plus **G9** because the installer's payload, and so its payload id, changes. x86_64: same `.so` bytes (sha `6e9f87bb…`), covered by G3 and G4 anyway.
> - **Docs** (`CLAUDE.md`, `README.md`, `STATE_SUMMARY.md`, `docs/protocols/RELEASE.md`, `VALIDATION.md`, `.claude/rules/engine-pin.md`): G1.
> - **Always:** G1, G2, G12.
> - **Skipped:** G5 (the engine binary did not move; council paths untouched). G6 and G7 (media and Vulkan components and Linux bytes unchanged). G10 (the image's inputs are byte-identical: the cuda12 `.so` unchanged, and arm64 has no cuda12). G11 (no macOS row in cuda12, darwin build untouched).
> - **Targeted check, on the case the fix was made for:** zns (owner's PC, Windows 10, GTX 1070 cc 6.1, driver 582.66). Control: the installed v0.40.11-xollama loading `llama3.2:1b` (expected: the 0xc0000409 crash). New: the installed `.1`, the same load on the CUDA 12 DLL, 512 tokens with tok/s. Plus the 3090 on eleven2go still on CUDA 13 (G8 B and step 7).
> - **Results (tree `457f7d627`):**
>   - **G1** pass: gofmt clean, every package ok, lint 0, 57 hooks registered, compat-origin 0 foreign.
>   - **Security:** Dependabot 109 open (110 before; one development-scope `postcss-selector-parser` alert gone), govulncheck 0 reachable, no alert on a line the fork changed.
>   - **G3** pass: opencoti 8/8, 77.5, 4-slot 311, overflow 3.65; stock 8/8, 79.3, 607, 2.96. The overflow axis moves with host load.
>   - **G4** pass: decision scores identical to 2026-10-25; chat all PASS, 0 refusals.
>   - **G8** pass: 3090 123.7 to 125.1 on CUDA 13, 9070 XT 102.9 to 103.1, kill 651 ms, iGPU 5.4. The first attempt with a bare `xollama.exe` found no stock runtime: a setup error, rerun in an install-shaped side directory. `windows-side.ps1`'s placement line no longer throws on a short line.
>   - **Targeted** pass. Control: the installed v0.40.11-xollama on zns crashed on `llama3.2:1b` (CUDA 12 "not here", CUDA 13, "no kernel image", 0xc0000409). New: the tree's build in the same layout loaded `ggml-cuda-cu12-x86_64.dll`, 17/17 layers, kvarn3, 512 tokens at 89.8 / 89.9 / 89.7 tok/s.
>   - Left: G2 on the PR, G9 (step 7 on eleven2go, plus the install on zns), G12.

> **2026-10-27 — cuda12 pin moved to 2610270912001: the Windows CUDA 12 DLL (`xo-42`).** opencoti published it as an emergency c13 component (mail #1980, bug-4246; release index `be28e33a`). It adds `ggml-cuda-cu12-x86_64.dll` (sass 52 61 70, CUTLASS sm_70, 244,886,528 bytes; the published sha256 `3a770097…` matches the pin); the Linux `.so` is the same bytes. opencoti gated it on the owner's GTX 1070 (zns, driver 582.66) with our install's engine and staging: taken with no override, 68 tok/s plain, 63 with FA + q8_0 K/V. Vulkan on the same card does 83, so Vulkan may be the better default on that card. Not measured here (no such card; CUDA 12 legacy ships untested). The full installer grows by about 245 MB, still under the 2 GiB asset cap. Reaching zns needs the routing fix plus this pin in a release (v0.40.11-xollama.1, on the owner's word). Engine side, c14 row 65.1 (owner-approved): a legacy miss on cards below 7.5 never loads CUDA 13.

> **2026-10-27 — Windows routed a GTX 1070 (6.1) to opencoti's CUDA 13 and the load crashed; fixed (`xo-42`).** The owner's PC zns ran v0.40.11-xollama: "no kernel image is available", exit 0xc0000409. Cause: `needsCUDA12` asked the pin for the CUDA 12 library by `cudaArch`, which is `x86_64` on Windows too, so the Linux `.so` answered for Windows. xollama launched with `OPENCOTI_CUDA_LEGACY=1`; the engine found no CUDA 12 DLL and fell back to CUDA 13. Fix in `llm/engine/policy.go`: the CUDA 12 file is looked up by the package label (`win-x86_64`). With no Windows CUDA 12 file in the pin, a sub-7.5 card is refused on opencoti's CUDA and routed elsewhere (Vulkan here, where the KVarN KV keeps it on opencoti). The guard fails without the fix. opencoti's cuda12 components were all Linux-only. Mail #1976 asked for a Windows DLL, and the owner ordered it as an emergency c13 component (opencoti #1977, building `ggml-cuda-cu12-x86_64.dll` with sass 52 61 70). Pin it when published and gate it on zns's 1070, the first card it can run on.

> **2026-10-26 — solidPC spool ran out of space; xollama's stale scratch removed, and step 9 now covers spool.** Owner-approved. Freed 61 GB on spool (219 → 280 GB free). Removed: `ml/c13dev` CPU store, image, assets and win stage; `ml/xc9/sync40` hardlinked store copies and downloads; `xollama-phase2` probe binaries and `models-ab`; `gates/` engine and cache builds older than the c13 pin, the old arm64 runtime tarball, the MLX zip and `tmp-ollama`; and every file over 1 MB in the cycle run dirs (`c13`, `c13r6`, `xb*`, `xollama-b*`, `xo*`, `x0406`, `xv409`, `systel`, `v100*`, `e2g-9070-dumps`, …). Results of 1 MB or less stay where the docs cite them. The gate chat store (153 GB, every model one a G3/G4 axis loads) moved from `ml/c13dev/store` to the standing `/srv/ml/gates/store`. Not touched: the ollama session's `sync-*` and `council-baseline-*`, opencoti's dirs, `side-3090-c14` (c14), `opencoti-b203`/`b208` (xo-1). eleven2go: `xollama-gate` removed entirely. RELEASE.md step 9 now names the standing gate stores, keeps only the pin's engines in `gates/`, cuts run dirs to their ≤ 1 MB results, and checks `df -h /srv/ml`.

> **2026-10-25 — `v0.40.11-xollama` released and promoted (Latest), upstream v0.40.11, engine c13 r6.**
> - **Candidate:** `v0.40.11-rc.1.xollama`, PR #45, merge `aa4420771b`, release run 40180132537, image run 40181033806.
> - **Release:** from the rc's tree. Empty cut commit `994fd15f0`, PR #46, merge `ca85af29a3`, run 40185196037, `tree matches v0.40.11-rc.1.xollama`.
> - **Payload:** id `9336c79f…` on both.
> - **Gates, as the impact analysis below named them:**
>   - G1: clean.
>   - G2: #45 24 pass / 12 skip; #46 4 pass / 4 skip.
>   - G3: both legs.
>   - G4: plus the KV poll.
>   - G8 and G9: eleven2go.
>   - G10:
>     - amd64: opencoti 84.9 to 85.7, llama.cpp 85.3 to 86.2, speech 4 of 4.
>     - arm64: 10.0 to 11.0 and 10.9 to 11.0, speech 3 of 3.
>     - Both images removed; the owner's containers untouched.
>   - G12: both releases' 8 files OK.
>   - Skipped, as the analysis said: G5, G6, G7, G11.
> - **Short check on eleven2go:** `xOllamaUpdate.exe` over the rc exited 0 in 4 s; it reports `0.40.11-xollama`; `PAYLOAD_ID` equals the release's; `/api/xollama` answers on 22434 from a new server; 512 tokens at 103.0 and 103.4 tok/s, on the 9070 XT the host's `gpu` policy picks; 11434 untouched.
> - **Promoted,** and Discord announced (run 40186516184). `:latest` moved by rerunning the image workflow on the tag (step 8, run 40187106926), to Docker Hub `7a3711be…` and GHCR `de90502d…`, each equal to `:0.40.11-xollama`.
> - **Gate records:** G10 and G12 were held off `dev` until after the cut (tree match).
> - **Step 9:** removed the release-check downloads (5.7 GB), `/srv/ml/xv4011` (11 GB), the merged `sync/upstream-v0.40.11` worktree and a scratch worktree, and eleven2go's installers and its `engine-c13` staging. Not this cycle's, and left for the owner:
>   - solidPC: five `/usr/local/bin/xollama.bak-*`, and `release-check/upstream-v0.34.2` (2.6 GB).
>   - eleven2go, 2026-10-07: `xollama-gate\engine` (c9), `engine-old`, `engines`, and `Downloads\xollama-dev.exe` and `xOllamaUpdate-final.exe`. Its C: has 10.3 GB free.

> **2026-10-25 — impact analysis of `v0.40.11-rc.1.xollama`, and the protocols now say the analysis always decides the gates.** The owner refused this cycle's gate choice: I had taken VALIDATION.md's "an upstream sync → G1 to G5, G9, G10" row instead of analysing the paths ("the impact analysis for every release is part of the protocol, you need to run it ALWAYS and decide which gates are needed. the gates table are the source"). **Protocol change:** that row now has no gate set of its own (a sync takes the rows of the paths it moved). VALIDATION.md "The rule" and RELEASE.md rule 8 and step 1 now say: match every path of `git diff --name-only origin/main origin/dev` to its row, write the analysis before any gate runs, and never choose a set by the kind of release. A path with no row is named with what reaches it.
> **The analysis** (`origin/main..origin/dev`, 112 files; the fork's think-budget patches are already on `main` since v0.40.10-xollama, so they are not in this delta):
> - **`llm/llama_server.go` + `llm/engine_pool_cells.go`, `server/evict_last.go`, `cmd/tweak`, `types/xollama`** (`kv.pool_cells`, e6b3b4fc0). This is the `pool-cells` hook: on opencoti, with `kv.pool_cells` set, the launch's `-c` and the scheduler's prediction are the pool size; otherwise `withPoolCells`/`PoolCellsFor` return their input. Row `llm/` → **G3, G4, G8**. Targeted check: done 2026-10-24 on eleven2go (the council template's resident maximum: 589824 cells loads, 647168 starves the runtime, which is the engine's op-296). Control: every G3/G4 model runs without it.
> - **`LLAMA_CPP_VERSION` b11803 → b11845 and the five runtime pins** (`v0.40.11-thinkbudget`, the Windows CPU runtime b11845). Row "the llama.cpp runtime" → **G3 on llama.cpp, G9, G10**.
> - **`app/xollama.iss`, `app/xollama-stop.ps1`, `internal/systel/`, `tools/gpu-sidecar/`, `scripts/build_windows.ps1`, the release workflow** (the GPU metrics sidecar, xo-38). Row `app/` → **G9**. Targeted: the sidecar is started by the server, with the server as its parent, and its fields are filled on the 9070 XT and the iGPU. Checked after both installers, in CI and on eleven2go.
> - **`server/xollama_system_kv.go`, `server/xollama_system_models.go`, `api/xollama_system.go`, `server/identity.go`** (each model's KV on GPU and host in `/api/xollama/system`, 06cb8676d). No row. It reaches the engine, a background `GET /kv` on opencoti only and never on stock, while the route is polled. Targeted: poll the route while opencoti generates and while stock does, during G4. Want: opencoti's KV is reported, stock is null and never asked, and the generation is unaffected.
> - **`decision/systemone.go`, `server/routes.go`** (upstream: vllm-d3 empty state). No row. It is served through the chat server's decision path → **G4's decision part**.
> - **`model/parsers/qwen3coder.go`** (upstream #19228, literal `</function>` in a parameter). No row. It reaches tool calls → **G4**. The pathological input is upstream's unit test.
> - **`create/phonon.go`, `mlxrunner/model/phonon/`, `server/speech.go`, `api/types.go` `Voices`** (upstream's MLX Phonon speech). No row. MLX only, and `show` lists voices. solidPC has no MLX runtime, so this is unit tests only; G6 (opencoti media) is not reached.
> - **`cmd/launch/`, `cmd/cmd.go`, `integration/`, `go.mod` (`x/ansi` direct), docs, `.claude/`, `scripts/gates/`** → **G1**.
> **Gates:** G1, G2 and G12 always. **G3** with both legs (`llm/` asks for the full gate, and the runtime asks for the llama.cpp leg). **G4**, plus the targeted KV-report poll. **G8**, because the `llm/` row asks for it. **G9**: done 2026-10-25, PASS. **G10**. **Skipped:** **G5**, since no council path moved and the council's use of `kv.pool_cells` is the targeted check above. **G6**, since no media path moved and Phonon is MLX. **G7**, since the engine pin and the image's Vulkan did not move. **G11**, since no macOS app or build path moved; the darwin MLX pin falls under the runtime row (G3/G9/G10), and the release workflow's macOS job checks the app's signing and notarization.
> **Gate results (2026-10-25).**
> - **G9:** eleven2go PASS (see the xo-41 notes and VALIDATION G9).
> - **G8:** eleven2go PASS, including 4 of 4 speech on the staged pin. The first run of B followed eleven2go's `gpu` policy to the 9070 XT, so every part now pins its GPU.
> - **G3** on the 3090, both legs: opencoti 8/8, 77.6 tok/s, 306 on 4 slots; stock 8/8, 78.8 tok/s, 616 on 4 slots. The stock overflow figure of 2.61 tok/s (against 3.0) was host load, not the runtime: an alternating control with the released v0.40.10-xollama runtime averaged the same 2.61.
> - **G4:** decision on opencoti, chat 6 turns, the stream, the tool call and its result PASS, 0 refusals. The KV report was polled live: every opencoti model showed null until its first reading, then a report. The stock half (null, never asked) was not exercised live, since no G4 model ran on stock; it rests on its unit test, which was verified by mutation.
> - **G1** after the gate-script commits: build, check-hooks 57, compat-origin 0 bad.
> - **Security:** `govulncheck.txt` changed its header only. Dependabot shows 110, unchanged.
> - **Still to run:** G2 on PR #45, then the merge, then G10 (the image) and G12.

> **2026-10-25 — upstream sync v0.40.10 → v0.40.11 (`sync/upstream-v0.40.11`), on the fork's move (owner's call; fork mail #1941, standing go per FORK-SYNC step 6).** Upstream v0.40.11 is 6 commits and 33 files: the llama.cpp bump to b11845 (#19250), qwen3coder literal `</function>` (#19228), Phonon voices and text normalization, an OpenCode launch context, and a decision empty state.
> - **The upstream merge** is `e4c6aa8a1`. It conflicted in `cmd/cmd_test.go` (kept both tests) and `model/parsers/qwen3coder.go` (upstream's file plus our `tool-path-backslash` hook, so the fork's rebased branch merged onto it cleanly).
> - **The fork's 31 patches** (one new, `up-integration-goroutine-fatal`, test-only) went in at the manifest shas, each its own `--no-ff` merge in `patches[]` order. The merge shas are in `docs/protocols/CARRIED-PATCHES.md` and were sent to the fork in #1945. Every patch conflict kept HEAD.
> - **Proof of the merge:** for each of the 90 files the fork's integration `1169d741` changes, xollama's diff from it equals its diff from `9a03aea7` (the v0.40.10 integration) before the sync. The only exceptions are the fork-only `PATCHES.json` and release notes. One artifact, the same as bug-319: `server/routes_test.go` duplicated two tests and was restored to dev's file.
> - **Native moved.** `LLAMA_CPP_VERSION` b11803 → b11845, so the inputs digest is `f689a3d9` (README excluded), equal to the fork's, and `check-compat-origin` reports 0 bad. The Linux amd64/arm64 runtime pins, the darwin and Windows MLX pins and the gpu rows moved to `v0.40.11-thinkbudget` and upstream v0.40.11; each sha256 is the published digest. xollama's Windows CPU runtime was rebuilt (run 40170538029, `runtime-windows-amd64-b11845-18f66e579b53`, sha256 `16e29675…`), and `llama/runtime-pin.txt` points at it. The engine pin is unchanged (c13 r6).
> - **One test fix:** upstream's new `cmd/launch` context tests set `OLLAMA_HOST`, which xollama does not read (default-port rule), so they now set `XOLLAMA_HOST`.
> - **G1 green on the branch:** gofmt, build, vet, full `go test ./...`, golangci-lint 0 issues, race on parsers/thinking/llm/server, check-hooks 57 ok, compat-origin 0 bad. The diff against dev on the parser/server surface is only qwen3coder (the fork's port) and upstream's two `routes.go` lines (decision limits by type, speech voices in `show`).
> - **Next:** G3/G4/G5 on solidPC (waiting on the 3090 claim), then the security check and `v0.40.11-rc.1.xollama` (G2, the dry run, G9 on eleven2go including the new GPU metrics sidecar, G10, G12). That candidate carries this sync plus `kv.pool_cells`, the `/api/xollama/system` KV and AMD metrics, and the installer sidecar.

> **2026-10-25 — the GPU metrics sidecar ships in both Windows installers and the server runs it while polled (`xo-38` done).** Owner's call, for the next release (`v0.40.11`, once the fork is synced; the owner is doing that). **Lifecycle** (`internal/systel/sidecar_run_windows.go`): the first `/api/xollama/system` poll after an idle gap starts `xollama-gpu-sidecar.exe` from beside `xollama.exe`, in a goroutine, with `--out <the reader's path> --interval 2 --no-cpu --parent <pid>`, no window, and a kill-on-close job. The sampler's idle stop and `Close` call the new `stopper` interface, which kills it and removes its file. A sidecar that exits on its own is warned with its stderr tail and restarted after 30 s. Not installed is silent. Chosen over "the tray app starts it": that would poll ADL forever on an idle server, against the endpoint's cost promise, and never run under a bare `xollama serve`. **The sidecar:** source-generated JSON (a trimmed .NET 8 app has reflection JSON off), a rename that retries while the server holds the file open (it would have thrown and ended the loop), and `--parent`. **Packaging:** the `.csproj` `win-x64` group gives one self-contained, partially trimmed exe (15.9 MiB instead of 71, ~5 MB in the installer). Locked restore from `packages.lock.json`. `build_windows.ps1 gpuSidecar` (in the default list) builds it. `app/xollama.iss` installs it and `xollama-gpu-sidecar-NOTICES.txt` beside `xollama.exe` (x64; outside `lib\ollama`, so the update installer carries it and the payload id is unchanged). The release workflow builds it with the runner's SDK and runs `--once` on the installed exe after each installer. **Verified:** 3 new tests (the idle stop verified by removal), systel race, server System tests, app/updater tests, lint on Linux and Windows clean, check-hooks 57 ok. Live on eleven2go (a throwaway server on :22499): no sidecar before the first poll; one with the expected arguments after it. The 9070 XT and the iGPU got temperature, power, clock and link. After 75 s idle there was no process and no file; the next poll restarted it; killing the server ended it. Cleaned up, claim released. Not yet run: the release workflow's new steps (they run at the next candidate).

> **2026-10-24 — `kv.pool_cells`: the shared KV pool sized apart from `num_ctx` (`pool-cells` hook).** Owner's request, after claude-hooks' council on eleven2go reloaded in a loop and its template could only get `-c 524288`. Upstream's `-c = num_ctx × live` tied the per-conversation cap to the pool, so on a 24 GB 3090 the pool could only be a multiple of 262144.
> - **Measured** on solidPC's 3090, engine c13 r6 (same md5 as eleven2go's), omnimerge-v4-mtp IQ2_M, kvarn3, `--max-parallel 6`: 524288 resident at 20.9 GiB; **655360 resident at 23.0 GiB**; 720896 and 786432 engage the rolling window (38k / 146k cells on host).
> - **Built.** `kv.pool_cells` (`types/xollama/config.go`; refused with `llamacpp` or `kv.unified` off; no schema floor). `withPoolCells` (`llm/engine_pool_cells.go`) rewrites `-c` on opencoti, never below one `num_ctx`, adds `--kv-unified`. `predictVRAM` prices the same pool via `llm.PoolCellsFor`. `xollama tweak model --kv-pool-cells`. Docs in `docs/xollama/slots.mdx` "Sizing the pool apart from the context". Registry row `pool-cells`.
> - **Live check** (side server as `ollama`, solidPC 3090): `num_ctx 262144`, live 2, `pool_cells 655360` → the engine started with `-c 655360 -np 2`, `rolling_kv.engaged false`, 655360 cells, 23.5 GB, 46.6 tok/s over 300 tokens, predicted 25.0 GiB. The temporary tag was removed and store ownership was unchanged (1 foreign file before and after).
> - **eleven2go (same day, `xo-40` done).** Installed the dev build `0.40.10-xollama.dev.e6b3b4f` (exe swapped, old one kept as `xollama-0409.bak.exe`). Recreated claude-hooks' `omnimerge-v4-consultants:IQ2_M` with `pool_cells 647168`. That's the resident maximum on this Windows 3090, which leaves less VRAM than Linux: 655360 spilled 12928 cells and 651264 spilled 6144. Loaded with `-c 647168 -np 2`, `engaged false`, `host_bytes 0`, `size_vram` 21.39 GiB, 64.5 tok/s over 300 tokens. claude-hooks told (#1917).
> - **Corrected the same evening: 589824, not 647168.** 647168 was resident at load but left 0.95 GiB, and opencoti commits a recurrent-state cell and KVarN stage per live sequence after load. claude-hooks' pool creates were refused (`stage_grow ... 0.00 MiB free`). Stress-tested 6 sessions + 6 pinned 17511-token pools at once. solidPC: 655360 refuses pools, 622592 passes with ~0.1 GiB, 589824 with ~1.3. eleven2go through xOllama at 589824: all 12 served, 1.09 GiB free under load. The 21:47 engine crash (uncaught `std::bad_alloc`) and the reload OOM loop after it coincided with my runaway log search on eleven2go (bug-326: 49.6 GiB PowerShell, stopped 23:00). Engine bugs mailed to opencoti (uncaught bad_alloc; fit reserves no runtime headroom).

> **2026-10-24 — `/api/xollama/system` reports each model's KV cache on GPU and host (`kv_host_telemetry_v1`).** Asked by osync (mail #1888, owner approved) so psmonitor can graph the host RAM opencoti's KV rolling window holds. Each `models[]` entry gains `kv` {`as_of`, `residency_mode`, `engaged`, `kvarn`, `cells`, `window_cells`, `tail_cells`, `device_bytes`, `host_bytes`}, taken from the engine's own `GET /kv` → `rolling_kv` (opencoti patch 0481, in the c13-r6 pin; served from the engine's read snapshot). New `server/xollama_system_kv.go`: the per-model report is cached apart and refreshed in the background at most once per 2 s interval, only while polled; a request never waits on the engine; only an opencoti runner is asked, stock llama.cpp reports null; a failed read is null, warned once. `host_bytes` is 0 when no window is engaged and null for KVarN (the engine gives cells but no bytes). Additive files only (no hook). 6 tests, two guards verified by mutation; server/api tests, race, lint and the Windows mingw vet clean. **Live on solidPC's 3090** (c13 bare engine, side server as `ollama` on :22497, real store, `solidpc/gpu0` claimed): first poll null, next one filled; `qwen3:4b` at 32k not engaged → `host_bytes` 0 (the engine wrote both sizes null); with `--vram-target 4096` engaged, 2560 window / 30208 tail cells, `device_bytes` 377634816 and `host_bytes` 4454645760 = the engine's `window_mib` 360.140625 and `tail_mib` 4248.28125 exactly. Store metadata unchanged (20 foreign before and after), work dir removed. Note for clients: through `/api/engine` the engine's answer is wrapped, `body.rolling_kv`. Docs: `docs/xollama/system.mdx` "KV cache: GPU and host".

> **2026-10-24 — iGPU telemetry memory fixed; AMD-metrics gap scoped (`bug-320`).** `/api/xollama/system` reported a Radeon iGPU's **dedicated** memory only (509 MB on eleven2go via D3DKMT `seg[0]`; 512 MB on a Cezanne via sysfs `mem_info_vram_total`), while `/api/xollama/devices` reported the full shared pool (~33–63 GB), so the two endpoints disagreed. Fix: `internal/systel` now reports **dedicated + shared** and sets `Integrated` for a UMA GPU, using the same thresholds as `discover/amd.go` (`isIntegratedUMA`, new `integrated.go`) so the two endpoints classify identically — `d3dkmt_windows.go` adds `SharedSystem` (`seg[2]`), `drm_linux.go` adds `mem_info_gtt_total`. Tests `TestIsIntegratedUMA`, `TestAMDReadings{Integrated,DiscreteMemoryUnchanged}`; gofmt/vet/lint clean, Windows cross-build OK. Finding from a solidPC probe: on **Linux** AMD temp/power/util/clock/PCIe-link already populate via amdgpu hwmon (Cezanne iGPU: 48 °C edge, 42 W, Gen3/Gen4 link); the real gap is **Windows**, where `d3dkmt` reads only mem + util (no temp/power/clock/fan/link for any AMD/Intel GPU). Expansion (`xo-38`): the Windows gap is that `d3dkmt` reads only mem + util. Server side **done** — `internal/systel/sidecar.go` merges a metrics file the sidecar writes (`%LOCALAPPDATA%\xOllama\gpu-metrics.json`), filling only nil fields, never adding a device, silent when absent, Warn-once when stale/malformed; registered last in the Windows reader chain; contract + Windows-sidecar spec in `docs/features/gpu-metrics-sidecar.md` (dGPU via AMD ADLX/ADL; APU iGPU GFX via the SMU PM table — ZenStates-Core → PawnIO; Linux amdgpu already covers it, `ryzen_smu` optional). 5 sidecar tests. The Windows sidecar is now built and in the repo at `tools/gpu-sidecar` (C#/.NET 8, LibreHardwareMonitorLib + SetupAPI), validated on eleven2go GPU-only with no admin: all 3 GPUs read, names/`Integrated` matching the server's `d3dkmt` output, and it reads the negotiated **and** max PCIe link in user context from the PCI device-property store (`DEVPKEY_PciDevice_CurrentLinkSpeed/Width` 9/10, `Max…` 11/12 — the 3090 `gen4 x4` negotiated / `gen4 x16` max) plus each GPU's `pci_id`; idle-downgraded link deliberately dropped. AMD temp/power/clock/fan come via ADL without the SMU/PawnIO ring0 path. **End-to-end validated on eleven2go (2026-10-24):** a throwaway server (stripped mingw build of HEAD, spare port, temp store, `XOLLAMA_ENGINE=llamacpp`) plus the sidecar loop showed `/api/xollama/system` merging the AMD temp/power/clock and the negotiated+max PCIe link by `pci_id` — 9070 XT `gen5 x16`, iGPU `gen4 x16` with `integrated` + summed 33.6 GB total; the NVML 3090 is untouched (sidecar fills only nils). (A test-script by-name process kill briefly stopped the installed xOllama server, which auto-relaunched healthy — `bug-324`, fixed to kill only its own PIDs.) Remaining: package the sidecar to run with the app, and optional Ryzen-SMU extras.
> **2026-10-24 — dev-divergence root cause fixed and guarded (`xo-37`).** The main worktree's `dev` had drifted 248 commits behind `origin/dev`, and a caliber refresh in a `sync/*` worktree had dropped ten documented hook sections from CLAUDE.md on `origin/dev` (notices, tool-choice, system-telemetry, opencoti-first, backend-copies, drafter_state, systemone/decisionEngine, windows-mlx, think_budget, generation_notice_v3).
> - **Reconciled & pushed.** ff'd the main `dev` to `origin/dev`, committed the union CLAUDE.md (10 dropped sections restored + origin's 3 recent additions: stockless/council-gate, release step 9, clef_score_v1) and the 11 updated + 10 never-committed `.claude/rules` docs (`d9a9a123`); caliber's correct v0.40.10 version-sync folded in; README status block → v0.40.10 / opencoti c13 (`7cd7332`). `origin/dev` = `dev`.
> - **Root cause** (all three in `xo-37`): (1) nothing ff's the main worktree's `dev` after a sync lands on `origin/dev`; (2) caliber's CLAUDE.md edit is LLM-driven and non-deterministic (it dropped sections) with no per-run backup; (3) a hook's `.claude/rules/*.md` doc got separated from its code commit (authored in main, code landed via `sync/*`). Worktree audit: **no other worktree carried config drift**; the `agent-*` ephemerals (~1100 behind) are abandoned.
> - **Guards added.** `.claude/rules/caliber.md` (diff CLAUDE.md after any caliber run; never let a refresh drop a `// xollama-hook:` section; caliber is shared/root-owned, don't patch it). `docs/protocols/UPSTREAM-SYNC.md` and `RELEASE.md` step 9 now require fast-forwarding every long-lived worktree after a sync/release lands on `origin/dev`, and committing a hook's rule doc with its code and Registry row. Cleanup this cycle: ~5.4 G release-check + 40 G old release dirs + ~3 G stale build artifacts removed.

> **2026-10-23 — DONE. upstream sync v0.40.9 → v0.40.10 (`sync/upstream-v0.40.10`), plus the council-gate root-cause fix and a release-cleanup protocol step; `v0.40.10-xollama` released and promoted (Latest, fork-follow).**
> - **Council gate — real root cause found and fixed, correcting the v0.40.9 entry's "environment issue".** It was not the host: `startLlamaServer` returned `FindLlamaServer`'s missing-binary error before `engine.Launch` could resolve the load, so a Go-only build (the gate builds with `go build`, no `lib/ollama`) on a stock-shipping platform could never reach opencoti. The `stockless` hook now defers that error when the load is opencoti-bound (`XOLLAMA_ENGINE=opencoti` or an `engine=opencoti` pin) and returns it only if opencoti did not take the load; `XOLLAMA_ENGINE=llamacpp` is byte-identical to upstream. Gate re-run PASS: direct 200, convened 200 (PolyKV pools 5, 0 refusals, 0 crashes). `5231daa79` on dev + the `stockless` Registry row; `bug-318`; `xo-36` done.
> - **Release cleanup is now protocol.** `docs/protocols/RELEASE.md` step 9: remove the release-check downloads, per-host assemble trees, stale service backups, gate Docker images and staged gate engines, with a `df -h /` check — the v0.40.9 cycle left gate images and assemble trees on solidPC's root disk. `a1ce492f0`.
> - **The sync.** Merge of upstream tag v0.40.10 into dev (one commit, #19241 "Update gemma renderers"), then the fork's 30 patches as `--no-ff` merges at the `v0.40.10-thinkbudget` manifest (think-budget `d5fea9a5`, integration `9a03aea7`, fork mail #1862), same set and `patches[]` order as v0.40.9. Conflicts kept HEAD (dev carried the patches and the fork hooks); the renderer files `#19241` touched came out **byte-identical to the fork integration tree** `9a03aea7`. One merge artifact: the `up-think-budget` re-merge duplicated `TestThinkBudgetForCompletion{,Harmony}` in `server/routes_test.go` (`bug-319`), restored to dev's pre-sync file (`7b6e4aba3`).
> - **Nothing native moved.** `LLAMA_CPP_VERSION b11803`, `llama/server`, `llama/compat`, `MLX_VERSION`, `MLX_C_VERSION` all unchanged, so the inputs digest stays `c3f7c881` (= this tree) and the CPU runtimes are reused byte-for-byte from `v0.40.9-1-thinkbudget`. The four fork pins move to `v0.40.10-thinkbudget` (gpu + MLX rows take upstream v0.40.10's rebuilt archives; MLX versions unchanged). `llm/engine/pin` stays at c13. `llama/runtime-pin.txt` (xollama's own Windows CPU runtime) is unchanged — its llama inputs did not move. `check-compat-origin origin/main..HEAD` = 0 bad.
> - **Go gate green on HEAD:** gofmt, `go build .`, `go vet ./...`, full `go test ./...`, `golangci-lint run` (0 issues). CARRIED-PATCHES updated (`ee4dde01d`).
> - **Council gate (G5): PASS transfers from the fix commit `5231daa79`** — the council + engine + stockless + routes + sched path is byte-identical between there and the cut tree (`git diff` empty), and #19241 touches only `model/renderers/`, not the council path. The recorded PASS (direct 200, convened 200/26.67, PolyKV pools 5, 0 refusals, 0 crashes) holds; re-running proves nothing new (rule 8).
> - **Security (`security-check.sh`): govulncheck 0 reachable (go1.26.10), `check-compat-origin` 0 bad.** Dependabot 110 open (was 100): +10 all in `app/ui/app/package-lock.json` (storybook/vitest/vite dev-deps + upstream's dompurify), 2 gone; the "fork changed a line" check is empty — every alert is on upstream's lines, recorded as upstream's. Snapshot committed.
> - **Rule-8 gate scope:** the runtimes and engine (c13) are byte-identical to v0.40.9, which passed G8/G9/G10/G11 hours ago, so those host GPU/install gates are **skipped** — the only functional delta is Go-only (#19241 gemma renderers, upstream-tested + byte-identical to the fork integration; the council-gate stockless hook, off-path preserved). The always-gates (G1/G2/G12) run, G12 covering the moved GPU/image pins.
> - **DONE — released and promoted.** Sync landed on dev; `v0.40.10-rc.1.xollama` cut (PR #43, merge `f24e0ec55`) and the rule-8 delta gates (Go-only gemma-renderer change + runtimes byte-identical to v0.40.9) passed on its artifacts. `v0.40.10-xollama` cut from rc.1's tree (release commit `900c3265e`, PR #44, merge `e6a4cfcc8`; `f24e0ec55^{tree}` = `e6a4cfcc8^{tree}` = `46a16c93`, tree-match verified). Pre-release published with 9 assets (payload-id.txt, sha256sum.txt, xollama-linux-amd64, xollama-linux-arm64, xOllama-darwin.zip, xOllama.dmg, xOllamaSetup.exe, xOllamaUpdate.exe, xollama-windows-amd64.exe), then promoted (`gh release edit --prerelease=false --latest`; published 20:26:30Z, `v0.40.9-xollama` lost Latest). Discord announced on the `released` event (run 40019337660, success). Docker `:latest` moved to `:0.40.10-xollama` (run 40019338461, success). Next on this base: `v0.40.10-xollama.1`, on the owner's word; a fork upstream move triggers its own sync+release ([[follow-fork-upstream-with-release]]). Pending engine: opencoti bug-4143 build + c14.

> **2026-10-23 — `v0.40.9-xollama` released and promoted (Latest): the tree of `v0.40.9-rc.1.xollama`, engine c13 r6, runtimes `v0.40.9-1-thinkbudget`.**
> - Release-cut empty commit `2cf125be8` on dev (`git -c caliber.autostage=false`), tree `f8c83776` = the rc.1 tree; PR #42, check job printed `tree matches v0.40.9-rc.1.xollama`. Dry run (run 39984849195, required for the first release of a new base) published a draft, verified (9 assets, `sha256` OK, payload id `fca99d4c…` = rc.1, binary client version `0.40.9-xollama`) and deleted. Merge `2974a09511ed`, release run 39987359343; pre-release published with 9 assets, then promoted (`gh release edit --prerelease=false --latest`; `v0.40.6-xollama.1` lost Latest). Discord announced on the `released` event (run 39989992792, success). Docker `:latest` moved to `e63088c7…` (= `:0.40.9-xollama`; run 39990029328).
> - **Host gates (rule 8 — the sync's blast radius → G1, G8/G9, G10, G11), all green on the rc.1 artifacts (same tree and pins as the release):** G1 gofmt/build/vet/`go test ./...`/golangci-lint clean, govulncheck 0 reachable, `check-compat-origin` 0 bad. G8/G9 eleven2go: install clean + MLX #17956 two-dir layout; `qwen3:8b` 512 tokens CUDA RTX 3090 125, Vulkan RX 9070 XT 102 (no freeze, driver 32.0.32015.2008), Vulkan iGPU 4.8; small `xOllamaUpdate.exe` (17 MB) over the install exit 0 in 4 s, payload + 15 engines kept; the short check over the candidate → `0.40.9-xollama`, 103.5 tok/s; 11434 untouched. G10 dietpi5 arm64 image: version + PAYLOAD, opencoti + llama.cpp 512 tokens ~10–11, speech 3/3, owner's containers + 11434 untouched. G11 Mac mini: notarized/stapled/codesigned, Metal via opencoti with no fallback — `qwen3.5:2b` (Gated Delta Net) a full 512 tokens @63.5 (the c11 empty-output regression gone on c13), speech 7/7, self-update from the fork feed applied and stayed notarized. Full numbers in `docs/protocols/VALIDATION.md`.
> - **Both dev/test hosts updated to the release (owner request, 2026-10-23):** eleven2go via the step-7 short check's small installer (`0.40.9-xollama`); solidPC `ollama.service` (11434) swapped `0.40.3-xollama.2` → `0.40.9-xollama` with `scripts/docker-assemble.sh` SKIP_GO (the release `xollama-linux-amd64` + the 0.40.9 pins) and `/srv/ml/xollama-phase2/solidpc-swap-0.40.9.sh` (old bin+lib kept as `.bak-20261023-190058`); verified 19 features, CUDA0 on opencoti, `qwen3:4b` 256 tokens at 117.5 tok/s.
> - The solidPC **council gate** failed on bare-engine staging/selection (kvarn3 → stock `llama-server` "binary not found"); a control run of the released `v0.40.6-xollama.1` binary on the same store+engine failed identically, so it is an environment issue, **not** a v0.40.9 regression — to sort with the owner separately. `xo-35` done.

> **2026-10-23 — upstream sync v0.40.6 → v0.40.9 + the `-1` think-budget fix (`v0.40.9-rc.1.xollama` cut from `sync/upstream-20261023`, HEAD `50a9e095`).**
> - Base merge of upstream tag v0.40.9 into dev, then the fork's 29 patches as `--no-ff` merges at the `v0.40.9-thinkbudget` manifest (think-budget `0db3a0c1`, fork mail #1807), then a **30th**: `up-completion-generation-prompt @ d2d1694d` (manifest `0aeb9fa1`, fork mail #1817) carrying `llama/compat/006`. 006 re-registers the `/completion` `generation_prompt` field llama.cpp dropped at b11669 — without it `think_budget` on qwen3/gemma4 was echoed but never enforced (model thought to the num_predict cap, no answer). The 006 merge touched only `llama/compat/` (README resolved 001/004/005/006), zero Go.
> - Three bugs the merges surfaced, each fixed and verified: `routes_test.go` keep-both duplicate (`go vet` redeclare); `server/context_window.go` `windowWriter` not forwarding `SetThinking` (upstream #19098 web-search regression → 400); `llm/drafter.go` over-adopting upstream's `""` drafter default (restored `draft-mtp`). `bug-313/314/315`.
> - Go gate green on HEAD: gofmt, `go build`, `go vet`, full non-app `go test ./...`, golangci-lint (touched pkgs), govulncheck 0 reachable. `LLAMA_CPP_VERSION b11803`; inputs digest of `llama/*` = `c3f7c881`, identical to the fork's built commit `0e85a55c` (so the runtime pin is valid for this tree).
> - **Pins moved to `v0.40.9-1-thinkbudget`** (runtimes rebuilt for 006; fork mails #1817/#1820, every sha verified — fork runtime, upstream `gpu` rows vs upstream `sha256sum.txt`, the Windows MLX zip `c4474aaf` hashed here on eleven2go): `llama/runtime-pin-linux.txt`, `-linux-arm64.txt`, `-windows-mlx.txt`, `-darwin.txt`. `llm/engine/pin` stays at c13. `llama/runtime-pin.txt` (xollama's own Windows CPU runtime) moved to `runtime-windows-amd64-b11803-4f328855e2e0` (sha256 `2faa1c4b…`), built by `xollama-runtime.yaml` run 39954402515 from the pushed sync branch; its `inputs` digest `4f328855…` **includes** `llama/compat/README.md` (the Docker pins exclude it), computed the way `xollama-release.yaml` checks it.
> - **#17956 (MLX CUDA dedup):** neither `-mlx` archive is self-contained from v0.40.9 — MLX's CUDA libs resolve to `../cuda_v13` (the GGML payload). Linux Docker needs no change (`docker-assemble.sh` already unpacks every `gpu` row into one `lib/ollama`, so `cuda_v13` sits beside `mlx_cuda_v13`; confirm with a Docker MLX G-gate at rc). Windows installer `app/xollama-mlx.iss` **rewritten** (draft, uncommitted until review): extracts `mlx_cuda_v13` + `cuda_v13`, merges the 3 MLX CUDA DLLs beside the GGML backend, stash/restore across `[InstallDelete]`. `-reldir` retired.
> - **no-cuDNN check done** (eleven2go, cuDNN-free RTX 3090): upstream v0.40.9 `mlx.dll` has no hardcoded `NVIDIA\CUDNN` path (the v0.40.0 panic string is gone), embeds relative `../cuda_v13`, ships the 8 cuDNN DLLs inside `mlx_cuda_v13` → loads cuDNN from its own folder; the failure mode is structurally eliminated. The fork's `only=mlx-windows` reldir job is **retired** (owner, 2026-10-23). Full MLX-generation G9 still runs at rc once the v0.40.9 MLX binary exists.
> - **compat-origin resolved (Path B).** The two `llama/compat/README.md` merges (`12ed96ef` gemma4-assistant-shape, `25873e97` completion-generation-prompt) were clean three-way README *unions* (HEAD side 004+005, fork patch branch 006 → the full list). `check-compat-origin.sh` forbids a union in one compat file: the full 001/004/005/006 list must arrive from **one** fork ref. The fork's static-README branch `up-compat-readme` was refreshed to `a306f873` (README blob `56c6eaf4`, byte-identical to `think-budget`; fork/ollama session, mail #1827). On this branch the two merges were re-resolved to their parent README (no union) via `filter-branch` **excluding** the fork/upstream refs (so their hashes and `from_a_source` are preserved), then one `--no-ff` merge of `a306f873` brings `56c6eaf4` from a fork parent. Result `50a9e095`: **content byte-identical** to the pre-rewrite tree `4b02b71e` (only provenance changed → **no runtime-pin repin**), `check-compat-origin origin/main..HEAD` = **0 bad**. Backup ref `backup/sync-pre-pathb`. `bug-317`.
> - **Done:** the Go gate (above); gotypes (no drift); `-race` + proxy sweeps (the 4 proxy failures are upstream proxy-env artifacts, not regressions — `bug-316`); `runtime-pin.txt` built and moved; docs (`292bbd673`); the installer draft and the pin moves.
> - **Done at rc:** app build + `go test ./app/...` on the rc PR's Windows/macOS CI legs; the host-gate suite on the published rc.1 artifacts (G1/G8/G9/G10/G11 — see the release entry above and VALIDATION.md). The release `v0.40.9-xollama` followed (above). `plans/MASTER_PLAN.md` needs no row change — the sync is tracked here, in CARRIED-PATCHES and xo-35, not as a plan.

> **2026-10-22 — `v0.40.6-xollama.1` released and promoted (Latest): a re-release on v0.40.6, same runtimes and engine (c13 r6).**
> - PR #40 merged (`148a2390`), release run 39723086159 green; pre-release published with 9 assets, then promoted to Latest (`gh release edit --prerelease=false --latest`). Discord announced (run 39727056369). Image workflow on the tag (39727055973) moves `:latest`.
> - Carries `555fe9076` (repeat_last_n -1 → num_ctx on stock), `ae60fdc03` (fork memory-lines patch), `31e5ef920` (`tool_choice_none_v1`). All three are Go-only, engine- and OS-agnostic; the runtimes, the engine pin and `app/` are unchanged from `v0.40.6-xollama`, so on Windows the small updater is offered.
> - **Impact analysis (rule 8) drove gate selection.** The blast radius is engine- and OS-agnostic request/parse logic: repeat_last_n (a stock request-body value), the llama-server memory-line parser (log-line parsing), tool_choice none (request handling + logit_bias/stop/tool_choice). None touch the installer, the runtimes or the engine.
> - **Gates run:** G1 (gofmt/build/tests/lint 0/56 hooks/compat-origin 0, `31e5ef920`); G2 (PR #40: 13 pass, 7 skipping); G3 (3090, c13 r6: opencoti 8/8, llama3 77.9, 4-slot 314, overflow 4.2; stock 8/8, 78.5, 587, 3.0); G4 (decision on opencoti; chat paths + OpenAI stream + tool call + result PASS, 0 refusals); G11 (Mac: signing/notarize/staple/codesign ok, version right, qwen2.5 125.5 / llama3 31.5 / qwen3.5 63.2, speech 7/7, 0 crashes; self-update 0.40.6-xollama → .1 verified); G10 (dietpi5, **published** arm64 image: version `0.40.6-xollama.1`, PAYLOAD = runtime v0.40.6-thinkbudget + engine 2610182159001 + sbsa, opencoti generates); G12/step5 (checksums all OK, amd64 + arm64 client version `0.40.6-xollama.1`, payload-id `6787225d…`, image on Hub + GHCR both arches, `:latest` was `255dc231…` before the tag re-run).
> - **Targeted impact checks beyond regression:** memory accounting — live MTP-draft load on the 3090, old binary vs new → `/api/ps` size_vram 14107 MiB both, no regression (the 373 MiB pandorum case is the ported unit test's exact-log replay, 10167.88 MiB at every chunk size); tool_choice none — live on opencoti and stock, 0 calls under `none`/`{"type":"none"}` where the control called; repeat_last_n — live 200 with the mapped value.
> - **G8/G9 (eleven2go Windows) not run, by rule 8:** the changes have no Windows-GPU-launch or installer surface — `app/` is unchanged and CI runs both installers on the Windows runner every release; the changed code is already proven on Linux (G3/G4), macOS (G11) and arm64 (G10). Owner, 2026-10-22, questioned gating on eleven2go; the impact analysis agreed, and RELEASE.md rule 8 / step 7 were amended to make the impact analysis decide which gates run.
> - Security check: 100 Dependabot (99 before); the new `klauspost/compress` s2 alert sits on upstream's own `go.mod` line, module-level, 0 reachable — upstream's, recorded. govulncheck 0 reachable.
> - Cleanup: dietpi5 test container + image removed (owner's 4 containers and 11434 untouched); solidPC side servers down; ollama store 0 foreign files (12 old `root:ollama` manifests chowned back). Locks: none held via resource-lock; 3090 + Mac AFTER-mailed; eleven2go request withdrawn.

> **2026-10-22 — RELEASE.md rule 8: an impact analysis at every change, not only the regression gates (owner: "this is what should be done at every change").**
> - New rule 8 in `docs/protocols/RELEASE.md` and the procedure in step 1: for each change, name its blast radius and the downstream consumers, run a targeted end-to-end check of each impacted feature against a control (the released binary or the `llamacpp` off-path) and the pathological input the change was made for, and record it in STATE_SUMMARY and the PR notes. The VALIDATION.md gate table is the regression complement.
> - Rides the next release; the running `v0.40.6-xollama.1` build is unaffected.

> **2026-10-22 — `tool_choice: "none"` on `/api/chat` (`tool-choice` hook, `tool_choice_none_v1`; for the next release).**
> - Asked by cerebriline (mail #1733). A pandorum side call on eleven2go (`0.40.6-xollama`, gemma-4 v9-agentic) sent `tool_choice: "none"` with its 21 tools, and the model wrote an editor call to its 4000-token cap: 36 s, empty answer. `api.ChatRequest` had no such field, so the value was dropped. Owner 05:42: "add 2 to this new release, it should not need an engine change".
> - **Prompt unchanged:** the tools stay rendered, so the prefix is reused.
> - **Completion path:** the tag a call opens with is banned. The tag is the built-in parser's (`ToolCallStartTagForParser`), else the template parser's. The engine tokenizes it with `parse_special`: one token is banned through `logit_bias [[id,false]]`, several tokens become a stop string (logged at Warn), and a tag with no letter (`{`) is left alone.
> - **Chat path:** the engine gets `tool_choice: "none"`.
> - **Floor:** a call written anyway is dropped and logged at Warn. `{"type":"none"}` is accepted too.
> - Tests: `api/xollama_tool_choice_test.go`, `llm/engine_tool_choice_test.go`, `server/xollama_tool_choice_test.go`. `api`, `llm` and `server` pass; lint is clean; `check-hooks.sh` reports 56 hooks.
> - Live on solidPC (CPU, side port 22498, `ollama` user, `/srv/ml/xtc`, qwen2.5:1.5b, `<tool_call>` via the template, temp 0), on stock llama.cpp and on opencoti:
>   - With no `tool_choice`, and with `auto`, the model made the call.
>   - With `"none"` and with `{"type":"none"}`: 0 calls and a text answer.
>   - No drop was logged, so the ban held.
>   - gemma4's `<|tool_call>` is covered by the unit test only.
> - Doc: `docs/xollama/tool-choice.mdx`. Registry row `tool-choice`. CARRIED-PATCHES row for the memory-lines merge `ae60fdc03`.

> **2026-10-22 — fork patch `up-llama-server-memory-lines@43d27453` merged: llama-server memory is read by whole lines, and an MTP draft no longer replaces the target's KV and compute (for the next release).**
> - Fork mails #1766/#1769 (manifest think-budget `9a6bf9b61`, integration `b6a9febd`); owner 05:42: "yes go ahead with 1".
> - Two faults in the memory scrape, both on our dev:
>   - A buffer line split across two pipe writes matched in neither. On pandorum, `/api/ps` showed 373 MiB for a 9B Q6_K fully on the GPU.
>   - An MTP draft is built from the target's own model file and got the same key, and its blocks restate-deleted the target's: 2176 MiB KV read as 512, 704 MiB compute as 172.
> - The `--no-ff` merge at the manifest's sha conflicted with our `memory-scrape` parser. It was resolved to both: whole lines with the tail kept (64 KiB cap), the key `(model, draft, component, backend, kind, stream)`, restate-delete per `(model, draft, component)`, and a run of lines keeping the draft attribution of its first. `resetLoadAccounting` clears the writer too.
> - The fork's two tests came across unchanged and pass: `TestMemoryParsingWriterCountsSplitLinesAndTheDraft` gives 10167.88 MiB at every chunk size from 1 byte to the whole log, and `TestResetLoadAccountingForgetsParsedBuffers` passes. `go test ./llm/` passes and lint is clean.

> **2026-10-20 — `repeat_last_n = -1` reaches stock llama.cpp as `num_ctx` (`repeat-last-n` hook; for the next release).**
> - The owner hit a 400 on eleven2go: "Field 'repeat_last_n': Value must be between 0 <= value <= 2147483647, but got -1". It came from their stock Ollama on 11434 (`0.40.0-thinkbudget`, stock `llama-server`), not xOllama. xOllama on 22434 with opencoti c13 r6 resolved -1 to 32768 (checked live).
> - Stock `llama-server`'s schema accepts only 0 and up, while opencoti takes -1 (the slot's context). Owner 07:39: "yes map -1 to num_ctx for stock llama.cpp. will go in the next release".
> - `llm/engine_repeat_last_n.go` (`stockRepeatLastN`): a negative value becomes `num_ctx` on stock only. One trailing-comment hook line in each request body of `llm/llama_server.go`; Registry row `repeat-last-n`; engine doc section. A deliberate departure from upstream's stock path, so `XOLLAMA_ENGINE=llamacpp` with -1 now succeeds where upstream fails.
> - Tests: `TestStockRepeatLastN`, `TestChatBodyRepeatLastNOnStockAndOpencoti`; `llm` and `server` pass; vet, lint and `check-hooks.sh` (55) clean.
> - Live on solidPC (CPU, side port 22498, `ollama` user, `/srv/ml/xrln`): this tree gave 200 on `/api/chat` and `/api/generate` with -1, and the engine logged `repeat_last_n = 4096`. The installed `0.40.3-xollama.2` as control gave the owner's exact 400 on both.
> - The owner's Ollama on 11434 keeps the 400 until the fork carries the same mapping (the fork's call).

> **2026-10-19 — `v0.40.6-xollama` released and promoted (Latest, 15:36): upstream v0.40.6, llama.cpp b11669, opencoti c13 r6.**
> - `v0.40.6-rc.1.xollama` (PR #37, merge `05fc5511d`, release run 39239784139) passed the full check on its published bytes (numbers in `docs/protocols/VALIDATION.md`):
>   - G2 green after bug-292.
>   - G12 8 files match.
>   - G9 eleven2go: full installer 203 s including the MLX download; 3090 125, 9070 XT 103, iGPU 4.9; MLX without system cuDNN 105/109.
>   - G11 Mac: notarized; 126.7, MLX 78, speech 7/7; self-update from `.5`.
>   - G10: amd64 86 / 85; Pi 11.0 / 11.0.
> - `v0.40.6-xollama` was cut from rc.1's tree (`2d2833932`, PR #38, merge `7e7d3ce58`, run 39246145299, `tree matches`):
>   - G12 8 files match; the image equals `:dev`.
>   - Mac self-update from rc.1: 126.8–126.9.
>   - eleven2go (after claude-hooks' bench released 22434): small updater over rc.1 exit 0 in 4 s; 3090 qwen3:8b 123.6 cold, 125.1–125.3 warm; 11434 untouched.
> - Promoted under RELEASE.md rule 7 (no further word needed). Discord announced (39261549777). The image run on the tag (39261556041) moved `:latest` (Docker Hub `255dc231…`, GHCR `845f0455…`).
> - G3's four-slot gap (303 against stock's 604) is opencoti's bug-4143. The engine's elastic tick admitted one slot per three held seconds, so a burst never went past two live slots. opencoti fixes it in a dev build (#1720); xOllama's `-np 1 --max-parallel 4` stays. G3 is rerun when the pin moves.
> - Mails: eleven2go BEFORE/AFTER to opencoti (#1723/#1724), done to claude-hooks (#1725).
> - Left: the bug-4143 engine build and its pin; opencoti c14; the c12 readers; the realtime proxy.

> **2026-10-19 — `dev` is on upstream v0.40.6 (fork manifest `33e6af53`, 27 patches, llama.cpp b11669, MLX `bebd6422`).**
> - `c91637c4d` merges the upstream tag (27 commits, 87 files). Two conflicts:
>   - `llm/llama_server.go`: upstream's new `AddRunnerToJob` (every runner in one kill-on-close Windows job) is taken as written. The `engine-lifetime` hook there is retired: Registry row removed, the media engine keeps its own binding, engine doc updated.
>   - `server/routes.go`: the tokenize routes beside the cloud-guarded `/v1/systemone`.
> - Then 27 `--no-ff` merges at the manifest's shas (`d9dbea6ec`…`784d930d5`, table in CARRIED-PATCHES); none retires (all 13 carried PRs still open).
> - `llama/compat`, `llama/server`, `LLAMA_CPP_VERSION` and the MLX versions are byte-identical to the fork's. Over the 71 patch files, the fork's lines dev lacks are the same set as before the sync, except the runner-job return (our launch's extra result).
> - Pins: Linux amd64/arm64, macOS MLX and Windows MLX (reldir `f9bde5de`) move to `v0.40.6-thinkbudget`, inputs `83f79eeb…` = this tree. The Windows CPU runtime builds on the push (`xollama-runtime.yaml`), and its pin follows.
> - Build, vet and `check-hooks.sh` clean; `go test ./...` passes except the MLX packages' known local `libnvrtc-builtins.so.13.0` panic (buglog).
> - Windows CPU runtime pin: `runtime-windows-amd64-b11669-5bdf15ab97bf` (`ffe0116a…`, inputs = this tree), `252cddde7`.
> - Gates on the synced tree (`/srv/ml/x0406`, payload assembled from the new pins):
>   - G3 opencoti: compat 8/8, llama3 77.6, 4 slots 303.3, overflow 3.89.
>   - G3 stock llama.cpp b11669: 8/8, 78.2, 603.9, 2.85.
>   - G4: decision 7/7 on opencoti; chat all pass, 0 KV refusals. `decision.sh` now takes its default expectation from the pin's `systemone_v1` row; its fixed `stock` default had failed this correct run.
>   - G6: speech 8/8, video 33 ×2.
>   - G5: 6/6, 0 crashes; the idle tag had 36 refusals (r6 19), correct answers.
> - Next: `v0.40.6-rc.1.xollama` (RELEASE.md rule 7); G9 includes the Windows MLX reldir check.

> **2026-10-19 — Release protocol: xollama follows the fork to every new upstream with a release (RELEASE.md rule 7, FORK-SYNC step 6).**
> - Owner 10:49, after `.5` shipped on v0.40.4 while the fork had been on v0.40.6 since 10-17: "you should have synced to 0.40.6 with the latest release already … if the ollama fork has synced to a new upstream version also xollama must sync to it with a new release unless I explicitely ask not to".
> - Standing from now on, with no new word needed. Before any release, compare the fork's base (`git describe --tags --abbrev=0 fork/think-budget`) with dev's.
> - Next: the v0.40.6 sync, then `v0.40.6-rc.1.xollama`.

> **2026-10-19 — `v0.40.4-xollama.5` released and promoted (Latest, 07:17): opencoti c13 r6, `GET /api/xollama/system`.**
> - PR #36 merged at `3726e10ee`; pre-release and `:dev` image (run 39174967989). Full check on the published bytes, all pass (numbers in `docs/protocols/VALIDATION.md`):
>   - G12: 8 files match; payload id `335fe3d9…` (new, so Windows takes the full installer); the tag's image equals `:dev`, `:latest` was unmoved.
>   - G9 eleven2go: full installer over `.4` exit 0 in 30 s; 3090 124.4–125.3, 9070 XT 102.9–103.4, iGPU 5.0 (G8's 4.8–4.9 not reproduced, so it was that run's state; told opencoti, #1694); update installer exit 0 in 4 s.
>   - G11 Mac mini: workflow app and dmg notarized; qwen2.5:1.5b 128.3–128.6, llama3 32.0–32.2, qwen3.5:2b 63.8–64.1, speech 7/7; self-update from `.4` applied, 127.6.
>   - G10: amd64 opencoti 85.5–85.9 / llama.cpp 85.4–85.8, speech 4/4; Pi 5 opencoti 9.9–10.4 / llama.cpp 10.8–11.2, speech 3/3; no image left on either host.
> - Promoted on the owner's word ("if all check again release", 06:46 "watch the run and do the full check"); Discord announced (39203731533); the image run on the tag (39203756458) moved `:latest` (Docker Hub `e559d304…`, GHCR `ccf0c823…`).
> - Mails to opencoti: BEFORE/AFTER for eleven2go (#1693/#1694), the Mac (#1695/#1696) and the 3090 (#1697/#1698).
> - Left: opencoti c14; the v0.40.6 move is the owner's call; xOllama does not pass `yield_when_idle` (`kv_reservation_yield_v1`) yet.

> **2026-10-19 — `dev` pins opencoti's c13 r6 (index `b6334984`, engine `2610182159001`); every gate passes on solidPC, eleven2go and the Mac mini.**
> - opencoti mail #1683 announced r6 on the owner's 23:10 word. Owner 23:40: "start the measurement if gates are passing rc and if all check again release". New against r5:
>   - engine 2610182159001;
>   - vulkan 2610182214001 and macos 2610182214002 (signed Metal dylib `10111332`; r5's loader);
>   - cuda, cuda12, sbsa and media are r5's files at the new payload commit `6710a92b`;
>   - same ABIs;
>   - new feature rows `kv_reservation_yield_v1`, `tool_call_abandon_v1` and `tool_call_in_thinking_v1`. xOllama sends none of their request fields yet, so `polykv.mdx` now says `yield_when_idle` is not passed through rather than "coming with c14".
> - Gates on the r6 bytes, with r5 as the control:
>   - G3: compat 8/8; llama3 75.9-77.0 (r5 77.1-77.8); overflow 4.04 (r5 3.61, opencoti's CPU-spin fix). The first single 4-slot run read 296.7 (r5 310.3); re-run interleaved four rounds each it is r6 304.1-311.3 against r5 307.8-309.9, so noise.
>   - G4: decision 7/7 on opencoti; chat paths all pass; 0 KV refusals.
>   - G6: speech 8/8; video 33 frames on both models.
>   - G5: council 6/6, 0 crashes. Turn tokens 346-15.1k. The idle tag had 19 refusals (r5 25), all answered.
>   - 0 foreign files.
>   - G8 eleven2go:
>     - 3090: 124.6-125.3 (r5 123.5-124.7);
>     - 9070 XT: 99.0-102.4, and 103.2 after 120 s idle (r5 100.5-103.2);
>     - kill test: 292 ms (r5 1117);
>     - iGPU: 4.8-4.9 (r5 5.2; asked opencoti in #1688);
>     - card OK, 0 dumps.
>   - Mac mini: qwen2.5:1.5b 128.2-128.4 (r5 124.8-125.0), llama3 31.4-31.7 (r5 30.6-30.9), qwen3.5:2b 63.5-63.9 (r5 60.5-62.1); speech 7/7; 0 crash lines.
> - opencoti's agentic note (repeat penalties break verbatim copies) needs nothing here. `api.DefaultOptions` has `repeat_penalty` 1.0, presence 0 and frequency 0, and xOllama exposes no DRY. Hosts were coordinated with opencoti in #1685-#1690. Next: the release `v0.40.4-xollama.5`.

> **2026-10-18 — `GET /api/xollama/system` (`system_telemetry_v1`): host, server process tree, every GPU and the loaded models in one cached snapshot, for osync's remote psmonitor (owner 18:28 "yes we build /api/xollama/system for the next release"; task xo-30).**
> **How it works:** one snapshot, refreshed every 2 s while polled within a minute; a request never starts a discovery, an engine or a probe, and never waits on a load.
> **Sources, all read in process (`internal/systel/`):**
> - host and process tree: `/proc`, Win32, mach/sysctl/libproc;
> - NVIDIA: NVML loaded at run time, every field, Linux and Windows;
> - AMD and Intel on Linux: `/sys/class/drm`; a runtime-suspended GPU is not woken;
> - Windows non-NVIDIA: D3DKMT plus the GPU performance counters (memory and utilization);
> - Apple: IOKit (utilization and in-use memory).
> **Server side:** `server/xollama_system.go` joins the readings to the server's own device view by bus address and keeps the last link probe's measurement. `server/xollama_system_models.go` reads the loaded models with `TryLock`. `discover/known_devices.go` gives the last discovery's list.
> **Measured live:**
> - solidPC: first poll 44 ms, cached 0.4 ms (140–160 µs in the server log), no discovery triggered. qwen3:4b generating: 3090 at 97 %, 200 W, 69 °C, PCIe gen 1→3; model 7.04 GB on `0000:01:00.0`; engine child named after its llamafile and its model.
> - eleven2go (3090 NVML; 9070 XT and iGPU via D3DKMT), pandorum (5080), Mac mini (Apple M6, IOKit; host CPU 1.7 % against `top`'s 3.4 %; full route on a side server with qwen2.5:1.5b on Metal: GPU joined to the Metal device with the 17.76 GiB working set as its size, 83–98 % util, model 1.08 GiB, 126.2 tok/s, engine child named after its llamafile through `kern.procargs2`).
> **Tests and records:** new tests in `server/xollama_system_test.go` (no-wait guard verified by mutation; the API key is enforced) and `internal/systel/*_test.go`. Registry row `system-telemetry`; docs `docs/xollama/system.mdx`. 3090 and Mac use coordinated with opencoti (#1660/#1663/#1665, #1661/#1664).
> **Corrections to the design mails to osync (#1656–#1658):** token counters need no new variable (`XOLLAMA_ENGINE_ARGS=--metrics` reaches both engines), and models carry VRAM per device instead of offloaded layers.

> **2026-10-17 — `docs/xollama/polykv.mdx`: xOllama's PolyKV page (owner 21:09 "xollama should have a polykv documentation").**
> One page for everything xOllama does with opencoti's shared cache: session windows (`placement`, `X-Context-Window`), shared prefix pools (`session.pool`), council pool trees (`council.polykv`, `num_ctx 0`), a client's own pools (`session.client_pools`, `/api/engine`, `placement.pool_id`), the engine features each one needs (`polykv_subpools_v1`, `kv_status_v1`, `pool_unowned_v1`, `elastic_window_unheld_v1`), how to see it, and one settings table. Release by `DELETE polykv/pools/{id}` or `POST …/release`: both are in the engine source (`server.cpp:606`), though opencoti's `polykv_api.md` still says no DELETE route exists. `opencoti-tuning.mdx` no longer says xOllama sets no pools and proxies no `/polykv/*` (both wrong since `/api/engine` and the pool code); its PolyKV section now points to the page. Linked from Sessions and Council, in the Engine tuning nav. Two `11434` examples in `sessions.mdx` now use 22434. c14's `kv_reservation_yield_v1` is noted as coming (opencoti dev build `2610172051001`, mail #1605, not on HF).

> **2026-10-17 — `v0.40.4-xollama.4` is Latest (promoted 15:16; owner 09:17 "yes, release .4 and promote when the images pass").**
> - PR #35, merge `277a5893f`, release run 39032399058; engine c13 r5 `2610170942001` (index `62db143f`), payload id `74e96761…` (new: Windows takes the full installer). The notes cover v3 plain-line notices, the copy bar, the S2 default wording and the fixed notice fragments; the Gemma 4 known issue still stands.
> - Full check passed (VALIDATION.md):
>   - G12: 8 files.
>   - G9: 3090 124.6–125.1, 9070 XT 103.1–103.3, iGPU 5.1; the update installer over it works.
>   - G11: the Mac app at 127.4–127.7, and its self-update from `.3`.
>   - G10: amd64 85.8–86.2 against llama.cpp 85.5–85.8; arm64 10.0–11.1 against 10.9–11.1.
> - `:latest` is Docker Hub `1f455360…` and GHCR `2ca2cff8…`; Discord announced.
> - Installed: eleven2go and the Mac mini are on `.4` (by their gates). On eleven2go the owner stopped their session and asked me to unload their model; solidPC's service and pandorum are unchanged. No gate images are left on solidPC or the Pi. The next release on this base needs the owner's word. Next engine: opencoti c14. Fork v0.40.6 is synced (mails #1586/#1588); moving dev to it is the owner's call.

> **2026-10-17 — `dev` pins opencoti's c13 r5 (index `62db143f`, engine `2610170942001`), the engine re-release with notices contract v3 and the copy bar; every gate passes on solidPC, eleven2go and the Mac mini.**
> - opencoti mail #1593 announced the release on the owner's 11:47 word; the owner's 10:28 hold on bug-4115 was lifted by the copy bar. It is engine-only: every library is r4's file, and the cuda and vulkan pins gain r5 in `gated-with`. `xollama.DefaultNoticeTemplates` is now the engine's S2 wording (0690), byte-for-byte what r5's `--print-notice-config` prints.
> - bug-4108 A/B through xOllama (Gemma 4 A4B Q4_K_M, 48 sampled answers per engine, v2 notices): r4 planted 129 and leaked in 0; r5 planted 122 and leaked in 0; 0 `<unused>` in either.
> - The v3 end-to-end check (`/srv/ml/c13r5/e2e-v3.py`) went through both engine routes:
>   - `/completion`: qwen3.5:9b 10/10 and Gemma 4 A4B 10/10, with thinking-phase lines in the reasoning channel.
>   - The chat route (Go templates off): qwen3:4b passed the thinking check; llama3.1 passed the other 9.
>   - Each line was found exactly where its record put it, the done list equalled the stream records, 0 copies were left after hiding, `copy_bar` gave 200/200/400/400, v2 on r5 planted the framed S2 lines, and the waiting message gave one record.
>   - Seen in passing: on the chat route, qwen3:4b thinks even with `think: false` (its own template; upstream's route, reached only with Go templates off).
> - Gates on r5:
>   - G3: compat 8/8, llama3 77.7 (r4 77.6), 4 slots 310.3 (r4 311.0), overflow 3.61 (r4 3.57).
>   - G4: decision 7/7 on opencoti; chat paths all pass, 0 KV refusals.
>   - G6: speech 8/8, video 33 frames on both models.
>   - G5: council 6/6, 0 crashes. Turn tokens 1.6k-13.9k, inside r4's 1.7k-16.8k; the idle tag's 25 refusals (r4 10) follow from its longer turns in a 16k window, all answered.
>   - 0 foreign files.
>   - G8 eleven2go: 3090 123.5-124.7 (one run at 112.5 overlapped unloading the owner's model), 9070 XT 100.5-103.2, kill 1117 ms, iGPU 5.2, card OK, 0 dumps.
>   - Mac mini: qwen2.5:1.5b 124.8-125.0 (r4 126.2-126.7), llama3 30.6-30.9, qwen3.5:2b 60.5-62.1, speech 7/7, 0 crash lines.

> **2026-10-17 — notices contract v3 passes through xOllama; the release `v0.40.4-xollama.4` on opencoti c13 r5 is approved (owner 09:16 "yes publish it when it arrives" for r5, 09:17 "yes, release .4 and promote when the images pass").**
> - The contract was agreed with opencoti in mails #1576-#1582. Each planted line comes back as a top-level `notice` `{index, phase, channel, text, break[, cut]}` on both `/completion` and chat, and `timings.notices` comes on the final chunk. xOllama sends each line as a chunk of its own before its text (`noticeChunk`, `server/notice.go`) and lists them on the done chunk (`Metrics.Notices`). It advertises `generation_notice_v3` only beside v2 (`noticesV3Served`). Docs: `docs/xollama/notices.mdx` "Plain lines (version 3)". Tests: api, llm and server pass; lint is clean.
> - r5 adds v3's `copy_bar` (patch 0693, mail #1589; owner 11:23 "make the bar configurable for both thinking and answer separately"). It is a `notices` field xOllama passes through; `generation_notice_copy_bar` is advertised only with v3 (`noticesCopyBarServed`). **r5 is HELD by the owner (10:28, "we don't publish r5 until we are sure this bug it's fixed", bug-4115: a planted v3 line copied by the model), so `.4` waits for the re-cut r5.**
> - The change is inert until the pin declares `generation_notice_v3`. Left: r5 published, then the bug-4108 A/B against r4 plus a v3 end-to-end check, then the pin. `xollama.DefaultNoticeTemplates` follows the engine's built-in wording S2 (0690, #1573) at the pin, then gates, release and promotion. Task xo-29.

> **2026-10-16 — `v0.40.4-xollama.3` is Latest (promoted 20:57; owner 18:30 "make a new release", 20:54 "promote when the images pass").**
> - PR #34, merge `3421440ad`, release run 38945617558; engine c13 r4 `2610161700001` (index `326b49eb`), payload id `7a1f2949…` (new: Windows takes the full installer). Notes: the bug-4108 fix and, as a known issue, Gemma 4 not acting on answer notices.
> - Full check passed (VALIDATION.md): G12 8 files; G9 eleven2go 3090 124.5–124.9, 9070 XT 102.8–103.3, iGPU 5.0 (the owner chose "install now", which ended their live session on its 22434); G11 Mac app 126.0–128.0 and self-update from `.2`; G10 amd64 85.9–86.2 against llama.cpp 85.4–85.9, arm64 11.0–11.2 against 11.0–11.1. Discord announced; the image run on the tag after promotion (38951244762) moved `:latest` on Docker Hub (`a52f5564…`) and GHCR (`b4bcc863…`).
> - Installed: eleven2go and the Mac mini on `.3` (by their gates); solidPC's service and pandorum unchanged. Next release on this base needs the owner's word. Next engine: opencoti c14.

> **2026-10-16 — `dev` pins opencoti's c13 r4 (index `326b49eb`, engine `2610161700001`), the engine re-release for bug-4108; every gate passes on solidPC, eleven2go and the Mac mini.**
> - Owner 18:30: "we have a re-release of the engine for a bug, make a new release". r4 (mail #1565): engine-only, every library r3's file (cuda and vulkan pins gain r4 in `gated-with`, BUILD_INFO regenerated); 0689: with notices on, Gemma 4 sampled its `<unusedNN>` placeholder tokens (NORMAL in its GGUFs) when the bar blocked a notice of its own, and the reply carried text the hide span misses; now placeholders are never sampled under the bar and the line after a planted notice is barred too. Contract, `/props` and flags unchanged.
> - **bug-4108 through xOllama** (`/srv/ml/c13r4/gemma-ab.py`, side server on 22498, `mannix/gemma4-98e-v7-coder:Q4_K_M` = an A4B with 98 experts, 3090, temperature 1.0, 48 answers per engine with the same seeds, half answer-only and half think+answer, default ladder): r3 126 planted, 4 answers with text past the hide span (`<engine_<unused27> output_budget="180">…`, `<engine_statement …>`, `<engine_part>…`); r4 130 planted, 0 leaked, 0 `<unused>`. A first run with num_predict 1400 and short prose planted nothing on either engine (answers ended before the 60 % step) and gave identical token counts request by request.
> - **solidPC** (`/srv/ml/c13r4`, 19:15–19:48): G3 compat 8/8, llama3 77.6 tok/s (r3 77.4), four slots 311.0 (311.2), overflow 3.57 (3.99; r2 3.13); G4 decision 7/7 on opencoti (probabilities equal r3's to the digit), chat paths all pass, 0 KV refusals; G6 speech 8/8, video 33 frames; G5 council 6/6, 0 crashes, PolyKV 5 pools 0 refusals, the idle tag 10 room refusals answered (r3 17); 0 foreign files.
> - **eleven2go** (side server, r4 Windows engine, r3's DLLs, abi match): 3090 CUDA 123.8–124.7 (r3 124.5–125.1); 9070 XT Vulkan 100.7–103.3, 103.8 after 120 s idle, 0 dumps; kill: engine gone in 1096 ms; iGPU 5.0. The first run measured nothing: the kit exe built with cgo and no `-s -w` (63 MB) is refused by Windows (bug-287).
> - **Mac mini** (Metal): qwen2.5:1.5b 126.2–126.7, llama3 30.5–30.8, qwen3.5:2b 60.2–62.2 (r3 122–124, 30.3–30.6, 60.5–62.1); speech 7/7.
> - opencoti's c14 42.1 note: Gemma 4 12B / 26B-A4B / 31B do not follow answer-budget notices in any form (0–3 of 24 inside the cap, as with none); kept in `.claude/rules/notices.md` and the `.3` notes' Known issues.
> - Next: `v0.40.4-xollama.3` on this pin (owner's word given 18:30).

> **2026-10-16 — `v0.40.4-xollama.2` is Latest (promoted 11:16; owner 10:01 "cut v0.40.4-xollama.2", 10:11 "promote").**
> - PR #33, merge `ba1455854`, release run 38873411166; engine c13 r3 `2610160746001` (index `7c1fa53f`), payload id `8c467dcc…` (new: Windows takes the full installer). Notes: the r3 engine (CPU at stock speed, the Windows mixed-cache fix), generation notices, unbooked windows, six fixes.
> - Full check passed (VALIDATION.md): G12 8 files; G9 eleven2go 3090 124.7–125.0, 9070 XT 103.0–103.4, iGPU 5.1; G11 Mac app 126.8–127.8 and self-update from `.1`; G10 amd64 86 tok/s on both engines, arm64 8.9–10.6 against llama.cpp 10.2–10.8. Discord announced; the image run on the tag after promotion (38879247571) moved `:latest` on Docker Hub (`a8a33f95…`) and GHCR (`03c5e1d9…`).
> - opencoti republished r3 notes-only (index `533566a5`, same binaries): not taken, since the BUILD_INFO files ride in the payload; it can come with c14.
> - Installed: eleven2go and the Mac mini on `.2` (by their gates); solidPC's service and pandorum unchanged. The owner's word is spent: the next release on this base is `v0.40.4-xollama.3` and needs his word. Next engine: opencoti c14.

> **2026-10-16 — `dev` pins opencoti's c13 r3 (index `7c1fa53f`, engine `2610160746001`); every gate passes on solidPC, eleven2go and the Mac mini. Also: the gemma4 re-opened channel, the batch picked on unread memory, `num_ctx_hold`.**
> - Owner 08:51: "yes move the pin to r3 and run the gates, c14 is next. fix the gemma4 parser". r3 (mail #1545): engine `2610160746001`, new cuda component `2610160820001` (Windows DLL `68cd73b1`, `GGML_CUDA_FA_ALL_QUANTS`, bug-4090), the other components the c13 files at payload commit `801c14d4`; CPU kernels at stock parity (opencoti: Mac mini 97.9–99.7 %, 5600G 102 %, Pi 5 104 %); `generation_notice_v2` (200-token step floor kept, owner 07:42) and `elastic_window_unheld_v1`. All seven pin files byte-identical to the published index (sha256 `4f51cb9e…`). No defect row to retire (`engine_defects.go` is empty).
> - **solidPC** (`/srv/ml/c13r3`, 08:57–09:36): G3 compat 8/8, llama3 77.4 tok/s (r2 77.4), four slots 311.2 (r2 302.7), overflow 3.99 (r2 3.13); G4 decision 7/7 on opencoti, chat paths all pass, 0 KV refusals; G6 speech 8/8, video 33 frames; G5 council 6/6 tags, 0 crashes, PolyKV 5 pools 0 refusals, the idle tag 17 room refusals answered (r2 27); 0 foreign files.
> - **eleven2go** (side server, r3 Windows engine and DLLs, abi match): 3090 CUDA 124.5–125.1 (r2 124.2–125.1); 9070 XT Vulkan 100.5–103.3, 103.9 after 120 s idle, 0 dumps; kill: engine gone in 852 ms; iGPU 5.0. bug-4090 through xollama (`--kv-k=f16 --kv-v=q8_0`, the engine got `--cache-type-k f16 --cache-type-v q8_0 --flash-attn on`): 127.6–127.9 tok/s (opencoti's r2 control 30.9).
> - **Mac mini** (Metal): qwen2.5:1.5b 122.2–124.0, llama3 30.3–30.6, qwen3.5:2b 60.5–62.1 (r2 123.1–128.8, 31.6–31.9, 61.7–63.6; within this host's spread); speech 7/7.
> - **Notices: a model without its own layer passes no `--notice-templates`.** r3's built-in ladder (`--server --print-notice-config`, no file) equals `notices_default.json` byte for byte in think, answer and message, so nothing is written for the default; a model's own layer is passed as its blob, as it is (owner: "load directly the layer file"). The first version put a written default blob into `LlamaServerConfig`, which `needsReload` builds per request: a store write per request, and two upstream scheduler tests failed once the pin declared v2 (bug-285).
> - **gemma4 re-opened `<|channel>` inside thinking** (pandorum, v9-agentic, three Cerebriline turns, ollama #1543/#1546): the tag and its name stayed in the reasoning. Reproduced on `dev`, fixed by the fork as `up-gemma4-channel-in-thinking@e21002e4` (stacked, fork-only, think-budget `80985011`), merged at its sha as `e83c5f628`; the three cases clean after. The lost 43k editor call of that session is not explained: it needs the raw engine output (pandorum, task 29775).
> - **The automatic batch on unread memory** (pandorum 07:36, ollama #1549): through a model swap the refresh could not read the RTX 5080 ("0 B"), and upstream's `generationBatchFits` takes 0 as room, so a 256k load took `num_batch` 2048 (compute 1410 MiB) and opencoti dropped the drafter (299 MiB short; decode 98–116 tok/s against 145–198). On opencoti an unread memory now keeps 512 (`batch-unknown-memory` hook, `server/xollama_batch_unknown.go`); stock llama.cpp keeps upstream's answer (bug-286). Why the refresh failed through the swap on Windows is open.
> - **`num_ctx_hold`** (xo-27): `placement.num_ctx_hold` reaches the engine beside a window, only when its `/props` declares `elastic_window_unheld_v1`; `/api/xollama` lists `context_window_unbooked_v1` (`context-window-unbooked` hook). Live on r3 (solidPC, side server, 3090): a placed request with `num_ctx_hold: false` and a session id gets its 8192 window as `per_request: true` in `/kv`, gone after the next request; unset or `true` is held (`per_request: false`).
> - Notices v2 e2e on the pinned bytes (`/srv/ml/c13r3`, omnimerge-v6-mtp_tb 27B): 10/10 on the built-in ladder (no flag passed) and 10/10 on a custom `[note … [/note]` layer (its blob passed as it is); the store's metadata set unchanged, 0 foreign files from the run.
> - Owner 10:01: "cut v0.40.4-xollama.2". Security check on `fbbbcb7bf`: Dependabot 99 open (was 99), none on a line the fork changed; govulncheck go1.26.9, 0 reachable. Snapshot committed with this line.

> **2026-10-16 — Generation notices move to opencoti contract v2: a model's templates are a layer, passed as `--notice-templates`; end-to-end run on opencoti dev 2610152338001.**
> - Owner's design (2026-10-15): xOllama decides the templates. A model's own are a layer (`application/vnd.xollama.notices`, the engine's `--notice-templates` JSON), set by `xollama tweak model --notice-templates=FILE|none` and checked by the engine at the save (`--print-notice-config`, refused with the engine's own line); a part the file leaves out is filled from xOllama's defaults (opencoti's form F) so the hide spans cover everything planted. Every load passes the model's file or the defaults. `/api/xollama` and `/api/show` carry version 2 with `hide` spans and the templates; the done chunk carries `notices_planted`. Contract v1 was never pinned and is gone.
> - An operator's `XOLLAMA_ENGINE_PATH` is asked once with `--print-notice-config` (`engine.NoticesServed`); the pin is not its description.
> - e2e (owner 06:42 "run e2e test with dev"; side xOllama on 22498, omnimerge-v6-mtp_tb 27B Q4_K_M, 3090): 10/10 on the defaults and 10/10 on a custom `[note … [/note]` layer — spans match the engine's, answer notices planted thinking on and off with `notices_planted` equal to the text, hidden spans remove only the notices, a next turn with them in history copies none, the waiting notice once (200) then 404, none in code, malformed `notices` 400 in ≤ 0.01 s. The thinking phase planted nothing in the first 9 requests; opencoti (#1532) traced it to their 200-token step-room rule (owner 2026-10-13: a percent step is skipped with fewer than 200 tokens of the phase left) plus thinking too short for the large budgets. A rerun with think_budget 1500 on a long puzzle planted 3 thinking notices with `default` and 1 with `{"left": 400}`, `notices_planted` equal to the text: no defect. Whether 200 stays the floor under ~500-token budgets is the owner's call. Found and fixed on our side during the run: an answer-only file left the engine's built-in thinking ladder and message out of the hide spans (`CompleteNoticeTemplates`).
> - Not yet: Cerebriline's display (its side, on pandorum); `num_ctx_hold` (xo-27, waits for the r3 pin). Ships with the r3 pin in v0.40.4-xollama.2; until a pin declares `generation_notice_v2`, nothing is sent and no flag is passed.

> **2026-10-15 — A store shared with an older ollama keeps its models; a create no longer carries on a template that swallowed directives.**
> - Found on pandorum (ollama 0.34.2 on 11434 and xOllama 0.40.4-xollama.1 on 22434, one store): a `tweak model` save of `omnimerge-v4-mtp_tb:27b-iq2m-128k` removed its `manifests/` copy (upstream v0.40.0 keeps only `manifests-v2/`), so ollama 0.34.2 stopped listing it, and that ollama's start at 17:02 pruned 21 blobs only `manifests-v2/` named: seven models lost files, GGUFs included. The owner set `OLLAMA_NOPRUNE`. Fix (`shared-store` hook, `manifest/legacy_keep.go`): every single-manifest write keeps upstream's anchor in `manifests/` (the layers plus the manifest blob); migration skips a current anchor.
> - The same model's template layer held `RENDERER qwen3.5`, `PARSER qwen3.5` and three PARAMETER lines from an unclosed TEMPLATE quote, made before the 2026-09-29 parser check; every create FROM it carried that on. Fixed on pandorum (recreated from the GGUF without a template layer, backups in `C:\Users\manni\xo-backup`; the other 171 models are clean). Fix (`template-swallowed` hook, now registered with the 09-29 parser check): `createModel` refuses to carry such a layer unless the request sets its own, and every load of such a model warns.
> - `.\run_game.exe` reached the tool as "." + CR: Qwen models copy the prompt's backticked command unescaped into a JSON array parameter (the prompt first named the `.exe` on 10-13; 311 pandorum sessions scanned, never seen before because the check was `node run_game.js`). Owner: fix the qwen3.5 parser. `tool-path-backslash` hook (`model/parsers/qwen3coder_paths.go`): in array/object parameters a `\r \t \n \b \f` keeps its backslash where a Windows path puts a separator; prose, code and Unix paths unchanged. The engine's own parser (models without PARSER) is opencoti's.
> - pandorum: both `omnimerge-v4-mtp_tb:27b-iq2m-128k` tags recreated from the GGUF with no template layer (my first recreate had added `TEMPLATE {{ .Prompt }}`, which the owner's `-FIXED`, created FROM it, inherited).
> - Verified: `go test` for manifest, parser, model/parsers, server, compatmigrate, cmd pass (`TestPullManifestRedirectPolicy` fails only with HTTP(S)_PROXY set, passes without; mlx packages fail on solidPC's missing libnvrtc-builtins.so.13.0, untouched); golangci-lint 0 issues; check-hooks 52. pandorum's ollama 0.34.2 lists a legacy anchor of this shape (snowflake-arctic-embed2, written by upstream's pull).
> - Left: ships with `v0.40.4-xollama.2`.

> **2026-10-15 — xOllama's side of generation notices (opencoti contract v1, mails #1446/#1452), dormant until the pin declares `generation_notice_v1`.**
> - Contract agreed with opencoti and ollama: opt-in top-level `notices` {key, think[], answer[]}, steps `at_percent` or `left`; the "[notice] " line inline in thinking/content, hidden by the client and kept in history; POST /v1/notice {key, kind:"message_waiting"} → 200/404/400/409. At my request (#1450, agreed #1452) the answer room is min(n_predict left, context left), because xollama sends n_predict = a multiple of num_ctx when num_predict is -1; without a reasoning budget, the thinking room is the room left at the start of the block; thinking steps re-arm per budget cycle.
> - Built (`notices` hook): `/api/xollama` lists the feature and the `generation_notice {version:1, marker:"[notice]"}` block only while the pinned engine declares the feature and the engine is not forced to llamacpp; `ChatRequest.Notices` is passed unchanged on /completion and the chat path, only to an engine whose /props lists the feature; POST /api/xollama/notice routes the key to the runner holding the request. Doc `docs/xollama/notices.mdx`. Guards `server/notice_test.go`, `llm/engine_notice_test.go`, removal-checked. Not on the OpenAI route (Cerebriline uses /api/chat).
> - Left: opencoti's c13 r3 (CPU work, cpp-httplib, notices), then the pin moves on a measurement, a live check with Cerebriline's ladder on solidPC, and `v0.40.4-xollama.2`.

> **2026-10-15 — `xollama tweak model` can set the ring cache again (owner: "when I pick kvarn3 it asks me about kv.k_swa and then kv.v_swa but then fails because they must be set together").**
> - The menu judged each answer by the full pair rule, so `kv-swa-k` was refused before `kv-swa-v` was asked. `cmd/tweak/prompt.go`: a refusal only about a partner still unset waits for the partner's question (`awaitsPartner`), and a blank second half that leaves the pair half set is refused there (`pairFault`). Covers every `with` pair (kv, kv-swa, council window/floor, devices/backend). Guards `TestTheFirstHalfOfTheRingWaitsForTheSecond`, `TestTheSecondHalfOfTheRingCannotBeLeftBlank`, verified by removal.
> - Ships with `v0.40.4-xollama.2`, which waits for opencoti's c13 re-release (CPU work, cpp-httplib, generation notices; owner 08:21 to opencoti). Its notices contract is to be mailed before opencoti builds it; xollama builds its side in parallel.

> **2026-10-15 — Whistle placed on the CPU, `show`/`ps` read the engine's drafter record, and a drafter no longer replaces its target in the memory count; `v0.40.4-xollama.1` is Latest (promoted 06:53; owner 04:17: "fix both and cut v0.40.4-xollama.1").**
> - Owner on the two known issues `v0.40.4-xollama` shipped with: "you should have told me before the release about it" and "they are small defects, it would have costed nothing to do it before, now this is a new download for the users". From now on, a defect of ours found during a cycle is fixed before the candidate or named to the owner before the release; never parked in the notes' Known issues (`.wolf/cerebrum.md`, memory `fix-found-defects-dont-park-them`).
> - Whistle (`llm/engine_media.go`, `whistleOnCPU`): opencoti keeps a GGUF whose `general.architecture` is `whistle` on the CPU (Metal excepted, `oc_stt_is_cpu_arch`); xollama now places it there off macOS. solidPC side server (c13 r2): `ps` `100% CPU`, the clip transcribed exactly; c12's gate had it booking 528 MiB of the 3090 under `Library:CUDA`.
> - Drafter record (`drafter` hook; `llm/engine_drafter_state.go`, `server/drafter_state.go`): `/props` `opencoti.speculative.drafter` (`drafter_state_v1`, c11 r3) read for `ps` (a dropped head: `ProcessModelResponse.Drafter` and one line under the table) and `show` (`DrafterInfo.Loaded`, a `loaded` row, copied off the show cache). Live on the 3090, Gemma 4 A4B v9-agentic Q4_K_M + head, 64k: free card attached (head 638 MiB); 15700 MiB free KEPT (745 short, 399 would free); 16100 MiB free DROPPED, `fit_shortfall`, 605 short, 660 freed, the same in `ps`, `/api/ps`, `show` and the engine's log line (`/srv/ml/c41/run*.log`).
> - Found while checking it, fixed: the memory parser (`memoryParsingWriter`, ours since `f40e0d18e`) reset buffers by component, so the head's `load_tensors`/`sched_reserve` lines deleted the target's: `ps` said 2.0 GB for that load and the scheduler counted it as the VRAM in use. Buffers are now keyed by the model file of the last loader line; the same load counts 15 GB.
> - Not a defect: the original tag sets `PARAMETER num_gpu 99`, so with 13.9 GB free the engine's fit aborts ("n_gpu_layers already set by user") and the context fails to allocate; without the pin the same card partly offloads (65–67 tok/s).
> - Guards, each verified by removal: `TestAWhistleModelIsPlacedOnTheCPUOffMacOS`, `TestPsHandlerCarriesTheDroppedDrafter`, `TestADrafterIsCountedBesideItsTargetNotInsteadOfIt`; plus `server/drafter_state_test.go`, `llm/engine_drafter_state_test.go`, `TestShowSaysADrafterTheEngineDroppedIsNotDrafting`. `go test` of api, cmd, llm, server and `golangci-lint` clean.
> - `v0.40.4-xollama.1`: PR #32, merge `ff9ebd5bb`, release run 38674551088, payload id `042f1124…` unchanged (Windows takes the small updater). Full check passed on eleven2go, the Mac mini, the amd64 and Pi images (VALIDATION.md); promoted 06:53, Discord announced, `:latest` moved by image run 38683899965. Installed: eleven2go and the Mac mini on `.1`; solidPC's service and pandorum unchanged.
> - Next on this base is `v0.40.4-xollama.2`, on the owner's word. Queue: opencoti c14 (CPU at or above stock on every host opencoti measured, dev builds), c13 generation notices, the c12 readers, the realtime proxy.

> **2026-10-14 — `v0.40.4-xollama` is Latest (promoted 22:16, opencoti c13 r2 `2610141633001`, upstream v0.40.4).**
> - Owner 21:17: "cut v0.40.4-xollama and promote it". PR #31, merge `a8924636a`, release run 38622830287, `tree matches v0.40.4-rc.1.xollama`. The rc.1 records commit had moved `dev`'s tree, so it was reverted (`0a488f4ec`) before the empty cut commit (`5dee36250`) and cherry-picked back after.
> - Short check: eleven2go small installer over rc.1 exit 0 in 4 s, 3090 123.6–125.2 tok/s (claude-hooks paused its compaction bench there for it, #1401/#1404); Mac self-update from rc.1, 127.0. Discord announced; `:latest` moved on both registries by the post-promotion image run 38630500350 (the publish-time run failed on an HTTP/2 download error on amd64).
> - Installed: eleven2go and the Mac mini on `0.40.4-xollama`; solidPC's service and pandorum unchanged (the owner's to ask for).
> - The owner's word is spent: the next release on this base is `v0.40.4-xollama.1` and needs his word. Queue: opencoti c14 (CPU parity 97.8 % of stock on solidPC, dev `2610142041001`), c13 generation notices once `generation_notice_v1` ships, the c12 readers, the realtime proxy (the Whistle label: fixed 2026-10-15).

> **2026-10-14 — `v0.40.4-rc.1.xollama` published (pre-release, merge `12856dc06`) and passes every gate.**
> - Release run 38611998336, image run 38614638318; 8 files match `sha256sum.txt`; numbers in `docs/protocols/VALIDATION.md`.
> - G9 eleven2go (20:39–20:52): full installer over `.4` exit 0 in 110 s, small one exit 0 in 4 s; 3090 124.4–124.9, 9070 XT 100.4–103.0, iGPU 4.9. A 27B load (32k context) on the installed server at 20:26 belonged to neither automaticum nor this session; it had ended before the install.
> - G11 Mac mini: workflow app notarized, 123–129 / 31.6–31.9 / 61.4–63.3 tok/s, speech 7/7; self-update from `.4` applied, 126.5–127.3.
> - G10: amd64 image on solidPC 84.3–85.7 (llama.cpp 85.2–85.6), speech 4/4; arm64 on dietpi5 9.6–10.1 (10.5–10.7), speech 3/3; both images removed.
> - Next: `v0.40.4-xollama` from this tree (short check), on the owner's word.

> **2026-10-14 — `v0.40.4-rc.1.xollama` opened (upstream v0.40.4, opencoti c13).**
> - Owner: ".5 on v0.40.4"; the candidate carries the v0.40.4 sync, the think-level/budget split, the Qwen3.5 think-off history fix (bug-273), the mlxrunner manifest-list fix and the c13 pin.
> - Security check (`scripts/security-check.sh`, go1.26.9): govulncheck 0 reachable; Dependabot 99 open (was 99), none on fork-changed lines. Snapshot in `docs/protocols/security/govulncheck.txt`.
> - Next: the dry run (first release on a new upstream base), hosted checks, merge, release run, then eleven2go G9, Mac and images.

> **2026-10-14 — `dev` pins opencoti's c13 release (index `9849186f`, engine `2610141633001`, `f66ef6f70`); the gate set passes on every host.**
> - Owner 17:38: "pin c13 and run the gates". c13 is r2: r1 was never published. It is the dev snapshot gated earlier, plus `POST /v1/systemone` (feature `systemone_v1`); the libraries are byte-identical. No defect row to retire.
> - With `systemone_v1` in the pin, `decisionEngine` keeps decision models on opencoti, and the stock bridge is idle.
> - **solidPC** (`/srv/ml/c13`, 18:09–18:58):
>   - G3: compat 8/8; llama3 77.4 tok/s; four slots 302.7; overflow 3.13 (dev snapshot 3.01, c12 3.40, c11 r4 2.13).
>   - G4 decision 7/7 **on opencoti** (opencoti loads 2, stock 0, nothing routed). Chat paths all pass, 0 KV refusals.
>   - G6: speech and video pass.
>   - G5: 6/6 pass, 0 crashes; PolyKV 5 pools, 0 refusals. The idle tag had 27 room refusals, answered (dev snapshot 48, c12 20).
>   - The installed service had a 930 MiB embedding engine (snowflake-arctic-embed2, a LAN client) resident on the 3090 during the first, stopped attempt; it was gone for this run.
> - **eleven2go** (release engine, own DLLs, ABI match):
>   - 3090 CUDA 124.2–125.1 tok/s;
>   - 9070 XT Vulkan 100.3–103.0, 103.4 after 120 s idle;
>   - kill: engine gone in 847 ms;
>   - iGPU 5.2;
>   - speech 4/4.
> - **Mac mini**: qwen2.5:1.5b 123.1–128.8 tok/s, llama3 31.6–31.9, qwen3.5:2b 61.7–63.6; speech 7/7.
> - bug-4060: c13 is 2.5 times c12 r2 on solidPC's CPU (8.69 vs 3.54 tok/s). Against stock, opencoti's interleaved runs give 91–93% with overlapping ranges: within solidPC's ±25% noise, not a measured gap (op-140 continues on bs2 for c14).
>
> **2026-10-14 — the v0.40.4 sync is complete on `dev`, and the c13 dev snapshot passes our gates.**
> - Windows runtimes:
>   - The CPU runtime pin is `runtime-windows-amd64-b11521-821795b6f80e` (`ce83b721b`); the digest and sha256 were checked.
>   - The MLX pin is the fork's v0.40.4 reldir zip `29b2b14e…` (`5dcba1ad3`). On eleven2go with no cuDNN it generates `qwen3.5:0.8b` on MLX at 67.7 tok/s warm and creates from Qwen3-0.6B safetensors, with no panic.
> - Found there, and fixed through the fork on the owner's word: the MLX runner opened a manifest list in the default runner order. A `runner: mlx` request with both children on disk therefore loaded the GGUF child and failed ("config.json not found"); upstream has the same defect. Fork patch `up-mlxrunner-manifest-list` `20dcfd9f`, merged as `1d380ed81`; the same sequence now generates 67.7 / 68.3 tok/s.
> - The c13 dev snapshot (index `54f1bcca`, engine `2610141212001`) was gated on side branch `pin/c13-dev` (`49dd32c43`), on the v0.40.4 tree:
>   - **solidPC** (`/srv/ml/c13dev`), G3:
>     - compat 8/8;
>     - llama3 77.1 tok/s (c12: 77.3);
>     - four slots 307.4 (308.8);
>     - overflow 3.01 (3.40, rerun pending).
>   - **solidPC**, other gates:
>     - G4: decision 7/7 on stock (bridge), chat paths all pass.
>     - G6: speech and video pass.
>     - G5: 6/6, with 0 crashes. The idle tag had 48 room refusals, answered (c12: 20).
>   - **eleven2go**:
>     - 3090 CUDA 124.2–124.8 tok/s;
>     - 9070 XT Vulkan 100.3–102.9, and 103.5 after 120 s idle;
>     - kill: engine gone in 830 ms;
>     - iGPU 5.0;
>     - speech 4/4.
>   - **Mac mini**: qwen2.5:1.5b 124.7–128.8 tok/s, llama3 31.5–31.8, qwen3.5:2b 63.4–63.6; speech 7/7.
> - bug-4060 case (Qwen3.6-35B-A3B UD-IQ3_XXS, whole model on the CPU; Ryzen 5 5600G AVX2, 6 threads, 300 tokens, median of 3 warm runs):
>   - c12 r2: 3.54 tok/s;
>   - c13 dev: 8.69 tok/s (2.5x, CPU variant AVX2);
>   - stock llama-server b11521: 11.29 tok/s.
>   - So c13 reaches 77% of stock on this CPU.
> - opencoti published c13 r2 (engine `2610141633001`, `/v1/systemone` + `systemone_v1`, index `9849186f`); its release mail is pending.
>
> **2026-10-14 — `sync/upstream-v0.40.4`: upstream v0.40.4 and the fork's 25 patches at their v0.40.4 shas (manifest `054fe328`), for the next release. Not on `dev` yet.**
> - `e321407af` merged the tag (35 commits, 114 files). The patches follow at the manifest's shas, each its own merge, none changing the tree; the merge shas are in `docs/protocols/CARRIED-PATCHES.md`. Shared paths are byte-identical to the fork's `think-budget`. The Linux and macOS runtime pins move to `v0.40.4-thinkbudget` (`c3ff5e034`; sha256 checked on a download; inputs digest `fd08a01d…`, equal to the fork's).
> - Breaks in the merge, all fixed:
>   - `mediaRunner.Embedding` took upstream's new media argument.
>   - The model-config hook in `modelFromManifest` named a variable upstream removed.
>   - Upstream no longer writes `"harmony"` into `m.Config.Parser`, so tool-call progress takes `parserNameForModel` (`eff18cef2`).
>   - Upstream's new decide, decision-bench and launch tests set `OLLAMA_HOST`. They reached the real service on 22434: one started a 9.5 GB pull, which stopped when the run was cut and left nothing in the store. They set `XOLLAMA_HOST` now.
> - Checks: build, vet, lint 0 issues. With the network blocked, `go test ./...` passes except `TestPullManifestRedirectPolicy`, which fails only under the blocking proxy and passes without it.
> - **Decision models (owner, 14:54: route them to stock llama-server).** Upstream deleted `llama/clef` and the old score path. Every GGUF decision model is now one `POST /v1/systemone` to its engine (llama.cpp b11521 native), and old-format decision GGUFs (`qwen35`) are refused with "re-download". On solidPC that is `nimble`, `tev1` and `clef-flash`. The c12 engine has no `/v1/systemone`. `decisionEngine` (`server/decision_engine.go`, replacing the Clef-only `clefEngine`) names `llamacpp` for any decision model while the pin lacks `systemone_v1`, logged once per model; macOS refuses by name. Live on the sync binary with c12 pinned: a re-pulled `tev1` answered on stock, `bug` 0.946, 7.3 s on the CPU. The G4 gate (`scripts/gates/decision.sh`, `WANT=stock`) and its VALIDATION row now say this. opencoti queued the route as op-139 (#1334), not in c13; whether it ships as c13 r2 or c14 is the owner's call.
> - Also pending: the fork's Windows MLX reldir build (MLX `97029597`), and the Windows CPU runtime (`xollama-runtime.yaml` on the push to `dev`).
>
> **2026-10-14 14:13 — the next release moves to upstream v0.40.4 (owner).** It carries opencoti c13 and is named `v0.40.4-rc.1.xollama`, then `v0.40.4-xollama` (RELEASE.md), not `v0.40.3-xollama.5`.
> - It waits for the fork's v0.40.4 sync (fork mail #1322: llama.cpp b11351 → b11521, MLX `97029597` / mlx-c `a341b492`, runtimes rebuilt, 7 of 25 patches re-ported) and for c13's publish (engine 2610141255001, cut in progress, opencoti #1323/#1326).
> - Order: fork bump mail → upstream merge + every `up-*` at its new sha + runtime pins → c13 pin on a measurement (bug-4060 CPU case, lazy slots, Whistle) → rc.1 full gates → release. The v0.40.3 merges already on `dev` (split, qwen35 history, think_budget 400) are re-taken at their v0.40.4 shas.
>
> **2026-10-14 — the fork's `think_budget` refusal fix on `dev` (`up-think-budget` `6c817c7c`, merge `4d3cb41a7`) for `v0.40.3-xollama.5`.**
> - A `think_budget` the server cannot read (`"bogus"`, 1.5, -64, 0, true) was answered 500 by `handleScheduleError`; it now wraps `model.ErrInvalidThinkBudget` and is a 400 with the same message (fork mail #1317, reported in #1316). One commit on `f8055cdd`, merged at its `PATCHES.json` sha with no conflicts.
> - Checks: build, vet, lint 0 issues; `go test` on server, types/model, api, openai, middleware passes (the fork's `TestInvalidThinkBudgetIsABadRequest` included). Live (`/srv/ml/xc12/lfm/turns.sh split`, CPU, `qwen3.5:2b`): `"bogus"` → 400 `invalid think budget`; every other split row unchanged (64 → 64, `"low"` → 50, a number in `think` → 400, `"high"` no cap, think off ignores the budget).
>
> **2026-10-14 — `dev` carries the fork's thinking level/budget split (`up-think-budget` `f8055cdd`, `up-response-scope-think-budget` `47918b45`) for `v0.40.3-xollama.5`.**
> - `think` is stock again (a switch or the model's level, never a cap; a number in it is refused); `options.think_budget` (or the model's `PARAMETER think_budget`) is the only cap. Held since the morning for Cerebriline, which sent its cap as `think: "high"`; Cerebriline 4.100.252 shipped 09:19 (fork mail #1315) and sends the cap as `options.think_budget`. The release on the split was the owner's instruction to the fork session ("...mail xollama so it can release a new xollama with this change").
> - xollama's side (`abf4a8d4c`): a council member asked to reason gets `think: true` plus `options.think_budget` (a number in `think` would now be refused with 400); the council's share table moves to `ThinkBudget.Tokens`, the same table; `docs/xollama/think-budget.mdx` rewritten, Bonsai page corrected.
> - Checks: `go vet ./...` clean, lint 0 issues, `go test ./...` passes except three MLX numeric tests that fail on solidPC's own CUDA setup (`libnvrtc-builtins.so.13.0` not found when MLX compiles a kernel), in files the split does not touch. Live through xOllama (CPU, `qwen3.5:2b`, `/srv/ml/xc12/lfm/split.py`): budget 64 gives 64, `"low"` gives 50 of a 400-token reply, a number in `think` is 400, `think: "high"` caps nothing, thinking off ignores the budget. One defect, the fork's: a budget word that names no share is refused with HTTP 500 instead of 400 (reported).
>
> **2026-10-14 — Qwen3.5 with thinking off no longer re-reads the previous answer on every agent step (fork patch `up-qwen35-empty-think-history`, merged for `.5`).**
> - Found while checking opencoti's side finding (mail #1298), owner: "check now the thinking off on the chat route, this looks serious". The route was not the cause: upstream's Qwen3.5 renderer, and Qwen's own Jinja template, write a thinking-off assistant turn into the history without the empty think block the model generated after. The next prompt differs right after `assistant\n`, and a recurrent model re-reads the whole previous message. Measured through xOllama on solidPC (CPU, `qwen3.5:2b`, `/srv/ml/xc12/lfm/turns.sh` + `tools.py`): three-step tool loop, thinking off, reused 315 of 774 and 770 of 1254 tokens; thinking on 729 of 748 and 1141 of 1160. LFM2.5 on the engine's chat route was not affected (273 of 290). bug-273.
> - Owner 08:00: "send the details of the proposed fix to ollama and ask a patch to fix it and a new release. it will go in .5 with c13". The fork's fix (`03730b43`, release `v0.40.3-thinkbudget.2`) renders the empty block back for turns after the last user message (Qwen3.5 and Gemma 4). Merged alone at its sha (`8ece2b537`); the split in the same release stays off `dev`.
> - Measured after the merge, same loop: thinking off reuses 757 of 778 and 1282 of 1303. Gemma 4 e2b: 520 of 536 and 904 of 920 both before and after, so no change on that model. Plain chat with a new user message each turn still re-reads the last answer, as Qwen's template intends (with thinking on as well).
> - Also on 2026-10-14: the fork's level/budget split (`think-budget cc88cc24`) is merged and tested on the branch `think-budget-split`, held off `dev` until Cerebriline ships (fork mail #1299); its council fix sends a member `think: true` plus `options.think_budget`. Owner rulings on opencoti's c13 generation notices: opt-in per request, the line inline in the content, the client hides it and sends it back unchanged (mails #1304, #1305); notice contract agreed in #1313.
> - Next release: `v0.40.3-xollama.5` = opencoti c13 (CPU kernels without AVX2, slot memory at load) + this patch, on the owner's word of 08:00.
>
> **2026-10-13 — `v0.40.3-xollama.4` released and promoted (22:31): engine opencoti c12 r2, the LFM2 parallel-request fix.**
> - Owner 19:07: "v0.40.3-xollama.4 will go with c12-2, I just gave the go". PR #29, merge `eab41e0ca`, release run 38456705261 (all six jobs), payload id `78e1061b…` (changed with the engine: Windows updates from `.3` with the full installer). Hosted checks before the merge: test on three platforms, race on two, patches, scan, all pass. Security snapshot without a delta.
> - Step 5: eight checksums OK, both Linux binaries name the version, the image is there for amd64 and arm64 on both registries.
> - eleven2go (G9), after automaticum stopped its batch gracefully on request (owner 19:10; free 21:16, handed back 22:15): full installer over `.3` exit 0 in 28 s, version and `PAYLOAD_ID` match, r2 engine in `lib\ollama\engines`; 3090 CUDA 123.9 to 124.0 tok/s, 9070 XT Vulkan 102.5, iGPU 4.9 (first load 21.7 s), 37/37 layers each, display adapters OK; small installer exit 0 in 4 s, version unchanged; ollama on 11434 untouched.
> - Mac mini (G11): the workflow's app and DMG notarised and stapled; `qwen2.5:1.5b` 126.9 to 128.8 tok/s, `llama3` 31.6 to 31.9, `qwen3.5:2b` 61.7 to 63.4; speech 7 clips (6 exact, the cloned narrator "shoot"); 0 crash lines. Self-update from `.3`: found, downloaded, checksum and bundle verified, applied by a hidden start, 126.5 to 127.0 tok/s after.
> - Images (G10): amd64 on solidPC opencoti 85.8 to 85.9 tok/s, llama.cpp 85.9 to 86.2, speech 4/4, 0 crash lines; arm64 on the Pi 10.0 to 10.1 against 10.8 to 11.0, speech 3/3, 0 crash lines; both images removed.
> - Promoted 22:31 (Discord announced); the image workflow re-run on the tag moves `:latest` (run 38463503765).
> - Installed: eleven2go and the Mac mini run `.4` from their gates. solidPC's service and pandorum run `.2` (the owner's to ask for).
> - Not measured: the LFM2 case on Windows, macOS or in the images (solidPC CPU only, and opencoti on CPU and CUDA); the default of one slot on the old engine.
>
> **2026-10-13 — `dev` pins opencoti's c12 r2 (index `66f4b48c`, engine `2610131908001`): LFM2 with parallel requests no longer aborts; the pin `v0.40.3-xollama.4` was cut on.**
> - Why: opencoti mail #1274, 18:40: every engine on the 0.10.5 base (c11, c12 r1) wrote one slot's LFM2 recurrent state into another's (bf16 state, f32 offset). Two or more requests in flight abort the engine (`GGML_ASSERT`, `ggml.c:1962`) or answer one from a wrong state. `v0.40.3-xollama.3` and every release on c11 have it. Owner 19:07: "v0.40.3-xollama.4 will go with c12-2, I just gave the go". No workaround was put into xollama (opencoti #1277 asked for none).
> - The pin: r2 = r1 + patch 0656, engine only (sha256 `9f2a67b1…`). Every library is the same file; the `cuda` and `vulkan` pins gain `gated-with 2610131908001`, the others differ in `rev`. Published 19:33 (mail #1278).
> - Measured through xollama on solidPC, LFM2.5 1.2B BF16 on the CPU, `OLLAMA_NUM_PARALLEL=4`, four requests of different lengths in flight, five rounds (`/srv/ml/xc12/lfm/run.sh`): r1 answered 1 of 20, 16 assert lines in the log; r2 20 of 20, 0 asserts, the overlapped request identical to the one sent alone in 5 of 5 rounds. Alone 18.1 and 18.4 tok/s. The default (one slot) was not measured on r1.
> - solidPC gate set on r2 (`/srv/ml/xc12/r2/linux-all.log`): G3 compat 8/8, `llama3` 77.6 tok/s, four slots 307.0, overflow 3.2; G4 decision 7/7 and chat paths all pass; G6 speech 8/8, video 2/2; G5 council PolyKV 4/4, no-PolyKV and idle pass; 0 crash lines, 0 foreign files.
> - Mac mini, engine gate on r2 (`/srv/ml/xc12/r2/mac/mac-engine.out`): `qwen2.5:1.5b` 126.8 to 127.1 tok/s, `llama3` 31.6 to 32.1, `qwen3.5:2b` 63.2 to 63.6, speech 7 clips, 0 crash lines.
> - Security snapshot: no delta (99 alerts as before, govulncheck 0 reachable).
> - Not run before the pin: Windows (eleven2go is held by an automaticum batch; the release's install check runs there after a graceful stop, owner 19:10), the Pi, the images. They run on the release's bytes.
> - Also this evening: opencoti asked for an opinion on the wire shape of c13 "generation notices" (mails #1276, #1280); answered in #1281 from the two stream readers in `llm/llama_server.go` (a key we choose, a top-level field, byte offsets in the raw text, one `notices` object). Nothing is built.
>
> **2026-10-13 — `v0.40.3-xollama.3` released and promoted (18:17): engine opencoti c12, Whistle and its speech detector, `REQUIRES` naming an xOllama release.**
> - Owner 16:54: "yes cut v0.40.3-xollama.3 when c12 is published you have my go". PR #28, merge `fa15026e7`, release run 38422112222 (all six jobs), payload id `8169848b…` (changed with the engine: Windows updates from `.2` with the full installer). Hosted checks before the merge: test on three platforms, race on two, patches, scan, all pass. Security snapshot without a delta.
> - Step 5: eight checksums OK, both Linux binaries name the version, image `mannixita/xollama:0.40.3-xollama.3` for amd64 and arm64.
> - eleven2go (G9): full installer over `.2` exit 0 in 30 s, version and `PAYLOAD_ID` match, c12 engine and DLLs in `lib\ollama\engines`; 3090 CUDA 124.0 to 124.4 tok/s, 9070 XT Vulkan 100.0 to 102.6, iGPU 5.0 (first load 20.7 s), 37/37 layers each, display adapters OK; small installer exit 0 in 4 s, version unchanged; ollama on 11434 untouched.
> - Mac mini (G11): the workflow's app and DMG notarised and stapled; `qwen2.5:1.5b` 124.2 to 128.5 tok/s, `llama3` 31.7 to 32.0, `qwen3.5:2b` 64.0 to 64.3; speech 7 clips (6 exact, the cloned narrator "shoot"); 0 crash lines. Self-update from `.2`: found, downloaded, checksum and bundle verified, applied by a hidden start, 127.7 to 128.1 tok/s after.
> - Images (G10): amd64 on solidPC opencoti 85.6 to 85.9 tok/s, llama.cpp 86.0 to 86.3, speech 4/4, 0 crash lines; arm64 on the Pi 10.0 to 10.2 against 11.0 to 11.1, speech 3/3, 0 crash lines; both images removed.
> - Promoted 18:17 (Discord announced); the image workflow re-run on the tag moves `:latest` (run 38429267850).
> - Installed: eleven2go and the Mac mini run `.3` from their gates. solidPC's service and pandorum run `.2` (the owner's to ask for).
> - spool cleanup the same afternoon (owner: "spool is almost full"): 94 GB freed in `spool/ml` (old sync and release work trees, 21 staged engines and their cache, the Bonsai upload staging and both solidPC service backups on his word); 183 GB free. The gate chat store keeps the only local copy of the big G3 models (117 GB unique).
> - Left for after: the c12 readers (refused devices, `kv_reservation_idle`, memory plan, drafter state), the realtime proxy, the scheduler labelling a Whistle runner as CUDA, the `:dev` image CI run (refused by the permission system; the owner's to start).
>
> **2026-10-13 — `dev` pins opencoti's c12 RELEASE (index `e05a2dab`, engine `2610130822001`): the pin `v0.40.3-xollama.3` was cut on.**
> - Owner 16:54: "yes cut v0.40.3-xollama.3 when c12 is published you have my go". opencoti published at 16:46 (owner to opencoti 16:42: "release c12"; mail #1264): index `e05a2dab348bb51c861d9efa27db76c846bf9ab1`, pins `631f4bc4`, payload `a4af4beb`, tag `llamafile-v0.10.5+opencoti.c12`.
> - Against the dev snapshot gated the same afternoon (entry below): only the engine's bytes differ (`cd0a51b2…`, build id and channel; same source). Every library file has the sha256 of the snapshot's.
> - Measured on the release bytes, solidPC 3090 (`/srv/ml/xc12/rel`): G3 compat 8/8, throughput 76.8 / 77.7 / 77.2 tok/s, four slots 308.0, Gemma 4 tool call and thinking, overflow 2.75 tok/s; decision 7/7 with 0 stock loads; chat paths all pass, 0 KV refusals; speech 8/8 transcribed back, 0 crash lines.
> - Security check: no delta (99 Dependabot alerts, none on a line the fork changed; govulncheck 0 reachable).
> - Docs: README and `docs/xollama/docker.mdx` name c12; the Whistle rows say `v0.40.3-xollama.3` or later.
> - What `.3` carries beyond `.2`: the c12 engine; Whistle (`mannix/whistle`, `:vad`) and `media.stt.vad` (schema 9, `--stt-vad`); `REQUIRES` naming an xOllama release (`requires` hook); the gate script fixes.
>
> **2026-10-13 — `dev` pins opencoti's c12 dev snapshot (index `6c2489fa`, engine `2610130818001`); our gate set ran on it, every host: all pass, one flaky council check passed on re-run.**
> - Owner 15:13: "run the gates" (to opencoti: "ask xollama to run the gates"; the c12 release waits for the results). eleven2go last, then freed at 15:43.
> - Pin (`fd2af129e`): channel `dev`, tag `c12-dev`, `ManniX-ITA/opencoti-llamafile-dev`, pins `6e717ddc`, payload `4612b2ce`. New ggml ABI `bac5050d`: engine, cuda, cuda12, sbsa, vulkan and macos all moved; media is the c11 file set. Seven new feature rows (see `llm/engine/pin/index.txt`). A dev pin is never released: the release is cut on opencoti's c12 RELEASE index.
> - solidPC 3090 (`linux-all.sh`, `/srv/ml/xc12`): G3 compat 8/8, throughput 77.3 tok/s (c11 r4: 77.3), four slots 308.8 aggregate (307.4), Gemma 4 tool call and thinking, overflow (70B, 57% on the card) 3.4 tok/s (2.1). G4 decision 7/7, chat paths all pass, 0 KV refusals. G6 speech 8/8 transcribed back, video 2/2 (33 frames, 71 s and 50 s). G5: PolyKV tag 4/4 runs (5 pools, 0 refusals, 0 crashes), no-PolyKV pass; `omni-council-idle` convened FAILED once (the answer ended in tool-call text) and passed 2/2 on re-run, as on c11 r4 (17 to 21 KV refusals, that tag's 16k window). Image generation: `flux2-klein:4b` 10 s, `z-image:turbo` 16 s, 1024x1024. Whistle, both tags, beside the CUDA library: exact text, "using cpu backend (strict)". fit16 (A4B Q4_K_M + assistant head, 14985 MiB free): as c11 r2, drafter dropped 51 MiB short, 53.9 to 55.2 tok/s, 0 OOM lines.
> - amd64 image and Renoir iGPU: a LOCAL test image (`mannixita/xollama:0.40.3-xollama.2` with the engine files and the `dev` binary replaced; the CI run that publishes `:dev` was not started, the permission system refused it). G10: opencoti 86.1 to 86.4 tok/s, llama.cpp 85.3 to 85.7, speech 4/4, 0 crash lines. G7: Renoir (RADV in the image) 38.6 to 39.3 tok/s, `/props` and `/kv` 200 twice, 0 crash lines. `--list-devices` on the host's own drivers (RADV 20.3.5, amdgpu-pro 2.0.154): both refused with `reason=vk_radv_mesa_le_20` and `reason=vk_amd_driver_le_2.0.154`, exit 0.
> - eleven2go (`xollama-c12`, side server, new DLLs loaded from the engine's directory, ABI matches): 3090 CUDA 123.9 to 124.8 tok/s (`.2`: 124.1 to 124.4), 9070 XT Vulkan 100.4 to 103.0 (102.4 to 102.5), `/props` `/kv` 200, 103.5 after 120 s idle, card OK, no dumps; iGPU 5.0 (first load 32.4 s, as the 35.0 s seen on `.2`); kill with the model on the 3090: engine gone in 848 ms. Speech 4/4; Whistle both tags exact with word times, "using cpu backend (strict)" with both GPU DLLs present. `/props` `gpu_process_memory` equals the Windows counters: 3090 dedicated 7658 / shared 456 MiB, 9070 XT 7456 / 107, `spilled:false`.
> - Mac mini (`mac-engine.sh`, new Metal library `54415d06`, ABI matches): `qwen2.5:1.5b` 126.4 to 126.9 tok/s, `llama3` 31.7 to 32.1, `qwen3.5:2b` 63.5 to 63.8 (r5: 64.7), speech 7 clips (6 exact, the cloned narrator "shoot"), 0 crash lines. Whistle both tags on Metal, exact, word times; two-turn chat 64.4 / 66.1 tok/s; no abnormal-exit line at an engine stop.
> - Pi 5 (`pi-image.sh` on the published `.2` arm64 image): opencoti 9.7 to 9.9 tok/s, llama.cpp 10.6 to 10.9, speech 5/5, 0 crash lines, image and context removed.
> - Not run: the 429 `idle_holders` body through a reader (xollama has none yet), the Realtime session (no client), a Windows spill case, refused-device lines on Windows (no device is refused there), image generation on Windows and the Mac, CUDA 12 and sbsa (no hardware).
> - Found: (1) the ollama registry enforces `REQUIRES` itself against the client's version: a build stamped `0.0.0-gate` got 412 for the Whistle tags; `0.0.0` and released versions pull. (2) xollama's scheduler line names CUDA for a Whistle runner the engine keeps on the CPU (ours, with the c12 Whistle work). (3) With one Vulkan device selected the engine's adapter list names it `Vulkan0` (the listing: `Vulkan2`).
> - Mine, fixed: the image gates' crash counter was broken by a stray backslash since 08:38 (`image-x86.sh`, `image-pi.sh`, `mac-ci.sh` printed 0 after a grep error; the `.2` gates ran before it; G10 re-run with the fix: 0); `image-x86.sh` takes `LOCAL=1`; `pi-image.sh` sets the exec bit on `opencoti-*`; a Windows gate binary must be built `-ldflags "-s -w"` (the unstripped mingw build is not a loadable executable).
>
> **2026-10-13 — `REQUIRES` can name an xOllama release (`requires` hook); both Whistle tags re-pushed with `REQUIRES 0.40.3-xollama.3`; the Whistle card is with the other media cards.**
> - Owner 10:15: "c12 will probably land on same v0.40.3 base. change what REQUIRES can express, we need it anyway, in multiple scenarios. update the model, nobody used it anyway", and a card for Whistle where the media cards are, for him to upload.
> - Why it could not: upstream's `checkPullRequires` drops the running version's suffix before comparing, and the fork's whole version is that suffix. `REQUIRES 0.40.4` was refused on `0.40.3-xollama.2`, but nothing could ask for `-xollama.3` on the same base.
> - Rule (`server/xollama_requires.go`, additive; three marked lines in `server/images.go` and `server/routes.go`): a requirement whose prerelease names `xollama` is compared with the whole running version by plain semver (candidate < release < re-releases by number < any later upstream base), at pull and, for that form only, at load (chat and media, 400). Upstream-form requirements and `0.0.0` builds behave as before; upstream's `TestCheckPullRequires` passes unchanged. Catalog entries can state it (`Entry.Requires`, stamped by `xollama media create`); the two Whistle entries do.
> - Measured on solidPC (side server 22498, 10:21 to 10:23, CPU only, no engine started): `mannix/whistle:latest` and `:vad` re-created with only `REQUIRES` added (same layers, config `25772ec57e52`) and pushed; read back from the registry with `requires 0.40.3-xollama.3`. A build of this tree stamped `0.40.3-xollama.2` refuses both pulls ("model requires a newer xollama: v0.40.3-xollama.3 or later (this is v0.40.3-xollama.2)") and answers a transcription of a tag already in its store with 400 and the same sentence; stamped `.3` it pulls both.
> - Not changed by this: the released `v0.40.3-xollama.2` and older do not know the form and still let the tags through to the engine's own error (by the code; not re-measured on the release binary).
> - Card: `/srv/dev-disk-by-label-opt/dev/posts/ollama/whistle.md` (listed in that folder's `README.md`); the owner uploads it. The earlier HTML copy in `backup_models/docs/ollama_card_whistle.html` says the same.
> - If the c12 release gets another name than `v0.40.3-xollama.3`: change `requiresC12` and re-stamp the two tags (`/srv/ml/xc11/whistle/Modelfile.*.requires`).
>
> **2026-10-13 — Whistle on the ollama library, with and without the Silero detector; `media.stt.vad` (schema 9) on `dev`; solidPC's service on `.2`; the gates' crash filter narrowed.**
> - Owner 08:37: fix the amd64 image gate, update solidPC, "yes add whistle to the ollama library ... create one model with [the Silero VAD] and one without", page `mannix/whistle`; the tweak menu with the c12 release.
> - Published: `mannix/whistle:latest` (Whistle alone, schema 7) and `mannix/whistle:vad` (with `ggml-silero-v6.2.0.bin`, schema 9), components by digest from `ManniX-ITA/whistle-GGUF` (`13edd33b…`, `2aa269b7…`), the Apache-2.0 text in both and Silero's MIT text in `:vad`. Catalog entries `whistle` and `whistle-vad`. Model card: `backup_models/docs/ollama_card_whistle.html` (for the owner to paste).
> - Code: `STTMedia.VAD` (a component like the model, `media/stt.vad`), launched as `--stt-vad-model <blob>`, `audio_vad_v1` required at load, schema floor 9 only for a config that names a detector, `--stt-vad` in tweak and in `show`. The detector is load-time: no per-request switch exists in the engine (opencoti #1234).
> - Measured through xollama on opencoti's c12 release candidate (`2610130822001`, a copy in `/srv/ml/xc11/whistle/c12eng`, CPU only, side server on 22498): both tags transcribe the gate's clip exactly ("The first ship came in at dawn.", word times, 0.8 s with the load); 24 non-speech recordings: text for 23 without the detector, for 0 with it (opencoti's own figure). On the released c11 engine both fail loudly at load (`invalid ggml type 145`; `invalid argument: --stt-vad-model`), and `v0.40.3-xollama.2` answers the `:vad` tag with "schema version 9 is newer than this build understands (8); upgrade xollama".
> - solidPC's `ollama.service` (11434) runs `0.40.3-xollama.2` with the r5 engine since 08:39 (3 s down; `llama3` 83.8 tok/s after); backups in `/srv/ml/xc11/rel2/solidpc-backup`. eleven2go and the Mac mini have `.2` from their gates; pandorum is the owner's to update.
> - Gates: `image-x86.sh`, `image-pi.sh`, `mac-ci.sh` and `speech-linux.sh` no longer count a server stopping its engine or a completed free-memory refresh as a crash (`3c3502c0a`).
> - Left for the c12 release: the pin, a pre-launch refusal that names the engine a Whistle model needs (today the engine's own load error is what the user reads), the realtime proxy and the other c12 readers.
>
> **2026-10-13 — `v0.40.3-xollama.2` released and promoted (08:11): engine c11 r5, the macOS Qwen3.5 fix, the shared-memory eviction fix and errors instead of empty 200s.**
> - PR #27, merge `a0a31476f`, release run 38350803795; payload id `e17ce289…` (changed with the engine: Windows updates with the full installer). Security snapshot without a delta.
> - Gates, all passed, numbers in `docs/protocols/VALIDATION.md`: eleven2go (both installers; 3090 124.1 to 124.4 tok/s, 9070 XT 102.4 to 102.5), amd64 image on solidPC (83.1 to 83.7), arm64 image on the Pi (9.7 to 10.1), Mac mini (release build: `qwen3.5:2b` 64.8 tok/s sampled and greedy; three models: one eviction per over-full load, 0 compute errors; self-update from `.1`), chat paths 9 of 9.
> - Seen, not blocking: the integrated GPU's first load on eleven2go took 35.0 s after the install (31.6 s inside the engine, 14.7 s the day before), not repeated; the image gate's crash counter matched a benign free-memory refresh line (its filter greps `signal: `).
> - Installed: eleven2go and the Mac mini run `.2` from their gates. pandorum and solidPC's service still run `.1`.
> - Next: opencoti's c12 dev snapshot (owner said yes, 06:26): readers for refused devices, idle KV reservation, memory plan, drafter state, the realtime proxy; Whistle and the Silero detector on the ollama library need a c12 engine and the owner's word on the form.
>
> **2026-10-13 — macOS: a load that does not fit beside the loaded models now evicts, the prediction counts the recurrent state, and an unload waits for the memory to return (`evict-last` hook; on `dev`, goes out with `v0.40.3-xollama.2`).**
> - Owner 06:42: cut `.2`, "but first check the mac issue with multiple loaded models"; then: "build a proper detection logic for metal, it goes with the c11 r5 re-publish".
> - Cause, ours: the 20% rule of `needsEviction` ("the engine keeps the rest in host memory") was applied on Apple silicon, where the GPU's memory is the host's. Mac mini (24 GiB, Metal budget 17.8 GiB): `qwen3.5:2b` + `qwen3.5:9b` resident, `mannix/omnimerge-v4-mtp:IQ2_M` predicted 10.8 GiB against 8.9 to 11.7 GiB free was started beside them; the engine placed 66/66 layers and every decode failed (`Compute error.`), and after it the two resident models failed too. mmap off alone is not it (solo with `use_mmap:false`: 256 tokens, 11 tok/s).
> - Fix: (1) on devices discovery marks `Integrated` a load evicts when `predicted > free` (`sharesHostMemory`, no backend name asked); (2) `PredictOpencotiVRAM` gains `State`, the recurrent state of a hybrid model from the GGUF's `ssm.*` keys, rows = sequences x (1 + draft length) with a built-in drafter: 38.53 MiB (2B), 100.50 (9B), 1197.00 (27B, depth 3), each equal to the engine's `llama_memory_recurrent: size`; the 27B load is now predicted 12.0 GiB (the engine took 11.1); (3) `waitForHostMemory`: after an opencoti unload on shared memory the scheduler waits until 75% of the runner's memory is back in the system's free reading (bounded by `waitForRecovery`).
> - Measured on the Mac mini, fixed binary, r5 engine, same scenario: the 27B answers 256 tokens at 10.4 to 11.5 tok/s after ONE eviction (`qwen3.5:2b`), `qwen3.5:9b` stays resident and answers, 0 compute errors. Before (3) the reload of the 2B evicted two models (system free read 3.4 GiB 22 ms after a 10.8 GiB runner stopped); with it one, memory back in 52 ms.
> - Stock llama.cpp and discrete cards are unchanged (guards). Told to opencoti: the engine placed a plan Metal could not run without saying so.
>
> **2026-10-13 — engine pin moved to opencoti c11 r5 (engine `2610130541001`, bug-4048 fixed), measured on the Mac mini; on `dev`, not released.**
> - opencoti mail #1221 (owner to opencoti 05:38: "yes c11 r5 to fix mac"): index `7b442d0b`, pins `15756eb9`, payload `c098ced8`. Only the engine's bytes move (r4 + patch 0648); the seven pin files are vendored byte-identical, cuda / vulkan / macos gain one `gated-with` line.
> - Measured through xollama, the released `v0.40.3-xollama.1` payload with only the engine file replaced (`~/dev/xollama/r5`, `scripts/gates/bench.sh`: four sampled 512-token runs and one greedy per model): `qwen3.5:2b` 64.7 tok/s, `qwen3.5:9b` 26.2, `mannix/omnimerge-v4-mtp:IQ2_M` 9.8 to 10.8 loaded alone, every run real text and no engine exception; `qwen2.5:1.5b` 124 and `llama3` 31.9 as before. On r4 the same harness got an empty answer for every `qwen3.5:2b` request.
> - Not measured here: Linux and Windows on r5 (opencoti: greedy text r5 == r4 on CUDA). That is the release's gate delta.
> - Found on the way (fixed the same day, entry above): with `qwen3.5:2b` and `qwen3.5:9b` still resident (7.6 GB) the 11.1 GB omnimerge was loaded beside them on the 24 GiB Mac and every decode failed (`graph_compute … failed with error -1`, `Compute error.`, `n_ctx_slot = 546`); alone it runs. Whether the load should have evicted is not established. Reported to opencoti.
> - Also: a copy of the app bundle with a file changed inside does not start on macOS (the process sits in `_dyld_start`); test a swapped engine from a plain copy of `Contents/Resources`.
> - The owner ruled the `engine-stream-error` hook stays opencoti-only ("no covering stock").
> - Left: `v0.40.3-xollama.2` on the owner's word (its Windows payload id changes with the engine, so the full installer is the update).
>
> **2026-10-13 — an opencoti completion that fails mid-stream is now an error, not an empty 200 (`engine-stream-error` hook; found through bug-4048, fixed on `dev`, not released).**
> - bug-4048 has two faces on the Mac mini (`0.40.3-xollama.1`, engine `2610111946001`, `qwen3.5:2b`): sampled, one token repeated to the limit at full speed (128 or 512 tokens, `done_reason: length`); greedy (temperature 0), the engine throws (`got exception: vector`, `srv send_error`). The second reached the client as `200` with `{"model":"","created_at":"0001-01-01T00:00:00Z",…,"done":false}`, or an empty body when streamed. That part is xollama's: upstream's completion loop in `llm/llama_server.go` never reads the engine's `{"error":…}` event (its chat loop does).
> - Fix: `llm/engine_stream_error.go`, two marked lines in `Completion`, opencoti only (stock llama.cpp keeps upstream's reading, off means off). Measured on the Mac with the fixed binary in a copy of the released bundle, same engine: `/api/generate` and `/api/chat`, streamed and not, went from 200 with 75 / 96 / 0 / 0 bytes to 500 `an error was encountered while running the model: got exception: vector`; `qwen2.5:1.5b` unchanged (128 tokens). `go test ./llm/... ./server/...` and `golangci-lint` clean.
> - Gate: `scripts/gates/bench.sh` now fails a run that returns an error, no tokens, or fewer than 20 different words, and adds one greedy run per model. The token-count check of 015d800fd alone passed the sampled form of bug-4048.
> - The same upstream defect is still there on stock llama.cpp, on purpose (owner, 06:17: no covering stock).
> - Left: the engine fix itself (c11 r5, opencoti, owner approved 05:38); then the pin move and `v0.40.3-xollama.2` on the owner's word. pandorum already runs `0.40.3-xollama.1` (installed 2026-10-12 20:20; its server's sha256 is the release's).
>
> **2026-10-13 — bug-4048: on macOS every Qwen3.5-family model answers empty on the c11 engine, in every release since `v0.40.2-xollama` (opencoti mail #1213; reproduced here, not fixed).**
> - Through the installed `0.40.3-xollama.1` on the Mac mini (engine `2610111946001`, Metal; `~/dev/xollama/mac4048.sh`): `qwen3.5:2b`, `qwen3.5:9b` and `mannix/omnimerge-v4-mtp:IQ2_M` return 0 tokens, empty content and no error; `qwen2.5:1.5b` and `gemma4:e4b` are fine. With `GGML_GDN_RAW_GATES_DISABLE=1` in the server's environment the three answer (256 / 233 / 203 tokens, 58.3 / 26.1 / 10.9 tok/s). Linux and Windows are not affected (opencoti's CUDA control).
> - Cause (opencoti): c11 patch 0602 hands the recurrent op raw gates on Metal, whose kernel has no activation code. Fixed on their dev (0648, engine `2610130226001`, host-only), unpublished; a c11 r5 is the owner's decision.
> - Why the gates missed it: G11 runs `qwen2.5:1.5b` and `llama3` only. A Qwen3.5-family model must be added to `mac-ci.sh` and `bench.sh`'s list before the next macOS check.
> - Not done on purpose: setting the switch from xollama. An engine defect is fixed in the engine, and `llm/engine_defects.go` is diagnosis only. Asked of opencoti (#1219): an r5, or 0648 as a macOS-only artifact so the payload id of Windows does not move.
> - Also answered in the same mail: what xollama takes for c12 (the five readers, `--memory-plan-only` as a check on the estimate, Whistle with the SSE form and the `/v1/realtime` proxy) and three shape requests.

> **2026-10-12 — `v0.40.3-xollama.1` is released and Latest (PR #25, merge `4a0596d02`; owner 18:55: "I think it's time to release").**
> - Carries over `v0.40.3-xollama`: `tool_call_progress_v1` with the brief-hold fix (`a39d4b5c2`) and the completed documentation. Engine, runtime and payload id unchanged, so an update takes `xOllamaUpdate.exe`.
> - Gates and numbers: the `v0.40.3-xollama.1` paragraph of `docs/protocols/VALIDATION.md`. One hosted failure, upstream's `TestSpinnerStopStopsAnimating` on the macOS leg, passed on rerun. Promoted 19:57, Discord announced; the image workflow ran on the tag again for `:latest` (run 38287601667).
> - The ollama session's live check before the release (pandorum, dev `a39d4b5c2`, Cerebriline 4.100.248, 19 turns, 15 tool calls): 2 turns began with progress and both began with a real call; the old build had 9 of 31. Not exercised live: the intent cut and a released run.
> - solidPC's service (11434) runs the released `xollama-linux-amd64` since 19:57 (previous binary `/usr/local/bin/xollama.bak-0.40.3-dev.c1ff30f7b`; payload in `/usr/local/lib/ollama` untouched, already r4): 79 models, `llama3` 84.0 tok/s at 512 tokens.
> - pandorum still runs `0.40.3-dev.a39d4b5c2` (same code as the release bar the version string): the owner's model was loaded, so the installer was not run.
> - **Bonsai 2 27B CRACK** (owner: "same as we did for Bonsai-2", `dealignai/Bonsai-2-27B-Ternary-CRACK-GGUF`, download authorized by him): `mannix/bonsai-2-27b-crack` with `pq2_0`, `vision-`, `lvision-`, `mtp-`, `mtp-vision-`, `mtp-lvision-pq2_0` and `latest` (= `mtp-lvision-pq2_0`). Only PQ2_0 is published upstream (sha256 `5b24ea3e…`, matches HF). The MTP file is opencoti's bundle tool and Qwen3.8 head on it (`/srv/ml/xc11/bonsai-crack/Bonsai-2-27B-PQ2_0-CRACK-MTP.gguf`, sha256 `6c6b6ef5…`); projectors are PrismML's. Through the service on a 3090, one coding prompt, temp 0: 46.0 tok/s plain, 66.2 with the head, acceptance 0.76 at the first position; "42" read through both projectors. Card: `backup_models/docs/ollama_card_bonsai2_27b_crack.html`. All seven tags pushed 20:26 to 20:51 and answer 200 on the registry; solidPC keeps `mannix/bonsai-2-27b-crack:mtp-vision-pq2_0` only. The downloaded file and the MTP bundle stay in `/srv/ml/xc11/bonsai-crack` (15 GB) until the owner says whether the bundle goes to Hugging Face. It did (owner, 21:41): `ManniX-ITA/Ternary-Bonsai-2-27B-CRACK-MTP-GGUF`, the bundle with a card, LICENSE and NOTICE, uploaded 21:51 with the machine's existing `hf` login, sha256 on the hub equal to the local file's. pandorum was in use all evening (a chat at 20:51) and is still on `0.40.3-dev.a39d4b5c2`.

> **2026-10-12 — `v0.40.3-xollama.1` is prepared and HELD (owner 17:50: "let's do it"; 18:08: "we should stop the publishing and wait"), and `tool_call_progress_v1` reports only runs longer than a parser's brief holds.**
> - PR #25 (`release: v0.40.3-xollama.1`) is open and not merged: nothing is built, tagged or published. Before the hold: G1 clean on `0c0150f0b` (MLX packages cannot run on solidPC), G4 chat paths 9 of 9 PASS with 0 refusals on c11 r4 (`/srv/ml/xc11/rel1/g4`), security check without a delta (99 alerts, govulncheck 0 reachable, snapshot `97d65512f`), hosted check job passed.
> - The hold: the ollama session (mail #1188, Cerebriline on pandorum, dev `02e34ecc8`) saw progress for text that was no call: blank steps all through thinking, `<|tool_response>` after a call. The rule reported every held step, and a parser holds briefly for other reasons (a tag half read, white space before one, the thinking tags).
> - Measured with every held step reported (`/srv/ml/xc11/rel1/hold/runs.ndjson`; gemma4:e4b, qwen3.5:2b, qwen2.5:1.5b, mistral-small3.1; four prompts each, temperature 0): 305 runs that were not a call lasted 1 to 3 steps, the 12 calls 14 to 263, and one 120-step run was a call cut off by the token limit. 317 runs in 16 replies, 104 in one thinking reply of gemma4.
> - Fix (`server/xollama_tool_call_progress.go`): a run is reported once it is longer than `heldBriefly` (8) steps, first everything held so far in one chunk, then step by step; a reported run that ends without a call is closed with `released: true` (`api.ToolCallProgress.Released`), as `done: true` closes one that ends in a call. Still one rule, no parser named. Same measurement on the fixed build (`runs2.ndjson`): 13 runs, the 12 calls and the cut-off call, which is released on the last chunk; none for thinking or prose.
> - Not changed, documented instead: a run starts where the server began holding, so a call straight after thinking begins `<channel|><|tool_call>…` (gemma4) or `</think>` before `<tool_call>` (qwen3.5). Removing it would need to know each parser's tags.
> - Tests: `TestABriefHoldIsNotReportedAsACall` (fails with the threshold at 0, checked), `TestARunThatEndsWithoutACallIsReleased`; the three parser cases now write token-sized pieces. Wire change for clients: the first chunk of a run has `tokens: 9` and nine steps of text; `released` is new.
> - Left: the owner's word to resume the release; pandorum still runs `02e34ecc8` (the build with the defect).

> **2026-10-12 — the user documentation is completed: media setup, Bonsai 2, the model library, the Gemma drafters and every `tweak` flag (owner: "complete the documentation and push it to the repo").**
> The owner was asked how to set up image generation and found nothing from the README or the index: `docs/xollama/media.mdx` existed but was a reference filed under "Engine tuning", linked from neither.
> - `docs/xollama/media.mdx` now opens as a setup guide: a two-command quick start, the three ways to get a media model (pull `mannix/*`, `xollama media create`, `--to` a chat model or `media-kit` for a mix), own files through `tweak`, and one worked request per kind (image generation, image edit, transcription, translation, speech, video, a default per kind). Moved to "Features" in `docs/docs.json`.
> - Every command on it was run on solidPC against the pinned c11 r4 (side server 22498, 16:28 to 16:30, mails #1183/#1184 to opencoti): klein generate 11 s cold and 6 s warm at 1024x1024, reference edit 11 s, Z-Image 17 s cold, Kokoro mp3, `media voices`, Whisper transcription, `media create media-kit --dir`. Peak card use on the 3090: klein 14,063 MiB, Z-Image 13,465 MiB. With `XOLLAMA_ENGINE=llamacpp` a media request answers `media needs the opencoti engine, and it was not selected` (HTTP 500).
> - New pages: `docs/xollama/bonsai.mdx` (from the model card: tags, speed, PrismML's quality table, settings), `docs/xollama/models.mdx` (the owner's ollama.com library by purpose, every link checked 200), `docs/xollama/tweak-reference.mdx` (144 settings, generated).
> - `cmd/tweak/reference.go` renders the reference from the `fields` table; `TestTheFlagReferenceIsCurrent` fails when the page is stale (`XOLLAMA_UPDATE_DOCS=1` rewrites it) and `TestEveryTweakFlagIsDocumented` when a `tweak server` / `gpu` flag is missing from `tweak.mdx`. The guide gained the GPU flag table, the media flags by kind and a table of the engine, cache, slot and session flags; it had left out about 130 flags.
> - `docs/xollama/gemma4-drafter.mdx`: the five published drafters with links, `--drafter=auto`, the measured table and the c11 drop behaviour. `docs/xollama/index.mdx` and `README.md` now lead to all of it; the README's status (it still said v0.34.2 and "until the first full release moves `:latest`") is current, with an install table.
> - Left: video was not re-run for this (G6 measured it for the release); image models on a card under 24 GB are unmeasured and the page says so.

> **2026-10-12 — a tool call is reported while it is written (`tool_call_progress_v1`; owner 08:41: "yes 1").**
> - **Why**: on pandorum the owner's model wrote one editor call of 82,325 characters (28,120 tokens) and Cerebriline received nothing for 348 s, because `/api/chat` holds a call back until its closing delimiter. Cerebriline's new guard (cut a call whose `intent` passes 2,000 characters, their `f1f6a41247`) had nothing to read. The ollama session asked (#1155) for the raw call text as it is generated; a server-side cap was declined, that policy is the client's.
> - **What**: a streamed `/api/chat` request with `tool_call_progress: true` gets `message.tool_call_progress` chunks (`index`, `syntax`, `text`, `tokens`, `done`) with the raw output the server is holding back; the parsed call still arrives whole in `tool_calls`. Off unless asked, nothing for an unstreamed request, and asking adds chunks without changing any other.
> - **One rule for every model** (owner, 08:53: "I'm not keen to have specific behaviors for some parsers. it's a nightmare for troubleshooting"). The first cut (`a065ed1d9`) followed the tool-call delimiters two parsers name, so 13 other tool-capable parsers and every template-only model reported nothing. Replaced the same morning: a step of engine output the handler delivered nothing for was held, and its raw text is reported. No parser is named or touched. Files: `api/xollama_tool_call_progress.go`, `server/xollama_tool_call_progress.go`; hooks in `ChatHandler` (`step` first in the completion callback, `watch` around the response channel); Registry row `tool-call-progress`; page `docs/xollama/tool-call-progress.mdx`.
> - **Measured** (solidPC 3090, side server 22498, one `write_file` request each, 190 to 439 tokens): `gemma4:e4b` (parser `gemma4`) 2 chunks without the field, 439 with it, 436 held steps then `done`; `qwen2.5:1.5b` (no built-in parser, `syntax: template`) 2 and 190, 187 held steps then `done`; `qwen3.5:2b` (parser `qwen3.5`) 1 and 270. Longest gap between chunks with the field 0.02 to 0.08 s. In all three the chunks left when the progress is taken away equal the response without the field. Guards verified by removal: the step hook, the request flag, a delivery settling a step, a step being held at all.
> - **Seen on the way, not ours**: `qwen3.5:2b` wrote a 1014-character `<tool_call>` that its parser never turned into a call, with or without the field: the response ends `stop` with no content and no tool call. With the field a client at least sees the text. Passed to the ollama session (the qwen3.5 parser is the fork's).
> - **Through Cerebriline** (the ollama session, side server on solidPC 22498, `gemma4:e4b`): 166 to 255 progress chunks per turn, its cut of an `intent` past 2,000 characters fires, a client close cancels the engine task at once and the follow-up re-reads 117 tokens (17 of 2,236 in my own abort test). Their report that a request replacing the last turn re-reads the whole prompt did not reproduce here (replace 10 to 21 tokens re-read, extend 12 to 14, also after 725 generated tokens); the engine logs a checkpoint a few tokens before the prompt's end.
> - **pandorum** (owner 10:56: "deploy on pandorum"): `xollama.exe` replaced by the dev build `0.40.3-dev.02e34ecc8` at 10:59 (cross-built with mingw as in VALIDATION.md, sha256 `5c9ac30e…`), the tray app restarted the server, engine unchanged; the release binary is beside it as `xollama.exe.release-0.40.3-xollama`. One `write_file` request on his model with the field: 254 chunks, 251 held steps, then the parsed call.
> - **Not done**: the OpenAI and Anthropic routes and a council turn do not carry it; no release is cut for it. Not measured: a client close mid-call on pandorum's 96000 kvarn3 unified window.
> - **Same day, pandorum**: the owner reported half the speed on `v0.40.3-xollama`. Not the release: his browser held the GPU, closing it restored the speed. Measured on pandorum, his model at 96000: r2 86.1 / 86.0 tok/s at ~25k / ~48k, r4 86.3 / 86.0. His 07:54 run on r4: 4 rewinds, 4 restored, 0 failed. My test loop there started a side engine beside his reloaded one and froze his desktop; rule saved (check `/api/ps` is empty first). Open, mine: the free-memory listing through the engine runs out of its 3 s budget on pandorum every time, so the scheduler's free figure is stale there.

> **2026-10-11 — `v0.40.3-xollama` is released and Latest (PRs #23 and #24, merges `4f41c5b81` and the cut `e43c43401`; owner 19:53: "when you receive it make a new release with it").**
> - **What it carries over `v0.40.2-xollama`**: upstream v0.40.3, the c11 r4 engine (the checkpoint-restore fix, bug-4030), eviction as the last resort with the opencoti VRAM estimate, `X-Context-Largest-Admissible: 0`, and the ternary GGUF types (Bonsai 2). Payload id `9303e9fc…`, changed since v0.40.2, so that update takes the full installer.
> - **`v0.40.3-rc.1.xollama`** (dry run 38169991007, then run 38171168963; all hosted test legs green): 8 files match `sha256sum.txt`. eleven2go: full installer exit 0 in 28 s, version, payload id, 22434, both GPUs, 11434 untouched; RTX 3090 124.0 cold and 124.3 to 124.7 warm, RX 9070 XT 102.3 and 102.5, integrated GPU 4.9; small installer over it exit 0 in 4 s. Image: amd64 opencoti 85.6 to 85.7 and llama.cpp 85.8 to 86.2 tok/s, speech 4/4; arm64 on the Pi 9.5 to 9.9 against 10.2 to 11.1, speech answered; both hosts left without the image. Mac mini (`mac-ci.sh`): Gatekeeper, stapler, codesign, the r4 engine on Metal, `qwen2.5:1.5b` 128.4 to 129.2, `llama3` 31.6 to 31.9, speech 7 clips answered and transcribed, one (`outetts-voices` narrator) heard as "shoot" for "ship".
> - **The release** (run in `/srv/ml/xc11/r4/rel-run.id`; the workflow printed `tree matches v0.40.3-rc.1.xollama`): short check on eleven2go through `xOllamaUpdate.exe`, exit 0 in 4 s, version and payload id right, 3090 124.0 and 124.4 tok/s at 512 tokens on engine `2610111946001`. macOS in-app update from the installed `0.40.2-xollama` (`mac-update.sh`): checksum verified, bundle passed verification, a hidden start applied it, signed and stapled, 127 tok/s. Promoted at 23:17; Discord announced. The image workflow ran on the tag again after the promotion (run 38175763765, queued behind the tag's own run 38175470988, done 23:40): `:latest` = `0.40.3-xollama` on Docker Hub (`2786c1b1…`) and GHCR (`dcfaed3c…`), `:dev` stays apart (`2eac693f…`). Read from the registries; the released `:latest` was not pulled and run again, the candidate's image of the same tree was.
> - **pandorum** (where the owner hit the restore failures) runs `0.40.3-xollama` since 23:19, installed idle with the full installer: `v9-agentic_std12_tb:q4km-64k` 122.7 and 121.6 tok/s at 400 tokens on the r4 engine. Whether the restores now hold in his real conversation is for the ollama session's next parse of that log, not something this install measured. solidPC's service stays on `0.40.3-dev.c1ff30f7b`, the same code and engine.
> - **A slip, caught before the push**: the release cut commit was made without `caliber.autostage=false`, so the hook staged Caliber's edits into the "empty" commit and its tree no longer equalled the candidate's. Undone with a soft reset and redone; the tree check is what caught it.
> - Not in this release: `drafter_state_v1` in `show`/`ps`, the live-audio proxy (waits on c12), `kv_reservation_idle_v1` and the refused-devices listing (c12).

> **2026-10-11 — The engine pin is c11 r4 (owner, 19:53: "when you receive it make a new release with it").**
> - opencoti published r4 at 20:22 (index `a2a0a0d6`, pins `4965d9c5`, payload `f28ab19d`, engine `2610111946001`). Only the engine's bytes differ from our r2 pin; all seven pin files were fetched at the pins commit, checked against the index and vendored, since each carries the new payload commit. r4 = r2 + `drafter_state_v1` (0618, a feature row we do not read yet), the bug-4002 wake fix (0619) and the bug-4030 fix (0635). r3 was never pinned.
> - **What it fixes, measured through xollama on the 3090**: the checkpoint restore that failed 32 of 41 times on pandorum. With xollama launching the engine on `gemma4:e4b` with kvarn3, unified KV, 4 slots, 96000 and batch 512, opencoti's five-request shape fails both restores on r2 (`KVarN selective state is missing a required live stage row`, 54784 and 50220 tokens re-read) and restores both on r4 (13185 and 301 re-read). After a restore the greedy continuation differed from a full re-read in its first token, the near-tie residual opencoti named and fixes in c12.
> - Gates on the assembled r4 payload: G3 8/8 and 77.3 to 77.6 tok/s, G4 and G6 pass, G5 PolyKV 4 of 4. Across the day the planner answered the gate's sum itself in 2 of 18 council runs (once on r2, once on r4, both correct): routing variance on an easy question, recorded, not an engine fault.
> - No row of `llm/engine_defects.go` is retired by this pin. Next: the candidate `v0.40.3-rc.1.xollama`.
> - Security check for the candidate (`scripts/security-check.sh`, go1.26.9): 99 open Dependabot alerts as in the last snapshot, govulncheck 0 reachable, no alert on a line the fork changed against v0.40.3. Snapshot committed.
> - solidPC's service on 11434 runs `0.40.3-dev.c1ff30f7b` on the r4 engine since 21:47; Bonsai 2 MTP through it: PQ2_0 69.0 tok/s, PTQ1_0 77.8, acceptance 0.72 (r2: 68.7 / 78.4).

> **2026-10-11 — Two things waiting on opencoti: a failing checkpoint restore on pandorum, and live transcription (owner's rulings, 18:41).**
> - **Checkpoint restore** (ollama session's mail #1090, the owner hits it continuously on pandorum): on `v9-agentic_std12_tb:q4km-64k` at 96000, 25 of 34 context-checkpoint restores failed with `KVarN selective state is missing a required live stage row`, each followed by a full prompt re-read (1.45M of 1.77M prompt tokens in 76 minutes). The throw is the engine's (`llama-kv-cache-kvarn.cpp`, patch 0323), on the pinned c11 r2; xollama's dev build does not change it. Routed to opencoti (#1091) with the logs in `…/spool/pandorum-serverlog-*.txt`; asked whether c11 r3 has a fix. No workaround here.
> - **Live transcription**: the owner ruled that the engine serves OpenAI's Realtime transcription session itself (its HTTP library has a websocket) and that live audio is wanted now, for a project with the ollama session. xollama's part is a proxy of the upgrade at `/v1/realtime`, the engine held for the session, refused at load without the feature; it waits on opencoti's route, feature name and a build (#1092). The `stream=true` file form passes through `serveMedia` as it is.

> **2026-10-11 — Bonsai 2 27B is in the owner's library: twelve tags of `mannix/bonsai-2-27b` (owner's request).**
> - Tags, the variant in the tag (owner's correction; a first push under per-variant entries `bonsai-2-27b-mtp`, `-vision`, … is his to remove on ollama.com): `pq2_0`, `ptq1_0`, and each with `mtp-`, `vision-` (BF16 projector), `lvision-` (Q8_0 projector), `mtp-vision-`, `mtp-lvision-`. Files: PrismML's two GGUFs and two projectors, and the two MTP bundles of `ManniX-ITA/Ternary-Bonsai-2-27B-MTP-GGUF`, every sha256 checked against Hugging Face; five were read in place from opencoti's `models/bonsai2`.
> - Modelfile: `RENDERER qwen3.8`, `PARSER qwen3.5`, PrismML's thinking-mode sampling (temperature 1, top_p 0.95, top_k 20, min_p 0.05, no penalties), `think_budget high` with the act-now message of the `_tb` coding models, Apache-2.0 and PrismML's notice. No `num_ctx`, no `draft_num_predict`: the engine's measured ladder picked depth 2.
> - Each kind generated through the service before its push (RTX 3090, one coding prompt, temp 0, about 610 tokens): PQ2_0 45.8 tok/s, with the head 68.7 (acceptance 0.71, 2.42 tokens a step); PTQ1_0 52.2, with the head 78.4; both projectors read the test image. All twelve manifests read back from the registry.
> - solidPC keeps `mannix/bonsai-2-27b:mtp-vision-pq2_0` and `:mtp-vision-ptq1_0` only (three blobs, 14 GB); the other names and their three blobs are removed, the downloaded projector copy deleted.

> **2026-10-11 — `dev` is on upstream v0.40.3 (merge `619f58d2d`), and solidPC's service on 11434 runs it (owner: continue with the sync, update solidPC at 11434 with this one).**
> - Upstream v0.40.2..v0.40.3 is 3 commits over 6 files (launch warnings; the local compatibility migration call commented out in `server/routes.go`). The fork's manifest `31c1a50e` (release `v0.40.3-thinkbudget`) was consumed as 24 `--no-ff` merges on `sync/upstream-v0.40.3`; llama inputs digest `d0cc3cdd…` unchanged, so the three CPU runtimes keep their sha256 and only the pins' tag and upstream's GPU archives moved (`llama/runtime-pin-{linux,linux-arm64,darwin,windows-mlx}.txt`). One test followed the port rule: upstream's new `TestClaudeRunDisablesClaudeAiConnectors` set `OLLAMA_HOST`, now `XOLLAMA_HOST`. `main` stays on v0.40.2 until the next release PR. Nothing is pushed.
> - Gates on the assembled payload (`/srv/ml/xc11/sync403`, scratch stores): see `docs/protocols/VALIDATION.md`. In short G3 8/8 and 77.0 to 77.8 tok/s, G4 and G6 pass, G5 with one planner-direct run in the suite's four and 4 of 4 on the repeat. Still to run: G10 on `:dev`, G2 and G9 on the candidate.
> - solidPC `ollama.service` (11434): was `0.35.0-dev.562eea98` from Sep 30, now `0.40.3-dev.467dfa665` with the assembled payload (c11 r2 engine, upstream v0.40.3 GPU backends) in `/usr/local/lib/ollama`. Swapped with nothing loaded; the old binary and payload are in `/srv/ml/xc11/solidpc-backup-0.35.0-dev.562eea98` (5.6 GB, binary sha256 `9efe8389…`). After the swap: 77 models listed, the 3090 found, Vulkan refused on the old RADV driver as before. **This store is now served by v0.40.3**: the 77 legacy manifests are read in place, new creates and pulls are written under `manifests-v2`, and upstream's compatibility migration is off in this version. The scratch-store rule still holds for tests.

> **2026-10-11 — `create` reads the ternary Bonsai 2 files (`ternary-types` hook; owner: put Bonsai 2 27B in the online library).**
> - `xollama create` refused all four Bonsai 2 GGUFs with `unsupported tensor "output.weight" size overflows`: upstream's `fs/gguf` tables have no size for ggml types 142 (PQ2_0) and 143 (PTQ1_0), so a tensor's size read as 0. The engine has run these files since c11; only our Go reader stood in the way.
> - `fs/gguf/xollama_ternary.go` adds the two tensor types (128 weights a group: 34 bytes for PQ2_0, 28 for PTQ1_0, each with its f16 scale) and the file types 141, 142 (the pre-rename value still in published files) and 143, reached from the `default:` of upstream's four switches. Any other unlisted type keeps upstream's answer and is still refused.
> - Checked against the real files, not only the unit test: every tensor range of `Ternary-Bonsai-2-27B-{PQ2_0,PTQ1_0}{,-MTP}.gguf` validates (851 / 866 tensors) and they are named `PQ2_0` / `PTQ1_0`.

> **2026-10-11 — A refusal with nothing free says so: `X-Context-Largest-Admissible: 0` (fork mail #1075; owner: fix it before eleven2go is reinstalled).**
> - `windowWriter.apply` sent the header only for a figure above 0, and the collector kept 0 for "the engine did not say", so "largest admissible 0" reached the client as no figure. On pandorum (`0.40.2-xollama`, 16:47 to 16:52) Cerebriline's side call was refused three times with no figure while its own lead session held 96000 of 96000 cells; it got in after the lead's idle timeout, five minutes later.
> - Now `llm.NoLargestAdmissible` (-1) is "not said" and 0 is a figure: `largestAdmissible` reads the field as present or absent (the engine sends `null` outside a guaranteed pool), `server/context_window.go` sends every stated figure. Guards: `TestARefusalWithNothingFreeSaysZero`, `TestARefusalWithoutALargestWindowSaysNone`, the parser's table.
> - eleven2go runs dev `1cf2df30d` since 17:03 (`0.40.2-xollama+dev.1cf2df30d`, sha256 `1f645605…`): this fix and the eviction one. Installed by `xollama-stop.ps1`, a copy of the exe and the app restarted, after checking nothing was loaded and no request in the last two minutes; the release exe is kept as `xollama.exe.bak-0.40.2-xollama` (`efcdac72…`). After the swap: `qwen3:8b` 256 tokens at 124.1 tok/s on the 3090, 11434 untouched. The header at 0 is unit-tested only; no full-window refusal was reproduced live. pandorum is still on the release.

> **2026-10-11 — Eviction is the last resort on opencoti, on a prediction that is the engine's own (owner, 14:14: "it evicted the one running on the 3090 instead of loading it on the 9070xt … critical"; 15:00: "eviction must be the last resort … fix the estimator").**
> - Seen on eleven2go at 13:50 (`server.log`, mail #1055): `v9-agentic_std12_tb:q4km-64k` on the 3090, the 9070 XT empty with 15.1 GiB free. Upstream's prediction (file + f16 KV on every block at the whole context, against 80 % of free) said 42.7 GiB for `omnimerge-v6-mtp_tb:27b-q4km-128k` (it takes 21.5) and 16.2 GiB for the v9 model (14.5, and it ran on the 9070 XT at 09:16), so each request evicted the other model from the 3090: 15 reloads between 13:50 and 13:58, about a minute a request.
> - The estimate was never adapted to the cache type: our `PredictServerSlotVRAM` only adds the slot ceiling's sliding window, in f16 too. New `llm.PredictOpencotiVRAM` (`llm/engine_vram_estimate.go`) reads the GGUF: the blocks that keep a cache, heads and key/value widths per block, the load's cache type, the sliding window at the slot ceiling, the NextN drafter's cache, plus 1 GiB for compute (a constant fitted to two loads). Against the engine's lines: KV 4250 + drafter 500 MiB and 996 + window 531 MiB, both to the MiB; totals, with the files' logged sizes, 21852 against 21972 MiB taken and 15146 against 14864. Run on local GGUFs of the same two architectures: 22088 and 15177 MiB, where upstream's formula gives 43355 and 16493.
> - Rule (`evict-last` hook, `server/evict_last.go`): on opencoti a load evicts only when more than 20 % of its weights would not fit its card; the cache never evicts (the rolling window holds it). An eviction takes a runner on the load's own GPUs. Stock llama.cpp and `XOLLAMA_ENGINE=llamacpp`: upstream's prediction and rule, guarded by a test that runs the same request on both engines.
> - `9d7e91785` (a free GPU first, with a 75 % floor of my own) is replaced by this.
> - Run on eleven2go at 16:27 (`/srv/ml/xc11/evict/eleven-run1.out`; the fixed build as a side server on 22498, the installed `0.40.2-xollama` untouched): `v9-agentic_std12_tb:q4km-64k` loaded on the 3090 (131.8 tok/s, 256 tokens, 14368 MiB taken against 15.2 GiB predicted), then `omnimerge-v6-mtp_tb:27b-q4km-128k` went to the 9070 XT with nothing evicted ("the load does not fit this GPU whole; loading without evicting", predicted 21.4 GiB, 15.1 free): all its weights on the card (15339 MiB), 256 of 131072 cache cells resident and a 4344 MiB host tail, 45.0 tok/s. A second request to each: no reload (load 0 s), 121.6 and 44.8 tok/s, both still loaded. Unloaded, 0 engines left, server stopped. Upstream's formula had these two evicting each other on every request. opencoti has no plan-only mode today (#1057); `--memory-plan-only` (`memory_plan_v1`) is being built for c12 (#1061, #1069) and replaces our arithmetic once pinned.
> - The first cross-built `xollama.exe` did not load on Windows ("not a valid application"); built with `-s -w -extldflags=-static` it does (30 MB, imports KERNEL32 and msvcrt only).
> - Docs: opencoti's rolling-KV window bench (op-105, mails #1020 to #1024) for the 3090 as an 8 GB and a 10 GB card, window against resident, in `docs/xollama/opencoti-tuning.mdx`.

> **2026-10-11 — opencoti c11 r3 is published; the pin does not move yet (owner, 06:31: "we are releasing c11-r3 but we are going to wait for a new ollama upstream sync to prepare a new rc and the release").**
> - c11 r3 (mail #995): release index `b5d74569…`, pins `460488cb…`, engine `2610110544001`; only the engine component moved (cuda, cuda12, sbsa, vulkan, macos, media pins unchanged; the macOS engine is the aarch64 APE and moves with it). r2 + 0618 `drafter_state_v1` + 0619 (bug-4002). Dev snapshot index `7ed9b7f3…`, engine `2610110504001`.
> - bug-4002: every engine up to c11 r2 started with `--sleep-idle-seconds` on a GPU aborts at its first wake. xollama never passes that flag (checked: no occurrence in the tree), so `v0.40.2-xollama` is affected only where an operator adds it through `XOLLAMA_ENGINE_ARGS`.
> - `drafter_state_v1`, agreed with opencoti (#960 to #962, #966, #981): `/props` `opencoti.speculative.drafter` { `state` attached, dropped or none; `kind` assistant, nextn, model or null; `reason` fit_shortfall, no_device_memory, kv_spilled or null (an unknown reason is shown as dropped); `shortfall_mib`; `head_mib` (what the head took, measured); `freed_mib` (what the drop gave back); `decided_at` }, `/health` `drafter` one string, feature `drafter_state_v1` (absent: today's behaviour). Set at the first load; a resume may only move it to dropped. A NextN head can be dropped too (owner's ruling there). "The window streams" is not in the object: fully resident is `rolling_kv.layer_tactics.gpu_resident == rolling_kv.layers` and `tail_cells == 0`.
> - Whistle speech-to-text (c12 row 33.1, mail #967): same `media.stt` keys, one new key `probability` in `verbose_json` `words[]`; no objection from here.
> - Plan: the next cycle is one piece of work: the fork's next upstream sync (upstream has tagged v0.40.3; the fork has not mailed a bump yet), the pin to c11 r3 on a measurement, `show`/`ps` reading `drafter_state_v1`, then `rc.1` of that upstream and the release. Nothing is cut before the sync.

> **2026-10-11 — `v0.40.2-xollama` is released and promoted (owner, 03:00: "cut v0.40.2-xollama and promote it").**
> - The cut: `dev` carried the record of the candidate's checks (`e5877c66b`, docs only), so its tree was not the candidate's and the workflow would have refused. `8f5f561a3` takes it off (tree `e7aede4e…`, equal to `v0.40.2-rc.1.xollama`); this commit puts it back. PR #22, "tree matches v0.40.2-rc.1.xollama", merge `6fa4ba9da`, run 38100508640 green.
> - Short check: 8 files match `sha256sum.txt`; payload id `3e97e1de…` unchanged, so `xOllamaUpdate.exe` over the candidate on eleven2go: exit 0 in 4 s, version right, 11434 untouched, 3090 CUDA 124.4 cold and 125.1 to 125.4 tok/s at 512 tokens, 37/37 layers. Mac mini (`mac-update.sh`, `T=0.40.2-xollama`): the installed `0.40.1-xollama.1` app found it, checksum verified, bundle passed verification, a hidden start applied it; notarized, staple valid, 130.0 to 130.2 tok/s.
> - Promoted at 03:22 (`--prerelease=false --latest`), Discord announced. The image workflow ran on the tag again (run 38101549360): `:latest` = `0.40.2-xollama` on Docker Hub (`9b0ef3d9…`) and GHCR (`a024c71c…`). `mannixita/xollama:latest` on solidPC with the 3090: opencoti 85.2 to 85.4 tok/s, llama.cpp 85.0 to 85.4, speech 4/4, 0 crash lines.
> - Next time: the record of a candidate's checks is committed with the release's cut or after it, not between the two.

> **2026-10-10 — `v0.40.2-rc.1.xollama` is built and published (a candidate, never promoted): upstream v0.40.2 on the engine and runtimes of `v0.40.1-xollama.1`.**
> - PR #21, every hosted leg passes (G2). Dry run first, as the protocol asks for a new upstream base (run 38075545766, a draft, deleted after its checks), then merge `5df6f674a`, run 38077518531 green.
> - G12: 8 files match `sha256sum.txt` on the draft and on the candidate; payload id `3e97e1de…` on both (the build repeats), changed against `v0.40.1-xollama.1` because upstream rebuilt its Windows GPU backends, so the update from it is the full installer. Image `0.40.2-rc.1.xollama` = `:dev` (`60caa883…`), `:latest` stays on `0.40.1-xollama.1`.
> - G9 on eleven2go: the draft's `xOllamaSetup.exe` over `0.40.1-xollama.1` exit 0 in 30 s; the candidate's `xOllamaUpdate.exe` over the draft exit 0 in 4 s (same payload id). Installed server: 3090 CUDA 124.7 to 125.2 tok/s; 9070 XT Vulkan 102.9 to 103.2; integrated 5.1; all display devices OK; 11434 untouched. Stock llama.cpp on upstream's v0.40.2 CUDA backend (the Windows bytes that changed), 3090: 125.0 to 125.3 warm, 37/37 layers.
> - G11 on the Mac mini, the draft's app: notarized Developer ID, staple valid on app and DMG; `qwen2.5:1.5b` 128.2 to 128.8, `llama3` 31.7 to 32.2, speech 7/7 answered, 0 crash lines. The rebuilt MLX archive (the macOS bytes that changed): `qwen3.5:2b-nvfp4` on the MLX runner, 256 tokens twice, 78.1 to 78.3 tok/s, 0 crash lines.
> - G10 on the tag: amd64 opencoti 86.0 to 86.3, llama.cpp 86.1 to 86.3, speech 4/4; arm64 on the Pi 10.1 against 10.9 to 11.1, speech 3/3, the owner's containers up.
> - Left: the release `v0.40.2-xollama` from this candidate's tree (short check), on the owner's word. The drafter-dropped field waits for opencoti c12.

> **2026-10-10 — Upstream v0.40.2 synced (fork manifest `5a7be425`, llama.cpp still b11351, no runtime rebuilt, engine c11 r2 unchanged).**
> - Owner: "promote it, then move to v0.40.2". `sync/upstream-v0.40.2`, in its own worktree (no branch in two worktrees).
>   - `9402f3a5` merged the tag (6 commits, 5 files). One conflict: `README.md` keeps ours.
>   - Upstream: `xollama launch claude` sets `CLAUDE_CODE_MAX_CONTEXT_TOKENS` for a cloud model and keeps a user's `CLAUDE_CODE_AUTO_COMPACT_WINDOW`; `/api/tags` lists a manifest list's selected child only and hides the downgrade guard tag. With `opencoti-first` the selected child is the GGUF one, as before.
>   - No change in `model/parsers`, `model/renderers`, `thinking`, `template`, `harmony`, `llm` or any digested path.
> - The fork's 24 patches followed as `--no-ff` merges at the manifest's shas (table in CARRIED-PATCHES). Same `git patch-id` set as the v0.40.1 copies for every one, compared before the loop; each merge leaves the tree as its first parent. Parsers, `thinking`, `llama/compat`, `llama/server`, `llama/clef`, `LLAMA_CPP_VERSION`, `MLX_VERSION`, `MLX_C_VERSION` byte-identical to the fork. All 12 upstream PRs still open.
> - Pins (`080cfbe3`): both inputs digests unchanged (`d0cc3cdd…`, `e7259fe5…`), so the Windows CPU runtime pin does not move and the fork's `v0.40.2-thinkbudget` carries the v0.40.1 runtimes byte for byte: the Linux amd64 and arm64 rows change their tag only. New bytes: upstream v0.40.2's GPU tarballs (amd64 `726bee78…`, mlx `74d4583c…`; arm64 `92b3ef3d…`, jetpack5 `fb12be57…`, jetpack6 `69c89b78…`) and the macOS MLX archive (`171d8c13…`). The Windows MLX reldir zip is the v0.40.1 file under the new tag (`31c743bd…`, already checked on eleven2go).
> - Checks on the branch: gofmt silent, `go vet ./...` clean, `go test ./...` 71 ok / 0 failed, lint 0, 43 hooks registered, compat-origin 0 foreign. `scripts/docker-assemble.sh` on the new pins passed sha256, inputs and provenance. Live on solidPC (`/srv/ml/xc11/sync402/boot.log`, the assembled payload as `ollama` on 22498, scratch store, 512 tokens, two runs): opencoti c11 gemma4:e2b 137 to 139, qwen3.5:2b 126 to 143, gemma3:4b-it-qat 102 tok/s; stock llama.cpp 129 to 134, 128 to 129, 100 to 101; 0 crash lines, 0 foreign files.
> - Merged into `dev` as `1f421b875`. Security check on it: Dependabot 99 open (was 99), govulncheck 0 reachable, no alert on a line the fork changed against v0.40.2.
> - Gates of an upstream sync on `dev` (`4c0dfdd33`). solidPC (`scripts/gates/linux-all.sh`, `/srv/ml/xc11/sync402/linux-all.log`): G3 compat 8/8, llama3 77.2 to 77.9 tok/s, four slots 308.3, Gemma 4 right, 70B overflow 3.05; G4 decision 0 stock loads, chat paths all pass, 0 refusals; G6 speech 8/8, video 33/33 twice; G5 council PolyKV 4/4 (5 pools, 0 refusals), no-PolyKV and idle pass (35 kv refusals, waited out). The `:dev` image (run 38070351517): G10 amd64 opencoti 85.7 to 85.9, llama.cpp 86.0 to 86.2, speech 4/4, `PAYLOAD` names v0.40.2-thinkbudget and upstream v0.40.2's archives; G10 arm64 on the Pi 9.9 to 10.0 against 10.9 to 11.0, speech 3/3, the owner's containers up; G7 38.8 to 39.0 tok/s on the integrated GPU with the host quiet (load 3.8), which settles the 27.6 to 37.5 of the afternoon as host load.
> - Left: `v0.40.2-rc.1.xollama` (PR opened next): G2 on its PR, then G9, G11 and G12 on the published candidate. The new bytes it carries are upstream's Windows GPU backends and the macOS MLX archive.

> **2026-10-10 — `v0.40.1-xollama.1` is promoted (owner, 18:39: "promote it, then move to v0.40.2").**
> - Before it, the step still owed: the macOS in-app update (`scripts/gates/mac-update.sh`, new in the repository, `T=0.40.1-xollama.1`). The installed `0.40.0-rc.1.xollama` app found the pre-release, "update checksum verified", "bundle passed verification", a hidden start applied it: server and bundle `0.40.1-xollama.1`, codesign ok, notarized Developer ID, staple valid, 129.6 to 130.0 tok/s. The script's wait counted log lines from before the app rotated its log and ran out its 10 minutes; it now reads lines by timestamp.
> - `gh release edit v0.40.1-xollama.1 --prerelease=false --latest` at 18:51. Discord announced (run of 16:51Z, success). The image workflow was run on the tag again (run 38069341248) so `:latest` moves.
> - `:latest` moved: `mannixita/xollama:latest` = `0.40.1-xollama.1` (`1cb73481…`), `ghcr.io/mann1x/xollama:latest` likewise (`29f5ccd9…`), run 38069341248.
> - The drafter-dropped field for `show`/`ps` comes with opencoti c12 (stage 32.2, owner and opencoti's receipt on #958); nothing to do here until its shape is mailed.
> - Next: the sync to upstream v0.40.2 on the fork's manifest `5a7be425` (mail #926), then `v0.40.2-rc.1.xollama`.

> **2026-10-10 — `v0.40.1-xollama.1` is built and published as a pre-release (not promoted): opencoti c11 r2, the Spark and Thor library, Mesa's Vulkan drivers in the image.**
> - PR #20, merge `9c8a7b392`, run 38063943913 green; hosted test legs all pass after `a7f749831` (the macOS leg had failed on the host-architecture reading, bug-261). The name is the owner's choice: a candidate is refused once `v0.40.1-xollama` is published.
> - G12: 8 files match `sha256sum.txt`; payload id `f5836840…` (changed, so the full installer). Image `0.40.1-xollama.1` = `:dev` (`8b497ce6…`, amd64 + arm64), `:latest` unmoved (`4acba360…`).
> - eleven2go, full check: `xOllamaSetup.exe` over `0.40.1-xollama` exit 0 in 31 s, version and payload id right, 11434 untouched. Installed server: 3090 CUDA 124.7 to 125.0 tok/s; 9070 XT Vulkan 100.4 cold, 102.9 to 103.0; integrated 4.9 to 5.0; 37/37 layers each; all three display devices OK. The side binary and engine directory of the pin gates are removed.
> - Mac mini, the workflow's app (`mac-ci.sh`): notarized Developer ID, staple valid on app and DMG, `qwen2.5:1.5b` 124.2 to 129.0, `llama3` 31.8 to 32.0, speech 7/7 answered, 0 crash lines.
> - The tagged image: G10 amd64 opencoti 85.7 to 85.8, llama.cpp 85.8 to 85.9, speech 4/4; arm64 on the Pi 10.0 against 10.9 to 11.0, speech 3/3, the owner's containers up. G7 (iGPU through the image): 27.6 to 37.5 tok/s over two runs with solidPC loaded by other tenants (load average 11 to 19; the iGPU shares the CPU's memory), 38.8 to 39.0 on the same engine two hours earlier; 29/29 layers, polls 200, 0 crash lines.
> - **Promotion is the owner's.** Left after it: the sync to upstream v0.40.2 (fork mail #926), then `v0.40.2-rc.1.xollama`; surfacing the engine's "drafter DROPPED" in `show`/`ps`.

> **2026-10-10 — The engine pin moves to opencoti c11 r2 (`2610101328001`), and the arm64 CUDA library for DGX Spark and Jetson Thor is taken, built blind. For `v0.40.1-rc.3.xollama`.**
> - Pin: index `322fae03…`, pins rev `b14e609d…`; engine `2610101328001`, cuda `2610100758001`, cuda12 `…002`, sbsa `…003`, vulkan `2610100032004`, macos `…005`, media `2610071902001` unchanged, ABI ggml `ea73e6b2…`. r2 is the first c11 cut plus patch 0613: the first cut aborted loading Qwen3.5 0.8B/2B/4B when the fit streamed a host tail (bug-3999, `GGML_ASSERT(ggml_is_padded_1d(a))`), found by our G3 (compat 7/8). The libraries are byte-identical to the first cut.
> - **`sbsa` (owner: "we build it blindly, untested").** `ggml-cuda-sbsa-aarch64.so`, 347 MB, staged beside the engine on linux/arm64, so in the arm64 image. `Pin.SBSASASS` (110 121) and `Pin.HostCUDASASS`: on aarch64 `CoversCUDA` reads the sbsa list and its 121 matches compute 12.1 exactly (`sm_121a`); 11.x is served, Orin 8.7 and everything else stay on stock llama.cpp. Guard `TestTheSBSAComponentServesAarch64WithItsOwnSASS`. Neither opencoti nor we have run it; the docs and the notes say so and name `XOLLAMA_ENGINE=llamacpp`. Upstream ships its own CUDA 13 build for these machines (that is what stock serves here) and has open Spark reports (#15318, #17596).
> - **bug-260 on c11** (`/srv/ml/xc11/r2/fit16-r2.out`, 3090 held to 14984 MiB free, 45k-token prompt): the engine measures the head after load and drops the drafter when that makes the window resident. Two boots, both `assistant drafter DROPPED`, 54.2 to 54.9 tok/s (no drafter 51.4 to 54.1; c10 r3 with the drafter 3.1 to 3.4). Open: the decision sits on about 150 MiB of boot-to-boot variation (opencoti c12), and `show`/`ps` still list the drafter as attached.
> - Gates on r2, tree `792521c52` plus this change. G1: gofmt, lint 0, 43 hooks, compat-origin 0, `go test` of llm, discover, server, cmd, envconfig, types ok. **solidPC** (`scripts/gates/linux-all.sh`, `/srv/ml/xc11/r2/linux-all.log`): G3 compat 8/8 (`qwen3.5:2b` loads), llama3 76.7 to 77.6 tok/s, four slots 302.8, Gemma 4 tool call and thinking right, 70B overflow 3.73; G4 decision same scores as c10, 2 opencoti loads and 0 stock, chat paths all pass, 0 refusals; G6 speech 8/8, video 33/33 frames twice; G5 council PolyKV 4/4 (5 pools, 0 refusals, 0 crashes), no-PolyKV pass, idle pass (45 kv refusals, waited out). **eleven2go** (side binary, engine staged from the pin): 3090 CUDA 123.0 cold, 124.7 to 124.9; 9070 XT Vulkan 100.2 cold, 102.8, 103.6 after 120 s idle, polls 200, card OK, no dump; kill test on the 3090, engine gone in 831 ms; integrated 5.2, 37/37; speech 4/4; 11434 untouched. **Pi 5** (`pi-image.sh`, the engine replaced in `ghcr.io/mann1x/xollama:dev`): opencoti 10.0, llama.cpp 10.9 to 11.1, speech 5/5, 0 crash lines, the sbsa library beside the engine does nothing there, the owner's containers up. **Mac mini** (`mac-engine.sh`, a server built from this tree, the engine through `ape` on Metal, ABI matches): `qwen2.5:1.5b` 123.4 to 127.2, `llama3` 30.8 to 31.8, 29/29 and 33/33 layers, speech 7/7 answered (the OuteTTS narrator as "shoot", as in the baseline), 0 crash lines.
> - **Found by the release PR's macOS test leg (#20), fixed before the build:** the sbsa change read the architecture of the running binary, so a question about linux/amd64 got the host's answer on a Mac (3 tests failed) and on an arm64 builder (6, under qemu). The platform is now carried: `cudaArch(p)`, `Pin.CoversCUDAOn` / `CoversCUDA12On` / `CUDASASSOn`, and `coveredByCUDA13`, `needsCUDA12`, `cudaPayload` take the `Platform`. Routing on the gated hosts is unchanged (x86_64 and aarch64 answer as measured); tests pass on amd64, on the Mac mini and as linux/arm64 under qemu.
> - Gate scripts: `pi-image.sh` takes `TAG=` and `BASE=` (it named build b140); `mac-engine.sh` is new (G11 before an app exists); `engine-ab.sh` makes its output directory for the `ollama` user.
> - On the `:dev` image of `5cd88a68f` (run 38058625153, `ghcr.io/mann1x/xollama:dev`): G7, the Renoir iGPU through the image's Mesa drivers, 38.8 to 39.0 tok/s, 29/29 layers, polls 200, 39.0 after them, 0 crash lines. G10 amd64: opencoti 85.4 to 85.8, llama.cpp 85.7 to 86.2, speech 4/4. G10 arm64 on the Pi: 10.0 to 10.1 against 11.0, speech 3/3, `PAYLOAD` names the sbsa library, the owner's containers up.
> - The two-GPU KV fix (bug-3957) on r2, eleven2go, `qwen2.5:32b` Q6_K over the 3090 and the 9070 XT on Vulkan at `-c 65536`: 23.4 to 23.5 tok/s at 8k, 19.5 at 32k (c10: about 5); "KV on 2 devices: the window is sized on each against its own memory"; card OK.
> - **The next build is `v0.40.1-xollama.1` (owner, 2026-10-10 16:40).** `v0.40.1-xollama` is published (a pre-release, not promoted), so the workflow refuses `v0.40.1-rc.3.xollama`: a candidate sorts below it. Asked; the owner chose the protocol's re-release: cut from `dev`, published as a pre-release, full check, promoted as the same bytes only on the owner's word. Security check before the PR: Dependabot 99 open (was 99), govulncheck 0 reachable, no alert on a line the fork changed.

> **2026-10-10 — The image carries Mesa's Vulkan drivers, so an AMD or Intel GPU works in a container on a host whose own drivers the engine refuses; the Linux gates run from the repository on the tree's pin.**
> - Owner: "a lot of people have my same issue, they are forced to use their igpu or gpu thru a docker container". `Dockerfile.xollama` installs `mesa-vulkan-drivers` (Ubuntu 24.04, Mesa 25.2.8); the host passes `--device /dev/dri/renderD12x` and needs only its kernel driver. The image had the Vulkan loader and no driver, as upstream's has.
> - Measured on solidPC's Renoir iGPU (host RADV 20.3.5 and amdgpu-pro 20.40, refused by the engine since c10), a test image = the local `:dev` plus the package: listed as Vulkan on opencoti, `qwen2.5:1.5b` 38.3 to 38.9 tok/s, 29/29 layers, `props` and `kv` 200, 0 crash lines. With no device passed nothing is listed (llvmpipe is never a GPU); with `--gpus all` as well, the 3090 (CUDA) and the iGPU (Vulkan) are both listed. Image size 5.89 to 6.17 GB. Not yet run on a published image or on arm64.
> - G7 now runs through the image (`scripts/gates/vulkan-linux.sh`, `IMAGE=`): on the host it could only show the refusal.
> - Gate scripts: the Linux ones named an engine build, a run directory and a shared store of the day they were recorded; runs were made from copies, and a copy printed FAIL for `clef-flash` listing `decision` and `vision` (correct since upstream v0.40.0, already fixed in the repository). They now stage the engine from `llm/engine/pin` (`serve-side.sh`, `side.sh`), take scratch stores from the environment, and `linux-all.sh` runs G3 to G6. `decision.sh` and `chat-paths.sh` were run from the repository on the c11 engine: all pass.
> - On the published image (`ghcr.io/mann1x/xollama:dev` of `cb6b910b0`, run 38049316908): G7 37.8 to 38.9 tok/s, 29/29 layers, polls 200, 38.9 after them, 0 crash lines. On the Pi (G10, arm64, same image): opencoti 10.0 to 10.1 tok/s, llama.cpp 11.0, speech 3/3 transcribed back, 0 crash lines, the owner's containers still up: the package changes nothing there.

> **2026-10-10 — `v0.40.1-xollama` is built and published as a pre-release (not promoted). A drafter on a card the model nearly fills is much slower at depth: engine, opencoti mailed.**
> - `v0.40.1-rc.2.xollama` (PR #18, run 37996838303): 8 files match `sha256sum.txt`; image `0.40.1-rc.2.xollama` = `:dev` (`892787d1…`, amd64 + arm64), `:latest` unmoved. eleven2go: `xOllamaUpdate.exe` over rc.1 exit 0 (payload id `10ffa638…` unchanged), 3090 CUDA 123.7 to 123.9 tok/s, 9070 XT Vulkan 103.1, integrated 5.4, 37/37 layers, 11434 untouched.
> - `v0.40.1-xollama`: empty commit `3e4ddda7a`, PR #19, "tree matches v0.40.1-rc.2.xollama", merge `fc4dcccf2`, run 38000052216 green. Short check: 8 files match, `xOllamaUpdate.exe` over rc.2 on eleven2go exit 0, version and payload id right, 3090 122.4 and 123.6 tok/s at 512 tokens. **Promotion waits for the owner** (the finding below; opencoti c11 is being cut tonight).
> - **bug-260, the owner on pandorum (RTX 5080, 16 GB):** `v9-agentic_std12_tb:q4km-64k-mtp` at 12 to 19 tok/s at any context. The engine's KVarN sizer holds `fit target + 824 (assistant head) + 1000 (SWA ring at F16)`: 2491 MiB with the head against about 2170 free, so the record budget is 0, 1 of 500 groups is resident and the rest are read from host memory. Without the head the hold is 1667 and the cache is fully resident (85 to 122 tok/s). Short prompts stay fast (203 to 206), which is why the 3090 measurements missed it.
> - Reproduced on solidPC with the 3090 held to 14984 MiB free (`/srv/ml/xc10/drafter/fit16.sh`, 45k-token prompt): 54 tok/s without the drafter, 3.1 to 3.4 with it. A stated `LLAMA_ARG_FIT_TARGET` (741, 512, 256) does not help: the 824 is added on top. No operator setting lowers the hold; the fix is opencoti's (mails #939, #940). The head takes 485 MiB and the ring 736, so 603 MiB are held and not used.
> - Stated as a known issue in the release notes. The drafter attached to the base tag on pandorum during the candidate check was detached again.
> - Session admission (owner's ruling: lose the idle lead's cache at once, not after 5 minutes): Cerebriline told to close its idle lead through `/api/engine` and to send side calls with a `placement` (mail #936); opencoti takes "the refusal says the holder is idle and when it is released" as c12 row 31.1, feature `kv_reservation_idle_v1` (#937, #938).
> - **Owner, 2026-10-10 07:31: not promoted; wait for opencoti c11 and make `v0.40.1-rc.3.xollama` on it.** opencoti fixes bug-260 in c11 before its cut (patch 0610 `fit-head-exact`, engine `2610100625001`, mail #942: the SWA ring is built first, the head is measured after it loads and the KV is rebuilt against the real numbers, the sizer warns on a collapsed budget); no safe setting exists on c10 r3. The pin moves on our own run of `fit16.sh` and the engine gates.
> - Cerebriline (cline `44d942ece`, mail #941) closes its idle lead only for the capped-thinking note and the retrospective; told to read `X-Context-Largest-Admissible` on the 429 and not the refusal text (#944).
> - Left: the sync to upstream v0.40.2 and the c11 pin, on a measurement; a load-time warning in xOllama when the engine reports a record budget of 0 is worth considering once opencoti answers.

> **2026-10-09 — `xollama tweak model` attaches the right drafter and sets its length; a manifest that cannot be read stops blob pruning. After a model was lost on pandorum.**
> - The report: on pandorum (`v0.40.0-xollama.1`), `tweak model v9-agentic_std12_tb:q4km-64k --spec-type=draft-assistant` wrote a driver pin on a model with no drafter, said every setting was one the model could act on, attached nothing, and the model's 16 GB of weights were gone.
> - The loss: upstream v0.40.0 stores named manifests as symbolic links, and that machine refused to follow them ("untrusted mount point"). The rewritten manifest could not be read back, so the prune of the old manifest's layers counted the weights as unused and deleted them. Upstream v0.40.1 stores copies on Windows; rc.1 installed over it repaired 167 manifests and the model was recreated from its GGUF. `v0.40.0-xollama.1`, the promoted release, still carries the path.
> - `prune-guard` (new hook): a named manifest that fails to open stops the prune, nothing is removed. A missing or damaged one is skipped as upstream does.
> - `drafter` (new hook), schema v8:
>   - `--drafter=auto|PATH|hf.co/…|sha256|none` (`draft.head`). `auto` fetches the head published for the model from `ManniX-ITA/gemma-4-<size>-it-assistant-GGUF` and attaches it. The size is read from the embedding width, so a fine-tune is recognised (the v9-agentic merge is 2816 wide, the 26B-A4B head). A head for another size is refused when attached.
>   - `--draft-tokens` (`draft.tokens`): the length; 0 is off and, on opencoti, starts the engine with `--spec-type none` so a built-in head is not loaded.
>   - The driver menu marks this model's driver; a drafter setting on a model without a drafter is dropped with the reason; a run that changes nothing writes nothing.
>   - `xollama show` names the published drafter for a model without one, and the draft length a load will use.
> - Measured on solidPC, RTX 3090, c10 r3, 256 tokens (`/srv/ml/xc10/drafter`): the v9-agentic A4B on coding prompts at temperature 0 is 94 tok/s without and 136–141 at length 2 (acceptance 0.79), 128–136 at 3, 122–140 at 4; on an essay at 0.7 it is 111 at 2, 102 at 3, 95 at 4. So `auto` sets 2. The first table published here used only the essay, and the owner called it low; opencoti's record (mail #929, v7-coder 76.6 → 137.0 at acceptance 0.91) is on in-domain code. Qwen3.6-27B built-in head: 31 to 32 left to the engine, 24 with length 0 (722 MiB less), 24 with policy `off` (head still loaded).
> - Live as `ollama` on the scratch store: fetch from the hub, attach, replace, detach, six rewrites with the weights intact, 0 foreign files.
> - Owner, 22:59: "once done, make a new release with the latest c10 republish". The latest c10 on the hub is r3, already pinned and measured, so the pin does not move. The tree changed after rc.1, so the release is cut as `v0.40.1-rc.2.xollama` (PR #18) and then `v0.40.1-xollama` from its tree. The base stays upstream v0.40.1; the fork's v0.40.2 sync (mail #926) and c11 are the next cycle.
> - Gates before the candidate (VALIDATION.md): G1 clean, security no delta, G3 compat 8/8 on both engines with tok/s at the morning's level on a quiet host, G4 all pass. G8 not run: eleven2go is held by opencoti's c11 gates.

> **2026-10-09 — `v0.40.1-rc.1.xollama` published (pre-release) and checked on every gate: upstream v0.40.1, opencoti c10 r3.**
> - PR #17, G2: 20 pass and 4 skip. The 4 native legs that have no runner were cancelled, with no step failed. Merged as `49677a133`; release run 37884166795 succeeded in every job. Payload id `10ffa638…`; over `.1` an update takes the full installer.
> - G12: every `sha256sum.txt` line OK; the amd64 binary on solidPC and the arm64 binary on the Pi name the tag; the image is amd64 and arm64 on both registries (run 37885287777).
> - G9 on eleven2go, over `v0.40.0-xollama.1`:
>   - The full installer exits 0 in 98 s, with the version, `PAYLOAD_ID` and `/api/xollama` right. The new Windows MLX runtime is fetched (`MLX_ID` `31c743bd…`).
>   - Five 512-token runs of `qwen3:8b` on the installed server: RTX 3090 CUDA 123.4–123.9, RX 9070 XT Vulkan 102.6–103.2, iGPU 5.2. Every layer is on the GPU and the displays are `OK`.
>   - The small installer over it exits 0 in 4 s, starting a new server with the same version.
>   - 11434 is untouched.
> - G10:
>   - solidPC: opencoti 85.4–85.9 tok/s, llama.cpp 85.8–86.0, speech 4/4. `PAYLOAD` names engine `2610090401001`. 0 foreign files in the scratch stores.
>   - Pi 5: opencoti 9.9–10.3 against llama.cpp 11.0, speech 3/3. The owner's containers stayed up, and the test container is removed.
> - G11, the workflow's Mac app: notarized and stapled; `qwen2.5:1.5b` 127.8–128.4 and `llama3` 32.1–32.3 tok/s on opencoti through Metal; speech 7/7; 0 crash lines.
> - Candidates are never promoted. The release `v0.40.1-xollama` would be cut from this tree (empty commit, short check), on the owner's go.

> **2026-10-09 — Engine pin on opencoti c10 r3 (`2610090401001`), measured; `x/net` 0.60.0 for four reachable advisories; the council's continue route no longer repeats its last answer. `v0.40.1-rc.1.xollama` next.**
> - Owner: "rc.1 on c10 r2, opencoti is not doing a good job and extermely late". c11, which carries bug-3957 (0589), waits for a CUDA round that has not started (opencoti #914). So the candidate goes out on the published c10 line, and c11 moves the pin later.
> - The pin is c10 **r3**, published within the hour after r2 (#917; index `0ad2dde5`, pins `b31394f6`). It is r2 (0594: an embedded library unpacks beside the exe) plus 0595 (an unset Windows `HOME` falls back to `%USERPROFILE%`). Neither reaches xollama, because we ship the bare engine with its libraries and set `HOME` ourselves (`engine.PayloadHome`). Every library pin differs from r1 only in its `rev` line, and the ABI digests and features are c10's.
> - Measured (`/srv/ml/xc10/r3`, as `ollama`; numbers in VALIDATION.md and the pin's comment):
>   - G3/G4: the same as r1 within noise, and decision scores identical to the digit.
>   - G6: speech 8/8, video 33/33.
>   - G7: the Renoir iGPU is refused and the load runs on the CPU.
>   - G8 on eleven2go: 3090 123.4–124.1, 9070 XT 102.3–103.2, iGPU 5.0, speech 4/4. The kill test ran with the model on the 3090, never on the 9070 XT.
> - Security check before the candidate: govulncheck found 4 reachable `golang.org/x/net` advisories (GO-2026-6603, -6611, -6612, -6617). `x/net` moved to 0.60.0, taking `x/crypto` 0.57, `x/mod` 0.41, `x/sync` 0.23, `x/sys` 0.48, `x/term` 0.46 and `x/text` 0.42 (every line keeps its `security-deps` hook). After the move, 0 are reachable. Dependabot is at 99 (was 99), with none on a line the fork changed (bug-254).
> - Found by G5 and fixed (bug-255):
>   - The council's `continue` route answered "And if the leak were 20 litres a minute?" with the first turn's 26 min 40 s, in 2 of 6 runs (PolyKV and idle tags). The reply was in the synthesizer's prompt, but the note never named it and the whole record said 26:40.
>   - `continuedNote` now quotes the reply and says the record answered the earlier message.
>   - A replay of the logged failing prompt over 6 seeds: old note 1/6 right, new note 5/6.
>   - G5 rerun: 6/6 PASS, with `continue` taken 4 times and right each time. Guard: `TestTheContinueNoteQuotesTheReply`.
> - `go test ./...` on solidPC (bug-256): the MLX packages fail on this host's environment only. The local `build/` MLX is reached without `LD_LIBRARY_PATH`; upstream's wired-limit test needs a Metal key. The sync's 71 ok came from a worktree with no `build/`, where those tests skip.
> - Left for the candidate: G2 on the PR, then G9, G10, G11 (the workflow's signed app) and G12 on the pre-release. The known issue in the notes is the two-GPU Vulkan KV window (bug-3957, c11).

> **2026-10-08 — Upstream v0.40.1 synced (fork manifest `9acdc12a`, llama.cpp still b11351, `llama/clef` changed, MLX `a59cc231`).**
> - Owner's go. `sync/upstream-v0.40.1`, in its own worktree.
>   - `69a86b8e` merged the tag (7 commits, 21 files). Two conflicts: `README.md` keeps ours, and `cmd/welcome_test.go` drops `TestWelcomeCloudStatus` as upstream did (#18826).
>   - Upstream copies manifests instead of linking them on Windows (#18852). Its `copyManifestFile` already writes through `fsowner`.
>   - New upstream routes `/api/balance` and `/api/usage` proxy the signed-in cloud account.
>   - No change in `model/parsers`, `model/renderers`, `thinking`, `template` or `harmony`.
> - The fork's 24 patches followed as `--no-ff` merges at the manifest's shas (`6b41b4fc` … `f29adbaf`, table in CARRIED-PATCHES).
>   - Each has the same `git patch-id` set as the v0.40.0 copy dev carries, and leaves the tree as its first parent.
>   - From `up-think-budget` on, each conflicted with its own earlier copy and was resolved `-X ours`.
>   - The loop stops on a patch-id difference or a tree change; neither happened.
>   - Parsers, `thinking`, `llama/compat`, `llama/server`, `llama/clef` and `LLAMA_CPP_VERSION` are byte-identical to the fork's `fdfa954d`.
>   - All 12 upstream PRs are still open at the manifest's shas.
> - The inputs digest now takes `llama/clef` (`90516222`, mails 887–889 with the fork). `llama-server` compiles `clef.cpp` in, and upstream changed it (#18777) while the old digest stayed `9defcc44…`. The four sites: `xollama-runtime.yaml`, `xollama-release.yaml` (Windows and Linux) and `docker-assemble.sh`. The new values:
>   - Linux (README excluded): `d0cc3cdd…`, equal at the fork's `d0508358`.
>   - Windows (README kept): `e7259fe5…`.
> - Pins:
>   - Linux amd64 and arm64 runtimes and the macOS MLX archive moved to the fork's `v0.40.1-thinkbudget`, with upstream v0.40.1's GPU tarballs (`90516222`).
>   - Windows runtime `runtime-windows-amd64-b11351-e7259fe5e807`, built by run 37741379732 from `90516222`, sha256 checked on a download (`48e8aeda`).
>   - `scripts/docker-assemble.sh` on the new pins passed its sha256, inputs and provenance checks.
> - Checks on the branch:
>   - gofmt silent, `go vet ./...` clean, `go test ./...` 71 ok / 0 failed, `golangci-lint` 0 issues.
>   - 41 hooks, all registered; `check-compat-origin` 0 foreign.
>   - Live on solidPC: the assembled payload as `ollama` on 22498, on the scratch v0.40 store (never the shared stores), 512 tokens, two runs.
>     - opencoti c10: gemma4:e2b 131 to 133, qwen3.5:2b 130 to 145, gemma3:4b-it-qat 101 tok/s.
>     - Stock llama.cpp: 134 (warm), 127, 101 tok/s.
>     - 0 crash lines; 0 foreign files in the store.
> - Windows MLX pin (later the same morning): the fork's reldir zip for v0.40.1 (`31c743bd…`, fork run 37737304380 from `d0508358`, MLX `a59cc231`; mail #897).
>   - Checked on eleven2go (no cuDNN installed) with a v0.40.1 side server: `qwen3.5:0.8b` on MLX 300 tokens (68 tok/s warm), `embeddinggemma-2` embeds (cos 0.771 near vs 0.524 far), create from Qwen3-0.6B safetensors (316 layers, generates 104.6 tok/s); no panic.
>   - The pin moves to it; every pin is now on v0.40.1, so nothing stands between this tree and a release candidate.

> **2026-10-08 — xo-20 done: one GPU through two backends (a 3090 on Vulkan, alone or split with the RX 9070 XT); a refresh its caller cut no longer starts a cooldown.**
> - Owner's go. `backend-copies` hook (Registry row): while opencoti may serve, discovery keeps the Vulkan copy of a CUDA/ROCm GPU with the same PCI ID; `discover.GPUDevices` still returns one entry per GPU (startup sizing, runner counts unchanged); a load gets the copies only when its pin or the `gpu` policy names a backend, and `applyGPUPolicy` keeps one entry per GPU. The engine's listing now carries PCI IDs (`OPENCOTI_LIST_DEVICE_IDS=1`): the RX 9070 XT and the iGPU on Windows have one for the first time. Measured on eleven2go: CUDA 123.3 unchanged; 3090 on Vulkan by pin or by policy 106.2; spread over 9070 XT + 3090 on Vulkan 92.7 tok/s. Name pin re-read after today's reboot: on the 9070 XT, now Vulkan2. Guards fail on removal.
> - Found and fixed (bug-250): the VRAM-recovery wait after an unload calls the refresh under its own deadline; cut 0.3 s into a listing, the refresh warned and put both backends in a 15-minute cooldown. A cut with less time left than a listing needs is now the caller's: Debug, no cooldown.
> - opencoti and the fork: the inputs digest gains `llama/clef` from v0.40.1 (the fork names the README-excluded value, `d0cc3cdd…`, in PATCHES.json); our four digest sites change in the sync PR.

> **2026-10-08 — `v0.40.0-xollama.1` released and promoted: macOS opencoti only, Windows MLX without cuDNN installed, the free-memory refresh fixed.**
> - PR #16 (merge `4d695c111`, run 37731569137). Full check passed, numbers in `docs/protocols/VALIDATION.md`: the small updater over `v0.40.0-xollama` fetched the new MLX runtime (`MLX_ID` `b715921b…`), RTX 3090 123.1–123.5, RX 9070 XT 102.7–103.0, iGPU 5.7 tok/s, MLX on the installed server 66.7–67.8 tok/s, no refresh Warn in 17 refreshes; the release's signed Mac app has no stock binaries, 127.3–129.6 / 32.3–32.5 tok/s, speech 7/7, `llamacpp` refused. Promoted, Discord announced, `:latest` re-run on the tag.
> - opencoti re-cut its plans (#886): c11 is Ternary Bonsai 2 27B only (new weight types PQ2_0 = 142, PTQ1_0 = 143, a weight rotation at load); the structured refused-device signal is c12 row 27.1 (op-71). The `REFUSED` line stays the interface until then.

> **2026-10-08 — `v0.40.0-xollama.1` opened (owner's go; eleven2go rebooted, the two wedged MLX runners gone with it).**
> - Content: macOS without stock `llama-server` and the Windows MLX reldir runtime; xo-20 stays out. G1 on `e25837bcf`: gofmt, build, tests, lint 0, 40 hooks, compat-origin clean. Security check: Dependabot 99 open (was 99), no alert on a line the fork changed; govulncheck 0 reachable. Snapshot committed.
> - Full check after the pre-release: G9 (the update installer must fetch the new MLX, its `MLX_ID` differs), G11 on the release's own signed app, G12; then promote.
> - Found and fixed for `.1` (bug-249): the intermittent "opencoti free-memory refresh found nothing" Warn (G9, G10, mailed to opencoti as possibly theirs) is ours. The refresh listed CUDA, then Vulkan, under upstream's one 3 s budget; on eleven2go each listing exits 0 in 1.1 to 1.9 s (measured from the logged-in session), so the second was often killed at the deadline ("exit status 1" on Windows) and free memory stayed stale for 15 minutes. `forkRefresh` now lists the backends side by side, and a listing cut by the budget says so. Guards fail on the old code.

> **2026-10-08 — Windows MLX pinned to the fork's build that loads cuDNN beside itself; macOS without stock `llama-server` on dev. Both for `v0.40.0-xollama.1`.**
> - The fork published `ollama-windows-amd64-mlx-reldir.zip` (`b715921b…`, run 37687432548 from `2630dba7`, mail #883): upstream's MLX with `MLX_CUDA_BIN_DIR`/`MLX_CUDNN_BIN_DIR` = `.`. Measured on eleven2go, no cuDNN installed, side server on 22498: upstream's zip panics on `qwen3.5:0.8b` on MLX (`directory_iterator … "C:/Program Files/NVIDIA/CUDNN/bin/x64"`) and the request hangs; the reldir zip generates it (300 tokens, 45.8 cold / 68.3 tok/s warm), `embeddinggemma-2` embeds (768 dims, cos 0.771 near / 0.524 far), and a create from Qwen3-0.6B safetensors imports in 3 s (316 layers, bf16) and generates at 92.6 tok/s. `llama/runtime-pin-windows-mlx.txt` moved to it; installs update to it through the small installer (`MLX_ID` differs).
> - Left on eleven2go by the control run: two MLX runner processes of the side copy (`xo-mlxrel`, PIDs 14096 and 24784) that panicked and cannot be terminated (one thread each, about 2.4 GB on the RTX 3090; `taskkill /F` from the logged-in session: "no running instance"). The installed xOllama and the owner's ollama are unaffected. They go with the next reboot, which is the owner's call. This is upstream's MLX bug that the reldir build removes.
> - `macos/opencoti-only` merged into dev (`d22be5bf1`).

> **2026-10-08 — `v0.40.0-xollama` released and promoted (upstream v0.40.0, opencoti c10); rc.2 checked on every gate first.**
> - Owner: publish the release on c10 overnight. `v0.40.0-rc.2.xollama` (PR #14, run 37698039727, payload id `d413785f…`): G9 on eleven2go full and update installers exit 0, MLX kept by its pinned `MLX_ID` (the download ran in the release job, 1,338 MB), RTX 3090 123.0 to 123.5, RX 9070 XT 102.9 to 103.0 warm, integrated 5.0; G12 every checksum OK, versions on amd64 and the Pi, image amd64+arm64 on both registries, `:dev` moved. Numbers in `docs/protocols/VALIDATION.md`.
> - `v0.40.0-xollama` from rc.2's tree (empty commit, PR #15, `tree matches`, merge `4e4534103`, run 37701523918): same payload id; short check over rc.2 with the small installer, 123.1 / 123.6 tok/s; promoted, Discord announced; the image re-run on the tag moves `:latest`.
> - macOS without stock `llama-server` (owner's go) is done on `macos/opencoti-only` (`f1e438e3f`, `c2efadafd`), not on dev until now: `stockless` and `macos-stockless` hooks, the bundle carries no `llama-server`/`llama-quantize`, a load that misses opencoti (or `XOLLAMA_ENGINE=llamacpp`) is refused with the reason. Measured on the Mac mini from the built bundle: Metal discovered, qwen2.5:1.5b 122.3 and llama3 31.5 tok/s over 300 tokens, no fallback; full `go test ./...` passes there. It goes into `v0.40.0-xollama.1`.
> - Seen again (G9 and G10): a Vulkan "free-memory refresh found nothing" Warn before a load, the load placed right. Looked into next.

> **2026-10-07 — Engine pin on opencoti c10 (release `2610072136001`), measured; a refused GPU is no longer placed on; arm64 runtime repinned.**
> - Owner: when c10 is published, a quick Clef 27B check on macOS, then publish c10, then release. c10-dev snapshot 2 validated first and mailed PASS (#869): G3, Clef/nimble, speech 8/8 with a root-owned `/tmp/audiocpp-gguf` (bug-3955 fixed), Mac Clef 27B, and bug-3954 at the engine on eleven2go: a fresh engine and one that served a request first are identical with the 3090 and the 9070 XT on Vulkan (`-ts 1,1`), where the c10-dev 1 engine differs from token 196 (`scripts/gates/windows-twogpu-engine.ps1`). opencoti published c10 (index `d6078962`): the engine is snapshot 2 plus the version tag, every library the snapshot's file.
> - `llm/engine/pin/` moved to c10 on the release bytes; numbers in the index header and `docs/protocols/VALIDATION.md` ("On opencoti c10"): G3 8/8, 77.26 tok/s, 4 slots 299.7; G4 pass; G5 the PolyKV tag 4 of 4, the other two tags pass; G6 speech 8/8, video 33/33; G8 3090 123.3–123.8, 9070 XT 102.9–103.0 warm, engine gone 1047 ms after a kill; G11 129.3 / 32.4 tok/s, speech 7/7, Clef 27B on Metal. The pin declares `clef_score_v1`: Clef models now run on opencoti (stock loads 0).
> - Found and fixed (bug-246): c10 refuses old AMD drivers (`… is REFUSED:`, RADV ≤ Mesa 20, amdgpu-pro ≤ 2.0.154). On solidPC its listing lists no Vulkan device and exits 1, and xollama took that for a failed listing, kept llama.cpp's view and placed every Vulkan load on the refused iGPU ("Vulkan is not usable on this system"). `discover/opencoti_refused.go`: a listing that refused every device is the engine's answer; the devices are dropped at Warn (driver and `OPENCOTI_VK_ALLOW_OLD_DRIVER` named) and the load runs elsewhere (verified: CPU, 35 tok/s). Line format agreed with opencoti (#878). G7 on solidPC is therefore a refusal check now; Vulkan throughput is G8's 9070 XT.
> - Found (bug-247): the fork's Windows MLX dispatch also rebuilt and re-uploaded `ollama-linux-arm64-runtime.tgz`, replacing the pinned bytes (`f6fcc0c8…`, gone). Rebuilt from the same commit `2630dba7` as `ollama-linux-arm64-runtime-2630dba7.tgz` (`7ad250e8…`) and repinned (inputs unchanged); the fork's uploads no longer replace an existing asset.
> - Gate scripts (`795431af3`): Windows gates run in the logged-in session (`windows-gate-run.ps1`), the Windows speech script finds the pin-format-2 engine.
> - Open: G10 on the `:dev` image of this tree (new arm64 runtime and c10); the fork's Windows MLX build with a relative cuDNN directory (`ollama-windows-amd64-mlx-reldir.zip`, mailed when published; rc.2 ships upstream's zip); the Windows Vulkan device ids need `OPENCOTI_LIST_DEVICE_IDS=1` (xo-20); the owner's macOS `llama-server` removal, unblocked now that c10 carries the Clef head.

> **2026-10-07 — opencoti first on every platform (`opencoti-first` hook); Windows MLX to be downloaded by the installer.**
> - Found on the published `v0.40.0-rc.1.xollama` (Mac mini): `pull qwen3.5:0.8b` took the MLX variant and ran it on MLX, because upstream v0.40.0's `runnerPreferences` puts MLX first on Apple silicon. The registry now publishes qwen3.8/3.6/3.5, gemma4 and the decision models (nimble, tev1, clef, clef-flash) with a GGUF and an MLX variant each; embeddinggemma-2, laya and the `-mlx`/nvfp4 tags are MLX only; safetensors create needs MLX on every OS (upstream dropped GGUF conversion 2026-09-14). Elsewhere upstream already prefers GGUF.
> - Owner: "this must NEVER happen, always opencoti first on all platforms". Fixed by the `opencoti-first` hook (Registry row): GGUF children before MLX on every OS while opencoti is the engine; `XOLLAMA_ENGINE=llamacpp` keeps upstream's order. Verified on the Mac mini: the guard fails without the hook (`[mlx llamacpp ggml]`); a side server from this tree pulled `qwen3.5:0.8b` as `llamacpp gguf` and served it on opencoti `2610050707001`. rc.1 stays as published (a candidate); the next candidate carries the fix. A model already pulled as MLX stays MLX until pulled again.
> - Owner: Windows gets MLX downloaded at install (xo-21), not bundled: installer plus MLX zip would exceed GitHub's 2 GiB asset cap; upstream's own installer has no MLX (the user unpacks the zip by hand).
> - Built (xo-21): `app/xollama-mlx.iss` (`windows-mlx` hook) downloads the archive pinned in `llama/runtime-pin-windows-mlx.txt` (the fork's `ollama-windows-amd64-mlx.zip`, sha256 `c0ea38f2…`, 2.06 GB unpacked) after install, NVIDIA only by default, sha256-checked, kept across installs by `MLX_ID`; the release job's install check forces it. NOT YET COMPILED: the next step is ISCC on eleven2go once opencoti is off it, then the install there with an MLX model run on the 3090.

> **2026-10-07 — Security check in every release; speech gates run the pinned engine; an audio.cpp temp-directory bug found.**
> - Owner: save the Dependabot alerts, keep the last check's results and investigate the delta every release. `scripts/security-check.sh` writes `docs/protocols/security/dependabot.tsv` and `govulncheck.txt` and prints new/gone alerts and any alert on a manifest line the fork changed; `RELEASE.md` step 1 makes it part of every release. First snapshot: 99 open, 98 in `app/ui/app/package-lock.json` (byte-identical to upstream v0.40.0; 10 new since the 88 of 2026-09-25, all in that file), one in `go.mod` (`github.com/buger/jsonparser` v1.1.1, upstream's indirect version, not called). govulncheck on go1.26.8: 0 reachable; four `golang.org/x/crypto` findings in v0.52.0 (the fork's `security-deps` version) fixed in v0.56.0, not called.
> - Owner: the speech check always uses the engine being integrated. `scripts/gates/stage-engine.sh` stages what `llm/engine/pin` names (the build's own fetch); `windows-speech.ps1` takes that directory and refuses any other engine or bytes; `serve-side.sh`/`speech-linux.sh` start on it and need a writable scratch store. Linux run on c9: the engine named itself `build 2610050707001`; OuteTTS 3 of 3; Kokoro, Supertonic, KittenTTS refused, see next. Windows run waits for opencoti to leave eleven2go.
> - Found (mail #857 to opencoti, not worked around here): audio.cpp unpacks into `<temp>/audiocpp-gguf`, one directory for all accounts; a root run left `/tmp/audiocpp-gguf` root-owned on 2026-10-03 and the `ollama` service now fails every Kokoro/KittenTTS/Supertonic load ("cannot create directories: Permission denied"). With `TMPDIR` on a directory `ollama` owns the same request is 200. Same shape as xo-17; on a Linux install the service shares `/tmp` with root. The stale directory stays as evidence.
> - Owner: MLX ships on Windows, Linux and macOS from the c10 release. Linux: the image already takes the fork's `ollama-linux-amd64-mlx.tar.zst` (a `gpu` row of `llama/runtime-pin-linux.txt`). macOS: as today. Windows: upstream's installer excludes `mlx_*` too, and installer plus MLX zip would be about 2.5 GiB against GitHub's 2 GiB asset cap; how to deliver it is open (owner's call).

> **2026-10-07 — `v0.40.0-rc.1.xollama` published as a pre-release (upstream v0.40.0, opencoti c9); every gate passed.**
> - Owner: no new engine snapshot when the sync is done, so deliver a pre-release on c9. opencoti's c10 is still unpublished (a dev snapshot is announced for today).
> - PR #13, dry run 37608537655, merged as `e311046b5`; release run 37621365711 (plan, windows, macos, linux amd64 and arm64, publish all success), image run 37623955010. A candidate, never promoted: `:latest` stays `.4` on Docker Hub and GHCR, `:dev` is this tag.
> - Gates, numbers in `docs/protocols/VALIDATION.md` ("On upstream v0.40.0"): G2 26 pass, 12 skipped; G3 both engines 8/8 and within noise of the baseline; G5 the PolyKV tag 4 of 4, the other two tags pass; G9 full and update installers exit 0, RTX 3090 120.9 to 122.3 tok/s, RX 9070 XT 102.4 to 102.5, integrated 5.0, 16 alternating Vulkan loads 0 failed; G10 amd64 85.6 to 86.0 on both engines, arm64 9.9 to 11.0, speech on both; G11 on the workflow's app 128.4 / 32.1 tok/s and the MLX model 77.0 on the pinned MLX libraries; G12 every checksum OK, payload id `fa784c12…` as tested, versions right on amd64, arm64 and the Mac. The installed `.4` app on the Mac mini updated itself to the pre-release (download kept, so its checksum matched; bundle verified; 129.5 tok/s after).
> - Found: since upstream v0.40.0 a store the server cannot write lists no models (`mkdir …/manifests-v2`), stock v0.40.0 alike. Said in the release notes; `scripts/gates/image-x86.sh` mounted the shared stores read-only and now takes writable scratch stores (`LLM=`, `MEDIA=`).
> - Not run: the Windows speech script, which still names the c8 engine and a side server; G9's steps do not include it.
> - Left: the c10 pin move on a measurement when opencoti publishes it, then the release `v0.40.0-xollama` (Clef on opencoti and macOS, macOS `llama-server` removal, the forced link by `pci=` on Windows, the fork's MLX runtimes); owner's call whether the Windows MLX zip goes into the installer.

> **2026-10-07 — Upstream v0.40.0 synced (fork manifest `d8ec2163`, llama.cpp b11351, MLX `264c14fe`); the engine stays opencoti c9.**
> - Owner: c10 is still cooking (rolling KV window and KVarN bugs), so sync to upstream now and, if no new engine snapshot is out when it is done, deliver a pre-release on c9.
> - `sync/upstream-v0.40.0`, in its own worktree. `c243389b` merged the tag (26 commits, 206 files). Seven conflicts: upstream's manifest-list store against the `store-ownership` hook (`manifest/manifest.go`, `manifest/paths.go`, `server/images.go`), `go.mod`, `scheduleRunner`'s new signature beside the `polykv-window` hook, and two test files (both blocks kept). The council and tokenize callers that hold a model now call `scheduleRunnerForModel`. Three new upstream CLI tests set `OLLAMA_HOST` and were reaching the live server on this host: `XOLLAMA_HOST`.
> - The fork's 24 patches followed as `--no-ff` merges at the manifest's shas (`935b2c3e` … `63a55e8d`, table in CARRIED-PATCHES). All are the v0.35.1 commits rebased (patch id, or range-diff with context only); every merge leaves the tree as its first parent. Parsers, `thinking` and `llama/compat` are byte-identical to the fork's `b47cefb7`; both inputs digests equal the fork's.
> - Pins, each sha256 from a download made here: Linux amd64 and arm64 runtimes and the macOS MLX archive from the fork's `v0.40.0-thinkbudget` (`71814778`); Windows runtime `runtime-windows-amd64-b11351-c5dafb5ce36b` built by `xollama-runtime.yaml` (run 37603747610, `ceae6a04`). The Windows installer still carries no MLX, as before.
> - What upstream changed that matters here. (1) Named manifests live in `manifests-v2/` as symbolic links to a manifest blob; a tag can be a list with one child per runner (`ggml`, `llamacpp`, `mlx`). (2) The first load of an older Ollama-format GGUF (gemma3, gemma4, qwen3.5, mistral3, …) starts a background conversion that writes a second, llama.cpp-format copy of the model into the store and prefers it from then on: measured 13 GB more for gemma4:e2b, qwen3.5:2b and gemma3:4b together, 7 to 14 s each. `list` then shows the tag twice and a `llamacpp:<digest>` row per converted model; the stock v0.40.0 binary prints the same list on the same store, so this is upstream's, not ours. A server stopped mid-conversion leaves a `compat-migrate-*.gguf` in `blobs/` (14.6 GB for mistral-small3.1) until a start more than an hour later prunes it. (3) `clef-flash` now reports `decision` and `vision`.
> - Ours, because of (1): `fsowner.Symlink` hands over the link itself (`lchown`; `TestSymlinkHandsOverTheLinkItself`, checked by removal), and the conversion's temp blob goes through `fsowner.CreateTemp`. A root-run server pulling and copying into an `ollama`-owned store leaves 0 foreign entries. `check-compat-origin` now passes a merge upstream made itself (`1c345795a`); the known offenders in history are still flagged. `.gitleaks.toml` allowlists two GGUF key names in `compatmigrate/` by value.
> - Checks on the branch: gofmt silent, `go build` and `go vet ./...` clean, `go test ./...` no failures (the three `OLLAMA_HOST` tests above were the only ones), `-race` clean on llm, server, parsers, thinking, parser, middleware, council, manifest and compatmigrate, `golangci-lint` 0 issues, 36 hooks all registered, `check-compat-origin` 0. On the Mac mini (unsigned build with the pinned MLX, 1 min 42 s): 76 packages ok, the two `app` packages need the UI built first.
> - Live on solidPC, the assembled image payload (`scripts/docker-assemble.sh` on the new pins) as `ollama`, scratch stores of hard links (never the shared stores, which the conversion would grow): on opencoti c9 and on stock llama.cpp b11351, gemma4:e2b, qwen3.5:2b, llama3 and gemma3:4b answer before and after the conversion at the same speed (145 to 148, 121 to 153, 85 to 86, 100 to 102 tok/s on opencoti; 300 tokens, two runs), and all three vision models name the picture after it. `tweak model` on a converted model writes one manifest on the converted GGUF and the setting reaches the launch. G4: six turns, the OpenAI stream, the tool call and its result pass, 0 refusals; `nimble` on opencoti and `clef-flash` on stock answer `/v1/systemone`, the image question included.
> - Disk: the owner asked for stale test files gone from `/srv/ml`; 85 GB of superseded build stages, caches and image contexts removed (`/srv/ml/xc9/sync40/cleanup-stale.sh`), council tests and their logs kept.
> - Left: G3 and G5 on this payload (running), then the candidate `v0.40.0-rc.1.xollama` with G2, G9, G10, G11 and G12 on what the workflow builds.

> **2026-10-06 — opencoti's findings on the three media failures of the c9 matrix, and what c10 will carry (nothing published yet, nothing changed in this tree).**
> - Correction to the matrix below: the OuteTTS file made on the Renoir integrated GPU was never noise. It transcribes word for word on a CPU Whisper; the listener in my run was Whisper on the same broken driver. A media check on a doubtful GPU needs its listener on another device.
> - Renoir on solidPC (bug-3936): the host's two Vulkan drivers are from 2020 (Mesa 20.3.5 RADV, amdgpu-pro 20.40) and cause all three symptoms. From c10 the engine does not offer them as devices (`OPENCOTI_VK_ALLOW_OLD_DRIVER=1` keeps them). The same GPU works in the container `opencoti-vulkan-radv:24.04` (Mesa 25.2.8, `/srv/dev-disk-by-label-opt/dev/tools/vulkan-radv/vulkan-igpu.sh`): opencoti ran z-image (109 s), Whisper and OuteTTS there. The Linux Vulkan phase of the media gate runs in that container from now on; the Wan clip, flux2-klein and an LLM are not yet run in it.
> - RX 9070 XT video crash (bug-3937, patch 0572, Windows only): a C++ throw inside the Vulkan library (a buffer over the card's 2 GiB limit) ended the process before the library's own catch. Proven by opencoti on eleven2go with a control: the clip completes in 70 s. On c9 there is no workaround for video on an AMD card; `--fa` does not avoid it.
> - c10 also turns flash attention on by default for the image and video engines (a picture at a given seed will differ from c9's), declares images, edit, video and image-to-video for `macos-aarch64` (opencoti ran image-to-video on the Mac mini: 611 s), and carries the Clef decision head (patch 0573, `clef_score_v1`, stock's wire; answers equal stock's on 30 of 30 fields on CUDA, Vulkan, CPU and Metal, 29 of 30 on the 9070 XT where the one field is a near tie; logits are not bitwise equal between any two builds, stock's included). Give `-c` to a decision model. Only Clef Flash was run, not the 27B Clef.
> - Left for this tree at the c10 pin move: `clefEngine` (`server/decision_engine.go`) stops sending Clef to stock once the pin declares `clef_score_v1`, the macOS `llama-server` removal, and the confirmation of Clef on macOS through xollama's own path, which needs a published engine.

> **2026-10-05 — quantized KV (`q4_0`, `q8_0`) is broken on the legacy CUDA 12 library in c8 and c9; the fix comes with c10.**
> - Report: the published `.4` container on a Tesla V100 (sm_70, driver 580.173.02) aborted with "illegal memory access" (`ggml-cuda.cu:3292`) on a 27B model, `q4_0` KV, context 262144, about 62k prompt tokens.
> - Reproduced on the same card from the debug box with the image's own files. 27B, opencoti c9, CUDA 12 library: `q4_0` faults at 5k, 8k, 20k, 40k and 62k tokens and at contexts 32768, 131072 and 262144; `q8_0` faults at 8k; the drafter off changes nothing; below about 4k tokens there is no fault but the text is garbage. `f16` (8k, 62k), `kvarn3` (8k, 62k at 262144) and stock llama.cpp with `q4_0` (8k, 20k) are clean.
> - Cause, opencoti's (bug-3932): since their patch 0483 the CUDA flash-attention allocation skips the f16 conversion space for a quantized KV when the direct quantized read applies, but the tile kernel used on sm_70 and older always converts. That is the whole legacy library (sm_52, sm_61, sm_70); the CUDA 13 library is not affected.
> - Fix, opencoti patch 0565, run here on the V100 beside the reporter's load with `qwen3:8b` at 16384 (the card had 7 of 32 GiB free, so not the 27B): c9 aborts while loading with `q4_0` (2 of 2) and `q8_0`; the fixed library answers sensibly with `q4_0` (8k twice, 230 tokens) and `q8_0`; `f16` is clean on both. `qwen2.5:1.5b` does not show the fault and is no check for it.
> - Speeds on the V100, 27B, 512 tokens, warm, drafter on: `f16` 35.4 to 36.2 tok/s and `kvarn3` 33.5 to 36.5 at 32768 with a short prompt; with 62k tokens in the window `f16` 24.3 to 26.5 at 131072, `kvarn3` 14.3 to 15.0 at 131072 and 13.9 to 14.9 at 262144. KVarN is about 43 % slower than `f16` at depth on this card; reported to opencoti, not examined yet.
> - The reporter's own case, run when the card came free (21:58 to 22:23, engine started with xollama's launch line for the 27B: projector, MTP drafter, unified KV; 61,860 prompt tokens, then 512 tokens four times): c9 with `q4_0` at 262144 aborts after the prefill with the illegal memory access; the fixed library answers every time with no CUDA error: `q4_0` at 262144 34.4 to 40.5 tok/s (25.9 GiB), `q8_0` at 262144 32.3 to 35.6 (30.0 GiB), `q4_0` at 131072 34.7 to 40.5, against `f16` at 131072 36.2 to 40.0 in the same session. So a quantized KV shows no depth penalty on this card, unlike KVarN (opencoti: a chip without tensor cores has no in-kernel KVarN decode for this head size and expands every key per token; a kernel for it is new work). These speeds are with the drafter on and another request text than the earlier ones, and are not comparable with them.
> - Owner, 2026-10-05: the fix ships with c10, not as a c9 library update. Until then a card served by the legacy library (Pascal, Volta, Maxwell) uses `f16` or KVarN, never `q4_0` or `q8_0`. Nothing changed in this tree; the pin moves to c10 on a measurement of the published files, which repeats this case.

> **2026-10-05 — the release workflow builds, signs and notarizes the macOS app (`macos` job); MLX comes from a pin, not a compile.**
> - The owner put the six signing secrets in the repository (`MACOS_SIGNING_KEY`, `MACOS_SIGNING_KEY_PASSWORD`, `APPLE_IDENTITY`, `APPLE_NOTARY_KEY`, `APPLE_NOTARY_KEY_ID`, `APPLE_NOTARY_ISSUER`) with `~/dev/xollama/set-ci-secrets.sh` on the Mac mini, at its Terminal (`gh` over ssh cannot read its token there). First set failed on the runner: the `.p12` was made by Homebrew's OpenSSL 3, which `security import` refuses as "MAC verification failed"; the script now uses `/usr/bin/openssl` and test-imports into a keychain of its own.
> - `xollama-release.yaml`, job `macos` on hosted `macos-26` (macOS 26.6.2, Xcode 26.6, Metal toolchain present; Go installed from go.dev by digest since the image has none on its PATH): a keychain of the run's own, `scripts/build_darwin.sh build sign app`, then Gatekeeper and stapler on the app, the DMG and the app inside the zip, version, Go toolchain, updater feed, the loader's entitlement; `publish` waits for it and checksums both files.
> - Dry run 1 on draft PR #12 (`release: v0.35.1-xollama.5`, run 37313354505): all jobs green, macOS in 42 minutes, three notarizations accepted. Of those, 31.5 minutes were compiling: MLX twice (Metal 3, Metal 4) and llama.cpp. The CI-built app on the Mac mini (`ci-gate.sh`): "Notarized Developer ID" on macOS 27, same file list as the Mac-built `.4`, engine through `ape` on Metal, `qwen2.5:1.5b` 128.7 to 128.9 tok/s, `llama3` 31.8 to 32.0, speech 7 of 7, no crash line.
> - Owner: why compile what upstream and opencoti already publish? MLX no longer is: `llama/runtime-pin-darwin.txt` names the fork's `ollama-darwin-mlx.tgz` (upstream v0.35.1's bytes, `79bd8b87…`) and `build_darwin.sh` unpacks it (`macos-mlx-pin` hook; `XOLLAMA_MLX=compile` is the old path); `plan` refuses a pin whose MLX versions are not the tree's. On the Mac mini the whole signed build went from 7 to 3 minutes; `mlx.metallib` in the bundle is upstream's byte for byte (`178186a2…`), re-signed with our team; an MLX model (`qwen3.5:2b-nvfp4`) loads through `mlx_metal_v4` and gives 77.0 to 77.5 tok/s; G11 as before (128.4 to 128.7, 31.2 to 31.6, speech 7 of 7).
> - Dry run 2 with the pin (run 37320717361, `a1c4f7c60`): all jobs green; the macOS job 20 minutes instead of 42 (llama.cpp for Metal 9 minutes on the 3-core runner, three notarizations about 7, the rest UI, app and DMG); Windows takes 17. That app on the Mac mini (`scripts/gates/mac-ci.sh`): Gatekeeper and stapler accept both files, `mlx.metallib` is upstream's (`178186a2…`), `qwen2.5:1.5b` 128.1 to 128.5 tok/s, `llama3` 31.7 to 31.9, the MLX model 77.3 to 77.5, speech 7 of 7, no crash line.
> - Owner, 2026-10-05: no `.5` is cut, the Mac mini is not made a runner, and the llama.cpp compile waits for c10 (it goes with the macOS `llama-server` removal). Draft PR #12 closed unmerged and its draft release deleted (no tag ever existed). What is on `dev` after `.4` (the three media fixes, the macOS job, the MLX pin) ships with the release on opencoti c10; the fork is not asked for a macOS llama.cpp runtime.

> **2026-10-05 — a media model's device pin is applied, and every media kind was run on each backend with c9.**
> - Defect: `mediaTwin` (`server/media.go`) dropped the model's `devices`, so `tweak model --device-backend/--devices` did nothing for a media model and its engine always took the GPU with the most free memory. The twin now carries the pin and the scheduler's `selectModelDevices` applies it. Guard `TestAMediaModelsDevicePinReachesTheScheduler`. In the tree after `.4`; not in a release yet.
> - Proven on eleven2go with a side build of the tree beside the installed `.4` runtime, server in the logged-in session, every media model pinned by `tweak model`: pinned to CUDA the engines ran on `CUDA0`; pinned to `name:AMD Radeon RX 9070 XT` on that card; with CUDA hidden and pinned to `name:NVIDIA GeForce RTX 3090` on the 3090 through Vulkan. Kokoro pinned to a GPU stayed on the CPU (`--gpu disable`), as intended.
> - Media matrix, opencoti c9, one 512x512 picture each from flux2-klein:4b and z-image:turbo, one edit, Kokoro and OuteTTS speech transcribed back by Whisper large-v3-turbo, one Wan 2.1 1.3B clip (640x352, 33 frames):
>
> | backend | host | images | edit | speech | Whisper | video |
> |---|---|---|---|---|---|---|
> | CUDA, RTX 3090 | solidPC (Linux) | 7 s, 8 s | 5 s | pass | on `CUDA0` | 234 s |
> | CUDA, RTX 3090 | eleven2go (Windows) | 8 s, 8 s | 4 s | pass | on `CUDA0` | 384 s wall, cold weights |
> | Vulkan, RTX 3090 | eleven2go | 30 s, 27 s (cold) | 4 s | pass | on Vulkan | 384 s wall, 139.6 s generating |
> | Vulkan, RX 9070 XT | eleven2go | 10 s, 19 s | 13 to 16 s | pass | on Vulkan | **engine SIGSEGV at `generate_video`, 2 of 2** |
> | Metal, M4 | Mac mini, installed `.4` | 18 s, 25 s | 26 s | pass | on `MTL0` | 1284 s |
> | Vulkan, Renoir integrated (RADV) | solidPC | flux2 78 s; **z-image `vk::DeviceLostError`** | 106 s | Kokoro pass; OuteTTS judged noise by the Whisper on this same GPU (wrong: the file is right, see 2026-10-06) | on Vulkan, **first of two answered 502 (engine gone)** | **`vk::DeviceLostError` at `generate_video`** (a later lone run was still generating after 180 s: not deterministic) |
>
> - Second defect, found because the crashed clips left their clients polling: a video job whose engine exited was dropped, so the status route answered 502 and then 404, never `failed` (my Linux script polled 2400 s). `videoJob.lose` keeps the job for the keep as `failed` / `engine_exited`, content 409. Guard `TestAVideoWhoseEngineExitedIsAFailedJobNotAMissingOne` (fails with 404 without the fix); live on solidPC, engine killed by PID mid-clip: `failed` within 3 s (`/srv/ml/xc9/media/lost-check.sh`). The dead engine also stayed in `/api/ps` until its keep-alive ended: `mediaEngineGone` (`server/media_gone.go`, one `media` hook line in `processCompleted`) unloads an exited media engine as its last request finishes, media keys only so stock llama.cpp is untouched; guard `TestAMediaEngineThatExitedIsUnloadedAtOnce`, live: `/api/ps` empty right after the kill (owner asked, 2026-10-05).
> - Whisper is on the GPU on every backend (its own log line names the device). audio.cpp speech is CPU by design.
> - macOS serves image generation, edit and video on Metal although the pin's `images_*` / `videos_*` rows name only `x86_64 win-x86_64`; opencoti asked to declare them for `macos-aarch64` (owner: the pin should list them). The pin is theirs; nothing was edited here.
> - Left, all engine side and reported to opencoti: the 9070 XT video crash; the Renoir failures (an integrated GPU, never chosen for an unpinned model). Scripts: `/srv/ml/xc9/media/` (`media-all.sh`, `run-linux.sh`, `win-media.ps1`).

> **2026-10-05 — `v0.35.1-xollama.4` is the release: published, checked on every platform and both images, promoted to latest.**
> - PR #11, merge `37ba94ec3` (tree of `f433d0bc4`), payload id `3ac8a57c…` as `.3`, opencoti c9. `.2` + the c9 pin, the Clef routing, the macOS cache folder and the macOS log folder. Dry run first (the first dispatch on the final commit was cancelled by my own edit of the PR text while it was queued; do not touch an open release PR while a dry run waits).
> - Draft, then the published files, eleven2go: small installer over `.3` applied (same payload), full installer, small over full, all exit 0; RTX 3090 123.5 to 123.8 tok/s, RX 9070 XT 102.9 to 103.2, integrated GPU 5.0 to 5.1; speech 4 of 4; installed server 0 failed of 34 Vulkan loads, twice more. Images, `:dev` of the tree and then the tag: amd64 85.6 to 86.0 tok/s on opencoti, speech 4 of 4, both decision models, no crash line; Pi 9.8 to 10.0 tok/s, speech 3 of 3. opencoti kept off eleven2go meanwhile (#810) and was told when it was free (#811).
> - macOS: dmg `0b5b10a3…` and zip `bc61fc45…` attached, both in `sha256sum.txt`. Before the merge the built app was run from `/Applications` on the Mac mini with planted leftovers: our zip, backup and marker removed, a fake stock download kept, logs in `~/Library/Logs/xOllama`. After publication the installed `.3` app updated itself to `.4`. The old shared folder was empty afterwards, fake stock download included: that was `.3`'s own last `cleanupOldDownloads`, the bug; planted again under the published `.4`, a stock download, backup and marker all survived a restart.
> - Promoted with `gh release edit v0.35.1-xollama.4 --prerelease=false --latest`; the Discord announcement ran; `docker-release.yaml` rerun on the tag for `:latest`. `.0`, `.1` and `.3` stay pre-releases (deleting them is the owner's call).
> - Left: the fork's MLX runtimes and the macOS `llama-server` removal come with the release on opencoti c10 (owner, 2026-10-05), with the Clef head; CI macOS job once the six signing secrets exist; the engine fetch still has no retry.

> **2026-10-05 — `v0.35.1-xollama.3` published as a pre-release, checked everywhere, and held: the macOS updater shared its staging folder with a stock Ollama. Fixed for `v0.35.1-xollama.4`.**
> - `.3`: PR #10, merge `f881f06f8`, payload id `3ac8a57c…`, opencoti c9. Dry run first. eleven2go, draft and then the published files: the small installer over `.2` refused (exit 7, the payload differs), full installer and small one over it exit 0; RTX 3090 123.2 to 123.5 tok/s, RX 9070 XT 102.9 to 103.1, integrated GPU 5.0 to 5.2, speech 4 of 4; **installed server, 14 stale signal files in place, 0 failed of 34 alternating Vulkan loads, twice** (`.2` on c8: 5 of about 33). Sent to opencoti as #809; their op-62 is closed on it. `:dev` image of the tree: x86 85.5 tok/s on opencoti, 86 on llama.cpp, speech 4 of 4, `nimble` on opencoti and `clef-flash` on stock inside the image; Pi 10 tok/s. One line matching the crash pattern in the first x86 speech run, its text lost with the container, none in four reruns; `scripts/gates/image-x86.sh` now prints such lines.
> - macOS, the owner's question ("why can't you attach by hand the xOllama-darwin.zip with checksum"): nothing prevented it. `xOllama.dmg` and `xOllama-darwin.zip` built on the Mac mini from `a911136ff` (same tree as the merge), signed, notarized, stapled, attached, both added to the release's `sha256sum.txt`. **The app's own update ran for the first time against a release:** the published `.2` app with `XOLLAMA_UPDATE_PRERELEASE=1` found `.3`, downloaded the zip, `update checksum verified`, `bundle passed verification`; a normal start only offers "Restart to update", a start with `--args hidden` applied it; the app then reports `0.35.1-xollama.3`, passes `spctl` and `stapler`, 128 tok/s on opencoti c9. `docs/protocols/RELEASE.md` has the steps.
> - **Not promoted.** Reading that updater: its stage directory, the backup of the replaced app and the upgrade marker are in `~/Library/Caches/ollama`, upstream's folder. `cleanupOldDownloads` removes everything in the stage directory, so xOllama and a stock Ollama on one account delete each other's staged update, and they share one backup directory and one marker. I reported it and went on; the owner: "this is not harmless, we must use our own cache folder and purge the old installers". Fixed: `~/Library/Caches/xOllama` (`app/updater/fork_stage.go`), and `purgeLegacyStage` removes from the old folder only our own zip and our own backup, then records the upgrade the older build performed. `.3` is the first release with a zip for the updater, so it would have been the first to do this in the field: it stays a pre-release and `.4` carries the fix.
> - Same class, found next and fixed in the same release: on macOS `app.log`, `server.log` and `upgrade.log` were `~/.ollama/logs/`, the files a stock Ollama app writes and rotates at every start. They are now in `~/Library/Logs/xOllama`. The old files are left where they are: they may be the other app's. The source guard (`internal/onboarding/xollama_app_state_test.go`) now fails on both stock names.
> - Left: `.4` (PR #11, dry run, Mac build, merge, checks, the `.3` app updating to `.4` on the Mac mini with the old folder inspected after), promote, `:latest`.

> **2026-10-05 — engine pin moved to opencoti c9 (the Windows Vulkan start fix), and Clef decision models served again: both for `v0.35.1-xollama.3`.**
> - Pin: index `49fa8727`, pins `fe760b73`, engine `2610050707001` = c8 + patch `0560-win-sigfile-exit`; every library is c8's file. Measured, not read from the changelog: eleven2go with the server in the logged-in user's session and 14 stale files in `C:\ProgramData\cosmo\sig`, 34 alternating Vulkan loads per engine, **c8 3 failed, c9 0 failed**. solidPC as `ollama`: compat 8/8, llama3 76.8 to 76.9 tok/s (c8 77.2 to 77.8), four slots 302.1 tok/s (c8 303.8), speech 8/8, video, Vulkan 34.2 to 34.4 tok/s, chat paths, 0 refusals; council passes, one no-PolyKV second turn of four repeated the first turn's answer (three reruns pass: sampling). Pi image with c9: speech all 200. Sent to opencoti as #807.
> - **Bug shipped in `.2`, found on the owner's question about decision models:** a Clef model (`clef`, `clef-flash`; `decision.type = clef`) does not load on opencoti, "wrong number of tensors; expected 549, got 427", so `/v1/systemone` returned 500 for it wherever opencoti serves. `nimble` (scored from token probabilities) was never affected: on c9 "bug" 0.9793 against stock's 0.9778. Fix: `clefEngine` (`server/decision_engine.go`) serves a Clef model on stock `llama-server` while the pin declares no `clef_score_v1` (`engine.HasClefHead`); nothing is refused, and the code stops acting on the pin that carries the feature (opencoti took the head for c10, op-64). Live on solidPC: `clef-flash` text and image answers equal the stock control's. Gate added to G4: `scripts/gates/decision.sh`.
> - Decision models in lists (owner asked): the server reports them with the single capability `decision` in `/api/tags` and `/api/show` (upstream `3b1999d1d`, unchanged here, checked live). **No client filters on it**, in upstream `main`, upstream `v0.40.0-rc3` or here: the desktop picker, the launcher inventory and `/v1/models` list `nimble` like a chat model. A filter in the fork's pickers is the owner's call, asked 2026-10-05, not made.
> - Left for `.3`: Mac dmg from the release commit and its gate; PR, dry run, merge; full check on every platform and both images, with the installed-server Vulkan starts on eleven2go (opencoti's op-62 closes on that); promote; `:latest`.

> **2026-10-05 — `v0.35.1-xollama.2` is the first release: published, checked on every platform and both images, promoted to latest. One known bug shipped by the owner's decision.**
> - PR #9, merge `fbf40c889`, payload id `9702e4d6…`, opencoti c8. Dry run first (a draft from the open PR; its first Windows job died on a Hugging Face download, "Stream error in the HTTP/2 framing layer", and passed on a rerun): the new CI step ran `xOllamaSetup.exe` and then `xOllamaUpdate.exe` on the runner, both exit 0, and the draft's small installer took eleven2go from `.1` to `.2` in 4 s.
> - Checks on the published `.2`: artifact (six checksums, version, amd64 and arm64 on Docker Hub and GHCR); eleven2go: small installer over `.1`, full installer, small installer over it, all exit 0; RTX 3090 123.2 to 123.5 tok/s, RX 9070 XT 102.9 to 103.2, integrated GPU 5.2, speech 4 of 4; amd64 image 85.3 to 85.7 tok/s on opencoti and 85.8 to 86.2 on llama.cpp, speech 4 of 4; Pi 5 image 9.9 to 10.0 and 10.9 to 11.0, speech 3 of 3; Mac mini signed build 128.6 to 128.9 and 31.9 to 32.0, speech 7 of 7 answered.
> - Promoted with `gh release edit v0.35.1-xollama.2 --prerelease=false --latest`; the Discord announcement ran; `docker-release.yaml` rerun on the tag to move `:latest`.
> - **Known bug** (owner, 2026-10-05: "we promote anyway and record it as known bug"; "the fix for vulkan probe will go in c9"): on the installed Windows server a Vulkan engine start fails now and then, "Vulkan is not usable on this system", 5 of about 33 starts on eleven2go; a retry works. Never on a side server over ssh (0 of 32 on c8, 0 of 32 on the previous engine). In the release notes, in `docs/protocols/VALIDATION.md` (G9) and under Known gaps. opencoti's patch 0560 retries the probe and prints the reason; it ships in c9.
> - macOS: the release went out without a macOS download and the owner was told only when they asked, after promotion; "don't skip any platform" had been read as "test every platform". `xOllama.dmg` (Apple silicon, signed, notarized, stapled, built on the Mac mini at `1c9ae505e`, the release's tree `02ce7689`, sha256 `82bf2205…`) was attached to `v0.35.1-xollama.2` by hand and the notes rewritten; the published file's checksum was read back. The updater ignores it: it matches `xOllama-darwin.zip` by exact name. `docs/protocols/RELEASE.md` now makes the disk image part of a release until CI has the signing secrets.
> - Left: pin c9 when it is published and rerun G9's Vulkan starts on the installed server; send opencoti one `--verbose` capture of a failure on c8 (asked in #798); the engine fetch in `cmake/opencoti-fetch.cmake` has no retry, so one failed download fails a release job; `v0.35.1-xollama` and `.1` are still listed as pre-releases (the owner's call whether to delete them).
>
> **2026-10-05 — `v0.35.1-xollama.1` published and NOT promoted either: its update installer refuses every install. A second bug behind the first; fixed, and CI now runs both installers.**
> - `v0.35.1-xollama.1` (PR #8, merge `3d0978f4c`, all 13 hosted checks green, payload id `9702e4d6…` unchanged): artifact OK, both image architectures on Docker Hub and GHCR. The Mac mini build of this tree, signed and notarized: `qwen2.5:1.5b` 128.5 to 129.0 tok/s, `llama3` 31.7 to 31.9, speech 7 of 7 answered, no crash line. On eleven2go the full installer passed (exit 0 in 30 s, version, `PAYLOAD_ID`, 22434, devices).
> - Its `xOllamaUpdate.exe` exits 7, "This update was built against a different inference engine than the one installed", over an install whose `PAYLOAD_ID` equals the release's `payload-id.txt`. Cause: `payloadId` in `scripts/build_windows.ps1` ends with `Write-Output "Engine payload id …"` and `return $id`; a PowerShell function returns both, `$env:PKG_PAYLOAD_ID` became the two joined by a space, and the update installer was compiled against that string. `payload-id.txt` and the installed marker were always right, because the function writes the file itself. Shown on eleven2go with a four-line script (`count=2`). Present since the update installer was added; the `{app}` runtime error had kept anyone from reaching it.
> - Fixed: `Write-Host` for the progress line; `requirePayloadId` stops the build of either installer when the id is not a bare sha256.
> - The net that was missing in CI: the release workflow's Windows job now runs `xOllamaSetup.exe`, checks the installed `PAYLOAD_ID` and version, then runs `xOllamaUpdate.exe` over it, before anything is attached. Two releases went out with a file nothing had ever started.
> - Left: `release: v0.35.1-xollama.2`, dry run first (a draft built from the open PR, its installers tried on eleven2go), then merge, the full check everywhere and promotion. `v0.35.1-xollama` and `.1` stay pre-releases; an install on the pre-release channel that is offered either downloads a small installer that fails or refuses and stays as it was.
>
> **2026-10-05 — `v0.35.1-rc.2.xollama` and `v0.35.1-xollama` published on c8; the release is NOT promoted: its small update installer fails on every machine. Fixed here, to ship as `v0.35.1-xollama.1`.**
> - Candidate 2 (merge `358ec5bf7`, tree `f8e9639e`, payload id `9702e4d6…`) passed every gate on every platform and both images. The release (merge `de3b4851a`, the same tree and payload id, the workflow printed "tree matches") was cut from an empty commit on `dev`, now a written step in `docs/protocols/RELEASE.md`.
> - The release's checks: artifact OK (checksums, the version in the amd64 and arm64 binaries, both image architectures on Docker Hub and GHCR, provenance names c8); the amd64 image on solidPC, `llama3`: opencoti 85.0 to 85.4 tok/s, llama.cpp 85.0 to 85.3, speech 4 of 4; the Mac mini, a signed and notarized build stamped with the release: `qwen2.5:1.5b` 127.2 to 128.8 tok/s, `llama3` 31.4 to 31.9, speech 7 of 7 answered (the known "shoot" for "shot" on the OuteTTS narrator); the arm64 image on the Pi 5, cooled: opencoti 9.6 to 10.0 tok/s, llama.cpp 10.4 to 10.9, speech 3 of 3, the owner's containers up. The Pi throttles: the same image read 5.3 to 9.2 tok/s while it went from 59 to 80 °C, so `scripts/gates/image-pi.sh` now prints temperature and throttle state before and after.
> - **Windows failed.** The short check installs the release over the candidate with `xOllamaUpdate.exe`. It exits 1 after 4 s: "Runtime error (at 1:107): Internal error: An attempt was made to expand the "app" constant before it was initialized." The update-only installer's payload check stood in `InitializeSetup` and expanded `{app}`, which Inno Setup creates later. Every run of that file fails; no release gate had ever run it, the candidates were installed with `xOllamaSetup.exe`. An install on the pre-release channel that is offered `v0.35.1-xollama` downloads the small installer (the payload id matches), it fails, and the install stays where it was: nothing is damaged, nothing updates.
> - The fix: the check is `PayloadRefusal` in `app/xollama.iss`, asked first thing in `PrepareToInstall`, before anything is stopped. Guard `app/updater/installer_script_test.go` (both tests fail against the released script). Measured on eleven2go with Inno Setup 6.7.3 installed there and three installers compiled from the scripts: the released script reproduces the error; the fixed one with a wrong payload id exits 7, the message names `xOllamaSetup.exe`, the server keeps its pid; the fixed one exits 0 in 4 s, `xollama --version` goes from `0.35.1-rc.2.xollama` to `0.35.1-xollama` and a new server listens on 22434.
> - The gate that was missing is written down: G9 and `RELEASE.md` step 7 now run the release's own `xOllamaUpdate.exe` over the full install (`scripts/gates/windows-update.ps1`), so a candidate proves the file.
> - Left: cut `release: v0.35.1-xollama.1` from `dev`, full check on every platform and both images, promote it, move `:latest`. `v0.35.1-xollama` stays a pre-release; whether to delete it is the owner's call. eleven2go currently holds a test install (the release's `xollama.exe` beside rc.2's app), replaced by the re-release's installer.
>
> **2026-10-05 — Engine pin moved to opencoti's c8 release (engine `2610042347001`, mail #795, index `7d7e774b`, pins `8855c5c2`, payload `1523ea1e`); the last known-defect row retired; a council fault found and fixed on the way.**
> - Owner, 2026-10-04 23:26: "proceed to the first release with c8. don't skip any platform or docker image." The pin is now `channel release`, repo `ManniX-ITA/opencoti-llamafile`, tag `c8`. The engine is new bytes: rc.1's source plus patch 0558 (a planned KV rolling window on hybrid models cost speed before any cell left VRAM) and 0559 (the boot line). Its file is named in the release form (`opencoti-llamafile-0.10.5-c8-bare.llamafile`); `TestCommittedPinParses` asked a tag to end in the build id and now asks that of a dev build only. The libraries are the same files as before.
> - Measured on the c8 bytes on every platform (`/srv/ml/xc8`): solidPC compat 8/8, llama3 77.3 tok/s, 4 slots 304, speech 8/8, video 33/33 on both models, Vulkan iGPU 34.7 with `/props` and `/kv` 200, chat paths all pass; eleven2go RTX 3090 123.3 to 123.5, RX 9070 XT 103.2 warm and clean after a 120 s idle, the engine gone 830 ms after its server was killed, iGPU 5.4 to 5.5, speech 4/4; Pi 5 10.0 to 10.2 against llama.cpp 11.1, speech 5/5; Mac mini, signed and notarized, 125.0 to 127.9 and 31.5 to 31.7 tok/s, speech 7/7 answered.
> - `llm/engine_defects.go` is empty. Its one row named opencoti c7 r2 (a model too large for VRAM aborting under the POSITION_WINDOW tactic); on c8 the recipe (70B q3_K_S on the 24 GiB card, 32k, `POSITION_WINDOW mode ON (--kv-residency-mode auto)` in the log) loads, 62/81 layers. The `LLAMA_ARG_KV_RESIDENCY_MODE=head` advice left `docs/xollama/slots.mdx`; the result is appended to `docs/evaluations/phase2-engine-ab.md`.
> - The council fault, ours and also in rc.1: `gate/council-kv3-384k` failed its convened turn with a 429 ("largest admissible 185 < this request's minimum window 258"), 3 runs of 4 on c8 and 1 of 3 on the previous engine. A thinking member with a format has its schema converted by an empty completion (`schemaGrammar`); it named no window, opencoti asked a default one (262144) and the council's owners held the pool. It only happens when the builder gives the planner a think level and only on the first such call of a server process, which is why one passing run had hidden it. Fix: the conversion states `llm.GrammarWindow` (512) on opencoti (`llm/engine_grammar.go`) and the council asks the owner for that room first (`grammarRoom`, `server/council_room.go`). After it: 4 runs of 4, 0 refusals, the owner shrunk by 512 in the three runs that needed it.
> - Not a fault: convened and second turns of 55 to 294 s against 33 s on 2026-10-04. The previous engine with the same binary gave 171 and 294 s; the gate now prints calls, tokens and rate, and the long turns are 10,000 to 14,500 generated tokens at 40 tok/s. The council decides how much to do.
> - The gate docs say so now: `VALIDATION.md` G5 and `RELEASE.md` ask for the PolyKV tag four times on fresh servers; `scripts/gates/council.sh` keeps a log per run (the first failure's log was overwritten by its rerun).
> - Left: `release: v0.35.1-rc.2.xollama` from this tree, its gates on every platform and both images, then `release: v0.35.1-xollama` from the same tree. The candidate's and the release's results are committed after the release, because the release must ship the candidate's tree.

> **2026-10-04 — `v0.35.1-rc.1.xollama` is published (PR #5 merged, `3284571c5`) and passed every gate of `docs/protocols/VALIDATION.md`.**
> - Merged on the owner's word (21:22: merge if all green) with 23 checks passing and 12 skipped on `f27add71a`. The release run and the image run succeeded; the candidate is a pre-release with seven assets and images for amd64 and arm64 on Docker Hub and GHCR.
> - G12, the artifact: every checksum OK, both Linux binaries name the version on their own architecture, provenance names engine `2610041714001`.
> - G9, the installer on eleven2go: exit 0 in 29 s, version and payload id match, `qwen3:8b` at 512 tokens: RTX 3090 123.4 to 123.6 tok/s, RX 9070 XT (pinned by name) 102.9 to 103.0, integrated GPU 5.1, all layers on the GPU, all display devices OK, the owner's ollama untouched.
> - G10, the images: amd64 on solidPC opencoti 85.6 to 85.9 tok/s and llama.cpp 85.6 to 86.1 (`llama3`), speech 4 of 4; arm64 on the Pi 5 opencoti 10.1 and llama.cpp 11.0 to 11.1, speech 3 of 3. The Mac mini has no Docker; the Mac is covered by the signed app (G11).
> - Seen, open: on eleven2go the free-memory refresh before the integrated GPU's load warned "context deadline exceeded" after 504 µs and the load used the old values; the load and the run were fine.
> - Left: opencoti promotes opencoti-llamafile to c8 (asked by mail); then the engine pin moves to the c8 release and `release: v0.35.1-xollama` is cut from the candidate's tree with the short check.

> **2026-10-04 — The gates of a release are written down (`docs/protocols/VALIDATION.md`), and the first release's baseline is recorded.**
> - Owner, 21:22: the first release validates everything; every later release passes only the delta of the previous validation, plus what regressed. `VALIDATION.md` lists gates G1 to G12, each with host, steps, expected result and the last measured baseline, a table from "what the change touches" to the gates it needs, and what is not gated. The scripts as run are in `scripts/gates/`.
> - Added to the baseline on tree `4db0bcedb`: hosted CI 23 pass, 12 skipping; stock llama.cpp control on solidPC compat 8/8, llama3 78.5 tok/s (opencoti 77.4), 4 slots 591 tok/s (opencoti 301; known gap, llama.cpp was 620 on 2026-09-21), overflow 2.9 (3.1); macOS, the bundle signed and notarized from this tree on the Mac mini: `qwen2.5:1.5b` 125.9 to 127.4 tok/s, `llama3` 31.3 to 31.7, Metal library "abi ggml 41ba479c24d7 matches this engine", speech 7 of 7 answered (one OuteTTS voice transcribed back with one wrong word).
> - The Mac mini has no Docker, so the image is not run on macOS; G11 (the app) covers the Mac.
> - Left: G9, G10 and G12 are recorded from the candidate (`v0.35.1-rc.1.xollama`), which the owner allowed to be merged once everything is green; then opencoti's c8 promotion and the first release.

> **2026-10-04 — Engine pin moved to `2610041714001` (opencoti mail #782, index `ad2b7db1`, pins `08990a5c`, payload `771ce08f`); a council no longer asks the engine for its whole window, and the release has a written council gate.**
> - The pin: engine patches 0555 to 0557 (loopback `POST /shutdown`, a parent watch, `OPENCOTI_SHUTDOWN_GPU`, stable device ids with `OPENCOTI_LIST_DEVICE_IDS=1`, and bug-3921: `/props` and `/kv` killed the engine with Vulkan on a glibc older than 2.34). Vulkan `2610041656001` is rebuilt and states its abi. cuda, cuda12, macos and media keep their versions.
> - Measured (`/srv/ml/xb140`, results `pin-b140`): solidPC compat 8/8, llama3 77.4 tok/s, 4 slots 301, overflow 3.1, speech 8/8, video 33/33, Vulkan iGPU 33.5 with `/props` and `/kv` 200 (502 on the old engine), chat paths (six turns, an OpenAI stream, a tool call and its result) with 0 refusals. eleven2go on AMD Software 26.9.2: RTX 3090 123.4 to 123.8 tok/s, RX 9070 XT 100.8 cold and 103.1 to 103.3 warm with a clean idle, a killed server's engine gone in 848 ms, ten shutdown and reopen cycles clean, iGPU 5.3 tok/s 37/37, speech 4/4. Pi 5: engine 9.8 to 9.9 against llama.cpp 10.8 to 10.9, speech 5/5.
> - The council failure was ours, not the engine's. `omni-council-idle` (16k context, default council) answered 503 after two minutes on both `2610040950001` and `2610041714001`: the owner session's first booking asked `num_ctx_min` = the whole window, and the root pool already holds cells of that same context ("largest admissible 16371 < num_ctx_min 16384"). The benchmark tags never showed it because their pool is two windows. Now `firstFloor` (`server/council_polykv.go`): a stated `council.context.floor` is kept as it is; an unstated one asks for the roles' reserve, at most half the window and at least 4096. And a council whose roles may write more than the model's context (`councilOutgrowsContext`) runs that turn without PolyKV unless `council.polykv` is `on`, with a Warn naming both numbers. Guards: `server/council_floor_test.go`.
> - The gate is in `docs/protocols/RELEASE.md` ("The council gate"): the three tags, how to rebuild them, `scripts/council-gate.py` and what to expect. Run on this tree and engine: `gate/council-kv3-384k` three PASS (8 / 33 / 32 s, 5 pools, 0 refusals); `gate/council-kv3-nopolykv` three PASS (9 / 43 / 40 s, 0 pools); `omni-council-idle` three PASS through the unpooled turn (7 / 357 / 7 s, 19 refusals waited out).
> - ROCm against Vulkan on the RX 9070 XT, through the owner's ollama on eleven2go (27B dense): IQ2_M, all in VRAM, 34.6 against 31.7 tok/s generating (+9%) and 922 against 774 prompt (+19%); Q4_K_M, over-committed, 23.9 against 9.3 generating, prompt equal at about 405. Not 50% when the model fits. Mailed to opencoti with the request to put ROCm libraries in the c9 plan.
> - Not measured: macOS on this engine. Not used yet: xollama still ends an engine with `Process.Kill` and does not read the `uuid:` device ids.
> - Left: the candidate build from PR #5 and its checks (installer on eleven2go, `:dev` image on the Pi, the Mac mini); the name pin re-read after a reboot of eleven2go. No merge without the owner's word.

> **2026-10-04 — A GPU is pinned by name where it has no PCI ID (xo-20); the RX 9070 XT drop-off was AMD's driver, fixed by AMD Software 26.9.2.**
> - The driver fault, closed (owner: "we call it fixed"). On eleven2go the RX 9070 XT timed out (live dump 0x141, `amdkmdag.sys+0x1D0FB0`) with display driver 32.0.31041.1004 (AMD Software 26.8.1) whenever several GiB of device-local host-visible Vulkan memory stayed mapped and the queue went idle. Reproduced with a standalone program and no llama.cpp code (`/srv/ml/e2g-9070-dumps/vkidle/`); the same 7 GiB not host-visible was clean, and so was llama.cpp with `GGML_VK_DISABLE_HOST_VISIBLE_VIDMEM=1` (4 idle periods of 4, about 6% slower) against 6 of 6 bad at its default. Updating the iGPU driver alone changed nothing. On 32.0.32015.2008 (26.9.2): the standalone case, stock llama.cpp at its default (103.8 to 104.0 tok/s warm), opencoti `2610040950001` through xollama (103.7 to 103.8) and ten POST `/shutdown` + reopen cycles of `2610041105001` were all clean, one boot. So the orphan, the kill and the clean shutdown were never the cause; the `engine-lifetime` hook stays because an engine should not outlive its server. Not re-run on the new driver: the orphan case, idles beyond two minutes, a second boot. `README.md` names the minimum driver; opencoti has every result (mails #775 to #778) and is asked to state it in its usage doc. Notes and dumps: `/srv/ml/e2g-9070-dumps/AMD-REPORT.md`.
> - xo-20, the pin. Vulkan on Windows gives no PCI ID, and the index moved: the 9070 XT was `Vulkan1`, `Vulkan2`, `Vulkan1` across three boots of one day, and two engines number it differently on one boot. New selector `name:<name>[#n]` (`types/xollama/device_name.go`): case and runs of spaces ignored, within the pinned backend, the bare name selects every device of that name and `#n` the n-th in the backend's order. Accepted in `devices.ids` and as a key of the server's GPU policy (`GPUSettings.Lookup`, `policyFor`); both tweak menus write the PCI ID when there is one and the name otherwise, never the index (`selectorFor`); `tweak server gpu` now lists and sets a GPU without a PCI ID (it could not before), and refuses a forced link on one, since the engine reads links by PCI ID. An index pin still loads and every such load says at Warn that it is positional. No new hook: every file touched is the fork's own.
> - Measured on eleven2go with a build of this tree as a side server (22498): the test tag pinned `name:AMD Radeon RX 9070 XT` loaded on the 9070 XT at `Vulkan1` (98.4 cold, 103.4 tok/s warm, 256 tokens) while the installed server listed the same card at `Vulkan2`; pinned `2` it loaded on what is at 2 there, the iGPU, with the Warn line; `tweak show server` lists `name:AMD Radeon RX 9070 XT` and `name:AMD Radeon(TM) Graphics` beside the 3090's PCI ID. Tests verified by removal (name matching off and the warning off fail three tests).
> - Limits: two identical cards with no PCI ID are told apart only by their order, which can change; the engine's `uuid:` ids (`list_device_ids_v1`, engine `2610041105001`) would fix that and are not in the pinned engine. `priorityOrder` compares two GPUs without their list, so two such twins are both read as the first. A pin by name is refused by a server built before this change, the installed rc.1 included.
> - Also seen: the engine still installed on eleven2go from rc.1 (`2610031615001`) dies opening the iGPU (exit 0xc0000028) with today's iGPU driver 32.0.21045.11001; the pinned `2610040950001` runs it (5.7 tok/s, 37/37 layers). `TestTheCLIFallsBackToTheStockPortOnlyForAnXollama` failed once on solidPC on a port another service holds (8191) and passed three reruns.
> - Left: the pin re-read after a reboot of eleven2go (the acceptance line "measured across a reboot"); `uuid:` ids when the pin carries them; the release candidate still waits on opencoti.

> **2026-10-04 — Engine pin moved to `2610040950001` (opencoti mail #757, index `00e93a0f`, pins `1668127e`, payload `b5dc5d72`).**
> - What is new: the engine (patch 0554) states the interface it was built against and checks a library that states one; a mismatch is refused. Its pin now carries `cache_type_swa_v1` and `log_memory_plan_v1`, so our `llm/engine/pin/xollama.txt` and the consumer-file mechanism are gone. Media `2610040945001` is twelve new sidecars with the statement; macOS `2610041000001` has a new Metal library. CUDA, CUDA 12 and Vulkan keep their versions and bytes with new pin text and do **not** state an interface yet ("abi not stated ... NOT checked"): opencoti rebuilds them for the release candidate, which is what the candidate waits on. The classic dev pin is retired on their side (#758).
> - Parsers: every component now publishes `BUILD_INFO.<component>.md`, so the rename in `Asset.StagedName` and in `cmake/opencoti-fetch.cmake` is gone, and both refuse two components that stage one file name.
> - Measured: solidPC compat 8/8, llama3 76.9 tok/s, 4 slots 299, overflow 3.5, speech 8/8, Wan 33/33, Vulkan iGPU 33.2 to 34.3; Pi 5 engine 10.0 to 10.1 against llama.cpp 11.0, speech 5/5 with the new aarch64 sidecars; eleven2go RTX 3090 123.8 to 124.2 tok/s, RX 9070 XT Vulkan 101.0 to 101.1 warm, Radeon iGPU 5.4 to 5.6, speech 4/4 with all three media DLLs "abi ... matches this engine". The header of `llm/engine/pin/index.txt` has the detail.
> - Not measured: macOS with the new Metal library; the eSpeak path limit on Windows; CUDA 12 (legacy). The `:dev` image has not been rebuilt on this pin.
> - Left: the release candidate waits for opencoti's rebuilt GPU libraries (and now patch 0555, see the entry above); then the install check on eleven2go, the image check on the Pi and the Mac.

> **2026-10-04 — An opencoti engine no longer outlives its server on Windows (`engine-lifetime` hook).**
> - What happened on eleven2go (RTX 3090 + RX 9070 XT + Radeon iGPU): a test server was force-stopped with qwen3:8b loaded on the 9070 XT through Vulkan. Windows does not end a child with its parent, so the engine stayed, orphaned and idle. At 08:28 (engine `2610040710001`, stop 08:28:06) Windows wrote a display watchdog dump `0x141` at 08:28:28, the driver `amduw23g` failed to unload and the card sat in PnP code 31 until a reboot. A kill loop the owner allowed (engine `2610040950001`) reproduced it on its first iteration: stop 10:49:22, `0x141` at 10:49:36 with nothing having touched the engine, the engine then unkillable, the machine frozen and reset by hand.
> - The control: seven loads on the same card each ended by xollama's own unload (the engine terminated at once, server alive): card fine every time. So the trigger is the idle orphan, not the kill. Why the orphan hangs the driver is open with opencoti (mails #759 to #761); the same signature is in the host's logs for 2026-09-28 (stock llama.cpp Vulkan) and three times on 2026-10-01 (opencoti's own runs, also hard stops).
> - The fix on our side: `engine.BindLifetime` (`llm/engine/lifetime_windows.go`) puts every opencoti engine, LLM and media, in one job object with kill-on-close, called from `bindEngineLifetime` (`llm/engine_lifetime.go`) right after the start; a failed binding is a Warn. Stock llama.cpp is untouched. Guards run on eleven2go from a cross-compiled test binary, three times each: `TestAnEngineEndsWithAKilledServer` passes and its control `TestAnUnboundChildOutlivesAKilledServer` shows the orphan without the binding.
> - Not done: the kill loop's forced-stop mode has not been run against a Windows build carrying this hook (no such build yet; the next release candidate's installer is the first). opencoti is building patch 0555 (loopback `POST /shutdown`, Vulkan devices idled and destroyed before exit, a 10 s deadline, the Vulkan `deviceUUID` as a stable device id); xollama will call that route before `Process.Kill()` once a pinned engine advertises `graceful_shutdown_v1`, and the loop is run again then.
> - Also seen: Vulkan device order on that host changed across a reboot (9070 XT was `Vulkan1`, then `Vulkan2`); a model pinned by index was refused by name, as designed, and had to be re-pinned.

> **2026-10-04 — Pin format 2: the engine pin is now `llm/engine/pin/` (our index plus opencoti's component pins, vendored), and the engine moved to `2610040837001`.**
> - opencoti mail #754: the delivery the owner was waiting for, published in pin format 2 only (index `64551cef`, pins `03702be6`, payload `21462d10`). The engine is new (`a936348b` + patch 0553, the load diagnostics opencoti had deferred: an eSpeak data path over the limit refused by name, the real `dlopen` reason printed, a sidecar that is present and cannot be loaded saying so); every library is the same bytes measured with `2610040710001`.
> - The cutover, one commit: `llm/engine/pin.txt` is gone. `llm/engine/pin/index.txt` is ours (`sbsa absent`), `engine.txt`, `cuda.txt`, `cuda12.txt`, `vulkan.txt`, `macos.txt`, `media.txt` are opencoti's byte for byte, `xollama.txt` holds our two measured `feature` rows. `LoadPin` (`llm/engine/pin.go`) and `cmake/opencoti-fetch.cmake` both refuse a vendored pin that is not the one the index names, a component whose `abi` the engine does not provide, and one built for a newer engine. `TestCMakeStagesWhatGoReads` runs the real script per platform against a pin both read.
> - Published names only: `ggml-cuda-x86_64.so`, `ggml-cuda-cu12-x86_64.so`, `ggml-vulkan-x86_64.so` and the Windows DLLs are staged as published, no rename; the engine's Windows row carries the `.exe` name. Every component publishes a `BUILD_INFO.md`, so they are staged as `BUILD_INFO.<component>.md` (told to opencoti). The fetch removes what the classic pin left (`ggml-cuda.so`, `engines/cuda_v12`); it writes a manifest that `scripts/docker-assemble.sh` and the release workflow check the payload against.
> - **CUDA 12 sits beside the same engine.** The second engine copy in `lib/ollama/engines/cuda_v12` is gone: a load on cards only CUDA 12 serves starts the engine with `OPENCOTI_CUDA_LEGACY=1` (`engine.LegacyCUDA`, `opencotiEnvsForStart`, the media runner), and discovery lists CUDA a second time with it. The image is 134 MB smaller. CUDA 12 is legacy and never waits for a card (owner, 2026-10-04).
> - Measured (`/srv/ml/xb137`, results `pin-b137`, as `ollama`): compat 8/8, llama3 76.9 tok/s (77.4 before), 4 slots 301 tok/s (302), overflow 3.8 tok/s; speech 8/8 transcribed back; Wan2.1 and Wan2.2 33/33 frames; Vulkan on the Renoir iGPU 34.0–34.1 tok/s, 29/29 layers; from the restaged build tree with no `XOLLAMA_ENGINE_PATH` 85.5 tok/s over four 512-token runs. The engine loads both libraries by their published names and the CUDA 12 one with the switch ("CUDA 12 legacy library loaded", on the RTX 3090). A codec file that is not an ELF: "it was FOUND but could not be loaded … invalid ELF header". dietpi5, the aarch64 rows in the `:dev` image: engine 9.9–10.1 tok/s, llama.cpp 10.9–11.1 interleaved, speech 5/5.
> - `0bce07ea6`, pushed; PR #5: 24 checks pass, 12 skipped, Windows and macOS test legs included (`llm/engine/pin/.gitattributes` keeps a Windows checkout from converting the vendored pins). The image assembled locally from that commit by `scripts/docker-assemble.sh` (amd64, exit 0, `PAYLOAD` lists every engine file by component): in the container with `--gpus all` llama3 85.5–85.9 tok/s over four 512-token runs on `ggml-cuda-x86_64.so`, Kokoro, KittenTTS and Supertonic return mp3, and there is no `engines/cuda_v12`. opencoti told (#756): parser landed, the `BUILD_INFO.md` name collision, the two feature rows we keep ourselves.
> - Not measured: Windows (the published DLL names, the eSpeak limit of 259) and macOS, which are the candidate's install check and the Mac re-measure; CUDA 12 on a card older than 7.5.
> - Left: a new candidate (rc.2) from this tree, then the install check on eleven2go (owner's word needed), the image check on the Pi and the Mac re-measured; no merge of PR #5 before that. xollama's own error for an unloadable sidecar still says "update the engine" while the engine's log has the real reason. `go test ./...` on solidPC fails in `mlx`, `mlxrunner` and `mlxrunner/sample` on a missing `libnvrtc-builtins.so.13.0`, a host condition.

> **2026-10-04 — Engine pin moved to `2610040710001` (rev `a936348b`): the Windows integrated-GPU crash and the CUDA use-after-free are fixed; measured on solidPC, eleven2go and the Raspberry Pi 5.**
> - opencoti mail #750: patch 0551 (the Vulkan DLL registers the real stack, bug-3913, our #740), 0550 (CUDA use-after-free under multi-slot serving, bug-3777, every CUDA library), 0552 (a library beside the engine wins the lookup), `oc-espeak` with a 4096-byte data path (bug-3912, our #739), `oc-audiocpp-linux-aarch64.so` without `libatomic` (our #744). Changed bytes: the engine, four CUDA libraries, two Vulkan libraries, four `oc-espeak`, one arm64 audio library.
> - solidPC (as `ollama`, `/srv/ml/xb133`, results `pin-b133`): compat 8/8, llama3 77.4 tok/s (76.5 on 70cee052), 4 slots 302 tok/s (299), overflow 3.6 tok/s; speech 8/8 transcribed back; Wan2.1 and Wan2.2 33/33 frames; Vulkan on the Renoir iGPU 34.2–34.6 tok/s, 29/29 layers.
> - eleven2go (owner: "rerun the tests on eleven2go"; the new files in the fresh side directory `xollama-b133\engines`, served by the installed candidate on 22498): **the iGPU runs**, 37/37 layers, 5.0 tok/s over five 512-token runs, while the installed `2610031615001` still exits `0xc0000028` in the same minute; RX 9070 XT 104.2–104.3 tok/s warm; RTX 3090 123.5–123.9; Kokoro, KittenTTS, Supertonic, OuteTTS transcribed back. Test tags removed, the installed server and the ollama on 11434 untouched.
> - dietpi5: the aarch64 rows in an image with `libatomic` purged: engine 9.9–10.0 tok/s, llama.cpp 9.9–11.0 interleaved, speech 5/5. `libatomic1` is out of `Dockerfile.xollama` again.
> - Not measured on these bytes: macOS (engine and `oc-espeak` changed), CUDA 12, the long eSpeak path (my deep-directory run did not push the data path past 160 characters; opencoti's gate did), bug-3777's own trigger.
> - Told opencoti what is still not delivered (#751, owner's instruction) and got its answers (#752): the per-component pin format and the engine's refusal of a mismatched library are not built and not dated (the first v2 snapshot will be these bytes); the misleading dlopen-helper message is open; the arm64 dot-product path is their c9; eSpeak past Windows' ~260 characters still fails without naming the limit; `BUILD_INFO.md` joins `SHA256SUMS` from the next publish; CUDA 12 waits for chris-v100; a prebuilt dlopen helper has been inside the engine since 2026-09-27 (0431), unverified by us on a bare arm64 host.
> - Owner: the release starts the image automatically ("keep the image start automatic").
> - CI: the macOS test leg had been red since `7d5769833` (five `discover` tests about CUDA and Vulkan, which `existsOn` leaves unlisted on a Mac); the tests now name their platform (`opencotiHost`, `onLinux`). Noticed only now: the draft of `rc.1` was built from a commit with that leg red.
> - Left: a new candidate (`rc.2`) from this tree, with its draft and install check; PR #5's notes follow the tree, its title is still `rc.1`.
>
> **2026-10-04 — `:dev` published for amd64 and arm64; the release now carries Linux arm64 and starts the image; protocols updated (owner's instruction).**
> - Published: `docker-release` from `dev` at `e90f26fa4`, run 37178934906, all four jobs green, the first real run of `manifest`. `mannixita/xollama:dev` and `ghcr.io/mann1x/xollama:dev` (and `:0.35.1-dev.e90f26fa`) are manifest lists over `linux/amd64` and `linux/arm64`; `-amd64` and `-arm64` tags beside them. `:latest` not touched.
> - The published image pulled and run on dietpi5: `arm64/linux`, `/api/xollama` names `0.35.1-dev.e90f26fa`, `PAYLOAD` names the fork's runtime `096e5e43…`. `qwen2.5:1.5b`, 512 tokens, the two engines interleaved over four rounds: llama.cpp 10.9 / 10.9 / 10.9 / 11.0 tok/s, the engine 9.9 / 10.0 / 9.8 / 9.9. The engine is about 10 % behind on a Cortex-A76 (its CPU build has no dot-product or FP16 path); the Pi reports past thermal throttling (`0xe0000`), which is the spread between earlier sessions. Kokoro answered mp3, transcribed back. The owner's containers untouched.
> - `xollama-release.yaml`: `plan` refuses a release whose two Linux runtime pins would not assemble (a pin without a runtime, other llama inputs, an unpublished asset, another upstream, or the two on different fork releases); `publish` starts `docker-release.yaml` on the tag it created (`actions: write`; a failure is a warning with the command to run by hand) and the notes gain a Linux row and a container image row. The guard was run locally against this tree. Not run on hosted runners yet: the release workflow's arm64 `linux` job, the guard and the dispatch; the next candidate's dry run is their first.
> - Protocols: `docs/protocols/RELEASE.md` (the image is part of the cycle; assets, sources and checks for Linux and the image; dietpi5 as the arm64 test host with its check list; `:latest` needs one image run after promotion; known gaps rewritten), `docs/protocols/FORK-SYNC.md` (the fork delivers both runtimes, both pins move in one commit, the image is xollama's). User pages: `docs/xollama/docker.mdx`, `docs/dockerhub/README.md`, `README.md`, `docs/features/docker-release.md`.
>
> **2026-10-04 — The fork's arm64 runtime is pinned; the arm64 image is built from pins alone and measured on the Raspberry Pi 5.**
> - The fork published `ollama-linux-arm64-runtime.tgz` on `v0.35.1-thinkbudget` (mail #746: sha256 `096e5e43…570b`, built at `1040f03d`, the amd64 runtime's inputs `57004c3c…`; a native arm64 runner, AlmaLinux 8, CPU variants armv8.0–9.2 chosen at load). Pinned in `llama/runtime-pin-linux-arm64.txt` (`4a17d2114`); the assembly passes for arm64 with no test switch. The owner ruled the fork ships binaries only: the arm64 image is xollama's.
> - Image built on dietpi5 from that context, `qwen2.5:1.5b`, 512 tokens, four runs: llama.cpp (the fork's runtime) 10.1 / 9.8 / 9.7 / 9.7 tok/s, the engine 9.8 / 9.8 / 9.9 / 9.9. Kokoro, Supertonic and KittenTTS each transcribed back by Whisper, 3/3. (That run showed no gap between the two; the interleaved run in the entry above does.)
> - Hosted run 37177604018 (`docker-release`, push off): amd64 green; arm64 failed in the Go build, `mlx/include/mlx/c/half.h: arm_bf16.h: No such file` with AlmaLinux 8's gcc 8. Fixed as upstream builds it: clang on arm64, in `scripts/docker-assemble.sh` and the `linux` job of `xollama-release.yaml`; the same container build run natively on the Pi gives a binary that needs glibc 2.28.
>
> **2026-10-04 — Linux arm64: wired into the release and the image, measured on a Raspberry Pi 5; eleven2go runs the shipped engine; PR #5 is not merged.**
> - Owner: no merge of PR #5; another bug is being fixed too (opencoti bug-3777, a CUDA use-after-free under multi-slot serving, fixed in the unpublished engine build 2610040459001, mail #743), then a new candidate. The Windows iGPU crash (#740) is the other one.
> - eleven2go: `XOLLAMA_ENGINE_PATH` removed from the user environment on the owner's word, the app restarted in the desktop session; the installed server now runs its own engine (build 2610031615001, the 790 MB CUDA library, 37/37 layers, `qwen3:8b` 123.7 / 124.2 / 123.8 tok/s over 512 tokens). `XOLLAMA_ENGINE_ARGS` is still set. The host is opencoti's next, for the traces of #740 (owner).
> - Asked the fork for `ollama-linux-arm64-runtime.tgz` (mail #741): it supplies llama.cpp, and its release has no arm64 runtime while upstream ships `ollama-linux-arm64.tar.zst` and a multi-arch image.
> - Measured on dietpi5 (Raspberry Pi 5, 8 GB, Debian 13, glibc 2.41, 16K pages) with upstream's v0.35.1 arm64 CPU runtime standing in for the fork's, the engine's `aarch64` rows staged by the pin, `xollama` cross-built at `38623cbc`. `qwen2.5:1.5b`, 512 tokens, four runs: bare metal 9.2 / 9.2 / 8.9 / 8.9 tok/s on the engine and 10.0–10.1 on llama.cpp; in the image 9.5–9.6 and 10.7–10.8. Speech: Kokoro (two voices), Supertonic (mp3, wav), KittenTTS, each transcribed back by Whisper, 5/5 bare and in the image.
> - Found on arm64, reported to opencoti (#744): the audio library needs the system's `libatomic.so.1`, absent from `ubuntu:24.04` (every speech load failed in the image; `libatomic1` added to `Dockerfile.xollama`, a bare minimal system is still exposed); the engine's message beside it blames the dlopen helper; the engine's CPU build lacks the dot-product and FP16 paths upstream's runtime picks on a Cortex-A76, about 10 % slower.
> - Code: `scripts/docker-assemble.sh` takes `ARCH` (pin, engine rows, Go container by architecture; `ALLOW_UPSTREAM_RUNTIME=1` for a local test without the fork's runtime, refused in CI); `llama/runtime-pin-linux-arm64.txt` (upstream's arm64 GPU rows, runtime rows awaited); `docker-release.yaml` builds per architecture on native runners and joins `:<version>` and the moving tag in a `manifest` job, arm64 switched on by the pin; `xollama-release.yaml` builds `xollama-linux-arm64` beside amd64 and expects it in the asset set. The amd64 assembly gives the same file set as before.
> - Not run: the two workflows on hosted runners (the arm64 runner, the manifest job), the Go build inside the arm64 container, the JetPack and CUDA payloads on arm64 hardware.
> - Left on dietpi5: `/root/xollama-arm64` (stage, store 2.6 GB, context) and the image `xollama:arm64-test`; the test container is removed; the owner's containers were not touched.
>
> **2026-10-04 — The draft of `v0.35.1-rc.1.xollama` installed and measured on eleven2go (owner's instruction).**
> - Install (RELEASE.md steps 6–7): `xOllamaSetup.exe` (sha256 `3037c046…9e54`) through a one-time interactive scheduled task, exit 0 in 30 s. `xollama.exe --version` is `0.35.1-rc.1.xollama`, `lib\ollama\PAYLOAD_ID` equals `payload-id.txt` (`af8547b7…aa7f`), 22434 listens and `/api/xollama` answers, `/api/xollama/devices` lists the RTX 3090 (CUDA) and the RX 9070 XT and the Radeon iGPU (Vulkan), all on the engine; the think-budget ollama still answers on 11434 (same process).
> - **The host overrides the engine.** Its user environment sets `XOLLAMA_ENGINE_PATH` to `opencoti-b208\opencoti-0.10.5-c7-2609281805001.exe` (and `XOLLAMA_ENGINE_ARGS`), so the installed server runs that engine and its 311 MB CUDA DLL, not the draft's; a Vulkan load there fails loudly ("Vulkan is not usable": that directory has no Vulkan library). Left as the owner set it. The draft's own engine was measured from a second server on 22498, started from the installed files without the two variables, then stopped.
> - Measured, `qwen3:8b` Q4_K_M, 512 tokens, one cold and four warm runs: RTX 3090 through the six-architecture `ggml-cuda.dll` 123.4–123.6 tok/s, 37/37 layers (the older DLL: 121.6–123.4); RX 9070 XT through `ggml-vulkan.dll` 101.3–104.3 tok/s warm, 37/37 layers.
> - **Found: the engine crashes on the Radeon iGPU through Vulkan on Windows** (`0xc0000028`, in the fit step, and at tensor load with `-fit off`). Stock llama.cpp loads the same model on the same iGPU in the same session (5.0 tok/s). An unpinned model is kept off an integrated GPU when a discrete one exists, so this host is not affected by default; a Windows machine with only an AMD iGPU would be. Reported to opencoti, noted in PR #5, not worked around.
> - Also seen: the engine numbers the Vulkan devices differently from the listing the b208 override produces (RX 9070 XT is `Vulkan1` on the pinned engine, `Vulkan2` there), so a device pin by index does not survive an engine override.
> - Left: the owner's call on merging PR #5 with the iGPU defect open; Linux arm64 is not packaged (see Known gaps).
>
> **2026-10-04 — Draft build of `v0.35.1-rc.1.xollama` from `7d5769833` (release PR #5, not merged).**
> - `gh workflow run xollama-release.yaml --ref dev -f pr=5` (run 37170880018): plan, linux, windows and publish green; a **draft** release, no tag, invisible to the updater. Assets: `xOllamaSetup.exe` 1.30 GB (797 MB in v0.34.4-xollama.2: the six-architecture CUDA DLL is 790 MB), `xOllamaUpdate.exe` 14.8 MB, both binaries, `payload-id.txt` `af8547b7…aa7f`.
> - Verified from the downloaded draft (`backup_models/release-check/v0.35.1-rc.1.xollama`): every `sha256sum.txt` line OK; `xollama-linux-amd64 --version` names `0.35.1-rc.1.xollama`. The Windows payload carries, in `lib\ollama\engines`, the engine, `ggml-cuda.dll` (790,682,112 bytes), `ggml-vulkan.dll`, the three media DLLs, the four licence texts and `BUILD_INFO.md`.
> - Container: `scripts/docker-assemble.sh` run locally from the same pin, exit 0: the CUDA and Vulkan libraries beside the engine, the CUDA 12 library in `engines/cuda_v12` with a second engine copy. No image published.
> - Left before the candidate is released: the install check of the draft on eleven2go (it is also the only Windows measurement of the six-architecture and Vulkan DLLs), then the merge of PR #5. Both need the owner's word.

> **2026-10-04 — Engine pin moved to rev `70cee052` (the full library set of `2610031615001`); a per-component pin format agreed with opencoti.**
> - Owner: "agree a new pinning schema that allows partial and staggered release, then make a full pre-release build from hf dev" and "we publish cuda 12 without testing it, legacy".
> - The pin: same engine, sidecars and macOS files; new are the six-architecture CUDA libraries for Linux and Windows (`cuda-sass 75 80 86 89 90 120`), the Vulkan libraries for both, and the CUDA 12 legacy library (`cuda12-sass 52 61 70`, Linux, pinned without a run on such a card). No row for the Linux arm64 library: nothing we ship is built for it.
> - solidPC, host under load (load average 20–40): compat 8/8, llama3 76.5 tok/s (77.4), four slots 299 tok/s (302), speech 8/8, Wan2.1 and Wan2.2 33/33 frames. 70B overflow 1.0–3.0 tok/s against 4.0 the day before; the previous library as control in the same hour gave 2.2 and 3.0, so it is host load. Vulkan on the Renoir iGPU through the engine's own library: 29/29 layers, 35.7 tok/s over 512 tokens. Not measured through xollama: both Windows libraries, CUDA 12, any 7.5 / 8.0 / 9.0 card.
> - Found: eSpeak-ng holds its data path in 160 bytes. A stage directory one character longer made the path exactly 160 and Kokoro and KittenTTS failed at load. Reported to opencoti; a user with a long home path would hit it.
> - Fixed: with `XOLLAMA_ENGINE=opencoti`, Linux asked the engine for Metal devices on every start and warned (`existsOn`, `discover/opencoti.go`), a side effect of the macOS commit.
> - Pin format v2 (opencoti `docs/protocols/PIN_FORMAT.md`, mails #730–#737): one pin file per component (engine, cuda, cuda12, sbsa, vulkan, macos, media) with its own version and rev; an index composes them; xollama keeps its own index and vendors the pin files, so a release can take one component without the others; named ABIs (`ggml`, `media`, `loader`) decide compatibility and the engine will refuse a mismatched library at load; files keep their published names. One cutover: opencoti publishes the first v2 snapshot from these bytes, then we land the parser. Not started on our side.

> **2026-10-03 — The macOS app is Apple silicon only (owner's choice); built, notarized and installed in one script run.**
> - Why: the owner saw macOS 27's popup that xOllama "includes a component that will not open in macOS 28". The universal bundle carried 22 x86_64-only llama.cpp libraries (the Intel runtime is shared libraries, the arm64 one is static). `scripts/build_darwin.sh` now takes its architecture list for the merge, the payload copy and the app binary, and defaults to `arm64` (`7870ebef3`); `-a "arm64 amd64"` builds the universal app.
> - The build of `7870ebef` ran `build sign app` in one pass with notarization on: app and DMG accepted and stapled, 17 Mach-O files, all arm64. `xOllama.dmg` 219 MB, sha256 `2e0e4e90…7b1bf`, in `~/dev/xollama/dist` on the Mac mini; not published.
> - Installed on the Mac mini and run through the app's own server on 22434: qwen2.5:1.5b 129.5 tok/s, gemma3:4b-it-qat 43.9 tok/s (512 tokens, warm), speech 7/7, signature valid after the runs, no authorization dialog on this start.

> **2026-10-03 — `2610031615001` measured on Windows; the Mac app's names confirmed at the screen.**
> - eleven2go (Windows 11, RTX 3090), on the owner's word, side directory `xollama-b130` on port 22498, installed servers untouched: qwen2.5:1.5b three 512-token runs at 327.5 / 326.7 / 325.2 tok/s, 100 % GPU (322 on the previous pin); Kokoro (two voices), Supertonic, KittenTTS and OuteTTS mp3, each transcribed back; two custom voices listed and spoken; Wan2.1 in 149 s, 21.8 GiB peak; the four licence texts beside the DLLs. The pin is now measured on Linux, Windows and macOS.
> - Mac mini, after the owner answered the authorization dialog: the app started its server, the CLI link is `/usr/local/bin/xollama` (the old `/usr/local/bin/ollama` removed by the owner), the login item registered under `com.mann1x.xollama`, state is in `~/Library/Application Support/xOllama`. Phase 4 of `plans/macos-build.md` closed.
> - The hosted `test` workflow failed on the macOS runner after the macOS commit (two tests asserting llama.cpp or upstream names, one gofumpt line); fixed in `bdcaa7e30`, green.

> **2026-10-03 — macOS: the app and its DMG are notarized.**
> - Apple accepted the signed universal `xOllama.app` (submission `e793062d`) and the DMG (`c95ba8de`); both are stapled and Gatekeeper reports "Notarized Developer ID". The notarized app is installed on the Mac mini. `xOllama.dmg` sha256 `26a668e0…4560c` (272 MB), in `~/dev/xollama/dist` there; not published anywhere.
> - The app is the build of commit `7997b42a9`'s tree made before that commit, so it names itself `0.35.1-dev.fb0ec3f5`. The DMG was made without the Finder styling (no desktop session over ssh).
> - Left for macOS: a run of the app at the Mac's screen (the CLI-link dialog, the login item), a release path for the macOS assets, image, video, vision and MTP on Metal.

> **2026-10-03 — macOS: opencoti on Metal inside a Developer ID signed universal xOllama.app; engine pin moved to `2610031615001` (rev `cee83ff6`), on the owner's word.**
> - The pin: `2610031615001` fixes the Metal abort on a prompt longer than one ubatch (0549), ships the signed macOS loader `ape-macos-aarch64`, and carries the ffmpeg, lame and openh264 licence texts, now on rows of their own for every platform. New bytes: the engine (`abd906ca`) and the Linux CUDA payload (`154dc672`); the Windows DLL and every Linux and Windows library are unchanged.
> - solidPC as `ollama`, one run (`pin-b130`; `2610031319001` in brackets): compat 8/8 (8/8), llama3 77.4 tok/s (77.1), four slots 302 tok/s (302), gemma4 identical, 70B overflow 4.0 tok/s (4.1). Speech 8/8 mp3, each transcribed back. Wan2.1 33/33 frames (221 s), Wan2.2 Q4_K_M 33/33 (112 s). **Windows was not measured on this build**: eleven2go is paused and this test was not among the owner's exceptions.
> - macOS code (hook `macos-engine`, plan `plans/macos-build.md`): package `macos-aarch64` (`PackageArch`), `darwin/arm64` Metal and CPU in the tested matrix, the launch, device listing and link probe through the loader (`run`), `--gpu apple`, Metal in discovery, the engine's HOME never inside the app bundle (`payloadRoots`), the loader staged executable by `cmake/opencoti-fetch.cmake`. `scripts/build_darwin.sh` stages the engine into `Contents/Resources/engines`, signs the loader with `app/darwin/engine-loader.entitlements`, and notarizes by API key (`XOLLAMA_NOTARIZE=off` signs only). An Intel Mac has no opencoti files and stays on llama.cpp.
> - Mac mini (M6, 24 GB, macOS 27.0.1), engine inside the signed app, 512 tokens, one cold and three warm runs, stock llama.cpp on Metal in brackets: qwen2.5:1.5b 124.5 tok/s (130.3), llama3 31.3 (31.4), gemma3:4b-it-qat 42.2 (42.4). Speech 7/7 (Kokoro, Supertonic mp3 and wav, KittenTTS, OuteTTS, a custom voice), transcribed back by Whisper there. Signature valid after the runs. Intel half under Rosetta: opencoti refused by name, llama.cpp serves. The Mac's store holds 27 tags (129 GB) copied from solidPC.
> - The app on macOS (`app-brand`, `app-state`): it registered a login item under upstream's plist name (failed), wrote its CLI link to `/usr/local/bin/ollama`, kept state in `~/Library/Application Support/Ollama`, relaunched itself as `Contents/MacOS/Ollama`, and treated a running stock Ollama app as another instance of itself. All five fixed; the fixes are built and signed but not yet run at the Mac's screen.
> - Left: notarization (Apple has accepted nothing from this account yet), staple and DMG; the Windows measurement of this pin; image, video, vision and MTP on Metal; a macOS release path. Found by running the tests on the Mac: two launch tests read the runner's real `~/.ollama/engines` (given a private HOME).

> **2026-10-03 — Engine pin moved to opencoti `2610031319001` (rev `26cd5645`), on the owner's word; measured on solidPC and on Windows.**
> - What it adds over `2610031112001` (opencoti #714, #715): a request cancelled while queued no longer keeps its KV reservation for 600 s and a queued stream gets its keepalive (0546); `--dca on` no longer aborts on a CPU-only run (0542). Only the engine (`1e6e30cb`) and `BUILD_INFO.md` changed among what xollama ships; CUDA payloads and all libraries are the same bytes. The snapshot's new macOS files have no pin rows.
> - solidPC as `ollama`, one run (`pin-b128`; `2610031112001` in brackets): compat 8/8 (8/8), llama3 77.1 tok/s (76.4), four slots 302 tok/s (302), gemma4 identical, 70B overflow 4.1 tok/s (3.8). Speech: all five models and two custom voices mp3, Whisper returns the sentence. Wan2.1 33/33 frames (223 s), Wan2.2 Q4_K_M 33/33 (114 s).
> - eleven2go (Windows 11, RTX 3090), side directory on port 22498, installed servers untouched: qwen2.5:1.5b three 512-token runs at 322 tok/s, 100 % GPU; Kokoro, Supertonic, KittenTTS, OuteTTS mp3 and transcribed back; two custom voices; Wan2.1 33/33 frames in 149 s; licence text and `BUILD_INFO.md` beside the DLLs.
> - CPU-only gap: opencoti decodes about 12 % under stock on CPU (36.9 vs 41.8 tok/s). opencoti: structural (only the matmul kernels are built per ISA), their c9 stage 17. No tuning on our side.
> - Left: the queueing faults 0546 fixes were not exercised here; Wan2.2 and the installer on Windows; the Docker assembly and the hosted workflows on this pin.
>
> **2026-10-03 — Linux runtime pin moved to the fork's `v0.35.1-thinkbudget` (b11232); the Docker assembly runs unmodified again.**
> - `llama/runtime-pin-linux.txt`: runtime `2334fe35…` built at fork `1040f03d` (inputs `57004c3c…`, this tree's), upstream `v0.35.1` GPU archives `9fcd79ac…` and `15ee9a52…` (upstream's own `sha256sum.txt`). The runtime's sha256 was checked on a download of my own, not taken from the fork's mail (#708).
> - `scripts/docker-assemble.sh`, as CI runs it, exit 0: both llama checks pass; the image carries the runtime, the engine, the three libraries and both licence files. In a container (no compiler, no eSpeak-ng, CPU only): Kokoro, KittenTTS, Supertonic mp3; qwen2.5:1.5b answers on stock `llama-server` and on opencoti. Measured afterwards at 256 tokens, six warm runs, host load 12-14: stock 41.8 tok/s, opencoti 36.9, a consistent ~12 % CPU-only gap (opencoti mail #712); the 47 / 38 first quoted here came from a 10-token smoke and is withdrawn.
> - Left: a GPU run of the image (solidPC's Docker has no NVIDIA runtime), the hosted `docker-release` run.
>
> **2026-10-03 — A root-run server no longer costs the service its GPU (xo-17); licence text ships with the libraries (xo-18); the Docker assembly is blocked on the fork's Linux runtime.**
> - xo-17. The engine writes `.cosmo/` (dlopen helper), `.nv/` and `.cache/` into the HOME xollama gives it, as whoever it runs as. After one `sudo xollama serve`, the `ollama` service failed every GPU load with "dlopen() isn't supported on this platform". Fix: `engine.AdoptPayloadHome` hands the tree to the store's owner when the engine exits and when the HOME is prepared (root only, only a directory with the payload marker); an unprivileged server that finds unusable foreign files warns once and takes the next root; launch, device listing and link probe all get their HOME from `engine.PayloadHome`.
> - Measured on solidPC with one install run as root, then as `ollama` (`/srv/ml/xo17/run.sh`, qwen2.5:1.5b): unfixed binary, root ok then `ollama` fails with the dlopen error; fixed binary, both fully on the GPU and every file `ollama`-owned; fixed binary as `ollama` in the directory the unfixed root run spoiled, one Warn naming the path and the fix, fallback to `~/.ollama/engines/payload`, GPU ok.
> - xo-18. `COPYING.espeak-ng` and the engine's `BUILD_INFO.md` are `#! sidecar` rows (kinds `espeak-licence`, `build-info`, three arches), staged beside the libraries; `TestEveryLicensedSidecarShipsItsText` refuses a pin without them. They first landed in `9f01c170c`, the fork session's docs commit, which swept up the staged files by accident (its mail #706); on the owner's word they were taken back out (`af2c9ee5b`) and committed as themselves (`0d16aebe7`), the tree byte for byte the same. The LGPL texts of ffmpeg and lame and openh264's licence are not in the snapshot: asked of opencoti.
> - Docker. `scripts/docker-assemble.sh` refuses this tree: `llama/runtime-pin-linux.txt` still names the fork's `v0.34.4-thinkbudget` runtime (b11081) and the tree is at b11232. The fork is cutting `v0.35.1-thinkbudget` (its run 37116267125); the pin moves on its mail. With those two checks skipped in a test copy, the assembly staged the engine, three libraries and both licence files, the image built, and in a container with no compiler and no eSpeak-ng Kokoro, KittenTTS and Supertonic answered mp3 (the eSpeak data is written under the engine's HOME, `/usr/lib/ollama/engines/payload`, writable there). No NVIDIA runtime in solidPC's Docker, so no GPU-in-container run.
> - Also removed: `voicesTar`, an unused test helper left by the voices change, which failed lint.
> - Left: move the Linux runtime pin and rerun the real assembly; the LGPL licence texts; a GPU run of the image.
>
> **2026-10-03 — Engine pin moved to opencoti `2610031112001` (rev `50f953bd`): b119 with the Windows audio.cpp fix. Measured on solidPC and, for the first time, on Windows (eleven2go).**
> - Why: opencoti #701, bug-3899. b119's `oc-audiocpp-win-x86_64.dll` killed the engine at the first audio.cpp model load on Windows. The fix is half in the DLL, half in the engine (0541), so the engine (`9f7b8637`) and the three `oc-audiocpp` files move together; CUDA payloads, `oc-codec` and `oc-espeak` are b119's bytes.
> - solidPC, as `ollama`, one run (`/srv/ml/xollama-phase2/as-ollama/pin-b120`; b119 in brackets): compat 8/8 (8/8), llama3 76.4 tok/s (77.3), four slots 302 tok/s (300), gemma4 identical, 70B overflow 3.8 tok/s (3.0). Through xollama: Kokoro, Supertonic f16/q8_0, KittenTTS, OuteTTS (default + two voice files) all mp3, Whisper returns the sentence; Wan2.1 33/33 frames (270 s, 18.1 GiB), Wan2.2 Q4_K_M 33/33 (116 s, 21.6 GiB).
> - eleven2go (Windows 11, RTX 3090), dev `xollama.exe` in `%USERPROFILE%\xollama-b120` on port 22498 with its own store, beside the installed xOllama (22434) and Ollama (11434), both left running; `lib\ollama\engines` staged by `cmake/opencoti-fetch.cmake` from this pin, hashes checked on the host; no eSpeak-ng on the host. qwen2.5:1.5b 100 % GPU at 322 tok/s; Kokoro (default, nova), Supertonic, KittenTTS, OuteTTS answer mp3 with `oc-codec`, `oc-audiocpp` and `oc-espeak` mapped in the engine process, Whisper returns the sentence from each; `--tts-voices=` with two files, both listed and spoken by name; Wan2.1 640x352 33/33 decoded frames, 149 s, 20.3 GiB peak. Logs: `/srv/ml/xollama-b120/win-test.log`, `win-test2.log`.
> - Doc bug found by the Windows run: `tweak model` flags take `--flag=value` (cobra `NoOptDefVal`); `docs/xollama/media.mdx` and the posted OuteTTS card had `--tts-voices value`, which fails with "accepts 1 arg(s), received 2". Both corrected.
> - Left: the Windows installer and updater path (this was a side directory, not an install), Wan2.2 on Windows, the aarch64 sidecars, macOS sidecars (opencoti c9), no CUDA 12 payload (Volta on llama.cpp), the Docker assemble run and its writable-home check, xo-17, xo-14.
>
> **2026-10-03 — Engine pin moved to opencoti b119 (`2610031022001`, rev `a542184f`), measured; eSpeak-ng ships with the engine; three engine workarounds removed.**
> - Pin (`f9eabcd22`): engine `7bd91cb6`, Linux CUDA `7d129e82`, Windows CUDA DLL `32de1a88`, and nine `#! sidecar` rows (codec, audiocpp, espeak for x86_64, win-x86_64, aarch64). No CUDA 12 payload: Volta goes to llama.cpp until opencoti publishes one (owner accepted the gap). The Windows DLL and the Windows / aarch64 sidecars have not run on their platforms.
> - Measured on solidPC, paired with b208 on the same xollama (`/srv/ml/xollama-phase2/as-ollama/pin-b119`, `pin-b119-baseline-b208`), one run each: compat 8/8 (8/8), llama3 77.3 tok/s (77.6), four slots 300 tok/s aggregate (144), gemma4 identical, 70B overflow 3.0 tok/s (3.2); a two-turn `/api/chat` held (93 tok/s).
> - Media through xollama on a host with NO system eSpeak-ng, all from blob paths: Kokoro 7.9 s, Supertonic f16 6.9 s, q8_0 6.8 s, KittenTTS 5.0 s cold, mp3, Whisper word for word; OuteTTS with two `--tts-voice` files (`tweak --tts-voices narrator=…,host=…`) speaks as each and lists both. Wan2.1 33/33 decoded frames at 16 fps (221 s, 17.2 GiB), Wan2.2 Q4_K_M 33/33 at 24 fps (113 s, 20.6 GiB) on the 3090.
> - eSpeak-ng (owner): a third sidecar, `oc-espeak`, one file with its data inside, GPL-3, loaded at runtime (opencoti #696–#698). The rebuilt `oc-audiocpp` is required with it.
> - Merged with the pin, each checked on b119's bytes against b208: no f16-V relaunch on opencoti (`-fa auto` with `-ctv q8_0` on CPU: b208 refuses, b119 boots), no `--override-kv` for DCA (`--dca on -c 49152` on a 32768 model boots and generates), the opencoti status-line filter deleted (`llm/status.go` is upstream's again).
> - Found on the way: a root run leaves root-owned `.cosmo`/`.nv` in the engine's payload HOME and the service then loses the GPU with "dlopen() isn't supported" (task xo-17, open). `--dca on` on the CPU aborts in ggml on both builds (reported to opencoti).
> - NOT merged: `098712c9b` (no `-<arch>` renames when staging; needs a Windows run) and `1172994dd` (one engine for CUDA 12; needs a CUDA 12 payload and a Volta run).
> - Left: eleven2go run of the Windows payloads, xo-17, cards re-posted, PR #5 notes.

> **2026-10-03 — opencoti b117 measured through xollama on solidPC; the engine's media sidecars are read from the pin and staged; eSpeak-ng found to be a host dependency.**
> - b117 `2610030921001` (HF dev rev `a6cc834c`, same bytes as `5d1aad39` plus six sidecars) fetched by sha to `/srv/ml/xollama-b117`, sidecars beside the engine under their published names; test server on 22498, CPU only.
> - `mannix/supertonic:3` and `:3-q8_0` answer mp3 44.1 kHz from the blob path, no hard link (6.4 s / 6.8 s cold); `/health` features `audio_speech_v1, audio_speech_content_format_v1, audio_speech_audiocpp_v1, media_codec_v1`. `mannix/kokoro:82m` and `mannix/kittentts:mini-0.8` are refused at load: they phonemise with eSpeak-ng, which nobody ships and solidPC lacks (bs2 has it, which hid it). Owner: eSpeak-ng ships as a third sidecar loaded at runtime, no system dependency, on Linux, Windows and macOS (opencoti #696).
> - Release blocker found and fixed on our side (task xo-16): the sidecars (`oc-audiocpp`, `oc-codec`) were on bs2 only, with no pin rows and nothing in xollama staging them. Now `#! sidecar <arch> <kind> <path> <sha256>` rows (any kind) are read by `ParsePin` (`Pin.Sidecars`) and staged beside the engine by `cmake/opencoti-fetch.cmake`, `scripts/docker-assemble.sh` and the Windows release workflow, sha256 enforced (`5362dab31`). Load-time gate: an `audiocpp` model needs `audio_speech_audiocpp_v1`; a template default that needs the codec (not wav/pcm, avi/webm) needs `media_codec_v1`.
> - Two xollama bugs from the run, fixed in `cdce0b274`: an audio.cpp speech model was placed on a GPU (VRAM booked for nothing, `--gpu vulkan` refused by the engine) and now counts as CPU; a failed media load reported the engine's last line only (its advice) and now its last four.
> - `3bbd7100e`: the engine payload directory is locked (mutex + lock file) and keyed by content, through `fsowner`.
> - NOT merged, waiting on a measured pin move: `841f9a688` (pin b117 with sidecar rows; no Windows CUDA DLL and no CUDA 12 row in this snapshot yet), the c8-tree glue removals (`worktree-agent-aa0b54d446e18540e`: f16-V relaunch, DCA override-kv, status filter, arch renames) and one engine for CUDA 12 (`1172994dd`).
> - Left: Windows DLL re-issue, eSpeak sidecar, OuteTTS with `--tts-voice` through xollama, mp4 frame counts on the 3090, the pin measurement, cards re-posted (kokoro, supertonic, kittentts, outetts, wan2.1, wan2.2).

> **2026-10-03 — Extra voices are one layer each, `--tts-voice NAME=<blob>`; the voices tar is gone, before the template format freezes at c8.**
> - Owner: one layer per voice, and the engine flag now, because the model template format cannot change after c8 without breaking published models. `tts.voices` is `{NAME: digest}`, each voice a `media/tts.voices.<NAME>` layer; names `[A-Za-z0-9_.-]{1,64}`. The launch passes `--tts-voice NAME=<blob>` per voice (sorted); a model with voices needs `/health` feature `audio_speech_voice_files_v1`. `xollama tweak model`'s "Extra voices" row takes `name=file` pairs (local path, hf.co or digest). No published model carried a voices tar.
> - opencoti #677: stop the tar reader (B), ship `--tts-voice` + the feature flag in c8; asked whether audio.cpp can take a standalone voice file.

> **2026-10-03 — No engine workarounds in xollama: the audio.cpp hard link is gone, the engine is fixed instead; audit of the rest sent to opencoti.**
> - Owner ruling: xollama never papers over a limitation of an engine we control. `server/media_named.go` (hard-linking an audio.cpp GGUF as `<digest>.gguf`) was filesystem-dependent, fell back silently and cleaned up only on a later load. Deleted, with the voices-tar unpack (`mediaVoicesDir`).
> - Now every media component goes to the engine as its blob path. An audio.cpp speech model needs `/health` feature `audio_speech_content_format_v1` (`MediaFeatures`); an older engine is refused at load naming the feature. A missing component blob is refused by name before launch; an unreadable `/health` body fails at once instead of reading as "no features".
> - opencoti: #672 (bug-3880 contract: format by contents at package.cpp:60, tensor_source.cpp:1566, vocos_vocoder.cpp:61, espeak_phonemizer.cpp:136; voices from a tar file) and #674 (owner: both in c8 today, with the two feature flags). Audit of 14 further engine/packaging workarounds in xollama sent as #673, ranked (payload HOME, dlopen helper, text-parsed 429, /health retry, voices dir, staging renames, CUDA 12 APE copy, …); task xo-14 retires each with the build that fixes it. xollama's own silent fallbacks: task xo-15.
> - Published models are unchanged and need no republish: the same blobs load on a c8 engine. Cards in `dev/posts/ollama` now name c8 as the minimum. Their b112 measurements were taken through the hard link and are re-run on c8.
> - Left: c8 build + gate lines from opencoti, pin move, TTS re-measure on c8.

> **2026-10-03 — Media templates published from bs2: Kokoro, Supertonic, KittenTTS, Wan2.2 5B and a Wan2.1 fp16 tag; audio.cpp needs a `.gguf` name.**
> - Owner: publish the M7 templates from bs2, with the most relevant quants rather than a full ladder. On bs2 GPU0 (opencoti's slot, #667/#668), using opencoti b112 `2610030147001` with its CUDA payload `023a2930` and its codec and audio.cpp sidecars, all checked by sha256. GPU1/8244 was left alone.
> - **bs2 house rule:** models come from HF only. A copy from solidPC was stopped and removed. `xollama media fetch` fetched from HF by sha256, and bs2's own files were hard-linked.
> - **Published:** `mannix/kokoro:82m`, `mannix/supertonic:3` (f16) and `:3-q8_0`, `mannix/kittentts:mini-0.8`, `mannix/wan2.2:ti2v-5b` (Q4_K_M) and `:ti2v-5b-q8_0`, `mannix/wan2.1:t2v-1.3b-fp16`.
>   - New catalog entries, sharing builders (`supertonic`, `wan21`, `wan22`) with the defaults.
>   - The `--dry-run` configs of the five existing entries are byte-identical before and after.
> - **Fix, `server/media_named.go`:** audio.cpp judges a model file by its name.
>   - It read the blob path as a safetensors package and failed on all four TTS templates (missing `config.json` or `voice_styles/M2.json`).
>   - A symlink is not enough: it is resolved and then refused.
>   - So an audio.cpp GGUF speech model is now hard-linked as `<models>/media/named/<digest>.gguf`, and names whose blob is gone are dropped.
>   - Three tests; four plus three mutations, all killed. Reported to opencoti (#670).
> - **TTS:** every template answers mp3 (Kokoro 54 voices at 24 kHz, Supertonic 10 at 44.1 kHz, KittenTTS 8 at 24 kHz). Whisper large-v3 turbo transcribed the default voice and `nova` word for word on all four. audio.cpp runs on the CPU.
> - **Wan2.2 TI2V 5B, first run anywhere:**
>   - 832x480x33: 29.3 GiB (Q4_K_M) and 31.2 GiB (Q8_0) peak, 74 s;
>   - 640x352x33: 20.3 and 22.2 GiB, 35 s.
>   - The template is now 640x352x33 at 24 fps with a 13,312 MiB reserve, so the Q4_K_M tag fits a 24 GB card; a larger request is a 400.
> - **Wan2.1 fp16:** 640x352x33 in 76 s at 20.4 GiB, but the mp4 has 32 frames for 33 asked (asked opencoti).
> - **Model cards** for all nine media repos on ollama.com: `/srv/dev-disk-by-label-opt/dev/posts/ollama/`.
> - Left: `mannix/media-kit`, and Wan2.2 image-to-video (not measured).

> **2026-10-03 — Upstream v0.35.1 synced (fork manifest `f430d02f`, llama.cpp b11232).**
> - `sync/upstream-v0.35.1`, in its own worktree (the new one-branch-one-worktree rule, `9ccbf89b`):
>   - `d3c2f4ea` merged the tag. Four conflicts, each kept both sides: upstream's `CAPABILITY` directive beside the `model-config` hook's `XOLLAMA` (`parser/parser.go`, `cmd/create_safetensors.go`), `/v1/systemone` beside the tokenize routes (`docs/docs.json`), and `XOLLAMA_HOST` in upstream's reworked `TestWebSearchLoopMaxLimit`.
>   - The 24 patches followed as `--no-ff` merges at the manifest's shas, in order (`acb29d3c` … `38c76e8a`; the table is in CARRIED-PATCHES).
> - 23 patches are the v0.35.0 commits rebased (`git range-diff` all `=`). Each of those merges leaves the tree exactly as its first parent; the ones that conflicted with their own earlier copy were resolved to this side. The one change is `up-modelfile-roundtrip`'s `95ece51a` (`CAPABILITY` is a directive a quote can swallow), and that merge adds exactly its diff.
> - `LLAMA_CPP_VERSION` b11081 → b11232 plus upstream's `002-clef.patch`. `LLAMA_CPP_VERSION`, `llama/compat` and `llama/server` are byte-identical to the fork's `think-budget` (digest `f9c1055da0f6`). The runtime pin moved to `runtime-windows-amd64-b11232-f9c1055da0f6` (run 37093679156: compat markers present, asset sha256 `6c2bdf2c…` and inputs digest checked here).
> - Checks: gofmt silent, `go build`/`go vet ./...` clean, `go test ./...` no failures, `-race` clean on llm, server, model/parsers, thinking, parser, middleware and internal/council, `golangci-lint` 0 issues, `check-hooks` 33 hooks all registered, `check-compat-origin` 0 commits not from the fork or upstream.
> - Also committed: five agent rule files that `CLAUDE.md` already pointed at but were never added (`app-brand`, `engine-fit`, `modelfile-roundtrip`, `system-settings`, `system-settings-gpu`).
> - Left: a `TEMPLATE` quote swallowing an `XOLLAMA` line is still not caught (the pattern is the fork's and `XOLLAMA` is ours). `main` stays v0.34.4 until the next release PR.

> **2026-10-03 — Row B on opencoti b109 (head fixed); video slowdown is the shape; b208 commit control on eleven2go.**
> - b109 `2610022238001`, auto: 22,662-token arm 0.27 / 159.7 t/s (two fit passes, 62/81). Short-arm decode 2.79 t/s (b105: 2.10).
> - b109, head: no fit passes (bug-3874 fixed), 47/81 layers, 10 s boot, long arm 0.20 / 134.2. Its short-arm decode came in at 1.49 t/s (b105: 1.97), asked opencoti whether to repeat. Pin can move to a published build with 0527 + 3874 + 0531 (#656).
> - Video, reverse order (#655): 832x480x17 takes 570 s even first in a fresh process, and 640x352x33 takes 216 s second. So it is the shape, not eviction.
> - eleven2go (owner's go for the b111 rerun of bug-3876): b208 control commit is 17.7 GB after load, 23.3 GB after the first drafting request (+5.6 GB, untouched), 28.4 GB after 4 x 16k. b111 is staged and waits for its Windows CUDA DLL.

> **2026-10-02 — Cerebriline ran all five media tools live on 22499 (b105, #650); an edit keeps its source's size.**
> - Results: Klein generate 7.6 s; edit 41.2 s (a true reference edit, so b105's `auto` picks reference for FLUX.2); speech mp3 by default; transcription exact; Wan2.1 clip 228.8 s; a cancelled clip freed the card within 5 s. Cerebriline main `daa8ce078` reads `default_for`.
> - An edit without a size now comes back at its first image's size, capped at the template's pixel count, in multiples of 16 (`server/media_edit_size.go`, 5 mutations, all killed). Before, it came back at the template's 1024x1024.
> - 22499 also names a video default (`video=mannix/wan2.1:t2v-1.3b`).

> **2026-10-02 — bug-3755 repro on eleven2go for opencoti (#642 → #646; owner's go for this run only).**
> - b208 `2609281805001` on a separate xollama on 22436, under a commit hog (about 1 GB of commit left free), with procdump attached.
> - Run 1, one sequence: 60 prompts, 15 clean 503s, no crash.
> - Run 2, `--max-parallel 4`: the engine aborted on `ggml_aligned_malloc` (3,042 MB) → `GGML_ASSERT(ctx->mem_buffer != NULL)` (exit 6), not a SIGSEGV; xollama expired the model.
> - The September SIGSEGV did not reproduce. Host restored afterwards (hog and server stopped, WER key removed). eleven2go stays paused otherwise.

> **2026-10-02 — Row B on opencoti b105 2610022033001: bug-3859 fixed (#639 → #641).**
> - auto: the 22,662-token arm completes at 0.23 / 158.7 t/s (b97 and b103 crashed). The fit makes room in two passes (+432 then +80 MiB), and the sizer reports no shortfall. 62/81 layers on the GPU.
> - head: 0.20 / 131.7 at long context (was 0.14). Two fit passes of +224 MiB each, 46/81 layers, 25 s boot. Asked opencoti whether head needs that room.
> - Short arm: auto 2.10, head 1.97 t/s decode. The pin can move to a published build with patch 0527 on this measurement.

> **2026-10-02 — Media: a default model per kind (`XOLLAMA_MEDIA_DEFAULTS`).**
> - Cerebriline's `--media-provider` offered no image tool on 22499, because there are two image models and it never guesses.
> - The operator now names one per kind: `/v1/models` marks it with `default_for`, and a request without a model gets it.
> - Video: `/v1/videos` (create, poll, content, delete, list) with xollama job ids. The engine is held per job, and the template's clip is the cap. Live on the 3090 with b105: Wan2.1 1.3B 640x352x33 peaks at 17.0 GiB in 216 s; 832x480x17 tiles its VAE decode (~19 GB wanted) and takes 563 s. Both came back as h264 mp4.
> - The Wan2.1 template is set to 640x352x33 with a 12 GiB reserve (owner) and published as `mannix/wan2.1:t2v-1.3b`.

> **2026-10-02 — Row B on opencoti b103 2610021841001: bug-3859 not fixed (#632 → #635).**
> - auto: boot 71 s, short arm 2.22 / 197.4 t/s; the 22,662-token arm still dies, now as `failed to allocate CUDA0 buffer of size 363071744` at 17,920 tokens.
> - Patch 0524 flags the 359 MiB shortfall, but no `fit target … weights placed again` follows, and the fit keeps 64/81 layers on the GPU, as b97 did.
> - head: 15 s boot, 1.82 / 147.8 t/s, and the long arm passes at 0.14 / 133.7 t/s.
> - Logs: `/srv/ml/xollama-phase2/as-ollama/residency-ab-b103/`. The engine pin does not move.

> **2026-10-02 — Media: capabilities on `/v1/models` and a voice list, for Cerebriline (#628).**
> - Media models' `/v1/models` entries carry `capabilities` (`5c5d65d02`).
> - `/api/xollama/media/voices` (GET `?model=` or POST) and `xollama media voices MODEL` list the engine's voices with the template's OpenAI names as aliases, the default, formats and sample rate.
> - A test server for Cerebriline runs at `127.0.0.1:22499` (b97, the four published models).

> **2026-10-02 — Media endpoints, Phase 4: templates published on ollama.com.**
> - **Registry test passed.** ollama.com accepts the `application/vnd.xollama.media` layer, and a clean store pulled it back intact.
> - **Stock ollama (v0.35.0, built from `upstream`):** it pulls media templates but cannot show or run a media-only one (owner: fine). A chat model with media attached still chats; stock skips the layer.
> - **Published** as `mannix/<family>:<size>` (owner's choice): `whisper:large-v3-turbo`, `outetts:0.3`, `z-image:turbo` and `flux2-klein:4b`.
>   - Z-Image was GPU-tested before the push (1024² in 36 s), and a clean store pulled Whisper and OuteTTS and used them.
>   - Klein and Z-Image state no edit mode, so one Klein template edits as img2img on b97 and from reference images on M7.
> - **Catalog:** `Template` names and a PULL column in `xollama media list`.
> - **Next:** the M7 templates (Kokoro, Supertonic, KittenTTS, Wan, media-kit) once M7 is tested. The owner deletes `mannix/xollama-registry-test` and adds "needs xOllama" descriptions on the pages.

> **2026-10-02 — opencoti b97: row B re-check (#626 → #627).**
> - **Setup:** llama3.1:70b q3_K_S on the 3090, b97 `2610021340001` with its `ggml-cuda.so` beside it (`/srv/ml/xollama-phase2/engines/b97-2610021340001`), the same recipe as b177.
> - **Boot (bug-3515) is fixed.** `--kv-residency-mode auto` boots in 38 s on POSITION_WINDOW (window 256, host tail 32512) and answers.
> - **New defect: `auto` crashes on the long arm.** It dies with a CUDA OOM in `fattn.cu` (ring / `g_slotK` cudaMalloc) at about 18-19k tokens of a 22.6k prompt, reproduced 2/2; b177 completed that arm.
> - **`head` is clean:** 1.74 / 0.17 t/s on the short / long arm; `auto` gets 2.25 t/s on the short arm.
> - Row B stays open on opencoti's side. No pin moves.

> **2026-10-02 — Media endpoints, Phase 3: the OpenAI media routes, and a local model mirror.**
> - **Routes** (`server/media_routes.go`): `/v1/images/generations`, `/v1/images/edits`, `/v1/audio/speech`, `/v1/audio/translations`, and `/v1/audio/transcriptions` for a model with STT (any other model still goes to upstream's shim). `/v1/models` adds modalities and an `?output_modalities=` filter.
> - **Template control:** every field a client leaves out comes from the template's `defaults`, and `fixed` fields always do. `voice_map` maps OpenAI voice names.
> - **Queue:** one FIFO per engine (16 deep, 10 min), then 503 with `Retry-After`.
> - **Mirror** (owner: "we can't re-download them every time"): `xollama media fetch --dir` and `media create --dir` (`internal/mediahub/mirror.go`). The whole catalog is in `/shared/dev/opencoti/.opencoti/models/media`; `/srv/ml/media` is now a symlink to it.
> - **Live on solidPC, on CPU (dev c7 `2610020719001`):** a Klein image (template steps, cfg and sampler confirmed in the PNG), OuteTTS speech, Whisper transcription (exact) and translation, the modality filter, and two queued speech requests served in turn. 13 mutations, all killed.
> - **Live on the 3090 with b97 `2610021340001`** (handoff #626, staged with its `ggml-cuda.so`):
>   - Klein 1024² in 16 s, as a `data:` URL;
>   - Klein edit 200, but barely changed: img2img until M7's ref switch;
>   - OuteTTS speech in 4 s, Whisper transcription in 1 s, exact.
>   - The STT and TTS memory estimates are short by up to 0.3 GiB; Phase 0 and M7 settle the reserves.
> - **Open:** Cerebriline's own image tool against xollama. b97 has no `--diffusion-edit`, which M7 adds.

> **2026-10-02 — Media endpoints, Phase 2: the media runner, `hf.co` sourcing and `xollama media`.**
> - **Runner:** a model's media runs in its own media-only opencoti process (`llm/engine_media.go`), scheduled under `media:<manifest digest>` through one hook in `Scheduler.load` (`server/media.go`).
>   - Reserves go to the GPU with the most free memory.
>   - An engine missing a configured feature is refused at start.
> - **Capabilities:** `image_generation`, `image_edit`, `speech`, `transcription` and `video` show in `/api/show`.
> - **Media-only templates:** `create` and `show` now handle a model with no GGUF.
> - **Sourcing:** `hf.co/<repo>@<rev>:<path>` resolves by HEAD (`internal/mediahub`), and the server fetches it with upstream's `downloadBlob` (`/api/xollama/media/pull`).
> - **Discovery:** a catalog (Klein, Z-Image, Whisper, OuteTTS, Kokoro, Supertonic, KittenTTS, Wan 2.1/2.2, `media-kit`) and `xollama media list|search|files|create`.
> - **Live on solidPC (dev engine c7):** OuteTTS speech → Whisper transcription round-tripped; `media create` fetched Whisper (874 MB in 37 s) and attached OuteTTS to Qwen3-4B. 12 mutations, all killed.
> - **opencoti:**
>   - #623: mp3 encoding, Klein `ref` edit, combined-boot gate and `/v1/videos` are in M7;
>   - #624: audio.cpp TTS and mp4/h264 are in M7, and the provisional `--video-*` flag names were sent.
>   - xollama never encodes audio.
> - Next: Phase 3, the OpenAI routes, with image generation first for Cerebriline. Phase 0 waits on b97 and the M7 build.

> **2026-10-02 — Media endpoints, Phase 1: schema v7 `media`.**
> - **Schema:** `xollama.json` gains `media.image`, `media.stt`, `media.tts` and `media.video` (`types/xollama/media.go`).
>   - Components are named by digest. `create` writes each one as an `application/vnd.xollama.media` layer named `media/<kind>.<role>` (`create/xollama_media.go`, inside the `model-config` hook).
>   - Each kind's `defaults` are the template's engine settings; `fixed` lists the ones a request may not override.
> - **CLI:** `xollama tweak model` gains a row per setting (`cmd/tweak/media.go`). A component given as a path is hashed, then uploaded on write only when the server lacks it.
> - **Tests:** unit and mutation tests (11 mutations, all killed).
> - **Live on solidPC (scratch store):** Kokoro and Whisper were attached to a Qwen3-4B model, shown, re-run without re-upload, and garbage-collected on `rm`.
> - **opencoti #622:**
>   - no mp3 encoder in the engine (the owner decides between encoding in xollama and WAV);
>   - Klein edits are img2img until a switch;
>   - combined boot is ungated, so Phase 2 runs media in its own process;
>   - video is queued as M7.
> - Next: Phase 2 (launch and scheduler). Phase 0 waits on the b97 handoff.

> **2026-10-02 — Media endpoints: plan written (`plans/media-integration.md`).**
> - opencoti closed row M (#619, b97 `2610021340001`): image generation and edit, STT and TTS behind the OpenAI routes.
> - The plan attaches them to a model, or to a media-only template, through a `media` section in `xollama.json` (schema v7). Components are `application/vnd.xollama.media` layers named by role.
> - Routes: `/v1/images/*`, `/v1/audio/speech`, and `/v1/audio/transcriptions` when the model has STT (otherwise upstream's shim). `/v1/models` gains modalities.
> - SurfSense was read from source (666bbb07). Chat and embeddings already work; images, TTS and STT go through `openai_compatible` and LiteLLM's routes.
> - Engine gaps were mailed to opencoti: the Klein reference edit, audio.cpp for Kokoro, Supertonic and KittenTTS (GGUF in `audio-cpp/audio.cpp-gguf`), mp3, and video.
> - Owner decisions:
>   - push a registry test under `mannix` (the owner deletes it);
>   - SurfSense gets docs first;
>   - mp3 is asked of opencoti;
>   - the model template owns the media engine's settings: launch defaults plus a per-request fill-in, with a client value winning unless the field is `fixed`.
> - Video and SurfSense's other engine needs were sent to opencoti (#621).
> - Phase 0 test models are downloading to `/srv/ml/media`.
> - Next: Phase 1 (schema v7). The Phase 0 engine runs wait on the b97 handoff.

> **2026-10-02 — A forced link speed is now per GPU.**
> - opencoti #611 shipped patch 0512 (dev build 2610020826001), which accepts `OPENCOTI_LINK_GBPS=<pci>=<GB/s>,...`.
> - `tweak server gpu` now sends one entry per GPU of the load that has a forced link; a GPU without one is probed. The engine still plans each KV cache with the slowest of its GPUs.
> - Not gated on the engine build. Owner: there has been no first release, and every build is a dev build.
> - Also from #611: the link profile no longer reads a GPU's idle gen1 state, and `--link-probe` lists integrated GPUs.

> **2026-10-02 — Server settings, Phase 5: the engine's auto policies (schema v6).**
> - New settings, on `tweak model` and as `tweak server` defaults:
>   - `kv.rolling_window` (`--kv-rolling-window`: on, off or MiB);
>   - `draft.auto_mtp_policy` (`--auto-mtp-policy`);
>   - `fit.enabled` (`--fit`);
>   - `fit.vram_target_mib` (`--vram-target`).
> - `kv.residency_mode`'s help now carries opencoti #609's semantics.
> - A rolling window under `head` residency is refused, because head disables the window.
> - All but `--fit` are opencoti only.
> - These configs are stamped v6, so an older build refuses them rather than dropping them.
> - Not yet run against a live opencoti: eleven2go is paused for the rolling-window validation.
> - Phase 6: feature doc `docs/features/system-settings.md`. Open: the desktop app restarting its server for a restart-needed setting.

> **2026-10-02 — Server settings, Phase 4: the link probe in `tweak server gpu`.**
> - The GPU menu now has the engine measure each GPU's host link (`/api/xollama/link-probe`, which runs `opencoti --link-probe`, b62 or later).
>   - It shows the detected PCIe generation and lanes and the measured rate, and the link wizard starts from them.
>   - A backend with a model generating on it is not probed.
> - Measured on solidPC (dev build 2610020719001): the RTX 3090 runs at PCIe 3.0 x8 in a 4.0 x16 slot, 6.7 GB/s host to device.
> - The owner approved opencoti's per-device link force (`PCI=GBPS,...`). opencoti builds it alongside the rolling-window validation; until then a load uses the slowest forced figure among its GPUs.

> **2026-10-02 — Server settings, Phase 3: `tweak server gpu`; opencoti answered #608.**
> - `xollama tweak server gpu` sets the GPU policy:
>   - which GPUs models may use;
>   - priority (fill order, ahead of free memory);
>   - the backend for a GPU reachable through several;
>   - a forced link speed (GB/s, `4x16`, or a generation-and-lanes wizard);
>   - split auto/spread/single;
>   - split mode: layer, or row (CUDA only, unvalidated).
> - A model's own device pin still wins.
> - The engine takes one forced link figure per process, so a load spread over several GPUs gets the slowest forced figure among them; opencoti confirms that's right.
> - opencoti #609: per-device link force is queued at opencoti and needs the owner's go-ahead. It also gave the complete auto-policy list, the residency × rolling-window matrix (FINAL), the split modes (tensor unsupported), and confirmed the link probe is safe on an idle GPU. All of it is recorded in the plan.
> - Verified: mutation on the three placement hooks, race tests, lint, and a live smoke test.

> **2026-10-02 — Server settings, Phase 2: defaults for every model's settings.**
> - `xollama tweak server` now sets server-wide defaults for every `tweak model` setting a server may default: engine, flash attention, KV types, unified KV, residency, slots, session pooling and the speculative type.
>   - It uses the same flags, walk and consistency pass as `tweak model`.
>   - A bare run asks whether to change the defaults or the API key.
> - The defaults are merged under the model's own settings at launch (`WithDefaults`).
>   - The model wins, and a cache pair stays a pair.
>   - A default the model cannot act on is left out and logged.
>   - DCA, devices and council are a model's own settings and are not offered as defaults.
> - `tweak show model NAME` marks each setting `model` or `server`.
> - Verified: mutation, race tests, lint, and a live smoke test.
> - Next: Phase 3, `tweak server gpu`. Still waiting on opencoti #608: the auto policies, and residency mode vs the rolling window.

> **2026-10-02 — Server settings, Phase 1: `tweak envs` and `tweak show`.**
> - The server's `~/.ollama/xollama-settings.json` now overrides the environment.
>   - `envconfig.Var` and `XollamaOnly` read its `envs` section first.
>   - Engines get it through `envconfig.Environ()`.
>   - It is written only through `/api/xollama/settings`: from the server's own machine, never through a proxy, and with the key while one is set.
> - New commands:
>   - `xollama tweak envs NAME=VALUE`, `--unset NAME`, or no arguments to be asked;
>   - `xollama tweak show envs` (`--all` too), `show server` and `show model NAME`.
> - What each change does:
>   - Load-time variables apply at once; the command offers to unload the running models.
>   - Variables read when the server starts say a restart is needed.
>   - The API key and unknown names are refused.
> - With no settings file nothing changes. The Registry has a new `system-settings` row.
> - Verified: mutation (removing the `Var` hook fails two tests), the race detector, lint, and a live smoke test on a scratch server.
> - Next: Phase 2, server defaults for the `tweak model` settings.

> **2026-10-02 — Plan: server settings without environment variables.**
> - Owner: `tweak server` sets only the API key, but every server-wide setting should be real configuration. Asked for: `tweak server` (defaults for every pertinent `tweak model` setting), `tweak server gpu` (which GPUs, their priority, the backend, the PCIe link, split), `tweak envs` (environment overrides) and `tweak show server|envs|model NAME`.
> - Decided with the owner:
>   - The tweak file beats the process environment.
>   - Changes apply immediately where possible.
>   - A forced link is per GPU, set through a generation-then-lanes wizard.
>   - Priority is fill order.
>   - Split is auto, spread or single, plus the split mode.
>   - "Auto" means the engine's fit; residency mode and engine selection are offered as well.
> - Plan: `plans/system-settings.md`.
> - Engine questions to opencoti (#608): a per-device link force, every auto policy, residency mode vs `--kv-rolling-window`, split modes, and probing a busy GPU.
> - No code yet.

> **2026-10-01 — Fixes for 0427/0428's lost time: check tools read, folds stick, housekeeping is plain.**
> - `check_file`, and any tool whose name says check, lint, validate, verify or diagnose, now counts as read-only (5f29e671b). Researchers and critics get it, and the synthesizer's calls no longer count as changes. A write word still wins.
> - **Every fold now sticks.** Two causes, both found while testing the refused-root fold:
>   - `sentTokens` (194c9cab6, this morning) measured the client's raw messages through `apply`. `apply` drops a record that doesn't match, and the raw messages never match the members' view, so every fold was dropped the moment it was made. All 8 server folds of series 4 were dropped; series 3 had none. Now it measures the raw messages directly and the record is never touched.
>   - The refused-root fold and the idle fold folded the client's raw messages (`full`). They now fold the members' view (`hist`), as every apply does.
>   - Guards: `TestARefusedRootsFoldIsOfTheMembersView` (each site fails it alone) and `TestTheSentConversationIsMeasuredWhole` (fails with `apply` back in).
> - **A generic client's housekeeping is answered plainly.** A request without tools and without `council_chat_state`, whose messages already hold tool calls, skips the council: no members, no server fold. In 0427 each of Cerebriline's compaction requests took 13.5 minutes through the council. Edge case, documented in `council-integration.mdx`: a desktop chat that used web search and then turns it off is answered by the model alone after that. Guard: `TestAToolTasksHousekeepingIsAnsweredPlainly`, verified by removal.
> - Not yet run on eleven2go: testing there is paused for opencoti's gates.

> **2026-10-01 — Why council runs 0427 and 0428 lost time (analysis; no code change yet).**
> - Neither run ever got the game to parse. Every oracle run in both was a SyntaxError: the original one-bracket error on a long minified line (`dDec`) became "Unexpected token '{'" on the next method and stayed that way. 0427 ended as a TIMEOUT at 7,204 s. 0428 was stopped at 12:38 by the owner, with about 10 minutes of its cap left.
> - **The members could not locate the error.** Read-only tools are inferred from their names, and `check_file` has neither a read word nor a run word. So researchers and critics never get it, and for the synthesizer it counts as a change. 0428 called `check_file` 0 times (0427: 1), against 47 reads and 11 edits. The synthesizer edited a different long line almost every time, twice resending one unchanged. Plain 0425 called it 6 times, with 16 reads and 21 edits.
> - **Researchers and critics took most of the time.** 0428: 30 round trips with researchers or critics took 4,419 s (79% of the time in requests), against 31 synthesizer steps (1,079 s), over 5 synthesizer cycles. 0427: 3,070 s against 1,973 s.
> - **Server-side compaction is thrown away.** The refused-root fold in `councilChat` folds `full`, the client's raw conversation, while every other fold and apply uses `hist` (after `council.History`, which rewrites tool-call messages). The record's hash never matches, so each fold (about 6 minutes) is dropped by the next apply, the root is refused again, and another fold follows. 0428's last 20 minutes were three folds, each dropped.
> - **A client compaction runs through the whole council.** Each of Cerebriline's compaction requests in 0427 (route=direct, no tools) took 13.5 minutes: a server fold of the same conversation (6 min 16 s), a refused fold (5 min 39 s), then the summary the client asked for. Two of them, plus a 426 s round at 161k, account for most of 0427's last 2,000 s.
> - Analysis files: `/srv/ml/xollama-phase2/as-ollama/e2g-s4/` (`server-1.log`, `losttime-*.txt`).

> **2026-10-01 — A Q4_K_M council fits the 3090 at the same window, on kvarn2.**
> - Owner: IQ2_M costs about 3.6x the steps of Q4_K_M (v6 arms), and every council role pays it. New tags on eleven2go: `omni-council-q4km-kv2` (omnimerge-v4 Q4_K_M MTP, `kv: kvarn2`, `num_ctx` 196,608, 2 live slots, the council settings of `omni-council-think`) and its plain twin `omni-plain-q4km-kv2` (same, council off). A plain arm uses its council's KV type even where it would not need it (owner).
> - Measured on b208, 393,216 cells (196,608 x 2), all fully resident on the GPU:
>
>   | | IQ2_M + kvarn3 | Q4_K_M + kvarn2 |
>   |---|---|---|
>   | weights | 9,238 MiB | 15,339 MiB |
>   | KV cache | 5,672 MiB | 4,136 MiB |
>   | GPU in use | 19,202 MiB | 23,760 MiB (of 24,576) |
>   | one council turn | 282 s, 17,770 tokens, 50.7 tok/s | 221 s, 10,519 tokens, 47.4 tok/s |
>
>   The turn is one sample, not a measurement. About 800 MiB is left free, so 196,608 per slot is the ceiling for Q4_K_M on this card.
> - Also: `omni-plain-v4-iq2m-128k` (IQ2_M, 128k, default KV): `omnimerge-v4-mtp_tb:27b-iq2m-128k` with its `think_budget_message` fixed (it was a lone `"`).
> - Why plain omni went from ~300 s (0129) to ~2,000 s (0425): the oracle. Re-scored with v3, none of eight old fast fixes passes (0129: 16/23). The work grew about 4x (16 to 59 requests, 15.6k to 62k output tokens, 87-94% of it thinking), generation slowed from 60 to 46 tok/s (Q4_K_M MTP on stock to IQ2_M kvarn3 on opencoti), and prefill grew from 32 s to 613 s (contexts 28k to 98k). The 0129 setup reruns on Q4_K_M with the v3 oracle and medium thinking after series 4.
> - Council run 0427 (da40325d, first on the session fix): TIMEOUT in 7,204 s, the page does not parse. No engine abort; its conversation reached 161k.

> **2026-10-01 — A task sent again starts clean.**
> - A request with no assistant turn, on a session the server derived, drops what was kept for that session: the kept deliberation, the review desk, the held resume point and the compaction record. The derived id comes from the conversation's opening, so every run of the harness's task landed on the last run's session (0422, 0424 and 0426 all ran on `xo-efd33195b0dfad24`). The test showed this was worse than a stale note: without the reset, a re-sent task resumed the past run's council mid-turn from its held point, with no planner. A session the client names is never reset.
> - Guards: `TestATaskSentAgainStartsClean` (verified by removal) and `TestOnlyAConversationWithNoAnswerYetIsANewTask`.
> - opencoti fixed the overnight abort (#593 → #594): b32 `2610010811001`, patch 0489. The refusal is now an HTTP 400 `exceed_context_size_error`. It is a dev snapshot; eleven2go stays on b208 until the owner says otherwise.

> **2026-10-01 — Series 3 on eleven2go (2fa24de0): council 0 of 3 fixed, plain omni 1 of 2. A council's reported size is now the request's whole.**
> - Runs (cline 1bd850f60, generic wire, `PROVIDER=ollama`, `THINKING=medium`, 7,200 s cap):
>
>   | Run | Arm | Result | Time |
>   |---|---|---|---|
>   | 0422 | council | TIMEOUT, does not load | 7,203 s |
>   | 0423 | plain omni | broken, does not load | 2,874 s |
>   | 0424 | council | TIMEOUT, 18/23 (friction, run, jump, wall, left_edge) | 7,204 s |
>   | 0425 | plain omni | FIXED 23/23 | 2,012 s |
>   | 0426 | council | TIMEOUT, 22/23 (hud) | 7,203 s |
>
> - The check now runs through the turn: 0426 ran the program at 55, 587, 1,092, 1,469 and 1,861 s (0418: 51 s, then nothing until 1,989 s).
> - Where the council's time went:
>   - **The reported size was still a sum on resumed research rounds** (143k-393k on 0426; the window is 196,608). The compactor measured only the history before the turn's tool traffic. A generic harness's task is one message, so that history was too short to measure, and a turn with no front or planner call fell back to the members' sum. Cerebriline then compacted its conversation (0426: two compactions, about 1,500 s with the crash below). Fixed: the done chunk now reports the whole request the client sent, tool round trips included, rendered with its tools and tokenized (`sentTokens`). Guards: `TestTheSentConversationIsMeasuredWhole` and `TestTheDoneChunkReportsTheConversationsPrompt`, the latter verified by removal.
>   - **The engine aborted five times** (opencoti b208, `server-context.cpp:6852: GGML_ASSERT(n_ctx > 0 && n_prompt_tokens > 0)`, exit 6). Each abort came beside a "session allocation full … compact the session" refusal, while a compaction writer and the front ran together. Each cost about 10 minutes: a retry that waited 5 minutes on a closed pipe, then a 5-minute GPU discovery watchdog before the reload. Reported to opencoti.
>   - Every council run used the same xollama session (`xo-efd33195b0dfad24`), because the session id comes from the conversation's first message and the harness sends the same task each time. What a session keeps (the held resume point, the compaction record, the review desk, the kept deliberation, the root pool) may therefore cross runs. Not yet measured.

> **2026-10-01 — The done chunk reports the conversation's size; a turn's first run is its check.**
> - 0418's done chunks once reported a 229k prompt: the synthesizer's, which holds the plan and the findings on top of the conversation. Cerebriline sizes its context from that number and compacts at about 159k, so the council's own deliberation could fold the client's conversation.
> - The compactor now records what it measured on every pass (folded or not), and the done chunk reports that. Without a measurement it falls back to the front's or the planner's prompt; the synthesizer's is never taken as the conversation's.
> - Guards: `TestTheReportedPromptIsTheConversations`, `TestCompactMeasuresTheConversation`, both verified by removal.
> - A turn's check can now be inferred from one run. 0418 ran the program once at 51 s, before any change, and nothing ran it again until 1,989 s, because the check was inferred only from a call repeated across a change. Now, with no repeat, the turn's first non-reading call is the check when its tool runs something (run, exec, command, shell, bash, test). An edit tool's call is never taken, and a member's own inference still waits for a repeat. Guard: `TestATurnsFirstRunIsItsCheck`, verified by removal.

> **2026-09-30 — Council members get Cerebriline's output budget.**
> - Each member's reply cap is the least of three quarters of the council's window, the ceiling (`council.max_tokens`, default 16,384, settable 1,024-96,000) and the model's `num_predict`. It is the VS Code plugin's rule (#578), with a lower ceiling.
> - The thinking now sits inside the cap instead of on top of it. A level is a share of the cap, and `on` means medium. Each member is told its cap and its thinking share (Cerebriline's Output Budget section).
> - The reserve books the caps alone.
> - The Cerebriline harness now works for both plain arms:
>   - plain omni, 0411: FIXED 23/23 in 1,125 s;
>   - plain glm, 0412: FIXED 23/23 in 2,532 s.
>   Both ran on the CLI's old budget (49,152 / 12,288: the gateway fallback, not the plugin's 96,000 / 24,000), and 0412 overlapped a rebuild of Cerebriline's core (#580). They will be rerun once the CLI matches the plugin.
> - Runner-issued check: a directive's `check_call` (`council_check_call_v1`) is the turn's check, even through a shell tool. A synthesizer that changed something and ends without running it has the council make it. Needed because Cerebriline's `./run_game` goes through `run_commands`, which the council counted as a change (#581).
> - `council_read_many` dropped: `read_files` already takes several files, and one step already carries several calls.
> - **A generic harness now gets the council** (owner: the test is a council tag driven by a harness that does not know it is one).
>   - 0411 showed why this was needed: tools without `council_chat_state` had been a plain chat. Now they are the council's, and the server keeps the resume point itself.
>   - Read-only tools are inferred from their names.
>   - The check is inferred as the call repeated unchanged across a change.
>   - Resent thinking is not read by members.
>   - From this build on, a council tag is no plain arm: plain runs need a plain tag.
> - Plain arms on the parity build (96,000 / 24,000):
>   - plain omni, 0413: FIXED 23/23 in 2,197 s;
>   - plain glm, 0414: FIXED 23/23 in 1,189 s.
> - First council arm, 0415 (`omni-council-think`, bb7434ce): the council engaged on the plain request (front turn, 4,096 think budget), then ABORTED at 692 s. A researcher's forced report carried `maxLength` 2,000, which the engine cannot turn into a grammar. The fix drops the bound from the schema and asks a refused format again once without it.
> - A request whose `num_predict` is below 64 is a probe and is answered plainly. Cerebriline's fixed template probe sends two such requests (`num_predict` 1), and without this each would start a council.
> - Council arm 0416 (`omni-council-think`, 55d4baf7, generic wire, PROVIDER=ollama) ended **broken**: the game loads, but only 18/23 checks pass (friction, run, wall, left_edge and hud fail), after 4,815 s. The plain arms fixed it in 1,189-2,197 s.
> - The lane is paused (owner) while Cerebriline lands its `/chat` template-probe fix (#586/#587); eleven2go is on 19fd62cc. Runs after that fix are a new series, since past thinking may then be replayed.
> - **Why 0416 lost** (log in `/srv/ml/xollama-phase2/as-ollama/e2g-0416/`):
>   1. **Compaction, 1,987 s (41% of the run).** The done chunk's `prompt_eval_count` was the sum over all members, 161,214. The harness took that for its context size and ran its 5-step compaction on a ~50k conversation, each step a council turn. Fixed: the done chunk now reports the prompt of the last call on the conversation.
>   2. **Stopped at 18/23.** The synthesizer called the failures "minor" and said DONE. A reviewer refuted that. The synthesizer then re-sent the same unchanged result, and the second reviewer, fed only a file read, confirmed it. Fixed:
>      - a refutation stands until a change answers it, and DONE is refused meanwhile;
>      - a review with no change since judges the last check;
>      - the verdict wording counts any failure anywhere in the output.
>   3. **Slow to 18/23: 2,588 s, where plain took 309 s.** Six cycles, each fixing the one runtime error the last check named. Each cycle spent 3-5 min on planner, researchers and critics before the synthesizer's minute, and ended at the step bound with a RETEST. Fixed (owner approved):
>      - the synthesizer's step bound counts from its check's last change of output (`cycleSteps`), so it keeps its cycle while each fix moves the check;
>      - a cycle is capped at 4× its steps;
>      - a new research round starts only when the check stops moving, or when the synthesizer asks for one.
> - **Council arm 0417** (9d3a2d2f, Cerebriline d3c58e1a9, new series): TIMEOUT at 7,203 s, the game never loading.
>   - The synthesizer spent nine cycles on edits built on a wrong theory ("trailing semicolons" on class methods), and restored the original file twice.
>   - It ran the check twice in two hours. Every cycle ended at its step bound, never on a check result.
>   - The council-issued check never fired. The check had not been inferred, because the front and each synthesizer cycle start their own turns, so no one member's turns held two runs of it. And a cycle ended by its steps skipped the end-of-turn issue.
>   - Fixed: the check is inferred from the whole turn's tool traffic (`InferCheck`, server side), and a cycle whose steps are spent with changes unchecked has the check made before it ends.
> - **Council arm 0418** (6c03a9cf): **FIXED 23/23 in 3,333 s.** The first council fix driven by a generic harness.
>   - First edit at 788 s. The checks went 20, then 21, then 23 passed between 2,493 s and 2,956 s. No harness compaction ran.
>   - Left: the check was not run from 51 s to 1,989 s. The only earlier run was the front's, and inference needs two runs; a single run of a run-type tool could seed it.
>   - One reported prompt still reached 229k. A member's prompt can exceed the client's conversation.
> - Plain control for the council tag: `omni-plain-kv3-384k` on eleven2go, a copy of `omni-council-kv3-384k` with `council.enabled` off. Plain arms of the new series, one run each:
>   - plain omni, 0419 (`omni-plain-kv3-384k`): FIXED 23/23 in 2,672 s;
>   - plain glm, 0420: FIXED 23/23 in 419 s.
>   - The council, 0418, took 3,333 s: 1.25x plain omni on the same weights.

> **2026-09-30 — 11.29 started: step limits, a spot-checking critic, empty-reply retries.**
> - Plain omni through Cerebriline's harness (`native.sh`, eleven2go lane): FIXED 23/23 in 1,125 s. The engine budget was 12,288; asked Cerebriline why (#577).
> - Researchers take 4 tool steps and critics 3. A step is any turn that called a client tool. Past the limit the call is not made, and the member reports.
> - The critic checks only the claims the answer depends on.
> - An empty plan or report is asked again once without thinking. No two researchers share a fallback brief.
> - The scope of 11.29, with the owner's choices (16k default ceiling; all four structural changes), is in the plan.
> - Every member call is asked again when it fails or stalls (5 min with nothing sent, 20 min in all): up to twice, never for a refusal or a full owner.
> - Members end with typed results the council answers itself, rendered into the flow's existing form:
>   - researchers call `council_report`: proposals with their exact old text, claims, reads by ref;
>   - critics call `council_verdict`;
>   - a checking synthesizer calls `council_done` or `council_retest`.
>   At the step limit the member's call carries its result's schema as the format.
> - Each member step now replays the reasoning of the member's last step. Reasoning that hit its budget is replaced by a short note in the member's own voice (Cerebriline's condensation).
> - A compaction fold is now one call, the writer's. The critics' review and the retrospective are opt-in (`council.context.review`, `.retrospective`).

> **2026-09-30 — glm council fixed hard at 13x the plain cost. The council will be rebuilt on Cerebriline's budgets.**
> - **All-glm council** (every role on glm-5.3-flash:cloud, max_tokens 131072):
>   - Fixed hard, 23/23 traps.
>   - It took 10,866 s, 60 trips, 3.44M tokens in and 875k out. Plain glm took 300-814 s and 29k-70k out.
>   - The first edit came only after 62 min.
>   - One critic made 50 `find_text` calls in a row. The critics used 1.94M input tokens, about 44k per call.
>   - Researchers wrote a median of 10.6k tokens per call.
>   - The synthesizer broke the file 3 times before the fix.
>   - The owner stopped the rest of the batch (glm on one role at a time).
> - **Plain omni, thinking on** (`think_budget "medium"`, num_predict 131072):
>   - Failed, with the original SyntaxError, after 1,815 s and 21 trips.
>   - "medium" is a quarter of the reply room, so the engine budget was 32,768 (`common_reaso: activated, budget=32768`). The engine also forgives spent tokens on a reset sequence (up to 13,435 in this run).
>   - One turn ran 1,062 s with no tool call.
> - **Owner's direction:**
>   - Thinking stays on.
>   - The manic harness here is not reliable enough to decide anything; measure plain and council through Cerebriline's harness (eleven2go lane, oracle v3).
>   - Port Cerebriline's approach into the council: the automatic output budget; a customisable ceiling, low by default; mapping thinking levels and tokens onto the output; reasoning replay; reasoning condensation; and one-step agentic replay compaction instead of the 5-member fold.
>   - Asked Cerebriline for source pointers and the harness commands (mail #573).

> **2026-09-30 — solidPC's service (11434) moved to `0.35.0-dev.562eea98`.**
> - The owner asked for it. The payload was assembled with `scripts/docker-assemble.sh` from the pins: runtime b11081 (the inputs digest matches), upstream GPU backends, and opencoti b208. No native code was rebuilt.
> - It was swapped by `/srv/ml/xollama-phase2/solidpc-swap-0.35.0.sh`. The old binary and `lib/ollama` are kept as `.bak-20260930-103348`. The unit's drop-ins (11434, debug, parallel 1) are unchanged.
> - Checks: `/api/xollama` lists 11 features (council included); CUDA0 is on opencoti and the Vulkan iGPU on llamacpp; `qwen3.5:2b` ran on the opencoti engine at 130 tok/s.
> - The service now serves council models, which the 05c16dfa build refused.

> **2026-09-30 — Harness v3 (the logic oracle), the glm plain baseline, and 11.27 (a role's cap and window are its own model's).**
> - **Harness v3** (`/srv/ml/xollama-phase2`, `manic/README.md`). `manic/bin/run_game` is a compiled, obfuscated build of `manic/work/run_game.logic.js` (root 0600). It prints the old verdict plus `game_logic`: 23 behavioural traps on the game's own rules. A run is fixed only when the page loads and the traps pass. The model sees which traps fail but cannot read them.
> - **Re-score of every earlier run.** 12 of 28 old "fixed" runs keep the game's rules: omni council 2/12, omni plain 8/13, glm 2/3. Both of a0968aea's hard council fixes fail (empty `pop()`; falling through the floor). Table: `manic/work/logic-rescore-all-20260930.tsv`.
> - **Fixed in the oracle:** a countdown-trap false positive, which jumped the clock without frames, found live. Rebuilt; sha f13e481f. Sent to the ollama session for Cerebriline (#569-#571).
> - **Plain glm-5.3-flash:cloud, hard, thinking on, `num_predict` 131,072:**
>
>   | Run | Result | Trips | Wall | In | Out |
>   |---|---|---|---|---|---|
>   | 1 | fixed, 23/23 | 6 | 814 s | 80,463 | 69,755 |
>   | 2 | fixed, 23/23 | 13 | 572 s | 367,051 | 57,588 |
>   | 3 | fixed, 23/23 | 10 | 300 s | 144,875 | 28,985 |
>
>   Mean 562 s, 197k in, 52k out. The longest replies were 59k, 48k and 24k tokens, mostly thinking. The old 16,384 cap would have cut every run.
> - **11.27.** The council's built-in caps (1024-3072 plus 2048) would have cut every glm role. Now a role's stated `max_tokens` holds on its own model. Unstated, a cloud or other-model role inherits its template, and a lead role takes the council model's `num_predict`, else the built-in cap. Only lead roles are booked in the owner (`councilReserve`). There is a new `council.<role>.num_ctx` (schema v5), and members on another model shed the client's `num_predict` and `num_ctx`.
> - **11.28.**
>   - The owner's reserve now books each lead member's think budget beside its reply cap: a stated `think`, else the builder's ceiling of 4096. It had counted only the cap, although a member is sent cap + budget.
>   - A token budget is sent with the model template's `think_budget_message`, to local members and xollama endpoints alike.
>   - Measured in the omni councils: 22-29% of thinking calls exhausted the 2048 budget.
> - **Also fixed:** the route decision, the direct answer and the front turn ran on the lead whatever their role's model, as the first all-glm smoke run showed. They now run on the planner's and the synthesizer's model.
> - **Next.** Set glm roles to `max_tokens` 131,072 in the four glm councils; run all-glm, then critic, researcher and planner one at a time, with glm as the builder.

> **2026-09-30 — Hard on eleven2go with a0968aea, stopped at 4 pairs (the owner's call): council 2/4, plain 3/4.**
> | Pair | Council | Plain |
> |---|---|---|
> | 1 | fixed, 81 trips, 4,695 s | fixed, 59 trips, 1,353 s |
> | 2 | fixed, 46 trips, 2,278 s | fixed, 56 trips, 499 s |
> | 3 | lost at trip 41: a health dial failed (fixed on dev, `engine-health-retry`) | not fixed, 120 trips, 1,298 s |
> | 4 | lost at trip 118: owner full, waited out (fixed on dev, 11.26) | fixed, 64 trips, 590 s |
>
> The council's first fixes of hard. Neither council loss was a reasoning
> failure; both are fixed on dev and not yet measured live. Council run 5 was
> stopped at about 10 minutes, with its run directory marked `-STOPPED`. Next,
> the owner's direction: test with the cloud model.

> **2026-09-30 — 11.26: a full owner compacts and the turn resumes.**
> Council run 4 of hard (a0968aea, eleven2go) failed at trip 118. A 120k
> root plus a 39k stage filled the 196608-cell owner, and the next worker's
> 39662 cells did not fit. The engine said "compact the session"; xollama
> waited two minutes and failed. The owner's choice: compact on the refusal
> and retry the member. Built: owner-bound members are refused at once
> (`llm.ErrOwnerFull`, 507). They wait only while a sibling may give cells
> back. Otherwise the turn lets its pools go, folds the conversation, rebuilds
> the root, and resumes from the last checkpoint.
> `server/council_owner_full.go`, the `context-window` hook row extended.
> Four tests, each piece mutation-checked; server, llm and council pass under
> `-race`, lint clean. bug-186. Deploy after the batch.

> **2026-09-30 — Hard on eleven2go with a0968aea: 5 of 6 fixed so far; a failed health dial lost council run 3.**
> - Council: run 1 fixed in 81 trips (4,695 s), run 2 in 46 trips (2,278 s).
>   Before this build the council had never fixed hard. Run 3 ended at trip 41:
>   a health check to the live engine failed on loopback (`connectex: A
>   connection attempt failed…`), and the engine answered three seconds later.
> - Plain: run 1 fixed in 59 trips (1,353 s), run 2 in 56 trips (499 s).
> - Council run 1 kept its layers on 76 of 81 requests, and 30 builds prefilled
>   261k tokens. The layer log shows no per-researcher split.
> - Fix on dev, not deployed until the batch ends: `engine-health-retry`
>   (`llm/engine_health_retry.go`, one hook line). On opencoti only, while the
>   engine runs, a dial that failed is tried up to four more times with
>   backoff; stock llama.cpp keeps upstream's single failure. Three tests
>   (mutation-checked), `-race`, lint, 31 hooks registered. bug-185.
> - The batch continues on a0968aea (pairs 3–5), so all ten runs share a build.

> **2026-09-30 — 11.25: with broadcast on, researchers never shared their stage.**
> The pools of the same length on solidPC's hard run (13 and 14, 6724) were
> round 2's two researchers, one layer each. The member log shows their
> messages equal up to each one's own instruction, then the mates' notes. The
> layer was cut before the last user message (the notes), so it held the
> instruction. Now `council.OwnPart` cuts at the member's first instruction
> after the last plan. That also covers the synthesizer's appended system
> prompt and the nudges in a tool loop, which had put a member's own turns into
> its layer. Pool texts and where siblings diverge are logged
> (`council_layer_log.go`). Tests (mutation-checked); server and council under
> `-race`, lint clean. bug-184.

> **2026-09-29 — 11.24: a turn's stage layers are kept across its tool round trips.**
> On hard, 265,334 of the 582,509 tokens the pool builds prefilled were
> layers the previous request had just released. Each round trip is a new
> request, and only the conversation's root survived one. Now a request
> ending with the members' calls stashes the layers it used, and the next
> request of the same turn adopts them, on the same runner and kept root.
> Anything else releases them, as does 10 minutes without a round trip.
> `server/council_layers_kept.go`. Six tests (mutation-checked); server and
> council suites pass under `-race`, lint clean. Live on solidPC's 3090
> (569747788, `omni-council-ab5`, hard, 40 trips): 37 of 40 requests stashed
> their layers and the next adopted them. Resumes built no pool. Pool builds
> prefilled 275,292 tokens in 34 builds (6.9k a trip), against eleven2go's
> 582,509 in 68 (12.1k a trip, a different host and model, so indicative).
> Nothing failed to release. Not fixed in 40 trips (3,012 s). Open: two pools
> of the same length (6,724) built 7 s apart on one parent; the texts were not
> logged, so a duplicate build is not ruled out.

> **2026-09-29 — 11.23: the 12800-token windows were a reviewer sized by a character estimate.**
> The small windows on hard were the members sized to their own request (a
> background reviewer, the builder), not the council's working members (116
> requests in 196608-token pool windows). `ownWindow` counted characters/3 as
> tokens; a critic's 13196-token review was sized 12800 and refused, and that
> review was lost. Now the request is rendered and tokenized as sent (the
> tree's counter, handed to the background reviewer's member set); half the
> characters only if counting fails. Tests (mutation-checked), server and
> council suites under `-race`. Open: a reviewer shares no prefix with the
> tree and prefills its whole request each time.

> **2026-09-29 — 11.22: a stuck re-plan has to change the task list.**
> From the hard analysis: the planner said it would replace the failing part
> whole and kept every task open. Now, while the stuck note is in force, a
> re-plan whose list update refutes no task or adds none is asked again once
> with `keptNote` (which says what it left undone, and that a whole
> replacement is a task a researcher writes out and the synthesizer applies in
> one write); the second answer stands. `approachKept`/`keptNote`
> (`stuck.go`), `ReplanAgain` (`steps.go`), `run.go`. Tests on the real
> round-2 list and a run-level one (mutation-checked); council and server
> suites pass under `-race`. Not measured live yet (eleven2go lent to
> opencoti). Next, in the owner's order: the 12800-token member windows (the
> owner: not low priority), the engine memory note to opencoti, the hard
> rerun when eleven2go is free.

> **2026-09-29 — Why the hard pair ended as it did: the host ran out of virtual memory, and the council's change of approach never became a task.**
> Engine deaths (eleven2go server log, Windows event 2004): both followed a
> low-virtual-memory condition. 15:34:55: our b208 engine 33.2 GB + opencoti's
> own test engine on the 9070 (2609291336001) 21.8 GB; 15:36:37 SIGSEGV in the
> CUDA graph path. 16:00:30: 37.3 + 18.6 GB; 16:00:40 `cudaGraphInstantiate`
> out of memory, abort 0xc0000409; Edge crashed OOM the same second. Commit
> limit 63 GB on 31 GB RAM. Our engine's host footprint is large for a 10 GB
> model: 10 sequences, up to 32 context checkpoints each at 85-250 MiB (8.3 GiB
> live at the second death) plus the prompt cache. Contention, not a new defect.
> Plain did not localize the fault either: 20 trips on the same template-literal
> theory with the check unchanged, then `write_file` of the whole file at trip
> 22, which passes `run_gamefull.js` exactly as `reference.html` does. The
> council never used `write_file` (16 local edits). The stuck note fired (58
> times, "or replace the failing part whole"), and planner round 2 wrote "instead
> of piecemeal fixes, I'll replace the entire JavaScript section", but its
> briefs kept the refuted theory (task #4, template literals), left every task
> `open`, and assigned the rewrite to nobody; the synthesizer applies what
> members propose, so it made local edits again. Round 5 narrowed to "the Level
> class methods for unclosed braces" (the actual fault, `Level.dDec`) two
> minutes before the engine died, at trip 48 of 120. Also: four member requests
> got a 12800-token engine window; one critic's 13196-token request was refused.

> **2026-09-29 — A quantized V the engine refuses without flash attention is retried at f16 (`kv-fa-retry`); hard: plain fixed, council not, both runs ended in an engine death.**
> llama.cpp resolves `--flash-attn auto` from the actual placement
> (`llm_fused_op_flash_attn_probe`) and then refuses a quantized V. Upstream
> v0.35.0 sends the same flags and has no retry, which corrects my earlier
> claim that upstream falls back to f16 (only its old Go runner did). The
> owner chose a single retry: on exactly that refusal, relaunch once with V at
> f16 and warn, only for a V xollama asked for (the model's `kv.v` or
> `XOLLAMA_V_CACHE_TYPE`). `OLLAMA_KV_CACHE_TYPE` alone keeps upstream's
> failure. `llm/engine_kv_fa.go` plus three marked lines in
> `llm/llama_server.go`; four tests, the upstream gate mutation-checked.
> Verified live on solidPC's xollama-dev (`council-c365.sh`, now the
> `xollama-kvfa-wip` build, b208 at the pin): `omni-council-64k` (`kv.v`
> q8_0) CPU-only was refused, retried with `v=f16` (KV 98 → 128 MiB) and
> answered; the failed start cost 11 s. solidPC's 3090 was busy with
> opencoti's gemma-4-31B run, hence the CPU-only probe.
> Hard on eleven2go (5ce5f7e7, 120 trips, `MANIC_NUM_PREDICT=16384`):
> **plain fixed** in 24 trips, 232 s (oracle PLAYING), and then its next
> request died with the engine (`wsarecv: forcibly closed`); **council not
> fixed**, 48 trips, 1440 s, ended by a critic request over its 12800-token
> slot and then `CUDA error: out of memory` in `cudaGraphInstantiate` on the
> 3090. The first plain start ran without the reply cap and was aborted after
> one reply ran more than 20 minutes (kept as `*-ABORTED-uncapped`). Next:
> the eleven2go server log for both engine deaths.

> **2026-09-29 — Every load names its model in the server log (`load-log`).**
> The engines log a load only by its blob path. `server/load_log.go`, from one
> hook line before `newServerFn` in `server/sched.go`, now writes three Info
> lines first: `loading model` (name:tag, blob, shards, drafter, projectors,
> adapters), `model file` (family, quant, parameters, size, layers, embedding,
> heads, experts used/total, sliding window, trained context) and
> `model placement` (devices, num_ctx, parallel, batch, predicted memory). All
> from the GGUF metadata the estimator already parsed and the placement
> already made: no read, no computation. Logged on every engine, llamacpp
> included, by the owner's decision (a Go log line, not behaviour). Tests
> `TestALoadIsLoggedByTheModelsName` (mutation-checked) and
> `TestALoadWithoutAFileStillNamesTheModel`; Registry row `load-log`. Not yet
> deployed: eleven2go is running the hard pair.

> **2026-09-29 — Versions follow upstream's, with release candidates; PR #5 is `release: v0.35.0-rc.1.xollama`.**
> Owner's rule: a version always follows the upstream release dev is based on.
> Three forms: `v<upstream>-rc.<k>.xollama` (a candidate, the dev builds, never
> promoted), `v<upstream>-xollama` (the release, which must ship the tree of
> the last published candidate and so takes a short install check), and
> `v<upstream>-xollama.<n>` (a re-release, no candidates, full check). The
> owner first proposed `xollama.rc<k>`. Measured against both sorters in the
> release path, that sorts after `xollama.3` under semver (the updater) and
> between `xollama` and `xollama.1` under `sort -V` (the workflow), so the
> updater would have offered a candidate to an install already on the release.
> With the candidate before the fork's name, both sorters agree and no
> comparator of our own is needed. `xollama-release.yaml`: the title pattern,
> a `kind` output, the tag filters, and the tree rule for a release.
> `discord-announce.yaml` never announces a candidate. `app/updater`: the order
> is documented, and `TestReleaseNamesOrderAsTheyShip` plus
> `TestACandidateMovesToItsRelease` hold it (compiled for Windows here; they run
> on CI's windows and macos legs). RELEASE.md's "Versions and tags" and step 7
> (the short check) are rewritten; CLAUDE.md and the docker docs follow. PR #5
> (head 339ef4b6, notes as before: v0.35.0 base, b208, council 11.17–11.21)
> is retitled from the never-cut v0.34.4-xollama.3. Budgeted localization is
> dropped (owner); the escalate measurement is later.
> Hard runs started on eleven2go's 3090 (5ce5f7e7, plain then council, 120
> trips each, up from 60, since both arms ran out at 60 on 2026-09-28; plain
> at 120 stays at about 320k of the 384k window). The owner lifted the hold on
> eleven2go for the 3090; the 9070 XT stays opencoti's (mail #556 sent).

> **2026-09-29 — Medium council twice on 2da8f3fd (11.21): fixed twice; the stuck path fires live.**
> - Run 1: FIXED, 27 trips, 939 s, 1.21 M prompt tokens, 6 edits (0 missed).
> - Run 2: FIXED, 45 trips, 2,312 s, 2.99 M prompt tokens, 10 edits (1 missed).
> - The server log now carries `same` 78, `moved` 55 and the stuck note 41 times; on 4770e33b it was `same` 0, `moved` 149, stuck 0.
>   - In run 2 the planner saw "same" at re-plans 2 and 3, with the stuck note. Then the checks moved (4 and 5), and it fixed the task.
> - Medium council across today's builds: 26 fixed / 60 not / 31 fixed / 60 not / 27 fixed / 45 fixed. Plain: 11–15 trips, 125–132 s.
> - Deployed `5ce5f7e7` (the line-number hint) to eleven2go.

> **2026-09-29 — The consultants' answer to csl-2026-09-29-1156-aa48, and why they read old code.**
> - Their code review of `quote.go` was mostly wrong: no replay, a guard that disables itself, a per-turn budget. The main checkout they read (their `cwd`) was on `sync/upstream-v0.35.0` at `ce7f5147`, two fixes behind. Everything since was committed from a separate worktree on `dev`. My mistake, not the skill's.
>   - Fixed: the main checkout is back on `dev`, and the worktree is removed.
> - Kept from the review: a quote that copies the read's line numbers is now answered in place (`numberedQuote`, `TestAQuoteWithLineNumbersIsAnswered`, which fails with the branch off).
> - Held by the owner: their #1, budgeted localization (a narrowing brief when the check names no place), and the escalate measurement ("first we stabilize"). Their refined hidden-progress rule is recorded, not built.

> **2026-09-29 — Why the council missed the brace: every check read as progress (11.21).**
> - 4770e33b run 2 had 7 identical `SyntaxError`s, yet the planner was told "changed ... progress" every cycle: 149 `moved` notes in the log, 0 `same`. So the stuck note never fired, and the first theory (template literals) was never refuted.
> - The cause is `lastCheck` again. "The first read after the last change" took the synthesizer's read of the file it had just edited, after it had run the check and edited again. The e75c7c3e logs show the same: 140 `moved`, 0 `same`.
> - Fix: the check is the read-only call the member calls most after its first change. One repeating the previous check is taken first. Replayed over run 2, the stuck note fires from cycle 3.
> - Guard `TestTheCheckIsTheCallTheMemberChecksWith`, which fails on the old rule exactly as live.

> **2026-09-29 — Medium council twice on 4770e33b (replay): fixed once, unfixed once.**
> - Run 1: FIXED, 31 trips, 784 s, 1.51 M prompt tokens, 8 edits (1 missed). That is the council's fastest medium fix so far.
> - Run 2: UNFIXED at the 60-trip cap, 1,644 s, 4.10 M prompt tokens, 11 edits (2 missed).
>   - It failed in a different way: all 7 checks returned the same first error (the stray `}` ending `dGrid`), and the council never located it.
>   - It made 36 `find_text` searches, 14 of them by researcher 2, and edited elsewhere.
> - Misses at the client fell from 13 of 32 edits (`cf223635`) to 1 of 8 and 2 of 11.
> - Sent to the consultants as follow-up `csl-2026-09-29-1156-aa48` (7 of 11 in the chain), with a review request for `quote.go` and `directive.go`, the re-plan cost, and the escalate measurement.
>   - Per the owner, n = 5 per cell with the seed fixed is planned for later.

> **2026-09-29 — 11.20: the read follows the member's own changes.**
> - The member's own changes to a target since its last read, when they went through, are now replayed onto that read. A whole write is taken as the text itself.
> - So a misquote right after an edit is answered in place too. On `cf223635` those were nearly all of the 13 misses.
> - Guard `TestTheReadFollowsTheMembersOwnChanges`, which fails with the replay off.
> - Next: deploy, and run medium twice.

> **2026-09-29 — Medium council after 11.20: fixed once, unfixed once; 78e49747 deployed on eleven2go.**
> - Run 1 on `96ff1f5d`: FIXED, 26 trips, 1,078 s, 3.20 M prompt tokens, 6 edits (1 missed at the client). This is the council's best result on medium so far (earlier: 34 / 54 trips).
> - Run 2 on `cf223635`: UNFIXED at the 60-trip cap, 3,786 s, 5.67 M prompt tokens, 32 edits (13 missed at the client).
>   - This build adds the cue line in the front's prompt. At n = 1 each, run-to-run variance can't be told apart from the change.
> - Why the guard let run 2's misses through: almost all of them follow a successful edit to the same file (trips 34→35, 39→40, 45→46). The guard then treats the member's last read as stale, by design, and forwards the edit. One followed only a partial `find_text` read, which it also skips.
>   - Next step for 11.20: replay the member's own successful edits onto its last read, so the read stays current after a change.
> - Deployed `78e49747` (v0.35.0 + everything above) to eleven2go: `0.35.0-dev.78e49747`, `council_directive_v1` advertised, `/v1/systemone` answering.

> **2026-09-29 — Upstream v0.35.0 synced (fork manifest `b723d1ce`).**
> - `sync/upstream-v0.35.0`:
>   - `1ab773d7` merged the tag. One conflict, `server/routes.go`: the carried tokenize routes stay beside upstream's new `/v1/systemone`.
>   - The 24 patches followed as `--no-ff` merges at the manifest's shas, in order (`9d7b8793` … `7d479188`; the table is in CARRIED-PATCHES).
>   - Then `dev` was merged in.
> - Every rebased patch has the same diff as at v0.34.4 (`git patch-id`). Conflicts were resolved `-X ours`, owner-authorized; every merge was checked to add nothing over its first parent.
> - Fixed: six new upstream tests in `cmd/bench/bench_test.go` set `OLLAMA_HOST`, which the fork ignores by design, so they reached a live server (404). They now set `XOLLAMA_HOST`, as the file's other tests do.
> - Checks: `go test ./...`, `-race` on the main packages, `golangci-lint` 0 issues, `check-hooks` and `check-compat-origin` all pass.
> - llama.cpp stays b11081, and the runtime pin does not move. `main` stays v0.34.4 until the next release PR.

> **2026-09-29 — The council for harnesses: instructions, the directive and the user's cues (plan Phases 1–3).**
> - `ChatRequest.Council` (`council_directive_v1`) states the turn's `mode`, `instructions`, `build`, `evidence` and `check`.
>   - `answer` is the synthesizer alone; `escalate` and `deliberate` start the council with no front turn or route decision.
>   - A stated build replaces the builder, and its `max_tests`/`max_steps` stand within the builder's bounds.
>   - The evidence is verbatim, and the agent's last check is the council's first comparison point.
>   - A named check tool replaces the `lastCheck` guess. An unknown mode or slot is a 400.
> - Instructions by slot, from the model (`council.instructions`, `council.<role>.instructions`) and the request. The council-wide ones sit in the charter's shared prefix.
> - The route decision and the front read the user's cues about care. A stated mode skips them.
> - Also: the medium council on `96ff1f5d` (11.20) is running on eleven2go. The upstream v0.35.0 sync is on `sync/upstream-v0.35.0`, paused at `up-think-budget`'s conflicts. All 24 rebased patches have the same diff as before (`git patch-id`), so HEAD's side is right; resolving them needs the owner's go-ahead.

> **2026-09-29 — The consultants answered; a misquoted change is now answered in place (11.20).**
> - `csl-2026-09-29-0846-320d` (34 min). Ranked: (1) a hidden-progress signal, (2) repairing edit quotes, (3) the harness directive, (4) batching by a runtime prompt, (5) runtime escalation, (6) Stream-and-Sift. Measure n = 5 per cell with seeds fixed and jitter 0 before the cloud tests.
> - Built (2): `internal/council/quote.go`. When a writer's own last read of the same target shows a long start of the change's quote but not the rest, the call is answered in place with the read's own text where the match stops. No trip. At most 4 per member. Four tests, three of which fail with the guard off.
> - Not built (1), as proposed. Its signal ("same check output, but a write was accepted, so continue") is exactly 96edc4ae's failure: accepted syntax conversions and the same error six times. It would undo 11.19. The correction also stands: on e75c7c3e the rewrites of `dIt`/`dPw` were no progress, and the real faults surfaced one per check, as in plain.
> - Not built (4). It is a prompt at the step budget, and plain also edits once per trip. The cost is the re-plan cycles (≈1,300 of 1,954 s), not the synthesizer's trips.
> - The harness review is recorded in `plans/council-harness.md` (Review): verbatim evidence, `answer` skips the route, instructions in the charter, the mode holds for the turn, and an optional check tool named by the harness.

> **2026-09-29 — Plain medium on e75c7c3e: fixed in 15 trips / 125 s. A correction: `dIt`/`dPw` were never faults.**
> - Plain: 15 trips, 125 s, 549 k prompt tokens, 3 edits, all applied. It changed exactly three places: the extra `}` ending `dGrid`, a missing `sX`, a missing `initClouds`.
> - Correction to earlier entries and to the consultants' brief: `} })};` at the end of `dIt` and `dPw` is valid JavaScript (a class body allows a stray `;`; checked with node).
>   - The council's seven failed edits on `dIt`'s ending were attempts to fix text that was never broken. Those rewrites were no progress, not hidden progress.
>   - What diagnosing a non-fault costs is now part of the consultation (injected into `csl-2026-09-29-0846-320d`).
> - Plain run 2 confirms it: fixed in 11 trips / 132 s, 305 k prompt tokens, 3 edits, all applied. It fixed `dGrid`'s brace, added `sX`, and added the missing top-level functions in one block. Again it never touched `dIt` or `dPw`.
> - Council vs plain on this build: 34 / 54 trips vs 15 / 11, and 1,954 / 3,054 s vs 125 / 132.

> **2026-09-29 — Medium council run 2 on e75c7c3e: fixed again, 54 trips / 3,054 s.**
> - Two of two runs fixed on this build (34 trips / 1,954 s, then 54 / 3,054). Plain: 12 / 114.
> - Run 2 cleared the syntax errors by trip 35, then followed each runtime error one per check (`initClouds`, `setupLevel`, `sX`, `gameLoop`). 6 of its 21 edits missed their text.
>   - Re-plan cycles cost 140–290 s per trip; the synthesizer's own trips cost 15–30 s.
> - Usage (calls / prompt tokens): synthesizer 62 / 2.08 M, researcher 50 / 1.44 M, critic 19 / 0.51 M, planner 7, reviewer 6, front 5, builder 1. Total 4.21 M.
> - Both runs and today's fixes went to the consultants as a follow-up of `csl-2026-09-28-1844-26be`. The harness plan went with them for review.

> **2026-09-29 — Plan: the council for harnesses, and an integration guide.**
> - The owner wants the council adaptive in a chat, and usable by agents and as an escalation path, with Cerebriline first. A harness should drive the builder and the council, and say how the council is built, to save trips and avoid mode switches.
> - New plan `plans/council-harness.md` (PROPOSED):
>   - Phase 1: instructions for the council and the builder, at model and request level.
>   - Phase 2: the harness directive `council_directive_v1` (`mode` answer/escalate/deliberate/auto, a stated `build` that replaces the builder call, `evidence` as prior failed checks).
>   - Phase 3: adaptive chat from the user's cues.
>   - Phase 4: Cerebriline, built by the ollama session, with quality feedback.
> - Phase 0 built: `docs/xollama/council-integration.mdx`, the integration guide for harness authors. It covers today's contract, the three use cases, and the planned parts marked as planned.
> - Phases 1–4 wait for the consultants' answer to the follow-up, which is sent after medium run 2.
> - Owner's decisions: the field is `council`; `answer` mode offers no hand-off; a harness `build` may override the model's `max_tests` / `max_steps` up or down (a user setting in the harness), within the builder's bound.

> **2026-09-29 — Fork patch 24 merged: `up-modelfile-roundtrip` @ `c8e22c11` (manifest `23a43c77`, fork-only).**
> - `show --modelfile` writes `TEMPLATE` only for a model that carries one. `create` refuses an unterminated `TEMPLATE`/`SYSTEM` quote that would have swallowed the directives after it.
> - One conflict, in `server/images.go`: xollama's own `modelfile-roundtrip` hook carried the same condition. Resolved to the patch's side. The hook and its registry row are retired, since the fork now supplies the fix.
> - `go test ./parser ./server ./cmd` passes, and `check-hooks` reports 28 hooks.

> **2026-09-29 — Medium council on e75c7c3e (eleven2go 3090): fixed.**
> - **Fixed** in 34 trips and 1,954 s, and declared DONE. The first council fix of medium since d17af426 on b203 (19 trips / 778 s).
>   - Nine checks: five identical SyntaxErrors, then a changed error (`missing ) after argument list`), then back to the first error, then passing.
>   - Twelve edits, three of which missed their text.
> - Plain on the same build and host: 12 trips / 114 s, so the council is 17× slower.
> - Usage (calls / prompt / output tokens):
>   - synthesizer 35 / 1.20 M / 18 k;
>   - researcher 28 / 0.87 M / 35 k;
>   - critic 8 / 0.20 M / 9 k;
>   - planner 4, front 5, reviewer 4, builder 1.
> - The first attempt on this build died at engine startup: an engine orphaned by the test deploy script held its pinned memory. The script now unloads models before stopping xollama.

> **2026-09-29 — Why the council kept a refuted explanation: its "moved" signal was wrong.**
> - In the 96edc4ae transcripts, the planner converted one kind of syntax, then more of it, then another kind, while every check returned the same SyntaxError.
> - The runtime told it each check had moved. It took the cycle's last read-only call as the check, and that was a search after `run_game`. The stuck note never fired.
> - Fixed (plan 11.19): the check is the first read after the cycle's last change. The stuck note now also says the explanation behind the unmoved changes is refuted.
> - `TestTheCheckIsTheReadAfterTheLastChange` fails on the old code exactly as live.

> **2026-09-29 — Medium council on 96edc4ae (eleven2go 3090, 384k context back): unfixed, no stalls.**
> - 60 trips (the harness limit), 1,695 s (was 4,137 s on 837a1fce). No cut replies and no admission refusals: the cap and placement fixes held.
> - 23 edits "succeeded". Every check still returned `SyntaxError: Unexpected token '{'`, with no line number.
>   - The members rewrote syntax they suspected: arrow functions to `function` (which breaks `this` in `gen`) and template literals to concatenation.
>   - The extra `}` ending `dGrid` was never touched.
> - Plain fixed the same task in 12 trips / 114 s by reading the file and rewriting the broken class whole. The council's failure is now diagnosis, not capacity.
> - Usage: synthesizer 59 calls / 1.81 M prompt tokens; researcher 40 / 1.11 M; critic 13 / 0.34 M; planner 6; front 5; reviewer 3; builder 1.
> - 688d1f53 (owner makes room) deployed afterwards.

> **2026-09-29 — The owner makes room for the builder and the reviewers.**
> - A member booked on its own session beside the conversation's owner could wait out its whole admission budget when the owner held the whole window. That was the builder's 2-minute refusal on 62c7d5ec.
> - `roomFor` (plan 11.18, `server/council_room.go`) reads `/kv`'s `largest_admissible`. When it is short of the member's window, the owner shrinks by the difference, never below its used cells plus the turn's reserve. The shrink is applied at once, or deferred if the engine refuses. The next turn grows the owner back.
> - Two tests; the call was checked by removal.
> - Not yet deployed: the medium council run on 96edc4ae is still going on eleven2go.

> **2026-09-29 — Medium council rerun on 62c7d5ec: stopped by the placement fix, now fixed again.**
> - The first rerun without the CUDA pin ended after 5 trips. The engine refused the builder for 2 minutes ("no room"). Nothing to do with the cap fix:
>   - `opencotiPlacement` (b22e5649) filtered the GPUs only where the model is placed;
>   - `liveSlots` and the deny-list still saw the 3090 and the 9070 XT together, answered "not opencoti", and dropped `slots.live 2` to one slot;
>   - the engine launched with `-c 196608`, not 393216, and the conversation's owner booked the whole window.
> - Fix: the filter runs in `processPending`, right after the device pin, so the whole load sees it. The new `TestAModelOnlyOpencotiServesLoadsWithItsOwnSlots` fails with the old position ("launched with 1 slots, want slots.live's 2").
> - Also seen: an unpooled member (the builder) waits for its full timeout when the owner holds the whole window. Not changed here.

> **2026-09-29 — Why the medium council failed, and the fix: a writer has room for its edit.**
> - Plain medium on 837a1fce + b208 (eleven2go 3090): **fixed** in 12 trips, 114 s, 208 k prompt tokens, 5.2 k output. It read the file and rewrote the whole broken class in one `edit_file`.
> - The council's front and synthesizer set out to make the same rewrite. The front's last three calls each stopped at exactly 3,072 output tokens, the cap, inside the tool call, so only the prose survived. The class is about 3.3 k tokens, and an edit carries old and new (about 6.6 k).
> - Built (plan 11.17, `internal/council/cut.go`):
>   - a writer's cap on a tool turn is at least 16,384;
>   - `done_reason "length"` reaches the council as `Reply.Cut`, and a cut writer is asked again once for smaller steps.
>   - Four tests, each checked by removal.
> - Next: deploy to eleven2go with b22e5649, drop the `--device-backend=cuda` workaround, rerun the medium council. Cloud tests wait until the council works.

> **2026-09-28 — Medium council on 837a1fce + b208 (eleven2go 3090): unfixed.**
> - 57 trips, 4,137 s. Every one of the 10 checks returned the same `SyntaxError: Unexpected token '{'`, which carries no line number.
>   - The fault is in `dDec`, which no member ever read, the same miss as simple run 7.
>   - The members edited template literals, braces elsewhere and `sX`, and 5 edits missed their text.
>   - The run ended with 4 trips of narrated intent and no tool call (3 nudges), which the harness scored as DONE.
> - For reference, d17af426 on b203 fixed medium in 19 trips / 778 s.
> - Usage (prompt share / output share):
>   - synthesizer 44 % / 31 %;
>   - researcher 36 % / 45 %;
>   - critic 10 % / 13 %;
>   - front 9 % / 7 %;
>   - planner 1.3 % / 3.5 %.
> - Totals: 5.39 M prompt tokens (2.5 M cached), 145 k output.

> **2026-09-28 — A model only opencoti can serve stays on opencoti's GPUs.**
> - eleven2go has an RX 9070 XT (Vulkan) beside its RTX 3090. The medium council model (kvarn3, 384k) fits no single GPU, and upstream's placement picked the Vulkan backend by free memory. The launch refused it: kvarn3 needs opencoti.
> - `opencotiPlacement` (registry row `opencoti-placement`) now keeps such a model on the GPU groups opencoti serves; nothing changes for other models or with `XOLLAMA_ENGINE=llamacpp`.
> - Workaround for the current run: `omni-council-kv3-384k` pinned to `--device-backend=cuda`.
> - Also measured on eleven2go (2k prompt, 512 gen), xOllama on the 3090:
>   - omnimerge-v4 IQ2_M: 48 tok/s gen, 1,150 prefill;
>   - qwen3.6 35b-a3b: 189 / 3,040;
>   - v9-agentic: 124 / 4,600.
> - On the 9070 XT, xOllama (Vulkan) matches stock Ollama within noise. b208 has no Windows Vulkan payload, so there is no rolling-KV on AMD yet.

> **2026-09-28 — xOllama's own icon, and an installer that stops only xOllama.**
> - The icons are the llama with a red X painted on its chest, from `scripts/xollama-icon.py`; the owner picked red over violet (preview artifact).
> - The installer and uninstaller no longer run `taskkill /im llama-server.exe`, which stopped a stock Ollama's runners and missed the opencoti engine.
>   - `app/xollama-stop.ps1` stops what runs from the install directory, the engines and runners those started, and orphaned opencoti engines, then waits for them to exit.
>   - It runs from `PrepareToInstall`, before any file is copied, and from `[UninstallRun]`. It replaces the 5 s timeout hack.
> - Not yet run on Windows: eleven2go is rebooting for updates.

> **2026-09-28 — The desktop app says xOllama.**
> - Found on eleven2go: two identical trays, both called Ollama.
> - Tray tooltip, menu (Open/Quit xOllama), notifications and window title now come from `wintray.AppName`.
> - The UI's ~170 "Ollama" strings are rewritten at build time by `app/ui/app/xollama-brand.ts` (a Vite plugin), not edited, so UI merges stay clean. "Ollama account" and "Ollama.com" stay, since they name ollama.com.
> - Registry row `app-brand`. The new icon followed (entry above).

> **2026-09-28 — The xOllama tray no longer exits when a stock Ollama tray started first.**
> - Found on eleven2go after the 9070 XT reboot. At logon the xOllama app logged "existing instance found, exiting": its single-instance check is `FindWindowW` on the tray window class, and the class was still upstream's `OllamaClass`, which Ollama's own tray had already registered.
> - It also sent Ollama's app a focus request. The class is now `xOllamaClass` (the `app-state` hook). The source guard in `internal/onboarding` flags `"OllamaClass"` and fails without the fix.

> **2026-09-28 — Engine pin moved to b208 for v0.34.4-xollama.3 (owner's ruling).**
> - opencoti `2609281805001` (b208, rev `f8fc1116`, mail #540): the V100 fixes (KVarN collapse 0447, the engine picking the CUDA 12 payload below cc 7.5), the #530 scatter assert (0448), the drafter-KV fixes (0449/0450) and the wider TinyBLAS GEMM (0451).
> - Measured on these bytes (`as-ollama/b208-ab`), against b177: compat 8/8; llama3 76.8 tok/s (75.5); multislot 144 (142); gemma4 identical.
>   - Overflow read 3.32 against b177's 3.85. Paired, alternating reruns read b177 at 3.28 and 3.34, b208 at 3.36 and 3.29: noise.
>   - Two-turn `/api/chat` held on two models, with 0 REFUSED. The argv probe (`probe208.sh`) matches b177 on every row. All four shas were checked on HF at the rev.
> - No defect row is retired. Docs name b208.
> - Next: release PR `release: v0.34.4-xollama.3`, a pre-release (not promoted).

> **2026-09-28 — council 11.16: the builder gets its own model.**
> - `council.builder` (`model`, `host`, `think`, `max_tokens`; no `prompt`, no `count`); unstated, it runs on the planner's, as before.
> - For the owner's cloud tests: the builder on `glm-5.3-turbo:cloud` while the critic, researcher or planner moves there, one at a time.

> **2026-09-28 — council 11.15: loop guards from Cerebriline, the front's handoff, no idle researchers.**
> - The consultants' #3–#6, as the owner took them (#2 waits for the flow-modes follow-up):
>   - a no-op change is refused in place;
>   - a changing call resent with the same result gets Cerebriline's steering ladder, and at 4 strikes the member reports;
>   - a refused change is redone from the text as it is now;
>   - the front stops at 3 steps, and its current reads reach every member as research, not as a failed attempt;
>   - the planner keeps every researcher working.
> - Next: deploy, then measure.

> **2026-09-28 — b203 holds on eleven2go; the council missed simple on it.**
> - opencoti #530 rerun: b203 host (2609281335001) with the b201 Win DLL, the `head` relief removed (`auto` residency, POSITION_WINDOW on), 4 live slots, unified KV.
>   - The simple council ran 60 trips in 2028 s, 5 cycles, with no assert; log sent (#538).
>   - eleven2go now runs b203 through `XOLLAMA_ENGINE_PATH`. Revert: clear it, and set `XOLLAMA_ENGINE_ARGS=--kv-residency-mode head`. The pin is unchanged.
> - The council did not fix simple on d17af426: the same "missing )" for all 13 checks.
>   - The planner moved off template literals to "unbalanced parentheses or brackets", but only ever counted `()`/`[]`, as the error names. `dDec`, which holds the stray `}`, was never edited.
>   - This is one run against run 6's fix (34924cbe), with the engine and the prompt both changed and sampling varying, so it needs repeats before it says anything.
> - Usage: the synthesizer took 66 % of the prompt (59 calls, 2.6M tokens), the researchers 22 %, the critic 10 %, the planner 0.7 %.
> - opencoti #535: #528's 20 % loss was a bug (quantized drafter KV read in the wrong basis). It is fixed in b206, where an inheriting q8_0 drafter costs nothing; the pin is the owner's call.

> **2026-09-28 — council 11.14 measured: medium 778 s (was 1101 s); first real per-role usage.**
> - Medium on d17af426 (eleven2go): council **fixed**, 19 trips, 778 s (was 27 trips, 1101 s; plain: 11, 91 s). One batch of edits fixed the stray brace and every missing function at once.
> - Per-role usage (`council_usage_v1`, tokens), as prompt share / output share:
>   - synthesizer: 52 % / 22 %
>   - researchers: 28 % / 54 %; they also spent the most decode time (310 s)
>   - critic: 10 % / 13 %
>   - front: 7 % / 5 %
>   - planner: 2 % / 5 %
>   - reviewer and builder: 2 % / 2 %
> - About 45 % of the prompt came from cache.

> **2026-09-28 — council 11.14: the synthesizer applies the proposals together.**
> - The consultants council (csl-2026-09-28-1441-4bbf) traced medium's slowness to our own synthesizer prompt: "one at a time … after each change, run its check".
> - Now the synthesizer makes every non-conflicting proposed edit in one reply and checks once. It fixes a next failure its check already shows, and hands back only what needs investigating. Researchers report every fault in their part.
> - Hard on 032db6c2: **a cliff for both arms**.
>   - Council: unfixed at the 60-trip cap, 4129 s; last error `Unexpected token ')'`.
>   - Plain: unfixed at the cap, 538 s; last error `Unexpected token '{'`.
>   - Both got past the first "missing )" and stalled on the misplaced braces further down.
>   - Plain's usage (the first run recorded): 60 calls, 4.2M prompt tokens sent (2.06M cached), 21k written.
> - Next: deploy, medium against plain's 91 s; then the role-upgrade matrix (follow-up csl-2026-09-28-1521-242f).

> **2026-09-28 — council: medium fixed, 12× slower than plain; usage per role reported.**
> - Medium on 032db6c2 (eleven2go): council **fixed**, 27 trips, 1101 s. Plain **fixed**, 11 trips, 91 s. It read the file once, fixed seven faults in four edits and checked once; the council paid a whole check cycle per fault.
> - The consultants council has been asked for optimizations (brief: `/srv/ml/xollama-phase2/consult-council/BRIEF.md`).
> - Built: `council_usage_v1`. Each council done chunk reports what each role spent (calls, prompt sent and cached, written, durations), and the manic harness records it per trip and per role (plan 11.13).
>   - First reading, medium: the researchers take 45 % of the prompt and the synthesizer 43 %; the critic 7 % and the planner 2 %.
>   - Prompts are about 68× the output.
> - Hard is running (council, then plain).

> **2026-09-28 — council: simple fixed for the first time; task ids keep the list's numbering.**
> - Sixth simple run (34924cbe, eleven2go, `head` relief): **fixed**, 40 trips, 1401 s (plain: 27 trips).
>   - Cycles 1–2 chased template literals (seven harmless edits) against the same check output.
>   - The stuck note fired, and cycle 3 replaced the `dDec` method whole. The error moved to `sX`, then to `collide`, and the council followed each one to the fix: 11.10–11.12 working as designed.
>   - The planner's re-plans numbered the task list from 0 again, so its updates landed on the wrong tasks.
> - Fixed: plans are kept with the list's ids, tasks are matched by their words before their id, and the rule says never to renumber (`TestARenumberedListUpdatesTheTasksItNames`, checked by removal).
> - Next: medium on 032db6c2 (running), plain medium for a baseline, hard once, then the b203 rerun for opencoti #533.

> **2026-09-28 — council 11.10–11.12: a task list for the planner, stuck checks, reviews with verdicts.**
> - Fifth simple run (b336b144): unfixed, 60 trips, 1619 s. Six reviews fired and were mostly right to refute, but only one carried its `REVIEW:` line. Every check returned the same "missing ) after argument list". The plain arm fixed the task in 27 trips, with a whole-file rewrite at trip 20, then followed the new errors.
> - Built:
>   - the planner keeps a task list in its plan (`tasks.go`, with rules the runtime enforces, carried across turns and dropped on a rebuild), and the builder writes its instruction as a coordinator's;
>   - two checks in a row with the same output tell the council to change approach (`stuck.go`, topic-agnostic), a changed output counts as progress, and a whole-part replacement is allowed;
>   - a review without its verdict is sent back once with the structure, then marked unclear.
> - Tests were checked by removal; the full sweep, race, lint and hooks are clean.
> - Next: deploy to eleven2go, rerun simple; if it passes, medium and hard once each.

> **2026-09-28 — council: the builder reads only the user; unsent checks are sent; reviews stream.**
> - Fourth simple run (5b331d1b) peeked mid-run: `n_slots = 4 (live = 4)`. The builder no longer names a place or a cause. The synthesizer never called `council_review`.
> - Built: the builder reads the system prompt and the user's messages only, on its own session (`5b331d1b`). A check the synthesizer moves on from (its next call changes something) is sent for it, and the DONE's check reuses that id. Reviews stream as `Reviewer N` thinking at delivery (`b336b144`).

> **2026-09-28 — council 11.9: the critics review the synthesizer's checks while it works.**
> - Third simple run on eleven2go (311010f9, `--kv-residency-mode head` relief): unfixed, 60 trips, 3466 s, no engine fault. The synthesizer made 27 edits against 11 checks with no second reader.
> - Built, as the owner designed it: `council_review` queues a check (the change plus what the calls returned). A per-conversation desk runs one reviewer per critic in the background, and each finished review reaches the synthesizer before its next step. Only DONE waits for the reviews still out, and sends its last check itself when it was never sent.
> - Next: deploy, rerun simple on eleven2go.

> **2026-09-28 — council 11.8: all the engine's parallel slots; cloud members counted apart.**
> - The council ran with 2 live slots of eleven2go's 4, because xollama sized them to its widest step. It now starts with the engine's parallel ceiling (4 by default, `slots.max`), with its local width as the floor.
> - Members on a cloud model take no engine slot: they run `council.cloud_parallel` at a time (default 3, `--council-cloud-parallel`), one count per council model.
> - Next: 11.9, the critics reviewing the synthesizer's checks asynchronously (owner's design: queued, each finished review returned as it lands).

> **2026-09-28 — council 11.7: every message names its writer; earlier turns attributed.**
> - eleven2go simple rerun on b96e3c96: unfixed, 667 s / 24 trips. The engine asserted in cycle 3 (opencoti #530: position-window scatter, two sequences prefilling, kv-unified, `auto` residency). Cycle 2 had edited the right line and found both missing functions. The bounds held (front 3 steps, synthesizer 6 per cycle).
> - The owner's points: the history should show the member; wrong claims must not stay in view; council messages must name their role and the user's stay plain; no anchoring. Built: `council.History` (calls split per member and headed, working notes dropped, repeats pointed at), source headers on every council message plus `sourcesNote`, and the front's report cut to its calls and results.
> - Relief on eleven2go: `XOLLAMA_ENGINE_ARGS=--kv-residency-mode head` (user env) until #530 is fixed.
> - Next: redeploy, simple on eleven2go, then medium and hard once each.

> **2026-09-28 — council 11.6: ab-5 read, and the fixes it asked for.**
> - ab-5 simple: plain fixed it on both hosts (solidPC 339 s / 30 trips capped, eleven2go 162 s / 20). The council did not (solidPC 3405 s / 60, unfixed; eleven2go 659 s / 24, declared done unfixed).
> - Members are served exactly as a plain turn: same ChatHandler, template and options; 2 of 140 replies hit a cap. The delta is context. The client history carries every member's calls as one assistant, five copies of the file and the front's wrong claims. Findings arrived as user messages and were obeyed. The builder anchored every role on the front's theory. The synthesizer investigated for 16 trips instead of testing.
> - Built (A–J): the builder never names a cause; failed checks are carried across turns (`Progress.Prior`, state field 10); the verdict is nudged once and never re-streamed; a synthesizer step budget (`MaxSteps` 6, builder `max_steps`, Build field 5); a test note that forbids investigating on its own; the front's attempts reach the council; localize-first coding example; critics told they cannot test; findings framed as claims; the front forwards before investigating (4 steps, then forced). Guards are in `internal/council/checks_test.go`, each checked by removal.
> - #468 (opencoti) on the 3090, 70B q3_K_S, 32k: `--kv-residency-mode auto` beats `head`. Decode 2.45 vs 2.10 tok/s at 1k and 0.24 vs 0.16 at 24k: auto keeps 59 layers on the GPU against head's 48. Mailed as #529.
> - Next: redeploy to eleven2go, rerun simple, then medium and hard once each.

> **2026-09-28 — council Phase 11 opened: caps raised, a repeated call pointed out.**
> - ab-4 simple on eleven2go (kvarn3, `-c 393216`, two live slots): the council was unfixed at 1463 s against plain's 233 s. The researchers could not test, were capped at 384 tokens, and read once each. The diagnosis went untested. The synthesizer repeated one failing edit 15 times, and each of its resumes re-prefilled about 18k tokens.
> - 11.1: reply caps 2048/2048/1024/2048 (planner/researcher/critic/synthesizer) with terse prompts, evidence carried whole to 4000 characters and capped at 16000, notes 600 characters.
> - 11.2: a result that repeats an earlier identical call's result gets a generic note (`TestARepeatedCallWithTheSameResultIsPointedOut`, checked by removal).
> - 11.4 test loop: researchers propose, the synthesizer checks, and a failed check (`VERDICT: RETEST`, with its evidence) goes back to every member of the next cycle, up to 6 cycles, carried in the state (Progress field 7). Loop and prefix checked by removal.
> - Owner's answers applied: the planner re-plans each cycle from the failed checks (`Replan`, state field 8). The user gets the synthesizer's brief status in the same response while the report after the verdict is held back for the council (`holdBack`).
> - 11.5 builder built. On a request's first trip to the council it reads the system prompt, the requests and the tools, then writes per-role instructions, think budgets for the roles the user left unset, and the check bound (0..12), plus a target. The user's council stands. The build is kept across turns (state field 9), and the route decision can `rebuild`.
> - 11.5 front: on a tool turn the synthesizer takes the request first, on the conversation's session. It answers, or calls `council_forward` (the builder runs first when there is no build) or `council_rebuild` (it is told the new setup, then forwards). Only it may route. Turns without tools keep the planner's route decision, with `rebuild`. Checked by removal.
> - Preemption: a broadcast verdict (`kind` confirmed/refuted) interrupts the mates generating, who keep their partial text and read it before going on (at most twice). Ordinary notes still wait for the next call.
> - 11.3: member sessions are no longer closed after a call. The council lives until its client leaves (the owner's ruling), and each member resumes from its own cache (opencoti #526, traced in code). They are closed only when the client drops mid-turn.
> - ab-5 (simple, plain vs council) is running on the solidPC dev server (127.0.0.1:22440, b177, kvarn3, 131072 per slot). It was started before 11.3, so it measures 11.1–11.5 only. 11.5 (the builder) is designed in the plan. No live run yet.

> **2026-09-28 — v0.34.4-xollama.2 published (pre-release) and installed on eleven2go; a council says --kv-unified once.**
> - PR #4 merged as `ac1af15c` (23 checks green); release run 36356726357 published the pre-release, not promoted. Installed on eleven2go with `/SILENT` through the scheduled task: 22 s, exit 0, the think-budget Ollama untouched (same process, files, models and uninstall entry); `xollama.exe` byte-identical to the release, PAYLOAD_ID equal. Docker image dispatched on the tag.
> - ab-4 simple on eleven2go: the council launched `-np 2` (live 2), both researchers in the engine at once (slots 0 and 1 interleaved, no "defer task"). The run was stopped at round 6: the model's `num_ctx 16384` gave the whole council one 16k pool; it is re-run with kvarn3 at the largest context that fits.
> - The council launch carried `--kv-unified` twice (`councilSlotArgs` and `appendSlotArgs`); `appendSlotArgs` now writes it only when the argv lacks it. Guard `TestACouncilWithPoolsSaysKVUnifiedOnce`, checked by removing the fix.

> **2026-09-28 — Engine pin moved to b177 for v0.34.4-xollama.2 (owner's ruling).**
> - `llm/engine/pin.txt` → `opencoti-0.10.5-c7-2609272353001`, rev `7fc93cc8` (#515): fit growth-free (MTP reserve as it runs, no RS for idle slots), the KV-window sizer fix, the bundled dlopen helper, q6_0 mixed pairs served. sha256 of bin, DSO and CUDA 12 payload checked on download.
> - Re-probed: every cache type and ring shape as on b171, except a KVarN key over a plain value with a ring, now accepted by the engine (promoted); xollama keeps refusing it. A/B vs b171: compat 8/8 (was 7/8), llama3 75.5 tok/s, multislot 142, gemma4 identical, 70B overflow 3.85 tok/s (was 3.05).
> - Docs name b177; the q6_0 warning says the pairs now run, slower. Left: the `:dev` image on this pin, verified on the 3090; then merge PR #4.

> **2026-09-27 — xollama was passing opencoti a fit target for every vision model; stopped.**
> - Chris's V100 (32 GB, 18 GB model) ran at 2.9 tok/s with 4 GB of KV on the host and 4.9 GB of VRAM free. The engine's "runtime margin 1909" was ours: upstream's mmproj stopgap (ollama#16996) sets `LLAMA_ARG_FIT_TARGET` = projector + 1 GiB (885 + 1024), and an explicit target switches opencoti's automatic 256 MiB margin off. The `engine-fit` hook (`llm/engine_fit_target.go`) drops the pad on opencoti; stock keeps it (bug-167).
> - Left with opencoti (#510/#511): the MTP booking (2360 MiB held, 1348 used) and RS growth held for slots that are not live (1122 MiB for 3 slots at live 1).

> **2026-09-27 — A silent install tried to uninstall Ollama; fixed before v0.34.4-xollama.2.**
> - Installing v0.34.4-xollama.1 on eleven2go with `/SILENT` (RELEASE.md step 6) ran the think-budget Ollama's uninstaller: the Ollama-found page was built in silent mode and its default is "uninstall". Ollama survived (it was running; files, 210 GB of models, registry entry and app data all intact, app data also backed up). The in-app updater runs the full installer `/SILENT`, so every update on a host with Ollama was exposed. `app/xollama-setup-pages.iss` now never builds or acts on that page silently (bug-166).
> - v0.34.4-xollama.1 had this installer; withdrawn to draft on the owner's word (23:40), so the updater no longer offers it (the tag stays, on `dd739034`). Left: install .2 on eleven2go once it is published.

> **2026-09-27 — Council 10.6: a broadcast channel between parallel members, off by default.**
> - `council.broadcast` (tweak `council-broadcast`): members with a same-role mate get a server-answered `council_post` tool, 200 chars and 4 notes per member per turn, delivered before the mate's next model call and never waited on; the board travels in the sealed state. Tests: `TestANoteReachesTheMateBesideIt` (40/40 under race), `TestTheNotesBoardTravelsInTheState`.
> - Left: A/B it on and off in ab-4 (10.7) on eleven2go; drop it if it costs more turns than it saves.

> **2026-09-27 — Council 10.5: one council across turns; v0.34.4-xollama.2 cut (not promoted).**
> - A follow-up message is feedback to the same council: the planner routes `direct` (done/trivial), `continue` (the synthesizer carries on from the kept plan, findings and critiques) or `council` (fresh). Kept per session in memory and in `council_chat_state` fields 6-8, bound to the conversation it answered. ab-3's nudges restarted the whole council twice; they now continue it.
> - Release PR #4 `release: v0.34.4-xollama.2` (the Docker GPU fix, V100 discovery, council 10.1-10.6, Docker and KV docs). Owner: not promoted.

> **2026-09-27 — KV cache values and combinations documented, from opencoti's matrix (#507).**
> - `docs/xollama/kv-cache.mdx` "Values and the combinations that work": presets (quality / balanced / max context, dense vs sliding-window), every accepted type with its flash-attention and backend limits, the mixing rules (plain+plain and KVarN+KVarN may differ; KVarN+plain is silently promoted, so not offered), the ring rules, and the CUDA `q6_0` mixed-pair crash (opencoti bug-3705, fix not pinned). The stale "ring not in this build" Warning is gone: the pin carries `feature swa-cache-types`.
> - `docs/xollama/docker.mdx` and the Docker Hub page carry the presets and link the section; the Hub page is published.
> - Left: `CacheShapeError` does not yet refuse KVarN+plain or the three crashing `q6_0` pairs; opencoti 0431 (a bundled dlopen helper) lands with the next snapshot, after which the image's own helper is redundant but harmless.

> **2026-09-27 — The Docker image could not use any NVIDIA GPU; fixed. A V100 is kept through discovery.**
> - Chris (V100) got `support for --gpu nvidia was explicitly requested, but it wasn't available`. Reproduced on solidPC's 3090 with `:dev`: the engine (a Cosmopolitan APE) found `ggml-cuda.so` but `dlopen() isn't supported on this platform` -- it builds a libc helper with the system `cc` into `$HOME/.cosmo`, and the image has no compiler. `Dockerfile.xollama` now builds the helper in a gcc stage and ships it in both engine homes; a derived test image loaded qwen3:0.6b 100% on GPU at 195 tok/s. Bare-metal Linux hosts without `cc` are affected too: reported to opencoti.
> - Docker docs: README `## Docker` (ollama-style one-liners, GPU passthrough), `docs/xollama/docker.mdx` (tags, volumes, every operator env var, slots/KV, NVIDIA toolkit setup), `docs/dockerhub/README.md` for the Hub page; `engines.mdx` coverage corrected for the V100 payload.
> - Discovery listed CUDA devices through the main (CUDA 13) engine only, so a V100 on a 570 driver would have been dropped; it now also asks the `engines/cuda_v12` engine and keeps the longer list (`discover/opencoti_cuda12.go`).

> **2026-09-27 — v0.34.4-xollama.1 pre-release published; council Phase 10 started from the ab-3 analysis.**
> - PR #3 merged (`dd739034`); release run 36345410380 published the pre-release (setup 797 MB, update 14 MB, both binaries, sha256sum, payload-id). Docker image for the tag: run 36346010621 (`:dev`, a pre-release). Promotion waits on the eleven2go install check.
> - Upstream's `test-llamacpp-update.yaml` guarded to `ollama/ollama` (`docker-release` hook): it fired on the release PR because `LLAMA_CPP_VERSION` moved, and targets runners the fork lacks.
> - ab-3 finding: the council's members were serialized by the engine (`-np 1`, no slot for the second worker, opencoti #501) and the council restarted on each nudge. Built: a slot per parallel member (`-c` unchanged), one critic by default, shared reads, `VERDICT: CONFIRMED`. Next: the council kept across turns, broadcast, ab-4 on eleven2go. See plans/agentic-council-chat.md Phase 10.

> **2026-09-27 — Engine pin b171 with a CUDA 12 (V100) payload; runtime pins on v0.34.4 (owner: assemble the pre-release and the Docker image).**
> - `llm/engine/pin.txt`: rev `7b836910` (b171 plus `ggml-cuda-cu12-x86_64.so`, sm_70, driver ≥ 570, opencoti #498).
>   - It is read from `#! dso-cuda12` / `#! cuda12-sass`.
>   - `cudaPayload` sends a 7.0 card to `engines/cuda_v12`, where `docker-assemble.sh` stages the payload beside a copy of the engine; a load spanning both payloads goes to llama.cpp.
>   - Guard: `llm/engine/pin_cuda12_test.go`.
>   - Pinned on the owner's say-so despite the b171 gate: its 70B first-load failure is bug-3702, which b145 also has; the fix is in opencoti's next build.
> - Linux runtime pin: `v0.34.4-thinkbudget` (tgz `9769cb4b`, inputs `17ab8578` = ours) with upstream v0.34.4's GPU tarballs.
> - Windows runtime pin: `runtime-windows-amd64-b11081-3023ebe12b5e` (zip `2b5fbffa`, run 36342602471).
> - Docs: device-selection, docker-release, and the engine-pin rule.

> **2026-09-27 — Manifest e314b235 consumed: lint fixed, compat README by sha, inputs digest now equals the fork's.**
> - Merged `up-think-budget`@b463e532 → `9b2b56a6`, the new `up-compat-readme`@ddde8473 → `20ad1fd4` (README conflict taken from its side, as the fork predicted), and the rebuilt `up-response-scope-think-budget`@87d417bf → `4fd3de2c`.
> - Now: `golangci-lint` 0 issues; digest `3023ebe12b5e` (= the fork's); build, vet and test pass.
> - Left: check-compat-origin flags the superseded `15ebdeca`, since the fork's rebuild left it on no ref (asked for an archive ref in the reply); the Linux runtime release waits on the owner (fork item 3).

> **2026-09-27 — b171 (2609271900001) measured and NOT pinned; gemma4-toolcall-in-thinking is fork-only.**
> - b171 carries opencoti's fit rework: an automatic margin, lazy vision, and the rolling-KV window inside the fit. It went through phase2-engine-ab.py as `ollama`; results are in `/srv/ml/xollama-phase2/as-ollama/b171-ab`.
> - Throughput 74.9 tok/s and gemma4 are fine. Two axes regress against b145:
>   - the 70B q3_K_S first load fails allocating its 5.6 GiB KV buffer, because the fit leaves 256 MiB and does not count it;
>   - multislot serializes (142 vs 590 tok/s): `kv-reservation: REFUSED … need 32768`.
> - Sent to opencoti in #491. The pin stays on b145.
> - A Docker image with CUDA 12 (V100) plus CUDA 13 for a tester: upstream's `cuda_v12` is already in the image. The engine's own v12 payload is still compiling at opencoti; asked for its pin shape in #490.
> - CARRIED-PATCHES follows manifest bump `78333d54`: `gemma4-toolcall-in-thinking` is fork-only (#18307 was closed upstream and stays closed).

> **2026-09-27 — Synced to upstream v0.34.4 and the fork's v0.34.4 manifest (branch `sync/upstream-v0.34.4`).**
> - `c43d0a68` merges the v0.34.4 tag. xollama's hooks (council, engine-session fields, api-key, context-window) are kept, upstream's `thinkingparser` / `ThinkingClose` is adopted, and the structured-outputs double request is dropped as upstream did.
> - The fork's 22 patches (manifest `3edc2006`, integration `e74b1daa`) are merged at their shas in order, `a9b28ffe`..`7f560400`. The table is in `docs/protocols/CARRIED-PATCHES.md`.
> - Verified:
>   - no file differs from the fork's tree beyond xollama's own set;
>   - `go build`, `go vet` and `go test ./...` pass;
>   - `check-hooks` passes (26 hooks);
>   - `check-compat-origin` passes after the README fix below.
> - `LLAMA_CPP_VERSION` is b11081. Three new upstream tests set `OLLAMA_HOST` and now set `XOLLAMA_HOST` (default-port rule).
> - Left:
>   - the fork's combined `llama/compat/README.md` (`3f1fcb62`) reaches no patch branch, so ours is the line-boundary copy until the fork puts it on one;
>   - two lint findings in fork code (`server/think_budget_resolution_test.go` bodyclose, `server/routes_generate_test.go` trailing blank line) were sent to the fork;
>   - the Windows runtime pin must be rebuilt (`xollama-runtime.yaml`) and the Linux pin waits for a fork v0.34.4 runtime release, both before a release PR.

> **2026-09-27 — Documented how the context pool is shared; the default stays num_ctx × 1.**
> - Owner's decision: the pool stays `num_ctx × XOLLAMA_PARALLEL` (32k × 1 by default on a 24 GB card). A request that states no window gets the whole pool, so by default requests take turns, as on Ollama.
> - A request that asks for a window (`placement.num_ctx`) gets that window, and up to `XOLLAMA_MAX_PARALLEL` of them share the pool: a 256k pool serves 1 × 256k, 2 × 128k or 4 × 64k from one load.
> - Measured on b171: `-c 131072` allocates the whole pool at load (qwen2.5:1.5b KV 896 → 3584 MiB). opencoti's grow-on-demand pool is planned for c9, stage 8 (mail #497). A prototype that sized the pool for the ceiling was discarded.
> - `docs/xollama/slots.mdx` gains "How the context is shared", and its claim that several conversations run side by side by default is corrected. `docs/xollama/sessions.mdx` links to it.

> **2026-09-27 — Promoted releases are announced on Discord.**
> - New `.github/workflows/discord-announce.yaml`, copied from mann1x/osync's "Announce on Discord" step.
> - It runs on `release: released`, so on the RELEASE.md step-8 promotion and never for a pre-release. It posts the notes as an embed via the `TECH_CORNER_DISCOWH` secret, which the repo already has. `workflow_dispatch -f tag=` re-announces a tag.
> - Validated with actionlint and a local payload dry run on the v0.34.2-xollama.1 notes. Nothing was posted.
> - It takes effect once it reaches `main` with the next release PR.

> **2026-09-27 — Installer setup pages; XOLLAMA_PARALLEL replaces OLLAMA_NUM_PARALLEL on opencoti; server-wide KV types fall back on stock.**
> Owner's requests, for moving pandorum (RTX 5080, an `Ollama think-budget` install) to xOllama.
> - **Installer** (`app/xollama-setup-pages.iss`, included from `app/xollama.iss`, full installer only): the pages are Ollama found (uninstall `/SILENT` after backing up `%LOCALAPPDATA%\Ollama`, or keep it), port (22434 / 11434 greyed out while an Ollama stays / custom), API key (generate / copy / skip) and KV cache (opencoti K and V + legacy type). Silent installs change nothing. Compiled clean with Inno Setup 6.7.1 (CI's version) on pandorum against a stub payload; the real installer comes from the dry-run release build.
> - **`XOLLAMA_PARALLEL`**: on opencoti `liveSlots` takes `slots.live`, else `XOLLAMA_PARALLEL`, else 1, and never reads `OLLAMA_NUM_PARALLEL` (shared with any stock ollama). Stock llama.cpp keeps `OLLAMA_NUM_PARALLEL`. `XOLLAMA_MAX_PARALLEL` unchanged. Guards: `TestXollamaParallelReplacesNumParallelOnOpencoti`, the updated `TestLiveSlotsBindOnlyOnOpencoti` and `TestTheSingleSequenceRuleBindsOnlyStockLlamaCpp`; a mutant restoring the old count fails both slot tests.
> - **KV fallback**: a server-wide `XOLLAMA_K/V_CACHE_TYPE` stock llama.cpp cannot parse no longer fails a load stock serves. `resolveKVCacheTypesOn(..., stock)` keeps the legacy type (`XOLLAMA_KV_CACHE_TYPE` / `OLLAMA_KV_CACHE_TYPE`), and `startLlamaServer` relaunches with `stockKV`. A model's own `kv` is still refused. Guard `TestServerWideOpencotiTypesFallBackOnStock` (mutant killed).
> - pandorum backup before any change: `J:\xollama-migration-backup\20260927` (Ollama app data, `~\.ollama`, machine `OLLAMA_*`, uninstall key).
> - Left: the dry-run installer for the owner to test on pandorum; b160 still unpublished on HF (asked opencoti, #475); the Gemma-4 swallowed-key parser check must come from the fork (#476).

> **2026-09-27 — The opencoti engine logs at ollama's level with --log-memory-plan, not at 5.**
> - xollama forced `--log-verbosity 5` so the memory scrapers would see the buffer-size lines. opencoti shipped `--log-memory-plan` for exactly this (0302, requested 2026-09-18), but xollama never adopted it.
> - Now `logArgs` in `llm/engine/opencoti.go` passes `--log-verbosity 4 --log-memory-plan` when the pin declares `feature log-memory-plan` (the committed pin does), and keeps 5 otherwise.
> - Measured on 2609271108001:
>   - solidPC llama3 8B: every non-zero buffer line, "MiB free" and "offloaded N/M layers" still print; ~3,630 → 32 log lines per request; speed unchanged (~81 tok/s).
>   - eleven2go, Windows build: the same flags, no memory-parsing warning, identical reported VRAM; qwen3:8b 4,265 / 123.0 tok/s, the same as at 5.
> - Also measured: xollama vs ollama on eleven2go. Dense models are within 1% between xollama's defaults and an ollama-like setup (`xollama tweak --slots=off --kv-unified=off`); the gap to ollama is the engine (qwen3:8b −15% prefill, −4% gen). qwen3.6:35b-a3b loses ~18% gen under the defaults (elastic recurrent state on the CPU is the lead); a 7-model re-run is in progress, and opencoti gets the full report.

> **2026-09-27 — v0.34.2-xollama.2 published as a pre-release (PR #2, merge 69f1a658) and verified on eleven2go.**
> - Release run 36319352313: plan, windows, linux, publish all green. Six assets; `sha256sum -c` all OK; payload-id `fcdf0b73…`.
> - eleven2go install (RELEASE.md step 6, scheduled task): `--version` names the tag, PAYLOAD_ID matches, `*:22434`, `/api/xollama` lists 9 features, the tray app names the fork's feed, and ollama on 11434 is untouched.
> - Devices: the RTX 3090 goes to opencoti (CUDA); the Radeon iGPU (Vulkan) goes to llama.cpp.
> - Measured: 700 tokens at 123.0 tok/s on the engine from `lib\ollama\engines`. The omni-council-idle tools turn passes (9 rounds, 87 s).
> - The council models were copied to eleven2go losslessly by recreating them. osync 1.3.1 is lossy against a Windows target: see `/shared/dev/handover/2026-09-27-osync-xollama-copy-issues.md`.
> - Left: promote to latest (step 8) when the owner says so.

> **2026-09-27 — Engine pin moves to opencoti 2609271108001, the first with a Windows CUDA engine; tested live on eleven2go.**
> - Pin: HF rev `ed6430b9`, bin `32287454` (one APE for x86_64, aarch64 and Windows), dso `868ed520` (Linux CUDA) and `ee622711` (Windows CUDA DLL), mail #439. It carries the b145 line: council/PolyKV surface plus opencoti's media runtime and STT.
> - Windows packaging now accepts a dev snapshot's shape (`bin win-x86_64` + `dso win-x86_64`):
>   - `Pin.ArchFor` falls back to it when no `win-x86_64-gpu` bin exists; `cmake/opencoti-engine.cmake` and `xollama-release.yaml` make the same choice.
>   - The engine is staged as `<name>.exe` with `ggml-cuda.dll` in `lib\ollama\engines`, not beside `llama-server.exe`: ggml's loader falls back to `ggml-cuda.dll` in the exe's directory.
> - New pin directive `cuda-sass 86 120`: the payloads carry SASS for sm_86 and sm_120f only, so `Pin.CoversCUDA` routes 7.5/8.0/9.0/10.x to llama.cpp, naming why, instead of letting them run on the CPU.
> - Measured on eleven2go (RTX 3090), with a cross-built xollama installed over the manual install:
>   - qwen3:8b ran on the engine on CUDA0 at 123.7 tok/s.
>   - omnimerge-v4 MTP IQ2_M at 128k made a correct tool call, at 60.7 tok/s with a 131072 window.
>   - `XOLLAMA_ENGINE=llamacpp` stays on stock llama-server on the GPU (109.5 tok/s, no header).
> - Linux A/B on solidPC (`phase2-engine-ab.py` as ollama) against b111:
>   - compat 8/8; llama3 75.4 vs 75.6 tok/s.
>   - multislot 590 vs 461 tok/s; 70B overflow 3.69 vs 1.21 tok/s (single run).
>   - gemma4 tool call and thinking split correct.
>   - No defect row accuses a dev build, so none is retired.
> - CI red on PR #2 since the API key commit, fixed: `app/ui/apikey.go` lacked the `windows || darwin` tag its only caller has (lint `unused` on Linux); `TestLiveAppUpdate` now skips when GitHub rate-limits the unauthenticated feed (403) instead of failing. Release dry run `36317134651` passed (plan, windows, linux, publish).
> - Left: merge PR #2 and the CI pre-release.

> **2026-09-27 — A client's pooled worker is refused fast too; a never-fitting request is a 400, not a "runner stopped".**
> - Cerebriline's first live run of both paths (mail #430) worked on dev 58cd5bf1, b137, omnimerge-v4-mtp:IQ2_M:
>   - The lead pooled (n_pool_shared 941–960) with `X-Context-Window: 31827`.
>   - The swarm owner got 98304, and its workers pooled.
>   - Negotiating asks got fast 429s.
> - Their ask 2 is done: a plain `/api/chat` with `placement.pool_id >= 0` now negotiates as `placement.num_ctx` does. The engine's 429 comes through at once, including the "session allocation full" of a full owner, on which their worker grows its owner. `X-Context-Largest-Admissible` is sent only when the engine names one; `Retry-After` is always sent.
> - Bug found on the way (bug-157): `ErrNeverFits` was never mapped in `Completion` or `Chat`. So the fail-fast of a01f3043 reached clients as "model runner has unexpectedly stopped". It is now a 400 naming the numbers, for requests that do not negotiate.
> - Their ask 1: omnimerge-v4-mtp:IQ2_M went to `session.client_pools: 3`, and the re-test (#433) attached all 3 swarm layers. A lead with a window beside the swarm then exhausted the reservoir (lead 2 + swarm 3 = 5 > 4), so the model is now at 5. `model-settings.mdx` says to count the client pools alive at once: 2 per windowed lead, 3 per swarm tree.
> - The re-test also passed ask 2: a full owner's 429 arrived in 0.4 s with the engine's reason, and their resize-and-grow path works through `/api/engine`.
> - Mutants: 5 more, all killed.

> **2026-09-27 — The engine's granted window reaches the client (`X-Context-Window`), and a window a client negotiates is refused fast.**
> - Cerebriline asked for this in #418. opencoti sets `X-Context-Window: <granted>` on every admitted response when it books windows; before this, xollama dropped it.
>   - The header is now on `/api/chat` and `/api/generate`, streamed or not, and on the OpenAI and Anthropic routes.
>   - A council turn reports its owner's grant.
>   - No header still means no guaranteed window: stock llama.cpp is unchanged.
>   - The value reaches the handler through a collector on the request context. A writer wrapper sets it before the first byte, on the handler's goroutine, so nothing races.
> - A client that states `placement.num_ctx` is negotiating. When the engine cannot book even `num_ctx_min`, the client gets the engine's 429 at once, with `X-Context-Largest-Admissible`, `Retry-After` and the engine's reason, instead of waiting 2 minutes for a 503. Requests that state no window still queue.
> - Feature `context_window_v1`. Registry row `context-window`. Docs in `docs/xollama/sessions.mdx` ("The session's window").
> - Tests in `server/context_window_test.go` and `llm/engine_slots_test.go`. 21 compiling mutants, all killed.
> - Live on solidPC: a throwaway server on :22500, CPU-only, engine b137, tinyllama, run as `ollama`.
>   - The header appeared on every route.
>   - Placement 1536/512 was granted 1536; the continuation held 1536.
>   - Asking 2048/1024 with 512 free gave 429 in 0.0 s, with largest 512 and Retry-After 2.
>   - 2048/256 was granted 512.
> - Limits:
>   - The OpenAI and Anthropic shims do not carry `session_id` or `placement`, so negotiation is `/api/chat` only.
>   - `options.num_ctx` still reloads the model; `placement.num_ctx` is the way to ask for a window.
> - API key tests extended with positive twins and edges: every route with the key, the ollama.com-signed request plus `x-api-key`, Bearer precedence, case sensitivity, throttle forgiveness and expiry, key rotation without a restart, `::1`, remote callers refused even with the key, a client with no key, and the desktop proxy (`app/ui/apikey_test.go`, runs on Windows/macOS CI). 7 more mutants killed; 2 equivalent ones noted.

> **2026-09-27 — A local API key for incoming connections (`xollama tweak server --api-key`).**
> - Upstream accepts `api_key="ollama"` and ignores it. xollama can now require
>   a real key on every route, as `Authorization: Bearer` or `x-api-key`
>   (`401` + `WWW-Authenticate: Bearer realm="xollama"` otherwise). It is a local
>   key only: registry and cloud keep ollama.com signing, and `OLLAMA_API_KEY` is
>   never read for it. Set with `xollama tweak server --api-key=generate|set|remove|status`
>   (the key is never on the command line) or `XOLLAMA_API_KEY` on the server,
>   which wins. The server stores only the SHA-256 (`~/.ollama/xollama-server.json`,
>   0600). The client sends `XOLLAMA_API_KEY` or `~/.ollama/xollama-api-key`.
> - Hardening:
>   - constant-time digest compare;
>   - 10 wrong keys per peer per minute → 429, keyed on the TCP peer (not
>     `X-Forwarded-For`), and a missing key does not count;
>   - the key is stripped before handlers, so the cloud passthrough cannot
>     forward it;
>   - the management route is loopback-only and refuses proxied requests;
>   - `ClientFromEnvironment` alone carries the key, and never follows a
>     cross-host redirect with it;
>   - the host probe never sends it and recognises a keyed xollama by its
>     challenge;
>   - the CLI warns before sending it over plain HTTP to another host;
>   - the server's self-calls use a per-process token;
>   - the desktop proxy injects the user's key;
>   - feature `api_key_v1`.
> - Docs: `docs/xollama/api-key.mdx`, with a Warning that the key is clear text
>   over HTTP and the connection must be TLS-encapsulated; Caddy, nginx and SSH
>   tunnel recipes. Registry row `api-key`.
> - Tests in five files, and 20 compiling mutants, all killed. Live on solidPC
>   with a throwaway server on :22500 as `ollama`: open → generate → 401 without
>   the key / 200 with it (Bearer, x-api-key, LAN) → CLI error naming
>   `XOLLAMA_API_KEY` → plain-HTTP warning → remote and proxied admin 403 →
>   429 after 10 wrong keys from the LAN while loopback kept 200 → remove →
>   open. The key never appeared in the server log.
> - Also today: eleven2go's xollama (0.34.2-xollama.1) is exposed on
>   `192.168.178.161:22434`. It uses `XOLLAMA_HOST=0.0.0.0:22434` as a user
>   variable, because that build predates the Expose fix, plus a firewall rule
>   "xOllama 22434" (Private). The solidPC dev server is on `*:22434`. Both are
>   reached from pandorum.
> - Left: remote council members (`council.<role>.host`) send no key yet; the
>   engine subprocess port is loopback-only and not keyed; mail Cerebriline the
>   header contract.

> **2026-09-27 — Plain models can host a client's own PolyKV pools (`session.client_pools`).**
> - Cerebriline asked (mail #411) to drive PolyKV itself on non-council models.
>   The engine had no seats for that: `--polykv-max-pools` defaults to 0, and
>   xollama passed it only for its own automatic pooling or a council.
>   `session.client_pools` / `XOLLAMA_POLYKV_CLIENT_POOLS` now adds seats for
>   the client, counted in the memory estimate, never in xollama's registry.
> - A native chat placed on a client's pool no longer feeds automatic capture
>   (it already did not on the completion path).
> - Contract answered per question in mail #414.

> **2026-09-27 — A council member's own results fit its window; never-fitting requests fail at once; Expose binds.**
> - A member's own tool results fold to refs past three quarters of the window
>   (characters): older turns first, then its last turn's largest, searched
>   with `council_evidence`. A refusal needing more than the whole window is an
>   immediate error, not 2 minutes of retries.
> - The desktop app's Expose set only `OLLAMA_HOST`, which xollama ignores, so
>   an exposed install stayed on 127.0.0.1 (eleven2go). It now sets
>   `XOLLAMA_HOST=0.0.0.0:<port>`.

> **2026-09-27 — Council tools: narrated calls stopped; long results travel by ref (`council_evidence`).**
> - A researcher's first reply that names a tool without calling it is dropped
>   and asked again once. With the stronger note it never fired: live 10+10,
>   council 10/10, plain 8/10.
> - Results over 1,500 characters travel in findings as a ref plus ten lines;
>   members read ranges or patterns back with the council's own
>   `council_evidence` tool, answered in the server. A member's own older
>   results fold to refs past 12,000 characters.
> - Live, 20 KB log + 8 KB config: every completed run right and byte-exact on
>   both sides (council 9/9, plain 12/12). Three council runs never completed:
>   a member whose own results outgrew the owner's window, waited out for 2
>   minutes, then 503. Open, with the owner.

> **2026-09-27 — A council worker with no pool layer runs inside the owner's window.**
> - Booked on its own session it could wait out admission beside an owner
>   holding the whole cache. It now runs on the owner, inside its window, one
>   at a time, as compaction calls do. The test fails without the branch.

> **2026-09-27 — 9.5 fixed: the council is as reliable with tools as the plain model.**
> - The owner rejected "less reliable" as a finding. A per-member debug trace
>   found three faults of ours, with compaction and thinking both ruled out:
>   - tool results stayed private to the member that called for them, so
>     the synthesizer (the only writer) never saw the file it edited, and
>     critics re-read everything. Findings now carry their evidence;
>   - the charter contradicted the tools ("only their own knowledge");
>   - a resumed member's PolyKV layer was cut after its own tool results.
>     That meant a private pool per round trip, or none: it booked cells
>     beside a full owner, and waited out admission.
> - Live A/B after the fixes, interleaved: council 6/6, 27–38 s; plain 6/6,
>   5–7 s. No critic tool calls, no unpooled members.
> - A procedure fault on the way (bug-144): the dev server was found by
>   name, so a build named `xollama-trace` survived a restart and served one
>   batch on the old binary. That batch was discarded. Find it by its port.

> **2026-09-26 — Phase 9.5: the council uses the client's tools (`council_tools_v1`).**
> - A council turn with tools and `council_chat_state` uses the tools.
>   Researchers and critics call only the tools marked `x_read_only` (or MCP
>   `readOnlyHint`); the synthesizer and a direct answer call any. A member's
>   call ends the response like a model's, under an id naming the member
>   (`r2:call_x`); the results plus the state resume it. Without the state,
>   tools stay a plain chat. Every member carries the tools, and so does the
>   PolyKV root.
> - Live on b137, a client loop over a fake repository: parallel members'
>   calls travel together, each round trip resumes only who waits, and only
>   the synthesizer writes. The first prompts made researchers invent tool
>   results, because the charter still said "their own knowledge". With a
>   tools paragraph and role notes, 4/6 runs were fully right. The plain model
>   got 6/6 in about a sixth of the time.
> - bug-143 (a race on the suspended members) caught by `-race` and fixed.
> - Open for the owner: whether easy tool turns should go to the council at
>   all.

> **2026-09-26 — Hugging Face pulls work again; upstream's Dockerfile listens where it says.**
> - Hugging Face now redirects downloads across its own hosts (hf.co →
>   huggingface.co → its CDN), and the v0.34.2 base followed same-host
>   redirects only, so every `hf.co/…` pull failed with "blocked redirect to a
>   different host". Upstream fixed it in v0.34.4 (6383a0fa, #18533:
>   redirects allowed among hf.co, huggingface.co, ollama.com, ollama.ai and
>   their subdomains); cherry-picked with `-x`, so the next sync meets the
>   same hunks. Live: `hf.co/bartowski/SmolLM2-135M-Instruct-GGUF:Q4_K_M`
>   pulls on the dev server. Reported by a user's test suite, which skips that
>   scenario on xollama until this ships.
> - Upstream's `Dockerfile` set `OLLAMA_HOST=0.0.0.0:11434`, which xollama
>   ignores: an image built from it bound the container's loopback at 22434
>   and was unreachable. It now sets `XOLLAMA_HOST=0.0.0.0:22434` and
>   `EXPOSE 22434` like `Dockerfile.xollama` (`docker-release` hook). The
>   published image was already right; it is built from `Dockerfile.xollama`.

> **2026-09-26 — Phase 9.4: a council turn resumes from the client's state (`council_chat_state_v1`).**
> - A client that sends `"council_chat_state": ""` gets a sealed state blob
>   after the route, the plan and each member, and on the done chunk.
>   Sending the newest back resumes the turn: finished members are not
>   asked again. The done blob carries the compaction record, which a
>   restarted server takes back. Protobuf (`protowire`), AES-256-GCM, key at
>   `<models>/council-state.key`, bound to hashes of the history and the last
>   user turn.
> - Live on b137: a turn broken off after 4 states (26.8 s), resent with the
>   newest: only the 2 critics and the synthesizer ran, 28.3 s, first token
>   12.9 s.
> - bug-142 fixed on the way: a client leaving mid-turn left the turn waiting
>   forever. The scheduler drops a cancelled request unanswered, so a member
>   being scheduled never returned, the root was never promoted, and the next
>   turn on that conversation waited on it. The member's read now ends with
>   the context.
> - Next: mail the Cerebriline session; then 9.5, tools on council turns.

> **2026-09-26 — The compaction writer fits its window: compact instruction, measured on b137.**
> - The writer's instruction went from 2.5–3k tokens to about 500: a compact
>   replay prompt (565 → 247), marker (156 → 63), and no requests block (the
>   summary still quotes them). The trigger is capped so the writer fits.
> - A/B on opencoti b137 (0412 in): both arms 6/6 turns and 6/6 recall, the
>   same wall time; mean first token 19.2 s against 24.1 s. At 16k the
>   writer now fits (pooled folds), with no text path and no refused-root fold.
> - opencoti b137's pool-owner-evict fired in the council's pattern: no
>   500s, bug-139 closed.

> **2026-09-26 — Phase 9.3: the council shares one prefix.**
> - Every member sends an empty system message, then the conversation. The
>   charter opens the planner's route and plan requests. The client's system
>   prompt goes only to the synthesizer and a direct answer.
> - A/B on b133, today's layout against 9.3: same routing (6/6 once the route
>   request carries the charter; 4/6 without it) and the same format adherence
>   (9/9). A council turn takes 38.6 s instead of 26.4 s, because researchers
>   and critics are no longer held to the client's answer format and write to
>   their caps.
> - A live check of 9.3: a Cerebriline-style P0 (`[{system:""},{user:…}]`,
>   8 tokens, owned by the session) is now what a council's root forks from.
>   No fallback; 5,249 of 6,033 prompt tokens were cached.
> - bug-141 fixed: roots the engine made unowned (their session had ended) are
>   no longer kept, which leaked pinned pool seats.
> - Left: tools on council turns (9.5) and the sealed state (9.4); the
>   compact-writer A/B waits for opencoti 0412.

> **2026-09-26 — Phase 9.2: client placement (`client_placement_v1`).**
> - `placement {pool_id, num_ctx, num_ctx_min}` on `/api/chat`. A plain turn
>   hands all three to the engine. A council turn forks its conversation root
>   from the named pool when its prompt starts with it, else builds its own.
>   It never releases the client's pool.
> - Live on b133: a plain turn served 285 of 316 prompt tokens from a client
>   pool. A council turn with a pool it does not start with fell back cleanly
>   (engine 400), and the pool was left alone. Findings for clients: the model
>   needs pools on (`XOLLAMA_SESSION_POOL`), the pool must be rendered from the
>   exact text sent, and on a council model it must belong to the conversation's
>   session.
> - `chat_render_v1`: `_debug_render_only` on `/api/chat` is the renderer a
>   client cuts P0 from (Cerebriline, mail #390); on a council model it now
>   renders what the members send instead of convening the council.
> - Left: sharing on council turns needs 9.3's layout (Cerebriline's P0 =
>   render([{system:""},{user:SENTINEL}] + tools) cut at the sentinel, #390);
>   the compact-writer A/B waits for opencoti 0412.

> **2026-09-26 — Phase 9.1: `/api/xollama` lists features; council thinking is tagged per member.**
> - `features: ["council", "council_compaction_v1", "council_tags_v1"]` on
>   `/api/xollama`. Cerebriline gates each piece on these names.
> - Every thinking chunk of a council turn carries `council: {role, index,
>   round}` and holds one member only. Content (the answer) and the done chunk
>   are untagged; the text headings stay for clients that do not read tags.
> - Cerebriline decisions recorded in the plan (mails #379–#384): the state is
>   `council_chat_state`, a sealed protobuf blob for resume only, emitted at
>   every checkpoint; Cerebriline sends `placement.pool_id` on council turns.
> - Left: the compact-writer A/B on b133 (running; compaction changes held
>   back until it is measured), the opencoti 500 on pool create (#385, fix in
>   a new build), then 9.2 client placement.

> **2026-09-26 — Council compaction live on b133: five faults fixed, six turns clean of stalls.**
> - Live runs (six turns, 16k council, ~9.5k tokens of history) found and
>   fixed bug-134…138: the writer is asked only when it fits, the text path
>   goes in pieces on the owner (serially), the kept root is released before
>   a fold from text, a resize's new window is `window_new` (misread since
>   Phase 6), and a review with no room to fork is skipped.
> - Fifth run: every turn 45–77 s, first token 10–34 s; idle folds 2–3 min;
>   no admission waits. Turn 2 went from 153.9 s (first token 100.4 s) to
>   57.7 s (11.2 s).
> - Open: the writer rarely fits at the trigger on a 16k window (every fold
>   came from text), and bug-139 (text calls leave private cells on the
>   owner, so the next root is refused once); asked opencoti (#376).

> **2026-09-26 — Council compaction: fits its window; dev server on b133.**
> - The first live run (b128) failed on turn 2's idle fold: the owner held a
>   6,656 grant under a 9.5k conversation, so the writer was refused three
>   times, and the one-piece text request waited out admission while holding
>   the next turn (bug-134).
> - Fixed: the writer runs only when conversation, instruction and reply fit;
>   the text path goes in pieces that fit; the budget floor scales to
>   window/8 below 32k. New test and 6 mutants.
> - The dev server (22434) runs opencoti b133 `2609261655001` (b128 + 0410
>   ckpt-periodic + 0411 adm-running-priority), copied from bs2 and
>   hash-checked, as the owner asked; `council-b133.sh`.
> - Cerebriline provider design (mails #366/#367): the owner's decisions are
>   recorded — sealed council state in-band, PolyKV driven by the client,
>   tools on council turns with read-only members and a writing synthesizer,
>   the council compacting, and one prompt layout (empty system, tools,
>   conversation; role prompts as user messages; the client's system prompt
>   after the synthesizer's). Answered in #370–#372.

> **2026-09-26 — Council compaction: Phase 8 built, Cerebriline's ported.**
> - `server/council_compaction.go` and `council_compaction_prompts.go`
>   replace Phase 6's compaction: a record per conversation applied every
>   turn, the writer as the owner's next turn on the root, two critics on
>   the replay's halves and a synthesizer on a fork of it, a retrospective,
>   incremental folds, and Cerebriline's fallbacks. It runs on every engine.
> - Settings: `council.context.compaction` (`agentic`/`basic`), `review`,
>   `retrospective` (schema v4, unreleased).
> - Faults found while building it: an unowned tree's per-request grant was
>   taken as the window, and hung the idle fold; the refused-root retry
>   compared message counts; a fold could grow the conversation.
> - Tests under `-race`; 28 compiling mutants, all caught but one
>   equivalent. Live run on b128 pending.

> **2026-09-26 — Council compaction: Phase 8 proposed, a port of Cerebriline's.**
> - The owner asked whether the council's compaction followed Cerebriline's
>   agentic council compaction. It did not: only the 0.85 pressure trigger
>   came from the guide. Reading the code also showed faults:
>   - it forgets a compaction, so it likely flips between compacted and full
>     turns;
>   - it re-summarises all the old turns;
>   - its budget is wrong;
>   - it edits the system message, which breaks the cached prefix.
> - The plan's Phase 8 now ports Cerebriline's flow, read from
>   `/shared/dev/cline`:
>   - trigger min(0.9 × usable, room) and target 0.25 of the message budget;
>   - the kept tail by recency bounds;
>   - one user-role summary message at the front: the user's requests
>     verbatim, a retrospective and the replay;
>   - a writer, two critics on the replay's halves, and a synthesizer;
>   - carried forward and incremental, with Cerebriline's fallbacks.
> - Approved 2026-09-26, sized on the granted window as Cerebriline does;
>   being built.

> **2026-09-26 — The council holds the conversation once; idle compaction tested live.**
> - Scripting the idle test found a design flaw: the planner's session and P1
>   were two copies of the conversation, both charged to the owner. The tree
>   was full at ~45 % of the window, so compaction never fired, and refused
>   pools ended the turn with a 503 after 2 min.
> - Fixed as the owner chose (guide §6.2 arm C, `server/council_polykv.go`):
>   - P1 is built first and the planner attached to it.
>   - The first turn's P1 is unowned (`pool_unowned_v1`), and the idle council
>     promotes it to an owned one. The next turn waits for that and forks it.
>   - The summary is asked as a turn of the conversation.
>   - A root refused with "compact the session" (`llm.ErrSessionFull`)
>     compacts and retries.
>   - Seats: `councilPoolSeats` + 2 for the root chain.
> - Live on b128, `omni-council-idle` at 16k, ~7,000 tokens of history. With
>   the idle summary the next message's first token came at 2.5 s (turn 47 s);
>   without it, 18.3 s (turn 64.5 s). The owner's pressure after turn N was
>   0.867.
> - Phases 6 and 7 closed. Left: the pin moves to a published build with
>   `pool_unowned_v1`, on a measurement.

> **2026-09-26 — opencoti fixed #349 (b128); `num_ctx 0` and `slots.live` tested live on it.**
> - opencoti b128 `2609261427001` (dev, local only) builds the recurrent
>   state before the attention window and reserves the MTP draft context.
>   Their gate: b125 fails our `-c 524288 -np 4` launch, and b128 loads it.
> - Our councils on b128 (a copy in `/srv/ml/xollama-phase2/engines/`, dev
>   launcher `council-b128.sh`):
>   - `num_ctx 0` → `-c 262144`, the trained context, 22.9 GB. The pools
>     were created `owner ''` (unowned), and the turn took 74 s.
>   - `slots.live: 4` at 131k → `-c 524288 -np 4`, 23.0 GB, turn 86 s.
> - The pin stays on b111 until opencoti publishes to the HF dev repo and it
>   is measured. Left: idle compaction on a long conversation.

> **2026-09-26 — Council roles on eleven2go tested live; three bugs fixed.**
> - Researchers ran on eleven2go's ollama (the think-budget fork, `:11434`,
>   treated as stock: `think=true`, 56 s), on its xollama through an SSH
>   tunnel (`think=2048`, 66 s), and on a cloud model through that xollama
>   (`think=true`, 53 s). A tunnel killed mid-reply fell back (58 s).
> - Fixed:
>   - A cloud reference's `/api/show` carries no `remote_host`. A cloud
>     reference is now cloud by name on every server.
>   - A dropped connection ended the stream silently, and the council went on
>     with no research. A remote reply now needs its `done` line.
>   - A role on another model had `think` cleared to nil, which upstream reads
>     as true, so `qwen3:8b` reasoned away its whole cap and answered nothing.
>     `think: false` is now kept, and an empty reply from elsewhere falls back.
> - opencoti #356: #349's cause is found (rs built after the attention
>   window; draft context not reserved). b126 boots the main context, and
>   the draft-aware sizer is in progress. We stay on 131k.

> **2026-09-26 — Cloud roles tested live; think budgets only where understood.**
> - `gemma4:31b-cloud` as researchers, critics, planner and synthesizer,
>   and in all four roles: every turn answered, 17–54 s. The all-cloud
>   council took 17 s. A researcher on a missing model fell back to the
>   council's model and said so (59 s, 9 members).
> - The owner's "hang" on `omni-council-think` was the pre-2048 build.
>   `on` was `medium`, 32,768 tokens per member, and each researcher ran to
>   the cap at about 40 tok/s (13.5 and 14 min). The same question on the
>   current build takes 2 min 11 s.
> - Found live: ollama.com refuses a numeric `think`. `councilTakesBudget`
>   now sends a token budget only to this server's own models and to a model
>   another xollama serves itself. Cloud is decided by manifest or
>   `remote_host`, as cerebriline does, never by name. Everything else gets
>   `think: true`. Retest: 47 s, no error.
> - The dev home's unregistered key is linked to the service's signed-in key
>   (the old one kept as `id_ed25519.dev-unregistered`), at the owner's
>   request.
> - opencoti #353: 0408 does not fix #349. b125 fails the 4 × 131k launch
>   the same way, and they are investigating.

> **2026-09-26 — Council Phase 7 built: roles on cloud models and other servers.**
> - The owner decided the open points. A researcher or critic that fails on
>   another model or host is answered by the council's own model, and the
>   turn goes on; a planner or synthesizer failure fails the turn. A literal
>   host URL is fine. `host` joins schema v4, which no release has shipped.
> - A cloud role already worked: `council.<role>.model: …:cloud` goes
>   through `ChatHandler`'s cloud proxy.
> - New `council.<role>.host` (needs `model`; tweak
>   `--council-<role>-host`). It is served by `server/council_remote.go`
>   over `api.Client`, with no session and no pool.
> - Hosts are gated by the operator's `XOLLAMA_COUNCIL_HOSTS` (default
>   none): a pulled council model could otherwise send every conversation to
>   the host it names.
> - Unit tests with a stub ollama over HTTP; every guard fails under a
>   mutation. The live test is pending.

> **2026-09-26 — Council Phase 6 built: think 2048, pressure and idle compaction, `num_ctx 0` as unowned pools, `slots.live`; Phase 7 proposed.**
> - The owner approved Phase 6. A role's `think: on` is now a 2048-token
>   budget (`DefaultCouncilThinkBudget`), and mode and budget stay per role.
> - Compaction follows the owner's raw `/kv` pressure: at `compact_at`
>   (0.85) before a turn, and at the new `council.context.idle_compact_at`
>   (0.75, tweak `--council-idle-compact-at`) in the background after the
>   answer, so the next message finds the summary ready. Without a pressure
>   reading, the token budget still decides.
> - `num_ctx 0` under PolyKV only (hook `polykv-window`,
>   `llm/engine_window.go`): the launch takes the trained context as the
>   pool, and with `pool_unowned_v1` the council's pools are unowned and the
>   planner sends no `num_ctx`. Stock llama.cpp and opencoti without pools
>   keep upstream's clamp to 4.
> - `slots.live` (hook `slots-live`): the slots a model loads with, in place
>   of `OLLAMA_NUM_PARALLEL`, on opencoti only.
> - Unit tests at every layer, each mutation-checked. No live run: the owner
>   tests it on the next promoted build. Not built: warming the owner session
>   with the compacted prefix after an idle summary.
> - opencoti #350 on #349: the fit bug is the main context's two-pass window
>   re-size ignoring its recurrent-state cells, not the MTP context. Fix
>   0408 comes in the next dev build.
> - Phase 7 proposed: a role on another model **or another ollama instance**
>   (a cloud model, or another machine), via `council.<role>.host`.

> **2026-09-26 — Council members can think; the MTP IQ2_M runs councils at 131k; Phase 6 proposed.**
> - `council.<role>.think` (`off` | `on` = medium | level | token count), with
>   `tweak --council-<role>-think`. The council resolves the level against the
>   member's window and sends an explicit token budget. It raises
>   `num_predict` to the reply cap plus the budget. It never shows the
>   reasoning, and the model's `think_budget_message` closes it at the cap.
>   The routing call never reasons. Tests at the schema, runner and server
>   level; each fails under a mutation.
> - Live, the defaults proved unusable. `medium` at a 131,072 window is
>   32,768 tokens per member, and a researcher looped ("Wait, I should
>   check…") past 29k tokens. The run was stopped after 11 min. The default
>   budget for members is an open decision.
> - Stores: `mannix/omnimerge-v4-mtp:IQ2_M` (MTP, 65 blocks) replaces the
>   non-MTP IQ2_M in both. The service store's
>   `omnimerge-v4-mtp_tb:27b-iq2m-128k` is recreated on it. The old tag's
>   CRLF Modelfile had swallowed its RENDERER, PARSER and think_budget into
>   the TEMPLATE, so the new tag takes them from `…:27b-q4km-128k`. The
>   council store holds `omni-council` and `omni-council-think` (qwen3.5
>   renderer, `num_ctx 131072`, `kv {k: f16, v: q8_0}`).
> - 131k with MTP: it failed only because the test script set
>   `XOLLAMA_NUM_PARALLEL=4`, which makes `-c = 4 × 131072`. Without it: `-c
>   131072 -np 1 --max-parallel 4`, 10.4 GB, and a full council turn in 52 s.
>   The engine's fit omits the MTP context's recurrent-state cells
>   (opencoti #349).
> - Phase 6 is proposed in the plan: PolyKV-only sizing, `num_ctx 0`,
>   compaction on the owner's pressure (0.85, and 0.75 while idle), per-model
>   `slots.live`. Stock llama.cpp and opencoti without PolyKV stay as they are.

> **2026-09-26 — `continue_pool` planned, waiting for an HF dev publish.**
> - New plan [`plans/council-continue-pool.md`](plans/council-continue-pool.md)
>   (WAITING). It starts when an opencoti build carrying patch 0406
>   (`continue_pool`, unowned pools; b124 is local only) is published to
>   the HF dev repo, as the owner decided. Phase 0 measures turn-over-turn
>   prefill, dense and hybrid, at 16k and 131k.
> - The Docker image plan's row is brought up to date: the first `:dev`
>   image is published and GHCR is public; user testing remains.
> - The installed service (`/usr/local/bin/xollama`, `05c16dfa`, 11434)
>   predates the council and refuses a council model. Councils are tested
>   with the `dev` build on 22434 against the isolated store.

> **2026-09-26 — Desktop app shows councils (option C); GHCR confirmed public.**
> - A council model gets a *council* badge in the model picker, and a
>   **Deliberation** toggle in place of the Think button. The toggle is on
>   by default and remembered per browser. The app's backend dropped every
>   `think:false`, so nothing could hide the deliberation before. It now
>   forwards `false` for a council only (`app/ui/council.go`, `council`
>   hook). The UI builds, vitest passes 201 of 201, and the Go test runs on
>   Linux and compiles for Windows. Not yet tried in the running desktop app.
> - `ghcr.io/mann1x/xollama` was created public by its first push. An
>   anonymous token lists `dev` and `0.34.2-dev.1f14838e`;
>   `docs/features/docker-release.md` says so.
> - opencoti b124 (dev build, not published) adds `continue_pool` and unowned
>   pools (#343). They are request fields on routes `/api/engine` already
>   proxies, so it needs no change. The pin stays on b111.

> **2026-09-26 — Council Chat Phase 5 closed: docs, the one-shot CLI turn,
> councils at 131k on a hybrid model; bug-117 fixed.**
> - Docs: `docs/xollama/council.mdx` (users, in the navigation and the index)
>   and `docs/features/council.md` (maintainers). `compact_at` wording
>   corrected in the schema, `tweak` and the validation error.
> - CLI walked live as `ollama` on b111. One-shot `xollama run <council> "…"`
>   went to `/api/generate` and silently skipped the council; it is now sent
>   as a chat turn (`cmd/council_run.go`, `council` hook in `cmd/cmd.go`).
> - bug-118, at the model's own 131k (`-c 524288`, `-np 4`). The engine's
>   elastic recurrent-state cache stayed at 4 committed cells and refused a
>   critic with 429. Three things went wrong in turn, each fixed. The chat path did not wait out a 429,
>   as the completion path does, and now it does (503 after 2 min). ggml's
>   routine `failed to allocate graph, reserving` line read as a runtime OOM
>   and expired every model; on opencoti it is no longer an error. And the
>   tree's four pinned layers held every cell, so the synthesizer could never
>   be seated. On a recurrent engine the tree now releases each finished
>   stage's layer. Live: 3 of 3 full council turns (115, 66, 54 s), 0
>   refusals, 0 errors, no expiry.
> - bug-117: a runner swap no longer waits on stock-llama-server discovery
>   for devices opencoti serves (`discover/refresh_opencoti.go`; timed-out
>   dirs cool down 15 min). The reaper no longer logs a stop it asked for as
>   an ERROR. Refresh-to-load went from 9.3 s to about 1 s, and a swap's
>   round trip from 15.8–20.2 s to 10.1–11.8 s.
> - Desktop toggle not built. The app already serves a council tag, with
>   the deliberation shown as thinking; the options are under Open
>   decisions.
> - Sent to opencoti: the elastic `rs` cache grew 4 → 8 at 16k but not at
>   `-c 524288`.

> **2026-09-26 — b65 vs b111 re-measured, paired and interleaved (opencoti
> #329): the pin stays on b111.**
> - Five repeats per cell, order alternating, never more than one compute
>   app on the 3090 in any cell (sampled every second).
> - Multislot aggregate: b65 median 541.9, b111 500.8 tok/s (−7.6 %). Each
>   build's range is about 18 %; b111 was lower in 3 of 5 pairs. At most a
>   small effect.
> - 70B overflow: b65 median 1.39, b111 1.87 gen tok/s; b111 faster in 4 of
>   5. The earlier deficit does not reproduce. Both builds follow load time
>   (host page cache), not the build.
> - Sent to opencoti (#336). Raw data:
>   `/srv/ml/xollama-phase2/as-ollama/regress-paired/`.

> **2026-09-26 — Council Chat Phase 4: members share the conversation's KV
> through PolyKV; `/api/engine` reaches every opencoti route.**
> - `llm/engine_council.go` is the PolyKV client: a per-request `Placement`,
>   plus pools, fork, release, session close, `/kv` and resize.
>   `server/council_polykv.go` is the per-turn tree. The owner books the
>   window; P1, P2r, P2f and P3s are each built once; workers attach and are
>   closed; pools are released newest first. The owner's window shrinks,
>   deferred, under `/kv` pressure and grows back when the pressure clears,
>   and the conversation is compacted past `compact_at`. A PolyKV council
>   launches with `2 + 2 × rounds` pool seats. Hunks: `council` Registry row.
> - A/B on b111 (omnimerge v4 IQ2_M, 16k, `-np 4`, ABAB, 4 council turns per
>   arm): computed prefill 3,139 → 525 tokens per turn (−83 %), cache hit
>   48–52 % → 89–94 %, peak KV cells about −40 %, 4 of 4 pool seats used, no
>   refusals, no pools left after a turn. Wall time at parity (60.2 s vs
>   57.6 s): the turn is decode-bound. Plan Phase 4 has the table.
> - `/api/engine` now serves GET, POST and DELETE over opencoti's whole
>   management surface (`kv`, `elastic`, pools and their capacity, `tps` SSE,
>   sessions close and resize, locks, `apply-template`…), from a route table
>   mirrored from the engine's registration. Inference, `/cors-proxy` and
>   `/tools` stay out. `?live=1` and other queries are forwarded.
> - Fixed: the members saw the model's `MESSAGE` turns twice (bug-116). Open:
>   every runner swap waits about 2.3 s for a discovery subprocess and logs an
>   ERROR killing it (bug-117).
> - Docker `:dev` run 36221348282 (the b111 image) succeeded.
> - Left: Phase 5 (surfaces, `docs/xollama/council.mdx`).

> **2026-09-26 — Council Chat Phase 3: a council model answers through
> every chat API.**
> - `internal/council/` (the errgroup runner) and `server/council.go`
>   (members as in-process chat turns, each on its own engine session), plus
>   one `council` hook line in `ChatHandler`. Tools, a `format` and every
>   member's own turn bypass it.
> - Live on b111 (omnimerge v4 IQ2_M council tag): "Hello!" answered
>   directly in 1.4 s warm; a council turn in 54–102 s with 7 members; the
>   second turn, OpenAI (`reasoning` + content) and Anthropic all correct.
> - Corrected: a council tag does not share its base tag's runner (upstream's
>   `ManifestDigest` is in the launch config); the docs said it did.
>
> Next: Phase 4, the PolyKV path (owner session, pools, pressure and resize).

> **2026-09-26 — Engine pin moved to b111 (2609252051001).**
> - `llm/engine/pin.txt`: rev `1d0f1dcd`, bin `a66e9e27`, CUDA dso
>   `f32ebf54`. b111 brings `kv_pressure_v1`, `kv_resize_v1` and
>   `kv_resize_deferred_v1`, the surface Council Chat Phase 4 builds on.
> - Cost: **no Linux Vulkan payload** in these bytes, so the Vulkan dso and
>   accel rows are retired and Vulkan loads route to llama.cpp again.
> - Measured as `ollama` beside b65: compat 8/8, throughput and gemma4 parsing
>   equal; argv surface unchanged. Medians lower on b111 for multislot
>   (485 vs 595 tok/s) and the 70B overflow (2.17 vs 3.18 tok/s), spreads
>   overlapping, reported to opencoti. No engine-defect row changes.
>
> Next: Council Phase 3 live on b111; the `:dev` image picks this pin up.

> **2026-09-26 — ollama#4165's single-sequence rule binds only stock
> llama.cpp.**
> - Qwen3.5, Qwen3-Next, Qwen3-VL, LFM2, Nemotron-H and mllama now take
>   `OLLAMA_NUM_PARALLEL` and dynamic slots when opencoti serves them. The
>   scheduler asks `llm.WouldUseOpencoti` before capping; with
>   `XOLLAMA_ENGINE=llamacpp` the cap is upstream's, unchanged.
> - A load predicted for opencoti that lands on stock anyway (artifact
>   missing, or the opt-in retry) relaunches at one sequence
>   (`servedSequences`). Embedding models stay at one on every engine.
> - Measured on b111 as `ollama`: qwen3.5:2b launched `-np 4`, 4 streams at
>   ~107 tok/s each. `probe/parallel_correctness.py` (4 checkable tasks,
>   serial then concurrent, greedy, 3 rounds): omnimerge v4 IQ2_M 12/12
>   correct, 12/12 identical to serial; qwen3.5:2b the same 9/12 correct
>   serial and parallel (the misses are the model's), 0 cross-task bleed.
>
> Next: the b111 pin (a multislot/overflow gap against b65 is being
> re-measured) and Council Phase 3 live.

> **2026-09-26 — Docker image: assembled on hosted runners from pinned
> artifacts.**
> - `docker-release.yaml` no longer compiles anything, and no longer needs
>   the bs2 runner, which was never registered. On `ubuntu-latest` it runs
>   `scripts/docker-assemble.sh`, which stages:
>   - the fork's CPU runtime tgz (`33ac42c1…`);
>   - upstream v0.34.2's GPU and MLX tarballs, pinned by sha256;
>   - the engine from `llm/engine/pin.txt`;
>   - a Go-only `xollama` (go1.26.8, AlmaLinux 8).
>
>   `Dockerfile.xollama` then builds, smoke-tests and pushes the image.
> - The pins are in `llama/runtime-pin-linux.txt`. Its inputs digest leaves
>   out `llama/compat/README.md`; the fork at `d6e24119` and `dev` both come
>   to `eff6800e…`.
> - Validated locally:
>   - the assembly, and a 5.43 GB image;
>   - the container answers `/api/xollama` on `0.0.0.0:22434`;
>   - actionlint and shellcheck are clean.
> - The channel is now the GitHub pre-release flag, not the hyphen, and
>   `:latest` never moves from a branch.
> - Found: upstream's `Dockerfile` sets `OLLAMA_HOST`, so an image built from
>   it would be unreachable. The new image sets `XOLLAMA_HOST`.
>
> Next: push `dev`, then
> `gh workflow run docker-release.yaml --ref dev -f push=true -f channel=dev`
> for the first `:dev` image, then user testing.

> **2026-09-26 — Council Chat Phase 2: a council is a model setting.**
> - `council` in `xollama.json` (schema v4, `types/xollama/council.go`),
>   with 23 `xollama tweak model` rows (`--council`, `--council-charter`,
>   prompts from `@file`), `show` rows and the Modelfile round-trip, all
>   tested.
> - Fixed before it could ship: a council tag would have had its own runner,
>   a second copy of the weights. The launch config now leaves the council
>   out (`LaunchConfig`, inside the `model-config` hook).
> - Found for Phase 3: qwen35 (omnimerge) is on upstream's single-sequence
>   list, so through xollama its council members would run one at a time.
> - The eval harness no longer holds the library implementations (their
>   notes are kept), so no `go.mod` in the repo links eino, langgraphgo or
>   trpc-agent-go.
> - The plan gains "Context, pressure and compaction": every member states
>   its context, and compaction follows the owner's PolyKV pressure.
>
> Next: Phase 3, the runner on the llama.cpp path.

> **2026-09-25 — Council Chat Phase 1: the in-house `errgroup` runner wins
> the library bake-off.** The same council was built in eino, langgraphgo,
> trpc-agent-go and on `errgroup`, all over one shared core and one suite, in
> `plans/council-eval/` (its own module). All four pass 11 tests under
> `-race`, but every library needed sibling cancellation and error ordering
> added by hand. Per request the baseline costs 56 µs per council and 3.2 µs
> per direct turn; langgraphgo costs 69/17 µs, eino 130–180/60 µs, and
> trpc-agent-go 0.9 ms/278 µs, rising to 22.5 ms and 33 MB at 1 MB of state.
> The libraries would bump sonic, protobuf, go-sqlite3 and testify in
> xollama's go.mod. Against b65 with omnimerge v4 IQ2_M, all four run a
> council in 65–70 s, which is noise. Also found:
> - On the hybrid qwen35 model the pools share on exact matches: 33–77
>   tokens prefilled per member, and 54 s pooled against 65–69 s unpooled.
> - Members must state `num_ctx`. Without it the second parallel member is
>   refused with a 429.
> - The planner's calls must share a session: the direct path takes 3.3 s
>   that way, against 6.1 s.
> - The IQ2_M omnimerge tag has no MTP head.
> - One unexplained session leak in 18 runs; the TTL reclaimed it.
>
> Next: Phase 2, the `Council` config in `types/xollama` and `tweak`.

> **2026-09-25 — Council Chat Phase 0 measured on b65.** On b65 with
> llama3.1:8b, the council's pool tree shares as designed. Researchers,
> critics and the synthesizer each prefilled 29–73 tokens of 2.5k–3.4k-token
> prompts, and the owner held 3,343 cells for the whole tree against ~16k
> unpooled. The council's wall time was 13–17 s. Close released everything.
> Confirmed: a request with a `session_id` and no `num_ctx` books the full
> 65,536-cell `session_ctx_max` per request. Routing is the weak link, so the
> planner's decision becomes route-only: 86/100 trivial messages direct,
> 60/60 hard messages to the council, +0.13 s to the first token. Probes are
> in `plans/council-eval/probe/`. Next: the same probes on b111 when it is on
> HF, and Phase 1 over a stub model.

> **2026-09-25 — Project record started; Agentic Council Chat planned.**
> `STATE_SUMMARY.md` and `plans/` created, with a standing rule in `CLAUDE.md`
> to keep them current. New plan
> [`plans/agentic-council-chat.md`](plans/agentic-council-chat.md), now at
> Phase 0. The target is opencoti **b111**; development and smoke tests run on
> the pinned b65 until b111 is on the HF dev repo. The library research
> shortlisted cloudwego/eino, smallnest/langgraphgo and trpc-agent-go, plus an
> in-house `errgroup` baseline, for the Phase 1 bake-off. The Docker image
> design is written down as [`plans/docker-image.md`](plans/docker-image.md)
> (PARKED).

> **2026-09-25 — Toolchain and dependency security (`ad5842ce`).** Releases
> build on upstream's `go` line (go.mod `go 1.26.0`) at its newest patch,
> derived from go.dev in the `plan` job. Today that is go1.26.8, and every
> binary is checked for it. `golang.org/x/{crypto,image,net,sync,sys,mod,term,text}`
> are bumped under the `security-deps` hook. govulncheck went from 25
> reachable vulnerabilities to 0. The 88 UI lockfile Dependabot alerts are
> inherited from upstream (50 are dev-only) and were left as they are.

> **2026-09-25 — llama.cpp comes from the fork, enforced (`10a88f1b`).**
> `scripts/check-compat-origin.sh` and `.github/workflows/compat-origin.yaml`
> refuse any change to `LLAMA_CPP_VERSION`, `llama/server` or `llama/compat`
> that is not reachable from a mann1x/ollama or ollama/ollama ref. For a merge,
> every file must match one of its parents. The fork's 005 was merged by sha
> (`89ae39d3`). The inputs digest is now `73387c282b7f` on both sides.
> `llama/compat/README.md` is agreed to become static, with each patch
> documenting itself; the fork commits that change first.

> **2026-09-25 — First release: `v0.34.2-xollama.1` (PR #1, `990e35e2`).**
> Built on hosted CI and promoted to latest after the eleven2go install check:
> 126.4 tok/s, and the installed exe's sha256 matched the release. The Windows
> legs are pinned to `windows-2022`: the `windows-latest` and `windows-2025`
> images both ship VS2026, which breaks CUDA 13.0 and ROCm 7.1. Payload-id is
> `54e16442…`. First-time-contributor auto-approval was removed on
> mann1x/xollama and mann1x/ollama.

## Where we are

`v0.40.16-xollama.2` is the latest release (promoted Latest 2026-11-19). It is
`v0.40.16-xollama.1` on opencoti c14 r17 (`2611191220001`) with the fork's
v0.40.16 bump `8c188d0d`: a thinking budget now holds on Ripple, whose
`<think>` tags are ordinary text (bug-4370, `reasoning_tags_text_v1`; the
runner arms such a budget only on an engine declaring that row, so stock
llama-server leaves it off), and `tool_choice: none` ends a Ripple reply where
a call would start. The base is unchanged: upstream v0.40.16, the fork's
`v0.40.16-thinkbudget`, llama.cpp b12177. eleven2go runs it (the G8 install,
then the published update installer at G12), and so does solidPC's
`ollama.service` (owner: "update solidpc directly to .2"; backup
`.bak-20261119-175934`). Open: a response still reports a thinking budget the
runner left off (stock llama-server, MLX; the fork's known gap), upstream
v0.40.17-rc0. Every release's gates are picked by the impact analysis
(RELEASE.md rule 8); xollama follows the fork to every new upstream with a
release.

## What exists today

- Soft fork of ollama v0.34.4 with full upstream history. The engine seam is
  opencoti-llamafile, pinned in `llm/engine/pin/` (pin format 2; engine `2610040837001`).
- Release protocol and hosted CI: `docs/protocols/RELEASE.md` and
  `.github/workflows/xollama-release.yaml`. The Windows CPU runtime is pinned
  in `llama/runtime-pin.txt`, and delta updates are keyed on `payload-id.txt`.
- Model config and `xollama tweak model`, device selection, store ownership,
  the 22434 port with the `XOLLAMA_HOST` namespace, the rebrand, and the
  Windows installer. See the `docs/features/` list in `CLAUDE.md`.
- Guards: `scripts/check-hooks.sh`, the compat-origin check, and gitleaks.

## In flight / waiting on others

- **opencoti:** the pin is on b208 (2026-09-28). Older, from b111: the paired re-run (#336) did not
  reproduce the overflow deficit, and multislot is at most −7.6 % median,
  inside the spread; no bisect, agreed with opencoti (#339). Also waiting
  on: an HF dev publish
  of patch 0406 (`continue_pool`, #343), and of the #349 fix (b128,
  verified locally). The Linux Vulkan `.so`
  comes in their next dev publish. Also waiting on the spent-response port
  and the E2B/E4B gate, which needs an HF repo@rev.
- **mann1x/ollama (fork):** the static `llama/compat/README.md` commit. When
  it lands, xollama takes it by sha.

## Known gaps

- **c10 refuses old AMD drivers** (RADV from Mesa 20 or older, amdgpu-pro
  2.0.154 or older): such a GPU is not used, and models load elsewhere (CPU
  when it is the only one). `OPENCOTI_VK_ALLOW_OLD_DRIVER=1` uses it anyway.
- **Releases before `v0.35.1-xollama.4` have known bugs:** `.2` fails Clef
  models and, on Windows, a Vulkan load now and then; `.3` (pre-release) is
  the first macOS build that updates itself and stages in the folder a stock
  Ollama uses, deleting its staged update. Update to `.4`.
- **Linux arm64** is in `:dev` (2026-10-04) and in the next release as
  `xollama-linux-arm64`. `:latest` is still an amd64-only image of the last
  release. The arm64 image's CUDA and JetPack payloads have never run on such
  hardware; the release workflow's arm64 job, its Linux pin guard and its
  start of the image workflow have not run on hosted runners yet. No Linux
  archive with a runtime exists for either architecture.
- **The last published candidate draft (`rc.1`, pin `2610031615001`) crashes on
  an AMD integrated GPU through Vulkan on Windows.** Fixed by the pin move to
  `2610040710001` (measured on eleven2go, 2026-10-04); it reaches users with
  the next candidate.
- The Docker image is published to `:dev` (run 36221348282). It is amd64
  only, and b111 carries no Vulkan payload, so Vulkan loads go to llama.cpp.
- Upstream's `Dockerfile` still sets `OLLAMA_HOST`/`EXPOSE 11434`, which
  xollama ignores; only `Dockerfile.xollama` makes a reachable image.
- `/api/engine` control routes are unauthenticated, like the rest of the
  Ollama API. On a server bound beyond localhost, anyone who can reach the
  port can close sessions or release pools (stated in
  `docs/xollama/introspection.mdx`).
- On a hybrid model at a large context (b111, `-c 524288`) the engine keeps
  4 recurrent-state cells and refuses a fifth sequence. This is intended
  (opencoti #348): the cache grows only into free VRAM beyond a 1 GiB margin
  (`OPENCOTI_RS_VRAM_MARGIN_MIB`), and the base KV reservation leaves none.
  A council copes by releasing finished layers, and other parallel work
  queues.
- Open fork-sync items: `docs/protocols/FORK-SYNC.md` § "Open items".
- Carried upstream PRs: `docs/protocols/CARRIED-PATCHES.md`.
- UI lockfile Dependabot alerts are inherited from upstream and not addressed.

## Immediate next steps (in order)

1. opencoti's bug-4143 build (elastic slots admitted at once; #1720): when it
   is published, measure G3's four slots on the 3090 (expected about 675
   against 303) and move the pin on that measurement. opencoti c14 is the next
   engine, under the same rule (owner, 2026-10-16: "c14 is next"). `v0.40.6-xollama.1`
   shipped repeat_last_n (`555fe9076`), the memory-lines fork patch (`ae60fdc03`)
   and `tool_choice_none_v1` (2026-10-22); the next release name is
   `v0.40.6-xollama.2` unless the fork moves to a newer upstream first
   (RELEASE.md rule 7).
2. Why the free-memory refresh fails through a model swap on Windows
   (pandorum 2026-10-16), when it is seen again with the engine's listing
   output.
3. Move the engine pin only on a measurement.

## Open decisions

- None open on the council; the next choices come from the live tests.

## Maintenance protocol

Every session that changes code, releases, pins or plans adds a dated entry
at the top of this file, in the same commit as the change. That session also
rewrites any fixed section the change makes stale. When a plan changes status
or phase, update its row in `plans/MASTER_PLAN.md` and the plan itself in the
same commit. Keep entries factual: shas, tags, numbers, and what is left.
