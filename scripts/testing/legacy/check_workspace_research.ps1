. (Join-Path $PSScriptRoot 'local-api.ps1')
$ErrorActionPreference='Stop'
$workspace=[IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$installedPath=Join-Path $env:LOCALAPPDATA 'Programs/NearMitra/NearMitra.exe'
$existing=@(Get-Process NearMitra -ErrorAction SilentlyContinue)
if ($existing.Count -gt 1 -or ($existing.Count -eq 1 -and $existing[0].Path -ne $installedPath)) {throw 'Close other test desktops first'}
if ($existing.Count) {
 $state=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state'
 if ($state.voice.active -or $state.voice.ringing -or $state.cctv.active -or @($state.transfers|Where-Object {$null -ne $_ -and $_.status -notin @('completed','failed','cancelled')}).Count){throw 'Do not interrupt a camera, call or transfer'}
}
$hardwarePath=Join-Path $env:APPDATA 'NearMitra/hardware.json'
$hadFile=Test-Path -LiteralPath $hardwarePath
$bytes=if($hadFile){[IO.File]::ReadAllBytes($hardwarePath)}else{$null}
$configPath=Join-Path $env:APPDATA 'NearMitra/config.json'
$hadConfig=Test-Path -LiteralPath $configPath
$configBytes=if($hadConfig){[IO.File]::ReadAllBytes($configPath)}else{$null}
$desktop=$null;$restore=$false
try {
 if($existing.Count){Stop-Process -Id $existing[0].Id;$null=$existing[0].WaitForExit(3000);$restore=$true}
 $desktop=Start-Process -FilePath (Join-Path $workspace 'nearmitra-windows-app/build/research-lab/NearMitra.exe') -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
 & node (Join-Path $PSScriptRoot 'check_workspace_research.cjs') "--desktop-pid=$($desktop.Id)"
 if($LASTEXITCODE -ne 0){throw 'Workspace research UI/MCP test failed'}
} finally {
 if($desktop -and -not $desktop.HasExited){Stop-Process -Id $desktop.Id;$null=$desktop.WaitForExit(3000)}
 if($hadFile){[IO.File]::WriteAllBytes($hardwarePath,$bytes)}elseif(Test-Path -LiteralPath $hardwarePath){Remove-Item -LiteralPath $hardwarePath}
 if($hadConfig){[IO.File]::WriteAllBytes($configPath,$configBytes)}elseif(Test-Path -LiteralPath $configPath){Remove-Item -LiteralPath $configPath}
 if($restore){$restored=Start-Process -FilePath $installedPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru;Write-Output ('Restored desktop PID '+$restored.Id)}
}
