---
paths:
  - app/xollama.iss
  - app/xollama-setup-pages.iss
  - app/xollama-mlx.iss
  - app/xollama-pawnio.iss
  - llama/runtime-pin-windows-mlx.txt
  - app/xollama-stop.ps1
  - app/updater/installer_script_test.go
  - app/updater/fork_payload_windows.go
  - scripts/gates/windows-update.ps1
  - docs/features/windows-installer.md
---

# The Windows installer (`app/xollama.iss`)

- **Never expand `{app}` in `InitializeSetup` or `InitializeWizard`.** Inno
  Setup creates it only once the wizard has an install directory. The
  update-only installer of `v0.35.1-xollama` asked there and ended every run
  with a runtime error (2026-10-05); the release was not promoted. Guard:
  `TestTheInstallerNeverAsksForAppBeforeItExists` in
  `app/updater/installer_script_test.go`, which reads `app/xollama.iss`,
  `app/xollama-setup-pages.iss` and `app/xollama-mlx.iss`.
- **The update-only installer (`CORE`) checks its payload in
  `PrepareToInstall`**: `PayloadRefusal` returns the message, or `''`, from
  `{app}\lib\ollama\PAYLOAD_ID` against `PKG_PAYLOAD_ID`. It is asked before
  `StopXollama`, so a machine the update is not for keeps its running xOllama.
  Guard: `TestTheUpdateInstallerStillChecksThePayload`.
- **The small installer is run by a gate, not only the full one.** G9 in
  `docs/protocols/VALIDATION.md` runs the same release's `xOllamaUpdate.exe`
  over the full install with `scripts/gates/windows-update.ps1` (copied to
  eleven2go, run with `-File`, `-Exe <path>`): exit 0, the version unchanged, a
  new server on 22434. An update built for another payload exits 7 and leaves
  the running server alone. The two candidates before `v0.35.1-xollama` had
  only ever been installed with `xOllamaSetup.exe`.
- **MLX is downloaded, never carried** (owner, 2026-10-07): installer plus
  archive would pass GitHub's 2 GiB asset cap. `app/xollama-mlx.iss`
  (`windows-mlx` hook, included by `app/xollama.iss`) fetches the archive
  `llama/runtime-pin-windows-mlx.txt` pins (`PKG_MLX_URL`, `PKG_MLX_SHA256`
  from the release workflow's `plan`); `DownloadTemporaryFile` refuses other
  bytes. `InstallMLX` runs from `CurStepChanged` in both installers;
  `KeepMLX` comes after `StopXollama` in `PrepareToInstall` (full only).
  `/MLX=auto` (NVIDIA only), `always`, `skip`; `MLX_ID` skips a match. A
  failure is said, and the install finishes without MLX. Guard:
  `TestBothInstallersFetchThePinnedMLX`.
- **The pinned archive is the fork's `ollama-windows-amd64-mlx-reldir.zip`,
  never upstream's zip**: the same MLX with `MLX_CUDA_BIN_DIR` and
  `MLX_CUDNN_BIN_DIR` set to `.`. Upstream's `mlx.dll` looks for cuDNN in
  `C:/Program Files/NVIDIA/CUDNN/bin/x64` and, without it, panics on the first
  cuDNN op and hangs the request (eleven2go, 2026-10-08). The asset comes from
  the fork (`docs/protocols/FORK-SYNC.md`).
- **PawnIO is offered: `#define PawnIOOffered 1`** since the c14 r31 pin
  move (owner, 2026-12-19: r31 ships the service on Windows; the pin component
  `membw`). At 0 `InstallPawnIO` logs `PawnIO: not offered in this release`
  and returns. The release job fails on that line, on a build without the
  service, on a runner install without the service or not `AUTO_START`, and
  when the update installer does not put back a service set to Manual. Guard
  `TestPawnIOIsOfferedOnlyWithPawnIOOffered`.
- **PawnIO and the service are NOT optional, and never block the install**
  (owner, 2026-12-25: "The service should be set auto, it has to work not
  being optional or harmful"; a ticked task from 2026-12-19, opt-in from
  2026-12-08). No `[Tasks]` row, nothing reads one. Both installers, the
  silent updater included, install the driver when missing or older, and the
  service when missing, not the pinned binary, or not `AUTO_START` and
  `RUNNING` (`MemBWServiceHealthy`, an unprivileged `sc.exe qc`/`query`). A
  refused UAC prompt is logged and recorded (`PawnIO=declined`, log only); the
  next install asks again. `app/xollama-pawnio.iss` (`pawnio` hook) fetches the pinned
  `PawnIO_setup.exe` (2.2.0, `PawnIOSHA256`) and runs it with `runas`
  (`-install -silent`) after MLX, in both installers. Every failure is only
  logged (no `MsgBox`, everything in `try`). `/PAWNIO=skip` skips both for
  one run (unattended test and managed deployments, not offered to users).
  "Harmful" is a release gate: the engine with the service running must
  decode at least as fast as without it on zns (opencoti's to fix, never
  switched off here).
  Uninstall removes it only when `PawnIO=installed`. Never change the device
  ACL: the engine reads opencoti's SYSTEM service instead (`oc-membw-svc.exe`,
  `Global\opencoti-membw-v1`, owner SYSTEM via `O:SY`). The ONE elevated step
  is `app/xollama-membw.ps1` (`dontcopy`, from `{tmp}`) through the 64-bit
  PowerShell (`{sysnative}`; a bare `powershell.exe` from the 32-bit setup put
  the service in Program Files (x86)) with `-Dir {commonpf64}\xOllama\membw`.
  It copies the service there, hashes the copy against `PKG_MEMBW_SHA256`, and
  only then installs it. It hashes with .NET (`Get-Sha256`) after taking the machine's
  `PSModulePath`: an installer started from PowerShell 7 hands 5.1 pwsh's path,
  whose `Microsoft.PowerShell.Utility` 5.1 cannot load, and `Get-FileHash`
  was "not recognized" on the v0.40.24-xollama.1 dry run (the service not
  installed; reproduced on eleven2go). Guard: the membw lines of
  `TestTheInstallersOfferPawnIOWithoutBlocking`. Never run anything from `{app}` elevated: uninstall
  is an inline `cmd /c "..."`. Test with `scripts/gates/membw-stub` (a stand-in
  service) and `membw-read`. The Inno Setup on pandorum is too old (no `DownloadTemporaryFile`);
  compile checks need 6.1+ (7.1.1 was used). Guard
  `TestTheInstallersOfferPawnIOWithoutBlocking`, `TestTheElevatedStepRunsOnlyTheCheckedBinary`.
- Prose: `docs/features/windows-installer.md`; the release steps are in
  `docs/protocols/RELEASE.md`.
