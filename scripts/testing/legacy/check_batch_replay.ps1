param([switch]$Experiments, [switch]$CLIParity)
. (Join-Path $PSScriptRoot 'local-api.ps1')
# Opt-in current-source desktop UI test; no settings changes or hardware reads.
$ErrorActionPreference = 'Stop'
$workspace = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$installedPath = Join-Path $env:LOCALAPPDATA 'Programs/NearMitra/NearMitra.exe'
$existing = @(Get-Process NearMitra -ErrorAction SilentlyContinue)
if ($existing.Count -gt 1 -or ($existing.Count -eq 1 -and $existing[0].Path -ne $installedPath)) { throw 'Close other test desktops first' }
if ($existing.Count) {
    $state = Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state'
    if ($state.voice.active -or $state.voice.ringing -or $state.cctv.active -or @($state.transfers | Where-Object {$null -ne $_ -and $_.status -notin @('completed','failed','cancelled')}).Count) { throw 'Do not interrupt a call, camera or transfer' }
}
$desktop = $null; $restore = $false
try {
    if ($existing.Count) { Stop-Process -Id $existing[0].Id; $null=$existing[0].WaitForExit(3000); $restore=$true }
    $desktop = Start-Process -FilePath (Join-Path $workspace 'nearmitra-windows-app/build/replay-lab/NearMitra.exe') -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
    if ($CLIParity) { & node (Join-Path $PSScriptRoot 'check_batch_replay.cjs') --experiments --cli-parity }
    elseif ($Experiments) { & node (Join-Path $PSScriptRoot 'check_batch_replay.cjs') --experiments }
    else { & node (Join-Path $PSScriptRoot 'check_batch_replay.cjs') }
    if ($LASTEXITCODE -ne 0) { throw 'Replay Lab UI verification failed' }
} finally {
    if ($desktop -and -not $desktop.HasExited) {Stop-Process -Id $desktop.Id; $null=$desktop.WaitForExit(3000)}
    if ($restore) {$restored=Start-Process -FilePath $installedPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru; Write-Output ('Restored desktop PID '+$restored.Id)}
}
