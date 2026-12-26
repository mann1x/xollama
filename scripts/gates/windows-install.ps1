$exe = "$env:USERPROFILE\Downloads\xOllamaSetup.exe"; $log = "$env:USERPROFILE\Downloads\xOllamaSetup-gate.log"; $inst = "$env:LOCALAPPDATA\Programs\xOllama"
Remove-Item $log -ErrorAction SilentlyContinue
# The installer elevates once only to install or repair the RAM-bandwidth service (MemBWServiceHealthy). A limited task would put that UAC prompt on the desktop with nobody to answer it, so the task runs elevated exactly when the service is missing, not automatic or not running.
$svc = (& sc.exe qc xOllamaMemBW | Out-String) + (& sc.exe query xOllamaMemBW | Out-String); $elevate = -not (($svc -match 'AUTO_START') -and ($svc -match 'RUNNING')); "membw service before: $(if ($elevate) {'missing, not automatic or not running: elevated task'} else {'automatic and running: limited task'})"
$a = New-ScheduledTaskAction -Execute $exe -Argument "/SILENT /SUPPRESSMSGBOXES /NORESTART /LOG=`"$log`""
if ($elevate) { $p = New-ScheduledTaskPrincipal -UserId (whoami) -LogonType Interactive -RunLevel Highest } else { $p = New-ScheduledTaskPrincipal -UserId (whoami) -LogonType Interactive }
Register-ScheduledTask -TaskName 'xollama-gate-install' -Action $a -Principal $p -Force | Out-Null
$sw = [Diagnostics.Stopwatch]::StartNew()
Start-ScheduledTask -TaskName 'xollama-gate-install'
Start-Sleep 3
while ((Get-ScheduledTask -TaskName 'xollama-gate-install').State -eq 'Running' -and $sw.Elapsed.TotalSeconds -lt 900) { Start-Sleep 2 }
$r = Get-ScheduledTaskInfo -TaskName 'xollama-gate-install'
"installer: state $((Get-ScheduledTask -TaskName 'xollama-gate-install').State) result $($r.LastTaskResult) after {0:N0}s" -f $sw.Elapsed.TotalSeconds
Unregister-ScheduledTask -TaskName 'xollama-gate-install' -Confirm:$false
if (Test-Path $log) { Get-Content $log -Tail 6 }
# An elevated installer starts the tray elevated, which no user install does, and the next unelevated update then cannot replace it (v0.40.26-rc.1, 2026-12-26: result 5, "Access is denied"). Stop xOllama's own processes by PID and start the tray again from a limited interactive task.
if ($elevate) { Start-Sleep 10; Get-CimInstance Win32_Process | Where-Object { $_.ExecutablePath -like "$inst\*" } | ForEach-Object { "stopping elevated $($_.Name) pid $($_.ProcessId)"; Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue } }
if ($elevate) { Start-Sleep 3; $ta = New-ScheduledTaskAction -Execute "$inst\xOllama app.exe"; $tp = New-ScheduledTaskPrincipal -UserId (whoami) -LogonType Interactive; Register-ScheduledTask -TaskName 'xollama-gate-tray' -Action $ta -Principal $tp -Force | Out-Null; Start-ScheduledTask -TaskName 'xollama-gate-tray'; Start-Sleep 15; Unregister-ScheduledTask -TaskName 'xollama-gate-tray' -Confirm:$false; "tray restarted unelevated" }
"membw service after: $(((& sc.exe qc xOllamaMemBW | Select-String START_TYPE) -replace '\s+',' ').Trim()); $(((& sc.exe query xOllamaMemBW | Select-String 'STATE') -replace '\s+',' ').Trim())"
