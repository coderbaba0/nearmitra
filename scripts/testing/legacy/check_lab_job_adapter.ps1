param([Parameter(Mandatory=$true)][string]$InterfaceIP,[switch]$Build)
. (Join-Path $PSScriptRoot 'local-api.ps1')
$ErrorActionPreference='Stop'
$workspace=[IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$out=Join-Path $workspace 'nearmitra-windows-app/build/external-extensions'
$existing=@(Get-Process NearMitra -ErrorAction SilentlyContinue)
if($existing.Count -gt 1){throw 'Expected at most one desktop'}
$originalPath=if($existing.Count){$existing[0].Path}else{$null};$wan=$null
if($existing.Count){$s=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state';if($s.cctv.active -or $s.voice.active -or @($s.transfers|Where-Object {$_.Active}).Count){throw 'Do not interrupt active work'};$wan=(Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/wan/state').internet_mode_enabled}
$configDir=Join-Path $env:APPDATA 'NearMitra';$backups=@{}
foreach($name in @('config.json','extensions.json','external-extension.dpapi')){$target=Join-Path $configDir $name;$backups[$name]=if(Test-Path -LiteralPath $target){[IO.File]::ReadAllBytes($target)}else{$null}}
$desktop=$null
try{
 if($existing.Count){Stop-Process -Id $existing[0].Id;$null=$existing[0].WaitForExit(3000)}
 Push-Location $workspace
 try{
  go test -p 1 ./core/... ./runtime/... ./platform/... ./transports/... ./protocols/... ./providers/... ./integrations/... ./examples/... ./apps/windows/internal/...;if($LASTEXITCODE -ne 0){throw 'Go regression failed'}
  if($Build){
   go build -ldflags='-H windowsgui -s -w' -o nearmitra-windows-app/build/external-extensions/NearMitra.exe ./apps/windows;if($LASTEXITCODE -ne 0){throw 'Desktop build failed'}
   go build -o nearmitra-windows-app/build/external-extensions/NearMitra-MCP.exe ./integrations/mcp;if($LASTEXITCODE -ne 0){throw 'MCP build failed'}
   go build -o nearmitra-windows-app/build/external-extensions/NearMitra-Simulator.exe ./examples/http-adapter-simulator;if($LASTEXITCODE -ne 0){throw 'Simulator build failed'}
   go build -o nearmitra-windows-app/build/external-extensions/NearMitra-Lab-Adapter.exe ./examples/lab-adapter;if($LASTEXITCODE -ne 0){throw 'Lab adapter build failed'}
  }
 }finally{Pop-Location}
 $accessPath=Join-Path $configDir 'external-extension.dpapi';if(Test-Path -LiteralPath $accessPath){Remove-Item -LiteralPath $accessPath}
 $desktop=Start-Process -FilePath (Join-Path $out 'NearMitra.exe') -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
 for($i=0;$i -lt 50;$i++){Start-Sleep -Milliseconds 200;try{$null=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/wan/toggle' -Method Post -ContentType 'application/json' -Body '{"enable":false}';break}catch{}}
 & node (Join-Path $PSScriptRoot 'check_lab_job_adapter.cjs') $InterfaceIP
 if($LASTEXITCODE -ne 0){throw 'Lab adapter built flow failed'}
}finally{
 if($desktop -and -not $desktop.HasExited){Stop-Process -Id $desktop.Id;$null=$desktop.WaitForExit(3000)}
 foreach($name in $backups.Keys){$target=Join-Path $configDir $name;if($null -eq $backups[$name]){if(Test-Path -LiteralPath $target){Remove-Item -LiteralPath $target}}else{[IO.File]::WriteAllBytes($target,$backups[$name])}}
 if($originalPath){$restored=Start-Process -FilePath $originalPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru;for($i=0;$i -lt 50;$i++){Start-Sleep -Milliseconds 200;try{$null=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/wan/toggle' -Method Post -ContentType 'application/json' -Body (@{enable=[bool]$wan}|ConvertTo-Json -Compress);break}catch{}};Write-Output ('Restored desktop PID '+$restored.Id)}
}
