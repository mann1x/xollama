# G13 on Windows (eleven2go): custom runners through the installed xOllama, as
# a side server on 22497 with its own model store and runners directory, so
# the installed server and its runners are left alone. Copy it over with the
# runner archives and the control GGUF, and run it in the logged-in session (an
# ssh session cannot start GPU engines):
#   scp scripts/gates/windows-runners.ps1 scripts/gates/windows-gate-run.ps1 <archives> <gguf> eleven2go:C:/Users/ManniX/xollama-runners/
#   ssh eleven2go "powershell -NoProfile -ExecutionPolicy Bypass -File C:\Users\ManniX\xollama-runners\windows-gate-run.ps1 -Script C:\Users\ManniX\xollama-runners\windows-runners.ps1 -Out C:\Users\ManniX\xollama-runners\g13.out"
# Per runner and GPU (RTX 3090 on CUDA, RX 9070 XT on Vulkan): 320 tokens
# think off twice, think on, a tool call; then the refusals by name. opencoti
# serves the same model on the 3090 as the reference. Everything it made under
# -Dir is removed at the end except the output.
param(
  [string]$Xollama = "$env:LOCALAPPDATA\Programs\xOllama\xollama.exe",
  [string]$Dir = "$env:USERPROFILE\xollama-runners",
  [string]$Model = 'Qwen_Qwen3.5-4B-Q6_K.gguf',
  [string]$Only = ''   # comma-separated engines to run (default: opencoti, magnitude, rustingstrata)
)
$x = $Xollama; $d = $Dir; $u = 'http://127.0.0.1:22497'; $log = "$d\serve.log"
if (Get-NetTCPConnection -State Listen -LocalPort 22497 -ErrorAction SilentlyContinue) { 'ABORT: 22497 in use'; exit 1 }
Remove-Item Env:XOLLAMA_ENGINE_ARGS, Env:XOLLAMA_ENGINE, Env:XOLLAMA_ENGINE_PATH -ErrorAction SilentlyContinue
$env:XOLLAMA_HOST = '127.0.0.1:22497'; $env:OLLAMA_MODELS = "$d\models"; $env:XOLLAMA_RUNNERS = "$d\runners"; $env:OLLAMA_KEEP_ALIVE = '10m'
New-Item -ItemType Directory -Force "$d\models", "$d\runners" | Out-Null
Remove-Item $log, "$log.err" -ErrorAction SilentlyContinue
$p = Start-Process -FilePath $x -ArgumentList 'serve' -WindowStyle Hidden -RedirectStandardOutput $log -RedirectStandardError "$log.err" -PassThru
$ok = $false; for ($n = 0; $n -lt 60 -and -not $ok; $n++) { Start-Sleep 1; try { [void](Invoke-RestMethod "$u/api/version" -TimeoutSec 2); $ok = $true } catch {} }
if (-not $ok) { 'ABORT: the side server did not start'; Stop-Process -Id $p.Id -Force; exit 1 }
"server $(& $x --version 2>&1 | Select-Object -Last 1)"
foreach ($a in Get-ChildItem $d -Filter 'runner-*-windows-amd64.tar.zst') { "add $($a.Name): $(& $x runners add --file $a.FullName --force 2>&1 | Select-Object -Last 1)" }
& $x runners 2>&1 | ForEach-Object { "  $_" }
Set-Content "$d\Modelfile" "FROM $d\$Model"
function Gen($tag, $think, $tools) {
  $b = @{ model = $tag; stream = $false; think = $think; options = @{ temperature = 0; num_predict = 320; num_ctx = 8192 } }
  if ($tools) { $b.messages = @(@{ role = 'user'; content = 'What is the weather in Rome? Use the tool.' }); $b.tools = @(@{ type = 'function'; function = @{ name = 'get_weather'; description = 'Weather for a city'; parameters = @{ type = 'object'; properties = @{ city = @{ type = 'string' } }; required = @('city') } } }) }
  elseif ($think) { $b.messages = @(@{ role = 'user'; content = 'What is 17*23? Answer with the number only.' }) }
  else { $b.messages = @(@{ role = 'user'; content = 'Write a detailed explanation of how a hash map works.' }) }
  try { $r = Invoke-RestMethod "$u/api/chat" -Method Post -ContentType 'application/json' -Body ($b | ConvertTo-Json -Depth 10) -TimeoutSec 1800
    $c = [string]$r.message.content; if ($c.Length -gt 50) { $c = $c.Substring(0, 50) }
    $t = if ($r.message.tool_calls) { " tool " + ($r.message.tool_calls | ConvertTo-Json -Depth 6 -Compress) } else { '' }
    '{0} tok {1:N1} tok/s ({2}) thinking {3} chars content {4}{5}' -f $r.eval_count, ($r.eval_count / ($r.eval_duration / 1e9)), $r.done_reason, ([string]$r.message.thinking).Length, ($c -replace "`n", ' '), $t
  } catch { "FAILED: $($_.ErrorDetails.Message) $($_.Exception.Message)" } }
function Unload($tag) { try { Invoke-RestMethod "$u/api/generate" -Method Post -ContentType 'application/json' -Body (@{ model = $tag; keep_alive = 0 } | ConvertTo-Json) -TimeoutSec 120 | Out-Null } catch {}; Start-Sleep 5 }
$gpus = @(@{ n = '3090'; b = 'CUDA'; dev = 'name:NVIDIA GeForce RTX 3090' }, @{ n = '9070xt'; b = 'Vulkan'; dev = 'name:AMD Radeon RX 9070 XT' })
$arms = @(@{ e = 'opencoti'; g = $gpus[0] })
foreach ($e in 'magnitude', 'rustingstrata') { foreach ($g in $gpus) { $arms += @{ e = $e; g = $g } } }
if ($Only) { $keep = $Only -split ','; $arms = @($arms | Where-Object { $keep -contains $_.e }) }
foreach ($a in $arms) {
  $tag = "g13/$($a.e)-$($a.g.n)"
  & $x create $tag -f "$d\Modelfile" 2>&1 | Out-Null
  & $x tweak model $tag "--engine=$($a.e)" "--device-backend=$($a.g.b)" "--devices=$($a.g.dev)" 2>&1 | Out-Null
  "== $tag ($($a.e) on $($a.g.b) $($a.g.n))"
  "  off  : $(Gen $tag $false $false)"
  "  off  : $(Gen $tag $false $false)"
  "  think: $(Gen $tag $true $false)"
  "  tool : $(Gen $tag $false $true)"
  & $x ps 2>&1 | Select-Object -Skip 1 | ForEach-Object { "  ps: $_" }
  if ($a.e -ne 'opencoti' -and $a.g.n -eq '3090') {
    try { Invoke-RestMethod "$u/api/generate" -Method Post -ContentType 'application/json' -Body (@{ model = $tag; prompt = 'hi'; raw = $true; stream = $false; options = @{ num_predict = 8 } } | ConvertTo-Json) -TimeoutSec 300 | Out-Null; '  raw generate: ANSWERED (must be refused)' } catch { "  raw generate refused: $($_.ErrorDetails.Message)" }
    try { Invoke-RestMethod "$u/api/embed" -Method Post -ContentType 'application/json' -Body (@{ model = $tag; input = 'hi' } | ConvertTo-Json) -TimeoutSec 300 | Out-Null; '  embed: ANSWERED (must be refused)' } catch { "  embed refused: $($_.ErrorDetails.Message)" }
    $rm = & $x runners remove $a.e 2>&1 | Select-Object -Last 1; "  remove while loaded: $rm"
    # A load that failed leaves nothing loaded, so the remove goes through:
    # put the runner back for the next GPU.
    if ("$rm" -match '^removed') { $f = Get-ChildItem $d -Filter "runner-$($a.e)-*-windows-amd64.tar.zst" | Select-Object -First 1; & $x runners add --file $f.FullName --force 2>&1 | Out-Null; '  (put back: the remove went through, so nothing was loaded)' }
  }
  Unload $tag
}
(Get-Content "$log.err" | Select-String 'starting custom runner|magnitude-engine: (model=|load to serving)|rustingstrata.*(error|backend)') | ForEach-Object { $l = $_.Line; if ($l.Length -gt 230) { $l = $l.Substring(0, 230) }; "  log: $l" }
Stop-Process -Id $p.Id -Force; Start-Sleep 3
Remove-Item -Recurse -Force "$d\models", "$d\runners", "$d\Modelfile", "$d\$Model" -ErrorAction SilentlyContinue
Get-ChildItem $d -Filter 'runner-*.tar.zst' | Remove-Item -Force
"done"
