# Validation: the gates of a release

What a release has to pass, where, how, and what a pass looks like. The
release cycle itself is [`RELEASE.md`](RELEASE.md); this file is the list of
gates that cycle refers to, with the result each one gave the last time it
was run.

## The rule

- **The first release (`v0.35.1-xollama`) passes every gate below.** That run
  is the baseline: the numbers in the *Baseline* column.
- **Every later release passes the delta, and the impact analysis decides it,
  every release** (`RELEASE.md` rule 8 and step 1). Take the release's whole
  diff (`git diff --name-only origin/main origin/dev`), match every path to its
  row in *Which gates a change needs*, and run those gates, plus every gate
  that failed or regressed since the last baseline, plus the gates that always
  run. The table is the source: a gate set is never chosen by the kind of
  release (an upstream sync, a fork sync, a candidate, a re-release), only by
  the paths, and the analysis is written down before any gate runs. A gate
  that was not run keeps its previous baseline and its date; never copy a
  number forward as if it were new.
- **A gate that is run updates its row** here, in the same commit as the
  change or the release record, with the date, the tree and the engine it ran
  on. A result that is worse than the baseline by more than run-to-run noise
  (about 3% on tok/s) is a regression: it is fixed or explained in
  `STATE_SUMMARY.md` before the release, not averaged away.
- **A gate that cannot be run is said so**, with the reason, in the release's
  `STATE_SUMMARY.md` entry. It is never reported as passed.
- A probe generates at least 256 tokens (512 where the row says so), warm,
  several runs. Tests on solidPC run as the `ollama` user, never root. Side
  servers use port **22498**; an installed xOllama (22434) and a stock ollama
  (11434) on a test host are never touched.

## Which gates a change needs

| The change touches | Gates |
|---|---|
| anything (always) | G1, G2, G12 |
| the engine pin (`llm/engine/pin/`), any component | G3, G4, G6, G7, G8, G10, G11 for the platforms of the components that moved; G5 if the engine itself moved |
| `llm/`, `server/sched.go`, launch, placement, device selection | G3, G4, G8 |
| the council (`internal/council/`, `server/council*.go`, `types/xollama/council.go`) | G5 |
| media (`server/media*.go`, `llm/engine_media.go`, the `media` component) | G6, the speech parts of G8, G10, G11 |
| the llama.cpp runtime (`LLAMA_CPP_VERSION`, `llama/server`, `llama/compat`, a runtime pin) | G3 on llama.cpp, G9, G10 |
| the Windows app, installer or updater (`app/`) | G9 |
| the image (`Dockerfile.xollama`, `scripts/docker-assemble.sh`, its workflow) | G10 |
| the macOS app or its build (`scripts/build_darwin.sh`, `app/darwin/`) | G11 |
| custom runners (`runners/`, `llm/runner_custom*.go`, `server/xollama_runner*.go`, `cmd/tweak/runners.go`), or a runner release moved | G13 |
| an upstream or fork sync | no set of its own: the rows of the paths the merge moved, read off the release's diff like any other change (owner, 2026-10-25; this row read "G1 to G5, G9, G10" until then, and was followed for v0.40.11 instead of the analysis) |
| docs, plans, `.claude/`, `.wolf/` only | G1 |

A path that matches no row is named in the analysis with what reaches it (for
example `model/parsers/` and `decision/` are served through `llm/` and the chat
paths, so G4), never dropped silently.

## The gates

The scripts are in [`scripts/gates/`](../../scripts/gates/), as they were run
for the baseline: they name solidPC's paths and the engine file of that day,
so set the engine path and the store before reusing one. Working directory and
logs of the baseline run: `/srv/ml/xb140`.

Baseline: **2026-10-04**, tree `4db0bcedb`, engine `2610041714001`, vulkan
`2610041656001`, cuda `2610040656001`, media `2610040945001`, macos
`2610041000001`; candidate rows from `v0.35.1-rc.1.xollama`.

**`v0.40.26-xollama`** (2026-12-27, the tree of `v0.40.26-rc.1.xollama`; PR #106 from the cut commit `d52356723`, merge `23c65367d` (tree = rc.1's), release run 52136843849 with `macos=local`, payload `7fc65cdd`, promoted Latest). The short check (G12 row).

**`v0.40.26-rc.1.xollama`** (2026-12-27, upstream v0.40.26, llama.cpp b13665, opencoti c14 r39: engine 2612271233001 with new CUDA 13 / CUDA 12 / sbsa / Vulkan libraries; held on r38 for r39 by the owner; PR #105, head `d99ff8197`, dry runs 52116633333 and 52120810376, merge `88ba0ce80` (tree = the head's), release run 52131107097 with `macos=local` (the owner: "use macmini for the builds, like last release"), payload `7fc65cdd`, pre-release). Gates from the impact analysis (STATE_SUMMARY 2026-12-27): G1 to G12, plus bug-4637 (G5), q8_0 on a non-coopmat Vulkan device (G7), and through xOllama on the 3090 the spill give-back and take-back and an NVIDIA OOM with the card full. Not run: G13 (custom runners never start opencoti; no architecture or claim row moved).

**`v0.40.25-xollama.2`** (2026-12-24, re-release of the unpromoted `.1` on opencoti c14 r35 with the `mmap-pressure` fix (owner: "Fix and release as .2"); PR #104, head `a13e7a8d7`, dry run 51663687334, merge `7a929fd48` (tree = the head's), release run 51673013251 with `macos=local` after 51669439532 lost its hosted macOS job, payload `b6832666` = `.1`'s, pre-release). Gates from the impact analysis (STATE_SUMMARY 2026-12-24): G1, G2, G3, G4, G8 (reduced), G11, G12 and the targeted T1 (6 GiB container). Not run: G5 (no council path), G6 (no media path), G7 (engine pin unchanged), G9 (no `app/` path), G10 (no image path; G12 checked both images), G13 (no runner path).

**`v0.40.24-xollama.2`** (2026-12-20, re-release of `.1` on opencoti c14 r32, the bug-4554 hotfix (Qwen4 27B-A3B crash on an 8 GB card), plus the KV precision tail as a model setting; PR #100, head `df81be830`, dry run 50572282603, merge `5068d2e36` (tree = the head's), release run 50589328625, payload `57e180c6`, promoted Latest). Gates from the impact analysis (STATE_SUMMARY 2026-12-20), scoped as a hotfix (owner): G1, G2, G3 (reduced), G4, G5, G8, G10, G11, G12. Not run: G6 (media bytes unchanged), G7 (the Linux Vulkan library is r31's bytes; G8 loaded the engine on Vulkan), G9 (no installer path), G13 (no runner path). bs2 not used.

**`v0.40.24-xollama`** (2026-12-18, the tree of `v0.40.24-rc.1.xollama`; PR #98 from the empty cut commit `479da066d`, dry run 50263767955, merge `51250c069` (tree = rc.1's), release run 50266546401, payload `ccf88556`). The short check (G12 row).

**`v0.40.24-rc.1.xollama`** (2026-12-18, upstream v0.40.24, llama.cpp b13448, opencoti c14 r30 unchanged; PR #97, head `46a0ac8bc`, dry run 50248151771, merge `4aa75bd09` (tree = the head's), release run 50252844259, payload `ccf88556`, pre-release). Gates from the impact analysis (STATE_SUMMARY 2026-12-18): G1, G2, G3, G4, G8, G9, G10, G11, G12 and the targeted T1 to T3. Not run: G5 (no council path), G6 (no media path), G7 (engine pin unchanged), G13 (no runner path).

**`v0.40.22-xollama.3`** (2026-12-15, re-release of `.2`: bug-414, a custom runner on Windows gets the payload's plain NVRTC with its folder first on `PATH`, so RustingStrata loads on CUDA; bug-413, `VerifyDir` checks only the host platform's rows; a custom runner given no GPU reports no VRAM; same engine c14 r30, runtimes and installers; PR #94, head `e53add5e0`, dry run 49561273402, merge `6cf4d6ee3` (tree = the head's), release run 49632207760, payload `9f3dbb8e` = `.2`'s, promoted Latest; owner: "r31 release is not so close, cut v0.40.22-xollama.3 with all the fixes"). Gates from the impact analysis (STATE_SUMMARY 2026-12-15): G1, G2, G3, G4, G8, G12, G13. Not run: G5 (no council path), G6 (no media path), G7 (engine pin unchanged), G9 (no `app/` path), G10 (no image path; G12 checks both images), G11 (no macOS build path).

**`v0.40.22-xollama.2`** (2026-12-15, re-release of `v0.40.22-xollama.1`: bug-412, an `openai-chat` custom runner's ready health (a 200 whatever the body) reads as ready, so Magnitude's engine loads; same engine c14 r30, runtimes and installers; PR #93, head `6a5e6f1b6`, dry run 49416449521, merge `1b057fa1c` (tree = the head's), release run 49426962693, payload `9f3dbb8e` = `.1`'s; owner: "build it and go for a release to fix the issue in xollama runner proxy"). Gates from the impact analysis (STATE_SUMMARY 2026-12-15): G1, G2, G3, G4, G8, G12, G13. Not run: G5 (no council path), G6 (no media path), G7 (engine pin unchanged), G9 (no `app/` path), G10 (no image path; G12 checks both images), G11 (no macOS build path).

**`v0.40.22-xollama.1`** (2026-12-14, re-release of `v0.40.22-xollama`: bug-410, an unescaped Windows path in a qwen tool call's array or object parameter decodes; bug-411, a custom runner handed the payload's NVRTC gets its directory on `LD_LIBRARY_PATH`; xo-56, the server's default draft length reaches stock llama.cpp and custom runners, never opencoti; same engine c14 r30, runtimes and installers; PR #92, head `ae3a2e0a1`, dry run 49246974721, merge `28a80655c` (tree = the head's), release run 49340238719, payload `9f3dbb8e` = `v0.40.22-xollama`'s, promoted Latest; owner: "release it then, minimal gates according to the impact analysis and blast radius of the change"). Gates from the impact analysis (STATE_SUMMARY 2026-12-14): G1, G2, G3, G4, G8, G12, G13 and the targeted T1, T2. Not run: G5 (no council path), G6 (no media path), G7 (engine pin unchanged), G9 (no `app/` path), G10 (no image path; the arm64 binary and image were checked under G12), G11 (no macOS build path).

**`v0.40.22-xollama`** (2026-12-13, the tree of `v0.40.22-rc.1.xollama`; PR #91 from the empty cut commit `c640aa2fe`, `tree matches`, release run 49090747932, payload `9f3dbb8e`, promoted Latest). The short check (G12 row).

**`v0.40.22-rc.1.xollama`** (2026-12-13, upstream v0.40.22, llama.cpp b13085, opencoti c14 r30 unchanged; PR #90, dry runs 49077866384 and 49083080773 (head `7e52b4d20`, bug-406's test-only fix), merge `f7f658ff1`, release run 49087875409, payload `9f3dbb8e`, pre-release). Gates from the impact analysis (STATE_SUMMARY 2026-12-13): G1, G2, G3, G4, G8, G9, G10, G11, G12, G13 and the targeted checks; not run: G5 (no council path changed), G6 (no media path), G7 (engine pin unchanged).

**`v0.40.21-xollama`** (2026-12-05, the tree of `v0.40.21-rc.2.xollama`; PR #82 from the empty cut commit, `tree matches`, release run 47553504775, payload `e29938af`, promoted Latest). The short check (G12 row).

**`v0.40.21-rc.2.xollama`** (2026-12-05, rc.1 plus the opencoti pin c14 r25, the bug-4471 hotfix: window booking on every model; PR #81, dry run 47539721162 at `19428fa0b`, release run 47550271207, payload `e29938af`, pre-release). Gates from the impact analysis (engine moved on every platform): G1, G2, G3, G4 with the new `window-check.sh`, G5, G6, G7, G8, G9 (ran with G8's install), G10, G11, G12.

**`v0.40.21-rc.1.xollama`** (2026-12-05, upstream v0.40.21, llama.cpp b12973, opencoti c14 r24 unchanged; PR #80, dry run 47489598980 at `657a6df5c`, merge tree = the head's, release run 47523051251, payload `a77b7945`, pre-release). Gates from the impact analysis (STATE_SUMMARY 2026-12-05): G1, G2, G3, G4, G5, G8, G9, G10, G11, G12, and the targeted T1 to T4 (serving context length, Gemma 4 tool calls on both engines, MLX from the Linux tarball, `minicpm5_moe` on stock); not run: G6 (no media path changed), G7 (engine and Vulkan libraries unchanged).

**`v0.40.15-xollama`** (2026-11-06, the tree of `v0.40.15-rc.1.xollama`; PR #59, merge `ba00c812c`, release run 42202455081, promoted). The short check (G12 row): payload = rc.1's, the update installer over rc.1, version, `PAYLOAD_ID`, `/api/xollama`, one GPU generation; the Mac app; the arm64 binary on dietpi5. Nothing else re-run: same tree, same pins.

**`v0.40.19-xollama`** (2026-11-28, the tree of `v0.40.19-rc.2.xollama`; PR #77 from the empty cut commit `ac81eeef4`, `tree matches v0.40.19-rc.2.xollama`, release run 46195464448, payload `13f87ccd`, promoted Latest; image re-run on the tag for `:latest`). The short check (G12 row) on the published files: sums, `install.sh` in a clean container and the 3090 (253.4 tok/s), the arm64 binary on dietpi5, the update installer over rc.2 on eleven2go (129.9 / 130.3 tok/s), the Mac app (notarized, numbers unchanged).

**`v0.40.19-rc.2.xollama`** (2026-11-28, rc.1 plus the xo-55 fix `1496b0814` (`askPlan`: a planner reply that does not parse asked again on the next seed) and rc.1's records; PR #76, dry run 46190259034 at `1496b0814`, merge tree = the head's, release run 46192349104, payload `13f87ccd` = rc.1's, pre-release). Gates from the impact analysis (`internal/council/` only): G1, G2 (13 pass, 7 skipping), G5 (`kv3-384k` 6 of 6 with the fix, the tree's binary on rc.1's payload, which is the draft's), G12 on the published files, eleven2go included (update installer over rc.1, 128.0 / 130.3 tok/s). Nothing else moved.

**`v0.40.19-rc.1.xollama`** (2026-11-28, first candidate on upstream v0.40.19 (v0.40.18 never released alone), the fork's `v0.40.19-thinkbudget` manifest `c6cabf81`, llama.cpp b12734, opencoti c14 r21; PR #75, dry run 46170762369 at `55ed03770` (the windows job re-run once: a Go proxy stream error before any build), merge `d245e47c3` (tree = the gated head's), release run 46182909765, payload `13f87ccd`, pre-release). Every gate of the analysis, G1 to G12, on the dry-run draft; G12 on the published files; T1 (the MoE cache on the 3090) in the STATE_SUMMARY r21 entry; T2 (Linux MLX) narrowed to the sha-checked archive, MLX run by G11. Found in the cycle: xo-55 (G5, one council in seven answered the first question again; owner: ship rc.1, fix next) and r21 dropping an auto-selected NextN drafter by weights in RAM (opencoti's defect, fixed for r22; owner: "ship as is").

**`v0.40.17-xollama.2`** (2026-11-24, re-release of `v0.40.17-xollama.1` with the fork's `up-engine-sampling-defaults@f53eb467` (`api.DefaultOptions` `top_p` 0.95, `min_p` 0.05, llama.cpp's), merged as `efd6e47c0`; same engine c14 r18, runtimes and installers; PR #73, dry run 45351157495, head `f83738ea3`, merge `60699bdee` (tree = the head's), release run 45354590625, payload `1690dc3a` = `.1`'s, promoted Latest; owner: "a quick release with a minimal set of gates, scoped to this change"). Gates from the impact analysis: G1, G2, G4, G12; targeted T1 (the sampling values each engine receives, read back from its `/slots`, and tok/s, against the released `.1`) and T2 (MLX on the Mac mini with `min_p` 0.05). G3, G5 to G11 not run: no engine, launch, scheduler, council, media, `app/`, image or macOS build path moved. T1 on solidPC's 3090, side server, `llama3`: with nothing set `.1` sends both opencoti and stock llama-server `top_p` 0.9 / `min_p` 0, `.2` sends 0.95 / 0.05; a tag stating `min_p 0` keeps 0 and a request's 0.2 reaches the engine as 0.2 on both; 512 tokens on opencoti `.1` 85.8 to 86.3, `.2` 86.2 to 86.3 tok/s. A `qwen2.5:1.5b` greedy A/B on one binary, the new default against `min_p 0` interleaved: 251.6 to 254.7 against 243.0 to 255.6, no measurable cost. T2: `qwen3.5:2b-nvfp4` states `min_p 0` itself (the only MLX language model on the Mac), so the request carried 0.05; the draft's notarized bundle ran 512 tokens at 78.1 to 78.3 tok/s (control, the rc.1 bundle at its own `min_p 0`: 77.5 to 77.6), greedy 79.1, no FAIL line, 0 crash lines. The default's plumbing into the MLX options is `TestDefaultOptionsSamplingMatchesLlamaCpp` and the shared `api.Options`, not a live MLX run.

**`v0.40.17-xollama.1`** (2026-11-22, re-release of `v0.40.17-xollama` with the Ollama Cloud accounts (several ollama.com accounts per server, by connected key or API key, a pool with hand-over and a client route `cloud_accounts_v1`); same engine c14 r18, runtimes and installers; PR #72, dry run 45068657509, head `0b80d81bc`, merge `8b7aadf30` (tree `e7a59eeac` = the head's), release run 45072728029, payload `1690dc3a` = `v0.40.17-xollama`'s, promoted Latest). Gates from the impact analysis: G1, G2, G4 (`server/routes.go`'s chat handlers), G5 (`server/council_cloud.go`), G12; targeted T1 (off means off against the released binary), T2 (the pool against a real ollama.com account), T3 (the settings file through a downgrade). G3, G6, G7, G8, G9, G10, G11 not run: no engine, `llm/`, scheduler, media, `app/`, image or macOS build path moved.

**`v0.40.17-xollama`** (2026-11-22, the tree of `v0.40.17-rc.1.xollama`; PR #70, merge `2f3d3dedc`, release run 44981364079, `tree matches`, promoted Latest). The short check (G12 row): payload = rc.1's, the update installer over rc.1, the app's server on 22434, 124.1 tok/s.

**`v0.40.17-rc.1.xollama`** (2026-11-22, first candidate on upstream v0.40.17, the fork's `v0.40.17-thinkbudget` manifest `2bdc832e`, llama.cpp b12257, opencoti c14 r18; PR #69, second dry run 44959497546 at `bb1301f55`, merge `1fabf960d`). Every gate of the analysis on the dry-run draft; G12 on the published files. Found and fixed in the cycle: bug-361 (the Linux install tarballs, now in every release), bug-362 (a pinned load's memory under the engine's renumbered device name).

**`v0.40.16-xollama.2`** (2026-11-19, re-release of `v0.40.16-xollama.1` on opencoti c14 r17 with the fork's v0.40.16 bump `8c188d0d`: bug-4370 (`reasoning_tags_text_v1`, budget and notice tags matched as text) and `RippleParser` `ThinkingTags()` / `ToolCallTags()` gated on that row; the libraries are r16's; PR #68, dry run 44529456338, head `e82a07fc1`, payload `74f198bf`). Gates from the impact analysis: G1, G2, G3, G4, G5, G6, G7, G8, G10, G11, G12 after the merge; G9 not run (installer unchanged). G3, G7 and G10 amd64 first ran with solidPC loaded (15-min load 20 to 37: another session's CPU training and test suite, a Docker rsync) and were re-measured under `solidpc:quiet`; the quiet figures are the rows below. G8's first install got a torn copy of the installer (a second runner was still re-downloading the asset dir; result 1, `.1` untouched) and was re-run after a hash check on the host (bug-358). Targeted on solidPC's 3090, Ripple-65B-Preview IQ1_M with `RENDERER`/`PARSER ripple`, chat, greedy, a prompt it reasons on: on opencoti no budget 3015 chars of thinking, `think_budget` 1 -> 154 chars then the answer, 40 -> 321, 2000 = no budget byte for byte, each `activated` / `budget exhausted, forcing end sequence` in the engine log, no `<think>` reopened in an answer; on stock llama-server (`XOLLAMA_ENGINE=llamacpp`) budget 40 = a cached no-budget run byte for byte, the Info line naming `reasoning_tags_text_v1` once, the Debug "left off" line per request, no `reasoning_budget` field sent (the response still reports 40: the fork's known gap); `tool_choice: none` with a tool: no call and no call text (without it: `get_weather` called); a budget of 200 with tools: the call parses; notices: one planted in the answer on a prose prompt and one inside the thinking (`planting ... (thinking, step 1, waited 221, level line)`); control `qwen3.5:2b` budget 40 applied, no text-tag probe. The first pass's train prompt drew no thinking from Ripple at all, which is why the budget cases were re-run with a reasoning prompt.

**`v0.40.16-xollama.1`** (2026-11-16, re-release of `v0.40.16-xollama` on opencoti c14 r16: bug-4364 (#2313, the 256k "Compute error" of `mtp-vision-Q6_K`), the assistant head's draft context (#2311), `ricursive` and `xing4_0` (#2315); the libraries are r15's; PR #67, dry run 43929833321, head `288686881`, payload `b1ba3c82`). Gates from the impact analysis: G1, G2 (the macOS race leg re-run once: GitHub found no hosted runner for it the first time), G3, G4, G5, G6, G7, G8, G10, G11, G12 after the merge; G9 not run (installer unchanged). Targeted on solidPC's 3090: the #2313 call 256 tokens at 49.2 tok/s, 0 compute errors; the head took 432 / 446 MiB (weights 426 + draft context 6 / 20) at num_ctx 32768 / 256000, the same at num_batch 512 and 2048, one device line per load; Ripple-65B IQ1_M and xing4_0-29b IQ3_XXS on opencoti, 256 tokens each (16.4 and 61.2 tok/s), 0 routed to stock. On eleven2go's 3090 the head took the same 432 / 446 MiB (r15: 2338 / 4424), `mtp-vision-Q4_K_M` 188 / 197 tok/s.

**`v0.40.16-rc.1.xollama`** (2026-11-16, first candidate on upstream v0.40.16, the fork's `v0.40.16-thinkbudget` manifest `98bfffd6`, llama.cpp b12177, opencoti c14 r15 unchanged; PR #65, dry run 43855423190, head `653206507`, payload `653d5466`). Gates from the impact analysis: G1 (on the sync head `8540ccfb7`; `653206507` adds only records), G2, G3 (both engines), G4, G8 and G9 (one eleven2go window), G10, G11 (with the MLX run), G12 after the merge. G5, G6, G7 not run (engine, council and media paths unchanged).

**`v0.40.15-xollama.4`** (2026-11-16, re-release of `v0.40.15-xollama.3` with four fixes from the owner's eleven2go morning, mails #2307-#2310, plus the device table; same engine c14 r15 and runtimes; PR #64, dry runs 43823885492 (`f8aa64d8d`), 43832874455 (`9465e5431`) and 43841157185 (`359717813`), payload `6eb1bfd4`). Gates from the impact analysis: G1, G2, G3, G4, G8 (llm, scheduler, discover, placement), G6 and G10 (the media engine's port), G11 (the macOS build ran for every head), G12; targeted checks on solidPC's 3090 against `.3` and the owner's cases on eleven2go. `9465e5431` and `359717813` moved only `discover/` and the devices route: G1, G2, G3, G4 and the eleven2go table check re-ran, G11 on `9465e5431`. G5, G7, G9 not run.

**`v0.40.15-xollama.3`** (2026-11-10, re-release of `v0.40.15-xollama.2` on opencoti c14 r15; PR #63, dry run 42766782065, head `d9a6880fc`, payload `6eb1bfd4`; an r14 draft of the same PR was held by the owner for this re-cut). Gates from the impact analysis: G1, G2, G3, G4, G5, G6, G7, G8, G10, G11 (only the engine moved, on every platform; every library is r14's file), plus the bug-4359 fresh-vs-cached arm on Gemma-4 26B-A4B (four prompts, r14 as the control), the NextN and Clover arms kept, and `/props` `build_id`; G9 not run.

**`v0.40.15-xollama.2`** (2026-11-08, re-release of `v0.40.15-xollama.1` on opencoti c14 r12; PR #62, dry run 42495737455, head `f775e5082`, payload `19cd8db1`). Gates from the impact analysis: G1, G2, G3, G4, G5, G6, G7, G8, G10, G11 (only the engine moved, on every platform; every library is r11's file), plus the fresh-vs-cached arm on a NextN model at repeat penalty 1.0 and 1.1 against r11's engine, and Clover kept; G9 not run.

**`v0.40.15-xollama.1`** (2026-11-08, re-release of `v0.40.15-xollama` on opencoti c14 r11; PR #60, dry run 42472365086, head `00db0731b`, payload `e266639c`). Gates from the impact analysis: G1, G2, G3, G4, G5, G6, G7, G8, G10, G11 (the engine moved on every platform; the libraries are r10's bytes), plus the fresh-vs-cached check (Clover on CUDA and Vulkan, a NextN model) and EmbeddingGemma 2; G9 not run. A first gating on c14 r10 (dry run 42355756845, 2026-11-07) passed and was held by the owner for opencoti #2181 (Clover's first greedy request after a load differed from the cached-prompt ones), which r11 fixes.

**`v0.40.15-rc.1.xollama`** (2026-11-06, upstream v0.40.15 sync, opencoti c14 r9 unchanged; PR #58, dry run 42188849849, head `a91fcb32e`, payload `b0b7f5b8`). Gates from the impact analysis: G1, G2, G3, G4, G8, G9, G10, G11 (`llm/` and `server/sched.go`, the llama.cpp runtime, MLX), G12 after the merge; G5, G6 and G7 not run (no council, media or engine-pin path moved). G1 gofmt, build, `go test ./...`, lint 0, 60 hooks, compat-origin and engine-archs clean; G2 green on `a91fcb32e`; G3 to G11: their rows. Targeted: the ollama#4165 deny-list gone (qwen3.5 `-np 4` on stock against `v0.40.14-xollama`'s `-np 1`), Limite routed to stock (G4 row); the no-argument launcher opens with "Welcome to xOllama!".

**`v0.40.14-xollama`** (2026-11-03, the tree of `v0.40.14-rc.1.xollama`; PR #57, merge `0efbfccab`, release run 41673846256, promoted). The short check (G12 row): payload = rc.1's, the update installer over rc.1, version, `PAYLOAD_ID`, `/api/xollama`, one GPU generation; the Mac app; the image on dietpi5. Nothing else re-run: same tree, same pins.

**`v0.40.14-rc.1.xollama`** (2026-11-03, upstream v0.40.14 sync + opencoti c14 r9; PR #56, dry run 41648907356, head `05ca7de47`). Gates from the impact analysis: all twelve (the pin, the runtime pins, `app/`, `openai/`, MLX). G1 gofmt, build, `go test ./...`, lint 0, 60 hooks, compat-origin clean; G2 green on `05ca7de47` (every test, race and native leg, the macOS `cmd/launch` tests included); G3 to G11: their rows; G12 after the merge. Targeted: opencoti's `45-gate-held-stream.sh` on the pinned engine bytes, CPU, `gemma4:e2b`: r9 6 keepalive lines through the hold and a final chunk, r8 0 (the reproducer); the OpenAI sampler defaults and the renderer-less Gemma-4 tool call (G4 row); MLX on the Mac (G11) and Windows (G9).

**`v0.40.13-xollama.2`** (2026-11-03, c14 r8, engine-only; PR #55, merge `18bd44d55`, release run 41621464437, dry run 41609845061 first). Gates from the impact analysis (pin row: the engine moved on every platform, vulkan on Linux x86_64 and Windows): G1 gofmt, build, tests, lint, 60 hooks, compat-origin clean; G2 green on `29c625bc6`; G3, G4, G5, G6, G7, G8, G10, G11, G12: their rows. G9 not run (`app/` untouched; the draft's installers ran in G8). Targeted checks, each against the released `.1` (r5) as control: bug-4328 (Windows Vulkan `kvarn3`, caches cold), bug-4329 (Linux Vulkan `--no-mmap --mlock`), Windows `--mlock`: all three reproduce on `.1` and pass on r8 (G7 and G8 rows).

**`v0.40.13-xollama.1`** (2026-11-01, c14 r5, sound effects; r4's gates carried, owner: "you complete r4 gates and use them for r5, we don't repeat r4 gates for r5"; only the delta to r5 run). G1 gofmt, vet, lint, tests clean. G2 hosted legs green on `648f3fa6b`. G5 on r4: four `kv3-384k` runs and the no-PolyKV tag pass, pools 5, 0 kv refusals. G5 on r5, with `--no-cache-idle-slots` retired: one `kv3-384k` run passes, pools 5, 0 kv refusals, the flag in no engine argv. G7 on r4 (`:dev`, run 41334215597): RADV 29/29, 39.8 tok/s; `vulkan` is the same file in r5. G3, G4, G6, G8, G10, G11: their rows.

**`v0.40.9-xollama`** (2026-10-23, the tree of `v0.40.9-rc.1.xollama`, short
check; PR #42, merge `2974a09511ed`, release run 39987359343, dry run
39984849195 first; the first release on upstream v0.40.9). Engine c13 r6
`2610182159001`, runtimes `v0.40.9-1-thinkbudget`. Gates run (the rc candidate's
own artifacts; same tree and pins, so the release takes the short check): G1
gofmt/build/vet/`go test ./...`/golangci-lint clean, govulncheck 0 reachable,
`check-compat-origin` 0 bad. G8/G9 on eleven2go: full installer clean,
`PAYLOAD_ID` `fca99d4c…`, MLX #17956 two-dir layout correct; `qwen3:8b` 512
tokens on CUDA RTX 3090 125.1 to 125.3, Vulkan RX 9070 XT 102.3 to 102.6 (no
freeze, driver 32.0.32015.2008), Vulkan integrated 4.8; the small
`xOllamaUpdate.exe` (17 MB) over the install exit 0 in 4 s, payload + 15 engines
kept; the short check over the candidate → version `0.40.9-xollama`, `/api/xollama`
on 22434, `qwen3:8b` 103.5 tok/s; think-budget ollama on 11434 untouched. G10 on
dietpi5 (arm64 image): version and PAYLOAD (runtime `v0.40.9-1-thinkbudget`,
engine `2610182159001`, sbsa), `qwen2.5`-class 512 tokens opencoti 10.0 to 11.0
and llama.cpp 10.4 to 11.0, speech 3/3; owner's containers and 11434 untouched.
G11 on the Mac mini: app and dmg Notarized Developer ID, stapled, codesigned,
`minos 14.0`, MLX Metal libs; opencoti on Metal with no fallback — `qwen2.5:1.5b`
128.6 to 128.9, `llama3` 32.2, `qwen3.5:2b` (Gated Delta Net) a full 512 tokens
63.5 (the c11 empty-output regression gone on c13), speech 7/7, 0 crashes;
self-update `0.40.6-xollama.1` → the fork feed's pre-release applied and stayed
notarized. G12/step 5: dry-run draft 9 assets, `sha256sum` all OK, binary client
version `0.40.9-xollama`, payload id `fca99d4c…` (= rc.1), draft deleted; the
release's own 9 assets `sha256sum` all OK; image `:latest` moved to
`e63088c7…` (= `:0.40.9-xollama`). Promoted; Discord announced (run 39989992792).

**`v0.40.2-xollama`** (2026-10-11, merge `6fa4ba9da`, run 38100508640; the
tree of `v0.40.2-rc.1.xollama`, short check). G12: 8 files match, payload id
unchanged. G9: the small installer over the candidate exit 0 in 4 s; 3090
125.1 to 125.4 tok/s. G11, the update path: the Mac's installed app updated
itself, 130.0 to 130.2 tok/s. Promoted.

**`v0.40.2-rc.1.xollama`** (2026-10-10, merge `5df6f674a`, run 38077518531;
the first build on upstream v0.40.2, dry run 38075545766 first). G2: every
hosted leg passes. G12: 8 files match on the draft and the candidate, payload
id `3e97e1de…` on both, the tag's image equals `:dev`, `:latest` unmoved. G9:
the full installer over `0.40.1-xollama.1` exit 0 in 30 s, the small one over
the draft exit 0 in 4 s; 3090 124.7 to 125.2 tok/s, 9070 XT 102.9 to 103.2,
integrated 5.1; stock llama.cpp on upstream's v0.40.2 CUDA backend 125.0 to
125.3. G11 on the draft's app: `qwen2.5:1.5b` 128.2 to 128.8, `llama3` 31.7
to 32.2, speech 7/7; MLX (`qwen3.5:2b-nvfp4`) 78.1 to 78.3. G10 on the tag:
amd64 86.0 to 86.3 and 86.1 to 86.3, speech 4/4; arm64 10.1 against 10.9 to
11.1, speech 3/3.

**`v0.40.3-xollama.2`** (2026-10-13, re-release, PR #27, merge `a0a31476f`,
release run 38350803795, image runs 38352123410 and, after the promotion,
38355292043; payload id `e17ce289…`, changed: the engine moved to c11 r5
`2610130541001`, so the update from `.1` is the full installer; also the
`engine-stream-error` hook and the shared-memory half of `evict-last`). G2 on
the PR: every hosted leg passed, the macOS test and race legs included (they
run the two guards that skip on Linux). G4 chat paths 9 of 9 on r5, 0
refusals. Security check without a delta. G9 on eleven2go: full installer exit
0 in 28 s over `0.40.3-xollama.1`, version, `PAYLOAD_ID`, 22434,
`/api/xollama`, the r5 engine in `engines`; `qwen3:8b` at 512 tokens: RTX
3090 123.4 cold, 124.1 to 124.4 warm; RX 9070 XT 102.3 cold, 102.4 to 102.5
warm; integrated 4.9, its first load after the install 35.0 s (31.6 s inside
the engine; 14.7 s the day before, not measured a second time); ollama on
11434 untouched; `xOllamaUpdate.exe` over it exit 0 in 4 s, a new server.
G10: amd64 on solidPC, `llama3`, opencoti 83.1 to 83.7 tok/s, llama.cpp 82.0
to 83.6, speech 4 of 4, one line counted as a crash that is not one (a
free-memory refresh whose listing was complete, `refreshed=1`, killed when
its caller stopped waiting); arm64 on the Pi 5 (47 °C to 74 °C), opencoti 9.7
to 10.1, llama.cpp 10.6 to 10.9, speech 3 of 3, the owner's containers up;
both hosts left without the image. G11 (`mac-ci.sh` on the release's own
app, `bench.sh` with its content checks and greedy run): Gatekeeper, stapler
and codesign OK, r5 on Metal, `qwen2.5:1.5b` 128.1 to 129.6, `llama3` 24.1
to 32.0 (opencoti ran short engine jobs on the Mac in that window),
`qwen3.5:2b` 64.7 to 64.8 sampled and greedy, no FAIL line, speech 7 clips;
the three-model load (`qwen3.5:2b`, `qwen3.5:9b`, then
`mannix/omnimerge-v4-mtp:IQ2_M`, predicted 12.0 GiB against 10.6 free): one
eviction per load that does not fit, the 27B at 11.3 to 11.7 tok/s, both
others answering before and after, 0 compute errors; `mac-update.sh`: the
installed `0.40.3-xollama.1` updated itself, checksum and bundle verified,
signed and stapled, `qwen2.5:1.5b` 128.1 to 128.3 tok/s. Promoted 08:11,
announced on Discord.

**`v0.40.3-xollama.1`** (2026-10-12, re-release, PR #25, merge `4a0596d02`,
release run 38281727616, image runs 38283459629 and, after the promotion,
38287601667; payload id `9303e9fc…`, unchanged; engine c11 r4
`2610111946001`, no pin move; Go-only delta: the `tool-call-progress` hook and
documentation). G1 on `a39d4b5c2` clean (the MLX packages cannot run on
solidPC). G2 13 pass, 7 skipping; the macOS test leg failed once on upstream's
`TestSpinnerStopStopsAnimating` (`progress/`, untouched by the fork) and
passed on rerun. G4 chat paths 9 of 9, 0 refusals, before and after the fix of
the feature. Security check without a delta. G9 on eleven2go: full installer
exit 0 in 27 s over `0.40.3-xollama`, version, `PAYLOAD_ID`, 22434,
`/api/xollama`, four devices on opencoti; `qwen3:8b` at 512 tokens: RTX 3090
123.5 cold, 124.7 to 124.9 warm; RX 9070 XT 102.6 cold, 102.9 to 103.0 warm;
integrated 5.1; displays `OK`; ollama on 11434 untouched; `xOllamaUpdate.exe`
over it exit 0 in 4 s, a new server. G10: amd64 on solidPC, `llama3`, opencoti
85.1 to 85.7 tok/s, llama.cpp 85.0 to 85.8, speech 4 of 4; arm64 on the Pi 5
(47 °C to 75 °C), opencoti 9.5 to 10.0, llama.cpp 10.8 to 11.0, speech 3 of
3, the owner's containers up; both hosts left without the image. G11
(`mac-ci.sh` on the release's own app): Gatekeeper, stapler and codesign OK,
r4 on Metal, `qwen2.5:1.5b` 120.4 to 124.6 and `llama3` 28.8 to 30.7 with
another engine process (not ours) running on the Mac at the time, speech 7
clips answered, the `narrator` voice heard as "shoot" as before;
`mac-update.sh`: the installed `0.40.3-xollama` updated itself, checksum and
bundle verified, signed and stapled, `qwen2.5:1.5b` 127.1 to 127.3 tok/s. G12:
8 files match `sha256sum.txt`, the amd64 binary names the version, image
amd64 and arm64. Promoted 2026-10-12 19:57, Discord announced.

**`v0.40.3-xollama`** (2026-10-11, cut `e43c43401`; the tree of
`v0.40.3-rc.1.xollama`, short check). G12: 8 files match, payload id
`9303e9fc…`. G9 short: `xOllamaUpdate.exe` over the candidate exit 0 in 4 s,
RTX 3090 124.0 and 124.4 tok/s. G11 update path: the `0.40.2-xollama` app
updated itself, 127.1 to 127.4 tok/s.

**`v0.40.3-rc.1.xollama`** (2026-10-11, merge `4f41c5b81`, run 38171168963,
dry run 38169991007 first; the first build on upstream v0.40.3 and on c11
r4). G2: every hosted leg green. G9 on eleven2go: full installer exit 0 in
28 s, RTX 3090 124.0 cold, 124.3 to 124.7 warm; RX 9070 XT 102.3, 102.5;
integrated 4.9; update installer exit 0 in 4 s. G10 on the tag: amd64 85.6
to 85.7 and 85.8 to 86.2, speech 4/4; arm64 9.5 to 9.9 against 10.2 to 11.1.
G11 on the workflow's app: `qwen2.5:1.5b` 128.4 to 129.2, `llama3` 31.6 to
31.9, speech 7 clips (one transcribed "shoot" for "ship").

**The c11 r4 pin** (2026-10-11, engine `2610111946001`, only the engine's
bytes moved; working directory `/srv/ml/xc11/r4`). G3 on the assembled
payload: compat 8/8, `llama3` 77.3 to 77.6 tok/s, four slots 307.4, overflow
2.13. G4: decision and chat paths pass. G5: the PolyKV tag 4 of 4 (145 to
265 s, 5 pools, 0 refusals), the no-PolyKV tag passes; the idle tag had the
planner answer the sum itself once (17 s, correct) and convened in 3 of 3 of
a second run (4 to 19 room refusals, answered). G6: speech 8/8, video 33/33.
The fix the pin is for, through xollama (`/srv/ml/xc11/r4/ckpt/run.sh`:
`gemma4:e4b`, kvarn3, unified, 4 slots, 96000, batch 512, opencoti's
five-request shape): on r2 both checkpoint restores fail and re-read 54784
and 50220 tokens; on r4 both restore and re-read 13185 and 301.

**The upstream v0.40.3 sync** (2026-10-11, `dev` at `619f58d2d`, engine and
runtimes unchanged; working directory `/srv/ml/xc11/sync403`). G1: gofmt
silent, vet clean, 71 ok on the sync branch (70 in the main tree, whose one
failure is the Metal-only MLX wired-limit test on a CUDA host), lint 0, 44
hooks, compat-origin 0 foreign. G3 on the assembled payload: compat 8/8,
`llama3` 77.0 to 77.8 tok/s, four slots 308.0, overflow 3.29. G4: decision
and chat paths pass. G5: the PolyKV tag convened in 3 of 4 runs of the suite
(in the first the planner answered the sum itself, correctly, in 17 s) and
in 4 of 4 of a second run right after (112 to 212 s, 5 pools, 0 refusals, 0
crashes each); the no-PolyKV tag and the idle tag pass. G6: speech 8/8,
video 33/33. Not run yet: G10 on `:dev`, and G2, G9 on the candidate.

**The upstream v0.40.2 sync** (2026-10-10, `dev` at `4c0dfdd33`, engine and
runtimes unchanged; working directory `/srv/ml/xc11/sync402`). An upstream
sync: G1 to G5, G10, and G2, G9 on the candidate. G1: gofmt silent, vet
clean, `go test ./...` 71 ok, lint 0, 43 hooks, compat-origin 0 foreign,
security check without a delta. G3: compat 8/8, `llama3` 77.2 to 77.9 tok/s,
four slots 308.3, overflow 3.05. G4: decision and chat paths pass. G5: 6 of 6
council runs. G6: speech 8/8, video 33/33. G10 on `:dev`: amd64 85.7 to 85.9
and 86.0 to 86.2, speech 4/4; arm64 9.9 to 10.0 against 10.9 to 11.0, speech
3/3. G7 on `:dev`: 38.8 to 39.0 tok/s, 0 crash lines.

**`v0.40.1-xollama.1`** (2026-10-10, merge `9c8a7b392`, run 38063943913;
a re-release, full check). G2: every hosted leg passes. G12: 8 files match,
payload id `f5836840…`, the image tag equals `:dev`, `:latest` unmoved. G9:
the full installer over `0.40.1-xollama` exits 0 in 31 s; installed server
3090 124.7 to 125.0 tok/s, 9070 XT 100.4 cold and 102.9 to 103.0, integrated
4.9 to 5.0. G11 on the workflow's app: `qwen2.5:1.5b` 124.2 to 129.0,
`llama3` 31.8 to 32.0, speech 7/7. G10 on the tag: amd64 85.7 to 85.8 and
85.8 to 85.9, speech 4/4; arm64 10.0 against 10.9 to 11.0, speech 3/3. G7 on
the tag: 27.6 to 37.5 tok/s on a host loaded by other tenants (38.8 to 39.0
unloaded, same engine), 0 crash lines.

**`v0.40.3-xollama.4`** (2026-10-13, re-release, PR #29, merge `eab41e0ca`,
run 38456705261, engine c12 r2 `2610131908001`, index `66f4b48c`; the solidPC
gate set ran on the pin below). G12: 8 files match. G9: full installer over
`.3` exit 0 in 28 s, 3090 123.9 to 124.0, 9070 XT 102.5, iGPU 4.9; small
installer exit 0 in 4 s. G11 on the workflow's app: `qwen2.5:1.5b` 126.9 to
128.8, `llama3` 31.6 to 31.9, `qwen3.5:2b` 61.7 to 63.4, speech 7 clips;
self-update from `.3`, 126.5 to 127.0. G10 on the tag: amd64 85.8 to 85.9
against 85.9 to 86.2, speech 4/4; arm64 10.0 to 10.1 against 10.8 to 11.0,
speech 3/3. Promoted.

**`v0.40.6-xollama`** (2026-10-19, the tree of `v0.40.6-rc.1.xollama`, short
check; cut `2d2833932`, PR #38, merge `7e7d3ce58`, release run 39246145299,
`tree matches`; payload id `6787225d…` unchanged). G2: every hosted leg
passes. G12: 8 files match, the amd64 binary names the version, the tag's
image equals `:dev` on Docker Hub (`d194763f…`) and GHCR (`7ddab00d…`),
`:latest` unmoved. G11, the update path: the Mac's installed app updated
itself from rc.1, 126.8 to 126.9 tok/s. G9 eleven2go (after claude-hooks'
bench, which held 22434 until 15:30): the release's `xOllamaUpdate.exe`
(`df3164e8…`) over rc.1 exit 0 in 4 s, version `0.40.6-xollama`, payload id
unchanged, new server; 3090 `qwen3:8b` 123.6 cold, 125.1 to 125.3 warm (512
tokens), displays OK, no orphan process, 11434 untouched. Promoted 15:36 under
RELEASE.md rule 7, Discord announced (39261549777); the image run on the tag
after promotion (39261556041) moved `:latest` on Docker Hub (`255dc231…`) and
GHCR (`845f0455…`).

**`v0.40.6-rc.1.xollama`** (2026-10-19, the first build on upstream v0.40.6,
fork manifest `33e6af53`; PR #37, merge `05fc5511d`, release run 39239784139,
image run 39241498630; engine c13 r6 `2610182159001`, unchanged; llama.cpp
b11669, MLX `bebd6422`, Windows MLX reldir `f9bde5de`; payload id `6787225d…`,
new, so Windows takes the full installer). The solidPC gate set ran on the
synced tree (`/srv/ml/x0406`): G3 opencoti compat 8/8, `llama3` 77.6, four
slots 303.3, overflow 3.89; stock llama.cpp b11669 8/8, 78.2, 603.9, 2.85
(the four-slot gap is the engine's elastic admission, bug-4143, never past two
live slots under `-np 1 --max-parallel 4`; opencoti fixes it, the launch
stays). G4 decision 7/7 on opencoti (`decision.sh` reads its default from the
pin since this run, bug-291), chat paths all pass. G6 speech 8/8, video 2/2.
G5 6/6, 0 crash lines. G2: every hosted leg passes after
`TestGetErrorServerResponse` was moved to `XOLLAMA_HOST` (bug-292). G12: 8
files match, the tag's image equals `:dev` (Docker Hub `d4c74267…`, GHCR
`aaed3cdd…`), `:latest` unmoved. G9 eleven2go: `xOllamaSetup.exe` over `.5`
exit 0 in 203 s with the MLX download (MLX_ID `f9bde5de`, 2,642 files, 8 cuDNN
DLLs, no system cuDNN); 3090 123.1 cold, 124.9 to 125.1, 9070 XT 102.8 to
103.4, iGPU 4.8 to 4.9, displays OK, 0 ERROR lines; MLX on the installed
runtime: Qwen3-0.6B safetensors 91.6 cold, 103.4 to 105.6, `qwen3.5:0.8b` 62.5
cold, 109.2, 0 panics; small installer exit 0 in 4 s; 11434 untouched, no
orphan process. G11 Mac mini: the workflow's app and dmg notarized,
`qwen2.5:1.5b` 126.5 to 126.7, `llama3` 31.5 to 31.8, `qwen3.5:2b` 62.4 to
64.0, MLX `qwen3.5:2b-nvfp4` 77.8 to 78.9, speech 7/7; self-update from `.5`,
126.7 to 126.9. G10 on the tag: amd64 86.0 to 86.3 against 85.0 to 85.6,
speech 4/4; arm64 10.9 to 11.3 against 11.0 to 11.4, speech 3/3, the owner's
containers up, no image left on either host. Candidate: not promoted.

**`v0.40.4-xollama.5`** (2026-10-19, re-release, full check; PR #36, merge
`3726e10ee`, image run 39174967989; engine c13 r6 `2610182159001`, index
`b6334984`, vulkan `2610182214001` and macos `2610182214002` new, cuda, cuda12,
sbsa and media r5's files; payload id `335fe3d9…`, new, so Windows takes the
full installer). The engine re-release with Vulkan and Metal native KVarN and
the CPU spin fix, plus `GET /api/xollama/system`. The gate set ran on the pin
(`dfdae9d6a`, STATE_SUMMARY). G2: every hosted leg green; the one `race
(macos-latest)` failure was upstream's `TestLoadedModelLookupConcurrent`, about
5 % on upstream v0.40.4 too (bug-290), and passed on its rerun. G12: 8 files
match, the amd64 binary names the version, the tag's image equals `:dev` on
Docker Hub (`e88452a7…`) and GHCR (`9bf0887b…`), `:latest` unmoved. G9
eleven2go: `xOllamaSetup.exe` over `0.40.4-xollama.4` exit 0 in 30 s; 3090
124.4 to 125.3 tok/s, 9070 XT 102.9 to 103.4, iGPU 5.0 (G8's 4.8 to 4.9 not
reproduced), displays OK, 0 ERROR lines; the same release's
`xOllamaUpdate.exe` over it exit 0 in 4 s, version unchanged, new server;
11434 untouched. G11 Mac mini: the workflow's app and dmg notarized and
stapled, "metal: abi ggml bac5050ddc8c matches this engine"; qwen2.5:1.5b 128.3
to 128.6, llama3 32.0 to 32.2, qwen3.5:2b 63.8 to 64.1; speech 7/7, 0 crash
lines; self-update from `.4` verified and applied on a hidden start, 127.6.
G10 amd64: opencoti 85.5 to 85.9, llama.cpp 85.4 to 85.8, speech 4/4, 0 crash
lines. G10 arm64 (Pi 5, 46 to 72 °C): opencoti 9.9 to 10.4, llama.cpp 10.8 to
11.2, speech 3/3, 0 crash lines, the owner's containers up; both hosts left
without the image. Promoted 07:17 (owner 2026-10-18 23:40, "start the
measurement if gates are passing rc and if all check again release"; 06:46
"watch the run and do the full check"), Discord announced (39203731533); the
image run on the tag after promotion (39203756458) moved `:latest` on Docker Hub
(`e559d304…`) and GHCR (`ccf0c823…`).

**`v0.40.4-xollama.4`** (2026-10-17, re-release, full check; PR #35, merge
`277a5893f`, release run 39032399058; engine c13 r5 `2610170942001`, index
`62db143f`, engine-only, every library r4's; payload id `74e96761…`, new, so
Windows takes the full installer). The engine re-release with notices contract
v3 and the copy bar (bug-4115), the S2 default wording and the bug-4112/4113
fixes; xOllama passes v3 through (`7c850b526`, `005345597`). The gate set ran
on the pin (`8d542c231`, STATE_SUMMARY), plus the bug-4108 A/B (r4 and r5 0
leaks in 48) and a v3 end-to-end check through both engine routes. G12: 8
files match; both Linux binaries name the version (amd64 here, arm64 on the
Pi). G9 eleven2go: `xOllamaSetup.exe` over `0.40.4-xollama.3` exit 0 in 30 s
(the owner chose "Run now" during their session, then stopped it and had me
unload their model); `generation_notice_v3` and `_copy_bar` listed; 3090 124.6
to 125.1 tok/s, 9070 XT 103.1 to 103.3, iGPU 5.1, displays OK; the same
release's `xOllamaUpdate.exe` over it exit 0, version unchanged, new server;
11434 untouched. G11 Mac mini: the workflow's app and dmg notarized;
qwen2.5:1.5b 127.4 to 127.7, llama3 31.0 to 31.2, qwen3.5:2b 60.9 to 62.1;
speech 7/7; self-update from `.3`, 124.6 to 125.6. G10 amd64: opencoti 85.8 to
86.2, llama.cpp 85.5 to 85.8, speech 4/4, 0 crash lines. G10 arm64 (Pi 5):
opencoti 10.0 to 11.1, llama.cpp 10.9 to 11.1, speech 3/3, 0 crash lines, the
owner's containers up, the gate's image removed. Promoted 15:16 (owner 09:17,
"release .4 and promote when the images pass"), Discord announced; the image
run on the tag after promotion (39035871946) moved `:latest` on Docker Hub
(`1f455360…`) and GHCR (`2ca2cff8…`).

**`v0.40.4-xollama.3`** (2026-10-16, re-release, full check; PR #34, merge
`3421440ad`, release run 38945617558; engine c13 r4 `2610161700001`, index
`326b49eb`, engine-only, every library r3's; payload id `7a1f2949…`, new, so
Windows takes the full installer). The engine re-release for bug-4108 (Gemma 4
placeholder tokens beside notices); the gate set ran on the pin (`059e216ff`,
STATE_SUMMARY), plus a Gemma 4 A4B notices A/B through xOllama: r3 4 of 48
answers leaked past the hide span, r4 none. G12: 8 files match; both Linux
binaries name the version (amd64 here, arm64 on the Pi). G9 eleven2go:
`xOllamaSetup.exe` over `0.40.4-xollama.2` exit 0 in 30 s (the owner chose to install during their
own session on 22434); 3090 124.5 to 124.9 tok/s, 9070 XT 102.8 to
103.3, iGPU 5.0, displays OK; 11434 untouched. G11 Mac mini: the workflow's app
and dmg notarized; qwen2.5:1.5b 126.0 to 128.0, llama3 30.7 to 30.9,
qwen3.5:2b 60.0 to 62.2; speech 7/7; self-update from `.2`, 124.8 to 125.4. G10
amd64: opencoti 85.9 to 86.2, llama.cpp 85.4 to 85.9, speech 4/4, 0 crash
lines. G10 arm64 (Pi 5): opencoti 11.0 to 11.2, llama.cpp 11.0 to 11.1, speech
3/3, 0 crash lines, the owner's containers up. Promoted 20:57 (owner 20:54,
"promote when the images pass"), Discord announced; the image run on the tag
after promotion (38951244762) moved `:latest` on Docker Hub (`a52f5564…`) and
GHCR (`b4bcc863…`).

**`v0.40.4-xollama.2`** (2026-10-16, re-release, full check; PR #33, merge
`ba1455854`, release run 38873411166; engine c13 r3 `2610160746001`, index
`7c1fa53f`; payload id `8c467dcc…`, new, so Windows takes the full installer).
Carries notices v2, `num_ctx_hold`, the gemma4 re-opened channel, the batch on
unread memory, the shared-store anchor, the template-swallowed refusal and the
Qwen3.5 tool-path fix; the solidPC gate set ran on the pin (`fbbbcb7bf`,
STATE_SUMMARY). G12: 8 files match; both Linux binaries name the version
(amd64 here, arm64 on the Pi). G9 eleven2go: `xOllamaSetup.exe` over
`0.40.4-xollama.1` exit 0 in 31 s; 3090 124.7 to 125.0 tok/s, 9070 XT 103.0 to
103.4, iGPU 5.1, displays OK; the tray app names the fork's releases endpoint;
11434 untouched. G11 Mac mini: the workflow's app and dmg notarized;
qwen2.5:1.5b 126.8 to 127.8, llama3 30.7 to 31.0, qwen3.5:2b 60.1 to 62.1;
speech 7/7; self-update from `.1`, 126.0 to 126.3. G10 amd64: opencoti 85.7 to
86.1, llama.cpp 85.6 to 85.9, speech 4/4, 0 crash lines. G10 arm64 (Pi 5):
opencoti 8.9 to 10.6, llama.cpp 10.2 to 10.8, speech 3/3, 0 crash lines, the
owner's containers up. The first G10 attempt ran `image-pi.sh` on solidPC by
mistake (it runs on the Pi): it took 22498 from the concurrent amd64 gate and
measured nothing; both were rerun where they belong. Promoted 11:16 (owner
10:11, "promote"), Discord announced; the image run on the tag after promotion
(38879247571) moved `:latest` on Docker Hub (`a8a33f95…`) and GHCR
(`03c5e1d9…`).

**`v0.40.4-xollama.1`** (2026-10-15, re-release, full check; PR #32, merge
`ff9ebd5bb`, release run 38674551088; engine c13 r2 `2610141633001`, payload id
`042f1124…` unchanged, so Windows takes the small updater). Fixes: Whistle on
the CPU, the engine's drafter record in `show`/`ps`, a drafter counted beside
its target. G12: 8 files match. G9 eleven2go: `xOllamaSetup.exe` over
`0.40.4-xollama` exit 0 in 30 s (run twice by mistake, both 0); 3090 124.2 to
124.6 tok/s, 9070 XT 102.7 to 103.3, iGPU 4.8 to 4.9, displays OK; Whistle
`100% CPU`, 528 MB, VRAM 0, the clip exact; `xOllamaUpdate.exe` over it exit 0
in 4 s, 3090 124.4 to 124.8; 11434 untouched. G11 Mac mini: app and dmg
notarized; qwen2.5:1.5b 121.7 to 128.6, llama3 31.3 to 31.5, qwen3.5:2b 60.5
to 62.5; speech 7/7; self-update from `0.40.4-xollama`, 125.4 to 126.3. G10
amd64: opencoti 85.5 to 85.7 warm, llama.cpp 83.7 to 85.5, speech 4/4, 0 crash
lines. G10 arm64 (Pi 5): opencoti 9.4 to 10.3, llama.cpp 10.9 to 11.0, speech
3/3, 0 crash lines, the owner's containers up. Before the cut, on solidPC's
3090 (side server, `/srv/ml/c41/run*.log`): the drafter record attached
(free card), KEPT at 15700 MiB free, DROPPED at 16100 MiB free (`fit_shortfall`,
605 short, 660 freed) and `ps` 15 GB for that load (2.0 GB before the parser
fix). Promoted 06:53, Discord announced; the image run on the tag after
promotion (38683899965) moved `:latest` on Docker Hub (`d12544f5…`) and GHCR
(`7dbccb0b…`).

**`v0.40.4-xollama`** (2026-10-14, the tree of `v0.40.4-rc.1.xollama`, short
check; PR #31, merge `a8924636a`, release run 38622830287, `tree matches`;
payload id `042f1124…` unchanged). G12: 8 files match. G9: the small installer
over the candidate exit 0 in 4 s; 3090 123.6 to 125.2 tok/s. G11, the update
path: the Mac's installed app updated itself from rc.1, 127.0 tok/s. Promoted
22:16, Discord announced. The image run started at publish failed on amd64 (an
HTTP/2 stream error downloading an engine file; arm64 built); the run on the
tag after promotion (38630500350) built both and moved `:latest` on Docker Hub
(`7113fc17…`) and GHCR (`7ab1633a…`). To ship the candidate's tree, `dev`
reverted its rc.1 records commit (`0a488f4ec`) before the cut and took it back
after.

**`v0.40.4-rc.1.xollama`** (2026-10-14, the first build on upstream v0.40.4,
PR #30, merge `12856dc06`, release run 38611998336 after dry run 38603344961,
image run 38614638318; engine c13 `2610141633001`, index `9849186f`; payload
id `042f1124…`; the solidPC gate set, G3 to G6 with G4 on opencoti 7/7, ran on
the pin, `5efd7f573`). G2: every hosted leg passes. G12: 8 files match. G9:
full installer over `0.40.3-xollama.4` exit 0 in 110 s, 3090 124.4 to 124.9,
9070 XT 100.4 cold and 103.0, iGPU 4.9; small installer exit 0 in 4 s, same
version and payload id. G11 on the workflow's app: notarized and stapled,
`qwen2.5:1.5b` 123.1 to 128.7, `llama3` 31.6 to 31.9, `qwen3.5:2b` 61.4 to
63.3, speech 7 clips, 0 crash lines; self-update from `.4`, 126.5 to 127.3.
G10 on the tag: amd64 84.3 to 85.7 against 85.2 to 85.6, speech 4/4; arm64
9.6 to 10.1 against 10.5 to 10.7, speech 3/3. Candidate: not promoted.

**The pin on opencoti's c12 r2** (2026-10-13, index `66f4b48c`, engine
`2610131908001`, r1 + the LFM2 parallel-request fix, libraries unchanged).
LFM2.5 1.2B on the CPU, four slots, four requests in flight, five rounds
(`/srv/ml/xc12/lfm/run.sh`): r1 1 of 20 answered, r2 20 of 20 and the
overlapped answer identical to alone. G3: compat 8/8, `llama3` 77.6 tok/s,
four slots 307.0, overflow 3.2. G4 decision 7/7, chat paths all pass. G6
speech 8/8, video 2/2. G5 council PolyKV 4/4, no-PolyKV and idle pass. G11
engine on the Mac mini: `qwen2.5:1.5b` 126.8 to 127.1, `llama3` 31.6 to
32.1, `qwen3.5:2b` 63.2 to 63.6, speech 7 clips.

**`v0.40.3-xollama.3`** (2026-10-13, re-release, PR #28, merge `fa15026e7`,
run 38422112222, engine c12 `2610130822001`, index `e05a2dab`; the full gate
set ran on the dev snapshot below, whose libraries are the same files). On
the release bytes, G3: compat 8/8, `llama3` 76.8 to 77.7 tok/s, four slots
308.0, overflow 2.75; G4 decision 7/7, chat paths all pass; G6 speech 8/8.
G12: 8 files match. G9: full installer over `.2` exit 0 in 30 s, 3090 124.0
to 124.4, 9070 XT 100.0 to 102.6, iGPU 5.0; small installer exit 0 in 4 s.
G11 on the workflow's app: `qwen2.5:1.5b` 124.2 to 128.5, `llama3` 31.7 to
32.0, `qwen3.5:2b` 64.0 to 64.3, speech 7 clips; self-update from `.2`, 127.7
to 128.1. G10 on the tag: amd64 85.6 to 85.9 against 86.0 to 86.3, speech
4/4; arm64 10.0 to 10.2 against 11.0 to 11.1, speech 3/3. Promoted.

**The pin on opencoti's c12 dev snapshot** (2026-10-13, index `6c2489fa`,
engine `2610130818001`, cuda `2610131352001`, vulkan `2610131352004`, macos
`2610131352005`, cuda12 and sbsa new and unrun, media the c11 files; tree
`fd2af129e`; working directory `/srv/ml/xc12`). Every component but media
moved: G1, G3 to G8, G10, G11. G3: compat 8/8, `llama3` 77.3 to 77.8 tok/s,
four slots 308.8, Gemma 4 right, overflow 3.4. G4: decision 7/7, 0 stock
loads; chat paths all pass. G5: PolyKV 4/4 (5 pools, 0 refusals), no-PolyKV
pass, idle 2/3 (one convened answer ended in tool-call text; the re-runs
pass, 17 to 21 refusals). G6: speech 8/8, both video models 33/33, both image
models 1024x1024; Whistle both tags on the CPU beside the CUDA library. G7,
in a local image (the `.2` image with this engine and binary): Renoir 38.6 to
39.3 tok/s, `/props` `/kv` 200, 0 crash lines; the host's old drivers are
refused with `vk_radv_mesa_le_20` and `vk_amd_driver_le_2.0.154`. G8: 3090
123.9 to 124.8, 9070 XT 100.4 to 103.0 (103.5 after 120 s idle, no dumps),
iGPU 5.0, speech 4/4, Whistle on the CPU, `gpu_process_memory` equal to the
Windows counters on both cards. G10 in the local image: 86.1 to 86.4 against
85.3 to 85.7 on llama.cpp, speech 4/4, 0 crash lines; Pi 5: 9.7 to 9.9
against 10.6 to 10.9, speech 5/5. G11 (`mac-engine.sh`): `qwen2.5:1.5b` 126.4
to 126.9, `llama3` 31.7 to 32.1, `qwen3.5:2b` 63.5 to 63.8, speech 7 clips,
Whistle on Metal. fit16: as c11 r2 (drafter dropped, 53.9 to 55.2 tok/s, 0
OOM). Not run: a published `:dev` image, the Realtime session, a 429
`idle_holders` reader, a Windows spill case.

**The pin on opencoti c11 r2** (2026-10-10, engine `2610101328001`, cuda
`2610100758001`, vulkan `2610100032004`, macos `2610100032005`, sbsa
`2610100758003` new; before `v0.40.1-rc.3.xollama`; working directory
`/srv/ml/xc11/r2`). Every component but media moved, so G1, G3 to G8, G10,
G11. G1: gofmt silent, lint 0, 43 hooks, compat-origin 0 foreign, `go test`
of the packages the change touches ok. G3: compat 8/8, `llama3` 76.7 to 77.6
tok/s, four slots 302.8, Gemma 4 right, overflow 3.73. G4: decision scores as
on c10, 0 stock loads; chat paths all pass. G5: PolyKV 4/4, 5 pools, 0
refusals; no-PolyKV and idle pass. G6: speech 8/8, both video models 33/33.
G8: 3090 123.0 cold, 124.7 to 124.9; 9070 XT 100.2 cold, 102.8, 103.6 after
the idle; engine gone 831 ms after the kill; integrated 5.2; speech 4/4. G10
(engine replaced in `:dev` on the Pi): 10.0 against 10.9 to 11.1, speech 5/5.
G11 (`mac-engine.sh`): `qwen2.5:1.5b` 123.4 to 127.2, `llama3` 30.8 to 31.8,
speech 7/7 answered. The drafter case of bug-260: dropped on both boots, 54.2
to 54.9 tok/s. On `:dev` of `5cd88a68f` (run 38058625153): G7 38.8 to 39.0
tok/s on the integrated GPU through the image, 29/29 layers, polls 200, 0
crash lines; G10 amd64 opencoti 85.4 to 85.8, llama.cpp 85.7 to 86.2, speech
4/4; G10 arm64 10.0 to 10.1 against 11.0, speech 3/3.

**`v0.40.1-rc.2.xollama` and `v0.40.1-xollama`** (2026-10-10, engine c10 r3
unchanged; Go-only delta: the `drafter` and `prune-guard` hooks). G1 to G3
before the candidate (see the entry of 2026-10-09). G9, the update path on
eleven2go: `xOllamaUpdate.exe` rc.1 to rc.2 and rc.2 to the release, exit 0
both times, payload id `10ffa638…` unchanged; 3090 CUDA 123.7 to 123.9 tok/s,
9070 XT Vulkan 103.1, integrated 5.4, 37/37 layers; the release 122.4 and
123.6 on the 3090. G12: 8 files match `sha256sum.txt` on both; the candidate's
image is amd64 + arm64 and `:latest` did not move. **Not covered by a gate
until now:** a drafter at depth on a card the model nearly fills (bug-260,
`docs/features/gemma4-drafter.md`); the check is `/srv/ml/xc10/drafter/fit16.sh`.

**On opencoti c8** (2026-10-05, engine `2610042347001`, the libraries
unchanged; working directory `/srv/ml/xc8`), every engine gate was run again
on the new bytes before candidate 2. G3: compat 8/8, llama3 77.3 tok/s, 4
slots 304, and the overflow model loads, which retired the last known-defect
row. G4: all pass, 0 refusals. G5: see its row. G6: speech 8/8, video 33/33
on both models. G7: 34.7 tok/s, polls 200. G8: RTX 3090 123.3 to 123.5 tok/s,
RX 9070 XT 103.2 warm and clean after the idle, engine gone 830 ms after the
kill, integrated GPU 5.4 to 5.5, speech 4/4. G10 (engine replaced in the rc.1
image on the Pi): 10.0 to 10.2 against 11.1, speech 5/5. G11: 125.0 to 127.9
and 31.5 to 31.7 tok/s, speech 7/7 answered.

**On upstream v0.40.0** (2026-10-07, candidate `v0.40.0-rc.1.xollama`, tree
`457f6ed1b`, still opencoti c9; working directory `/srv/ml/xc9/sync40`, scratch
stores of hard links, since this version writes `manifests-v2` and converted
model copies into the store it serves). G2: 26 checks pass, 12 skipped. G3:
opencoti compat 8/8, llama3 76.6 tok/s, 4 slots 302, overflow 3.8; llama.cpp
b11351 compat 8/8, 78.3, 616, 2.9. G5: the PolyKV tag 4 runs of 4 (5 pools, 0
refusals each, convened 161 to 294 s), the no-PolyKV tag and the idle tag pass
(the idle tag 9 room refusals in its 16k window, answered; earlier runs of that
tag ranged from 0 to several hundred). G9: full installer exit 0 in 38 s over
`.4`, update installer exit 0 in 4 s with a new server; RTX 3090 118.8 cold,
120.9 to 122.3 warm; RX 9070 XT 102.2, 102.4 to 102.5; integrated GPU 5.0;
16 alternating Vulkan loads on the installed server 0 failed; displays `OK`.
G10 (`:dev` of the tree): amd64 opencoti 85.6 to 85.9, llama.cpp 85.9 to 86.0,
speech 4/4; arm64 9.9 to 10.0 against 10.8 to 11.0, speech 3/3. G11 (the
workflow's app): `qwen2.5:1.5b` 128.4, `llama3` 32.1, the MLX model
`qwen3.5:2b-nvfp4` 77.0 on the pinned MLX libraries, speech 7/7 answered. G12 on
the published pre-release (merge `e311046b5`): every checksum OK, payload id
as tested, amd64 and arm64 binaries name the version, the image on both
registries for both architectures, `:dev` moved and `:latest` not; the installed
`.4` app on the Mac mini updated itself to it and served 129.5 tok/s.

**On opencoti c10** (2026-10-07, engine `2610072136001`, the release bytes;
every library the dev snapshot 2 file; working directory `/srv/ml/xc10`, the
same scratch stores). G3: compat 8/8, llama3 77.26 tok/s, 4 slots 299.7,
overflow 3.27 (the axis spans 3.13 to 4.01 on two engines back to back:
noise). G4: all chat paths pass, 0 refusals; `/v1/systemone` nimble and
clef-flash both on opencoti (stock loads 0). G5: the PolyKV tag 4 runs of 4,
5 pools and 0 refusals each (convened 156 to 172 s); the no-PolyKV tag PASS
(219 / 303 s). G6: speech 8/8 with a root-owned `/tmp/audiocpp-gguf` put there
first (bug-3955), video 33/33 frames on Wan2.1 and Wan2.2. G7: **solidPC's
Renoir iGPU is refused by the engine since c10** (RADV 20.3.5 and amdgpu-pro
2.0.154, "loses the device or crashes inside the driver"): the gate now checks
that a refused device is not placed on (`discover/opencoti_refused.go`) and the
load runs elsewhere; Vulkan throughput is measured by G8 on the RX 9070 XT. G8:
RTX 3090 123.3 to 123.8 tok/s; RX 9070 XT 100.4 cold, 102.9 to 103.0 warm,
103.6 after 120 s idle, polls 200, engine gone 1047 ms after the kill;
integrated GPU 5.1; speech 4/4; bug-3954 at the engine (both cards on Vulkan,
`-ts 1,1`, `scripts/gates/windows-twogpu-engine.ps1`): fresh and after a
request identical, where the c10-dev 1 engine differs from token 196. G11 (dev
build, release engine): `qwen2.5:1.5b` 129.2 to 129.6, `llama3` 32.1 to 32.4,
speech 7/7 answered; Clef 27B on Metal (bug 0.942, image red 0.994). G10 (`:dev` of `e8d56490e`, run 37690699916): amd64 opencoti 85.2 to 85.6,
llama.cpp 85.7 to 86.4, speech 4/4 (one Warn, "free-memory refresh found
nothing", during the speech phase: transient, not a crash); arm64 on the Pi
with the rebuilt CPU runtime 9.8 to 9.9 against 10.8 to 10.9, speech 3/3.

**On upstream v0.40.1 and opencoti c10 r3** (2026-10-09, engine
`2610090401001` = the c10 release engine + 0594/0595, every library c10's
file; tree `8d6f3fb76` + the pin, then the council fix; working directory
`/srv/ml/xc10/r3`, the same scratch stores). G1: gofmt silent, lint 0, 41
hooks, compat-origin 0 foreign; `go test ./...` fails only in the MLX
packages, on this host's environment (bug-256: with `LD_LIBRARY_PATH` at the
local MLX they pass but upstream's Metal-only
`TestSetWiredLimitRejectsOversizeWithoutChangingLimit`). Security check:
govulncheck found 4 reachable `x/net` advisories, fixed by `x/net` 0.60.0 (0
reachable after); Dependabot 99, none on a fork line. G3: compat 8/8, llama3
77.47 tok/s, 4 slots 301.3, overflow 3.75; gemma4 tool call and thinking. G4:
all chat paths pass, 0 refusals; `/v1/systemone` scores identical to c10 r1 to
the digit. G5 before the fix: the PolyKV tag and the idle tag each failed one
second turn on the `continue` route, repeating the first answer (bug-255);
after it, all six runs PASS (the PolyKV tag 4 of 4, 5 pools and 0 refusals
each), `continue` taken 4 times and right each time. G6: speech 8/8, video
33/33 on Wan2.1 and Wan2.2. G7: the Renoir iGPU refused, the load on the CPU
(36 tok/s), never on the refused GPU. G8 (side server, kill test with the
model on the RTX 3090, never on the RX 9070 XT): 3090 123.4 to 124.1 tok/s;
9070 XT 98.7 cold, 102.3 to 102.5 warm, 103.2 after 120 s idle, polls 200,
card `OK`, no dump; engine gone 1071 ms after the kill; integrated GPU 5.0,
37/37 layers; speech 4/4. On the candidate `v0.40.1-rc.1.xollama` (merge
`49677a133`, payload id `10ffa638…`): G2 20 pass, 4 skipping, the 4 native
legs without a runner cancelled. G9: the full installer over `.1` exits 0 in
98 s (the new MLX fetched, `MLX_ID` `31c743bd…`), and the small one over it
exits 0 in 4 s. On the installed server: 3090 123.4 to 123.9, 9070 XT 102.6 to
103.2, iGPU 5.2. G10: amd64 opencoti 85.4 to 85.9, llama.cpp 85.8 to 86.0,
speech 4/4; arm64 9.9 to 10.3 against 11.0, speech 3/3. G11 (the workflow's
app): `qwen2.5:1.5b` 127.8 to 128.4, `llama3` 32.1 to 32.3, speech 7/7. G12:
every checksum OK, both binaries and both image architectures right.

**Before `v0.40.1-rc.2.xollama`** (2026-10-09, tree `85de6b296`: the drafter
settings and the prune guard over rc.1; engine and pins unchanged; working
directory `/srv/ml/xc10/drafter`). The change touches `llm/` (one launch
argument, only for a model that turned drafting off), `server/`, `manifest/`
and `cmd/`, so G1, G3, G4 and, on the candidate, G2 and G12. G1: gofmt silent,
lint 0, 43 hooks, compat-origin 0 foreign, `go test ./...` 70 packages ok and
the one upstream Metal-only MLX test failing as before. Security check: no
delta (Dependabot 99, govulncheck 0 reachable). G3 on a quiet host (load 5 to
7 from other tenants): opencoti compat 8/8, llama3 76.52 tok/s, 4 slots 289.8,
overflow 3.35; llama.cpp compat 8/8, 78.61, 618.2, 2.38. The four-slot figure
on opencoti is 3.8 % under the morning's 301.3 with the host not idle, and the
stock control did not move down, so it is read as noise, not carried forward
as a new baseline. A first run of the same axes gave 70.6 on stock and 76.2 on
opencoti while a container (`byparr`) held the load average near 80; those
numbers are discarded. G4: every chat path passes, 0 refusals. The drafter
itself, live as `ollama` (`live1.out` to `live4.out`): fetch from the hub,
attach, replace, detach, six rewrites with the weights intact, 0 foreign
files; tok/s in `docs/features/gemma4-drafter.md`. G8 was not run before the
candidate: eleven2go was held by opencoti's c11 gates; the Windows check is
the candidate's install (G9 steps) once the host is free.

**`v0.40.0-rc.2.xollama`** (2026-10-08, PR #14, release run 37698039727,
image run 37699889866, payload id `d413785f…`). G9 on eleven2go over the
installed rc.1: `xOllamaSetup.exe` exit 0 in 31 s, the MLX runtime already
there under the pinned `MLX_ID` `c0ea38f2…` kept across the install (2,642
files, 1,969 MB; the download itself ran in the release job, `/MLX=always`,
1,338 MB, `MLX_ID` checked); version, `PAYLOAD_ID`, 22434 and `/api/xollama`
right; five 512-token runs of `qwen3:8b` each: RTX 3090 123.0 cold, 123.3 to
123.5 warm; RX 9070 XT 100.3 cold, 102.9 to 103.0 warm; integrated 5.0;
displays `OK`; ollama on 11434 untouched. `xOllamaUpdate.exe` over it exit 0
in 4 s, a new server pid, version, `PAYLOAD_ID` and `MLX_ID` unchanged, 121.9
tok/s after. One Warn before the integrated GPU's load ("free-memory refresh
found nothing", Vulkan; the load placed right), as in G10. G12: every
`sha256sum.txt` line OK (the Windows installers hashed on eleven2go), amd64
and arm64 (on the Pi) name the version; the image is amd64 and arm64 on
Docker Hub and GHCR, `:dev` moved to it, `:latest` did not.

**`v0.40.0-xollama`** (2026-10-08, PR #15 from rc.2's tree, `tree matches`,
merge `4e4534103`, release run 37701523918): every `sha256sum.txt` line OK,
payload id `d413785f…` (the candidate's), amd64 names the version. Short check
on eleven2go: `xOllamaUpdate.exe` over rc.2 exit 0 in 4 s; version,
`PAYLOAD_ID`, `MLX_ID`, a new server on 22434 and `/api/xollama` right; RTX
3090 123.1 and 123.6 tok/s over 512 tokens; ollama on 11434 untouched.
Promoted 2026-10-08 (Discord announce run succeeded).

**`v0.40.0-xollama.1`** (2026-10-08, re-release, PR #16, merge `4d695c111`,
release run 37731569137, image run 37732870439; payload id `d413785f…`,
unchanged). G1 on `73d226dd3` clean; G2 4 pass, 4 skipping. G9 on eleven2go
(rebooted): `xOllamaUpdate.exe` over the installed `v0.40.0-xollama` exit 0 in
120 s, of which the new MLX runtime (`ollama-windows-amd64-mlx-reldir.zip`,
1,338 MB, `MLX_ID` `b715921b…`, 2,642 files) about 115 s; `xOllamaSetup.exe`
over it exit 0 in 28 s, MLX kept; version, `PAYLOAD_ID`, 22434,
`/api/xollama` right; RTX 3090 123.1 cold, 123.3 to 123.5 warm; RX 9070 XT
102.7 cold, 102.9 to 103.0 warm; integrated 5.7; displays `OK`; ollama on
11434 untouched; no refresh Warn: 17 refreshes, CUDA and Vulkan side by side
in 1.3 / 1.5 s each, none failed (bug-249); `qwen3.5:0.8b` on MLX on the
installed server 66.7 / 67.8 tok/s with no cuDNN installed. G11 on the
release's own app: codesign and notarization OK, no `llama-server` or
`llama-quantize` in the bundle, `qwen2.5:1.5b` 127.3 to 129.6 and `llama3`
32.3 to 32.5 tok/s over 512 tokens, speech 7 of 7, every load on opencoti
through Metal, `XOLLAMA_ENGINE=llamacpp` refused with the reason. G12: every
checksum OK, amd64 and arm64 (Pi) name the version, image amd64+arm64 on both
registries, `:dev` moved. Promoted 2026-10-08, Discord announced.

### G1. Repository checks

- **Where:** solidPC, the tree.
- **Steps:** `gofmt -l .` · `go build -o xollama .` ·
  `go test -count=1 ./server/... ./llm/... ./types/... ./internal/council/... ./cmd/... ./discover/... ./model/... ./thinking/...`
  · `golangci-lint run` · `scripts/check-hooks.sh` ·
  `scripts/check-compat-origin.sh origin/main..HEAD` (after `git fetch fork`
  and `git fetch upstream`).
- **Expected:** nothing from `gofmt`, every package `ok`, `0 issues`, every
  hook with a Registry row, `0 not from the fork or upstream`.
- **Baseline:** all so; 35 hooks. Known noise: `go test ./...` fails in `mlx`,
  `mlxrunner` and `mlxrunner/sample` on solidPC (no MLX runtime there), and
  `TestTheCLIFallsBackToTheStockPortOnlyForAnXollama` fails when another
  service holds port 8191.
- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** build ok, `go test ./model/... ./llm/... ./server/...` ok, `golangci-lint` (model, llm) 0 issues, `check-hooks.sh` 90 hooks each with a Registry row, gitleaks 0 leaks; the eight pin files sha256-checked against index `42802f50`.
- **Before (`v0.40.25-xollama.2`, PR #104, head `a13e7a8d7`, dry-run runs 51660650662 (`bfe52791d`) and 51663687334, merge `7a929fd48` (tree = the head's), release runs 51669439532 (hosted macos not acquired, cancelled) and 51673013251 (`macos=local`: the Mac mini's build), payload `b6832666` (= `.1`'s), 2026-12-24, opencoti c14 r35):** repository checks: `go test ./server/... ./llm/...` ok, `golangci-lint` 0 issues, `check-hooks.sh` 90 hooks each with a Registry row, gitleaks 0 leaks; `TestHostPressureLeavesTheMappingToOpencoti` mutation-checked.
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** gofmt clean, build, every package ok (`server`, `llm`, `types`, `council`, `cmd`, `discover`, `model`, `thinking`, `app/updater`, `internal/xarchive`, `api`, `manifest`), `golangci-lint run` 0 issues, 87 hooks each with a Registry row, `check-compat-origin` 0 commits from elsewhere, `check-engine-archs` unchanged; run again on `b25b6a3c7` after the two fixes.
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** gofmt clean, build, vet, `go test ./...` 97 packages ok, `-race` on `server`, `llm`, `model/...` ok, `golangci-lint run` 0 issues, `check-hooks` 85 hooks with Registry rows, `check-compat-origin` 12 commits 0 not from the fork or upstream, `check-engine-archs` 3 architectures routed and no new decision type (on the sync tree `46a0ac8bc`).
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** go vet clean; `go test ./...` green except the MLX packages, which on solidPC found a partial local `build/lib/ollama/mlx_cuda_v13` (12-11 MLX, no nvrtc beside it) and panicked on `libnvrtc-builtins.so.13.0`; rerun as test binaries against the release payload's MLX: `mlxrunner/cache`, `model`, `sample` pass, `mlxrunner` 5 of 6 runs (the first failure not captured), `mlx` fails one test, `TestIndexedBlockScaledDotProductAttentionMatchesGraph` ("cudaGraphInstantiate ... too many resources requested for launch" on the 3090), the same on the pre-bump MLX: upstream's, not this release's; golangci-lint 0 issues; check-hooks 84; check-engine-archs routes `bienenelfe1` and `cohere_asr_v2`.
- **Before (`v0.40.22-xollama.3`, PR #94, head `e53add5e0`, dry-run run 49561273402, merge `6cf4d6ee3` (tree = the head's), release run 49632207760, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** gofmt clean, build, every package ok, `golangci-lint run` 0 issues, compat-origin 0 commits, on `ebb5fc357` (the head adds only records).
- **Before (`v0.40.22-xollama.2`, PR #93, head `6a5e6f1b6`, dry-run run 49416449521, merge `1b057fa1c` (tree = the head's), release run 49426962693, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** gofmt clean, build, every package ok (`./runners/...` added), `golangci-lint run` 0 issues, 82 hooks, compat-origin 0 commits, on `6a5e6f1b6`.
- **Before (`v0.40.22-xollama.1`, PR #92, head `ae3a2e0a1`, dry-run run 49246974721, merge `28a80655c` (tree = the head's), release run 49340238719, payload `9f3dbb8e` (unchanged), 2026-12-14, c14 r30 unchanged, llama.cpp b13085):** gofmt clean, build, every package ok, `golangci-lint run` 0 issues, 82 hooks, compat-origin 0 commits, on `1c2ac9df7` and again on `ae3a2e0a1`.
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** gofmt clean, `golangci-lint run` clean on the sync head; the bug-406 fix's runner tests and `-race` pass locally; the hosted legs are G2's.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** gofmt clean, build ok, `check-hooks.sh` 77 hooks, compat-origin 0 commits, golangci-lint 0 issues; `go test ./...` passes except the MLX packages' known local nvrtc panic. govulncheck found GO-2026-7052 (x/net), fixed by v0.64.0 before the PR.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973):** gofmt clean, build ok, `check-hooks.sh` 76 hooks, compat-origin 0 commits, golangci-lint 0 issues; `go test ./...` passes except the MLX packages' known local `libnvrtc-builtins.so.13.0` panic (no MLX path in this release); govulncheck 0, Dependabot 131 (two new dev-scope `tar` alerts in the upstream UI lockfile).
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28, llama.cpp b12973):** the full local gate on `c58b08205` (gofmt, build, 76 hooks each with a Registry row, compat-origin 0 commits, archs unchanged, lint 0 issues, tests: only the known local MLX nvrtc panic `TestGELUCompiledMatchesEager`, `libnvrtc-builtins.so.13.0` missing on solidPC, no MLX path changed); after the pin move (`5ae408dc7`, pin text and docs only) `go test ./llm/engine/...` ok.
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973):** gofmt clean, build ok, every package ok, lint 0, 71 hooks reconciled, compat-origin 0 commits touching the llama.cpp inputs, `check-engine-archs.sh` unchanged at b12973.
- **Before (head `19428fa0b`, 2026-12-05, c14 r25 pin):** gofmt clean, build ok, tests ok, lint 0, 71 hooks reconciled, compat-origin 15 commits with 0 from elsewhere, `check-engine-archs.sh` all rows routed.
- **Before (head `657a6df5c`, 2026-12-05, upstream v0.40.21, llama.cpp b12973):** gofmt clean, build ok, 10 packages ok, lint 0, 71 hooks reconciled, compat-origin 15 commits with 0 from elsewhere, `check-engine-archs.sh` all five new b12973 architectures routed.
- **Before (`v0.40.19-xollama.2`, tree `e486438e2`, 2026-12-04; full on `1430283ab`, the r23 pin, which differs only in the pin files and records):** `gofmt` nothing, build, 17 packages `ok`, lint 0 issues, 71 hooks each with a Registry row, `check-compat-origin` 0 commits touch the llama.cpp inputs, `check-engine-archs` unchanged at b12734; on `e486438e2` `gofmt`, build and `./llm/... ./server/...` `ok`. Security: Dependabot 114 (the new `seroval` / `tar` alerts are upstream's UI lockfile), govulncheck 0 reachable.
- **Before (`v0.40.19-xollama.1`, tree `e1680474d`, 2026-11-30; first on `b8af09367`):** `gofmt` nothing, build, 20 packages `ok`, lint 0 issues (two gofumpt fixes on the first tree, bug-370), 71 hooks each with a Registry row, `check-compat-origin` 0 commits touch the llama.cpp inputs. Security: Dependabot 112 (no delta), govulncheck 0 reachable.
- **Before (`v0.40.19-rc.2.xollama`, tree `1496b0814`, 2026-11-28):** `gofmt` nothing, build, every package `ok`, lint 0 issues, 71 hooks each with a Registry row, `check-compat-origin` 0 commits in `origin/main..HEAD` touch the llama.cpp inputs.
- **Before (`v0.40.19-rc.1.xollama`, tree `55ed03770`, 2026-11-28):** `gofmt` nothing, build, every package `ok` (server, llm, types, council, cmd, discover, model, thinking, api, envconfig, ...), lint 0 issues, 71 hooks each with a Registry row, `check-compat-origin` 27 commits touching the llama.cpp inputs, 0 from outside the fork or upstream. Security: Dependabot 112 (no delta), govulncheck 0 reachable.
- **Before (`v0.40.17-xollama.2`, tree of `efd6e47c0` plus records, 2026-11-24):** `gofmt` nothing, build, every package `ok` (server, llm, types, council, cmd, discover, model, thinking, api with `TestDefaultOptionsSamplingMatchesLlamaCpp`, auth, envconfig, openai, anthropic, middleware), `0 issues`, 67 hooks, `0 commit(s) in origin/main..HEAD touch the llama.cpp inputs; 0 not from the fork or upstream`. Security check: Dependabot 112 (no delta), govulncheck 0 reachable.
- **Before (`v0.40.17-xollama.1`, tree `ebfab3cb4`, 2026-11-22; the dry-run head `0b80d81bc` adds only records):** `gofmt` nothing, build, every package `ok` (server, llm, types, council, cmd, discover, model, thinking, auth, api, envconfig), `0 issues`, 67 hooks, `0 commit(s) in origin/main..HEAD touch the llama.cpp inputs; 0 not from the fork or upstream`. Security check: Dependabot 112 (no delta), govulncheck 0 reachable.
- **Before (`v0.40.17-rc.1.xollama` first dry-run draft, run 44954357653, head `01caf80be`, payload `1690dc3a`, 2026-11-21; the fix `bb1301f55` again on 2026-11-22):** `gofmt` nothing, build, every package `ok`, `0 issues`, 65 hooks (66 with `engine-device-names`), `18 commit(s) … 0 not from the fork or upstream`.

### G2. Hosted CI on the release PR

- **Where:** GitHub, the PR `dev` into `main`.
- **Steps:** after every push, `gh pr checks <N> -R mann1x/xollama`, read all
  of it.
- **Expected:** every check `pass` or `skipping`; none failed, none pending.
- **Baseline:** PR #5 at `4db0bcedb`: 23 pass, 12 skipping, none failed (the Windows and macOS test legs included).
- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** 23 pass, 13 skipping; `test (macos-latest)` and `race (macos-latest)` were cancelled unstarted twice (no hosted macOS runner) and run on the Mac mini at `d99ff81` with the workflow's package selection (`.github/scripts/test_scope.py`): `go test -bench=. -benchtime=1x` 66 of 66 packages ok, `go test -race` 66 of 66 ok.
- **Before (`v0.40.25-xollama.2`, PR #104, head `a13e7a8d7`, dry-run runs 51660650662 (`bfe52791d`) and 51663687334, merge `7a929fd48` (tree = the head's), release runs 51669439532 (hosted macos not acquired, cancelled) and 51673013251 (`macos=local`: the Mac mini's build), payload `b6832666` (= `.1`'s), 2026-12-24, opencoti c14 r35):** 23 pass, 6 skipped (the usual set), Windows legs included.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** PR #101: 24 pass, 13 skipping (the Windows legs included).
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** every check green on the head (23 pass, 5 skipping). The first dry run found the elevated step's `Get-FileHash` hidden by PowerShell 7's `PSModulePath` (service not installed on the runner); fixed in `f9681c3f4`, the next dry run's installer step logged the service installed and started (`34bb9fc1`).
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** PR #97: 17 pass, 13 skipping, 0 failed; PR #98: 4 pass, 5 skipping.
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** PR #95: 24 pass, 13 skipping (upstream-only legs), 0 fail; compat-origin green on every push. Hosted macOS needed three attempts on the dry run (runner capacity, not acquired).
- **Before (`v0.40.22-xollama.3`, PR #94, head `e53add5e0`, dry-run run 49561273402, merge `6cf4d6ee3` (tree = the head's), release run 49632207760, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** 23 pass, 6 skipping on `e53add5e0`; the macOS legs of `test.yaml` and the dry run's `macos` job were cancelled with 0 steps (no hosted runner acquired) and passed on a re-run of the failed jobs.
- **Before (`v0.40.22-xollama.2`, PR #93, head `6a5e6f1b6`, dry-run run 49416449521, merge `1b057fa1c` (tree = the head's), release run 49426962693, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** every leg green; `test (macos-latest)` was cancelled after 15 min with no runner assigned (no step ran) and passed on re-run.
- **Before (`v0.40.22-xollama.1`, PR #92, head `ae3a2e0a1`, dry-run run 49246974721, merge `28a80655c` (tree = the head's), release run 49340238719, payload `9f3dbb8e` (unchanged), 2026-12-14, c14 r30 unchanged, llama.cpp b13085):** PR #92: 13 checks pass, 7 skipped. `race (macos-latest)` failed once in upstream's `mlx/mlxthread/mlxthreadtest` (a subprocess timeout, no fork code) and passed on the re-run. The first dispatch of the dry run was cancelled by the `xollama-release-<pr>` concurrency group when the PR's own events queued behind it; the re-dispatch 49246974721 succeeded.
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** PR #90: 24 checks pass, 13 skipped, on dry run 49083080773. The first dry run's hosted macOS `test` and `race` legs failed on `TestABuiltinsBackendsAreNotSwitchedYet` (it modified the `llamacpp` built-in, which macOS does not list; bug-406); the test-only fix `7e52b4d20` left the payload id and `go version -m` build info unchanged, so the other gates stand. The final's PR #91 check printed `tree matches v0.40.22-rc.1.xollama`.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** test run 48824232085 green after one re-run of `test (macos-latest)`, cancelled for hosted macOS capacity; compat-origin, gitleaks and the release check green; every workflow on the head checked before the merge.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973):** test run 48665417509 green after one re-run of `race (macos-latest)`, cancelled for hosted macOS capacity; compat-origin, gitleaks and the release check green; every workflow on the head checked before the merge.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28, llama.cpp b12973):** test run 48411427464 green after one re-run of two legs that never ran: `test (macos-latest)` was not acquired by a hosted runner in 15 minutes (GitHub capacity) and the MLX CUDA 13 leg failed downloading Go (`curl: (92) HTTP/2 stream ... INTERNAL_ERROR`). The re-run came after the merge: the release was merged on the release workflow's green alone, which this gate's always-run rule does not allow (`.wolf/cerebrum.md`, 2026-12-10).
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973):** 13 pass, 7 skipping, 0 failing.
- **Before (PR #81, head `19428fa0b`, 2026-12-05):** 13 pass, 7 skipping, 0 failing.
- **Before (PR #80, head `657a6df5c`, 2026-12-05):** 25 pass, 12 skipping, 0 failing.
- **Before (`v0.40.19-xollama.2`, PR #79, head `e486438e2`, 2026-12-04):** 13 pass, 7 skipping, none failed or pending.
- **Before (`v0.40.19-xollama.1`, PR #78, head `e1680474d`, 2026-11-30):** 13 pass, 7 skipping, none failed or pending.
- **Before (`v0.40.19-rc.2.xollama`, PR #76, head `1496b0814`, 2026-11-28):** 13 pass, 7 skipping, none failed or pending.
- **Before (`v0.40.19-rc.1.xollama`, PR #75, head `55ed03770`, 2026-11-28):** 25 pass, 13 skipping, none failed or pending.
- **Before (`v0.40.17-xollama.2`, PR #73, head `f83738ea3`, 2026-11-24):** 13 pass, 7 skipping, none failed or pending; the native legs skip (no native path moved).
- **Before (`v0.40.17-xollama.1`, PR #72, head `0b80d81bc`, 2026-11-22):** 13 pass, 7 skipping, none failed or pending: `test` on ubuntu, macos and windows, `race` on ubuntu and macos, `patches` on both, `go_mod_tidy`, `scan`, `changes`, both `check`s, `plan`; the native legs skip because `changes` found no native path (none moved).
- **Before (`v0.40.17-rc.1.xollama` second dry-run draft, run 44959497546, head `bb1301f55`, payload `1690dc3a`, 2026-11-22, PR #69):** 24 pass, 13 skipping, `test-install` fails on both runners (Linux: the Latest release `.2` has no tarballs, 404; macOS cancelled with it). Expected until a release carrying the Linux tarballs is Latest; the verify step now names `xollama` (`install-check` workflow hook). `install.sh` against the draft's own tarballs instead: amd64 in a clean `ubuntu:24.04` on solidPC (3090 load on opencoti, before the dry run) and arm64 on dietpi5 (256 tokens on opencoti CPU, 9.5 tok/s, shipped helper 0755 dated 2000-01-01). After `v0.40.17-xollama` became Latest, `test-install` re-run (44968100429): ubuntu and macOS pass.

### G3. Engine measurement, opencoti against stock llama.cpp

- **Where:** solidPC, RTX 3090, as `ollama`.
- **Steps:** `scripts/gates/engine-ab.sh` (it runs
  `scripts/phase2-engine-ab.py --engine opencoti --axis all` on the staged
  engine), then the same with `--engine llamacpp` and no `--artifact`. This is
  also the "off means off" control: `XOLLAMA_ENGINE=llamacpp` must load and
  answer the same models.
- **Expected:** compat 8 of 8 on both; tok/s within noise of the baseline.
- **Baseline:** opencoti: compat 8/8, llama3 77.4 tok/s, 4 slots 301 tok/s in
  aggregate, a 70B model that overflows the card 3.1 tok/s. llama.cpp:
  compat 8/8, llama3 78.5 tok/s, 4 slots 591 tok/s in aggregate, the
  overflow model 2.9 tok/s. The four-slot gap is known, not new: stock
  llama.cpp gave 620 tok/s on 2026-09-21 and opencoti 144 before this engine
  line. The throughput axis generates about 45 tokens after a 4.7k-token
  prompt; it is a comparison between engines on one script, not a tok/s to
  quote.

- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** compat 8/8 both engines; opencoti llama3 76.30 (76.2-77.3), 4 slots 717.4, overflow 4.26; stock 80.84 / 613.1 / 2.46; Gemma 4 axis: tool call made, thinking separated, no leaked channel. Below r38's gate run (78.18 / 733.7) with stock lower too (636.1 to 613.1, 3.01 to 2.46: the host was busy with the spool cleanup), so r38 and r39 were run again alternating in one sitting: throughput 78.75 / 78.86 (r39) vs 78.37 / 78.65 (r38), 4 slots 729.6 / 730.8 vs 730.1 / 732.3: no regression.
- **Before (`v0.40.25-xollama.2`, PR #104, head `a13e7a8d7`, dry-run runs 51660650662 (`bfe52791d`) and 51663687334, merge `7a929fd48` (tree = the head's), release runs 51669439532 (hosted macos not acquired, cancelled) and 51673013251 (`macos=local`: the Mac mini's build), payload `b6832666` (= `.1`'s), 2026-12-24, opencoti c14 r35):** opencoti 8/8 on the dev tree (solidPC 3090, `linux-all.sh` with `GATES="G3 G4"`, payload from the `.1` image), `llama3` 79.0 median, prompt 4225, 4 slots 731.5 aggregate, overflow 4.71; stock b13494 8/8, `llama3` 80.3, 4 slots 618.6, overflow 3.11. No regression against `.1`.
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** opencoti 8/8 on the pinned r35 (solidPC 3090, `linux-all.sh`), `llama3` 78.08 / 78.37 / 78.15 tok/s, prompt 4197 to 4236, 4 slots 728.7 aggregate (r34 720.2); overflow (70B Q3_K_S, 57.3 % in VRAM) read 3.14 once, re-measured alternating with r34 on one host, 256 tokens: r35 4.45 to 4.54, r34 3.39 to 4.37, both `mmap = true, direct_io = false`. Stock b13494 unchanged, not re-run.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** the draft's Linux payload (b13494 runtime), solidPC 3090 as `ollama`: opencoti r32 compat 8/8, `llama3` 78.7 to 78.9 tok/s, four slots 688.6 aggregate, 70B overflow 4.34 (57%); stock b13494 compat 8/8, 79.6 to 80.3, 618.8, 3.04; Gemma 4 tool call and thinking clean on both.
- **Before (`v0.40.24-xollama.2`, PR #100, head `df81be830`, dry-run run 50572282603, merge `5068d2e36` (tree = the head's), release run 50589328625, payload `57e180c6`, 2026-12-20, opencoti c14 r32 (engine 2612200122001, cuda/cuda12/sbsa rebuilt, ABI `2e90213d` unchanged; vulkan, macos, media, membw r31's bytes), llama.cpp b13448):** reduced to the hotfix's scope: solidPC 3090 through xOllama, the Kali RTX 3070 shape (Qwen4-27B-A3B IQ4_XS, K q8_0 / V kvarn3, `num_ctx` 128000, auto MTP, a ballast holding 7249 MiB free, an 17.5k-token prompt twice): 256 + 168 tokens at 30.0 / 28.1 tok/s, drafter attached, 0 crash lines (r31 aborts, bug-4554). The KV precision tail (`--kv-tail-tokens 256 --kv-tail-type f16` from the model setting): `served` on kvarn and plain q4_0/q8_0, declined by name on f16 and Qwen4's hybrid q4_0; `qwen2.5:1.5b` with a q4_0 cache writes garbage on r31, r32 and stock b9700 alike (the model's). The opencoti-vs-stock table was not re-run (no launch path moved).
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** solidPC 3090 (`linux-all.sh`, ROOTFS assembled from the tree): opencoti r31 compat 8/8, `llama3` 78.7 tok/s, four slots 690.5 aggregate (r30: about 300), 70B overflow 4.62 tok/s (57% on the card); stock b13448 8/8, 79.9, 620.2, 2.79.
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** the tree's binary on a payload assembled by `docker-assemble.sh` (b13448 runtime, engine 2612111329001), 3090 as `ollama`, `solidpc/gpu0` perf claim: opencoti compat 8/8, `llama3` 78.12 tok/s, four slots 680.7, overflow 4.43; stock b13448 compat 8/8, 80.02, 635.8, 2.73. Within noise of `v0.40.23` (77.68 / 80.52). Sync step 7 (both engines on one model) is this run.
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** the tree over a payload assembled from the pins (`docker-assemble.sh`, b13269 runtime): opencoti compat 8/8, llama3 77.68 tok/s, 4 slots 672.7 aggregate, overflow 4.11; stock llama.cpp b13269 compat 8/8, 80.52, 621.1, 3.04.
- **Before (`v0.40.22-xollama.3`, PR #94, head `e53add5e0`, dry-run run 49561273402, merge `6cf4d6ee3` (tree = the head's), release run 49632207760, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** the draft payload, solidPC 3090: opencoti compat 8/8, llama3 77.99 tok/s, 4 slots 679.52 aggregate, overflow 4.29; stock b13085 compat 8/8, 79.14, 645.81, 2.94 (.2: 77.76 / 78.72).
- **Before (`v0.40.22-xollama.2`, PR #93, head `6a5e6f1b6`, dry-run run 49416449521, merge `1b057fa1c` (tree = the head's), release run 49426962693, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** the draft payload, solidPC 3090: opencoti compat 8/8, llama3 77.76 tok/s, 4 slots 679.1 aggregate, overflow 4.35; stock b13085 compat 8/8, 78.72, 633.6, 2.89 (.1: 77.79 / 78.93).
- **Before (`v0.40.22-xollama.1`, PR #92, head `ae3a2e0a1`, dry-run run 49246974721, merge `28a80655c` (tree = the head's), release run 49340238719, payload `9f3dbb8e` (unchanged), 2026-12-14, c14 r30 unchanged, llama.cpp b13085):** solidPC 3090 as `ollama`, the tree's binary over the released payload: opencoti 8/8 at 77.79 tok/s, stock llama.cpp b13085 8/8 at 78.93 tok/s.
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** solidPC 3090 as `ollama`: opencoti 8/8 at 78.25 tok/s, stock llama.cpp b13085 8/8 at 78.52 tok/s.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** solidPC 3090 as `ollama`, gate rootfs `/srv/ml/gates/x4`: opencoti compat 8/8, `llama3` 77.6 / 74.1 / 74.7 tok/s (44-token runs), prompt 4221-4256, 4 slots 680 aggregate, overflow 4.48; stock arm compat 8/8, 77.5 to 78.9. The two low runs were noise: an interleaved r29/r30 A/B, `llama3` 512 greedy tokens x4 in three rounds, r29 86.4 to 86.8, r30 86.1 to 86.8. r30 targeted checks against r29 in STATE_SUMMARY (Gemma-4 26B-A4B Q6_K first load 17.2 -> 10.1 s, drafter kept, records clear).
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973, solidPC 3090 as `ollama`, gate rootfs `/srv/ml/gates/x3`):** opencoti compat 8/8, `llama3` 77.3 to 78.0 tok/s, prompt 4222-4257, 4 slots 680 aggregate, overflow 4.49; stock arm compat 8/8, 78.3 to 78.8. r29 targeted checks against r28: looped adapter + kvarn3 aborts on r28, runs on r29 (31.3 tok/s); greedy MTP output identical on both for a dense model.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973, solidPC 3090 as `ollama`):** `engine-ab.sh` compat 8/8; `llama3` 77.0 to 77.7 tok/s (r27 76.8 to 77.6); 4 slots 666 aggregate; overflow 4.17. The Qwen4 fix (bug-4501) A/B, Qwen4-35B-A3B Q4_K_M, 2x512 plus 4 concurrent x256 (`ab.sh`): pandorum's launch (kvarn3, 128k, `--kv-unified --max-parallel 4`) r27 aborts at load, r28 60.1 to 61.5, 4/4, 0 asserts; f16 128k 57.8 to 58.8; kvarn3 32k 61.8 to 61.9; `-np 4 --kv-unified` 61.2 to 61.7; plain kvarn3 control 61.9 to 62.2 (r27 60.6 to 61.4). Through xOllama (`OLLAMA_KV_CACHE_TYPE=kvarn3`, 128k, the tag created from the three split shards): load 7.8 s, 60.9 to 61.8 tok/s, 4 concurrent answered, 0 asserts, 20.8 GiB.
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973, 3090, `solidpc:quiet`, the tree assembled by `docker-assemble.sh` with the tree's binary):** `llama3` generation 77.9 to 78.2 tok/s (stock 77.5 to 79.1), prompt 4257 to 4277 (stock 4437 to 4487); 4 slots 680.6 aggregate (stock 594.6); overflow 4.50 (stock 2.92), up from r25's 3.90 (r26's CPU decode fix, bug-4472/4479).
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, 3090, `solidpc:quiet`, the draft's amd64 payload with the tree's binary):** opencoti compat 8/8, stock 8/8; `llama3` generation 76.2 to 77.9 tok/s (stock 78.2 to 79.0), prompt 4249 to 4269 (stock 4418 to 4484); 4 slots 683 aggregate (stock 607); overflow 3.90 (stock 2.75). Within noise of rc.1 on r24 (77.5 to 77.9, 683, 4.52; the overflow arm's spread).
- **Before (`v0.40.21-rc.1.xollama` dry-run draft, run 47489598980, head `657a6df5c`, payload `a77b7945`, 2026-12-05, c14 r24, llama.cpp b12973, 3090, `solidpc:quiet`, the draft's amd64 payload with the tree's binary):** opencoti compat 8/8, stock 8/8; `llama3` generation 77.5 to 77.9 tok/s (stock 78.2 to 78.5), prompt 4208 to 4243 (stock 4424 to 4481); 4 slots 683 aggregate (stock 587); 70B overflow 57% in VRAM 4.52 tok/s (stock 2.96). Within noise of `v0.40.19-xollama.2` (77.7 to 77.9, 685, 4.61). A CPU-only bun build of another session overlapped 09:31 to 09:34, the opencoti compat step only.
- **Before (`v0.40.19-xollama.2` dry-run draft, run 47378563207, head `e486438e2`, payload `9f188137`, 2026-12-04, c14 r24, llama.cpp b12734, 3090, `solidpc:quiet`, the draft's amd64 payload):** opencoti compat 8/8, stock 8/8; `llama3` generation 77.7 to 77.9 tok/s (stock 78.3 to 78.8), prompt 4230 to 4261 (stock 4423 to 4493); `qwen2.5:1.5b` 4 slots 685 aggregate tok/s (stock 606); `gemma4:e4b` tool call and thinking separated on both; `llama3.1:70b` q3_K_S 57 % in VRAM 4.61 tok/s (stock 2.98).
- **Before (`v0.40.19-xollama.1` dry-run draft, run 46399263418, head `b8af09367`, payload `3961f601`, 2026-11-30, c14 r22, llama.cpp b12734, 3090, `solidpc:quiet`, the draft's amd64 payload with the tree's binary):** opencoti compat 8/8, `llama3` 76.78 tok/s, 4 slots 588.9 aggregate, overflow (57.1 % in VRAM) 3.80; stock llama.cpp b12734 compat 8/8, 78.54, 478.2, overflow (55.6 %) 2.06. Both engines lower than rc.1 on four slots and overflow by the same order (host load 2.0 to 6.6 during the run): host state, not r22. Targeted (impact analysis, auto drafter by speed and live MoE cache, Qwen3.6 27B-A3B at a 9000 MiB target, 3 x 512 tokens; r21 2026-11-28 in brackets): auto first load 7.9 s [189 s], 54.3 / 75.2 / 73.2 [39.7 / 42.8 / 42.7], drafter kept by the engine's prior (r21 dropped it), live record 75.5 with vs 46.5 without (54.2 % accepted); reload from the record 63.1 / 72.2 / 69.5 [46.3 / 47.1 / 47.6], verdict pays, drafter decided by record; drafter off auto 59.3 / 56.1 / 57.6; off 48.0 / 47.9 / 46.3; fixed 2048 62.1 / 59.1 / 60.2. r22 reports the first load's cache as `explicit` / `--moe-cache-mib` (opencoti #2471, fixed for r23). Forget removed `.mcp`, `.dcb`, `.mcb` (the `.fpm` memo too since `e1680474d`, unit test).
- **Before (`v0.40.19-rc.1.xollama` dry-run draft, run 46170762369, head `55ed03770`, payload `13f87ccd`, 2026-11-28, c14 r21, llama.cpp b12734, 3090, `solidpc:quiet`, the draft's amd64 payload with the tree's binary):** opencoti compat 8/8, `llama3` 77.55 tok/s, 4 slots 662 aggregate, overflow (70B Q3_K_S, 57 % in VRAM) 4.37; stock llama.cpp b12734 compat 8/8, 79.15, 617, overflow 2.34 (46 % in VRAM; 2.86 on b12257 from one 64-token run).
- **Before (`v0.40.17-rc.1.xollama` second dry-run draft, run 44959497546, head `bb1301f55`, payload `1690dc3a`, 2026-11-22, 3090, c14 r18, llama.cpp b12257, the draft's own binary):** opencoti compat 8/8, `llama3` 78.0 tok/s, 4 slots 675 aggregate, overflow 3.69; llama.cpp compat 8/8, 78.4, 628, 3.01; `gemma4` tool call parsed, no markup leaked, on both. First draft (`01caf80be`): 77.8 / 668 / 3.32 and 78.5 / 629 / 3.09. Targeted (impact analysis): r18 against r17, 128-token greedy chat, `llama3` and `qwen3.5:2b`, caches f16, q8_0, q4_0, kvarn3: 8 of 8 texts byte-equal (opencoti's claim that Turing and newer are untouched holds on the 3090). A run of this gate overlapped another GPU job on the same claim and was discarded (cerebrum, 2026-11-22).
- **Before (`v0.40.16-xollama.2` dry-run draft, run 44529456338, head `e82a07fc1`, payload `74f198bf`, 2026-11-19, 3090, c14 r17, under `solidpc:quiet`):** opencoti compat 8/8, `llama3` 77.15 tok/s, four slots 673, overflow 3.81; stock compat 8/8, 78.1, 606, 2.86. The first pass at a 15-min load near 20 read 71.5 / 496 / 1.92 and stock 66.6 / 439 / 1.68 (both arms down, stock unchanged since `.1`).
- **Before (`v0.40.16-xollama.1` dry-run draft, run 43929833321, head `288686881`, payload `b1ba3c82`, 2026-11-16, 3090, c14 r16):** opencoti compat 8/8, `llama3` 77.3 tok/s, four slots 679, overflow 3.66; stock compat 8/8, 77.8, 612, 3.14 (overflow within the arm's spread, 3.61 to 4.43).
- **Before (`v0.40.16-rc.1.xollama` dry-run draft, run 43855423190, head `653206507`, payload `653d5466`, 2026-11-16, 3090, c14 r15, llama.cpp b12177):** opencoti compat 8/8, `llama3` 77.9 tok/s, four slots 671, overflow 4.08; stock compat 8/8, 78.3, 602, 2.88 (the `XOLLAMA_ENGINE=llamacpp` control on the fork's v0.40.16-thinkbudget runtime `dcdef55e` and upstream v0.40.16's GPU archive).
- **Before (`v0.40.15-xollama.4` dry-run draft, run 43841157185, head `359717813`, payload `6eb1bfd4`, 2026-11-16, 3090, c14 r15):** opencoti compat 8/8, `llama3` 77.9 tok/s, four slots 663, overflow 4.33; stock compat 8/8, 78.8, 626, 3.12. Also on `f8aa64d8d` (77.5 / 678 / 3.66; stock 78.2 / 615 / 2.90) and `9465e5431` (77.6 / 673 / 4.38; stock 78.9 / 606 / 3.11): the three heads of this PR, within the spread.
- **Before (`v0.40.15-xollama.3` dry-run draft, run 42766782065, head `d9a6880fc`, payload `6eb1bfd4`, 2026-11-10, 3090, c14 r15):** opencoti compat 8/8, `llama3` 77.95 tok/s, four slots 675, overflow 4.14; stock compat 8/8, 78.0, 617, 3.10 (the held r14 draft's stock arm read 46.5 / 547 / 1.52 once; it did not recur).
- **Before (`v0.40.15-xollama.2` dry-run draft, run 42495737455, head `f775e5082`, payload `19cd8db1`, 2026-11-08, 3090, c14 r12):** opencoti compat 8/8, `llama3` 77.8 tok/s, four slots 668, overflow 4.05; stock compat 8/8, 78.5, 625, 2.86.
- **Before (`v0.40.15-xollama.1` dry-run draft, run 42472365086, head `00db0731b`, payload `e266639c`, 2026-11-08, 3090, c14 r11):** opencoti compat 8/8, `llama3` 77.8 tok/s, four slots 669, overflow 3.81 (r10 4.12, rc.1 4.43: the 64-token overflow arm's spread); stock compat 8/8, 78.8, 624, 2.95. The r10 run of the held release (dry run 42355756845, 2026-11-07): opencoti 8/8, 77.7, 670, 4.12; stock 8/8, 78.5, 603, 2.96.
- **Before (`v0.40.15-rc.1.xollama` dry-run draft, run 42188849849, head `a91fcb32e`, 2026-11-06, 3090, c14 r9, llama.cpp b12111):** opencoti compat 8/8, `llama3` 77.7 tok/s, four slots 672, overflow 4.43; stock compat 8/8, 78.6, 619, 3.11 (the `XOLLAMA_ENGINE=llamacpp` control, now on the b12111 runtime and upstream v0.40.15's GPU archive).
- **Before (`v0.40.14-rc.1.xollama` dry-run draft, run 41648907356, head `05ca7de47`, 2026-11-03, 3090, c14 r9):** opencoti compat 8/8, `llama3` 77.6 tok/s, four slots 671, overflow 3.61; stock compat 8/8, 79.2, 600, 3.05 (the `XOLLAMA_ENGINE=llamacpp` control, on upstream v0.40.14's rebuilt GPU archive). Payload `/srv/ml/x40141/ctx`, assembled around the draft's `xollama-linux-amd64`, engine = the pin.
- **Before (`v0.40.13-xollama.2` dry-run draft, run 41609845061, head `29c625bc6`, 2026-11-03, 3090, c14 r8):** opencoti compat 8/8, `llama3` 77.8 tok/s, four slots 670, overflow 3.66; stock compat 8/8, 79.1, 593, 2.95 (the `XOLLAMA_ENGINE=llamacpp` control). Payload `/srv/ml/x40132/ctx`, assembled around the draft's `xollama-linux-amd64`, engine = the pin.
- **Before (`v0.40.13-xollama.1` r4 draft, run 41327466378, head `bbe22a8ac`, 2026-11-01, 3090, c14 r4; carried to r5, owner: "you complete r4 gates and use them for r5"):** opencoti `llama3` 77.3 tok/s, four slots 677, overflow 3.4; stock 79.2, 611, 2.55. The compat count of this run was not confirmed.
- **Before (`v0.40.13-rc.1.xollama` dry-run draft binary, run 41034691512, 2026-10-30, 3090, c13 r6, stock runtime b11963 `v0.40.13-thinkbudget`):** opencoti 8/8, llama3 77.7, 4-slot 311.8, overflow 3.63; stock 8/8, 79.4, 601.9, overflow 3.01. Within noise of the last run (v0.40.12-rc.1: 77.7 / 309.5 / 3.85 and 79.6 / 619.8 / 3.05). Payload `/srv/ml/x4013/img`, assembled around the draft's `xollama-linux-amd64` (sha256 checked).

### G4. Chat paths

- **Where:** solidPC, side server as `ollama`.
- **Steps:** `scripts/gates/chat-paths.sh` (starts the server, runs
  `chat-paths.py`): three turns of one conversation on two models over
  `/api/chat`, an OpenAI stream, a tool call and the turn carrying its result.
- **Expected:** every line `PASS`, `kv-reservation refusals: 0`.
- **Baseline:** six turns, the stream, the tool call and its result pass; 0
  refusals.
- **Windows:** `scripts/gates/window-check.sh` (run by `linux-all.sh` with G4): on a model
  with no PolyKV pools, opencoti sends `X-Context-Window` on `/api/chat` streamed and not and on
  `/v1/chat/completions`, books a `placement` window (8192 asked, 4096 floor), and refuses none of four
  requests at once; with `XOLLAMA_SESSION_POOL=1` the header too; stock llama.cpp sends none.
  Expected `WINDOW-ALL-PASS`. Added 2026-12-05 for bug-4471: opencoti c13's patch 0718 tied window
  booking to the 429 gate, so from c13 to c14 r24 a plain model booked nothing and a client's
  placement was silently ignored, and no gate looked at a plain model.
- **Decision models:** `scripts/gates/decision.sh`, on a side server whose
  `lib/ollama` is the fork's pinned stock runtime and whose engine is the pinned
  opencoti. `nimble` is listed with the single capability `decision`, and
  `clef-flash` with `decision` and `vision` (upstream v0.40.0; before it,
  `decision` alone); `/v1/systemone` answers a `choice`, a `noul` with a `score`, and
  for `clef-flash` a question about an image. From v0.40.4 the models must be
  in the format v0.40.4 pulls (the old `qwen35` decision GGUFs are refused,
  "re-download"), and every decision model is one `/v1/systemone` to its
  engine. Expected: every line `PASS`; both models load on stock, each routing
  logged, for as long as the pin has no `systemone_v1` (`WANT=stock`, the
  default), and on opencoti from the pin that declares it (`WANT=opencoti`).
  Before v0.40.4: `nimble` on opencoti, a Clef model on stock while the pin had
  no `clef_score_v1`.
  Baseline (c9, 2026-10-05): `nimble` on opencoti "bug" 0.9793, noul 0.9989,
  score 0.8306 (stock 0.9778, 0.9989, 0.8245); `clef-flash` on stock "bug"
  0.8509, noul 0.9317, score 1.0620, the red image "red" 0.9855. Without the
  routing a Clef model fails on opencoti c9 at load, "wrong number of tensors;
  expected 549, got 427", and every call is a 500: that shipped in
  `v0.35.1-xollama.2`.

- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** decision on opencoti (opencoti loads 2, stock 0), CHAT-ALL-PASS (stream, tool call, tool result), WINDOW-ALL-PASS; 0 foreign files.
- **Before (`v0.40.25-xollama.2`, PR #104, head `a13e7a8d7`, dry-run runs 51660650662 (`bfe52791d`) and 51663687334, merge `7a929fd48` (tree = the head's), release runs 51669439532 (hosted macos not acquired, cancelled) and 51673013251 (`macos=local`: the Mac mini's build), payload `b6832666` (= `.1`'s), 2026-12-24, opencoti c14 r35):** decision 7/7 (nimble, clef-flash, served by opencoti), chat paths CHAT-ALL-PASS (llama3, qwen2.5:1.5b three turns, OpenAI stream, tool call and result), windows WINDOW-ALL-PASS, 0 foreign files.
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** decision (`nimble`, `clef-flash` with the image request) on opencoti, chat six turns on `llama3` and `qwen2.5:1.5b`, the OpenAI stream (129 chunks, `[DONE]`), a tool call and its result, the window check: every line PASS, 0 kv-reservation refusals.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** `chat-paths.sh` on the tree's binary with r32, the standing gate store: chat 6 turns, OpenAI stream 129 chunks, tool call and result PASS; 0 kv refusals, 0 foreign files.
- **Before (`v0.40.24-xollama.2`, PR #100, head `df81be830`, dry-run run 50572282603, merge `5068d2e36` (tree = the head's), release run 50589328625, payload `57e180c6`, 2026-12-20, opencoti c14 r32 (engine 2612200122001, cuda/cuda12/sbsa rebuilt, ABI `2e90213d` unchanged; vulkan, macos, media, membw r31's bytes), llama.cpp b13448):** chat paths all PASS on r32 (two models three turns, OpenAI stream, tool call and result), 0 KV refusals.
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** decision 7/7 on opencoti (nimble, clef-flash incl. image), 0 stock loads; chat paths all PASS (two models three turns, OpenAI stream, tool call and result); window check all PASS; 0 KV refusals, 0 foreign files. Targeted r31: Aion, F8_E4M3 Hy-MT3, `lfm3-d1` and Nemotron 3.5 Decision served on opencoti; `--experts=6` reaches the engine; no `--moe-experts` on any load without the block.
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** decision: nimble and clef-flash 7/7 on opencoti; chat paths: 6 turns, OpenAI stream, tool call and result all PASS, 0 kv-reservation refusals; windows check WINDOW-ALL-PASS. Targeted: T1 LiquidAI d1-2B (`lfm3-d1`) to stock at Warn and scored (200), pinned `engine: opencoti` refused by r30 (`unsupported decision model type: lfm3-d1`, a bare 500 to the client: upstream's error capture, owner: no change); T2 Aion 1.0 Instruct 2.3B Q4_K_M (`arch-route.sh`) to stock at Warn once, 256 tokens 184.5 to 186.2 tok/s, pinned opencoti refused (`unknown model architecture: 'aion'`); T3 Hy-MT3 1.8B FP8 (`hunyuan-dense`, F8_E4M3 tensors) to stock at Warn once, 256 tokens 99.5 to 102.2, pinned opencoti refused by xOllama naming `type_f8_e4m3_v1`, `XOLLAMA_ENGINE=llamacpp` loads it with no Warn (102.9). Script `scripts/gates/engine-gaps.sh`.
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** same payload: decision 7/7 on opencoti (rerun on the fix's head, same), chat paths all PASS, tool call and result, `WINDOW-ALL-PASS`, kv refusals 0, foreign files 0. Targeted (the fix in this cut): a Nemotron 3.5 Decision Q4_K_M GGUF (`nvidia-nemotron-decision`) on the default engine is served by stock b13269 at Warn and scored ("bug" 0.999); pinned `engine=opencoti` (r30) refused, "unsupported decision model type".
- **Before (`v0.40.22-xollama.3`, PR #94, head `e53add5e0`, dry-run run 49561273402, merge `6cf4d6ee3` (tree = the head's), release run 49632207760, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** the draft binary: every line PASS (six turns, the stream, the tool call and its result), kv-reservation refusals 0, foreign files 0.
- **Before (`v0.40.22-xollama.2`, PR #93, head `6a5e6f1b6`, dry-run run 49416449521, merge `1b057fa1c` (tree = the head's), release run 49426962693, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** the draft binary: every line PASS (six turns, the stream, the tool call and its result), kv-reservation refusals 0, foreign files 0.
- **Before (`v0.40.22-xollama.1`, PR #92, head `ae3a2e0a1`, dry-run run 49246974721, merge `28a80655c` (tree = the head's), release run 49340238719, payload `9f3dbb8e` (unchanged), 2026-12-14, c14 r30 unchanged, llama.cpp b13085):** all PASS, kv refusals 0, foreign files 0. Targeted: T1, qwen3.5:2b `read_files` on a Windows path, 6 seeds on the tree and on the released binary: the model escaped the path every time and both decoded the same array (the unescaped text of bug-410 is replayed by the unit tests); T2, `mannix/omnimerge-v4-mtp:Q4_K_M`, 256 tokens: stock with a server default of 3 launched `--spec-type draft-mtp --spec-draft-n-max 3` (18.6 tok/s), stock without a default the released binary's argv (13.2 / 13.3), opencoti the same argv with and without a default (47.9 / 47.9).
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** decision, chat paths and context windows all pass. Targeted, live: a qwen3.8-family GGUF with no `think` gets its template's xhigh, `PARAMETER think_default medium` wins, an unknown level (`turbo`) is a 400, `XOLLAMA_ENGINE=llamacpp` keeps upstream's medium; a qwen3.5 tool round trip with `&&` in an argument over `/api/chat` and the OpenAI route with `reasoning_content`; `ps` names `engine` opencoti.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** decision (nimble, clef-flash, served by opencoti) all PASS; `chat-paths.sh` `CHAT-ALL-PASS`; `window-check.sh` `WINDOW-ALL-PASS`; 0 foreign files.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973):** decision (nimble, clef-flash, served by opencoti) all PASS; `chat-paths.sh` `CHAT-ALL-PASS`, 0 kv-reservation refusals; `window-check.sh` `WINDOW-ALL-PASS`.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973):** `chat-paths.sh` all pass (chat turns, OpenAI stream, tool call and result), kv-reservation refusals 0, foreign files 0.
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973, 3090):** decision 7 of 7 on opencoti, chat paths `CHAT-ALL-PASS`, `window-check.sh` `WINDOW-ALL-PASS` with the new arm 3b: header 301, `placement` 8192, a reply past its window (num_ctx 512, 700 asked) 700 tokens. On CPU the same arm fails on r25 (463 tokens, "session allocation ... full") and passes on r26 (bug-4473). Targeted: Flint-v1.1-NVFP4 and Qwen4-35B-A3B Q4_K_M (split, `FROM ...-*.gguf`) on the default engine go to opencoti with no Warn line (94 and 63 tok/s, 256 tokens), the `engine=opencoti` control generates; `/api/engine` `props` has `n_batch` 1024, `n_ubatch` 1024, `pooling_type` none.
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, 3090):** decision and chat paths pass, 0 refusals, 0 foreign files. `window-check.sh` (first run in a release): `WINDOW-ALL-PASS`: a plain model's `X-Context-Window` 301 on `/api/chat` streamed and not and on `/v1/chat/completions`, `placement` 8192/4096 granted 8192, four at once all 200, the header with `XOLLAMA_SESSION_POOL=1`, none on stock. The same script on r24 (rc.1) fails four arms.
- **Before (`v0.40.21-rc.1.xollama` dry-run draft, run 47489598980, head `657a6df5c`, payload `a77b7945`, 2026-12-05, c14 r24, llama.cpp b12973, 3090):** decision scoring and the chat paths pass (`CHAT-ALL-PASS`: 6 turns, OpenAI stream 129 chunks, a tool call and its result), 0 kv refusals, 0 foreign files; `arch-stock.sh` routes. Targeted: `scripts/gates/arch-route.sh` on `minicpm5_moe` (MiniCPM5-15B-A2.5B Q4_K_M): stock llama-server on the default engine, one Warn line, 256 tokens at 148.9 tok/s warm; pinned `engine=opencoti` refused with `unknown model architecture`.
- **Before (`v0.40.19-xollama.2` dry-run draft, run 47378563207, head `e486438e2`, payload `9f188137`, 2026-12-04, c14 r24, llama.cpp b12734):** decision `nimble` and `clef-flash` (with the image question) all PASS on opencoti (2 loads, stock 0); chat paths all PASS (`llama3` 3 turns, `qwen2.5` 3 turns, OpenAI stream 129 chunks, tool call + tool result); 0 kv-reservation refusals, 0 foreign files. Targeted T4 (`flint` NVFP4, `/srv/ml/x40192/t4-flint.sh`, the `arch-stock.sh` check): on stock llama-server with the Warn line, 256 tokens (22.0 / 107.3 tok/s); pinned `engine=opencoti` refused "unknown model architecture 'flint'".
- **Before (`v0.40.19-xollama.1` dry-run draft, run 46399263418, head `b8af09367`, payload `3961f601`, 2026-11-30, c14 r22, llama.cpp b12734):** decision `nimble` and `clef-flash` all PASS on opencoti (2 loads, stock 0); chat paths all PASS (`llama3` 3 turns, `qwen2.5` 3, OpenAI stream 129 chunks, tool call and result); 0 kv-reservation refusals, 0 foreign files.
- **Before (`v0.40.19-rc.1.xollama` dry-run draft, run 46170762369, head `55ed03770`, payload `13f87ccd`, 2026-11-28, c14 r21, llama.cpp b12734):** decision `nimble` and `clef-flash` all PASS on opencoti; chat paths all PASS (`llama3` 3 turns, `qwen2.5` 3 turns, OpenAI stream 129 chunks, tool call and result), 0 kv-reservation refusals, 0 foreign files. `arch-stock.sh` not run: written for lfm3, which r21 serves, and no GGUF of b12651's eight new architectures was on hand; their routing is `server/arch_engine_test.go`.
- **Before (`v0.40.17-xollama.2` dry-run draft, run 45351157495, head `f83738ea3`, payload `1690dc3a`, 2026-11-24, side server, c14 r18, the draft's Linux binary):** chat 6 turns on `llama3` and `qwen2.5:1.5b`, the OpenAI stream (129 chunks, `[DONE]`), a tool call and its result turn PASS, 0 kv-reservation refusals, 0 foreign files. Decision models not run: scoring takes no sampler, and the change is the sampler defaults.
- **Before (`v0.40.17-xollama.1` dry-run draft, run 45068657509, head `0b80d81bc`, payload `1690dc3a`, 2026-11-22, side server, c14 r18, the draft's Linux binary):** chat 6 turns on `llama3` and `qwen2.5:1.5b`, the OpenAI stream (129 chunks, `[DONE]`), a tool call and its result turn PASS, 0 kv-reservation refusals; decision on opencoti: `nimble` "bug" 0.9718, noul 0.9991, score 0.8805, `clef-flash` "bug" 0.8447, noul 0.9302, score 1.0598, red 0.9854 (identical to before), 2 opencoti loads, 0 routed to stock.
- **Before (`v0.40.17-rc.1.xollama` second dry-run draft, run 44959497546, head `bb1301f55`, payload `1690dc3a`, 2026-11-22, side server, c14 r18):** decision on opencoti (nimble, clef-flash incl. image), chat paths 3 turns on two models, OpenAI stream, tool call and result, 0 kv-reservation refusals, 0 foreign files; the first draft the same. Targeted: `options.think_budget` 40 on `qwen3.5:2b` cuts thinking 2640 → 155 chars and reports `think_budget: 40`; a tool call under it parses; `think:false` has no thinking. (The budget is an option: a top-level `think_budget` is ignored, on `.2` too.)
- **Before (`v0.40.16-xollama.2` dry-run draft, run 44529456338, head `e82a07fc1`, payload `74f198bf`, 2026-11-19, side server, c14 r17):** decision on opencoti, `nimble` and `clef-flash` PASS (7 requests), 0 routed to stock; chat 6 turns, the OpenAI stream (129 chunks, `[DONE]`), a tool call and its result turn PASS; 0 kv refusals.
- **Before (`v0.40.16-xollama.1` dry-run draft, run 43929833321, head `288686881`, payload `b1ba3c82`, 2026-11-16, side server, c14 r16):** decision on opencoti, `nimble` and `clef-flash` PASS (7 requests), 0 routed to stock; chat 6 turns, the OpenAI stream (129 chunks, `[DONE]`), a tool call and its result turn PASS; 0 kv refusals, 0 foreign files.
- **Before (`v0.40.16-rc.1.xollama` dry-run draft, run 43855423190, head `653206507`, payload `653d5466`, 2026-11-16, side server, c14 r15):** decision on opencoti, `nimble` and `clef-flash` PASS (7 requests), 0 routed to stock; chat 6 turns, the OpenAI stream (`[DONE]`), a tool call and its result turn PASS; 0 kv refusals, 0 foreign files.
- **Before (`v0.40.15-xollama.4` dry-run draft, run 43841157185, head `359717813`, payload `6eb1bfd4`, 2026-11-16, side server, c14 r15):** decision on opencoti, `nimble` and `clef-flash` PASS (7 requests, the image one included), 0 routed to stock; chat 6 turns, the OpenAI stream (129 chunks, `[DONE]`), a tool call and its result turn PASS; 0 kv refusals, 0 foreign files. Same on `f8aa64d8d` and `9465e5431`.
- **Before (`v0.40.15-xollama.3` dry-run draft, run 42766782065, head `d9a6880fc`, payload `6eb1bfd4`, 2026-11-10, side server, c14 r15):** decision on opencoti, `nimble` and `clef-flash` PASS; chat 6 turns, the OpenAI stream (129 chunks), the tool call and its result turn PASS.
- **Before (`v0.40.15-xollama.2` dry-run draft, run 42495737455, head `f775e5082`, payload `19cd8db1`, 2026-11-08, side server, c14 r12):** decision on opencoti, `nimble` and `clef-flash` PASS; chat 6 turns, the OpenAI stream (129 chunks), the tool call and its result turn PASS. Targeted (`/srv/ml/x401512/fc12.sh`, `fc12b.sh`, a tree build of `f775e5082`): the fresh-vs-cached arm on Qwen3.5-9B Q8_0 (one NextN layer, auto-MTP, default speculation), five greedy requests at 256/256/32/32/256 on one load, one text per length at ollama's default sampling (repeat penalty 1.0, `api/types.go`) and at 1.1, 76.7 to 78.3 tok/s; r11's engine on the same build gives three texts at 256 at 1.0 and one at 1.1 (the same hashes as r12), so the fix shows where r11 failed; Clover Q3_K_M one text per length at 1.0 and 1.1 (72.6 to 79.7).
- **Before (`v0.40.15-xollama.1` dry-run draft, run 42472365086, head `00db0731b`, payload `e266639c`, 2026-11-08, side server, c14 r11):** decision on opencoti, `nimble` and `clef-flash` PASS; chat 6 turns, the OpenAI stream (129 chunks), the tool call and its result turn PASS; 0 kv refusals, 0 foreign files in the stores.
- **Before (`v0.40.15-rc.1.xollama` dry-run draft, run 42188849849, head `a91fcb32e`, 2026-11-06, side server, c14 r9):** decision on opencoti, `nimble` and `clef-flash` PASS with the same probabilities as v0.40.14; chat 6 turns, the OpenAI stream (129 chunks), tool call and tool result PASS; 0 kv refusals, 0 foreign files. Targeted (`/srv/ml/x40151/targeted.sh`): `qwen3.5:2b` with `XOLLAMA_ENGINE=llamacpp` and `OLLAMA_NUM_PARALLEL=4` starts `-np 4` and answers four concurrent 256-token requests correctly in 3.4 s, where `v0.40.14-xollama` starts `-np 1` with the ollama#4165 Warn and takes 8.1 s; a Limite 1B GGUF (`Oneiros90/limite-1b-violetto-gguf` Q8_0) is served by stock llama-server with the Warn naming `arch_limite_v1`, 256 tokens at 147.5 tok/s (with `OLLAMA_GO_TEMPLATE=1`: its embedded Jinja template throws on llama-server's start-up probe, a property of that template, not of the routing).
- **Before (`v0.40.14-rc.1.xollama` dry-run draft, run 41648907356, head `05ca7de47`, 2026-11-03, side server, c14 r9):** decision on opencoti, `nimble` and `clef-flash` PASS with the same probabilities as r8; chat 6 turns, the OpenAI stream (129 chunks), the tool call and its result PASS. Targeted (upstream #19432, `/srv/ml/x40141/sampler.sh`): a `/v1/chat/completions` request with no `temperature` to a model with `temperature 0.3`, `top_p 0.7`: `.2` sends the engine `temp = 1.000`, `top_p = 1.000`, the rc `temp = 0.300`, `top_p = 0.700`. Targeted (opencoti 0836, `/srv/ml/x40141/g4raw.sh`): `hf.co/unsloth/gemma-4-E2B-it-GGUF:Q4_K_M` (no renderer, the engine's own chat path, 4 engine chat requests per arm), a streamed tool call through `/v1/chat/completions` parsed 3/3 (`get_weather`, city Paris) on `.2` (r8) and on the rc (r9); `/v1/responses` with an `input_text` array answers on both (#19192).
- **Before (`v0.40.13-xollama.2` dry-run draft, run 41609845061, head `29c625bc6`, 2026-11-03, side server, c14 r8):** decision on opencoti, `nimble` "bug" 0.9718, noul 0.9991, score 0.8805; `clef-flash` "bug" 0.8447, noul 0.9302, score 1.0598, red 0.9854 (identical to r4); chat 6 turns, the OpenAI stream (129 chunks), the tool call and its result PASS; 0 refusals; 0 foreign files.
- **Before (`v0.40.13-xollama.1` r4 draft, run 41327466378, 2026-11-01, c14 r4; carried to r5):** chat paths pass, the decision models listed.
- **Before (`v0.40.13-rc.1.xollama` dry-run draft binary, 2026-10-30, side server, c13 r6, stock runtime b11963):** decision on opencoti: `nimble` "bug" 0.9718, noul 0.9991, score 0.8805; `clef-flash` "bug" 0.8447, noul 0.9302, score 1.0598, red 0.9854 (identical to 2026-10-28). Chat: 6 turns, the OpenAI stream (129 chunks), the tool call and its result PASS; 0 refusals; 0 foreign files. Targeted for the arch-engine rule (`scripts/gates/arch-stock.sh`, default engine, scratch store): `hf.co/LiquidAI/LFM3-1.7B-GGUF:Q4_K_M` on stock llama-server, the Warn line once, 256 tokens at 214 tok/s, coherent (`think:false`; with thinking on, the tokens go to `thinking`); the control pinned `engine=opencoti` refused by c13, `unknown model architecture: 'lfm3'`; `LFM2.5-1.2B-Instruct` Q4_K_M on opencoti, Paris, 376 tok/s; `repeat_last_n -1` answers on both engines; library `lfm3-audio` (GGUF, capabilities include `speech`) on stock: `/v1/audio/speech` 200, 24 kHz WAV, transcribed back as the sentence ("Hello from Exalama…"). A raw `hf.co` LFM3-Audio GGUF has no `speech` (granted by the model config only, upstream's rule).

### G5. Council

The steps, the three tags, how to rebuild them and the expected result per tag
are in [`RELEASE.md`, "The council gate"](RELEASE.md#the-council-gate).
Wrapper: `scripts/gates/council.sh <tag>...`, which runs
`scripts/council-gate.py`.

- **Run the PolyKV tag at least four times, each on a fresh server.** A
  council turn depends on what the builder writes, and one pass proves little:
  on 2026-10-05 the tag failed 4 runs of 7, on two engines, only when the
  builder gave the planner a think level (the schema conversion of a thinking
  member with a format was refused for room; fixed, `llm.GrammarWindow`). The
  gate prints calls, tokens and tok/s per turn: a slow turn with many tokens
  is the council working (40 to 60 tok/s is normal here), a slow turn with few
  is a fault.
- **Baseline:** `gate/council-kv3-384k` three PASS, 5 pools, 0 refusals, 8 /
  33 / 32 s; `gate/council-kv3-nopolykv` three PASS, 0 pools, 9 / 43 / 40 s;
  `omni-council-idle` three PASS through the unpooled turn, 7 / 357 / 7 s.
  On c8 with the fix: the PolyKV tag 4 runs of 4, 5 pools and 0 refusals
  each, convened turns of 55 to 291 s (2,400 to 14,500 tokens), second turns
  of 8 to 197 s; the other two tags three PASS each (51 / 340 s and 198 /
  157 s). Turn times vary with how much the council decides to do and are not
  a criterion.

- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** 4x `gate/council-kv3-384k` (KVarN record window in host RAM with 5 PolyKV pools each: the shape bug-4627 crashed), `nopolykv`, `omni-council-idle`: COUNCIL-GATE-PASS every one, 0 crashes (`omni-council-idle` 29 kv refusals, r38 34). bug-4637 through xOllama: the three turns, a refit by reload forced while idle (`OPENCOTI_SPILL_WATCH_TEST_MIB=600`, in place off), the three turns again: PASS, "1 pool(s) kept over the reload, 0 dropped", refit 7.3 s, 0 crash lines.
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** `gate/council-kv3-384k` four runs PASS (5 pools, 0 refusals each, convened 32 to 236 s), `kv3-nopolykv` PASS (0 pools), `omni-council-idle` PASS (33 room refusals, waited out); 0 crashes, 0 foreign files.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** `gate/council-kv3-384k` 4/4 on r32 (convened 34 to 285 s, 1261 to 13886 tokens, 45 to 52 tok/s, all five roles), pools 5, 0 refusals, 0 crashes each.
- **Before (`v0.40.24-xollama.2`, PR #100, head `df81be830`, dry-run run 50572282603, merge `5068d2e36` (tree = the head's), release run 50589328625, payload `57e180c6`, 2026-12-20, opencoti c14 r32 (engine 2612200122001, cuda/cuda12/sbsa rebuilt, ABI `2e90213d` unchanged; vulkan, macos, media, membw r31's bytes), llama.cpp b13448):** council 3/3 on r32, pools 5, 0 KV refusals, 0 crashes.
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** `gate/council-kv3-384k` 7 of 8 over two runs (one convened turn answered by the planner alone, `roles=['planner']`, as on 2026-12-11), re-run 4/4 on fresh servers; `council-kv3-nopolykv` and `omni-council-idle` pass; pools 5, 0 KV refusals, 0 crashes.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** `council.sh` kv3-384k 7 of 8 over two runs (pools 5, refusals 0, crashes 0): in one the planner's route decision for the convened question came back `{"route": "direct"}` (a sampled route, correct answer from the planner alone, 2 calls); the re-run convened 4/4. kv3-nopolykv pass, omni-council-idle pass (41 kv refusals, r29 33; crashes 0).
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973):** `council.sh` kv3-384k 4/4 (pools 5, refusals 0, crashes 0), kv3-nopolykv pass, omni-council-idle pass (33 kv refusals, r28 52; crashes 0).
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973):** `council.sh` kv3-384k 4/4 (pools 5, refusals 0, crashes 0), kv3-nopolykv pass, omni-council-idle pass (52 kv refusals, r27 33; crashes 0).
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973, 3090):** `council-kv3-384k` 4/4 (pools 5, kv refusals 0, crashes 0), `council-kv3-nopolykv` pass; `omni-council-idle` FAILED its second turn once (the synthesizer answered with a planner-shaped JSON plan; 42 kv refusals). A/B on the same 3090, r25 (`bedcb482e`, the released binary) against r26, twice each: all four pass, kv refusals r25 20/24, r26 40/4, and r25's second run also answered with JSON (it passed only because the JSON held '30'). Not engine-caused: bug-376, reported to the owner before promotion.
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, 3090):** `council-kv3-384k` 4/4 (pools 5, kv refusals 0, crashes 0), `council-kv3-nopolykv` and `omni-council-idle` pass; 0 foreign files.
- **Before (`v0.40.21-rc.1.xollama` dry-run draft, run 47489598980, head `657a6df5c`, payload `a77b7945`, 2026-12-05, c14 r24, llama.cpp b12973, 3090):** `council-kv3-384k` 4/4 runs pass on fresh servers (pools 5, kv refusals 0, crashes 0, both answers right); `council-kv3-nopolykv` and `omni-council-idle` pass; 0 foreign files.
- **Before (`v0.40.19-xollama.2` dry-run draft, run 47378563207, head `e486438e2`, payload `9f188137`, 2026-12-04, c14 r24, llama.cpp b12734):** every council run PASS: `kv3-384k` 4 of 4, `kv3-nopolykv`, `omni-council-idle`, each with the direct, convened (5 roles, '26') and second turn ('30') checks.
- **Before (`v0.40.19-xollama.1` dry-run draft, run 46399263418, head `b8af09367`, payload `3961f601`, 2026-11-30, c14 r22, llama.cpp b12734):** 6 of 6 PASS: `kv3-384k` 4 of 4 (pools 5, 0 kv refusals, 0 crashes each), `kv3-nopolykv` (0 pools), `omni-council-idle` (68 kv refusals waited out, rc.1 6; 0 crashes).
- **Before (`v0.40.19-rc.1.xollama` dry-run draft, run 46170762369, head `55ed03770`, payload `13f87ccd`, 2026-11-28, c14 r21, llama.cpp b12734):** `kv3-384k` 6 of 7 PASS (pools 5, 0 kv refusals, 0 crashes each); the failure (run 3) answered the first question again on the second turn: the planner, not thinking, wrote a right plan and then repeated "/ " inside a brief to its 16384-token cap, the reply did not parse and the fallback briefs sent the researchers back to the first question (xo-55; owner: ship rc.1, fix next). `kv3-nopolykv` PASS (0 pools); `omni-council-idle` PASS (6 kv refusals waited out, 0 crashes). With the fix (`askPlan`, a plan that does not parse asked again on the next seed), tree `55ed03770` + fix on the same payload: `kv3-384k` 6 of 6 PASS (convened 40 to 360 s, second turns 34 to 262 s, each `30` minutes), 0 crashes; no plan broke in those six, so the re-ask did not fire; the unit tests cover it.
- **Before (`v0.40.17-xollama.1` dry-run draft, run 45068657509, head `0b80d81bc`, payload `1690dc3a`, 2026-11-22, c14 r18, the draft's Linux binary):** `kv3-384k` four runs PASS (pools 5, 0 kv refusals, 0 crashes each; convened 241 / 37 / 44 / 45 s); `kv3-nopolykv` PASS (convened 234 s, all five roles, 0 pools, 0 refusals); `omni-council-idle` PASS (convened 276 s, all five roles, second turn 36 s, kv refusals 33 waited out, 0 crashes).
- **Before (`v0.40.17-rc.1.xollama` first dry-run draft, run 44954357653, head `01caf80be`, payload `1690dc3a`, 2026-11-21, c14 r18):** `kv3-384k` four runs PASS (pools 5, 0 kv refusals, 0 crashes; convened up to 330 s); `kv3-nopolykv` PASS, 0 pools; `omni-council-idle` PASS (all five roles, second turn right, kv refusals 18, 0 crashes). Stands for the second draft (no council path moved).
- **Before (`v0.40.16-xollama.2` dry-run draft, run 44529456338, head `e82a07fc1`, payload `74f198bf`, 2026-11-19, c14 r17):** `kv3-384k` four runs PASS (pools 5, 0 kv refusals, 0 crashes; convened turns 84 to 310 s); `kv3-nopolykv` PASS, 0 pools; `omni-council-idle` PASS (convened 40 s, all five roles, kv refusals 5, 0 crashes).
- **Before (`v0.40.16-xollama.1` dry-run draft, run 43929833321, head `288686881`, payload `b1ba3c82`, 2026-11-16, c14 r16):** `kv3-384k` four runs PASS (pools 5, 0 kv refusals, 0 crashes; convened turns 49 to 275 s); `kv3-nopolykv` PASS, 0 pools; `omni-council-idle` PASS (convened 187 s, all five roles, kv refusals 57, 0 crashes).
- **Before (`v0.40.15-xollama.3` dry-run draft, run 42766782065, head `d9a6880fc`, payload `6eb1bfd4`, 2026-11-10, c14 r15):** `kv3-384k` four runs PASS (pools 5, 0 kv refusals, 0 crashes; convened turns 181 to 268 s); `kv3-nopolykv` PASS, 0 pools; `omni-council-idle` PASS (kv refusals 70, 0 crashes). The first pass did not start: port 22498 was still held by the video step's side server; re-run alone.
- **Before (`v0.40.15-xollama.2` dry-run draft, run 42495737455, head `f775e5082`, payload `19cd8db1`, 2026-11-08, c14 r12):** `kv3-384k` four runs PASS (pools 5, 0 kv refusals, 0 crashes; convened turns 49 to 256 s); `kv3-nopolykv` PASS, 0 pools; `omni-council-idle` PASS first time (convened 200 s, all five roles, kv refusals 44, 0 crashes).
- **Before (`v0.40.15-xollama.1` dry-run draft, run 42472365086, head `00db0731b`, payload `e266639c`, 2026-11-08, c14 r11):** `kv3-384k` four runs PASS (pools 5, 0 kv refusals, 0 crashes; convened turns 38 to 270 s); `kv3-nopolykv` PASS, 0 pools; `omni-council-idle` FAIL once on the convened turn (the planner answered alone, `roles=[planner]`, the direct-route case seen on c14 r4/r5 and on r10's run 3), then two re-runs PASS (convened 202 and 236 s, kv refusals 38 and 31, 0 crashes).
- **Before (`v0.40.14-rc.1.xollama` dry-run draft, run 41648907356, head `05ca7de47`, 2026-11-03, c14 r9):** `kv3-384k` four runs PASS (convened turns 152 to 354 s, second turns 205 to 279 s); `kv3-nopolykv` PASS; `omni-council-idle` PASS; 0 crashes.
- **Before (`v0.40.13-xollama.2` dry-run draft, run 41609845061, 2026-11-03, c14 r8):** `kv3-384k` four runs PASS, pools 5 and 0 kv refusals each (convened turns 54 to 221 s); `kv3-nopolykv` PASS, 0 pools; `omni-council-idle` PASS through the unpooled turn, 30 room refusals, each waited out (expected for that tag); 0 crashes; 0 foreign files.

### G6. Media on Linux

- **Where:** solidPC, side server on the media store
  (`/srv/ml/media-store/models`; the test models are mirrored in
  `/shared/dev/opencoti/.opencoti/models/media`, never downloaded again).
- **Steps:** `scripts/gates/speech-linux.sh` (eight voices over four speech
  models, each mp3 transcribed back by Whisper) and
  `scripts/gates/video-linux.sh` (Wan2.1 and Wan2.2, frames counted by
  `ffprobe`).
- **Expected:** every clip `http=200`, an mp3, and the transcription reads the
  sentence back ("The first ship came in at dawn."); each video `completed`
  with every frame the template asks for.
- **Baseline:** speech 8 of 8; video 33 of 33 frames on both models.

- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** speech 8/8 (each clip transcribed back), Wan2.1 68 s and Wan2.2 47 s, 33 frames each; 0 crash lines.
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** speech and video on the pinned r35 (`linux-all.sh`): SPEECH-DONE, VIDEO-DONE, no failure.
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** speech 8/8 transcribed back (kokoro x2, supertonic x2, kittentts, outetts, outetts-voices x2), 0 crash lines; video `wan2.1:t2v-1.3b` and `wan2.2:ti2v-5b` completed, 33 frames each.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** speech 8/8 transcribed back, 0 crash lines; Wan2.1 and Wan2.2 `completed`, 33/33 frames each.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973):** speech 8/8 transcribed back, 0 crash lines; Wan2.1 and Wan2.2 `completed`, 33/33 frames each.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973):** speech 8/8 transcribed back, 0 crash lines; video wan2.1 33 frames in 71 s, wan2.2 33 frames in 47 s.
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973, 3090):** speech, every clip transcribed back (`SPEECH-DONE`), video (`VIDEO-DONE`).
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, 3090):** speech, every clip transcribed back (`SPEECH-DONE`), video (`VIDEO-DONE`).
- **Before (`v0.40.19-xollama.2` dry-run draft, run 47378563207, head `e486438e2`, payload `9f188137`, 2026-12-04, c14 r24, llama.cpp b12734, 3090):** speech 8 of 8 transcribed back; video `wan2.1` t2v-1.3b 33 frames in 68 s, `wan2.2` ti2v-5b 33 frames in 47 s; 0 crash lines.
- **Before (`v0.40.19-xollama.1` dry-run draft, run 46399263418, head `b8af09367`, payload `3961f601`, 2026-11-30, c14 r22, llama.cpp b12734, 3090):** speech 8 of 8 transcribed back; video `wan2.1` 33 frames in 72 s, `wan2.2` 33 frames in 49 s; 0 crash lines.
- **Before (`v0.40.19-rc.1.xollama` dry-run draft, run 46170762369, head `55ed03770`, payload `13f87ccd`, 2026-11-28, c14 r21, llama.cpp b12734, 3090):** speech 8 of 8 transcribed back; video `wan2.1` t2v-1.3b 33 frames in 71 s, `wan2.2` ti2v-5b 33 frames in 50 s; 0 crash lines.
- **Before (`v0.40.17-rc.1.xollama` first dry-run draft, run 44954357653, head `01caf80be`, payload `1690dc3a`, 2026-11-21, 3090, c14 r18):** speech all voices round-tripped, 0 crash lines; video PASS. Stands for the second draft (media is its own process).
- **Before (`v0.40.16-xollama.2` dry-run draft, run 44529456338, head `e82a07fc1`, payload `74f198bf`, 2026-11-19, 3090, c14 r17):** speech 8/8 (each clip transcribed back), 0 crash lines; `wan2.1:t2v-1.3b` 33 frames in 80 s, `wan2.2:ti2v-5b` 33 frames in 49 s.
- **Before (`v0.40.16-xollama.1` dry-run draft, run 43929833321, head `288686881`, payload `b1ba3c82`, 2026-11-16, 3090, c14 r16):** speech 8/8 (each clip transcribed back), 0 crash lines; `wan2.1:t2v-1.3b` 33 frames in 72 s, `wan2.2:ti2v-5b` 33 frames in 49 s; 0 foreign files.
- **Before (`v0.40.15-xollama.4` dry-run draft, run 43823885492, head `f8aa64d8d`, payload `6eb1bfd4`, 2026-11-16, 3090, c14 r15):** speech 8/8 (counted: eight 200s, each clip transcribed back), 0 crash lines; `wan2.1:t2v-1.3b` 33 frames in 71 s, `wan2.2:ti2v-5b` 33 frames in 50 s; 0 foreign files. Not re-run on `9465e5431` / `359717813`: no media path moved.
- **Before (`v0.40.15-xollama.3` dry-run draft, run 42766782065, head `d9a6880fc`, payload `6eb1bfd4`, 2026-11-10, 3090, c14 r15):** speech 8/8, each clip transcribed back; `wan2.1:t2v-1.3b` 33 frames in 71 s, `wan2.2:ti2v-5b` 33 frames in 50 s. The first pass had 7/8: the media engine was given port 8787, which Docker's readarr holds on 0.0.0.0 (solidPC's local port range starts at 1024), and `/health` read readarr's page (bug-352, fixed in the next release; owner 2026-11-10); the script printed SPEECH-DONE regardless.
- **Before (`v0.40.15-xollama.2` dry-run draft, run 42495737455, head `f775e5082`, payload `19cd8db1`, 2026-11-08, 3090, c14 r12):** speech 8/8, each clip transcribed back; `wan2.1:t2v-1.3b` 33 frames in 72 s, `wan2.2:ti2v-5b` 33 frames in 49 s.
- **Before (`v0.40.15-xollama.1` dry-run draft, run 42472365086, head `00db0731b`, payload `e266639c`, 2026-11-08, 3090, c14 r11):** speech PASS, each clip transcribed back; `wan2.1:t2v-1.3b` 33 frames in 72 s, `wan2.2:ti2v-5b` 33 frames in 49 s.
- **Before (`v0.40.14-rc.1.xollama` dry-run draft, run 41648907356, head `05ca7de47`, 2026-11-03, 3090, c14 r9):** speech 8/8, each transcribed back; `wan2.1` 33 frames 71 s, `wan2.2` 33 frames 50 s; `sfx.sh` PASS (decode 86.9 idle, 86.0 beside a clip, 99 %); `media-combined.sh` PASS (59.2 tok/s during the image, 87.0 after, repeat identical); 0 crash lines.
- **Before (`v0.40.13-xollama.2` dry-run draft, run 41609845061, head `29c625bc6`, 2026-11-03, 3090, c14 r8):** speech 8/8, each transcribed back; `wan2.1` 33 frames 71 s, `wan2.2` 33 frames 49 s; `sfx.sh` PASS (decode 86.6 idle, 86.3 beside a clip, 100 %); `media-combined.sh` PASS; 0 crash lines.
- **Before (`v0.40.13-xollama.1` tree `648f3fa6b`, 2026-11-01, 3090, c14 r5, the delta):** speech 8/8 with each clip transcribed back, `wan2.1` 33 frames 71 s, `wan2.2` 33 frames 49 s; `sfx.sh` PASS (load + 2 s clip 16.9 s, loaded 5.1 s, decode 86.7 idle, 86.2 beside a clip, 99 %); `media-combined.sh` PASS; opencoti's `media-only-boot-gate.sh` 6 flags pass; `--print-features` carries all 79 pin rows.
- **Before (`v0.40.12-rc.1.xollama` tree `2a7c49b88`, 2026-10-28, 3090, c13 r6):** speech 8 of 8, each read back as "The first ship came in at dawn" (transcription through the v0.40.12 `mediaTranscriptionMiddleware`); Wan2.1 33 frames in 71 s, Wan2.2 33 frames in 49 s; 0 crash lines; 0 foreign files. It first failed: the store root `/srv/ml/media-store/models` was `root:root 755` and still in the pre-v0.40 layout, so the server, running as `ollama`, could not create `manifests-v2/` (speech 500, video 404; bug-338). The store root is now `ollama:ollama 2775`. Pass `MSTORE=/srv/ml/media-store/models`, not its parent.

### G7. Vulkan on Linux, through the image

- **Where:** solidPC, the Renoir integrated GPU, in a container of the image
  under test with the GPU's render node passed in (`/dev/dri/renderD129`).
  Since 2026-10-10: the host's own Vulkan drivers (RADV 20.3.5, amdgpu-pro
  20.40) are refused by the engine since c10, so on the host this gate could
  only show the refusal. The image carries Mesa's drivers
  (`mesa-vulkan-drivers`, `Dockerfile.xollama`), and the container is how a
  user in that position runs it.
- **Steps:** `IMAGE=<image> scripts/gates/vulkan-linux.sh`: the device list,
  four 512-token runs (`bench.sh`), `/api/engine?endpoint=props` and `kv`
  twice with the model loaded, one more generation. The container has its own
  store (`VKSTORE`, default `/srv/ml/gates/vkstore`) and is removed at the end.
- **Expected:** the GPU listed with backend Vulkan and engine opencoti, every
  layer offloaded, `props` and `kv` answer 200, the generation after them
  works, `crash lines in the server log (want 0): 0`. With no device passed
  the list is empty: llvmpipe is never a GPU.
- **Baseline:** 38.3 to 38.9 tok/s (`qwen2.5:1.5b`, Mesa 25.2.8 RADV, 29/29
  layers), 200 on all four polls, 38.9 after them; measured 2026-10-10 on the
  published `:dev` image of `cb6b910b0` (engine c10 r3 `2610090401001`), 37.8
  on the first run. On the host before the refusal: 33.5 tok/s.

- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** Renoir iGPU through the image 40.0-40.2 tok/s, props/kv 200, 0 crash lines. New: a q8_0 K/V cache with flash attention on the same device (RADV, no coopmat): two 256-token answers, coherent, 39.6-39.7, 0 crash lines. The r38 and r39 images alternating in one sitting: 39.0-40.2 vs 39.5-40.2 (r38's 41.8-42.1 on 2026-12-26 was the host's state that day).
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** the published image on the Renoir iGPU, `qwen2.5:1.5b` 512 tokens, 29/29 layers: 37.9 to 40.2 tok/s under a backup's I/O load (load average up to 71); alternated with the published `v0.40.25-xollama` image (r32) on one host: r35 40.6 to 40.8 and 37.2 to 40.4, r32 39.4 to 40.6 and 40.5 to 40.6; /props and /kv 200, 0 crash lines; embedder back on the iGPU after each run.
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** the `:0.40.24-dev.f9681c3f-amd64` image on the Renoir iGPU (embedder on the CPU, reset after): `qwen2.5:1.5b` 40.0 to 40.4 tok/s, greedy 40.4, props/kv 200, 40.8 after the polls, 0 crash lines.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** image `0.40.21-dev.7efcff04-amd64` (docker-release 48824431127), embedder on the CPU and reset after: Renoir iGPU Vulkan, 29/29 layers, `qwen2.5:1.5b` 40.4 to 40.9 tok/s, greedy 40.8, props/kv 200 twice, generation after them 41.2, 0 crash lines.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973, image `0.40.21-dev.4a906c13-amd64`, embedder on the CPU and reset after):** Renoir iGPU Vulkan, 29/29 layers, `qwen2.5:1.5b` 40.4 to 41.0 tok/s, props/kv 200 twice, generation after them 41.0, 0 crash lines.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973, image `0.40.21-dev.5ae408dc`, embedder on the CPU and reset after):** Renoir iGPU `qwen2.5:1.5b` 41.1 to 41.6 tok/s, greedy 41.3, props/kv 200, 40.9 after the polls, 0 crash lines. A first run read 35.1 to 40.4 during an md2 RAID check plus urbackup on the host; the re-run is the row.
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973, `:0.40.21-dev.3ea2cf6c` from docker-release run 47668209537, Renoir iGPU, embedder moved to the CPU and reset):** `qwen2.5:1.5b` 512 tokens 40.9 to 42.0 tok/s (greedy 39.8), 177 tokens after the polls 42.8; `/props` and `/kv` 200; 0 crash lines.
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, `:0.40.21-dev.19428fa0`, Renoir iGPU, embedder moved to the CPU and reset):** `qwen2.5:1.5b` 512 tokens 39.9 to 40.9 tok/s, 177 tokens after the polls 40.5; exit 0.
- **Before (`:0.40.19-dev.e486438e-amd64`, docker-release 47385460186, 2026-12-04, c14 r24; the claude-hooks embedder moved to the CPU and reset after, status vulkan RENOIR):** RADV Renoir, `qwen2.5:1.5b` 29/29 layers, 41.4 to 42.0 tok/s (512 tokens), 42.6 after the `/props` and `/kv` polls (200 each), 0 crash lines.
- **Before (`:0.40.19-dev.e1680474-amd64`, docker-release 46439666145, 2026-11-30, c14 r22; the claude-hooks embedder moved to the CPU and reset after):** RADV Renoir, `qwen2.5:1.5b` 29/29 layers, 38.7 to 41.4 tok/s (512 tokens), after the `/props` and `/kv` polls 42.6; 0 crash lines.
- **Before (`:0.40.19-dev.55ed0377-amd64`, docker-release 46171253510, 2026-11-28, c14 r21; the claude-hooks embedder moved to the CPU and reset after):** RADV Renoir, `qwen2.5:1.5b` 29/29 layers, 39.6 to 40.0 tok/s (greedy 40.0, 40.0 after the `/props` and `/kv` polls); the device line now carries `pci=0000:18:00.0` (r21); 0 crash lines.
- **Before (`:0.40.17-dev.bb1301f5-amd64`, docker-release 44963751152, 2026-11-22, c14 r18, vulkan r17's file):** RADV Renoir, `qwen2.5:1.5b` 29/29 layers on Vulkan0, 35.3–40.4 tok/s (greedy 37.1), `/props` and `/kv` 200 with the model loaded, 256 tokens after the polls at 35.2, 0 crash lines.
- **Before (`:0.40.16-dev.e82a07fc-amd64`, docker-release 44530144570 (amd64 leg re-run once: an Ubuntu mirror refused the connection), 2026-11-19, c14 r17, vulkan `2611061722001`, under `solidpc:quiet`):** RADV Renoir, `qwen2.5:1.5b` 38.6 to 40.5 tok/s, greedy 40.1, 39.6 after the polls, 29/29 layers, 0 crash lines. The first pass at a load of 31 to 37 read 25.8 to 26.7.
- **Before (`:0.40.16-dev.28868688-amd64`, docker-release 43929948826, 2026-11-16, c14 r16, vulkan `2611061722001`):** RADV Renoir, `qwen2.5:1.5b` 39.7 to 40.2 tok/s, greedy 39.8, 40.0 after the polls, 29/29 layers, 0 crash lines.
- **Before (`:0.40.15-dev.d9a6880f-amd64`, docker-release 42767245785, 2026-11-10, c14 r15, vulkan `2611061722001`):** RADV Renoir, `qwen2.5:1.5b` 38.9 to 39.5 tok/s, greedy 39.4, 39.6 after the polls, 0 crash lines. Prompt 290 to 295 tok/s on every run (r14: about 1900 from run 2): an identical repeat now re-evaluates its last prompt ubatch (0850), and this prompt fits in one.
- **Before (`:0.40.15-dev.f775e508-amd64`, docker-release 42496981647, 2026-11-08, c14 r12, vulkan `2611061722001`):** RADV Renoir 29/29 layers, `qwen2.5:1.5b` 39.6 to 40.0 tok/s, greedy 38.1, `/props` and `/kv` 200 x4 with the model on Vulkan, 39.6 after the polls, 0 crash lines.
- **Before (`:dev` of `00db0731b`, docker-release 42472601000, 2026-11-08, c14 r11, vulkan `2611061722001`):** RADV Renoir, `qwen2.5:1.5b` greedy 37.1 tok/s, `/props` and `/kv` 200 x4 with the model on Vulkan, 38.1 after the polls, 0 crash lines. The r10 run (`:dev` of `9e529884c`): 29/29 layers, 39.0 to 40.0.
- **Before (`:dev` of `05ca7de47`, docker-release 41651479633, 2026-11-03, c14 r9, vulkan `2611030129001`):** RADV Renoir 29/29 layers, 38.8 to 40.0 tok/s, props/kv 200 four times, 40.2 after the polls, 0 crash lines.
- **Before (`:dev` of `29c625bc6`, docker-release 41610230474, 2026-11-03, c14 r8, vulkan `2611030129001`):** RADV Renoir 29/29 layers, 39.4 to 39.9 tok/s, props/kv 200 four times, 36.1 after the polls, 0 crash lines. Targeted (`scripts/gates/vulkan-mlock.sh`, `XOLLAMA_ENGINE_ARGS="--no-mmap --mlock"`, `qwen3:4b` with 2.2 GiB in `Vulkan_Host`): r8 "mlock: Vulkan_Host buffer is 3 pieces …, each locked", 256 tokens at 12.9 tok/s; the released `.1` image (r5) aborts the load, `GGML_ASSERT(addr) failed` at `llama-mmap.cpp:856`.

### G8. Windows, the engine beside an installed xOllama

- **Where:** eleven2go (RTX 3090, RX 9070 XT, Radeon integrated GPU; AMD
  Software 26.9.2 or later, see `README.md`). Check the AMD driver version
  first: on 26.8.1 the RX 9070 XT part can hang the display driver and freeze
  the machine, so say so before running it there.
- **Steps:** stage the pinned Windows files in a directory of their own,
  cross-build the tree's `xollama.exe`
  (`CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++ GOOS=windows GOARCH=amd64 go build -ldflags '-s -w'`),
  then `scripts/gates/windows-side.ps1` and `scripts/gates/windows-speech.ps1`,
  each sent on stdin
  (`ssh eleven2go 'powershell -NoProfile -ExecutionPolicy Bypass -Command -' < script.ps1`).
  Unload a model (`keep_alive: 0`) before stopping a server, except in part E,
  where the kill is the test.
- **Expected:** A. each device prints a stable id (a PCI ID or `uuid:`); B.
  RTX 3090 on CUDA, four 512-token runs; C. RX 9070 XT on Vulkan pinned by
  name, `props` and `kv` 200, a generation after 120 s idle, the card `OK` and
  no new dump in `C:\Windows\LiveKernelReports`; E. the server killed with the
  model loaded: no engine left within a second or two, card `OK` 40 s later;
  D. the integrated GPU, every layer offloaded; speech: four models
  transcribed back; at the end 22434 and 11434 still listening.
- **Baseline:** 3090 123.4 to 123.8 tok/s; 9070 XT 100.8 cold, 103.1 to 103.3
  warm, polls 200, idle clean; engine gone 848 ms after the kill; integrated
  GPU 5.3 tok/s, 37/37 layers; speech 4 of 4; the Vulkan library says "abi
  ggml 41ba479c24d7 matches this engine"; ten `POST /shutdown` and reopen
  cycles clean.
- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** 9070 XT 103.9-104.0 (104.5 after 120 s idle), kill leaves no engine (864 ms), iGPU 5.5-5.6, cuda and vulkan abi `49fb5bbff11a`, 3090 129.7-129.9 (G9's measure); speech 4/4 on the staged r39 Windows engine, media abi `494241b8`.
- **Before (`v0.40.25-xollama.2`, PR #104, head `a13e7a8d7`, dry-run runs 51660650662 (`bfe52791d`) and 51663687334, merge `7a929fd48` (tree = the head's), release runs 51669439532 (hosted macos not acquired, cancelled) and 51673013251 (`macos=local`: the Mac mini's build), payload `b6832666` (= `.1`'s), 2026-12-24, opencoti c14 r35):** the dry run's `xOllamaSetup.exe` over `.1` on eleven2go in 44 s, version `0.40.25-xollama.2`, PAYLOAD_ID `b6832666`, 3090 and 9070 XT listed on opencoti; qwen3:8b on the 3090 through the installed server 130.0 to 130.2 tok/s (512 tokens x4; `.1` 129.2 to 129.9). Reduced on the impact analysis: the change is the Linux scheduler only and the Windows payload is `.1`'s.
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** the draft installer over `.1`'s r34 draft (43 s, result 0), `windows-side.ps1`: 3090 129.2 to 129.9 tok/s, 9070 XT 102.3 to 104.6, iGPU 5.3 then 5.7 on a re-run (r34 5.6), server killed with the model on the 9070 XT leaves no engine (664 ms), cards OK, dumps +0; ABI `49fb5bbff11a` matches on CUDA and Vulkan; engine 2612241115001; speech with the staged r35 Windows engine PASS.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** eleven2go, the draft's install (`windows-side.ps1`): A ids stable; B 3090 CUDA 129.2 to 129.4; C 9070 XT Vulkan 104.2 to 104.5, after 120 s idle 104.8, props/kv 200, card OK, dumps +0; E engines 0 after 425 ms; D iGPU 6.0, 37/37; CUDA and Vulkan abi `2e90213d` match, engine 2612200122001. Speech not run (no media path moved).
- **Before (`v0.40.24-xollama.2`, PR #100, head `df81be830`, dry-run run 50572282603, merge `5068d2e36` (tree = the head's), release run 50589328625, payload `57e180c6`, 2026-12-20, opencoti c14 r32 (engine 2612200122001, cuda/cuda12/sbsa rebuilt, ABI `2e90213d` unchanged; vulkan, macos, media, membw r31's bytes), llama.cpp b13448):** eleven2go, the draft's installer over `.1` in 46 s: B RTX 3090 CUDA (the r32 DLL) 126.8 to 129.3 tok/s; C RX 9070 XT Vulkan 102.4 to 104.4 (104.4 after 120 s idle), props/kv 200, card OK, dumps +0; E engines 0 after 643 ms; D iGPU 5.3, 37/37; CUDA and Vulkan abi `2e90213d` match, engine 2612200122001; the KV precision tail served on CUDA, 118.7 tok/s.
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** eleven2go on the draft's installed engine (`windows-side.ps1`): A ids stable; B RTX 3090 CUDA `qwen3:8b` 128.7 to 129.2 tok/s; C RX 9070 XT Vulkan 102.3 cold, 103.1 to 103.5, 104.4 after 120 s idle, props/kv 200, card OK, dumps +0; E engines 0 after 647 ms, card OK; D iGPU 5.3, 37/37; CUDA and Vulkan abi `2e90213d` match; speech 4/4 on the pinned engine (media abi `b099409b` matches). The engine reads RAM bandwidth from the membw service (`utilisation from the opencoti membw service (source 1, PM table 0x620205, theoretical peak 102.4 GB/s)`).
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** eleven2go on the installed rc.1's engine: A every device a stable id; B 3090 CUDA 128.2 to 128.4 tok/s at 512; C 9070 XT Vulkan by name 104.2 to 104.3, props/kv 200, 104.7 after 120 s idle, card OK, dumps +0; E killed with the model loaded: 0 engines after 641 ms, card OK 40 s later; D iGPU 5.4, 37/37 layers; speech 4/4 transcribed back on the pinned engine (sha256 = pin); 22434 and 11434 listening.
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** eleven2go beside the installed draft (`windows-side.ps1`): A ids stable; B RTX 3090 CUDA `qwen3:8b` 128.2 to 128.4 tok/s; C RX 9070 XT Vulkan 104.2 to 104.3, props/kv 200, 104.6 after 120 s idle, card OK, dumps +0; E engines 0 after 644 ms, card OK; D iGPU 5.5, 37/37; abi `c79f552c` matches. Speech not run (media unchanged).
- **Before (`v0.40.22-xollama.3`, PR #94, head `e53add5e0`, dry-run run 49561273402, merge `6cf4d6ee3` (tree = the head's), release run 49632207760, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** eleven2go, the draft's full installer over `v0.40.22-xollama.2` result 0 in 46 s, version `0.40.22-xollama.3`, `PAYLOAD_ID` `9f3dbb8e`, 22434 and 11434 listening (11434's pid and start time unchanged); devices: CUDA 3090, Vulkan iGPU, RX 9070 XT and the 3090. `qwen3:8b` 512 tokens x5 on opencoti: RTX 3090 CUDA 126.2 cold, 128.0 to 128.4 warm; RX 9070 XT Vulkan 84.1 cold warming to 100.7 / 103.3; iGPU Vulkan 5.3; no WARN or ERROR line; every display OK. The draft's update installer result 0 in 6 s, version and payload unchanged, 512 tokens on the 3090 128.5 / 128.4, 11434 untouched.
- **Before (`v0.40.22-xollama.2`, PR #93, head `6a5e6f1b6`, dry-run run 49416449521, merge `1b057fa1c` (tree = the head's), release run 49426962693, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** eleven2go, the draft's full installer over `v0.40.22-xollama.1` result 0 in 50 s, `PAYLOAD_ID` `9f3dbb8e`, AMD driver 32.0.32029.2010: A ids stable; B RTX 3090 CUDA `qwen3:8b` 128.3 to 128.4 tok/s; C RX 9070 XT Vulkan 83.8 to 100.2 warming up, 104.4 after 120 s idle, props/kv 200, card OK, dumps +0; E engines 0 after 652 ms, card OK; D iGPU 5.3, 37/37; CUDA and Vulkan abi `c79f552c` match; 22434 and 11434 listening. Install check: 512 tokens through the installed server 103.6 tok/s, on the RX 9070 XT (the host's GPU settings rank it first; `.1`'s 128.4 landed on the 3090); the draft's update installer result 0 in 6 s, 103.3.
- **Before (`v0.40.22-xollama.1`, PR #92, head `ae3a2e0a1`, dry-run run 49246974721, merge `28a80655c` (tree = the head's), release run 49340238719, payload `9f3dbb8e` (unchanged), 2026-12-14, c14 r30 unchanged, llama.cpp b13085):** eleven2go, the draft's full installer over `v0.40.22-xollama` result 0 in 44 s, `PAYLOAD_ID` `9f3dbb8e`, AMD driver 32.0.32029.2010: A ids stable; B RTX 3090 CUDA `qwen3:8b` 128.2 to 128.3 tok/s; C RX 9070 XT Vulkan 104.4 to 104.5, props/kv 200, 105.0 after 120 s idle, card OK, dumps +0; E engines 0 after 421 ms, card OK; D iGPU 5.4, 37/37; CUDA and Vulkan abi `c79f552c` match; 22434 and 11434 listening. The install check: 512 tokens through the installed server 128.4 tok/s; the draft's update installer result 0 in 6 s. Speech not run: no media path changed (the speech part of G8 belongs to the media row).
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** eleven2go, the draft: 3090 CUDA 125.1 to 128.2 tok/s, 9070 XT Vulkan 104.1 to 104.7, iGPU 5.9 tok/s with 37/37 layers; kill test: no engine left 425 ms after the server; speech 4/4.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** eleven2go, the draft's full installer result 0 in 46 s, `PAYLOAD_ID` `f9117046`, AMD driver 32.0.32029.2010: A ids stable; B RTX 3090 CUDA `qwen3:8b` 128.1 to 128.4 tok/s; C RX 9070 XT Vulkan 102.2 cold, 103.1 to 103.5, 104.5 after 120 s idle, props/kv 200, card OK, dumps +0; E engines 0 after 858 ms, card OK; D iGPU 5.3, 37/37; CUDA and Vulkan abi `c79f552c` match; speech 4/4 (media abi `b099409b` matches); the draft's update installer result 0 in 4 s; 22434 and 11434 listening.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973, eleven2go, the draft's full installer result 0 in 46 s, `PAYLOAD_ID` `6ba68915`):** A ids stable; B RTX 3090 CUDA `qwen3:8b` 126.2 to 128.2 tok/s; C RX 9070 XT Vulkan 104.1 to 104.4, 104.7 after 120 s idle, props/kv 200, card OK, dumps +0; E engines 0 after 848 ms, card OK; D iGPU 5.6, CUDA and Vulkan abi `c79f552c` match; speech 4/4; 22434 and 11434 listening. Qwen4-35B-A3B UD-IQ3_S through the installed app, r28 (`.2`) then r29: auto drafter on the 9070 XT dropped on r28 (`kv_spilled`, 34.5-38.1 tok/s), kept on r29 (49.2-56.8), depth probe verdict 2 saved; explicit depth 3 identical text 4/4 on both cards on r29 (r28 varied). Single-prompt acceptance moved 83 -> 69 % with the text; opencoti's 8-prompt A/B: r28 = r29 (CUDA 68.9/68.6 %, Vulkan 68.5/68.3 %).
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973, eleven2go, the draft installed):** A ids stable; B RTX 3090 CUDA `qwen3:8b` 128.2 to 128.3 tok/s; C RX 9070 XT Vulkan 102.3 cold, 103.0 to 103.6, props/kv 200, 104.5 after 120 s idle, card OK, dumps +0; E engines 0 after 432 ms; D iGPU 5.3, 37/37; CUDA and Vulkan abi `c79f552c` match; speech 4/4. Dry run 1 (r27, payload `9b872fdb`): 128.1 to 128.4, 104.2 to 104.4, 422 ms, iGPU 5.9; its watchdog Warn did not recur.
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973, eleven2go, the draft's full installer result 0 in 43 s, `PAYLOAD_ID` `c96b8b09`):** RTX 3090 CUDA `qwen3:8b` 128.2 to 128.6 tok/s; RX 9070 XT Vulkan 104.2 to 104.5, 105.0 after 120 s idle, card OK, dumps +0; kill with the model loaded: engines 0 after 649 ms; Radeon iGPU 5.4, 37/37; CUDA and Vulkan abi `bac5050d` match; speech 4/4 on the staged engine. On the install: `X-Context-Window` 282, `placement` 8192, a reply past its window 700 tokens.
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, eleven2go):** RX 9070 XT 512 tokens 104.2 to 104.4 tok/s, after idle 256 at 104.8, card OK, dumps +0; iGPU 5.4; ggml abi matches. On the installed app: a plain model's `X-Context-Window` 282 streamed and not, `placement` 8192/4096 granted 8192.
- **Before (`v0.40.21-rc.1.xollama` dry-run draft, run 47489598980, head `657a6df5c`, payload `a77b7945`, 2026-12-05, c14 r24, llama.cpp b12973, eleven2go):** RX 9070 XT 512 tokens 104.2 to 104.5 tok/s, after 120 s idle 256 at 73.6; the kill with the model loaded leaves 0 engines after 651 ms, card OK, dumps +0; Radeon iGPU (pin integrated) 5.3 tok/s, 37/37 layers; engine and libraries load from the install's `engines\` with matching ggml abi.
- **Before (`v0.40.19-xollama.2` dry-run draft, run 47378563207, head `e486438e2`, payload `9f188137`, 2026-12-04, c14 r24, llama.cpp b12734, eleven2go, the draft's full installer, PAYLOAD_ID `9f188137`, engine `41D645BA` = the pin):** RTX 3090 CUDA `qwen3:8b` 128.5 to 128.7 tok/s; RX 9070 XT Vulkan 102.1 to 103.7, 104.8 after 120 s idle, card OK, dumps +0; server killed with the model loaded: engines 0 after 439 ms; Renoir iGPU 5.3 tok/s, 37/37 layers; speech 4/4 on the staged engine; sfx two clips identical (`F7ABA17D`); the update installer result 0 in 4 s.
- **Before (`v0.40.19-xollama.1` dry-run draft, run 46399263418, head `b8af09367`, payload `3961f601`, 2026-11-30, c14 r22, llama.cpp b12734, eleven2go, the draft's full installer result 0 in 41 s, PAYLOAD_ID `3961f601`, engine `2272ED8D` = the pin; RTX 3090 32.0.16.2140, RX 9070 XT 32.0.32029.2010):** device ids stable; 3090 CUDA `qwen3:8b` 130.0 to 130.3 tok/s; 9070 XT Vulkan 103.9 to 104.2, `/props` and `/kv` 200, after 120 s idle 104.7, card OK, dumps +0; kill with the model on the 9070 XT: engines 0 after 650 ms, card OK, dumps +0; Radeon iGPU 5.6 (37/37); abi `bac5050d` matches; speech 4/4; 22434 and 11434 listening.
- **Before (`v0.40.19-rc.1.xollama` dry-run draft, run 46170762369, head `55ed03770`, payload `13f87ccd`, 2026-11-28, c14 r21, llama.cpp b12734, eleven2go, the draft installed, engine `F5CACEFD` = the pin):** 3090 CUDA `qwen3:8b` 129.0 to 130.5 tok/s; RX 9070 XT Vulkan 99.9 to 103.7; Radeon iGPU 5.3 (37/37); kill with a model on the 9070 XT: the card OK, dumps +0; speech 4/4; sfx 2 clips identical (seed 42); the think-budget ollama on 11434 untouched.
- **Before (`v0.40.17-rc.1.xollama` second dry-run draft, run 44959497546, head `bb1301f55`, payload `1690dc3a`, 2026-11-22, eleven2go, c14 r18; the draft installed, the engine side by side):** installers match `sha256sum.txt`, full install 0, update 0, `PAYLOAD_ID` `1690dc3a`; 3090 CUDA 124.2–124.9, RX 9070 XT Vulkan 102.6–102.8 (103.4 after idle, card OK, dumps +0), iGPU 5.4; speech 4 voices through whisper, sound effects seed-identical (sha `F7ABA17D`). First draft the same (124.4 / 102.9). Targeted #2362: (a) `num_gpu 99` too big for the 9070 XT with gemma4 on the 3090: evicted and placed on CUDA0 (both drafts); (b) the same model pinned to the 9070 XT: first draft `/api/ps` 100% (16.25 of 16.25 GiB), no Warn — bug-362, the engine's renumbered device; second draft 15.06 of 16.25 GiB (93%) and the overcommit Warn (over 1.2 GiB); (c) `shift:false` between two default requests: one runner, load 0.0 s. The control `.2` was not re-run: mail #2362 is its measurement.
- **Before (`v0.40.16-xollama.2` dry-run draft, run 44529456338, head `e82a07fc1`, payload `74f198bf`, 2026-11-19, eleven2go, c14 r17; `PAYLOAD_ID` `74f198bf`, engine sha256 `9f078205`... = the pin):** full installer and update installer result 0 (the installers' hashes checked on the host first); RTX 3090 CUDA `qwen3:8b` 120.6 to 124.7 tok/s; RX 9070 XT Vulkan 100.9 to 102.2, 102.9 after idle; server killed with the model loaded, engine gone in 874 ms, card OK, 0 dumps; iGPU 5.3; speech 4/4 on the staged engine, sfx clip identical twice (`F7ABA17D`). One eleven2go window, 14:23 to 14:34.
- **Before (`v0.40.16-xollama.1` dry-run draft, run 43929833321, head `288686881`, payload `b1ba3c82`, 2026-11-16, eleven2go, c14 r16; `PAYLOAD_ID` `b1ba3c82`, engine sha256 `e4f34a99` = the pin):** full installer and update installer result 0; RTX 3090 CUDA `qwen3:8b` 123.9 to 124.5 tok/s; RX 9070 XT Vulkan 102.5 to 102.8, 103.2 after 120 s idle; server killed with the model loaded, engine gone in 870 ms, card OK, 0 dumps; iGPU 5.4; speech 4/4 on the staged engine, sfx clip identical twice (`F7ABA17D`). One eleven2go window, 20:46 to 20:56, then the head check 21:00 to 21:05.
- **Before (`v0.40.16-rc.1.xollama` dry-run draft, run 43855423190, head `653206507`, payload `653d5466`, 2026-11-16, eleven2go, c14 r15; `PAYLOAD_ID` `653d5466`, engine sha256 `6ca3cad2` = the pin):** RTX 3090 CUDA `qwen3:8b` 124.2 to 124.6 tok/s; RX 9070 XT Vulkan 102.2 to 102.5, 103.0 after 120 s idle; server killed with the model loaded, engine gone in 664 ms, card OK, 0 dumps; iGPU 5.6; stock llama-server (the b12177 Windows CPU runtime with upstream's CUDA) on a side port, `qwen3:8b` on the 3090 124.2 / 125.9, 37/37 layers. Speech and sfx not run (media unchanged). Shared one eleven2go window with G9: 12:31 to 12:47.
- **Before (`v0.40.15-xollama.4` dry-run draft, run 43823885492, head `f8aa64d8d`, payload `6eb1bfd4`, 2026-11-16, eleven2go, c14 r15; `PAYLOAD_ID` `6eb1bfd4`, engine sha256 `6ca3cad2` = the pin, Vulkan DLL `b8f44b9a`):** RTX 3090 CUDA `qwen3:8b` 124.1 to 124.4 tok/s; RX 9070 XT Vulkan 102.4 to 102.6, 103.0 after 120 s idle; `/props` and `/kv` 200; server killed with the model loaded, engine gone in 665 ms, card OK, 0 dumps; iGPU 5.4; speech 4/4 transcribed back; sfx two clips identical; the update installer Ready in 4 s. The owner's cases (mails #2307-#2310) on their store: the IQ2 drafter tag at 32768 then 256000 on CUDA0 (`num_batch` 1024 then 512 from auto, predicted 12.7 / 15.1 GiB, took 10.9 / 15.1, 208.6 / 207.1 tok/s), a delete of a loaded copy unloaded it (0 MiB used). The device table re-checked on the `359717813` draft (run 43841157185): CUDA0 11.9 GiB free under the 32k load, 7.7 GiB under the 256k one, 22.8 after the delete (it read 22.8 under both loads on `f8aa64d8d` and `9465e5431`). The Vulkan copy of the 3090 (Vulkan1) still reads its listing, 23.0 GiB: a runner reports for the backend it runs on.
- **Before (`v0.40.15-xollama.3` dry-run draft, run 42766782065, head `d9a6880fc`, payload `6eb1bfd4`, 2026-11-10, eleven2go, c14 r15; `PAYLOAD_ID` `6eb1bfd4`, engine sha256 `6ca3cad2` = the pin, Vulkan DLL `b8f44b9a` = r14's):** 3090 124.2 to 124.7, 9070 XT 102.6 to 102.7 (103.2 after idle), engines gone 841 ms after a kill, iGPU 5.4, speech 4/4, sfx identical (`F7ABA17D`), update installer result 0.
- **Before (`v0.40.15-xollama.2` dry-run draft, run 42495737455, head `f775e5082`, payload `19cd8db1`, 2026-11-08, eleven2go, c14 r12; the draft installed in 40 s, `PAYLOAD_ID` `19cd8db1`, engine sha256 `0da9ee14` = the pin, Vulkan DLL `b8f44b9a` = r11's):** 3090 CUDA 123.7 to 124.2; 9070 XT Vulkan 102.2 to 102.7, 103.1 after the idle, card OK, 0 dumps; a killed server leaves 0 engines in 837 ms; iGPU 5.5; speech 4/4 on 2611081513001; sfx on the 3090 102.7 to 102.9 and both clips identical (`F7ABA17D`); update installer exit 0 in 4 s.
- **Before (`v0.40.15-xollama.1` dry-run draft, run 42472365086, head `00db0731b`, payload `e266639c`, 2026-11-08, eleven2go, c14 r11; the draft installed in 48 s, `PAYLOAD_ID` `e266639c`, engine sha256 `c941b8f7` = the pin, Vulkan DLL `b8f44b9a` = r10's):** 3090 CUDA 121.1 to 124.6; 9070 XT Vulkan 100.9 to 102.1, 102.9 after the idle, card OK, 0 dumps; a killed server leaves 0 engines in 852 ms; iGPU 5.3; speech 4/4 on 2611080957001; sfx on the 3090 102.7 to 102.9 and both clips identical; update installer exit 0 in 6 s. Targeted: Clover Q3_K_M fresh-vs-cached (five greedy requests, 256/256/32/32/256) one text per length on CUDA (139.8 to 141.0) and Vulkan (101.7 first, 127.3 to 133.7).
- **Before (`v0.40.15-rc.1.xollama` dry-run draft, run 42188849849, head `a91fcb32e`, 2026-11-06, eleven2go, c14 r9; the draft installed, engine sha256 = the pin):** 3090 CUDA 123.7 to 125.1; 9070 XT Vulkan 101.2 to 102.1, 102.8 after the idle, card OK, 0 dumps; iGPU 5.3; speech 4/4; two sound-effect clips, equal; full and update installers exit 0.
- **Before (`v0.40.14-rc.1.xollama` dry-run draft, run 41648907356, head `05ca7de47`, 2026-11-03, eleven2go, c14 r9; the draft installed, engine sha256 = the pin):** 3090 CUDA 124.4 to 125.0; 9070 XT Vulkan 102.8 to 103.0, 103.3 after the idle, card OK, 0 dumps; iGPU 5.3; speech 4/4; sound effects 103 tok/s beside a clip; full installer exit 0 in 137 s, `xOllamaUpdate.exe` exit 0 in 4 s; 11434 untouched.
- **Before (`v0.40.13-xollama.2` dry-run draft, run 41609845061, head `29c625bc6`, 2026-11-03, eleven2go, c14 r8; the draft installed, engine and Vulkan DLL sha256 = the pin):** A stable ids; B 3090 CUDA 123.8 to 125.0; C 9070 XT Vulkan 102.7 to 102.9, props/kv 200, 103.3 after the idle, card OK, 0 dumps; E engine gone 640 ms after the kill; D iGPU 5.4, 37/37; speech 4/4; sound effects 44.1 kHz stereo, same seed identical (`F7ABA17D`); full installer exit 0 in 40 s, `xOllamaUpdate.exe` exit 0 in 4 s; 22434 and 11434 untouched. Targeted (`scripts/gates/windows-kvarn-cold.ps1`, `windows-mlock.ps1`): `kvarn3` on the 3090 through Vulkan with both shader caches cold, r8 256 tokens at 94.6 tok/s against the released `.1` (r5) `exit status 0xc0000005`; `XOLLAMA_ENGINE_ARGS="--no-mmap --mlock"` on CUDA, r8 0 `failed to mlock` lines against `.1`'s `win32 error 1453`.
- **Before (`v0.40.13-xollama.1` r5 draft, run 41346199774, 2026-11-01, eleven2go, c14 r5, the delta):** full installer clean, engine sha256 = the pin, speech 4/4, 3090 `qwen3:8b` 103.0 tok/s, sound effects 44.1 kHz stereo, 3.4 s loaded, same seed identical. Carried from r4 (run 41327466378): 3090 and 9070 XT clean, engine gone in 855 ms, iGPU `qwen3:8b` 5.43 to 5.46 against c13's 5.04 to 5.08, update installer exit 0.
- **Before (`v0.40.13-rc.1.xollama` dry-run draft, run 41034691512, 2026-10-30, eleven2go, AMD Software 32.0.32015.2008, engine c13 r6 `2610182159001`):** beside the INSTALLED draft, through `windows-gate-run.ps1`; no cross-build. A: stable ids (CUDA0 and Vulkan1 both `0000:11:00.0`, the AMD GPUs `uuid:` with their PCI). B: 3090 123.7 cold, 125.0 to 125.3. C: 9070 XT 103.0 to 103.3, props/kv 200, 103.8 after the idle, card OK, 0 dumps. E: engine gone 863 ms after the kill, card OK 40 s later. D: integrated 5.1, 37/37. CUDA and Vulkan "abi ggml bac5050ddc8c matches this engine". Speech (`windows-speech.ps1`, the engine staged from the pin, sha256 checked): kokoro, kittentts, supertonic:3 and outetts 4 of 4 transcribed back, "abi media b099409b3029 matches". 22434 and 11434 untouched.
- **Before (`v0.40.11-xollama.1` tree `457f7d627`, 2026-10-27, eleven2go, engine c13 r6 + cuda12 `2610270912001`):** the cross-built `xollama.exe` in a side directory shaped like the install (the installed `lib\ollama` plus the staged `engines`); a bare `xollama.exe` finds no stock runtime and every load fails "llama-server binary not found". A: stable ids. B: 3090 123.7 to 125.1 on `ggml-cuda-win-x86_64.dll` (CUDA 13; the new CUDA 12 DLL beside it is not taken). C: 9070 XT 100.4 cold, 102.9 to 103.1, props/kv 200, 103.7 after the idle, card OK, 0 dumps. E: engine gone 651 ms after the kill. D: integrated 5.4, 37/37. Speech not run (media untouched). 22434 and 11434 untouched. Targeted (zns, GTX 1070 cc 6.1, the same side layout, owner's kvarn3 KV): `ggml-cuda-cu12-x86_64.dll` loaded, 17/17 layers, `llama3.2:1b` 512 tokens 89.8 / 89.9 / 89.7 tok/s; the released build crashed on the same load (0xc0000409). Every part pins its GPU: an unpinned model follows the host's `gpu` policy, and eleven2go's fills the 9070 XT first (an unpinned B measured the 9070 XT on 2026-10-25).

### G9. Windows, the installer

`RELEASE.md` steps 5 to 7: the artifact check, the install through an
interactive scheduled task, and the full check (version, `PAYLOAD_ID`, 22434
and `/api/xollama`, `/api/xollama/devices`, a 512-token generation on the
GPU, the stock ollama on 11434 untouched).

- **Scripts:** `scripts/gates/windows-install-pre.ps1`, `windows-install.ps1`
  and `windows-install-check.ps1` on stdin; `windows-install-measure.ps1`
  copied to the host and run with `-File`, because it has multi-line blocks
  and stdin runs none of them (it printed three lines and nothing else the
  first time).
- **The update path** (added 2026-10-05, part of every G9 run from
  `v0.35.1-xollama.1` on): after the full install, the same release's
  `xOllamaUpdate.exe` is run over it with `scripts/gates/windows-update.ps1`
  (copied to the host, `-File`, `-Exe <path>`). Expected: exit 0, the version
  unchanged, a new server on 22434. An update built for another payload must
  exit 7 with "built against a different inference engine" and leave the
  running server alone.
- **Failed, `v0.35.1-xollama`, 2026-10-05:** its `xOllamaUpdate.exe` exits 1,
  "Runtime error (at 1:107): Internal error: An attempt was made to expand
  the "app" constant before it was initialized." The payload check stood in
  `InitializeSetup`, where `{app}` does not exist; the file had never been run
  by a gate, the candidates were installed with `xOllamaSetup.exe` only. The
  release was not promoted. Fixed in `app/xollama.iss` (`PayloadRefusal`, asked
  from `PrepareToInstall`), guard `app/updater/installer_script_test.go`.
  Measured on eleven2go with installers compiled there from both scripts
  (Inno Setup 6.7.3): the released script reproduces the error; the fixed one
  with a wrong payload id exits 7 and the server keeps its pid; the fixed one
  exits 0 in 4 s and `xollama --version` goes from `0.35.1-rc.2.xollama` to
  `0.35.1-xollama`, a new server on 22434.
- **Failed again, `v0.35.1-xollama.1`, 2026-10-05:** the full installer
  passed (exit 0 in 30 s, version, `PAYLOAD_ID` `9702e4d6…`, 22434), and the
  small one no longer crashed but refused: exit 7, "built against a different
  inference engine", over the older install and over its own full install.
  `payloadId` in `scripts/build_windows.ps1` wrote its progress line with
  `Write-Output`, so it returned that line and the id, and the update
  installer was compiled against the two joined by a space. Not promoted.
  Fixed (`Write-Host`, and `requirePayloadId` stops a build whose id is not a
  bare sha256). The first bug had hidden this one.
- **In CI since then:** the release workflow's Windows job runs
  `xOllamaSetup.exe` and then `xOllamaUpdate.exe` on the runner before
  anything is attached (step "the installers install"): both must exit 0, the
  installed `PAYLOAD_ID` must equal `payload-id.txt` and the version must be
  the release's. G9 on eleven2go still runs both; CI is the earlier net.
- **Released, `v0.35.1-xollama.2`, 2026-10-05** (merge `fbf40c889`, payload
  id `9702e4d6…`, opencoti c8): the small installer over the installed `.1`
  exits 0 in 4 s; the full installer exits 0 in 30 s; the small installer over
  that exits 0 in 4 s with a new server pid; version, `PAYLOAD_ID` and
  `/api/xollama` right after each. Five 512-token runs each of `qwen3:8b`:
  RTX 3090 on CUDA 123.2 cold, 123.2 to 123.5 tok/s warm; RX 9070 XT on Vulkan
  102.6 cold, 102.9 to 103.2 warm; integrated GPU 5.2; speech 4 of 4
  transcribed back; all three display devices `OK`; ollama on 11434 untouched.
- **Fixed in `v0.35.1-xollama.4` (opencoti c9, patch 0560):** the bug below
  shipped in `.2`. Measured on c9 with the same 14 stale files in place,
  34 alternating loads on the installed server (`inst-vk.ps1`, the tags
  created by the script itself): 0 failed on the `.3` draft, on the `.3`
  release, on the `.4` draft and on the `.4` release. Keep the run in G9: it is
  the only one that starts the engine in the logged-in user's session.
- **Known bug of `.2` (owner, 2026-10-05: promote and record it):** on the
  INSTALLED server (started by the tray app, Windows session 1) a Vulkan
  engine start fails now and then with "fatal error: --gpu vulkan was
  explicitly requested but Vulkan is not usable on this system", exit 256
  after about 2 s: 5 of about 33 starts while alternating the RX 9070 XT and
  the integrated GPU; the next start works, displays stay `OK`. A side server
  started over ssh (session 0): 0 of 32 on c8 and 0 of 32 on engine
  `2610041714001`; the engine's own device listing: 0 of 76. So not a c8
  regression as far as measured. Cause, measured by opencoti (mail #799,
  which withdraws #798): the engine's runtime opens
  `C:\ProgramData\cosmo\sig\<pid>.pid` at start; a stale file with the same
  pid left by an ELEVATED process cannot be reopened by a normal user, and
  the process then crashes at exit, so the GPU probe child returns no device
  count. eleven2go had 471 such files, 405 owned by Administrators. Nothing
  to do with the driver or Vulkan layers. An ssh session on eleven2go is
  elevated, which is why the side server never failed: a Windows test of
  this must run in the logged-in user's session. Released c8 fails 8 and 9
  of 40 probes there; opencoti's fixed dev engine 0 of 120. Workaround:
  delete the dead processes' files under that directory from an elevated
  shell. Fix: patch 0560-win-sigfile-exit, in c9. When c9 is pinned, run
  about 33 alternating Vulkan starts on the installed server. Scripts of the chase:
  `C:\Users\ManniX\xollama-c8\gates` on eleven2go, logs
  `/srv/ml/xc8/rerel-win-*.log`.
- **Baseline** (`v0.35.1-rc.1.xollama`, 2026-10-04, AMD Software 26.9.2): the
  installer exits 0 in 29 s; version and `PAYLOAD_ID` (`4ece3b6d…`) match the
  release; 22434 answers `/api/xollama`; the engines directory holds engine
  `2610041714001` with its CUDA, Vulkan and three media libraries; five
  512-token runs each of `qwen3:8b`: RTX 3090 on CUDA (pinned by PCI ID) 123.2
  cold, 123.4 to 123.6 tok/s warm; RX 9070 XT on Vulkan (pinned by name) 100.6
  cold, 102.9 to 103.0 warm; integrated GPU 5.1 tok/s; 37/37 layers on each;
  all three display devices `OK` afterwards; ollama on 11434 untouched.
  Seen, open: at the load on the integrated GPU, right after the RX 9070 XT
  unload, the free-memory refresh warned "context deadline exceeded" after
  504 µs and the load went on with the old values.
- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** full installer from a limited task (service already automatic and running, no elevation) result 0 in 53 s, PAYLOAD_ID `7fc65cdd`, 3090 129.7-129.9 / 9070 XT 103.9-104.0 / iGPU 5.4, update result 0 in 6 s, xOllamaMemBW AUTO_START RUNNING.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** eleven2go: the draft's `xOllamaSetup.exe` (`/PAWNIO=skip`) over `.2` result 0 in 103 s, version and `PAYLOAD_ID` `8c58364c`, 22434 up, 11434 untouched; the draft's `xOllamaUpdate.exe` over it result 0 in 4 s; `windows-install-measure.ps1` 3090 129.3, 9070 XT 104.2, iGPU 5.9, 37/37 each, displays OK. Two "llama-server GPU discovery watchdog timed out" Warn lines per server, as on `.2` (07:32 log).
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** eleven2go: the draft's full installer (`/PAWNIO=skip`: a ticked task would have put a UAC prompt on the owner's desktop) result 0 in 44 s, version and `PAYLOAD_ID` `8bf44028`, `oc-membw-svc.exe` in `engines\`, 11434 untouched; the setup log says `PawnIO: /PAWNIO=skip`. The elevated step itself (`xollama-membw.ps1`, as the installer runs it, from an elevated ssh): the service installed and started as LocalSystem in `C:\Program Files\xOllama\membw` (SYSTEM/Administrators full, Users read), `SERVICE_SHA256` = the pin's; `/api/xollama/system` `host.mem_bw` `ryzen_smu` status ok (Ryzen 9 9950X3D, peak 102.4 GB/s); `-Uninstall` removed service and folder, left the PawnIO it did not install. The `runas` path itself ran on the hosted runner (PawnIO 2.2.0 and the service installed). The draft's update installer result 0 in 9 s (`PawnIO: not chosen in the full installer`); `windows-install-measure.ps1` 3090 / 9070 XT / iGPU 37/37, displays OK.
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** full `xOllamaSetup.exe` over `v0.40.23-xollama` through the interactive task: result 0 in 114 s, version and `PAYLOAD_ID` `ccf88556` match, `/api/xollama` and devices answer, 11434 (stock 0.40.18) untouched; 512 tokens 3090 128.1 to 128.6, 9070 XT 103.5 warm, iGPU 5.3; the update path (`xOllamaUpdate.exe` over it): result 0 in 6 s, version unchanged, new server on 22434; the installed tray app names the fork's releases endpoint.
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** eleven2go: the draft's full installer over `v0.40.22-xollama.3` result 0 in 141 s, `PAYLOAD_ID` `fb76fee6`, 22434 and 11434 listening (11434 untouched), devices listed; iGPU 512 tokens 5.3 tok/s 37/37; `xOllamaUpdate.exe` over it result 0 in 6 s, one tray process. Targeted (tray, `fd599d6d4`): UI Automation reads the tray button `xOllama v0.40.23-rc.1.xollama`, and after a full install and an update exactly one xOllama tray button. The release: the published update over the published rc.1 result 0 in 4 s, version and `PAYLOAD_ID` match, 512 tokens 126.2 tok/s on the 3090.
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** eleven2go: the full installer result 0 in 108 s; `0.40.22-rc.1.xollama`, `PAYLOAD_ID` `9f3dbb8e`, 22434 and 11434 both up; 512 tokens at 128.9 tok/s; `xOllamaUpdate.exe` over it result 0, version unchanged; the fork's update endpoint string present in the app.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973, eleven2go):** installers' hashes match; full installer result 0 in 44 s over dry run 1's install; `--version` 0.40.21-xollama.2; `PAYLOAD_ID` `5f9f428f`; installed engine sha256 `277ad622` = the pin; 22434, `/api/xollama`, `/api/xollama/devices` (CUDA0, Vulkan0 iGPU, Vulkan2 9070 XT, all opencoti); 512 tokens 3090 128.0 to 128.2, 9070 XT 104.1 to 104.5, iGPU 5.5; update installer result 0 in 6 s, version and payload unchanged. `PawnIO: not offered in this release` in both logs, no task, opencoti's PawnIO 2.2.0.0 unchanged, no membw service, `host.mem_bw` null. 11434 untouched.
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, eleven2go):** full installer over rc.1 and the update path clean; `qwen3` CUDA 128.4 to 128.5 tok/s warm, RX 9070 XT Vulkan 103.1 to 103.8, iGPU 5.3.
- **Before (`v0.40.21-rc.1.xollama` dry-run draft, run 47489598980, head `657a6df5c`, payload `a77b7945`, 2026-12-05, c14 r24, llama.cpp b12973, eleven2go):** full installer over `v0.40.19-xollama.2`, then the update path (`xOllamaUpdate.exe`), both clean; `qwen3` 512 tokens CUDA 128.2 to 128.4 tok/s warm (prompt ~2000), RX 9070 XT Vulkan 104.2 to 104.4, Radeon iGPU 5.2 to 5.3; 22434 and 11434 both listening.
- **Before (`v0.40.19-rc.1.xollama` dry-run draft, run 46170762369, head `55ed03770`, payload `13f87ccd`, 2026-11-28, c14 r21, llama.cpp b12734, eleven2go):** full installer 0 (207 s), update installer 0 (6 s), version and `PAYLOAD_ID` right, installer hashes = `sha256sum.txt`.
- **Before (`v0.40.17-rc.1.xollama` second dry-run draft, run 44959497546, head `bb1301f55`, payload `1690dc3a`, 2026-11-22, eleven2go):** full installer 0 (38 s), update installer 0 (4 s), version and `PAYLOAD_ID` right, engine hashes match the pin. `explorer.exe` was not running: the tray app's `Shell_NotifyIcon` failed (`Unable to init instance: Unspecified error`, app.log) at every start, so the app did not start the server and the check on 22434 was made with the installed `xollama.exe serve` (the #2362 runs). The app code is `.2`'s (`git diff v0.40.16-xollama.2 dev -- app/` empty); restarting explorer is the owner's call.
- **Before (`v0.40.16-rc.1.xollama` dry-run draft, run 43855423190, head `653206507`, payload `653d5466`, 2026-11-16, eleven2go):** full installer exit 0, version and `PAYLOAD_ID` `653d5466`, `/api/xollama`, `/api/xollama/devices`, the stock ollama on 11434 untouched (0.40.15-thinkbudget); `MLX_ID` `69608e7d` (the v0.40.16 Windows MLX pin); 3090 124.4 to 124.7, 9070 XT 102.8 to 103.0, iGPU 5.5; update installer exit 0 in 4 s.
- **Before (`v0.40.15-rc.1.xollama` dry-run draft, run 42188849849, head `a91fcb32e`, 2026-11-06, eleven2go):** `explorer.exe` was not running again (cause unknown), so the first pass found nothing on 22434; started again in the desktop session (owner's word) and G9 re-run: full installer exit 0 in 38 s, version and `PAYLOAD_ID` `b0b7f5b8`, 3090 124.4 to 124.6, 9070 XT 102.7 to 102.9, iGPU 5.3; update installer exit 0 in 4 s; `MLX_ID` `248a8af1` (the v0.40.15 Windows MLX pin).
- **Before (`v0.40.14-rc.1.xollama` dry-run draft, run 41648907356, head `05ca7de47`, 2026-11-03, eleven2go):** `explorer.exe` had not been running since before `.2`'s short check, so the tray app could not start; started again in the desktop session with the owner's OK (an interactive scheduled task, 16:24). Full installer exit 0 in 38 s, version and `PAYLOAD_ID` `edabe267…` right, new server on 22434, `/api/xollama` and devices answer; MLX `MLX_ID` `33b8d107…` = the v0.40.14 pin (downloaded by G8's install at 15:19, kept). 512 tokens (`windows-install-measure.ps1`): 3090 124.3 to 124.9; RX 9070 XT 102.7 to 102.9; integrated 5.3, 37/37. Displays OK. Update installer over it: exit 0 in 4 s, version unchanged, new server on 22434. The think-budget ollama on 11434 untouched. Found, not this release's: three manifests written 2026-10-22/23 (`jackodf-9b_tb:q6_k-128k`, two `mannix/gemma-4-20B-v9-agentic` tags) name blobs the store no longer has, so every model listing logs `couldn't read model metadata`.
- **Before (`v0.40.13-rc.1.xollama` dry-run draft, run 41034691512, 2026-10-30, eleven2go, AMD Software 32.0.32015.2008):** installer sha256 `75ddb71b…` = the draft's; full installer exit 0 in 135 s over `0.40.12-rc.2.xollama`, version and `PAYLOAD_ID` `bb510e2a…` right, new server on 22434, `/api/xollama` and devices answer; MLX downloaded on attempt 1 (881 MB, `v0.40.13-thinkbudget`), `MLX_ID` `1181760e…` = the pin. 512 tokens (`windows-install-measure.ps1`): 3090 120.2 cold, 124.9 to 125.3; integrated 4.8, 37/37; RX 9070 XT 95.4 cold then 89.8 / 91.3 / 98.5 / 102.7, measured straight after opencoti's own 9070 XT gate on the card; alone with a fresh pinned copy eight runs at 103.0 to 103.3 (the card settling, not the release; same engine, Vulkan library and driver as 2026-10-28). Displays OK. Update installer over it: exit 0 in 4 s, version and payload unchanged, MLX kept ("already installed"), new server on 22434. The think-budget ollama on 11434 (`0.40.12-thinkbudget`) untouched throughout.
- **Last run (`v0.40.12-rc.1.xollama` dry-run draft, run 40689847133, 2026-10-28, eleven2go, AMD Software 32.0.32015.2008):**
  installers sha256-checked against `sha256sum.txt`; over the installed
  `0.40.11-xollama.1` the full installer exits 0 in 351 s, version
  `0.40.12-rc.1.xollama`, `PAYLOAD_ID` `63c8df03…` (the draft's), a new server
  on 22434, `/api/xollama` and devices served. Five 512-token runs of
  `qwen3:8b`: RTX 3090 123.8 cold, 125.0 to 125.2 warm; RX 9070 XT 101.1 cold,
  102.2 to 102.5; integrated GPU 4.8 (5.0 in G8 D the same hour); 37/37 on each;
  the refresh warning above seen again on the integrated GPU load. The small
  installer over it exits 0 in 696 s, version unchanged, a new server pid.
  Displays `OK`; ollama on 11434 untouched (same pid since 2026-10-23).
  **MLX:** the full installer's download of the pinned runtime (924 MB from the
  fork's `v0.40.12-thinkbudget`) broke after 5 minutes, "Error reading data:
  (12030) The connection with the server was terminated abnormally", and the
  install finished without MLX, as designed ("MLX: NOT installed"); the asset's
  size and sha256 are the pin's. The small installer downloaded it again (881
  MB in 11.5 minutes, about 1.3 MB/s) and installed it: `MLX_ID` = the pin. So
  a slow or broken link leaves a fresh install without MLX until the next
  update; the installer says so in its log and nothing else is affected.
  Fixed in rc.2 (below).
- **Last run (`v0.40.12-rc.2.xollama` dry-run draft, run 40717027891, 2026-10-28, eleven2go):**
  rc.1 plus the MLX download retry (`99101a6ca`: three attempts, 10 s then
  20 s apart). The installed `MLX_ID` was deleted first, so the full installer
  had to download MLX through the new code. Over the installed rc.1 the full
  installer exits 0 in 123 s, version `0.40.12-rc.2.xollama`, `PAYLOAD_ID`
  `63c8df03…` (unchanged: the installer script is not in the payload), MLX
  "attempt 1 of 3", 881 MB in 83 s, installed. Five 512-token runs of
  `qwen3:8b`: RTX 3090 124.9 cold, 125.2 to 125.5; RX 9070 XT 102.8, 103.1 to
  103.4; integrated GPU 4.9; 37/37 on each. The small installer over it exits 0
  in 4 s, "MLX: runtime 2d1ec3d8… already installed", a new server pid.
  Displays `OK`; 11434 untouched. **Targeted check of the retry**, the real
  `xollama-mlx.iss` in a test installer (scratch folder) compiled on eleven2go
  (Inno Setup 6), its download from a solidPC server: a server that cuts the
  first download halfway gives "attempt 1 failed", then attempt 2 installs
  after 10 s; the old script (control) on the same server makes one attempt and
  ends "NOT installed"; a server that always cuts gives exactly three attempts
  in 31 s, then "failed 3 times", exit 0. A cut-off body reaches Inno as a hash
  mismatch, not WinINet 12030; both are the same exception path.
- **Short check (`v0.40.12-xollama`, 2026-10-28, zns, GTX 1070; eleven2go was held):**
  over `0.40.11-xollama.1` (another payload, so the full installer first,
  downloaded on zns, sha256 the release's): exit 0 in 112 s, version and
  `PAYLOAD_ID` right, MLX attempt 1 (881 MB in 52 s), the owner's
  `XOLLAMA_HOST=127.0.0.1:11434` kept and answered there; `llama3.2:1b` 512
  tokens 87.5 cold, 88.8 to 89.3 warm on `ggml-cuda-cu12-x86_64.dll`, 17/17.
  The small installer over it: exit 0 in 7 s, MLX kept, 88.1 to 88.5.

### G10. The image

- **Where:** solidPC for amd64 (`--gpus all`), dietpi5 for arm64 (Raspberry
  Pi 5, 16K pages; the owner's containers there are never touched, the test
  container has its own name, port and model directory). There is no Docker
  on the Mac mini, so the image is not run on macOS; the Mac is covered by
  G11.
- **Steps:** `RELEASE.md` step 7, "The image on dietpi5", on both hosts.
  Before an image exists for the tree, `scripts/gates/pi-image.sh` runs the
  published `:dev` image with only the engine's files replaced
  (`TAG=`, `BASE=`; the engine is the tree's, from `stage-engine.sh aarch64`).
- **Expected:** the right architecture, `GET /api/xollama` names the version,
  `/usr/lib/ollama/PAYLOAD` names the pinned runtime and engine, a 512-token
  generation on opencoti and one on llama.cpp, a speech clip transcribed
  back.
- **Baseline:** arm64 with the engine replaced: opencoti 9.8 to 9.9 tok/s,
  llama.cpp 10.8 to 10.9 (`qwen2.5:1.5b`, interleaved), speech 5 of 5. The
  candidate's images (`mannixita/xollama:0.35.1-rc.1.xollama`,
  `scripts/gates/image-x86.sh` and `image-pi.sh` with `IMG=` set): amd64 on
  solidPC with the RTX 3090, `llama3`, four 512-token runs: opencoti 85.6 to
  85.9 tok/s, llama.cpp 85.6 to 86.1, speech 4 of 4 transcribed back; arm64
  on the Pi 5: opencoti 10.1 tok/s, llama.cpp 11.0 to 11.1, speech 3 of 3;
  `PAYLOAD` names the fork's runtime and every pinned engine file on both;
  the owner's containers and the stock ollama on the Pi untouched.
- **The stores must be writable since upstream v0.40.0.** A store this version
  cannot write lists no models and every request is a 404 (`mkdir
  /models/manifests-v2: read-only file system`); stock v0.40.0 does the same.
  `image-x86.sh` took the shared stores read-only and failed its speech half on
  2026-10-07; it now takes `LLM=` and `MEDIA=`, scratch stores of hard links
  mounted writable (0 files of another owner afterwards).

- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** amd64 opencoti 86.9-87.2, stock 89.4-89.9, speech 4/4, 0 crash lines; arm64 (dietpi5) opencoti 10.9, stock 10.8-10.9 (52.1 to 76.3 °C), speech 3/3, the owner's containers untouched.
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** `:0.40.25-xollama.1`. amd64 (solidPC 3090): opencoti 86.7 to 87.2 tok/s, stock 87.7 to 88.1, speech 4/4, 0 crash lines. arm64 (dietpi5): opencoti 10.6 to 10.9, stock 10.9, speech 3/3, 0 crash lines, the owner's containers untouched. Container memory limit (bug-4593), Qwen4 ternary PTQ1_0 held to 7258 MiB: no limit 75.1 tok/s; `--memory=8g` 67.7 (peak 7.66 GiB); `--memory=6g` 52.4 at 6.0 of 6.0 GiB with xOllama's `--no-mmap` (upstream's host-pressure rule), 75.0 at 1.4 GiB with mmap forced on: a defect of ours on opencoti, put to the owner.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** the published `:0.40.25-rc.1.xollama`: amd64 on solidPC opencoti `llama3` 87.1 to 87.2 tok/s, llama.cpp b13494 87.7 to 88.5, speech 4/4, 0 crash lines; arm64 on dietpi5 (the arm64 runtime pin moved) `pi/q15` interleaved opencoti 10.6 to 11.1 / stock 10.8 to 11.3, speech 3/3, the owner's containers and ollama untouched; both images removed.
- **Before (`v0.40.24-xollama.2`, PR #100, head `df81be830`, dry-run run 50572282603, merge `5068d2e36` (tree = the head's), release run 50589328625, payload `57e180c6`, 2026-12-20, opencoti c14 r32 (engine 2612200122001, cuda/cuda12/sbsa rebuilt, ABI `2e90213d` unchanged; vulkan, macos, media, membw r31's bytes), llama.cpp b13448):** amd64 `:0.40.24-xollama.2` (published, after the merge) on solidPC: PAYLOAD names r32 (cuda12 2612200240002), opencoti `llama3` 85.9 to 86.6 tok/s, llama.cpp 88.0 to 88.5, speech 4/4, 0 crash lines, image removed; linux/arm64 in the manifest. arm64 not run on dietpi5 (no image path moved).
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** amd64 `:0.40.24-dev.f9681c3f-amd64` on solidPC: opencoti 87.5 to 87.8 tok/s, llama.cpp 87.9 to 88.3, PAYLOAD names r31 and every component, speech 4/4, 0 crash lines. arm64 `:0.40.24-dev.f9681c3f-arm64` on dietpi5: opencoti 9.8 to 10.1, llama.cpp 10.6 to 11.0 (interleaved, 42 to 69 C), speech 3/3, 0 crash lines, the owner's containers untouched, image removed.
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** amd64 on solidPC (`--gpus all`, the standing stores mounted read-only: a copy of `image-x86.sh` with `:ro` mounts, the script fixed after the cut): version, PAYLOAD (runtime `v0.40.24-thinkbudget` fe964b32, upstream v0.40.24 GPU rows, engine 2612111329001), opencoti 86.4 to 86.7 tok/s at 512, stock 87.8 to 88.2, speech 4/4, 0 crash lines; arm64 on dietpi5 (`image-pi.sh`): runtime abf3e9f8, 512 tokens interleaved opencoti 10.6 to 11.3 / stock 11.2 to 11.3 (42 to 69 °C), speech 3/3, 0 crash lines, the owner's containers and 11434 untouched; both images removed.
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** the `:dev` image of the head (docker-release 50039146669): solidPC amd64 opencoti 86.4 to 86.5 tok/s, llama.cpp 87.1 to 88.6, speech 4/4 transcribed back, 0 crash lines; dietpi5 arm64 opencoti 10.1 to 10.6, stock 10.8 to 11.2 (interleaved, 42.8 to 69.2 C), speech 3/3, 0 crash lines, the owner's containers and 11434 untouched. `:0.40.23-rc.1.xollama` and `:0.40.23-xollama` linux/amd64 + linux/arm64.
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** amd64 on solidPC: opencoti 86.4 to 86.9 tok/s, stock 86.9 to 87.2, speech 4/4. arm64 on dietpi5 (08:00-22:00 window): opencoti 9.9 to 10.9 tok/s, stock 10.7 to 10.8, speech 3/3; the owner's containers intact, no image left.
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** amd64 on solidPC (image `0.40.21-dev.7efcff04-amd64`, `image-x86.sh`): opencoti 86.4 to 86.9 tok/s, llama.cpp 86.7 to 87.1, speech 4/4, 0 crash lines. arm64 on dietpi5 (`image-pi.sh`, the published `:0.40.21-xollama.4`, outside the Pi's quiet hours 22:00-08:00): opencoti 10.4 to 10.6 tok/s, llama.cpp 10.7 to 10.9 (interleaved, 46 -> 73 °C), speech 3/3, 0 crash lines, the owner's containers up and their ollama answering, image removed.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973, image `0.40.21-dev.4a906c13`):** amd64 (solidPC 3090): opencoti 85.9 to 86.3 tok/s, stock 86.8 to 86.9, speech 4/4, 0 crash lines. **arm64 (dietpi5) NOT a pass:** stopped at the owner's request ("I need it quiet") after 7 of 10 generation runs (opencoti 8.5-9.5, stock 9.8-10.4 tok/s; speech not reached); released without it on the owner's word, noted in the release notes.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973, image `0.40.21-dev.5ae408dc`):** amd64 (solidPC 3090) opencoti 86.0 to 86.5 tok/s, stock 86.3 to 87.2, speech 4/4, 0 crashes; arm64 (dietpi5) opencoti 10.6 to 10.8, stock 10.8, speech 3/3, 0 crashes.
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973, `:0.40.21-dev.3ea2cf6c`):** amd64 (3090): opencoti 85.6 to 86.3 tok/s, stock 86.3 to 86.5; speech 4/4. arm64 (dietpi5): opencoti 10.9 to 11.1 (9.7 cold), stock 10.9 to 11.0; speech 3/3; the owner's containers intact; images removed.
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, `:0.40.21-dev.19428fa0`):** amd64 (3090): opencoti 86.1 to 86.3 tok/s, stock 86.5 to 86.9; speech transcribed back. arm64 (dietpi5): opencoti 11.0 to 11.1, stock 10.9 to 11.0; speech 3/3; the owner's containers intact; images removed.
- **Before (`v0.40.21-rc.1.xollama` dry-run draft, run 47489598980, head `657a6df5c`, payload `a77b7945`, 2026-12-05, c14 r24, llama.cpp b12973, `:0.40.21-dev.657a6df5`):** amd64 (3090): opencoti 512 tokens 85.3 to 85.8 tok/s, stock 86.1 to 86.4; speech 4/4 transcribed back. arm64 (dietpi5): opencoti 8.9 to 9.8, stock 10.6 to 10.8; speech 3/3; the owner's containers intact; images removed.
- **Before (2026-12-04, c14 r24, llama.cpp b12734):** amd64 on solidPC (`:0.40.19-dev.e486438e-amd64`, docker-release 47385460186): opencoti 85.9 to 86.5, llama.cpp 87.5 to 87.6 tok/s, speech 4/4, 0 crash; arm64 on dietpi5 (same tag `-arm64`): opencoti 9.7 to 11.0, llama.cpp 10.8 to 11.0 tok/s (8 runs interleaved, 49.4 to 76.8 C), speech 3/3, 0 crash, the owner's containers untouched, `/` 50 %.
- **Before (2026-11-30, c14 r22, llama.cpp b12734):** amd64 on solidPC (`:0.40.19-dev.e1680474-amd64`, docker-release 46439666145): opencoti 85.9 to 86.1, llama.cpp 86.9 to 87.2 tok/s, speech 4/4, 0 crash; arm64 on dietpi5 (`:dev` of `b8af09367`, docker-release 46403390418), cool and idle rerun: opencoti 10.8 to 11.1, stock 10.9 (a first run with the host busy, load 3.2: 9.5 to 10.1 / 10.1 to 10.7), speech 3/3, 0 crash; no image left, the owner's containers untouched.
- **Before (`:0.40.19-dev.55ed0377-<arch>`, docker-release 46171253510, 2026-11-28, c14 r21, llama.cpp b12734):** amd64 on solidPC: opencoti 84.6 to 85.2, llama.cpp 86.7 to 86.8 tok/s, speech 4/4, 0 crash; arm64 on dietpi5: opencoti 10.6 to 11.1, llama.cpp 10.9 to 11.0 (512 tokens), speech 3/3, 0 crash; the owner's containers untouched, no image left.
- **Before (`:0.40.17-dev.bb1301f5-<arch>`, docker-release 44963751152, 2026-11-22, c14 r18, llama.cpp b12257; each host ran the exact arch tag):** amd64 on solidPC with the 3090: opencoti 86.0–86.3, llama.cpp 86.6–86.9 tok/s at 512 tokens, speech 4 voices through whisper, 0 crashes. arm64 on dietpi5: PAYLOAD lists the r18 engine and sbsa library, `pi/q15` opencoti 8.7–9.4 and llama.cpp 9.5–9.7 tok/s (75 °C at the end, throttled), speech 3 of 3, 0 crashes. The first arm64 run had 6 of its 8 timed generations and the model list answer with something other than JSON after a first good pair (11.1 / 10.9), no crash line, no OOM in the kernel log; a rerun with the bodies captured (`image-pi-debug`) was clean, so the cause is unknown. The images were removed afterwards on both hosts.
- **Before (`:0.40.16-dev.e82a07fc-<arch>`, docker-release 44530144570, 2026-11-19, c14 r17, llama.cpp b12177; each host ran the exact arch tag):** amd64 on solidPC with the 3090 under `solidpc:quiet`, `llama3` at 512 tokens: opencoti 86.0 to 86.2, llama.cpp 85.7 to 86.3, speech 4/4 transcribed back (the first pass at load 31 to 37: 79.2 to 85.5 / 57.5 to 77.0); arm64 on dietpi5, `qwen2.5:1.5b`: opencoti 10.4 to 10.6, llama.cpp 10.5 to 10.7, speech 3/3; 0 crash lines, no image left on either host.
- **Before (`:0.40.16-dev.28868688-<arch>`, docker-release 43929948826, 2026-11-16, c14 r16, llama.cpp b12177; each host ran the exact arch tag):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 85.6 to 85.9, llama.cpp 85.9 to 86.3, speech 4/4 transcribed back; arm64 on dietpi5, `qwen2.5:1.5b`: opencoti 10.9 to 11.2, llama.cpp 11.0 to 11.1, speech 3/3; 0 crash lines, no image left on either host.
- **Before (`:0.40.16-dev.65320650-<arch>`, docker-release 43855685498, 2026-11-16, c14 r15, llama.cpp b12177; each host ran the exact arch tag):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 86.1 to 86.5, llama.cpp 86.0 to 86.4, speech 4/4 transcribed back; arm64 on dietpi5, `qwen2.5:1.5b`: opencoti 10.1 to 10.5, llama.cpp 10.8, speech 3/3; 0 crash lines, no image left on either host.
- **Before (`:0.40.15-dev.f8aa64d8-<arch>`, docker-release 43830928769, 2026-11-16, c14 r15; each host ran the exact arch tag):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 85.0 to 85.6, llama.cpp 85.1 to 86.3, speech 4/4 transcribed back; arm64 on dietpi5, `qwen2.5:1.5b` at 512 tokens: opencoti 10.1 to 10.5, llama.cpp 10.8, speech 3/3; 0 crash lines, no image left on either host. Not rebuilt for `9465e5431` / `359717813`: no image path moved.
- **Before (`:0.40.15-dev.d9a6880f-<arch>`, docker-release 42767245785, 2026-11-10, c14 r15; each host ran the exact arch tag):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 85.6 to 85.8, llama.cpp 86.1 to 86.2, speech 4/4; arm64 on dietpi5, engine `6ca3cad2` in the payload: opencoti 9.9 (cold) then 10.9 to 11.0, llama.cpp 10.9 to 11.0, speech 3/3; no xollama image left on either host.
- **Before (`:0.40.15-dev.f775e508-<arch>`, docker-release 42496981647, 2026-11-08, c14 r12; each host ran the exact arch tag, not `:dev`):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 85.7 to 86.1, llama.cpp 86.5 to 86.8, speech 4/4; arm64 on dietpi5 (engine `0da9ee14`): `pi/q15` opencoti 10.8 to 11.0, llama.cpp 11.0 (throttled flag `0xe0000` set), speech 3/3, 0 crash lines, the owner's containers untouched; no image left on either host.
- **Before (`:dev` of `00db0731b`, docker-release 42472601000, 2026-11-08, c14 r11):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 85.6 to 86.0, llama.cpp 85.6 to 86.2, speech 4/4; arm64 on dietpi5: the first pass ran a stale `:dev` the Pi still resolved to `9e529884` (r10's engine) and is void; the re-run on `:0.40.15-dev.00db0731-arm64` (engine `c941b8f7`): `pi/q15` opencoti 11.0 to 11.1, llama.cpp 11.0 (throttled flag `0xe0000` set), speech 3/3, 0 crash lines; no image left on either host.
- **Before (`:dev` of `a91fcb32e`, docker-release 42189076279, 2026-11-06, c14 r9):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 85.6 to 86.0, llama.cpp 86.3 to 86.4 (b12111, upstream v0.40.15's GPU archive), speech 4/4; arm64 on dietpi5, `pi/q15` opencoti 10.5 to 10.6 and llama.cpp 10.8 to 10.9 on a first pass with the Pi's throttled flag set (`0xe0000`), re-run 11.0 to 11.1 on both, 0 crash lines; images removed.
- **Before (`:dev` of `05ca7de47`, docker-release 41651479633, 2026-11-03, c14 r9):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 84.5 to 85.8, llama.cpp 86.2 to 86.5 (upstream v0.40.14's GPU archive), speech 4/4; arm64 on dietpi5 (`0.40.14-dev.05ca7de4`), `pi/q15` opencoti 10.8 to 11.1, llama.cpp 11.0; 0 crash lines; no image left on either host.
- **Before (`:dev` of `29c625bc6`, docker-release 41610230474, 2026-11-03, c14 r8):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 86.0 to 86.1, llama.cpp 86.3 to 86.6, speech 4/4; arm64 on dietpi5, `pi/q15` opencoti 10.7 to 11.1, llama.cpp 11.0 to 11.1, speech 3/3; PAYLOAD lists engine `2611030148001` and vulkan `2611030129001`; 0 crash lines; the owner's containers up; no image left on either host.
- **Before (`:dev` of `648f3fa6b`, docker-release 41347840467, 2026-11-01, c14 r5, the delta):** arm64 on dietpi5, `pi/q15` opencoti 11.1, llama.cpp 11.0, speech 3/3, crash lines 0, the owner's containers up, no image left. Sound effects on arm64 with the draft's binary mounted in the image (`:dev` names itself `0.40.13-dev.*`, below the template's `requires`): 200, 59 s loaded, same seed identical. Carried from r4: amd64 85.8 opencoti, 86.3 llama.cpp, speech 4/4.
- **Before (`v0.40.13-rc.1.xollama` image, docker-release 41052821072, `:dev` Docker Hub `d3d86233`, 2026-10-30):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 85.7 to 86.0, llama.cpp 86.3 to 86.5, speech 4 of 4, 0 crash lines. PAYLOAD lists runtime `v0.40.13-thinkbudget` `3355f1f8`, upstream v0.40.13's GPU and MLX tarballs, engine `2610182159001` with cuda, cuda12, vulkan and media. Scratch stores rebuilt as hard links under `/srv/ml/x4013/g10` (the older ones went in step 9); 0 foreign files; the image was removed. arm64 on dietpi5 (`9e3a9255`), `qwen2.5:1.5b` interleaved: opencoti 10.3 to 10.8, llama.cpp 10.7 to 11.0 (50 to 76 °C), speech 3 of 3, 0 crash lines; PAYLOAD lists `99e8db84`, the engine and sbsa. The owner's 4 containers and 11434 untouched, the image removed.
- **Before (`v0.40.12-rc.1.xollama` image, `:dev` Docker Hub `48b5c17f`, 2026-10-28):** amd64 on solidPC with the 3090, `llama3` at 512 tokens: opencoti 85.9 to 86.0, llama.cpp 86.7 to 87.1, speech 4 of 4, 0 crash lines. PAYLOAD lists runtime `v0.40.12-thinkbudget` `abaf234d`, upstream v0.40.12's GPU and MLX tarballs, engine `2610182159001` with cuda, cuda12, vulkan and media. 0 foreign files in either store; the image was removed. arm64 on dietpi5 (`624ca29e`), `qwen2.5:1.5b` interleaved: opencoti 10.0 to 10.6, llama.cpp 10.8 to 11.0, speech 3 of 3, 0 crash lines; PAYLOAD lists `ffe493eb`, the engine and sbsa. The owner's 4 containers and 11434 untouched, the image removed. Stands for rc.2, whose only change is the Windows installer script.

### G11. macOS

- **Where:** the Mac mini (`ssh macmini`, Apple silicon), in `~/dev/xollama`
  only. `~/dev/signing` holds secrets: read in place, never copied.
- **Steps:** `sh build-signed.sh` there (it runs
  `scripts/build_darwin.sh build sign app`: Developer ID signed, notarized).
  Then the bundle's own server on the side port
  (`XOLLAMA_HOST=127.0.0.1:22498 dist/xOllama.app/Contents/Resources/xollama serve`;
  the app's first-run dialog cannot be answered over ssh),
  `H=127.0.0.1:22498 scripts/gates/bench.sh <models>` and
  `scripts/gates/speech-mac.sh`.
- **Expected:** `SIGNED-BUILD-OK` and "The staple and validate action
  worked!"; the engine starts through its loader on Metal; tok/s within noise
  of the baseline; no `FAIL: no tokens` line; every speech clip transcribed
  back.
- **Models:** `qwen2.5:1.5b`, `llama3` and, since 2026-10-13, `qwen3.5:2b`.
  Until then no Qwen3.5-family model was run on the Mac, and c11 shipped in
  three releases answering empty for all of them on Metal (bug-4048). One
  model per architecture the engine has its own kernels for, not one per
  size.
- **Baseline:** bundle built, signed and notarized from `4db0bcedb` (7 minutes); the engine through `ape` on Metal ("metal: abi ggml 41ba479c24d7 matches this engine"); `qwen2.5:1.5b` 125.9 to 127.4 tok/s, 29/29 layers; `llama3` 31.3 to 31.7 tok/s, 33/33 layers (four 512-token runs each); speech 7 of 7 answered, 6 transcribed back exactly and the OuteTTS `narrator` voice as "The first shoot came in at dawn."; no crash line in the server log.

- **Last run (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** the Mac mini's notarized and stapled app and DMG, Metal qwen2.5:1.5b 122.2-123.0, llama3 31.4-31.6, qwen3.5:2b 63.9-66.0, metal abi `49fb5bbff11a`, speech 7/7.
- **Before (`v0.40.25-xollama.2`, PR #104, head `a13e7a8d7`, dry-run runs 51660650662 (`bfe52791d`) and 51663687334, merge `7a929fd48` (tree = the head's), release runs 51669439532 (hosted macos not acquired, cancelled) and 51673013251 (`macos=local`: the Mac mini's build), payload `b6832666` (= `.1`'s), 2026-12-24, opencoti c14 r35):** the dry run's app (hosted build) on the Mac mini, `mac-ci.sh`: notarized and stapled (app and DMG), codesign ok, Metal 125.4 / 31.7 / 66.2 (qwen2.5:1.5b / llama3 / qwen3.5:2b; `.1` 123.9 / 31.6 / 66.8), all three on opencoti, speech 7/7, 0 crash lines. The published app is the Mac mini's own build of the merge commit (`scripts/release-macos-local.sh`): `verify_darwin_release.sh` DARWIN-RELEASE-VERIFIED, and the release's two files are byte-identical to it.
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** the draft app on the Mac mini: Gatekeeper `Notarized Developer ID` on app and DMG, stapled, codesign strict; Metal `qwen2.5:1.5b` 123.9, `llama3` 31.6, `qwen3.5:2b` 66.8 tok/s; speech 7/7; engine 2612241115001, `metal: abi ggml 49fb5bbff11a`; 0 crash lines.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** the draft's `xOllama-darwin.zip` and `xOllama.dmg` (`mac-ci.sh`): Notarized Developer ID, staples valid, codesign ok; Metal 512 tokens `qwen2.5:1.5b` 125.9 to 126.1, `llama3` 31.8 to 32.1, `qwen3.5:2b` 66.3; metal abi `2e90213d` matches; speech 7/7; 0 crash lines. MLX (`mac-mlx.sh`, `mlxrunner/` moved): `qwen3.5:2b-nvfp4` 76.9 to 77.7.
- **Before (`v0.40.24-xollama.2`, PR #100, head `df81be830`, dry-run run 50572282603, merge `5068d2e36` (tree = the head's), release run 50589328625, payload `57e180c6`, 2026-12-20, opencoti c14 r32 (engine 2612200122001, cuda/cuda12/sbsa rebuilt, ABI `2e90213d` unchanged; vulkan, macos, media, membw r31's bytes), llama.cpp b13448):** the draft's `xOllama-darwin.zip` and `xOllama.dmg` on the Mac mini (`mac-ci.sh`): both Notarized Developer ID, staples valid; Metal 512 tokens `qwen3.5:2b` 67.3 to 67.4 (r31: 66.5), every load on opencoti 2612200122001, Metal abi `2e90213d` matches, speech 7/7, 0 crash lines; the KV precision tail served on Metal.
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** the draft's `xOllama-darwin.zip` and `xOllama.dmg` (sums = `sha256sum.txt`) on the Mac mini with `mac-ci.sh`: both Notarized Developer ID, staples valid, codesign ok; Metal 512 tokens `qwen2.5:1.5b` 125.8, `llama3` 32.0, `qwen3.5:2b` 66.5 (r30: 126.0 / 32.1 / 63.8), every load on opencoti r31, Metal abi `2e90213d` matches, speech 7/7, 0 crash lines. MLX not run (unchanged).
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** the workflow's `xOllama-darwin.zip` and `xOllama.dmg` (sums = `sha256sum.txt`) on the Mac mini with `mac-ci.sh`: both Notarized Developer ID, staples valid, codesign ok; Metal 512 tokens `qwen2.5:1.5b` 126.0, `llama3` 32.1, `qwen3.5:2b` 63.8 (= `v0.40.23`'s 125.7 / 32.0 / 63.8), every load on opencoti, speech 7/7, 0 crash lines; MLX (upstream v0.40.24's rebuilt archive, MLX `30cf178b`) `qwen3.5:2b-nvfp4` 77.4 to 78.1 (was 77.4 to 78.5), 0 crash lines.
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** Mac mini, the draft's zip and dmg (`mac-ci.sh`): Notarized Developer ID, stapled, codesign ok, minos 14.0; engine r30 on Metal, abi `c79f552c`; `qwen2.5:1.5b` 125.4 to 125.8, `llama3` 32.0 to 32.3, `qwen3.5:2b` 63.8 to 64.0 (59.6 cold); speech 7/7; 0 crash lines. MLX `30cf178b` (`mac-mlx.sh`): `qwen3.5:2b-nvfp4` 77.4 to 78.5, 0 crash lines.
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** Mac mini, the draft's app: notarized; qwen2.5 125.6 tok/s, llama3 31.9, qwen3.5 63.6; speech OK (the narrator voice says "shoot", as on `.4`).
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** Mac mini, the draft's zip and dmg (`mac-ci.sh`): Notarized Developer ID, stapled, minos 14.0; engine r30 on Metal, abi `c79f552c`; `qwen2.5:1.5b` 121.2 to 122.5, `llama3` 31.3 to 31.6, `qwen3.5:2b` 62.3 to 62.4 (58.1 cold); speech 7/7; 0 crash lines.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973, Mac mini, the draft):** app and dmg Notarized Developer ID, minos 14.0; `qwen2.5:1.5b` 123.4 to 123.6, `llama3` 31.3 to 31.5, `qwen3.5:2b` 62.3; Metal abi `c79f552c` matches; speech 7/7 answered (outetts narrator transcribed "shoot"); 0 crash lines.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973, Mac mini, the draft):** app and dmg Notarized Developer ID, stapled, minos 14.0; `qwen2.5:1.5b` 123.6 to 123.9, `llama3` 31.4 to 31.7, `qwen3.5:2b` 62.4 to 62.5; Metal abi `c79f552c` matches; speech 7/7; 0 crash lines. MLX not run (unchanged).
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973, Mac mini, the draft's notarized app):** `qwen2.5` 124.3 to 124.5 tok/s, `llama3` 31.5 to 31.8, `qwen3.5:2b` 62.4 to 62.6 (all within 2% of rc.2); speech 7/7; 0 crashes; `X-Context-Window` 301, `placement` 4096, a reply past its window 700 tokens. Not run: `mac-mlx.sh` (MLX is unchanged; the change is the opencoti pin).
- **Before (`v0.40.21-rc.2.xollama` dry-run draft, run 47539721162, head `19428fa0b`, payload `e29938af`, 2026-12-05, c14 r25, llama.cpp b12973, Mac mini, the draft's notarized app):** `qwen2.5` 126.0 to 126.2 tok/s, `llama3` 32.0 to 32.3, `qwen3.5:2b` 63.0 to 63.3; speech 7/7; MLX nvfp4 76.7 to 77.8; 0 crashes; a plain model's `X-Context-Window` 295, `placement` granted 4096 (the load's context).
- **Before (`v0.40.21-rc.1.xollama` dry-run draft, run 47489598980, head `657a6df5c`, payload `a77b7945`, 2026-12-05, c14 r24, llama.cpp b12973, Mac mini, the draft's notarized app):** stapled, version ok; `qwen2.5` 121.6 to 121.9 tok/s, `llama3` 31.1 to 31.4, `qwen3.5:2b` 57.7 to 61.8; speech 7/7; MLX `qwen3.5:2b-nvfp4` 77.1 to 77.9; 0 crashes; the removed Claude/ChatGPT menu switches: 0 strings, 0 icons.
- **Before (`v0.40.19-xollama.2` dry-run draft, run 47378563207, head `e486438e2`, payload `9f188137`, 2026-12-04, c14 r24, llama.cpp b12734, Mac mini, the draft's app):** app and dmg `Notarized Developer ID`, stapled, codesign ok, minos 14.0; engine 2612041620001; `qwen2.5:1.5b` 121.9 to 122.1 tok/s, `llama3` 31.0 to 31.4, `qwen3.5:2b` 56.9 to 62.0 with five requests on one load (targeted: the r23 draft aborted runs 2 and 4 with `GGML_ASSERT(!has_mtmd)`, bug-4467), speech 7/7, MLX `qwen3.5:2b-nvfp4` 76.4 to 77.4, sfx two clips identical, 0 crash lines.
- **Before (`v0.40.19-xollama.1` dry-run draft, run 46399263418, head `b8af09367`, payload `3961f601`, 2026-11-30, c14 r22, llama.cpp b12734, Mac mini, the draft's app):** app and dmg `Notarized Developer ID`, stapled, codesign ok, minos 14.0; engine 2611300558001, Metal abi `bac5050d`; `qwen2.5:1.5b` 122.5 to 122.6, `llama3` 31.1 to 31.5, `qwen3.5:2b` 62.6 to 62.9, every layer on Metal; speech 7/7; MLX `qwen3.5:2b-nvfp4` 77.4 to 78.3; sfx two clips identical; 0 crash lines.
- **Before (`v0.40.19-rc.1.xollama` dry-run draft, run 46170762369, head `55ed03770`, payload `13f87ccd`, 2026-11-28, c14 r21, llama.cpp b12734, Mac mini, the draft's app):** app and dmg `Notarized Developer ID`, codesign ok, minos 14.0; `qwen2.5:1.5b` 124.7 to 125.5, `llama3` 31.3 to 31.7, `qwen3.5:2b` 60.1 to 63.1 tok/s (all layers on Metal); speech 7/7; MLX `qwen3.5:2b-nvfp4` 76.5 to 77.5 (baseline 77.6 to 78.5, about 1.5 % lower: upstream v0.40.18's MLX kernel rework); sfx 2 clips; 0 crash.
- **Before (`v0.40.17-rc.1.xollama` first dry-run draft, run 44954357653, head `01caf80be`, payload `1690dc3a`, 2026-11-21, Mac mini, `mac-ci.sh`, c14 r18):** Gatekeeper `Notarized Developer ID` for app and dmg, stapler, codesign ok, minos 14.0; `qwen2.5` 125.1, `llama3` 31.3, `qwen3.5` 63.0 tok/s; MLX `qwen3.5:2b-nvfp4` 77.6–78.5; speech 7 voices http 200; sound effects 2 clips; 0 crash lines. Targeted (bug-360): `OLLAMA_NUM_PARALLEL=2`, two concurrent 256-token requests on the MLX model: the draft 1.21× one alone, runner `parallel=2`; the installed app (`0.40.9-rc.1`) 2.04×, `parallel=1`. Stands for the second draft (macOS loads one Metal device).
- **Before (`v0.40.16-xollama.2` dry-run draft, run 44529456338, head `e82a07fc1`, payload `74f198bf`, 2026-11-19, Mac mini, `mac-ci.sh` + `mac-mlx.sh` + `mac-sfx.sh`, c14 r17):** app and dmg notarized (Gatekeeper "Notarized Developer ID"); `qwen2.5:1.5b` 124.3 to 125.4, `llama3` 31.2 to 31.5, `qwen3.5:2b` 60.6 to 63.2, speech 7/7, sfx clip identical twice (`d729db1f`), 0 crash lines; MLX `qwen3.5:2b-nvfp4` 76.9 to 77.8, 0 crash lines.
- **Before (`v0.40.16-xollama.1` dry-run draft, run 43929833321, head `288686881`, payload `b1ba3c82`, 2026-11-16, Mac mini, `mac-ci.sh` + `mac-mlx.sh` + `mac-sfx.sh`, c14 r16):** app and dmg notarized (Gatekeeper "Notarized Developer ID", stapler OK), codesign OK; `qwen2.5:1.5b` 125.3 to 125.5, `llama3` 31.4 to 31.7, `qwen3.5:2b` 64.2 to 64.3, speech 7/7, sfx clip identical twice (`d729db1f`), 0 crash lines; MLX `qwen3.5:2b-nvfp4` 77.1 to 78.0, 0 crash lines.
- **Before (`v0.40.16-rc.1.xollama` dry-run draft, run 43855423190, head `653206507`, payload `653d5466`, 2026-11-16, Mac mini, `mac-ci.sh` + `mac-mlx.sh`, c14 r15):** app and dmg notarized (Gatekeeper "Notarized Developer ID", stapler OK); `qwen2.5:1.5b` 120.5 to 128.0, `llama3` 31.6 to 31.8, `qwen3.5:2b` 60.7 to 62.8, speech 7/7, sfx clip identical twice (`d729db1f`), 0 crash lines; MLX (upstream v0.40.16's rebuilt darwin archive, MLX 54a70511) `qwen3.5:2b-nvfp4` through the MLX runner 77.5 to 78.6, 0 crash lines.
- **Before (`v0.40.15-xollama.4` dry-run draft, run 43832874455, head `9465e5431`, payload `6eb1bfd4`, 2026-11-16, Mac mini, `mac-ci.sh`, c14 r15):** app and dmg notarized (Gatekeeper "Notarized Developer ID", stapler OK); `qwen2.5:1.5b` 123.6 to 124.6, `llama3` 31.2 to 31.4, `qwen3.5:2b` 59.7 to 62.7, speech 7/7, sfx clip identical twice (`d729db1f`), 0 crash lines. The first `macos` job of this PR failed at notarization with Apple's HTTP 403 ("A required agreement is missing or has expired") until the owner accepted the updated agreement; nothing in the repository changed for it.
- **Before (`v0.40.15-xollama.3` dry-run draft, run 42766782065, head `d9a6880fc`, payload `6eb1bfd4`, 2026-11-10, Mac mini, `mac-ci.sh`, c14 r15):** app and dmg notarized (Gatekeeper, stapler OK); `qwen2.5:1.5b` 122.7 to 125.3, `llama3` 31.1 to 31.6, `qwen3.5:2b` 60.5 to 63.9, speech 7/7, sfx clip identical twice (`d729db1f`), 0 crash lines.
- **Before (`v0.40.15-xollama.2` dry-run draft, run 42495737455, head `f775e5082`, payload `19cd8db1`, 2026-11-08, Mac mini, `mac-ci.sh`, c14 r12):** app and dmg notarized (Gatekeeper, stapler, codesign OK); `qwen2.5:1.5b` 125.3 to 125.6, `llama3` 31.5 to 31.8, `qwen3.5:2b` 64.1 to 64.3; speech 7/7; two sound-effect clips identical; 0 crash lines.
- **Before (`v0.40.15-xollama.1` dry-run draft, run 42472365086, head `00db0731b`, payload `e266639c`, 2026-11-08, Mac mini, `mac-ci.sh`, c14 r11):** app and dmg notarized (Gatekeeper, stapler, codesign OK); `qwen2.5:1.5b` 120.9 to 124.6, `llama3` 31.5 to 31.8, `qwen3.5:2b` 60.5 to 63.3; speech 7/7; two sound-effect clips identical; 0 crash lines.
- **Before (`v0.40.15-rc.1.xollama` dry-run draft, run 42188849849, head `a91fcb32e`, 2026-11-06, Mac mini, `mac-ci.sh`, c14 r9):** Gatekeeper, stapler, codesign OK; MLX `mlx_metal_v3`/`v4` from the v0.40.15 pin; `qwen2.5:1.5b` 122.9 to 125.1, `llama3` 31.4 to 31.7, `qwen3.5:2b` 61.4 cold, 62.8 to 63.1; speech 7/7; two sound-effect clips. MLX 54a70511: `qwen3.5:2b-nvfp4` 78.3 to 79.3 tok/s through the bundle's MLX runner, 0 crashes.
- **Before (`v0.40.14-rc.1.xollama` dry-run draft, run 41648907356, head `05ca7de47`, 2026-11-03, Mac mini, `mac-ci.sh`, c14 r9):** Gatekeeper, stapler, codesign OK; MLX `mlx_metal_v3`/`v4` from the v0.40.14 pin; `qwen2.5:1.5b` 124.0 to 125.0, `llama3` 31.2 to 31.8, `qwen3.5:2b` 59.2 cold, 63.4 to 63.7; speech 7/7; two sound-effect clips. MLX (upstream #19392): `qwen3.5:2b-nvfp4` 78.4 to 79.6 tok/s through the bundle's MLX runner, 0 crashes.
- **Before (`v0.40.13-xollama.2` dry-run draft, run 41609845061, head `29c625bc6`, 2026-11-03, Mac mini, `mac-ci.sh`, c14 r8):** Gatekeeper, stapler, codesign OK; engine `2611030148001` on Metal, every layer offloaded; `qwen2.5:1.5b` 124.0 to 124.3, `llama3` 31.4 to 31.6, `qwen3.5:2b` 62.7 to 63.0; speech 7/7; one sound effect, same seed identical; 0 crash lines. The published app, a rebuild of the same tree: the same result (124.9 / 31.6 / 63.5, speech 7/7).
- **Before (`v0.40.13-xollama.1` r5 draft, run 41346199774, 2026-11-01, Mac mini, `mac-ci.sh`, c14 r5):** Gatekeeper, stapler, codesign OK; `qwen2.5:1.5b` 125, `llama3` 31.7, `qwen3.5:2b` 63.5; speech 7/7 with KittenTTS (r4: 6 of 7, the job thread's stack, fixed by audio.cpp 0010), crash lines 0; the first sound effect on a Mac, 3 s loaded, same seed identical.
- **Before (`v0.40.13-rc.1.xollama` dry-run draft, run 41034691512, 2026-10-30, Mac mini, `mac-ci.sh`):** Gatekeeper `Notarized Developer ID` on app and DMG, staples validate, codesign ok; MLX `mlx_metal_v3`/`v4` from the v0.40.13 pin; version right; engine c13 through Metal ("abi ggml bac5050ddc8c matches"); qwen2.5 124.4 to 125.7 / llama3 31.2 to 31.6 / qwen3.5 60.5 to 63.6 tok/s (512 tokens, 26/26, 29/29 and 33/33 layers; qwen3.5's first run 60.5 cold); speech 7/7 (narrator "shoot", as in the baseline); 0 crashes. LFM3 on macOS: the load stays on opencoti and c13 refuses it by name, `unknown model architecture: 'lfm3'` (no routing on a platform without stock llama-server). Self-update not run (no change to `app/updater`).
- **Before (`v0.40.6-xollama.1`, 2026-10-22, Mac mini):** signing/notarize/staple/codesign ok; version right; qwen2.5 125.5 / llama3 31.5 / qwen3.5 63.2 tok/s; speech 7/7; 0 crashes; self-update 0.40.6-xollama → .1 verified.

### G12. The published artifact

`RELEASE.md` step 5 on what reached the release: `sha256sum -c`, the version
each binary names, both image architectures, the installer naming the fork's
releases endpoint, and `scripts/install.sh` against the release's Linux
tarballs in a clean container with no compiler (since `v0.40.17-rc.1.xollama`):
it installs, and a GPU load runs on opencoti with the shipped dlopen helper.

- **Baseline** (`v0.35.1-rc.1.xollama`, merge commit `3284571c5`): the release
  run's five jobs succeeded; seven assets, every `sha256sum.txt` line OK; the
  amd64 binary on solidPC and the arm64 binary on the Pi name the version; the
  image is `linux/amd64` and `linux/arm64` on Docker Hub and GHCR; the
  provenance block names engine `2610041714001`. `strings` finds no releases
  endpoint in the compressed installer (expected; the installed app is checked
  in G9).
- **Last run (`v0.40.26-xollama`, PR #106, cut `d52356723`, merge `23c65367d` (tree = rc.1's), release run 52136843849 (`macos=local`), payload `7fc65cdd` = rc.1's, 2026-12-27, opencoti c14 r39):** short check: `xOllamaUpdate.exe` over rc.1 on eleven2go result 0 in 6 s, version `0.40.26-xollama`, PAYLOAD_ID `7fc65cdd`, `/api/xollama` on 22434, qwen3:8b 512 tokens 129.9 tok/s on the 3090, 11434 untouched; image `linux/arm64` on dietpi5 naming `0.40.26-xollama`; promoted, Discord announced, `:latest` moved by the image run on the tag.
- **Before (`v0.40.26-rc.1.xollama`, PR #105, head `d99ff8197`, dry-run runs 52116633333 (hosted macos not acquired, cancelled) and 52120810376 (`macos=local`: the Mac mini's build), merge `88ba0ce80` (tree = the head's), release runs 52129776024 (cancelled for the Mac build) and 52131107097 (`macos=local`), payload `7fc65cdd`, 2026-12-27, opencoti c14 r39):** all 14 files OK against `sha256sum.txt`; the linux amd64 and arm64 binaries name `0.40.26-rc.1.xollama`; `install.sh` in a clean `ubuntu:24.04` installed it and llama3 loaded on opencoti 2612271233001, 33/33 layers on the 3090; images amd64 + arm64 on Docker Hub and GHCR, `:dev` = the rc's digest `377fb60e`; `strings xOllamaSetup.exe` 0 (Inno compression; the installed app checked in G9).
- **Before (`v0.40.25-xollama.2`, PR #104, head `a13e7a8d7`, dry-run runs 51660650662 (`bfe52791d`) and 51663687334, merge `7a929fd48` (tree = the head's), release runs 51669439532 (hosted macos not acquired, cancelled) and 51673013251 (`macos=local`: the Mac mini's build), payload `b6832666` (= `.1`'s), 2026-12-24, opencoti c14 r35):** 14 sums OK and equal to GitHub's digests, payload `b6832666` = the dry run's; `install.sh` in a clean `ubuntu:24.04` (0 compilers): version `0.40.25-xollama.2`, qwen2.5:1.5b 266.1 / 268.7 / 267.8 tok/s on the 3090 through opencoti, 29/29 layers, 0 crash lines; eleven2go: the published `xOllamaUpdate.exe` in 4 s, version and PAYLOAD_ID match, 130.1 to 130.2 tok/s; image `0.40.25-xollama.2` (docker-release 51675258897): linux/amd64 and linux/arm64, `:dev` moved to it.
- **Before (`v0.40.25-xollama.1`, PR #103, head `c7db81aa5`, dry-run run 51586675563, merge `a0aae345f` (tree = the head's), release run 51605737025 (macos job re-run twice: no hosted runner), payload `b6832666`, 2026-12-24, opencoti c14 r35, llama.cpp b13494 unchanged):** 14 files pass `sha256sum -c`, = GitHub's digests, payload `b6832666` (the dry run's), `xollama-linux-amd64 --version` names the version; image `linux/amd64` and `linux/arm64`; `install.sh` in a clean `ubuntu:24.04` (0 compilers) from the release files: the server names 0.40.25-xollama.1, `qwen2.5:1.5b` on the 3090 through opencoti r35 267.1 to 269.3 tok/s; eleven2go: the published `xOllamaUpdate.exe` over the draft, result 0 in 7 s, version and `PAYLOAD_ID` match, `qwen3:8b` 512 tokens at 130.1 tok/s, the owner's ollama on 11434 untouched.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** 15 assets, 14 lines pass `sha256sum -c` and equal GitHub's digests; payload `8c58364c` = the gated draft's; the amd64 and arm64 (dietpi5) binaries name the version; `install.sh` from the release in a clean ubuntu:24.04 (0 compilers) on the 3090: `qwen2.5:1.5b` 256 tokens on opencoti r32 29/29, 254.2 / 259.2 / 257.4 tok/s; the published `xOllamaUpdate.exe` (sha = the sum) over eleven2go's draft install result 0 in 4 s, version and `PAYLOAD_ID` match, `qwen3:8b` 512 tokens 129.5 / 129.6, 11434 untouched. Pre-release, not promoted.
- **Before (`v0.40.24-xollama.2`, PR #100, head `df81be830`, dry-run run 50572282603, merge `5068d2e36` (tree = the head's), release run 50589328625, payload `57e180c6`, 2026-12-20, opencoti c14 r32 (engine 2612200122001, cuda/cuda12/sbsa rebuilt, ABI `2e90213d` unchanged; vulkan, macos, media, membw r31's bytes), llama.cpp b13448):** 15 assets, 14 lines pass `sha256sum -c`, payload `57e180c6` = the gated draft's; amd64 and arm64 (dietpi5) binaries name the version; `install.sh` from the release in a clean ubuntu:24.04 (0 compilers) on the 3090: `qwen2.5:1.5b` 256 tokens on opencoti r32 29/29, 259.9 / 263.3 / 259.1 tok/s; the published `xOllamaUpdate.exe` (sha = the sum) over eleven2go's draft install result 0 in 6 s, version and `PAYLOAD_ID` match, `qwen3:8b` 512 tokens 129.3 / 129.3 on opencoti, 11434 untouched. Promoted Latest; Discord run 50594287906; `:latest` docker-release 50594287791 on the tag.
- **Before (`v0.40.24-xollama.1`, PR #99, head `b25b6a3c7`, dry-run runs 50515224177 (`df5222260`), 50517344564 (`f9681c3f4`) and 50523915193, merge `f64e18f96` (tree = the head's), release run 50525712880, payload `8bf44028`, 2026-12-19, opencoti c14 r31 (engine 2612191129001, every GPU library rebuilt, ABI `2e90213d`; `membw` new), llama.cpp b13448):** 15 assets, 14 lines pass `sha256sum -c`, payload `8bf44028` = the gated draft's; amd64 and arm64 (dietpi5) binaries name the version; `install.sh` from the release in a clean ubuntu:24.04 (0 compilers) on the 3090: `qwen2.5:1.5b` 256 tokens on opencoti r31 29/29, 261.5 / 262.2 / 262.9 tok/s; the published update installer over eleven2go's draft install result 0 in 7 s, version and payload match, 11434 untouched. Targeted `xollama archive` on the third dry run's binary: a pre-v0.40 model of the gate store exported and imported with the same ID; a sealed system archive refused a wrong password, restored with the right one.
- **Before (`v0.40.24-rc.1.xollama` and `v0.40.24-xollama`, PRs #97/#98, head `46a0ac8bc` (cut `479da066d`, tree = rc.1's), dry-run runs 50248151771 and 50263767955, release runs 50252844259 (merge `4aa75bd09`) and 50266546401 (merge `51250c069`), payload `ccf88556`, 2026-12-18, c14 r30 unchanged, llama.cpp b13448, MLX `30cf178b`):** 15 assets, 14 lines pass `sha256sum -c`, payload `ccf88556`; amd64 and arm64 (dietpi5) binaries name the version; `install.sh` from the release in a clean ubuntu:24.04 (0 compilers) on the 3090: `qwen2.5:1.5b` 256 tokens on opencoti r30 29/29, 252.3 / 252.1 / 255.0 tok/s; images linux/amd64 + linux/arm64. Release `v0.40.24-xollama` (short check): 15 assets, 14 sums OK, payload `ccf88556` = rc.1's, both binaries name the version; on eleven2go the published `xOllamaUpdate.exe` over rc.1: result 0 in 7 s, version and `PAYLOAD_ID` match, 22434 answers, 512 tokens 128.5 tok/s on the 3090, 11434 untouched; images on both architectures. Promoted Latest; Discord run 50273682928; `:latest` docker-release 50273774529 on the tag. The hosted macOS job of release run 50266546401 got no runner in 15 min (cancelled, no step ran) and passed on its rerun.
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** draft and both published releases: 15 assets, 14 lines pass `sha256sum -c`, payload `fb76fee6`; amd64 and arm64 (dietpi5) binaries name the version; `install.sh` from the draft in a clean ubuntu:24.04 (0 compilers) on the 3090: `qwen2.5:1.5b` 256 tokens on opencoti 29/29, 256.7 / 258.5 / 256.4 tok/s; images for both tags on two architectures. Promoted Latest; `:latest` re-run on the tag (docker-release 50060475546).
- **Before (`v0.40.22-xollama.3`, PR #94, head `e53add5e0`, dry-run run 49561273402, merge `6cf4d6ee3` (tree = the head's), release run 49632207760, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** all six jobs green; 15 assets, 14 lines pass `sha256sum -c`, payload `9f3dbb8e`; the amd64 binary and the arm64 binary on dietpi5 name `0.40.22-xollama.3` (client); `strings` finds no releases endpoint in the compressed installer (G8 checked the installed app); `install.sh` from the release in a clean ubuntu:24.04 (0 compilers) on the 3090: `qwen2.5:1.5b` 256 tokens on opencoti r30, 29/29 layers, 256.1 / 254.6 / 255.5 tok/s; image `:0.40.22-xollama.3` linux/amd64 + linux/arm64 on Docker Hub and GHCR (docker-release 49635745755); on dietpi5 the image (`image-pi.sh`, before 22:00): `arm64/linux`, `/api/xollama` names the version, the PAYLOAD names the fork's v0.40.22 runtime and engine 2612111329001, 512 tokens interleaved opencoti 10.7 to 11.3 / stock 10.8 to 11.3, speech 3/3 transcribed back, 0 crash lines, the owner's containers and 11434 untouched, the image removed. Promoted Latest; Discord run 49641234317; `:latest` re-run on the tag (docker-release 49641246328).
- **Before (`v0.40.22-xollama.2`, PR #93, head `6a5e6f1b6`, dry-run run 49416449521, merge `1b057fa1c` (tree = the head's), release run 49426962693, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** all six jobs green; 15 assets, 14 lines pass `sha256sum -c` (draft and published; the binaries are rebuilt from the merge commit, payload `9f3dbb8e` the draft's); the amd64 and arm64 binaries name `0.40.22-xollama.2`; `install.sh` in a clean ubuntu:24.04 (0 compilers) on the 3090, `qwen2.5:1.5b` 256 tokens on opencoti r30 29/29 layers: draft 257.1 / 256.4 / 254.9, published 255.6 / 257.7 / 255.2 tok/s; image `:0.40.22-xollama.2` linux/amd64 + linux/arm64 on Docker Hub and GHCR (docker-release 49429547389); eleven2go: the published `xOllamaUpdate.exe` result 0 in 6 s, version and `PAYLOAD_ID` match, 512 tokens 104.5 (RX 9070 XT), 11434 untouched. dietpi5 part (arm64 binary and image) after the quiet hours, 08:00 CET.
- **Before (`v0.40.22-xollama.1`, PR #92, head `ae3a2e0a1`, dry-run run 49246974721, merge `28a80655c` (tree = the head's), release run 49340238719, payload `9f3dbb8e` (unchanged), 2026-12-14, c14 r30 unchanged, llama.cpp b13085):** all six jobs green; 15 assets, 14 lines pass `sha256sum -c`, payload `9f3dbb8e` = the draft's; the amd64 binary and the arm64 binary on dietpi5 name `0.40.22-xollama.1` (before the merge, the draft's arm64 binary against the released `v0.40.22-xollama` one on the same payload, three interleaved rounds, identical engine command lines: opencoti 9.97 to 10.17 / 9.96 to 12.14, stock 10.27 to 10.52 / 10.55 to 10.70 tok/s, thermal spread); `install.sh` from the release in a clean ubuntu:24.04 (0 compilers) on the 3090: opencoti r30, 29/29 layers, 257.1 to 258.6 tok/s, no root-owned file left in the store; image `:0.40.22-xollama.1` linux/amd64 + linux/arm64 on Docker Hub and GHCR (docker-release 49345615071); on dietpi5 the image: `arm64/linux`, `/api/xollama` names the version, the PAYLOAD names the fork's v0.40.22 runtime and engine 2612111329001, 512 tokens interleaved opencoti 10.6 to 10.9 / stock 10.8 to 11.3, speech 3/3 transcribed back, 0 crash lines, the owner's containers and 11434 untouched; eleven2go: the published `xOllamaUpdate.exe` over the draft result 0 in 6 s, version and `PAYLOAD_ID` match, the installed app names the fork's releases endpoint, `qwen3:8b` 512 tokens 128.5, 11434 untouched. Promoted Latest; Discord run 49351184907; `:latest` re-run on the tag (docker-release 49351197943).
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** rc.1: all six jobs green; 14/14 lines pass `sha256sum -c`, payload `9f3dbb8e` = the draft's; amd64 and arm64 (dietpi5) binaries name `0.40.22-rc.1.xollama`; `install.sh` from the release in a clean ubuntu:24.04 (0 compilers) on the 3090: 241.9 to 245.2 tok/s, 29/29 layers (the draft's install check: 250 to 254); Docker Hub and GHCR `linux/amd64` + `linux/arm64`. Then `v0.40.22-xollama` (empty cut commit `c640aa2fe`, tree `ca722dfe7` = rc.1's, PR #91, merge `73540d861`, release run 49090747932, all six jobs green, payload `9f3dbb8e`): short check on eleven2go, `xOllamaUpdate.exe` over rc.1 result 0 in 7 s, `0.40.22-xollama`, `PAYLOAD_ID` equal to `payload-id.txt`, `/api/xollama` answers, `qwen3:8b` 512 tokens at 125.6 tok/s on opencoti (7.2 GB), the stock ollama on 11434 untouched; promoted Latest; image run 49097547265 on the tag moved `:latest` to `:0.40.22-xollama` (Docker Hub `e9e7ba23`, amd64 + arm64).
- **Before (`v0.40.21-xollama.4`, PR #88, head `7efcff042`, dry-run run 48824303486 and release run 48839671116, merge `99d371cf3`, payload `f9117046`, 2026-12-11, c14 r30 (engine 2612111329001; every library r29's), llama.cpp b12973):** 15 assets, 14 lines pass `sha256sum -c`, payload `f9117046` = the gated draft's; amd64 binary and the arm64 binary on dietpi5 name `0.40.21-xollama.4`; `install.sh` in a clean ubuntu:24.04 (0 compilers) on the 3090, opencoti r30, 29/29 layers, 248.7 to 255.7 tok/s; image `:0.40.21-xollama.4` linux/amd64 + linux/arm64 on Docker Hub and GHCR (docker-release 48843062878); eleven2go update installer over the draft result 0 in 4 s, version and `PAYLOAD_ID` match, `qwen3:8b` 128.4; the published dmg and app Notarized Developer ID, stapled, minos 14.0, `qwen2.5:1.5b` 122.4 to 122.5 warm.
- **Before (`v0.40.21-xollama.3`, PR #87, head `4a906c13d`, dry-run run 48665534697 and release run 48677021638, merge `63ad5b908`, payload `6ba68915`, 2026-12-10/11, c14 r29 (engine 2612101820001, CUDA/Vulkan 2612101359001-004), llama.cpp b12973):** 14 files pass `sha256sum -c`, payload `6ba68915` = the gated draft's; `install.sh` in a clean ubuntu:24.04 (0 compilers) installs `0.40.21-xollama.3`, opencoti r29, 29/29 layers, 256.9 to 258.1 tok/s; image `:0.40.21-xollama.3` linux/amd64 + linux/arm64; eleven2go update installer result 0 in 6 s, version and `PAYLOAD_ID` match, 128.4 tok/s; the published dmg and app (rebuilt bytes) Notarized Developer ID, stapled, minos 14.0. Not run: the arm64 binary's `--version` on dietpi5 (owner: host kept quiet). Promoted Latest, `:latest` re-run on the tag.
- **Before (`v0.40.21-xollama.2`, PR #86, head `5ae408dc7`, dry-run run 48411607651 and release run 48428147229, payload `5f9f428f`, 2026-12-09/10, c14 r28 (engine 2612092046001, libraries r27's), llama.cpp b12973, merge `72988ffdb`, tag tree = the gated head's):** 14 sums pass; payload `5f9f428f` = the draft's; amd64 and arm64 (dietpi5) binaries name the version; image `linux/amd64` and `linux/arm64` on Docker Hub and GHCR; `install.sh` from the release URL in a clean `ubuntu:24.04` (no compiler) on the 3090, 256 tokens 251.2 to 254.4 tok/s (r28, 29/29); eleven2go update installer over the draft result 0 in 4 s, `qwen3:8b` 128.2 to 128.3; the published Mac app notarized, `qwen2.5:1.5b` 122.9 to 124.0, speech 7/7. Promoted Latest 2026-12-10 00:42; Discord run 48433071434.
- **Before (`v0.40.21-xollama.1`, PR #83, head `3ea2cf6c1`, dry-run run 47662773955 and release run 47676088200, payload `c96b8b09`, 2026-12-06, c14 r26, llama.cpp b12973):** 14 sums pass, payload `c96b8b09` = the draft's; both binaries name the version (arm64 on dietpi5); the image `linux/amd64` and `linux/arm64`; eleven2go's update installer over the draft result 0 in 6 s, `qwen3:8b` 128.8 tok/s; the Mac app updated itself from 0.40.19-xollama (checksum verified, notarized), 125.0 tok/s; `install.sh` from the release URL in a clean `ubuntu:24.04` container on the 3090 256 tokens 252.4 to 256.2 tok/s (r26, 29/29).
- **Before (`v0.40.21-rc.2.xollama`, PR #81, release run 47550271207, then `v0.40.21-xollama`, PR #82, release run 47553504775, 2026-12-05, c14 r25):** rc.2: 14 sums pass, payload `e29938af` = the draft's; `install.sh` from the release URL in a clean container on the 3090 256 tokens 250.4 tok/s (r25, 29/29); eleven2go update installer 128.6 to 128.7; the Mac app notarized, 126.1, speech 7/7, MLX 77.1, 2 sfx clips. The release (tree matches rc.2): short check: eleven2go update installer over rc.2, version, `PAYLOAD_ID`, `/api/xollama`, 128.8 tok/s; the Mac app notarized, version, 126.2; the arm64 binary on dietpi5; solidPC's service swapped onto it (r25, `mistral` 87.8 to 88.7, `X-Context-Window` 42); promoted Latest, Discord posted.
- **Before (`v0.40.21-rc.1.xollama`, PR #80, release run 47523051251, 2026-12-05, c14 r24, pre-release):** all six jobs green; 15 assets, 14 lines pass `sha256sum -c`; payload `a77b7945` = the draft's; amd64 and arm64 (dietpi5) binaries report the version; `install.sh` from the release URL in a clean ubuntu:24.04 on the 3090: 256 tokens 244.9 tok/s, opencoti r24, 29/29 layers; solidPC's `ollama.service` swapped onto the release tarballs: `mistral` 512 tokens 87.9 to 88.4 tok/s, 33/33 on the 3090; the published Mac app and dmg accepted (Notarized Developer ID), `qwen2.5` 126.0 to 126.2, `llama3` 32.0 to 32.3, `qwen3.5:2b` 63.8 to 63.9, speech 7/7, MLX nvfp4 76.9 to 77.9, 2 sfx clips, 0 crashes; docker-release 47524543429 green (`:dev`). eleven2go's update installer over the draft's install: queued behind opencoti's claim.
- **Before (`v0.40.19-xollama.2`, PR #79, merge `f0bafa3c4`, release run 47423495917, 2026-12-04, c14 r24):** all six jobs green; 15 assets, 14 lines pass `sha256sum -c`; payload `9f188137` = the draft's; the merge's tree = the gated `e486438e2`'s; `install.sh` in a clean `ubuntu:24.04` (no compiler) against the release, engine 2612041620001, `qwen2.5:1.5b` 29/29 layers on the 3090, 256 tokens at 256.7 tok/s; the amd64 and dietpi5 arm64 binaries report the version; the update installer on eleven2go result 0 (4 s), PAYLOAD_ID `9f188137`, `/api/xollama` 22434, `qwen3:8b` 128.8 / 128.7 tok/s, 11434 untouched; the published app and dmg `Notarized Developer ID`, `qwen2.5:1.5b` 122.1 to 122.2, `llama3` 31.1 to 31.4, `qwen3.5:2b` 61.8 to 62.1, speech 7/7, MLX 76.4 to 77.2, sfx, 0 crash lines. Promoted Latest; Discord run 47430084275; docker-release 47430081732 on the tag for `:latest`.
- **Before (`v0.40.19-xollama.1`, PR #78, merge `d56e3b5c2`, release run 46484195239, 2026-11-30, c14 r22):** all six jobs green; 15 assets, 14 lines pass `sha256sum -c`; payload `3961f601` = the drafts'; the merge's tree = the gated `e1680474d`'s; `install.sh` in a clean `ubuntu:24.04` (no compiler) against the release, engine 2611300558001, `qwen2.5:1.5b` 29/29 layers on the 3090, 256 tokens at 78.9 tok/s beside RomulusAI's training (owner's go, no claim: not a measurement); the amd64 and dietpi5 arm64 binaries report the version; the update installer on eleven2go result 0 (7 s), PAYLOAD_ID `3961f601`, `/api/xollama` 22434, `qwen3:8b` 129.5 / 131.0 tok/s, 11434 untouched; the published app and dmg `Notarized Developer ID`, `qwen2.5:1.5b` 124.0 to 124.2, `llama3` 31.5 to 31.8, `qwen3.5:2b` 61.9 to 62.0, speech 7/7, MLX 76.3 to 77.3, sfx, 0 crash lines. Promoted Latest; Discord run 46492048495; docker-release 46492050989: `:latest` = `:0.40.19-xollama.1` (Docker Hub `a188175c`, GHCR `a05df7ff`) on the tag.
- **Before (`v0.40.19-xollama`, PR #77, release run 46195464448, 2026-11-28, c14 r21; rc.2 the same, run 46192349104):** all six jobs green; 15 assets, 14 lines pass `sha256sum -c`; payload `13f87ccd` = rc.1's and rc.2's; `tree matches v0.40.19-rc.2.xollama`; `install.sh` in a clean `ubuntu:24.04` against the release, `qwen2.5:1.5b` on the 3090 through opencoti 253.4 tok/s (rc.2 252.4), 29/29 layers; the amd64 and dietpi5 arm64 binaries report the version; the update installer on eleven2go result 0 (over rc.2; rc.2's over rc.1), `/api/xollama` 22434, `qwen3:8b` 129.9 / 130.3 tok/s, 11434 untouched; the published app and dmg `Notarized Developer ID`, `qwen2.5:1.5b` 125.3 to 125.5, `llama3` 31.4, `qwen3.5:2b` 62.6 to 62.7, MLX 76.7 to 77.4, 0 crash lines.
- **Before (`v0.40.19-rc.1.xollama`, merge `d245e47c3`, release run 46182909765, 2026-11-28, c14 r21):** all six jobs green; 15 assets, 14 lines pass `sha256sum -c`; payload `13f87ccd` = the draft's; the merge's tree = the gated `55ed03770`'s; `install.sh` in a clean `ubuntu:24.04` (no compiler) against the release, `qwen2.5:1.5b` on the 3090 through opencoti 242.0 tok/s, 29/29 layers; arm64 binary on dietpi5 reports the version; the update installer over the draft on eleven2go result 0, `/api/xollama` 22434, `qwen3:8b` 130.1 / 130.7 tok/s, 11434 untouched; the published Mac app and dmg notarized, `qwen2.5:1.5b` 125.1 to 125.4, MLX 76.7 to 77.5, 7 voices, sfx; image `:0.40.19-rc.1.xollama` amd64 + arm64 (docker-release 46184066049).
- **Before (`v0.40.17-xollama.2`, merge `60699bdee`, release run 45354590625, 2026-11-24, c14 r18):** all six jobs green; 16 assets, 15 lines pass `sha256sum -c`; payload `1690dc3a` = the draft's and `.1`'s; the tag on the merge, whose tree = the gated head's. `install.sh` from the published files in a clean `ubuntu:24.04` (no compiler): installed, `0.40.17-xollama.2`, `qwen2.5:1.5b` whole on the 3090 on opencoti r18, 300 tokens 251.1 to 252.0 tok/s (`.1` 256.6 to 258.7; the same binary's `min_p` A/B in the release header shows the gap is run-to-run, not the default). `:latest` = `:0.40.17-xollama.2` (Docker Hub `3cb17a97`, GHCR `2a8574fb`; docker-release 45358500211 after promotion), Discord run 45358475937.
- **Before (`v0.40.17-xollama.1`, merge `8b7aadf30`, release run 45072728029, 2026-11-22, c14 r18):** all seven jobs green; 16 assets, 15 lines pass `sha256sum -c`; payload `1690dc3a` = the draft's and `v0.40.17-xollama`'s; the merge tree `e7a59eeac` = the gated head's (the binaries are rebuilds: Go build IDs differ); amd64 and arm64 (dietpi5) binaries name `0.40.17-xollama.1`; image run 45074274005 `linux/amd64` + `linux/arm64` on Docker Hub and GHCR, `:latest` unmoved until the promotion; `strings` finds no endpoint in the compressed installer (expected); `install.sh` from the published tarballs in a clean `ubuntu:24.04` (no compiler): base, engine and MLX (NVIDIA found) installed, `qwen2.5:1.5b` 300 tokens three times on the 3090 on opencoti, 256.6 / 258.7 / 256.9 tok/s, whole on the GPU, shipped dlopen helper. Promoted Latest; Discord run 45075585531; docker-release 45075596016 on the tag after the promotion: `:latest` = `:0.40.17-xollama.1` (Docker Hub `2dcd923d958a`, GHCR `2cf673e13c86`, amd64 and arm64).
- **Before (`v0.40.17-rc.1.xollama`, merge `1fabf960d`, release run 44970804814, 2026-11-22, c14 r18; then `v0.40.17-xollama`, merge `2f3d3dedc`, release run 44981364079, `tree matches`):** rc.1: all six jobs green, 16 assets (the seven Linux tarballs included), 15 lines pass `sha256sum -c`, payload `1690dc3a`, both Linux binaries name the tag; `install.sh` from the release URL in a clean `ubuntu:24.04` (no compiler) installed base, engine and MLX (NVIDIA found), `qwen2.5:1.5b` 29/29 on the 3090 on opencoti, 247 tok/s; eleven2go update installer 0, 120.5 / 124.4; the Mac app notarized, 125.0 / 31.2 / 62.5, MLX 77.0, speech 7, sound effects 2. The installer-strings check counts 0, as for `.2` (`xOllamaSetup.exe` is compressed); the feed is in the app log. explorer.exe restarted on eleven2go (owner, standing rule since 2026-11-22): the tray app started its server, 121.7. Release, short check: update installer over rc.1 0, version `0.40.17-xollama`, `PAYLOAD_ID` equal, the app's server on 22434, 124.1, 100% VRAM; promoted Latest; Discord run 44982570490; `test-install` re-run on the Latest release: both runners pass. solidPC's `ollama.service` swapped to it on the owner's word (payload from the release tarballs, backup `.bak-20261122-050002`): `mistral` 512 tokens 87.6 tok/s on opencoti r18, 33/33 on the 3090. `:latest` moved by re-running the image workflow on the tag after promotion: Docker Hub `163da5aa`, GHCR `9d28fcdb`.
- **Before (`v0.40.16-xollama.2`, merge `498e7611d`, release run 44564686589, 2026-11-19, c14 r17):** all six jobs green; 8 files pass `sha256sum -c`, payload `74f198bf` = the dry run's; both Linux binaries name the tag; eleven2go update installer over the draft install result 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 124.3 / 124.7, 11434 untouched; the Mac's published app and dmg notarized, 125.0 to 125.3 / 31.1 to 31.6 / 58.8 to 62.9, MLX `qwen3.5:2b-nvfp4` 77.0 to 77.9, speech 7/7, sfx `d729db1f`; promoted, Discord run 44571160794; docker-release 44571177126: `:latest` = `:0.40.16-xollama.2` (Docker Hub `83dcf364`, GHCR `7fee7d9f`, amd64 and arm64).
- **Before (`v0.40.16-xollama.1`, merge `9e95a26a1`, release run 43948925111, 2026-11-16, c14 r16):** all six jobs green; 8 files pass `sha256sum -c`, payload `b1ba3c82` = the dry run's; both Linux binaries name the tag; eleven2go update installer over the draft install result 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 123.3 / 124.7, 11434 untouched; the Mac's published app and dmg notarized and codesigned, 125.3 to 125.4 / 31.4 to 31.7 / 63.5 to 63.7, MLX `qwen3.5:2b-nvfp4` 77.1 to 78.0, speech 7/7, sfx `d729db1f`; promoted, Discord run 43953390837; docker-release 43953413106: `:latest` = `:0.40.16-xollama.1` (Docker Hub `5fa323be`, GHCR `c7dee648`, amd64 and arm64).
- **Before (`v0.40.16-xollama`, merge `84b903ccc`, release run 43870846447, 2026-11-16, c14 r15, llama.cpp b12177):** tree `73291529` = `v0.40.16-rc.1.xollama`'s (the check printed "tree matches"); all six jobs green; 8 files pass `sha256sum -c`, payload `653d5466` = the candidate's; both Linux binaries name the tag; eleven2go update installer result 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 124.2 / 124.7, 11434 untouched; the Mac's published app notarized and codesigned, 127.9 / 31.5 to 31.6 / 62.6 to 62.7, MLX `qwen3.5:2b-nvfp4` 77.1 to 78.1, speech 7/7, sfx `d729db1f`; `:latest` = `:0.40.16-xollama` (Docker Hub `908f30d2`, GHCR `f112740d`, amd64 and arm64). The candidate `v0.40.16-rc.1.xollama` (merge `c3ba16662`, release run 43866095457) passed the same check: 8 lines OK, payload `653d5466`, eleven2go 124.2 / 124.5, the Mac 127.9 / 31.6 / 62.6, MLX 77.0 to 78.0.
- **Before (`v0.40.15-xollama.4`, merge `3a5722e55`, release run 43845950219, 2026-11-16, c14 r15):** all six jobs green first time; 8 files pass `sha256sum -c`, payload `6eb1bfd4` = the draft's; both Linux binaries name the tag; eleven2go update installer result 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 124.0 / 124.5 (the 3090; `.3`'s row is the 9070 XT), 11434 untouched; the Mac's published app notarized and codesigned, 124.3 to 124.6 / 31.2 to 31.4 / 62.4 to 62.6, speech 7/7, sfx `d729db1f`; `:latest` = `:0.40.15-xollama.4` (Docker Hub `843f75cf`, GHCR `7b6ae142`, amd64 and arm64).
- **Before (`v0.40.15-xollama.3`, merge `d9bb76a6c`, release run 42779444919, 2026-11-10, c14 r15):** all six jobs green first time; 8 files pass `sha256sum -c`, payload `6eb1bfd4` = the draft's; both Linux binaries name the tag; eleven2go update installer result 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 102.6 / 102.9; the Mac's published app notarized, 125.0 to 125.3 / 31.3 to 31.6 / 63.7 to 63.9, speech 7/7; `:latest` = `:0.40.15-xollama.3` (Docker Hub `9225a674`, GHCR `440c762d`).
- **Before (`v0.40.15-xollama.2`, merge `05d929a7b`, release run 42503573516, 2026-11-08, c14 r12):** all six jobs green first time; 8 files pass `sha256sum -c`, payload `19cd8db1` = the gated draft's; amd64 and arm64 binaries name the tag; the update installer over the draft on eleven2go exit 0 in 4 s, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 102.8 / 102.9 unpinned (the 9070 XT, eleven2go's `gpu` policy); the Mac's published app notarized, 125.2 to 125.5 / 31.5 to 31.8 / 64.1 to 64.3, speech 7/7, sound-effect clips identical. Promoted 18:53 CET; `discord-announce` 42507199245 green; docker-release 42507223945 moved `:latest` = `:0.40.15-xollama.2` (Docker Hub `a90864c0`, GHCR `485f1436`).
- **Before (`v0.40.15-xollama.1`, merge `f027bf279`, release run 42482022884, 2026-11-08, c14 r11):** all six jobs green first time; eight `sha256sum -c` lines OK, payload `e266639c…` = the draft's; the binary names the tag on amd64 and arm64; image run 42483223216 `linux/amd64` + `linux/arm64`; `strings` finds no endpoint in the compressed installer (expected). Short check on the published files: eleven2go `xOllamaUpdate.exe` over the draft exit 0 in 4 s, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` 102.3 / 102.7 on the 9070 XT (eleven2go's `gpu` policy gives it priority 1 since 2026-10-21; the earlier short checks pinned the 3090) and 122.9 / 124.8 pinned to the 3090; the stock ollama still on 11434; the Mac's published app through `mac-ci.sh`, notarized, 124.2 to 124.5 / 31.5 to 31.7 / 63.1 to 63.3, speech 7/7, sfx identical. Promoted 14:26 CET; `discord-announce` 42484954682 green; docker-release 42484973082 on the tag moved `:latest` = `:0.40.15-xollama.1` (Docker Hub `29449512`, GHCR `ca390b1d`).
- **Before (`v0.40.15-rc.1.xollama`, merge `9bb61d88e`, release run 42199100957; `v0.40.15-xollama`, merge `ba00c812c`, release run 42202455081, 2026-11-06):** rc.1: nine assets, `sha256sum -c` OK, payload `b0b7f5b8…` = the draft's (the other files rebuilds), the binary names the tag on amd64 and arm64, image run green; short check on the published files: eleven2go `xOllamaUpdate.exe` over the draft exit 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` on the 3090 123.9 / 125.2; the Mac's published app through `mac-ci.sh`, notarized, the draft's numbers, speech 7/7. The release: `tree matches v0.40.15-rc.1.xollama`, all six jobs green first time; nine assets, payload = rc.1's; eleven2go update over rc.1 exit 0, 124.6 / 125.2; the Mac 125.1 to 125.4 / 31.2 to 31.8 / 63.7 to 63.9, speech 7/7; arm64 binary names the tag. `:latest` = `:0.40.15-xollama` (Docker Hub `eee0ac7f`, GHCR `d61200eb`).
- **Before (`v0.40.14-rc.1.xollama`, merge `64531df75`, release run 41669255794; `v0.40.14-xollama`, merge `0efbfccab`, release run 41673846256, 2026-11-03):** rc.1: nine assets, `sha256sum -c` OK, payload `edabe267…` = the draft's (the other files rebuilds), the binary names the tag on amd64 and arm64, the image `linux/amd64` + `linux/arm64`; short check on the published files: eleven2go `xOllamaUpdate.exe` over the draft exit 0, version, `PAYLOAD_ID`, `/api/xollama`, `qwen3:8b` on the 3090 123.6 / 125.2; the Mac's published app through `mac-ci.sh`, notarized, the draft's numbers, speech 7/7. The release: `tree matches v0.40.14-rc.1.xollama`; the `macos` job got no hosted runner (capacity) and was re-run with `--failed`; nine assets OK, payload = rc.1's; short check: eleven2go update over rc.1 exit 0, `qwen3:8b` 124.8 / 125.1, tray running; the Mac app 126.3 / 31.5 / 63.3, speech 7/7; dietpi5: `arm64/linux`, `/api/xollama` names the tag, `PAYLOAD` lists runtime `v0.40.14-thinkbudget` and engine `2611031149001`. After promotion `:latest` = `0.40.14-xollama` on Docker Hub (`09b94ef9`) and GHCR (`633b04bf`); Discord posted (run 41682917639).
- **Before (`v0.40.13-xollama.2`, merge `18bd44d55`, release run 41621464437, 2026-11-03):** all six jobs green, nine assets, `sha256sum -c` OK; both Linux binaries name `0.40.13-xollama.2` (arm64 on dietpi5). The merge tree `0e6eddb7` is the gated head's and the payload id `b5ac9414…` the draft's, but the other seven files differ from the draft with no commit between them: the release run rebuilds every file (65 bytes of Go build ID differ in the Linux binary; no VCS stamp). So the cause given for `.1` below was wrong. The short check ran on the published files: eleven2go `xOllamaUpdate.exe` over the draft exit 0, version, `PAYLOAD_ID`, `/api/xollama` 200, `qwen3:8b` 103.2 tok/s (through `xollama serve`: eleven2go had no `explorer.exe`, so the tray app could not start, `Unable to init instance`); the Mac's published app through `mac-ci.sh`, the draft's numbers. The tag's image is `linux/amd64` and `linux/arm64`; after promotion `:latest` = `0.40.13-xollama.2` on Docker Hub (`854654ad`) and GHCR (`52686dc1`); Discord posted (run 41625555221).
- **Before (`v0.40.13-xollama.1`, merge `37a5198d2`, release run 41351329191, 2026-11-01):** all jobs green, nine assets, `sha256sum -c` OK, both Linux binaries name `0.40.13-xollama.1`, the image is `linux/amd64` and `linux/arm64` on Docker Hub and GHCR. Payload `6880be30…` = the draft's, the other seven files differ from it: a docs-only records commit went onto `dev` between the draft and the merge, and the binaries stamp the commit. So G8 and G11 were repeated on the published files with the draft's results: 3090 102.8 to 103.3 tok/s, speech 4/4 and 7/7, clips 3.4 s and 3 s.
- **Before (`v0.40.13-xollama`, cut from rc.1's tree, merge `a70ea6480`, release run 41058247942, 2026-10-30):**
  six jobs green, nine assets; the eight sums = GitHub's digests, `sha256sum
  -c` OK; payload `bb510e2a…` (rc.1's); both Linux binaries name
  `0.40.13-xollama`. The image's arm64 build failed once on a Go proxy stream
  error and passed on the re-run; after promotion `:latest` is
  `0.40.13-xollama` on Docker Hub (`aa15218e`) and GHCR (`082dbbea`), amd64 and
  arm64.
- **Before (`v0.40.13-rc.1.xollama`, merge `80b5be984`, release run 41051258440, 2026-10-30):**
  the six jobs succeeded (plan, linux amd64/arm64, windows, macos, publish);
  a published pre-release, nine assets; the eight `sha256sum.txt` lines equal
  GitHub's digests, the Linux two downloaded and `sha256sum -c` OK; payload
  id `bb510e2a…` (the dry run's); the amd64 binary on solidPC and the arm64
  one on dietpi5 name `0.40.13-rc.1.xollama`; the image (docker-release
  41052821072) is `linux/amd64` and `linux/arm64` on Docker Hub (`d3d86233`)
  and GHCR (`bb9e06d1`), `:dev` is it on both, `:latest` still `89b92fe4` /
  `30292f73` (`0.40.12-xollama.1`). The arm64 manifest differs between the
  registries only in the compressed base layer (same config `9e3a9255`, so
  the same uncompressed layers; each registry got its own push).

### G13. Custom runners

`scripts/gates/runners-wrap.sh` (root, under `claude-hooks-res run
solidpc:exclusive --perf`) runs `scripts/gates/runners-live.sh` as `ollama` on
a side server (:22999, scratch store and runners directory). It installs the
runner with `xollama runners add --dir`. A CONTROL model, a GGUF opencoti also
serves, is pinned to the runner with `tweak model --engine=<runner>`: 320
tokens, thinking on and off, a tool call. Then `/api/generate` raw and
`/api/embed` must be refused by name, and `runners remove` refused while
loaded. A CLAIMED model, of an architecture the pinned opencoti lacks and the
runner claims, must be served by the runner with no engine stated (320
tokens), and go back to stock with `--claims=false`. The CLAIMED GGUF
(`raon-1-mini-IQ4_XS.gguf`, KRAFTON/Raon-1-mini-gguf, sha256 `15d2fca1…`) is
kept in the standing `/srv/ml/gates/runners-models`, never in a run dir.

- **Last run (runner round of 2026-12-25: `runner-magnitude-0.3.52` and `runner-rustingstrata-1.8.9`, built by runner-build run 51698606419 from `d4f29b1ac` (Magnitude's darwin job re-run once for want of a hosted macOS runner), through the published `v0.40.25-xollama.2`):** solidPC (`runners-wrap.sh`): RustingStrata control Qwen3.5-4B Q6_K 101.9 / 101.8 / 97.5 tok/s, thinking + "391", tool call; claimed `raon1` 29.3 / 27.0; raw generate, embeddings and removal while loaded refused by name; claims off: stock's "wrong number of tensors". Magnitude in `almalinux:9` (glibc 2.34) on the 3090: 90.3 / 90.3 / 81.7, thinking, tool call, embeddings and removal refused; the raw generate's client (60 s) timed out on the reload the request caused (Magnitude's load takes about a minute) before the refusal, as on 0.3.31; eleven2go refused it by name. eleven2go (`windows-runners.ps1`, the installed `.2`): opencoti 3090 157.0 / 165.6; Magnitude 3090 153.8 / 154.1, 9070 XT Vulkan 128.9 / 129.5; RustingStrata 3090 170.7 / 170.7; all with thinking, tool calls and refusals; RustingStrata 9070 XT Vulkan 6.9 tok/s, and the model answered the tool request in text (the device was not lost this time). Mac mini (side server, the installed `.2` app): Magnitude Metal, Qwen3.5-0.8B Q8_0, 182.4 / 181.8, thinking, tool call, refusals. dietpi5 (`debian:trixie`, one-node NUMA view, the published arm64 binary): Magnitude CPU 10.55 / 10.63 with a tool call; RustingStrata installs and is refused by name (no CPU backend). Both installed by name from the published feed into a clean runners folder. Fixture `Qwen3.5-0.8B-Q8_0.gguf` (unsloth) now kept in `/srv/ml/gates/runners-models`.
- **Before (`v0.40.25-rc.1.xollama`, PR #101, head `783706a8a`, dry-run runs 50638902378 (`dc9747f78`) and 50650562795 (same payload), merge `6bdc932dd` (tree = the head's), release run 50653891591, payload `8c58364c`, 2026-12-20, opencoti c14 r32 unchanged, llama.cpp b13494):** solidPC linux-amd64 only (Go-only change; this morning's round ran every platform): RustingStrata 1.8.6 (`runners-wrap.sh`), control Qwen3.5-4B Q6_K 104.8 / 104.2 tok/s, thinking, tool call, raw generate and embeddings refused by name, removal while loaded refused; Raon-1-mini claimed 30.2; claims off: stock's "wrong number of tensors". Mac mini, Magnitude 0.3.44 on the draft app: bug-417 fixed (one `--model`, no projector refusal), but Magnitude reads no Ollama GGUF carrying its projector (`qwen3.5:2b`, `gemma3`, `gemma4`), nor RustingStrata (`qwen3.5:2b`).
- **Before (runner round of 2026-12-20: `runner-magnitude-0.3.44` and `runner-rustingstrata-1.8.6`, built by runner-build run 50597950076 from `e26f93b40`, through the published `v0.40.24-xollama.2`):** solidPC (`runners-wrap.sh`, control Qwen3.5-4B Q6_K, claimed Raon-1-mini): RustingStrata control 102.1 / 102.0 / 98.1 tok/s, thinking "391", tool call; claimed `raon1` 31.7; refusals by name; claims off: stock's "wrong number of tensors". Magnitude needs glibc 2.34 (solidPC's Debian 11 has 2.31), so in a clean ubuntu:24.04 on the 3090: 90.0 / 90.2 (opencoti 94.4 / 94.7), thinking, tool call, refusals. eleven2go (`windows-runners.ps1`): opencoti 3090 161.5 / 161.7; Magnitude 3090 153.0 / 153.3, 9070 XT 125.9 / 126.2; RustingStrata 3090 170.7 / 170.8, tool calls and refusals; RustingStrata 9070 XT Vulkan 6.9 and the tool call lost the device, card OK after (upstream's, as on 1.8.5). Mac mini (published `.2` app, side server): Magnitude 35.9 (opencoti 37.7) on Qwen3.5-4B, thinking, tool call, refusals; on `qwen3.5:2b` (a GGUF carrying its own projector) every load refused, "target and projector must be distinct" (bug-417, fixed on dev `d62d8add2`). dietpi5 (debian:trixie, a one-node `/sys/devices/system/node` view for the kernel's `numa=fake=8`): Magnitude on the CPU, Qwen3.5-0.8B Q8_0, 11.7 / 12.2, tool call, refusals; the 4B needs 4.9 GB, the Pi had 4.3 free. The opencoti reference on that 0.8B segfaults at load with its auto MTP drafter on arm64 (r32 and r31; drafter off 8.9, stock 10.1): mailed to opencoti (#3118). RustingStrata linux-arm64 not re-run (no GPU on the Pi, refused by name as 1.8.5).
- **Before (`v0.40.23-rc.1.xollama` and `v0.40.23-xollama`, PRs #95/#96, head `18fe9d67c` (cut `ba791064f`, tree `021c9df6` = rc.1's), dry-run run 50028046923, release runs 50048807587 (merge `ea4ac705f`) and 50054073966, payload `fb76fee6`, 2026-12-17, c14 r30 unchanged, llama.cpp b13269, MLX `30cf178b`):** solidPC (`runners-wrap.sh`, the published RustingStrata 1.8.5 linux-amd64 archive, the tree over the b13269 payload): control 102.6 / 102.1 / 98.1 tok/s, thinking + "391", tool call; claimed `raon1` 32.0 / 30.4; refusals by name; claims off: stock's "wrong number of tensors". eleven2go (`windows-runners.ps1`, the installed draft, published archives): opencoti 3090 159.8 to 160.0; Magnitude 0.3.31 3090 147.7 to 148.1, 9070 XT 127.5 to 128.6, tool calls, refusals; RustingStrata 3090 166.8 to 170.4; RustingStrata 9070 XT Vulkan 6.9 and the tool call lost the device (watchdog dump, card OK after): upstream's, as on `.3`. Targeted (llama.cpp runners, `scripts/gates/llamacpp-runners.sh`): BeeLlama 0.5.1 kvarn3 63.2 to 63.5, q6_0 + `kv_tail_tokens` 64.6, the SINQ control on opencoti 111.2; T-Qwen4 refused by name with no runner, claimed by TernaryNet 113.6, pinned 116.3 to 118.4, 0 ERROR lines.
- **Before (`v0.40.22-xollama.3`, PR #94, head `e53add5e0`, dry-run run 49561273402, merge `6cf4d6ee3` (tree = the head's), release run 49632207760, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085), eleven2go, `scripts/gates/windows-runners.ps1` against the installed draft, the published `runner-magnitude-0.3.31` and `runner-rustingstrata-1.8.5` windows-amd64 archives, `Qwen_Qwen3.5-4B-Q6_K`):** both archives install through `runners add --file` (bug-413's `VerifyDir`). Per arm 320 tokens think off x2, think on, a tool call: opencoti 3090 CUDA 159.0 / 159.3, think 160.1 (391), tool `get_weather{city:Rome}`; Magnitude 3090 CUDA 149.1 / 149.1, think 149.2, tool ok; Magnitude 9070 XT Vulkan 125.4 / 127.7, think 128.0, tool ok; **RustingStrata 3090 CUDA 170.7 / 169.8, think 170.6 (391), tool ok: bug-414 fixed** (every such load failed on `.2`). RustingStrata 9070 XT Vulkan 6.9 tok/s and a lost device on the tool call: upstream's, unchanged, reported; the card recovered (display OK). Raw generate and embed refused by name on both runners, remove refused while loaded; nothing left loaded, 3090 at 0 MiB.
- **Before (runner platforms, 2026-12-15, before publishing `runner-magnitude-0.3.31` and adding linux-arm64 to `runner-rustingstrata-1.8.5`; the archives repackaged one platform per manifest from CI builds 49495014663 and 49499115617; client: the released `.2` unless named):**
  - linux-amd64, solidPC 3090 (`runners-wrap.sh`; Magnitude in `almalinux:9`): RustingStrata control 102.5 / 102.4 / 98.2 tok/s, thinking + "391", tool call, refusals by name; claimed `raon1` 31.7 / 28.9 with thinking split; claims off: stock's "wrong number of tensors". Magnitude control 88.6 / 88.3 / 83.8, thinking, tool call, refusals; claims nothing. The first run on the CI's own packaging refused both at install (another platform's row at the same path; fixed in `package.sh` and `VerifyDir`).
  - windows-amd64, eleven2go (`scripts/gates/windows-runners.ps1`, Qwen3.5-4B Q6_K, 320 tokens): opencoti 3090 CUDA 160.1 tok/s (reference). Magnitude 3090 CUDA 147.2 / 147.6, 9070 XT Vulkan 121.0 / 121.0, thinking, tool calls, refusals by name. RustingStrata 3090 CUDA FAILED on `.2` ("failed to open nvrtc-builtins.alt64_130.dll": `{nvrtc}` handed the payload's `.alt` NVRTC); with dev (the fix, a MinGW cross-build beside the install) 170.5 / 170.5, thinking + "391", tool call, refusals. RustingStrata 9070 XT Vulkan 7.1 tok/s, then the tool-call request lost the device (GPU watchdog dump 12:04:58; the card recovered): upstream's, reported to the owner.
  - darwin-arm64, Mac mini (Metal, `runners add --file`): Magnitude Qwen3.5-0.8B Q8_0 185.7 / 185.1 tok/s, tool call. RustingStrata: no Metal backend, `unsupported`.
  - linux-arm64, dietpi5 (`debian:trixie`, one-node NUMA bind mount): both archives install; Magnitude CPU 10.77 / 10.71 tok/s, tool call; RustingStrata refused (no GPU found, no CPU backend).
- **Before (`v0.40.22-xollama.2`, PR #93, head `6a5e6f1b6`, dry-run run 49416449521, merge `1b057fa1c` (tree = the head's), release run 49426962693, payload `9f3dbb8e` (unchanged), 2026-12-15, c14 r30 unchanged, llama.cpp b13085):** the draft payload. RustingStrata 1.8.5 (solidPC, native): control Qwen3.5-4B pinned 102.5 / 102.3 / 97.4 tok/s, thinking 661 chars + "391", tool call; claimed `raon1` 31.4 / 28.5, thinking split; raw generate, embed and remove-while-loaded refused by name; claims off: stock's "wrong number of tensors". Magnitude 0.3.31 (almalinux:9 container, glibc 2.34): loads (the fix; `.1` timed every load out), control 88.5 / 88.3 / 83.5, thinking split, tool call, embed and remove-while-loaded refused by name, raw generate's client timed out on the reload. Owner's speed check, Qwen4-35B-A3B Q4_K_M (32.9 GB, split keys removed), 320 tokens, 3 interleaved rounds: Magnitude 83.3 to 83.9 tok/s, prefill 654 to 657; opencoti 64.3 to 64.6, prefill 886 to 895; the same text; first Magnitude load 235 s, then 48 s. Both published as `runner-rustingstrata-1.8.5` and (after promotion) `runner-magnitude-0.3.31`.
- **Before (`runner-magnitude-0.3.31`, 2026-12-14, not published; dev xollama with the health fix (`llm/runner_health.go`) over the `v0.40.22-xollama.1` payload `9f3dbb8e`, solidPC 3090 in an `almalinux:9` container, glibc 2.34, the engine's floor):** first run FAILED: every load timed out, the engine's ready `/health` (`{"ready":true}`) read as an error (fixed in the shim, `TestTheShimReadsARunnersHealthByItsStatus`). After the fix: control Qwen3.5-4B Q6_K pinned to the runner 88.4 / 88.2 / 85.0 tok/s, thinking 770 chars, `get_weather` called; embed and remove-while-loaded refused by name; the raw generate's client (60 s) timed out on the reload it caused at another context (the engine tuning again), so its refusal was not seen; claimed `muse-glimmer` (Muse-Glimmer-30B UD-Q4_K_XL) served by the runner 24.2 tok/s, claims off back to stock. A/B 320 tokens interleaved: Muse Glimmer runner 24.2, stock b13085 26.7 (the claim is not earned: the manifest claims nothing); Qwen3.5-4B runner 87.9 to 88.2, opencoti 94.3 to 94.7. First load 177 to 198 s (kernel tuning), then 17 to 32 s; standalone under strace: no network connect (trace export off); no engine left after a stop.
- **Before (`runner-rustingstrata-1.8.4`, 2026-12-14, on the `v0.40.22-xollama.1` payload `9f3dbb8e`, solidPC 3090):** control Qwen3.5-4B Q6_K pinned to the runner 102.5 / 102.3 / 98.1 tok/s, thinking 661 chars + "391", `get_weather` called; claimed `raon1` (Raon-1 mini IQ4_XS) 32.0 / 29.0 tok/s, thinking split by the shim; raw generate, embed and remove-while-loaded refused by name; claims off: stock's own "wrong number of tensors". The `minicpm5_moe` claim probe (OpenBMB `MiniCPM5-15B-A2.5B` Q4_K_M): served on the runner 157.7 tok/s, "391"; A/B 320 tokens interleaved, runner 156.7 to 157.5, stock b13085 151.0 to 152.2, the same text. Published; a clean store's `runners add` installs 1.8.4 from the feed with the claim.
- **Before (`v0.40.22-xollama.1`, PR #92, head `ae3a2e0a1`, dry-run run 49246974721, merge `28a80655c` (tree = the head's), release run 49340238719, payload `9f3dbb8e` (unchanged), 2026-12-14, c14 r30 unchanged, llama.cpp b13085):** solidPC 3090, the release payload: first run FAILED (bug-411, a runner's CUDA load could not open `libnvrtc-builtins.so.13.0`; the released `v0.40.22-xollama` failed the same way), fixed in `ae3a2e0a1`; after the fix the RustingStrata 1.8.2 control 96.0 / 95.7 / 92.2 tok/s with a tool call, the claimed `raon1` 30.1 tok/s, refusals by name, claims off back to stock's own "wrong number of tensors".
- **Before (`v0.40.22-rc.1.xollama`, PR #90, head `7e52b4d20`, dry-run runs 49077866384 (`531ade37a`) and 49083080773, release run 49087875409, merge `f7f658ff1`, payload `9f3dbb8e`, 2026-12-13, c14 r30 unchanged, llama.cpp b13085):** solidPC: the RustingStrata 1.8.2 control model, the claimed `raon1` and the refusals all as expected; `runners update --check` and `ps` naming the engine. With claims off, stock llama-server fails `raon1` with "wrong number of tensors": stock's own failure, which the owner reports upstream.
- **Before** (dev `339ab3da4`, 2026-12-12, the published
  `runner-rustingstrata-1.8.2` manifest with `inline_reasoning: [raon1]`,
  3090, c14 r30): CONTROL Qwen3.5-4B 320 tokens 95.4 tok/s, thinking 661
  chars then "391", the tool call `get_weather{"city":"Rome"}`; raw generate
  and embed refused by name, remove refused (1 loaded). CLAIMED Raon-1 mini:
  320 tokens 30.6 tok/s with 211 chars of reasoning in thinking and the answer
  in content (the first run had all of it in content); thinking on, "17*23":
  47 chars of thinking, content "391". Claims off: stock, which cannot load
  it (unchanged). Log: `/srv/ml/runners/logs/g13-2026-12-12.log`.
- **Baseline** (dev, 2026-12-11, RustingStrata 1.8.2 built in AlmaLinux 8,
  3090, c14 r30): CONTROL Qwen3.5-4B Q6_K on the runner, 320 tokens 95.8 tok/s
  (think off), thinking 661 chars then "391" (think on), the tool call
  `get_weather{"city":"Rome"}`; raw generate and embed refused ("runner
  rustingstrata 1.8.2 does not support …"); remove refused (1 loaded).
  CLAIMED Raon-1 mini IQ4_XS (`raon1`): claimed (Warn "served by a custom
  runner"), 320 tokens 30.0 tok/s, greedy; its reasoning comes back inside
  the content (RustingStrata does not split Raon's). With claims off it went
  to stock, and stock llama.cpp b12973 cannot load that file ("wrong number of
  tensors; expected 736, got 731").

## The first release

`v0.35.1-xollama.2`, promoted 2026-10-05, is the baseline release: G1 to G12
were all run on its tree or on the candidate tree it differs from only in the
installer script and the build script. Beside the rows above, on `.2` itself:
artifact, six checksums OK, both image architectures on Docker Hub and GHCR;
amd64 image on solidPC, `llama3`: opencoti 85.3 to 85.7 tok/s, llama.cpp 85.8
to 86.2, speech 4 of 4; arm64 image on the Pi 5 (47 °C at the start, 75 °C at
the end): opencoti 9.9 to 10.0 tok/s, llama.cpp 10.9 to 11.0, speech 3 of 3,
the owner's containers up; the Mac mini, signed and notarized:
`qwen2.5:1.5b` 128.6 to 128.9 tok/s, `llama3` 31.9 to 32.0, speech 7 of 7
answered, no crash line. `v0.35.1-xollama` and `v0.35.1-xollama.1` stay
pre-releases with a broken update installer (G9).

`v0.35.1-xollama.4`, promoted 2026-10-05 (merge `37ba94ec3`, payload id
`3ac8a57c…`, opencoti c9): the delta gates of a pin move and of a macOS app
change, on the draft and again on the published files. G3 to G7 on c9 as in
`llm/engine/pin/index.txt`; G4's decision check 7 of 7. G8/G9 on eleven2go:
small installer over `.2` refused (exit 7), over `.3` applied, full installer
and small one over it exit 0; RTX 3090 123.5 to 123.8 tok/s, RX 9070 XT 102.9
to 103.2, integrated GPU 5.0 to 5.1, speech 4 of 4, Vulkan loads as above.
G10 on the published tag: amd64 85.6 tok/s on opencoti, 85.2 to 86.3 on
llama.cpp, speech 4 of 4, `nimble` on opencoti and `clef-flash` on stock in
the image, no crash line; Pi 5 (48.8 °C to 76.3 °C) 9.8 to 10.0 tok/s on
opencoti, 10.8 to 11.0 on llama.cpp, speech 3 of 3, the owner's containers up.
G11: signed and notarized from `f433d0bc4`, `qwen2.5:1.5b` 128.6 to 128.9
tok/s, `llama3` 31.7 to 31.9, no crash line; **and the update path, new in
this release:** the installed `.3` app found `.4`, verified
`xOllama-darwin.zip` against `sha256sum.txt`, applied it on a hidden start,
passes `spctl` and `stapler`, 127 tok/s; its stage, backup and marker are in
`~/Library/Caches/xOllama`, its logs in `~/Library/Logs/xOllama`, and a stock
Ollama's download, backup and marker planted in `~/Library/Caches/ollama`
survive its start (`mac-update-34.sh` on the Mac mini). `v0.35.1-xollama.3`
stays a pre-release: it is the build that would delete a stock Ollama's staged
update on macOS.

## Not gated

Said here so nobody takes silence for a pass:

- **CUDA 12** (Maxwell, Pascal, Volta): legacy. It is pinned and shipped
  without a card to run it on, and never holds a release.
- **The NVIDIA payloads of the arm64 image** (Jetson, SBSA): no such hardware.
  That includes the engine's own arm64 CUDA library (`sbsa`, DGX Spark and
  Jetson Thor, pinned since c11): built blind, never run by opencoti or here.
  It never holds a release; the notes say so and name `XOLLAMA_ENGINE=llamacpp`.
- **Image and video models on macOS**: untested.
- **The eSpeak data path limit on Windows** (about 260 characters): not
  measured.
- **Long agentic council runs** (the benchmark tasks through a harness): a
  measurement series of their own in `plans/agentic-council-chat.md`, not a
  release gate. G5 is the gate.

- **Last run (2026-10-25):** `v0.40.11-rc.1.xollama` (release run 40180132537, merge `aa4420771b`): 8 files pass `sha256sum -c`, payload id `9336c79f…` (the draft's), the binary names the version; image `:0.40.11-rc.1.xollama` = `:dev` `d5fe5a16`, `:latest` unmoved. `v0.40.11-xollama` (run 40185196037, merge `ca85af29a3`, `tree matches v0.40.11-rc.1.xollama`): 8 files OK, the same payload id, the binary names `0.40.11-xollama`.
