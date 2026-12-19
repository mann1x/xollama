---
paths:
  - internal/xarchive/**
  - server/xollama_archive*.go
  - cmd/tweak/archive.go
  - api/xollama_archive.go
  - docs/xollama/archive.mdx
---

# `xollama archive` (`archive` hook)

- **Owner, 2026-12-19:** `xollama archive export|import model|system`, zip
  only. Secrets always go in the system archive, sealed when the user gives a
  password at the prompt (blank: plain files); runners as a full copy.
- **Format** (`internal/xarchive`, format 1): `xollama-archive.json`
  (`Meta`), then a model's `manifest.json` (exact bytes) and
  `blobs/sha256-<hex>` (stored, zip64), or a system's `settings.json`,
  `environment.json`, `secrets.sealed` (an inner zip, AES-256-GCM, scrypt
  N=2^17; `Seal`/`Unseal`) or `secrets/`, and `runners/`. A reader refuses a
  newer format. Bump `Format` for any layout change and keep reading the old.
- **Model** (`server/xollama_archive.go`): export streams the zip from
  `ReferencedBlobDigests` (`manifest/xollama_archive.go`) less the manifest's
  own blob (it travels as `manifest.json`; a model pulled before v0.40 has no
  such blob, and asking for it refused every one: v0.40.24-xollama.1 dry run,
  guard `TestAModelFromBeforeTheV2StoreGoesThroughAnArchive`); a list's child
  the store lacks is left out, any other missing blob refused. Import is the CLI
  sending each missing blob with `/api/blobs` (digest-checked), then
  `ArchiveModelImportHandler` writing the manifest once every blob is there
  (`WriteManifestData`). The manifest goes as `[]byte` (base64): a
  `json.RawMessage` is re-encoded and the model's digest changes. A taken name
  needs `force`. Open like create/pull (the API key decides).
- **System** (`server/xollama_archive_system.go`): loopback only, never
  proxied. Reads the server's own `~/.ollama` (not the CLI user's). Secrets
  are only `archiveSecretFiles` and `xollama-cloud/**`; any other secret path
  in an archive is skipped, never written. `XOLLAMA_API_KEY` never goes into
  `environment.json`. Import checks everything (password, settings through
  `checkArchiveSettings`) before writing; a changed file is backed up as
  `.bak-<time>`; runners only on the same GOOS/GOARCH. The upload lands
  beside the settings, never in `/tmp`.
- Guards: `internal/xarchive/xarchive_test.go`, `server/xollama_archive_test.go`
  (end to end through `tweak.ArchiveCommand`; `TestAModelImportNeedsEveryBlob`
  and `TestASystemArchiveRestoresOnlyKnownSecrets` were mutation-checked).
- Registry row `archive`. Prose: `docs/xollama/archive.mdx`.

```sh
go test ./internal/xarchive/ ./server/ -run 'Archive|EveryBlob|KnownSecrets|LoopbackOnly|SystemGoes|Unsealed|Seal|Tree|Target|Meta|Link'
```
