. (Join-Path $PSScriptRoot 'local-api.ps1')
# Opt-in fixture test; restores the existing app and exact hardware file bytes.
$ErrorActionPreference = 'Stop'
$workspace = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$installedPath = Join-Path $env:LOCALAPPDATA 'Programs/NearMitra/NearMitra.exe'
$existing = @(Get-Process NearMitra -ErrorAction SilentlyContinue)
if ($existing.Count -gt 1 -or ($existing.Count -eq 1 -and $existing[0].Path -ne $installedPath)) { throw 'Close other test desktops first' }
if ($existing.Count) {
    $state = Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state'
    if ($state.voice.active -or $state.voice.ringing -or $state.cctv.active -or @($state.transfers | Where-Object {$null -ne $_ -and $_.status -notin @('completed','failed','cancelled')}).Count) { throw 'Do not interrupt a call, camera or transfer' }
}
$hardwarePath = Join-Path $env:APPDATA 'NearMitra/hardware.json'
$hadFile = Test-Path -LiteralPath $hardwarePath
$originalBytes = if ($hadFile) {[IO.File]::ReadAllBytes($hardwarePath)} else {$null}
$desktop = $null; $restore = $false
try {
    if ($existing.Count) { Stop-Process -Id $existing[0].Id; $null=$existing[0].WaitForExit(3000); $restore=$true }
    $desktop = Start-Process -FilePath (Join-Path $workspace 'nearmitra-windows-app/build/scale-workspace/NearMitra.exe') -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
    & node (Join-Path $PSScriptRoot 'check_scale_workspace.cjs')
    if ($LASTEXITCODE -ne 0) { throw 'Scale fixture verification failed' }
} finally {
    if ($desktop -and -not $desktop.HasExited) {Stop-Process -Id $desktop.Id; $null=$desktop.WaitForExit(3000)}
    if ($hadFile) {[IO.File]::WriteAllBytes($hardwarePath,$originalBytes)} elseif (Test-Path -LiteralPath $hardwarePath) {Remove-Item -LiteralPath $hardwarePath}
    if ($restore) {$restored=Start-Process -FilePath $installedPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru; Write-Output ('Restored desktop PID '+$restored.Id)}
}
