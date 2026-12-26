# Architectures the pinned opencoti does not serve

- Stock llama.cpp gains a model architecture before opencoti does (every sync
  moves `LLAMA_CPP_VERSION`; opencoti ports later). `llm/engine/arch.go`
  (`archFeatures`) lists each such architecture with the pin feature that says
  the engine serves it: `"lfm3": "arch_lfm3_v1"` (llama.cpp #31252, b11963;
  served since c14). `engine.ServesArch` asks the pin (`loadPin`, so `withPin` stubs
  it); an architecture with no row is the engine's to serve or refuse.
- `archEngine` (`server/arch_engine.go`), chained after `decisionEngine` in
  `launchXollama`, names `llamacpp` in the launch config while the pin lacks
  the feature (b13665's `quark` since the v0.40.26 sync, 2026-12-25, on opencoti's roadmap (low, owner); b13269's `bienenelfe1` and `cohere_asr_v2` since the v0.40.23
  sync, 2026-12-17, their slots the owner's call in the intake; `flint` and `qwen4exp` went back to opencoti with c14 r26, which
  declares `arch_flint_v1` and `arch_qwen4exp_v1`, 2026-12-06; b12973's `hy_v4_flash`, `raon1`, `minicpm5_moe`, `clef-omni` and `ergo` since the v0.40.21 sync, 2026-12-04, agreed with opencoti through the sync intake; b11803's `flint`, Recursive's Flint, and 25 more found by the same audit (llama.cpp b12734 vs opencoti's tree), all older in llama.cpp than the table's check, since 2026-12-02; b12651's `inkling2`, `inkling2_loop`, `domynedge`, `zaya1`, `kokoro`, `tiny-voca`, `zonos3` and `moshi` and b12257's `kimi-k31` since 2026-11-27; b12177's `ricursive`, Ripple by ricursiveai, and
  `xing4_0` were on stock under c14 r15 and went back with c14 r16,
  2026-11-16; earlier: c14 declares
  `arch_lfm3_v1`, and LFM3 went back to
  opencoti with the pin, measured 256 tokens, 2026-11-01; b12111's `limite`,
  `mistral-large4`, `clover_moe` and `metis16` were on stock under c14 r9 and
  went back with c14 r10, 2026-11-07; `gemma-embedding2`, older in llama.cpp
  than the table, got its row with c14 r11, which serves it, 2026-11-08), logged once per model at **Warn** (a fallback is loud). It is
  the same path as a model's own `engine: llamacpp`, so placement and estimate
  both see it through `llamaServerConfigForModel`.
- **An engine the model states is kept**, and **macOS keeps the load on
  opencoti** (`engine.StockShipped`): moving it there would trade the engine's
  "unknown model architecture" for the generic stockless refusal.
- **No change when opencoti ships it.** The engine declares the feature in its
  pin and the model goes back to opencoti. Tell opencoti the feature name
  (`arch_<arch>_v1`) when a row is added. A row with an empty feature records
  an architecture the pinned engine was checked to serve already.
- **Every llama.cpp move is checked**: `scripts/check-engine-archs.sh
  [<base-ref>]` diffs llama.cpp's `src/llama-arch.cpp` between the base's and
  the head's `LLAMA_CPP_VERSION` and fails for an architecture with no row. It
  runs in `.github/workflows/compat-origin.yaml` and is step 6 of the sync
  workflow in `docs/protocols/UPSTREAM-SYNC.md`. Keep rows one per line,
  `"<arch>": "<feature>",` — the script reads the file as text
  (`TestTheSyncCheckCanReadEveryRow`).
- Additive only (`server/arch_engine.go`, `llm/engine/arch.go`, the call in our
  own `server/xollama_settings.go`): no upstream file, no Registry row.
  Guards: `server/arch_engine_test.go` (the launch test fails with the call
  removed), `llm/engine/arch_test.go`. Live check:
  `scripts/gates/arch-stock.sh` (G4), which sets no `XOLLAMA_ENGINE` because
  `scripts/gates/serve-side.sh` forces opencoti; `scripts/gates/arch-route.sh`
  checks any one row (`ARCH=`, `GGUF=`) the same way, with an `engine=opencoti`
  pin as the refused control. Prose:
  `docs/features/engine-opencoti-llamafile.md`, "Architectures opencoti does
  not have yet".
- **A decision type is gated like an architecture.** `systemone_v1` says the
  engine has the route, not every `decision.type`: `llm/engine/decision_types.go`
  (`decisionTypeFeatures`, `engine.ServesDecisionType`) lists the types stock
  llama.cpp scores first, and `decisionEngine` (`server/decision_engine.go`)
  sends such a model to stock at Warn until the pin declares the type's feature;
  on macOS it stays on opencoti, which refuses it by name. First row:
  `nvidia-nemotron-decision` (llama.cpp b13263, Nemotron 3.5 Decision 8B GGUFs)
  -> `decision_nvidia_nemotron_v1`; c14 r30 refuses it by name, r31 serves it
  (opencoti 1069/1070, mail #2936). The audit of 2026-12-18 added the other
  eight types stock b13269 scores and opencoti's tree lacked
  (`vllm-decision2`, `vllm-d3`, `granite-switch`, `h2o-lightning`,
  `openbmb-minicpm-ocr-jev`, `lfm3-d1`, `lfm3-d1-omni`,
  `cloudflare-clef-omni`, each `decision_<type>_v1`): LiquidAI d1-2B
  (`lfm3-d1`) was refused by r30 by name, scored by stock. `scripts/check-engine-archs.sh`
  also fails a llama.cpp move that adds a decision type with no row (stock's
  `COMMON_DECISION_TYPE_NAMES` in `common/common.cpp`). Guards:
  `TestADecisionTypeThePinLacksGoesToStock`,
  `TestADecisionTypeThePinLacksStaysOnOpencotiOnMacOS`,
  `TestADecisionTypeNeedsItsFeature`, `TestEveryTypeTheEngineLacksIsGated`,
  `TestTheSyncCheckCanReadEveryDecisionRow`.
- **What opencoti misreads is gated too** (`engine-gaps` hook): llama.cpp's
  F8_E4M3 is type 43, which opencoti r30 reads as its own retired TURBO2_0
  (bug-4537), and Nemotron-3(.5)-Embed (#30877) is a `mistral3` whose Pixtral
  mmproj (`clip.vision.preproc_image_size`, no `image_resize_algo`) only
  stock sizes right (opencoti #2995): misreads, not refusals, and no
  architecture row can catch the second. `llm/engine/tensor_types.go`
  (`43` -> `type_f8_e4m3_v1`, r31) and `llm/engine/projectors.go`
  (`nemotron-embed` -> `arch_nemotron_embed_v1`, served since r33; since the v0.40.25 sync,
  llama.cpp b13494's `glimmer-1.5` -> `arch_glimmer15_v1` (projector type
  `muse-glimmer-1.5`, images and video; its text is the `muse-glimmer`
  architecture, so a Glimmer 1.5 GGUF without its projector stays on opencoti),
  `deepseek41-vision` -> `arch_deepseek41_vision_v1` (`deepseek41v`) and
  `nemochonk-vision` -> `arch_nemochonk_vision_v1` (a Pixtral mmproj with
  `image_resize_algo` `bicubic_opencv`), all three owner-slotted for r33,
  2026-12-20, and served since the r33 pin, 2026-12-23) feed `gapEngine`
  (`server/gap_engine.go`, after `runnerClaim`), which sends such a model to
  stock at Warn; `engineGapRefusal` (`llm/engine_gaps.go`) refuses any load
  still bound for opencoti (macOS, a stated `engine: opencoti`) by name. The
  server reads a projector's keys exactly (`ggufMetadata`'s accessors
  qualify a key with the architecture). Our reader knows type 43
  (`fs/gguf/xollama_f8.go`).
