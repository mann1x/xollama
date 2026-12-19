// app/xollama-pawnio.iss -- the PawnIO driver, ticked by default.
//
// Owner, 2026-12-08: opencoti (c14 r28, 57.105-v2) reads the system's RAM
// bandwidth to pick its CPU thread count and its MoE-cache / KV-window budgets.
// Windows has no driver-free DRAM counter; PawnIO (namazso's signed WinRing0
// replacement, shared by ZenTimings, FanControl, LibreHardwareMonitor) gives
// one: the RyzenSMU PM table on AMD, the IMC counters through IntelMCHBAR on
// Intel. The engine uses PawnIO when it is installed and openable, and runs
// without it otherwise. It never installs a driver itself: that is this file.
//
// The rules (owner): TICKED BY DEFAULT (owner, 2026-12-19, with c14 r31 and
// its bandwidth service; it was opt-in from 2026-12-08). xOllama installs per
// user and this is the only step that asks for administrator rights, so the
// task says so and a user who will not approve unticks it and goes on. It
// NEVER blocks the install: a failure is logged and the install goes on (no
// message box, the silent updater included).
//   - Full installer: the "pawnio" task, ticked by default, its text warning
//     of the UAC prompt. Inno remembers the choice (UsePreviousTasks) for every
//     later install and silent update. After a refused prompt the task starts
//     unticked (PawnIOTasksPage).
//   - /PAWNIO=skip never installs it; /PAWNIO=auto (default) follows the task.
//   - A refused elevation prompt counts as opting out: it is recorded
//     (HKCU\Software\xOllama, PawnIO=declined) and a SILENT run (the updater)
//     never asks again. An interactive install with the task checked asks again.
//   - The update-only installer has no tasks page: it only upgrades a PawnIO
//     xOllama installed (PawnIO=installed) to a newer pin; it never installs
//     one the user did not choose.
//
// The setup is the official one, pinned below by version and sha256:
// DownloadTemporaryFile refuses any other bytes. It is skipped when PawnIO
// PawnIOMinVersion or newer is already installed (its Uninstall key). It
// installs a kernel driver, so it needs administrator rights, which this
// per-user installer does not have. It runs inside app/xollama-membw.ps1,
// started with the "runas" verb, which also installs opencoti's RAM-bandwidth
// service (see MemBWWanted): one UAC prompt for both. Exit 0 is done; 3010 is
// done with a restart pending, which is logged and never forced.
//
// Owner, 2026-12-08: the PawnIO device stays admin-only. The user-level engine
// reads the numbers the SYSTEM service publishes (Global\opencoti-membw-v1,
// opencoti #2685), never the driver.
//
// Uninstalling xOllama removes PawnIO only when xOllama installed it
// (PawnIO=installed): other tools share the driver. The device keeps PawnIO's
// default ACL (administrators only); this installer never changes it.

const
  PawnIOVersion = '2.2.0';
  PawnIOMinVersion = '2.2.0';
  PawnIOURL = 'https://github.com/namazso/PawnIO.Setup/releases/download/2.2.0/PawnIO_setup.exe';
  PawnIOSHA256 = '1f519a22e47187f70a1379a48ca604981c4fcf694f4e65b734aaa74a9fba3032';
  PawnIOUninstallKey = 'SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\PawnIO';
  PawnIOStateKey = 'Software\xOllama';
  PawnIOStateValue = 'PawnIO';
  PawnIOAttempts = 2;
  ErrorCancelled = 1223;
  ErrorSuccessRebootRequired = 3010;
  MemBWExe = 'oc-membw-svc.exe';
  MemBWService = 'xOllamaMemBW';

// Compares dotted versions numerically, missing parts as 0: -1, 0 or 1.
function PawnIOCompareVersions(A, B: string): Integer;
var
  PA, PB, NA, NB: Integer;
begin
  Result := 0;
  while (Result = 0) and ((A <> '') or (B <> '')) do begin
    PA := Pos('.', A);
    PB := Pos('.', B);
    if PA = 0 then begin NA := StrToIntDef(A, 0); A := ''; end
    else begin NA := StrToIntDef(Copy(A, 1, PA - 1), 0); Delete(A, 1, PA); end;
    if PB = 0 then begin NB := StrToIntDef(B, 0); B := ''; end
    else begin NB := StrToIntDef(Copy(B, 1, PB - 1), 0); Delete(B, 1, PB); end;
    if NA < NB then Result := -1
    else if NA > NB then Result := 1;
  end;
end;

function PawnIOInstalledVersion(): string;
begin
  Result := '';
  if not RegQueryStringValue(HKLM64, PawnIOUninstallKey, 'DisplayVersion', Result) then
    Result := '';
end;

function PawnIOState(): string;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER, PawnIOStateKey, PawnIOStateValue, Result) then
    Result := '';
end;

procedure SetPawnIOState(State: string);
begin
  RegWriteStringValue(HKEY_CURRENT_USER, PawnIOStateKey, PawnIOStateValue, State);
end;

// PawnIOTasksPage runs when the full installer shows its tasks page. The task
// is ticked by default (owner, 2026-12-19), but a user who refused the
// administrator prompt before gets it unticked, once per run, so the next
// install goes on without asking; ticking it again asks again. Inno's
// remembered task (UsePreviousTasks) would otherwise tick it back, since it
// was ticked when the prompt was refused.
#ifndef CORE
var
  PawnIOTasksSeen: Boolean;

procedure PawnIOTasksPage();
begin
#if PawnIOOffered
  if PawnIOTasksSeen then
    exit;
  PawnIOTasksSeen := True;
  if PawnIOState() = 'declined' then begin
    Log('PawnIO: the administrator prompt was refused before; the task starts unticked');
    WizardSelectTasks('!pawnio');
  end;
#endif
end;
#endif

function PawnIOWanted(): Boolean;
var
  Mode, Installed: string;
begin
  Result := False;
  Mode := Lowercase(ExpandConstant('{param:PAWNIO|auto}'));
  if Mode = 'skip' then begin
    Log('PawnIO: /PAWNIO=skip');
    exit;
  end;
#ifdef CORE
  if PawnIOState() <> 'installed' then begin
    Log('PawnIO: not chosen in the full installer; the update installer does not install it');
    exit;
  end;
#else
  if not WizardIsTaskSelected('pawnio') then begin
    Log('PawnIO: the task is unticked; not installing');
    exit;
  end;
  if WizardSilent and (PawnIOState() = 'declined') then begin
    Log('PawnIO: the elevation prompt was refused earlier; a silent run does not ask again');
    exit;
  end;
#endif
  Installed := PawnIOInstalledVersion();
  if (Installed <> '') and (PawnIOCompareVersions(Installed, PawnIOMinVersion) >= 0) then
    Log('PawnIO: ' + Installed + ' already installed')
  else begin
    if Installed <> '' then
      Log('PawnIO: ' + Installed + ' installed, older than ' + PawnIOMinVersion + '; upgrading');
    Result := True;
  end;
end;

// The RAM-bandwidth service (opencoti's oc-membw-svc.exe, pin component
// "membw"). The full installer lays it in the engine payload; the elevated
// step copies it to %ProgramFiles%\xOllama\membw (admin-only) and runs it as
// LocalSystem. It rides the pawnio opt-in: the service needs the driver.
// PKG_MEMBW_SHA256 is the pinned digest, exported by scripts/build_windows.ps1
// from the staged binary; a build without the component has none and offers
// the driver alone.
#if GetEnv("PKG_MEMBW_SHA256") != ""
  #define PKG_MEMBW_SHA256 GetEnv("PKG_MEMBW_SHA256")
#else
  #define PKG_MEMBW_SHA256 ""
#endif

function MemBWSource(): string;
begin
  Result := ExpandConstant('{app}\lib\ollama\engines\') + MemBWExe;
end;

function MemBWInstalledSHA(): string;
var
  S: AnsiString;
begin
  Result := '';
  if LoadStringFromFile(ExpandConstant('{commonpf64}\xOllama\membw\SERVICE_SHA256'), S) then
    Result := Lowercase(Trim(String(S)));
end;

function MemBWWanted(): Boolean;
begin
  Result := False;
#ifndef CORE
  if Lowercase(ExpandConstant('{param:PAWNIO|auto}')) = 'skip' then
    exit;
  if not WizardIsTaskSelected('pawnio') then
    exit;
  if WizardSilent and (PawnIOState() = 'declined') then
    exit;
  if '{#PKG_MEMBW_SHA256}' = '' then begin
    Log('membw: this installer was built without the bandwidth service; the driver alone is offered');
    exit;
  end;
  if not FileExists(MemBWSource()) then begin
    Log('membw: ' + MemBWSource() + ' is missing; not installing the service');
    exit;
  end;
  if MemBWInstalledSHA() = '{#PKG_MEMBW_SHA256}' then begin
    Log('membw: the service {#PKG_MEMBW_SHA256} is already installed');
    exit;
  end;
  Result := True;
#endif
end;

function DownloadPawnIO(): Boolean;
var
  Why: string;
  Attempt: Integer;
begin
  Result := False;
  Attempt := 0;
  while not Result and (Attempt < PawnIOAttempts) do begin
    Attempt := Attempt + 1;
    Log(Format('PawnIO: downloading %s (attempt %d of %d)', [PawnIOURL, Attempt, PawnIOAttempts]));
    try
      DownloadTemporaryFile(PawnIOURL, 'PawnIO_setup.exe', PawnIOSHA256, nil);
      Result := True;
    except
      Why := GetExceptionMessage;
      Log(Format('PawnIO: attempt %d failed: %s', [Attempt, Why]));
    end;
  end;
  if not Result then
    Log('PawnIO: NOT installed: the download failed or its sha256 is not the pinned one; xOllama runs without it');
end;

// Copies the elevated step's lines into the setup log.
procedure LogMemBWResult(ResultFile: string);
var
  Lines: TArrayOfString;
  I: Integer;
begin
  if LoadStringsFromFile(ResultFile, Lines) then
    for I := 0 to GetArrayLength(Lines) - 1 do
      Log('elevated: ' + Lines[I]);
end;

// After the files are installed, by both installers. ONE elevated run of
// xollama-membw.ps1 covers the driver and the service, so one UAC prompt at
// most. Nothing here can fail the install: every failure is logged and the
// procedure returns.
procedure InstallPawnIO();
var
  WantDriver, WantService: Boolean;
  Script, ResultFile, Params: string;
  Code: Integer;
begin
  try
#if !PawnIOOffered
    // PawnIOOffered (app/xollama.iss) is 0: not offered in this release.
    Log('PawnIO: not offered in this release; not installing');
    exit;
#endif
    WantDriver := PawnIOWanted();
    WantService := MemBWWanted();
    if not WantDriver and not WantService then
      exit;
    if WantDriver and not DownloadPawnIO() then begin
      WantDriver := False;
      if not WantService then
        exit;
    end;
    if not WizardSilent then
      WizardForm.StatusLabel.Caption := 'Installing the PawnIO driver and the RAM bandwidth service...';
    ExtractTemporaryFile('xollama-membw.ps1');
    Script := ExpandConstant('{tmp}\xollama-membw.ps1');
    ResultFile := ExpandConstant('{tmp}\membw-result.txt');
    Params := '-NoProfile -ExecutionPolicy Bypass -File "' + Script + '" -ResultFile "' + ResultFile + '"' +
              ' -Dir "' + ExpandConstant('{commonpf64}\xOllama\membw') + '"';
    if WantDriver then
      Params := Params + ' -PawnIOSetup "' + ExpandConstant('{tmp}\PawnIO_setup.exe') + '"';
    if WantService then
      Params := Params + ' -ServiceSource "' + MemBWSource() + '" -ServiceSHA256 {#PKG_MEMBW_SHA256}';
    // The 64-bit PowerShell ({sysnative}): this setup is a 32-bit process, and
    // a bare powershell.exe started the 32-bit one, which put the service under
    // Program Files (x86) while every check here looks in {commonpf64}.
    if not ShellExec('runas', ExpandConstant('{sysnative}\WindowsPowerShell\v1.0\powershell.exe'), Params, '', SW_HIDE, ewWaitUntilTerminated, Code) then begin
      if Code = ErrorCancelled then begin
        Log('PawnIO: NOT installed: the elevation prompt was refused (recorded; a silent run will not ask again)');
        SetPawnIOState('declined');
      end else
        Log(Format('PawnIO: NOT installed: the elevated step could not be started (%d: %s)', [Code, SysErrorMessage(Code)]));
      exit;
    end;
    LogMemBWResult(ResultFile);
    if WantDriver and ((Code and 1) = 0) then
      SetPawnIOState('installed');
    if (Code and 4) <> 0 then
      Log('PawnIO: ' + PawnIOVersion + ' installed; Windows needs a restart before the driver loads')
    else if WantDriver and ((Code and 1) = 0) then
      Log('PawnIO: ' + PawnIOVersion + ' installed');
    if (Code and 3) <> 0 then
      Log(Format('PawnIO: the elevated step reported failures (exit %d); xOllama runs without them', [Code]));
    DeleteFile(ExpandConstant('{tmp}\PawnIO_setup.exe'));
  except
    Log('PawnIO: NOT installed: ' + GetExceptionMessage);
  end;
end;

// From CurUninstallStepChanged: stops and deletes the bandwidth service if it
// is there, and removes PawnIO only if xOllama installed it -- in one elevated
// cmd.exe, never a script from the per-user folder (a file the user can write,
// run elevated, would be an escalation).
procedure UninstallPawnIO();
var
  Command, Dir, Params: string;
  Code: Integer;
  OursDriver, Service: Boolean;
begin
  try
    OursDriver := PawnIOState() = 'installed';
    RegDeleteValue(HKEY_CURRENT_USER, PawnIOStateKey, PawnIOStateValue);
    Dir := ExpandConstant('{commonpf64}\xOllama\membw');
    Service := DirExists(Dir);
    if not OursDriver then
      Log('PawnIO: not installed by xOllama; left in place');
    if OursDriver and not RegQueryStringValue(HKLM64, PawnIOUninstallKey, 'QuietUninstallString', Command) then begin
      Log('PawnIO: already removed');
      OursDriver := False;
    end;
    if not OursDriver and not Service then
      exit;
    Params := '';
    if Service then
      Params := Params + 'sc.exe stop ' + MemBWService + ' & sc.exe delete ' + MemBWService + ' & rmdir /s /q "' + Dir + '" & rmdir "' + ExtractFileDir(Dir) + '"';
    if OursDriver then begin
      if Service then
        Params := Params + ' & ';
      Params := Params + Command;
    end;
    // Wrapped in one pair of quotes: cmd /c strips exactly those, keeping the
    // quoted paths inside.
    if ShellExec('runas', ExpandConstant('{cmd}'), '/c "' + Params + '"', '', SW_HIDE, ewWaitUntilTerminated, Code) then
      Log(Format('PawnIO: uninstall step ran (exit %d; service removed: %d, driver removed: %d)', [Code, Ord(Service), Ord(OursDriver)]))
    else
      Log(Format('PawnIO: left installed: the uninstall step could not run (%d)', [Code]));
  except
    Log('PawnIO: left installed: ' + GetExceptionMessage);
  end;
end;
