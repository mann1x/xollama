# The Windows installer, and the update path it hands off to

## What already existed

`app/xollama.iss` is an Inno Setup script, built by
`scripts/build_windows.ps1 installer` and produced as `dist\xOllamaSetup.exe`.
The `windows-app` job in `.github/workflows/release.yaml` runs
`deps sign installer installerUpdate zip`, and the `release` job **fails** if
`xOllamaSetup.exe`, `xOllamaUpdate.exe` or `payload-id.txt` is missing — so
neither the installer nor the delta path is optional to a release.

It installs per-user into `%LOCALAPPDATA%\Programs\xOllama` with
`PrivilegesRequired=lowest`, puts `{app}` on the user's `Path`, registers a
URL protocol handler, and excludes `cuda_v12` from the payload — that
backend ships as a separate legacy zip because the installer would otherwise
cross GitHub's 2 GiB release-asset cap now that an engine ships inside it.

It has never been released: as of 2026-09-22 the repository has no tags and no
releases. The pipeline is complete and has simply never been run.

## Why Inno Setup and not something else

Considered and rejected, briefly, so the next person does not re-run it:

- **MSI / WiX** — the enterprise answer, and genuinely better for GPO or Intune
  deployment. It handles a ~1.5 GB per-user payload badly, per-user MSI is
  awkward, and a ProductCode makes external-updater correlation *easier*, which
  is the one thing this fork must avoid. Worth revisiting only if someone asks
  to deploy xollama to a fleet.
- **NSIS** — a lateral move from Inno with a worse wizard and worse scripting.
- **MSIX** — ruled out by the repository owner (no Microsoft Store), and the
  app-container model fights a CLI on `PATH` and GPU DLL loading anyway.
  Sideloading still needs a trusted certificate, so it does not even buy the
  signing problem back.
- **Velopack / Squirrel** — the good ideas there are about *updating*, not
  installing, and they can be adopted without changing installer. They assume
  they own the install layout, which a 1.5 GB payload with a `PATH` entry and
  native backends does not fit.

Staying on Inno also keeps `app/xollama.iss` a small, readable diff against
upstream's `app/ollama.iss`, which is the entire point of
[UPSTREAM-SYNC.md](../protocols/UPSTREAM-SYNC.md).

## The Add/Remove Programs entry is a security surface

The fork has already been overwritten once by an updater it did not own. A
stock-ollama winget manifest carries no `ProductCode`, so winget correlates on
**DisplayName + Publisher**; the Microsoft Store's background updater drove
`WindowsPackageManagerServer.exe` through that correlation and "upgraded" a
fork install back to stock. Nothing inside the application could see it, and
nothing inside the application could stop it.

So the entry this installer writes must never read like Ollama's:

| Directive | Value | Why |
|---|---|---|
| `AppId` | `{F6F806B4-…}` | our own GUID, never upstream's |
| `UninstallDisplayName` | `xOllama` | the DisplayName half of the correlation |
| `AppPublisher` | `ManniX` | the Publisher half |
| `VersionInfoProductName` / `VersionInfoCompany` | `xOllama` / `ManniX` | the setup binary's own version resource |

Changing any of those to match upstream re-opens the hole.

## The update path

Upstream's updater, which this fork inherited verbatim, does three things that
are wrong here in the same direction:

1. it asks `https://ollama.com/api/update`, which answers for Ollama;
2. it signs that query with the user's own SSH key and sends os, arch, version
   and (on macOS) the install's device id;
3. it installs the result if it is Authenticode-signed by **`Ollama Inc.`** —
   a check that **passes** for a stock ollama installer and **fails** for ours.

The background checker runs every hour and `auto_update_enabled` defaults to
`1`, so the composite behaviour was: a fresh xollama install polls ollama.com,
downloads stock `OllamaSetup.exe`, verifies it (correctly — it really is signed
by Ollama Inc.), and runs it `/VERYSILENT` over the top. It was inert only
because nothing had shipped.

`app/updater/fork.go` replaces the feed. Four differences from upstream, each
deliberate:

**The feed is the fork's own releases.**
`https://api.github.com/repos/mann1x/xollama/releases`. No server to run, and
it works the day a tag is pushed. `XOLLAMA_UPDATE_FEED` redirects it for a
private mirror or a test.

**Nothing identifying is sent.** No signature, no device id, not even the
version — a release listing is a static document, and the answer does not
change based on who asks. Asking with the user's key attached would leak a
stable identifier for nothing.

**The release is chosen here, not by the server.** The release job creates
every release as `--draft --prerelease`, which `/releases/latest` skips
entirely, so the list endpoint is used and the newest allowable release is
picked locally with a semver comparison. Pre-releases are refused unless
`XOLLAMA_UPDATE_PRERELEASE` is set — so an update happens when the owner
promotes a build, not when CI finishes. A release that carries no installer for
this platform is not an update for this platform, however new it is.

**The answer is not trusted.** The check records the sha256 that the release's
own `sha256sum.txt` gives for the asset it points at — from *the same release*,
so one release cannot hand out another's checksum — and the download is
rejected unless the bytes match. This is the check that distinguishes our
installer from another product's, which a signature check structurally cannot:
a stock ollama installer is genuinely, validly signed. A release that publishes
no checksum is refused rather than installed; refusing costs the user an update
they could have had, accepting costs the only guarantee this feed has.

The staged filename comes from `content-disposition`, which the feed controls,
so the digest is bound to the asset name it was recorded for.

### Signing

There is no code-signing certificate for xollama today, so the Authenticode
requirement is demoted to advisory: the signature is reported when one is
present and valid, and its absence is not fatal because integrity is carried by
the digest instead. The allowlist now names **our** organisation, never
`Ollama Inc.` The code that reads the signer is left in place; restore it to a
hard requirement the day a certificate exists. Until then users see a
SmartScreen warning on first install, which is the honest cost of the choice.

### `%LOCALAPPDATA%`

Upstream's Windows updater stages into `%LOCALAPPDATA%\Ollama` and, on startup,
deletes `%LOCALAPPDATA%\Ollama\updates` to clean up after the old desktop app
it replaced. On this fork both are wrong: that directory belongs to the stock
ollama xollama is designed to sit beside, the uninstaller in `app/xollama.iss`
only removes the `xOllama` one, and the sweep would delete a stock install's
staged update. Staging, the upgrade log and the marker file now live in
`%LOCALAPPDATA%\xOllama`, and the sweep is gone.

The rest of the app's state followed on 2026-09-25 (`app-state` hook). That
includes `app.log`, `server.log`, `ollama.pid` and the settings database
`db.sqlite`. The updater had moved, but these had not, and the first real
install found out why they must. On eleven2go a think-budget ollama was
running beside it and held `Ollama\server.log` open, so the app could not open
its server log. `Run` returned that error to a channel nobody logs, and the
xOllama server never started. `cleanup()` would also have stopped whatever
process a stock app had written into the shared `ollama.pid`. Settings are
**not** migrated from `%LOCALAPPDATA%\Ollama`, because they belong to the stock
app.

The login shortcut is `Startup\xOllama.lnk`, copied from the
`{app}\lib\xOllama.lnk` the installer creates. Until then the app looked for
`lib\Ollama.lnk`, which the installer never created. It also treated a stock
install's `Startup\Ollama.lnk` as its own, so xOllama never registered itself
to start at login.

## Delta updates

An update used to cost ~1.5 GB whatever changed. Measured on this payload:

| | size |
|---|---|
| `lib\ollama` total | ~1.5 GB |
| — the opencoti artifact | ~700 MB |
| — `cuda_v13` (mostly cuBLAS) | ~785 MB |
| `xollama.exe` | ~36 MB |

So a release that only moves Go code was shipping forty times the bytes it
changed, and the part that dominates — a pinned engine and a CUDA toolkit —
moves on its own, much slower schedule.

The split follows that cadence rather than any file-type boundary. The release
publishes **two installers built from the same `app/xollama.iss`**:

- `xOllamaSetup.exe` — everything. First install, and any release whose payload
  moved.
- `xOllamaUpdate.exe` — the executables and nothing under `lib\ollama`, built
  with `/DCORE=1`.

There is no diff format, no patch applier and no bespoke file replacer. The
small installer is the same Inno installer that already knows how to stop the
tray app, rewrite `PATH`, keep the uninstall entry and hand over to the running
process — it simply carries less. That is the point: the risky part of an
update is the apply step, and this changes only the download.

### Payload identity

`payloadId` in `scripts/build_windows.ps1` hashes relative path plus content
digest for every file, sorted, over **the set the installer actually ships** —
`cuda_v12` and `mlx_*` are excluded there, so they must be excluded here too or
every release would look like a payload change and the split would buy nothing.

The GPU metrics sidecar (`xollama-gpu-sidecar.exe` and its notices) sits beside
`xollama.exe`, **outside** `lib\ollama`, so both installers carry it and it is
no part of the payload id: a new sidecar travels in the small update. Built by
the `gpuSidecar` step, checked after each installer by the release workflow;
see [gpu-metrics-sidecar.md](gpu-metrics-sidecar.md#packaging).

That digest goes three places:

1. into the full installer, written to `{app}\lib\ollama\PAYLOAD_ID` — inside
   the payload, so it cannot outlive it;
2. into the release, as the `payload-id.txt` asset;
3. into the update-only installer, as `PKG_PAYLOAD_ID`.

`chooseCoreInstaller` in `app/updater/fork.go` compares (1) against (2) and
takes the small installer only when they match. **Every way of not knowing falls
back to the full installer**: no core asset for this platform, no marker on
disk, no `payload-id.txt` in the release, a marker that is not a bare sha256, or
a mismatch. Not knowing costs bytes; it never costs correctness.

`payloadId` reports its progress with `Write-Host`: a PowerShell function
returns everything it writes to the output stream, and with `Write-Output` the
update installer of v0.35.1-xollama.1 was compiled against the progress line
and the id together, so it refused every install. `requirePayloadId` now stops
a build whose id is not a bare sha256, and the release workflow runs both
installers on the runner (step "the installers install") before attaching them.

The update-only installer checks the same thing again in `PrepareToInstall`
(`PayloadRefusal`; `{app}` does not exist in `InitializeSetup`, and asking there
ended every run of the v0.35.1-xollama update with a runtime error) and
refuses, before it stops anything, with a message naming `xOllamaSetup.exe` — because it can also be run by
hand, and an install with executables but no engine is worse than no install. It
also must never appear in `[InstallDelete]`'s sweep of `{app}\lib\ollama`,
which is why that entry is `#ifndef CORE`.

## The setup pages

An interactive install walks four pages, all in `app/xollama-setup-pages.iss`
(included from `xollama.iss`, full installer only). A silent install -- the
updater's path -- shows none of them and changes nothing they would.
In particular it never removes Ollama: `InitializeWizard` builds the Ollama
page only when `not WizardSilent()`, and `NextButtonClick` checks it again.
v0.34.4-xollama.1 built the page anyway, and a silent wizard takes every
default, which was "uninstall Ollama". On eleven2go (2026-09-27) `/SILENT` ran
Ollama's uninstaller, which gave up only because Ollama was running.

1. **Ollama found.** Any Add/Remove Programs entry named `Ollama` or
   `Ollama <something>` (stock, or a fork such as `Ollama think-budget`), in
   HKCU or either HKLM view, or a bare `Programs\Ollama\ollama.exe`.
   - *Uninstall first* runs its uninstaller `/SILENT`. The silent mode matters:
     upstream's interactive dialog ticks "Remove models" by default, silent mode
     never deletes them. `%LOCALAPPDATA%\Ollama` (its app database and chats) is
     first copied to `~\.ollama\ollama-app-backup-<timestamp>`, which neither
     uninstaller removes. Inno uninstallers relaunch from `%TEMP%` and return at
     once, so the page waits (up to 3 min) for `unins000.exe` to disappear, then
     detects again.
   - *Keep it* runs xOllama beside it.
2. **Port.** 22434 (default), 11434, or custom. 11434 is greyed out, labelled
   "in use by Ollama", while an Ollama stays installed; it comes back if the
   page before removed it. Writes `XOLLAMA_HOST` to `HKCU\Environment` only for
   a port other than the default, keeping a scheme or host the user already
   had; a variable the install created is removed on uninstall, one the user
   had is not.
3. **API key.** Optional; empty skips (or keeps an existing key). *Generate*
   draws 256 bits from `BCryptGenRandom` in the server's own `xok_` +
   base64url format; *Copy* goes through `clip.exe` from a temp file, so the key
   never meets a command line. Writes `~\.ollama\xollama-server.json` (the
   SHA-256, as `envconfig.ServerKeyFileContent`) and this user's
   `~\.ollama\xollama-api-key`.
4. **KV cache.** `XOLLAMA_K_CACHE_TYPE` and `XOLLAMA_V_CACHE_TYPE` for opencoti
   (plain types and `kvarn2`–`kvarn8`, turbo tiers left out as frozen; a KVarN
   half needs a KVarN other half), and `XOLLAMA_KV_CACHE_TYPE` (`f16`, `q8_0`,
   `q4_0`), the legacy type stock llama.cpp falls back to -- read only by
   xOllama, so a stock Ollama beside it keeps `OLLAMA_KV_CACHE_TYPE`. Each list
   starts on "leave as is".

The first launch comes from the installer, whose environment predates what it
just wrote, so `AppRunParams` hands the new values to that launch explicitly.

## Things the installer must not claim

Two entries in this script were quietly taking something a stock ollama install
owns. Both are the same rule as the listen port
(`.claude/rules/default-port.md`): a cache type is shareable, an identity is not.

- **The `ollama://` URL protocol.** It was registered under
  `HKCU\Software\Classes\ollama` with `uninsdeletekey`, so installing xollama
  made it the handler for a stock install's links, and *uninstalling* xollama
  deleted the key — leaving a working ollama whose links opened nothing.

  It cannot simply be dropped, which is the part worth writing down: sign-in
  opens `https://ollama.com/connect?…&launch=true`, and **ollama.com** chooses
  the scheme it redirects back on. That is `ollama://connect`, and we do not
  control it. Declaring only `xollama://` would leave that redirect with no
  handler at all on a machine with no stock ollama, and break sign-in silently.

  So the installer always registers `xollama://`, and registers `ollama://`
  **only when `OllamaSchemeUnclaimed` finds no existing registration** in
  `HKEY_CLASSES_ROOT` (the merged HKLM + HKCU view, so a stock install in either
  hive keeps it). The `Check` gates the recorded uninstall action too: a row
  that was never installed is never removed, so this can no longer delete
  somebody else's key. `app/cmd/app/app.go` accepts either scheme.
- **`~/.ollama/models` on uninstall.** The uninstaller offers to delete it, and
  the checkbox was **pre-ticked** — six lines below a note in
  `[UninstallDelete]` saying that directory is shared and must be left alone.
  The dialog's default action is "Uninstall", so the default path through it
  deleted a stock install's model store. It is now unticked, and the caption
  says the directory is shared.

## MLX, downloaded at install

Owner, 2026-10-07: MLX ships on Windows, downloaded at install. Upstream's
`OllamaSetup.exe` leaves it out (its users unpack
`ollama-windows-amd64-mlx.zip` by hand), and ours cannot carry it either: the
installer is about 1.2 GiB and the archive 1.3 GB, over GitHub's 2 GiB
release-asset cap. Without MLX a Windows install cannot create a model from
safetensors (upstream dropped GGUF conversion in September 2026) nor run a model published only
for MLX (`embeddinggemma-2`, `laya`, the `-mlx` and nvfp4 tags). Models with
a GGUF variant run on opencoti regardless (`opencoti-first`).

`app/xollama-mlx.iss`, included by both installers (`windows-mlx` hook):

- **What:** the archive `llama/runtime-pin-windows-mlx.txt` pins. From v0.40.9
  (upstream #17956) it is upstream's own `ollama-windows-amd64-mlx.zip`: its
  `mlx.dll` embeds `..\cuda_v13` and ships the cuDNN 9 DLLs beside itself
  (`MLX_CUDNN_BIN_DIR=.`), so no cuDNN need be installed -- the fork's old
  `-reldir` build, which existed because upstream's older `mlx.dll` looked for
  cuDNN in `C:/Program Files/NVIDIA/CUDNN/bin/x64` and panicked without it, is
  retired (verified on eleven2go, 2026-10-23: no hardcoded CUDNN path in the
  v0.40.9 `mlx.dll`). The zip carries two directories: `mlx_cuda_v13\` (mlx,
  mlxc, xgrammar, openblas, the 8 cuDNN DLLs) and `cuda_v13\` (cufft64_12,
  cusolver64_12, cusparse64_12 -- the CUDA libraries MLX needs that GGML does
  not). `InstallMLX` unpacks both and MERGES the `cuda_v13` DLLs beside the
  GGML CUDA-13 backend the full installer lays in `lib\ollama\cuda_v13` (where
  `mlx.dll` finds cublas/cudart/nvrtc); it stashes and restores them across the
  full installer's `[InstallDelete]`. An update to a new release downloads the
  new archive (its `MLX_ID` differs). The release workflow's `plan` checks the
  pin and passes its URL and sha256 to the installer build (`PKG_MLX_URL`,
  `PKG_MLX_SHA256`); `DownloadTemporaryFile` refuses any other bytes.
- **When:** after the files are installed (`InstallMLX`, from
  `CurStepChanged`), by the full and the update installer alike. `/MLX=auto`
  (default) fetches only where an NVIDIA GPU is present, since MLX on Windows
  is CUDA only; `/MLX=always` forces it, `/MLX=skip` never.
- **Once:** `lib\ollama\mlx_cuda_v13\MLX_ID` holds the archive's sha256,
  written last; a match is not fetched again. The full installer clears
  `lib\ollama`, so `KeepMLX` (in `PrepareToInstall`, after xOllama is stopped)
  moves a current MLX aside and `InstallMLX` puts it back.
- **How:** unpacked with the system `tar.exe` (bsdtar reads zip; Windows 10
  1803+), else `Expand-Archive`, into a staging directory under `lib\ollama`,
  then renamed into place. 2.06 GB unpacked: the MLX and CUDA 13/cuDNN 9 DLLs
  and the CUDA headers MLX compiles kernels against.
- **Failure:** a failed download is tried again, three attempts in all, 10 s
  and then 20 s apart, each one from the start and sha256-checked (the 924 MB
  archive broke off after 5 minutes on eleven2go in G9 of v0.40.12-rc.1, WinINet
  12030, and the next download went through). One that fails three times is
  said, never hidden: a message box (the setup log when silent), and the install
  finishes without MLX; running it again retries.
- **Checked:** the release job's "the installers install" step runs the full
  installer with `/MLX=always` and refuses a missing or wrong `MLX_ID`, then
  the update installer over it. Guard `TestBothInstallersFetchThePinnedMLX`.

## PawnIO and the bandwidth service, not optional

**Installed since the c14 r31 pin** (owner, 2026-12-19), which carries the
service as the pin component `membw` (`oc-membw-svc.exe` and its NOTICES,
staged beside the engine on Windows). `#define PawnIOOffered 1` in
`app/xollama.iss`; at 0 `InstallPawnIO` logs `PawnIO: not offered in this
release` and returns, in both installers. The release job fails an installer
that logs that line or was built without the service, a runner install that
did not end with the service's copy hashed to the payload's and set to start
automatically, and an update installer that does not put back a service set
to Manual and stopped. Guard `TestPawnIOIsOfferedOnlyWithPawnIOOffered`.

opencoti (from c14 r28, 57.105-v2) reads the system's RAM bandwidth to pick its
CPU thread count and its MoE-cache / KV-window budgets. Windows has no
driver-free DRAM counter, and PawnIO (namazso's signed WinRing0 replacement,
used by ZenTimings, FanControl and LibreHardwareMonitor) gives one. The engine
uses PawnIO whenever it is installed and openable, and runs without it
otherwise. It never installs a driver itself; the installer does
(`app/xollama-pawnio.iss`, `pawnio` hook, owner 2026-12-08).

- **Not optional, never blocking** (owner, 2026-12-25: "The service should be
  set auto, it has to work not being optional or harmful"; a ticked task from
  2026-12-19, opt-in from 2026-12-08). There is no task to untick. Both
  installers, the silent updater included, run `InstallPawnIO` after their
  files are in place, after MLX. It installs the driver when it is missing or
  older than 2.2.0, and the service when it is missing, not the pinned binary,
  not set to start automatically, or not running (`MemBWServiceHealthy`, an
  unprivileged `sc.exe qc` and `sc.exe query`), so a service someone set to
  Manual or stopped is put back. xOllama installs per user
  (`PrivilegesRequired=lowest`) and this is its only step that needs an
  administrator. A user who refuses the prompt finishes the install without
  them, and the next install asks again (`PawnIO=declined` in
  `HKCU\Software\xOllama` is only logged). Every failure (download, sha256,
  a refused elevation prompt, a non-zero exit) is logged as `PawnIO: NOT
  installed: ...` and the install goes on: no message box, no exception.
- **Skipping it.** `/PAWNIO=skip` skips both for one run, for unattended test
  and managed deployments; it is not offered to users.
- **Not harmful.** A release gate: on zns (GTX 1070, Zen 2) the engine with
  the service running must decode at least as fast as without it, at the same
  depth and on the same steps. A slowdown is the engine's to fix, never a
  reason to turn the service off here.
- **Pinned.** The official `PawnIO_setup.exe` 2.2.0 from
  `namazso/PawnIO.Setup`, by URL and sha256 (`PawnIOSHA256`, equal to GitHub's
  asset digest). `DownloadTemporaryFile` refuses other bytes. It is skipped when
  PawnIO 2.2.0 or newer is already installed (its Uninstall key's
  `DisplayVersion`).
- **Elevation.** The installer is per-user (`PrivilegesRequired=lowest`) and a
  driver needs an administrator, so the setup runs with the `runas` verb
  (`-install -silent`): one UAC prompt. Exit 0 means installed. 3010 means
  installed with a restart pending, which is logged and never forced.
- **The bandwidth service** (owner, 2026-12-08: "build the small service,
  more safe", instead of opening the device to the user). The device keeps
  PawnIO's default ACL, administrators only. opencoti's `oc-membw-svc.exe`
  (pin component `membw`, feature `membw_service_v1`, contract in opencoti
  #2685/#2686) runs as **LocalSystem**, opens PawnIO itself, and publishes
  only numbers in the file mapping `Global\opencoti-membw-v1`
  (`O:SYD:P(A;;GA;;;SY)(A;;GR;;;AU)`: SYSTEM owns and writes, users read). No
  command crosses that line. The engine and `/api/xollama/system`
  (`internal/membw`) read it. The reader refuses a mapping SYSTEM does not own.
  A LocalSystem process's default owner is `BUILTIN\Administrators`, which an
  elevated process gets too, so the service names SYSTEM itself.
- **One elevated step.** `app/xollama-membw.ps1` (extracted to `{tmp}` only,
  `dontcopy`) is started once with `runas`, through the **64-bit** PowerShell
  (`{sysnative}`). A bare `powershell.exe` from the 32-bit setup ran the
  32-bit one and put the service under `Program Files (x86)`. It installs
  PawnIO when needed. It copies the service from the payload
  (`lib\ollama\engines\oc-membw-svc.exe`) into `%ProgramFiles%\xOllama\membw`,
  whose inheritance is cut to SYSTEM and Administrators (full) and Users
  (read). It hashes the copy there against `PKG_MEMBW_SHA256`
  (`scripts/build_windows.ps1`, from the staged binary), registers it
  (auto start, restart on failure), writes `SERVICE_SHA256` and starts it. The
  service never runs from the per-user folder: a file its user can write, run
  as SYSTEM, would be an escalation. An installed service with the same
  digest is not touched, so no second prompt. A build without the component
  offers the driver alone. The update installer does not touch the service:
  replacing it needs elevation.
- **Uninstall.** One elevated `cmd.exe /c "..."` built inline, never a script
  from the per-user folder. It stops and deletes the service and removes its
  folder. PawnIO is removed (its `QuietUninstallString`) only when xOllama
  installed it (`PawnIO=installed`), because other tools share the driver.
- **Checked:** the release job's install step chooses it (`/TASKS="pawnio"`),
  prints the `PawnIO:` lines and warns (it does not fail) when the hosted runner, which starts without
  PawnIO, did not get it. Guard `TestTheInstallersOfferPawnIOWithoutBlocking`.
  2026-12-08 on eleven2go, using a harness that includes the file, built with
  Inno Setup 7.1.1: both variants compile; "already installed", `/PAWNIO=skip`
  and "left in place on uninstall" all work as intended; the download,
  sha256 check and elevated start work (exit 183 on a same-version reinstall
  was logged and the install went on). The service was then checked with a
  stand-in (`scripts/gates/membw-stub`, a Go service writing the agreed block;
  reader `scripts/gates/membw-read`). Through the harness and the real script:
  installed as LocalSystem in the 64-bit Program Files, folder ACL as above.
  A wrong sha256 leaves no service and no file. A basic (non-admin) user reads
  the block and is denied write. A block made by an admin console is refused
  (`owned by S-1-5-32-544`). A second install does not prompt again. Uninstall
  removes the service and its folder and leaves a PawnIO xOllama did not
  install. Guards `TestTheInstallersOfferPawnIOWithoutBlocking`,
  `TestTheElevatedStepRunsOnlyTheCheckedBinary`; the reader's
  `internal/membw/membw_test.go`.

## Still open

- **Nothing has been released.** No tag, no release, so the feed has nothing to
  find. The first tag is what turns all of this on.
- **The delta is two tiers, not many.** A CUDA toolkit bump and an engine pin
  move both read as "payload changed" and cost the full download even though
  they are independent. Splitting `lib\ollama` into per-component archives with
  their own digests would go further, at the cost of an apply step that is no
  longer a single installer run.
- **Payload identity is checked by digest only.** The installer now writes
  `VersionInfoProductName` into its version resource, so a future check can
  read it back and refuse anything that is not `xOllama` before running it.
  That belt-and-braces check is not implemented; the digest is the gate.
- **macOS** takes the same feed (it must — the fork must not update to upstream
  there either), but has no payload split: `CoreInstaller` is empty there, so
  every update is the full bundle.
- Nothing outstanding on the URL schemes. The darwin bundle declares
  **both** `xollama` and `ollama`, which is right there and wrong on Windows for
  one reason: LaunchServices arbitrates between claimants and lets the user
  choose, and removing a bundle never removes another app's registration, so
  declaring a shared scheme on macOS takes nothing from anyone. The Windows
  registry key had neither property, which is why only that side is conditional.
  `app/darwin/xOllama.app/Contents/Info.plist` also had `CFBundleDisplayName`
  still set to `Ollama` while `CFBundleName` said `xOllama` — so Finder, the
  Dock and the Open With list all named the app `Ollama`, which is the macOS
  twin of the Add/Remove Programs DisplayName above.

## Stopping xOllama before an install or uninstall

`app/xollama-stop.ps1` stops xOllama's own processes and waits for them to
exit. The installer runs it from `PrepareToInstall`, before any file is
replaced (the engine and runners under `lib\ollama` are copied after the
executables), and the uninstaller runs it from `[UninstallRun]`. It stops:

- every process whose executable is under the install directory;
- the engines and runners (`llama-server`, `opencoti-*`, `xollama`) those
  started, wherever they run from, since `XOLLAMA_ENGINE_PATH` can point
  anywhere;
- an opencoti engine whose parent is gone. Only xOllama launches opencoti; one
  started from a shell has a live parent and is left alone.

It replaces `taskkill /im llama-server.exe`, which also stopped a stock
Ollama's runners beside it and never reached the opencoti engine.
`-List` prints what it would stop without stopping anything.

## No console windows from the desktop app

The desktop app (`xOllama app.exe`) is a GUI process with no console. When its
UI lists the integrations, it asks each one whether it is installed or running,
and on Windows the Codex, Claude Desktop and VS Code checks do that with
PowerShell. Started bare, each of those PowerShell processes got a console
window of its own: the blue window seen at every start (owner, 2026-10-28;
traced on zns: `xOllama app.exe` started `powershell.exe` and its `conhost.exe`
2.4 s after the app). The code is upstream's (`cmd/launch`), unfixed there at
v0.40.13-rc0.

Every PowerShell command in `cmd/launch` now goes through `noConsole`
(`no-console` hook), which sets `HideWindow` and `CREATE_NO_WINDOW` on Windows.
The interactive installers the launchers run in a terminal (`claude`, `qwen`,
`kimi`, `hermes`) keep their console. `TestEveryLauncherPowerShellRunsWithoutAConsole`
fails on any PowerShell command in the package that is not wrapped, so a new
upstream call is caught at the first sync.
