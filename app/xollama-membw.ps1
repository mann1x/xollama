# app/xollama-membw.ps1 -- the ONE elevated step of the xOllama installer.
#
# Run by app/xollama-pawnio.iss with the "runas" verb, so a single UAC prompt
# covers everything that needs an administrator (owner, 2026-12-08: opt-in, a
# SYSTEM service rather than opening PawnIO to the user):
#   - the PawnIO driver setup (-PawnIOSetup), when it is not installed yet;
#   - opencoti's RAM-bandwidth service (-ServiceSource/-ServiceSHA256): the
#     reader runs as LocalSystem, opens PawnIO itself, and publishes only the
#     numbers in Global\opencoti-membw-v1, which users can read and nobody but
#     SYSTEM can write. No commands cross that line.
#   - with -Uninstall: the service is stopped and deleted, its folder removed,
#     and with -RemovePawnIO the PawnIO xOllama installed is uninstalled.
#
# The service binary lives in %ProgramFiles%\xOllama\membw, never in the
# per-user install folder: a SYSTEM service run from a folder its user can
# write would hand SYSTEM to anything running as that user. The copy is
# hashed AFTER it is in the admin-only folder, so the file checked is the file
# that runs.
#
# Every outcome is written to -ResultFile (one line each, read back into the
# setup log) and to the exit code, a bitfield: 1 PawnIO failed, 2 the service
# failed, 4 a restart is needed. Nothing here stops the xOllama install.
param(
    [string]$PawnIOSetup = '',
    [string]$ServiceSource = '',
    [string]$ServiceSHA256 = '',
    [string]$ResultFile = '',
    [string]$Dir = '',
    [switch]$Uninstall,
    [switch]$RemovePawnIO
)

$ErrorActionPreference = 'Stop'
# An installer started from PowerShell 7 passes pwsh's PSModulePath to this
# Windows PowerShell 5.1, which then cannot load its own script modules:
# Get-FileHash (a function of Microsoft.PowerShell.Utility) was "not
# recognized" on the release runner (2026-12-19) and the service was not
# installed. Take the machine's path, and hash with .NET, which needs no module.
$env:PSModulePath = [Environment]::GetEnvironmentVariable('PSModulePath', 'Machine')
function Get-Sha256([string]$path) {
    $stream = [System.IO.File]::OpenRead($path)
    try {
        $sha = [System.Security.Cryptography.SHA256]::Create()
        try { return -join ($sha.ComputeHash($stream) | ForEach-Object { $_.ToString('x2') }) } finally { $sha.Dispose() }
    } finally { $stream.Dispose() }
}
$ServiceName = 'xOllamaMemBW'
$ServiceExe = 'oc-membw-svc.exe'
# The 64-bit Program Files, whichever PowerShell runs this: a 32-bit one (the
# installer is a 32-bit process) sees C:\Program Files (x86) in ProgramFiles,
# and the installer looks in {commonpf64} (eleven2go, 2026-12-08).
if (-not $Dir) {
    $pf = if ($env:ProgramW6432) { $env:ProgramW6432 } else { $env:ProgramFiles }
    $Dir = Join-Path $pf 'xOllama\membw'
}
$code = 0
$lines = New-Object System.Collections.Generic.List[string]
function Say([string]$s) { $lines.Add($s) }

function Stop-MemBW {
    $svc = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
    if (-not $svc) { return $false }
    if ($svc.Status -ne 'Stopped') {
        & sc.exe stop $ServiceName | Out-Null
        try { $svc.WaitForStatus('Stopped', [TimeSpan]::FromSeconds(20)) } catch { Say "service: did not stop in 20 s" }
    }
    return $true
}

try {
    if ($Uninstall) {
        if (Stop-MemBW) {
            & sc.exe delete $ServiceName | Out-Null
            Say "service: $ServiceName deleted"
        }
        if (Test-Path $Dir) {
            Remove-Item -Recurse -Force $Dir
            $parent = Split-Path $Dir
            if ((Test-Path $parent) -and -not (Get-ChildItem $parent -Force)) { Remove-Item -Force $parent }
            Say "service: $Dir removed"
        }
        if ($RemovePawnIO) {
            $key = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\PawnIO'
            $q = (Get-ItemProperty $key -ErrorAction SilentlyContinue).QuietUninstallString
            if ($q) {
                $p = Start-Process cmd.exe -ArgumentList '/c', $q -Wait -PassThru -WindowStyle Hidden
                Say "PawnIO: uninstalled (exit $($p.ExitCode))"
            } else { Say "PawnIO: already removed" }
        }
        return
    }

    if ($PawnIOSetup) {
        $p = Start-Process $PawnIOSetup -ArgumentList '-install', '-silent' -Wait -PassThru -WindowStyle Hidden
        switch ($p.ExitCode) {
            0 { Say "PawnIO: installed" }
            3010 { Say "PawnIO: installed; Windows needs a restart before the driver loads"; $code = $code -bor 4 }
            default { Say "PawnIO: NOT installed: the setup exited $($p.ExitCode)"; $code = $code -bor 1 }
        }
    }

    if ($ServiceSource) {
        try {
            $want = $ServiceSHA256.ToLowerInvariant()
            if ($want -notmatch '^[0-9a-f]{64}$') { throw "no pinned sha256 for the service" }
            New-Item -ItemType Directory -Force $Dir | Out-Null
            # Admin-only folder: SYSTEM and Administrators write, users read.
            & icacls.exe $Dir /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX' | Out-Null
            $staged = Join-Path $Dir "$ServiceExe.new"
            Copy-Item -Force $ServiceSource $staged
            $got = Get-Sha256 $staged
            if ($got -ne $want) {
                Remove-Item -Force $staged
                throw "the copied binary's sha256 $got is not the pinned $want"
            }
            $notice = Join-Path (Split-Path $ServiceSource) 'oc-membw-svc-NOTICES.txt'
            if (Test-Path $notice) { Copy-Item -Force $notice $Dir }
            $existed = Stop-MemBW
            Move-Item -Force $staged (Join-Path $Dir $ServiceExe)
            $bin = '"' + (Join-Path $Dir $ServiceExe) + '"'
            if ($existed) {
                & sc.exe config $ServiceName binPath= $bin start= auto obj= LocalSystem | Out-Null
            } else {
                & sc.exe create $ServiceName binPath= $bin start= auto obj= LocalSystem DisplayName= 'xOllama memory bandwidth' | Out-Null
                if ($LASTEXITCODE -ne 0) { throw "sc create exited $LASTEXITCODE" }
            }
            & sc.exe description $ServiceName 'Reads the RAM bandwidth through PawnIO for the xOllama engine and publishes only the numbers, read-only.' | Out-Null
            & sc.exe failure $ServiceName reset= 86400 actions= restart/5000/restart/30000/restart/60000 | Out-Null
            Set-Content -Path (Join-Path $Dir 'SERVICE_SHA256') -Value $want -NoNewline
            & sc.exe start $ServiceName | Out-Null
            Say "service: $ServiceName installed ($want) and started"
        } catch {
            Say "service: NOT installed: $($_.Exception.Message)"
            $code = $code -bor 2
        }
    }
} catch {
    Say "elevated step failed: $($_.Exception.Message)"
    $code = $code -bor 3
} finally {
    if ($ResultFile) { Set-Content -Path $ResultFile -Value $lines -ErrorAction SilentlyContinue }
}
exit $code
