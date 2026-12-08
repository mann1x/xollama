// app/xollama-pawnio.iss -- the PawnIO driver, opt-in.
//
// Owner, 2026-12-08: opencoti (c14 r28, 57.105-v2) reads the system's RAM
// bandwidth to pick its CPU thread count and its MoE-cache / KV-window budgets.
// Windows has no driver-free DRAM counter; PawnIO (namazso's signed WinRing0
// replacement, shared by ZenTimings, FanControl, LibreHardwareMonitor) gives
// one: the RyzenSMU PM table on AMD, the IMC counters through IntelMCHBAR on
// Intel. The engine uses PawnIO when it is installed and openable, and runs
// without it otherwise. It never installs a driver itself: that is this file.
//
// The rules (owner): OPT-IN, because xOllama installs per user and this is
// the only step that asks for administrator rights (owner, 2026-12-08: first
// "default", then opt-in with a warning once it was clear the installer is not
// elevated). It NEVER blocks the install: a failure is logged and the install
// goes on (no message box, the silent updater included).
//   - Full installer: the "pawnio" task, UNCHECKED by default, its text warning
//     of the UAC prompt. Inno remembers the choice (UsePreviousTasks) for every
//     later install and silent update.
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
// per-user installer does not have: it is started with the "runas" verb (one
// UAC prompt). Exit 0 is done; 3010 is done with a restart pending, which is
// logged and never forced.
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
  Installed := PawnIOInstalledVersion();
  if (Installed <> '') and (PawnIOCompareVersions(Installed, PawnIOMinVersion) >= 0) then begin
    Log('PawnIO: ' + Installed + ' already installed');
    exit;
  end;
#ifdef CORE
  if PawnIOState() <> 'installed' then begin
    Log('PawnIO: not chosen in the full installer; the update installer does not install it');
    exit;
  end;
#else
  if not WizardIsTaskSelected('pawnio') then begin
    Log('PawnIO: the task is unchecked (opt-in); not installing');
    exit;
  end;
  if WizardSilent and (PawnIOState() = 'declined') then begin
    Log('PawnIO: the elevation prompt was refused earlier; a silent run does not ask again');
    exit;
  end;
#endif
  if Installed <> '' then
    Log('PawnIO: ' + Installed + ' installed, older than ' + PawnIOMinVersion + '; upgrading');
  Result := True;
end;

// After the files are installed, by both installers. Nothing here can fail
// the install: every failure is logged and the procedure returns.
procedure InstallPawnIO();
var
  Setup, Why: string;
  Attempt, Code: Integer;
  Done: Boolean;
begin
  try
    if not PawnIOWanted() then
      exit;
    if not WizardSilent then
      WizardForm.StatusLabel.Caption := 'Installing the PawnIO driver (RAM bandwidth readings)...';
    Attempt := 0;
    Done := False;
    while not Done and (Attempt < PawnIOAttempts) do begin
      Attempt := Attempt + 1;
      Log(Format('PawnIO: downloading %s (attempt %d of %d)', [PawnIOURL, Attempt, PawnIOAttempts]));
      try
        DownloadTemporaryFile(PawnIOURL, 'PawnIO_setup.exe', PawnIOSHA256, nil);
        Done := True;
      except
        Why := GetExceptionMessage;
        Log(Format('PawnIO: attempt %d failed: %s', [Attempt, Why]));
      end;
    end;
    if not Done then begin
      Log('PawnIO: NOT installed: the download failed or its sha256 is not the pinned one; xOllama runs without it');
      exit;
    end;
    Setup := ExpandConstant('{tmp}\PawnIO_setup.exe');
    if not ShellExec('runas', Setup, '-install -silent', '', SW_HIDE, ewWaitUntilTerminated, Code) then begin
      if Code = ErrorCancelled then begin
        Log('PawnIO: NOT installed: the elevation prompt was refused (recorded; a silent run will not ask again)');
        SetPawnIOState('declined');
      end else
        Log(Format('PawnIO: NOT installed: the setup could not be started (%d: %s)', [Code, SysErrorMessage(Code)]));
      exit;
    end;
    if (Code = 0) or (Code = ErrorSuccessRebootRequired) then begin
      SetPawnIOState('installed');
      if Code = ErrorSuccessRebootRequired then
        Log('PawnIO: ' + PawnIOVersion + ' installed; Windows needs a restart before the driver loads')
      else
        Log('PawnIO: ' + PawnIOVersion + ' installed');
    end else
      Log(Format('PawnIO: NOT installed: the setup exited %d (%s); xOllama runs without it', [Code, SysErrorMessage(Code)]));
    DeleteFile(Setup);
  except
    Log('PawnIO: NOT installed: ' + GetExceptionMessage);
  end;
end;

// From CurUninstallStepChanged: removes PawnIO only if xOllama installed it.
procedure UninstallPawnIO();
var
  Command, Exe, Params: string;
  Code, P: Integer;
begin
  try
    if PawnIOState() <> 'installed' then begin
      Log('PawnIO: not installed by xOllama; left in place');
      RegDeleteValue(HKEY_CURRENT_USER, PawnIOStateKey, PawnIOStateValue);
      exit;
    end;
    RegDeleteValue(HKEY_CURRENT_USER, PawnIOStateKey, PawnIOStateValue);
    if not RegQueryStringValue(HKLM64, PawnIOUninstallKey, 'QuietUninstallString', Command) then begin
      Log('PawnIO: already removed');
      exit;
    end;
    // "C:\...\PawnIO_setup.exe" -uninstall -silent
    Command := Trim(Command);
    if Copy(Command, 1, 1) = '"' then begin
      Delete(Command, 1, 1);
      P := Pos('"', Command);
      Exe := Copy(Command, 1, P - 1);
      Params := Trim(Copy(Command, P + 1, Length(Command)));
    end else begin
      P := Pos(' ', Command);
      if P = 0 then begin Exe := Command; Params := ''; end
      else begin Exe := Copy(Command, 1, P - 1); Params := Trim(Copy(Command, P + 1, Length(Command))); end;
    end;
    if ShellExec('runas', Exe, Params, '', SW_HIDE, ewWaitUntilTerminated, Code) then
      Log(Format('PawnIO: uninstalled (exit %d)', [Code]))
    else
      Log(Format('PawnIO: left installed: the uninstall could not run (%d)', [Code]));
  except
    Log('PawnIO: left installed: ' + GetExceptionMessage);
  end;
end;
