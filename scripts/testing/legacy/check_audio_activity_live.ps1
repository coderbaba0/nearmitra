param([switch]$CheckWorkflow,[switch]$CheckWorkspace)
. (Join-Path $PSScriptRoot 'local-api.ps1')
# Opt-in live validation. Build both executables first. Temporarily runs the
# current desktop instead of an idle installed copy, restoring that copy finally.
$ErrorActionPreference = 'Stop'
$workspace = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$desktopPath = Join-Path $workspace 'nearmitra-windows-app/build/audio-activity/NearMitra.exe'
$mcpPath = Join-Path $workspace 'nearmitra-windows-app/build/mcp/NearMitra-MCP.exe'
$installedPath = Join-Path $env:LOCALAPPDATA 'Programs/NearMitra/NearMitra.exe'
$existing = @(Get-Process NearMitra -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $installedPath })
if ($existing.Count -ne 1) { throw 'Expected one installed desktop to restore' }
$before = Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state'
if ($before.voice.active -or $before.voice.ringing -or @($before.peers).Count -gt 0) { throw 'Do not interrupt a desktop with calls or peers' }
$devices = Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/audio/devices'
$target = $devices.devices | Where-Object { $_.is_default } | Select-Object -First 1
if (-not $target -or $target.name -notmatch 'VB-Audio') { throw 'Requires an existing VB-Audio default; no settings will be changed' }
Add-Type -AssemblyName System.Net.Http
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
using System.Threading.Tasks;
public static class NearMitraActivitySample {
    [DllImport("winmm.dll")] private static extern bool PlaySound(byte[] data, IntPtr module, uint flags);
    public static Task<bool> Play() {
        int rate=48000, frames=rate*4;
        byte[] wave=new byte[44+frames*2];
        Action<int,byte[]> put=(offset,data)=>Array.Copy(data,0,wave,offset,data.Length);
        put(0,System.Text.Encoding.ASCII.GetBytes("RIFF")); put(4,BitConverter.GetBytes(wave.Length-8));
        put(8,System.Text.Encoding.ASCII.GetBytes("WAVEfmt ")); put(16,BitConverter.GetBytes(16));
        put(20,BitConverter.GetBytes((short)1)); put(22,BitConverter.GetBytes((short)1));
        put(24,BitConverter.GetBytes(rate)); put(28,BitConverter.GetBytes(rate*2));
        put(32,BitConverter.GetBytes((short)2)); put(34,BitConverter.GetBytes((short)16));
        put(36,System.Text.Encoding.ASCII.GetBytes("data")); put(40,BitConverter.GetBytes(frames*2));
        for(int frame=rate*8/10;frame<rate*2;frame++) put(44+frame*2,BitConverter.GetBytes((short)(Math.Sin(2*Math.PI*440*frame/rate)*3200)));
        return Task.Run(()=>PlaySound(wave,IntPtr.Zero,6));
    }
}
'@
$script:requestID = 0
$script:mcpProcess = $null
$script:mcpWriter = $null
$evidence = [Collections.Generic.List[object]]::new()
function Call-MCP($method, $parameters) {
    $script:requestID++
    $id = $script:requestID
    $script:mcpWriter.WriteLine((@{jsonrpc='2.0';id=$id;method=$method;params=$parameters} | ConvertTo-Json -Depth 8 -Compress))
    $script:mcpWriter.Flush()
    do {
        $read = $script:mcpProcess.StandardOutput.ReadLineAsync()
        if (-not $read.Wait(5000)) { throw 'MCP response timed out' }
        $line = $read.Result
        if ($null -eq $line) { throw ('MCP stdout closed: '+$script:mcpProcess.StandardError.ReadToEnd()) }
        $packet = $line | ConvertFrom-Json
    } while ($packet.id -ne $id)
    if ($packet.error) { throw ($packet.error | ConvertTo-Json -Compress) }
    return $packet.result
}
function Read-Activity { return (Call-MCP 'tools/call' @{name='get_windows_audio_activity';arguments=@{}}).structuredContent }
function Record-Activity($stage, $snapshot) {
    $evidence.Add([pscustomobject]@{stage=$stage;snapshot=$snapshot})
    [pscustomobject]@{stage=$stage;snapshot=$snapshot} | ConvertTo-Json -Depth 6 -Compress | Write-Output
}
$desktop = $null; $restore = $false; $client = $null; $response = $null; $fixture = $null
function Open-Capture {
    $request = [Net.Http.HttpRequestMessage]::new([Net.Http.HttpMethod]::Post, ('http://127.0.0.1:43880/api/audio/loopback?device=' + [Uri]::EscapeDataString($target.id)))
    $null = $request.Headers.Add('X-NearMitra-Audio','loopback')
    $null = $request.Headers.Add('X-NearMitra-Session',(Get-NearMitraLocalSession).token)
    try { return $client.SendAsync($request,[Net.Http.HttpCompletionOption]::ResponseHeadersRead).GetAwaiter().GetResult() } finally { $request.Dispose() }
}
try {
    Stop-Process -Id $existing[0].Id
    $restore = $true
    $null = $existing[0].WaitForExit(3000)
    $info = [Diagnostics.ProcessStartInfo]::new($mcpPath)
    $info.UseShellExecute=$false; $info.CreateNoWindow=$true
    $info.RedirectStandardInput=$true; $info.RedirectStandardOutput=$true; $info.RedirectStandardError=$true
    $script:mcpProcess=[Diagnostics.Process]::Start($info)
    # Windows PowerShell may default redirected input to UTF-8 with a BOM.
    # MCP requires bare JSON lines; use an explicit BOM-free protocol writer.
    $script:mcpWriter=[IO.StreamWriter]::new($script:mcpProcess.StandardInput.BaseStream,[Text.UTF8Encoding]::new($false))
    $script:mcpWriter.NewLine="`n"
    $script:mcpWriter.AutoFlush=$true
    $null=Call-MCP 'initialize' @{protocolVersion='2025-06-18';capabilities=@{};clientInfo=@{name='live-audio-check';version='1'}}
    $script:mcpWriter.WriteLine('{"jsonrpc":"2.0","method":"notifications/initialized"}')
    $null=Call-MCP 'tools/list' @{}
    $snapshot=Read-Activity; Record-Activity 'desktop closed' $snapshot
    if($snapshot.available){throw 'Closed desktop reported available'}
    if($CheckWorkspace){
        $fixturePath=Join-Path $workspace 'nearmitra-windows-app/build/workspace/test-peer.exe'
        $countPath=Join-Path $workspace 'nearmitra-windows-app/build/workspace/request-count.txt'
        $fixture=Start-Process -FilePath $fixturePath -ArgumentList @('-count-file',$countPath) -WindowStyle Hidden -PassThru
        Start-Sleep -Milliseconds 200
        if($fixture.HasExited){throw 'Protocol fixture failed to bind'}
    }
    $desktop=Start-Process -FilePath $desktopPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
    for($i=0;$i -lt 30;$i++){Start-Sleep -Milliseconds 100;$snapshot=Read-Activity;if($snapshot.available){break}}
    Record-Activity 'desktop idle' $snapshot
    if(-not $snapshot.available -or $snapshot.active){throw 'Idle desktop snapshot incorrect'}
    if($CheckWorkspace){
        $initial=(Call-MCP 'tools/call' @{name='get_windows_resource_workspace';arguments=@{}}).structuredContent
        if(-not $initial.available -or $initial.battery.support -ne 'unknown' -or $initial.selected_peer){throw 'Initial workspace observation incorrect'}
        $null=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/manual-pair' -Method Post -ContentType 'application/json' -Body '{"ip":"127.0.0.2"}'
        for($i=0;$i -lt 30;$i++){
            $view=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/resources/workspace'
            $fixturePeer=$view.peers | Where-Object {$_.route_ip -eq '127.0.0.2'} | Select-Object -First 1
            if($fixturePeer){break}
            Start-Sleep -Milliseconds 100
        }
        if(-not $fixturePeer){throw ('Fixture was not discovered: '+($view.peers | ConvertTo-Json -Compress))}
        $null=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/resources/select' -Method Post -ContentType 'application/json' -Headers @{'X-NearMitra-Workspace'='user-action'} -Body (@{peer_id=$fixturePeer.discovery_id}|ConvertTo-Json -Compress)
        $beforeRequest=(Call-MCP 'tools/call' @{name='get_windows_resource_workspace';arguments=@{}}).structuredContent
        if((Get-Content -LiteralPath $countPath -Raw).Trim() -ne '0' -or $beforeRequest.battery.last_success){throw 'Read-only MCP triggered a phone request'}
        $raw=(Invoke-NearMitraWebRequest 'http://127.0.0.1:43880/api/resources/check' -UseBasicParsing -Method Post -Headers @{'X-NearMitra-Workspace'='user-action'} -TimeoutSec 95).Content
        if($raw -is [byte[]]){$raw=[Text.Encoding]::UTF8.GetString($raw)}
        $lines=@($raw -split "`n" | Where-Object {$_.Trim()})
        $result=($lines[-1] | ConvertFrom-Json).workspace
        if($result.battery.last_success.percent -ne 73 -or $result.battery.latest_attempt.status -ne 'success' -or $result.ollama.status -ne 'unavailable' -or $result.workflow.status -ne 'complete'){throw ('Combined production result incorrect: '+($result|ConvertTo-Json -Depth 8 -Compress))}
        if($raw -match '11\.11|22\.22|DO_NOT_EXPOSE|"gps"'){throw 'Coordinates/raw sensor payload leaked into workspace'}
        $last=(Call-MCP 'tools/call' @{name='get_windows_resource_workspace';arguments=@{}}).structuredContent
        $again=(Call-MCP 'tools/call' @{name='get_windows_resource_workspace';arguments=@{}}).structuredContent
        if($last.battery.last_success.percent -ne 73 -or $again.workflow.id -ne $result.workflow.id -or (Get-Content -LiteralPath $countPath -Raw).Trim() -ne '1'){throw 'MCP did not preserve observation or initiated another request'}
        Record-Activity 'resource workspace protocol fixture result (Android approval NOT RUN)' $last
    }
    if($CheckWorkflow){
        $workflow=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/audio/activity-workflow'
        if($workflow.enabled){throw 'Workflow was not off by default'}
        $null=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/audio/activity-workflow' -Method Post -ContentType 'application/json' -Headers @{'X-NearMitra-Workflow'='local-ollama'} -Body '{"enabled":true}'
    }
    $captureHandler=[Net.Http.HttpClientHandler]::new();$captureHandler.AllowAutoRedirect=$false;$client=[Net.Http.HttpClient]::new($captureHandler);$client.Timeout=[TimeSpan]::FromSeconds(5)
    $response=Open-Capture
    if([int]$response.StatusCode -ne 200){throw 'Capture did not start'}
    $stream=$response.Content.ReadAsStreamAsync().GetAwaiter().GetResult()
    $drain=$stream.CopyToAsync([IO.Stream]::Null)
    $snapshot=Read-Activity; Record-Activity 'active before classification' $snapshot
    if(-not $snapshot.active -or $snapshot.session.endpoint_id -ne $target.id -or $snapshot.session.activity -ne 'unknown'){throw 'Initial session identity/classification incorrect'}
    $firstStart=$snapshot.session.started_at
    $busy=Open-Capture
    try {if([int]$busy.StatusCode -ne 409){throw 'Busy guard failed'}}finally{$busy.Dispose()}
    $snapshot=Read-Activity
    if($snapshot.session.started_at -ne $firstStart){throw 'Busy attempt overwrote live session'}
    $play=[NearMitraActivitySample]::Play()
    $seenActive=$false;$seenQuiet=$false;$seenInitialQuiet=$false
    $timer=[Diagnostics.Stopwatch]::StartNew()
    while($timer.Elapsed.TotalSeconds -lt 6){
        $snapshot=Read-Activity
        if(-not $snapshot.active -or $snapshot.session.endpoint_id -ne $target.id){throw 'Session identity changed during playback'}
        if($snapshot.session.activity -eq 'quiet' -and -not $seenActive -and -not $seenInitialQuiet){Record-Activity 'measured initial quiet' $snapshot;$seenInitialQuiet=$true}
        if($snapshot.session.activity -eq 'active' -and -not $seenActive){Record-Activity 'tone active' $snapshot;$seenActive=$true}
        if($seenActive -and $snapshot.session.activity -eq 'quiet'){Record-Activity 'returned to quiet' $snapshot;$seenQuiet=$true;break}
        Start-Sleep -Milliseconds 60
    }
    if(-not $play.GetAwaiter().GetResult() -or -not $seenActive -or -not $seenQuiet){throw 'Controlled playback transitions not observed'}
    if($CheckWorkflow){
        $decisions=@()
        for($i=0;$i -lt 40;$i++){
            $logs=(Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state').logs
            $decisions=@($logs | Where-Object {$_ -match '\[WORKFLOW\] '} | ForEach-Object {($_ -split '\[WORKFLOW\] ',2)[1] | ConvertFrom-Json})
            if($decisions.Count -gt 0){break}
            Start-Sleep -Milliseconds 100
        }
        if($decisions.Count -ne 1){throw 'Expected one workflow decision for the sustained tone'}
        $decision=$decisions[0]
        if($decision.endpoint_id -ne $target.id -or $decision.outcome -ne 'local_runtime_or_model_unavailable' -or $decision.reason -notmatch 'unreachable'){throw 'Unexpected runtime-absent decision'}
        $during=Read-Activity
        if(-not $during.active -or $during.session.endpoint_id -ne $target.id){throw 'Readiness check disrupted native capture'}
        Record-Activity 'workflow runtime-unavailable decision while capture continues' $decision
        $null=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/audio/activity-workflow' -Method Post -ContentType 'application/json' -Headers @{'X-NearMitra-Workflow'='local-ollama'} -Body '{"enabled":false}'
    }
    $client.CancelPendingRequests();$response.Dispose();$response=$null
    for($i=0;$i -lt 20;$i++){Start-Sleep -Milliseconds 50;$snapshot=Read-Activity;if(-not $snapshot.active){break}}
    Record-Activity 'after Stop/cancellation' $snapshot
    if(-not $snapshot.available -or $snapshot.active -or $snapshot.session){throw 'Stop did not clear live session'}
    $response=Open-Capture
    if([int]$response.StatusCode -ne 200){throw 'Second capture failed'}
    $snapshot=Read-Activity;Record-Activity 'second same-endpoint session' $snapshot
    if(-not $snapshot.active -or $snapshot.session.endpoint_id -ne $target.id -or $snapshot.session.started_at -eq $firstStart -or $snapshot.session.activity -ne 'unknown' -or $snapshot.session.latest_transition_at){throw 'Second session inherited state'}
    $client.CancelPendingRequests();$response.Dispose();$response=$null
    Start-Sleep -Milliseconds 200
    Record-Activity 'second session stopped' (Read-Activity)
    Stop-Process -Id $desktop.Id;$null=$desktop.WaitForExit(3000);$desktop=$null
    $snapshot=Read-Activity;Record-Activity 'desktop closed after run' $snapshot
    if($snapshot.available){throw 'Closed desktop returned stale live data'}
    if($CheckWorkspace){$closed=(Call-MCP 'tools/call' @{name='get_windows_resource_workspace';arguments=@{}}).structuredContent;if($closed.available){throw 'Closed desktop exposed stale workspace'};Record-Activity 'resource workspace unavailable after desktop closes' $closed}
    $evidence | ConvertTo-Json -Depth 7 | Set-Content -LiteralPath (Join-Path $workspace 'nearmitra-windows-app/build/audio-activity/live-evidence.json') -Encoding UTF8
} finally {
    if($response){$response.Dispose()}
    if($client){$client.CancelPendingRequests();$client.Dispose()}
    if($desktop -and -not $desktop.HasExited){Stop-Process -Id $desktop.Id;$null=$desktop.WaitForExit(3000)}
    if($fixture -and -not $fixture.HasExited){Stop-Process -Id $fixture.Id;$null=$fixture.WaitForExit(3000)}
    if($script:mcpProcess){if($script:mcpWriter){$script:mcpWriter.Close()};if(-not $script:mcpProcess.WaitForExit(3000)){$script:mcpProcess.Kill()};$script:mcpProcess.Dispose()}
    if($restore){$restored=Start-Process -FilePath $installedPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru;Write-Output ('Restored installed desktop PID '+$restored.Id)}
}
