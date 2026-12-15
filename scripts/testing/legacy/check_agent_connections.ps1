. (Join-Path $PSScriptRoot 'local-api.ps1')
$ErrorActionPreference='Stop'
$workspace=[IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$installedPath=Join-Path $env:LOCALAPPDATA 'Programs/NearMitra/NearMitra.exe'
$existing=@(Get-Process NearMitra -ErrorAction SilentlyContinue)
if($existing.Count -gt 1 -or ($existing.Count -eq 1 -and $existing[0].Path -ne $installedPath)){throw 'Close other test desktops first'}
if($existing.Count){$s=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state';if($s.voice.active -or $s.voice.ringing -or $s.cctv.active -or @($s.transfers|Where-Object{$null -ne $_ -and $_.status -notin @('completed','failed','cancelled')}).Count){throw 'Do not interrupt a camera, call or transfer'}}
$configPath=Join-Path $env:APPDATA 'NearMitra/config.json';$configBytes=[IO.File]::ReadAllBytes($configPath)
$prefPath=Join-Path $env:APPDATA 'NearMitra/extensions.json';$hadPref=Test-Path -LiteralPath $prefPath;$prefBytes=if($hadPref){[IO.File]::ReadAllBytes($prefPath)}else{$null}
$desktop=$null;$restore=$false
try{
 if($existing.Count){Stop-Process -Id $existing[0].Id;$null=$existing[0].WaitForExit(3000);$restore=$true}
 $fixture=[Text.Encoding]::UTF8.GetString($configBytes)|ConvertFrom-Json;$fixture.ai_config.enabled=$true;$fixture.ai_config.provider='ollama';$fixture.ai_config.ollama_url='http://127.0.0.1:1';$fixture.ai_config.ollama_model='agent-test'
 [IO.File]::WriteAllText($configPath,($fixture|ConvertTo-Json -Depth 30),[Text.UTF8Encoding]::new($false))
 $desktop=Start-Process -FilePath (Join-Path $workspace 'nearmitra-windows-app/build/agent-connections/NearMitra.exe') -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
 & node (Join-Path $PSScriptRoot 'check_agent_connections.cjs') "--desktop-pid=$($desktop.Id)"
 if($LASTEXITCODE -ne 0){throw 'Agent Connections validation failed'}
}finally{
 if($desktop -and -not $desktop.HasExited){Stop-Process -Id $desktop.Id;$null=$desktop.WaitForExit(3000)}
 [IO.File]::WriteAllBytes($configPath,$configBytes)
 if($hadPref){[IO.File]::WriteAllBytes($prefPath,$prefBytes)}elseif(Test-Path -LiteralPath $prefPath){Remove-Item -LiteralPath $prefPath}
 if($restore){$r=Start-Process -FilePath $installedPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru;Write-Output ('Restored desktop PID '+$r.Id)}
}
