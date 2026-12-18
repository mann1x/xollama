---
paths:
  - types/xollama/**
  - cmd/tweak/**
  - create/xollama_media.go
  - docs/features/model-config.md
  - docs/xollama/tweak.mdx
  - docs/xollama/tweak-reference.mdx
---

# The model config layer (`xollama.json`)

- `types/xollama/config.go` is the schema. It is written by `xollama tweak
  model` (`cmd/tweak/`) and by a Modelfile `XOLLAMA` line (`parser/parser.go`).
  A feature block in its own file (`devices.go`, `council.go`, `engine_policy.go`, `media.go`, `tuning.go`) is a pointer
  field with its own `IsZero` and `validate`, wired into `Config.IsZero`,
  `Config.Validate` and `prune` in `cmd/tweak/fields.go` in the same commit.
  `devices` and `tuning` are pruned through `IsZero`; the council and `media` each have their own `Prune`.
  Missing one leaves an empty block on disk that reads as a stated setting.
- **The version written is the lowest that is true.** `SchemaVersion` is 14 and
  `requiredVersion` raises the floor only for a block an older build would
  misread silently: v2 for `kv.unified` / `kv.residency_mode`, v3 for a
  `devices` pin, v4 for a `council`, v5 for a role's own `num_ctx`
  (`council.<role>.num_ctx`, `setsRoleWindow`), v6 for an engine policy (`fit`,
  `kv.rolling_window`, `draft.auto_mtp_policy`; `setsEnginePolicies`), v10 for the c14 policies (`kv.vulkan_matvec_tune`, `fit.moe_strategy`, `draft.auto_mtp_policy adaptive`; `setsC14Policies`), `kv.admission_poolless`, a `tuning` block and `media.tts.threads`, v11 for sound effects (`media.sfx`), v12 for a looped-core adapter's `loop` block (`types/xollama/loop.go`), v13 for `runner_settings` / `placement`, v14 for a MoE model's `experts` block (`types/xollama/experts.go`, never a server default), v7 for a
  `media` block (`!c.Media.IsZero()`), v8 for `draft.tokens`, v9 for a
  transcriber's detector (`media.stt.vad`). Never stamp `SchemaVersion`
  unconditionally — that makes every model this build touched unreadable to
  an older xollama.
- **Launch config versus request config.** A setting that changes how the model
  *loads* (engine, KV, slots, devices) belongs in the runner's config; one that
  changes how a *turn is answered* (the council) must not. `Config.LaunchConfig`
  in `types/xollama/council.go` strips the council, and
  `llamaServerConfigForModel` in `server/routes.go` passes it (the
  `model-config` hook), so the launch never sees the council's settings. The one
  exception is a count: a council on PolyKV adds its pool seats
  (`CouncilPools`, from `councilPoolSeats`), because the engine sizes its pools
  at launch. It does NOT make
  two tags share a runner: upstream's `ManifestDigest` is in the same config,
  so a council tag and its `FROM` base swap the runner like any two tags over
  one blob (measured on b111, 2026-09-26). Add a new request-side block to
  `LaunchConfig`, not to the hook.
- **A council is a property of the model, never of the server.** `council` has
  no `XOLLAMA_*` fallback; `council.enabled` is the switch, and settings stated
  without it are refused by `validate`. `council.polykv on` requires the
  opencoti engine; `auto` is the default.
- **A media component is a digest, and a layer.** The `media` block
  (`types/xollama/media.go`: image, stt, tts, video, sfx) names each component by
  digest; `syncMediaLayers` in `create/xollama_media.go` (called from
  `ApplyModelfileLayers` in `create/manifest.go`) replaces the model's
  `xollama.MediaTypeMedia` layers with one per component, named by
  `MediaLayerName`, and refuses a digest missing from the store. In
  `cmd/tweak/media.go` a `kindBlob` row takes a file path or a digest, and
  `uploadMedia` sends the file before the create that names it.
- `cmd/tweak/fields.go` rows: a field whose questions only make sense once a
  feature is on is `quiet` — skipped silently in the full walk, skipped *with
  the reason* when a flag names it. `kindText` takes free text or `@path` to
  read a file; its usage string is `TEXT|@file|unset`.
- **`docs/xollama/tweak-reference.mdx` is generated, never edited by hand.**
  `Reference` in `cmd/tweak/reference.go` renders it from the `fields` table,
  grouped by `referenceSections`. `TestTheFlagReferenceIsCurrent` fails when the
  page is not that text and `TestEveryTweakFlagIsDocumented` when a flag is on
  neither page (`cmd/tweak/reference_test.go`). After adding, renaming or
  rewording a setting, regenerate:
  `XOLLAMA_UPDATE_DOCS=1 go test ./cmd/tweak -run TestTheFlagReferenceIsCurrent`.
- `xollama show` and the wizard name settings through one table
  (`tweak.SettingRows`); never spell a setting a second way in `cmd/cmd.go`.
- Round-trip guard: `server/modelfile_roundtrip_test.go` holds that
  `show --modelfile` prints the layer through `Config.Marshal`, so the version
  shown is the one a rebuild would store.
- Prose: `docs/features/model-config.md`, `docs/xollama/tweak.mdx`; the council
  plan is `plans/agentic-council-chat.md`; serving a council turn is
  `.claude/rules/council.md`. Registry row `model-config` in
  `docs/protocols/UPSTREAM-SYNC.md`.
