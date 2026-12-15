param([string]$PhoneIP = '192.168.1.8')
. (Join-Path $PSScriptRoot 'local-api.ps1')
# Opt-in real companion approval check. Run only while the owner is ready to
# approve. Never writes My AI settings or captures coordinates in evidence.
$ErrorActionPreference = 'Stop'
$workspace = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$installedPath = Join-Path $env:LOCALAPPDATA 'Programs/NearMitra/NearMitra.exe'
$existing = @(Get-Process NearMitra -ErrorAction SilentlyContinue | Where-Object {$_.Path -eq $installedPath})
if ($existing.Count -ne 1) { throw 'Expected one installed desktop to restore' }
$state = Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state'
if ($state.voice.active -or $state.voice.ringing -or $state.cctv.active -or @($state.transfers | Where-Object {$null -ne $_ -and $_.status -notin @('completed','failed','cancelled')}).Count) { throw 'Do not interrupt an active call, camera or transfer' }
$desktop = $null; $mcp = $null; $writer = $null; $restore = $false; $id = 0
function Call-MCP($method, $parameters) {
    $script:id++
    $writer.WriteLine((@{jsonrpc='2.0';id=$script:id;method=$method;params=$parameters}|ConvertTo-Json -Depth 8 -Compress))
    do {
        $read = $mcp.StandardOutput.ReadLineAsync()
        if (-not $read.Wait(5000)) {throw 'MCP response timed out'}
        if ($null -eq $read.Result) {throw 'MCP stdout closed'}
        $packet = $read.Result | ConvertFrom-Json
    } while ($packet.id -ne $script:id)
    if ($packet.error) {throw ($packet.error | ConvertTo-Json -Compress)}
    return $packet.result
}
try {
    Stop-Process -Id $existing[0].Id
    $restore = $true
    $null = $existing[0].WaitForExit(3000)
    $desktop = Start-Process -FilePath (Join-Path $workspace 'nearmitra-windows-app/build/audio-activity/NearMitra.exe') -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
    $info = [Diagnostics.ProcessStartInfo]::new((Join-Path $workspace 'nearmitra-windows-app/build/mcp/NearMitra-MCP.exe'))
    $info.UseShellExecute = $false; $info.CreateNoWindow = $true
    $info.RedirectStandardInput = $true; $info.RedirectStandardOutput = $true; $info.RedirectStandardError = $true
    $mcp = [Diagnostics.Process]::Start($info)
    $writer = [IO.StreamWriter]::new($mcp.StandardInput.BaseStream,[Text.UTF8Encoding]::new($false))
    $writer.NewLine = "`n"; $writer.AutoFlush = $true
    $null = Call-MCP 'initialize' @{protocolVersion='2025-06-18';capabilities=@{};clientInfo=@{name='workspace-phone-check';version='1'}}
    $writer.WriteLine('{"jsonrpc":"2.0","method":"notifications/initialized"}')
    $null = Call-MCP 'tools/list' @{}
    $peer = $null
    for ($i=0; $i -lt 80; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $view = Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/resources/workspace'
            $peer = $view.peers | Where-Object {$_.route_ip -eq $PhoneIP -and $_.reachable} | Select-Object -First 1
            if ($peer) {break}
        } catch {}
    }
    if (-not $peer) {throw 'Phone was not discovered by the current desktop'}
    $asset = Invoke-NearMitraWebRequest 'http://127.0.0.1:43880/resource-workspace.js' -UseBasicParsing
    if ($asset.StatusCode -ne 200 -or $asset.Content -notmatch 'checkResourceDevices') {throw 'Workspace UI script was not served'}
    $headers = @{'X-NearMitra-Workspace'='user-action'}
    $null = Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/resources/select' -Method Post -ContentType 'application/json' -Headers $headers -Body (@{peer_id=$peer.discovery_id}|ConvertTo-Json -Compress)
    $before = (Call-MCP 'tools/call' @{name='get_windows_resource_workspace';arguments=@{}}).structuredContent
    if (-not $before.available -or $before.battery.last_success) {throw 'Incorrect initial phone observation'}
    Write-Output 'Sending one production workspace check now; approve the phone dialog.'
    $raw = (Invoke-NearMitraWebRequest 'http://127.0.0.1:43880/api/resources/check' -UseBasicParsing -Method Post -Headers $headers -TimeoutSec 95).Content
    if ($raw -is [byte[]]) {$raw = [Text.Encoding]::UTF8.GetString($raw)}
    $lines = @($raw -split "`n" | Where-Object {$_.Trim()})
    $result = ($lines[-1] | ConvertFrom-Json).workspace
    if ($raw -match '"gps"|"latitude"|"longitude"|"sensors"') {throw 'Raw/location fields leaked'}
    $first = (Call-MCP 'tools/call' @{name='get_windows_resource_workspace';arguments=@{}}).structuredContent
    $second = (Call-MCP 'tools/call' @{name='get_windows_resource_workspace';arguments=@{}}).structuredContent
    if ($first.workflow.id -ne $result.workflow.id -or $second.battery.latest_attempt.completed_at -ne $first.battery.latest_attempt.completed_at) {throw 'MCP observation changed without a check'}
    $logs = (Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state').logs
    if (-not @($logs | Where-Object {$_ -match '\[DEVICE CHECK\] '}).Count) {throw 'Structured workflow log missing'}
    $result | ConvertTo-Json -Depth 9 | Set-Content -LiteralPath (Join-Path $workspace 'nearmitra-windows-app/build/workspace/phone-live-evidence.json') -Encoding UTF8
    $second | ConvertTo-Json -Depth 9 -Compress | Write-Output
    if ($result.battery.latest_attempt.status -ne 'success') {throw ('Phone check result: '+$result.battery.latest_attempt.status)}
} finally {
    if ($desktop -and -not $desktop.HasExited) {Stop-Process -Id $desktop.Id; $null=$desktop.WaitForExit(3000)}
    if ($writer) {$writer.Close()}
    if ($mcp) {if (-not $mcp.WaitForExit(3000)) {$mcp.Kill()}; $mcp.Dispose()}
    if ($restore) {$restored=Start-Process -FilePath $installedPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru; Write-Output ('Restored installed desktop PID '+$restored.Id)}
}
