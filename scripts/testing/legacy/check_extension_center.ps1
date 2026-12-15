. (Join-Path $PSScriptRoot 'local-api.ps1')
$ErrorActionPreference='Stop'
$workspace=[IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$installedPath=Join-Path $env:LOCALAPPDATA 'Programs/NearMitra/NearMitra.exe'
$existing=@(Get-Process NearMitra -ErrorAction SilentlyContinue)
if($existing.Count -gt 1 -or ($existing.Count -eq 1 -and $existing[0].Path -ne $installedPath)){throw 'Close other test desktops first'}
if($existing.Count){$state=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state';if($state.voice.active -or $state.voice.ringing -or $state.cctv.active -or @($state.transfers|Where-Object {$null -ne $_ -and $_.status -notin @('completed','failed','cancelled')}).Count){throw 'Do not interrupt a call, camera or transfer'}}
$prefPath=Join-Path $env:APPDATA 'NearMitra/extensions.json';$hadPref=Test-Path -LiteralPath $prefPath;$prefBytes=if($hadPref){[IO.File]::ReadAllBytes($prefPath)}else{$null}
$configPath=Join-Path $env:APPDATA 'NearMitra/config.json';$hadConfig=Test-Path -LiteralPath $configPath;$configBytes=if($hadConfig){[IO.File]::ReadAllBytes($configPath)}else{$null}
$desktop=$null;$restore=$false
try{
 if($existing.Count){Stop-Process -Id $existing[0].Id;$null=$existing[0].WaitForExit(3000);$restore=$true}
 $null=[IO.Directory]::CreateDirectory((Split-Path -Parent $prefPath));[IO.File]::WriteAllText($prefPath,'{"version":1,"enabled":{"nearmitra.sample-device-simulator":false}}',[Text.UTF8Encoding]::new($false))
 foreach($stage in @('first','restart','disabled-restart')){
  $desktop=Start-Process -FilePath (Join-Path $workspace 'nearmitra-windows-app/build/extensions/NearMitra.exe') -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
  & node (Join-Path $PSScriptRoot 'check_extension_center.cjs') "--stage=$stage"
  if($LASTEXITCODE -ne 0){throw "Extension lifecycle stage failed: $stage"}
  Stop-Process -Id $desktop.Id;$null=$desktop.WaitForExit(3000);$desktop=$null
 }
}finally{
 if($desktop -and -not $desktop.HasExited){Stop-Process -Id $desktop.Id;$null=$desktop.WaitForExit(3000)}
 if($hadPref){[IO.File]::WriteAllBytes($prefPath,$prefBytes)}elseif(Test-Path -LiteralPath $prefPath){Remove-Item -LiteralPath $prefPath}
 if($hadConfig){[IO.File]::WriteAllBytes($configPath,$configBytes)}elseif(Test-Path -LiteralPath $configPath){Remove-Item -LiteralPath $configPath}
 if($restore){$restored=Start-Process -FilePath $installedPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru;Write-Output ('Restored desktop PID '+$restored.Id)}
}
