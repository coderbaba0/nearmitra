param([string]$PhoneIP = '192.168.1.8', [switch]$EmptyLaneConfirmed, [switch]$ShowPreview, [string]$Lane = '', [ValidateRange(1,2)][int]$Trials = 1, [ValidatePattern('^[a-zA-Z0-9-]+$')][string]$Trial = 'phone')
. (Join-Path $PSScriptRoot 'local-api.ps1')
# Opt-in with the phone owner ready and an empty, fixed camera scene. Uses the
# existing camera approval, snapshot and short-recording actions. Restores app.
$ErrorActionPreference = 'Stop'
$workspace = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$installedPath = Join-Path $env:LOCALAPPDATA 'Programs/NearMitra/NearMitra.exe'
$existing = @(Get-Process NearMitra -ErrorAction SilentlyContinue | Where-Object {$_.Path -eq $installedPath})
if ($existing.Count -ne 1) {throw 'Expected one installed desktop to restore'}
$state=Invoke-NearMitraRestMethod 'http://127.0.0.1:43880/api/state'
if ($state.voice.active -or $state.voice.ringing -or $state.cctv.active -or @($state.transfers|Where-Object {$null -ne $_ -and $_.status -notin @('completed','failed','cancelled')}).Count) {throw 'Do not interrupt an active call, camera or transfer'}
$desktop=$null;$restore=$false;$restoreWindow=$false
try {
    # A minimized backend restart does not close its separate Edge app window.
    # That window would compete with this test for the destructive signal poll.
    $windows=@(Get-Process msedge,chrome -ErrorAction SilentlyContinue | Where-Object {$_.MainWindowTitle -eq 'NearMitra - Local AI & High-Speed P2P Mesh'})
    foreach($window in $windows){if(-not $window.CloseMainWindow()){throw 'Could not close the dedicated NearMitra window'};$restoreWindow=$true}
    for($i=0;$i -lt 15;$i++){
        $remaining=@(Get-Process msedge,chrome -ErrorAction SilentlyContinue | Where-Object {$_.MainWindowTitle -eq 'NearMitra - Local AI & High-Speed P2P Mesh'})
        if(-not $remaining.Count){break};Start-Sleep -Milliseconds 200
    }
    if($remaining.Count){throw 'Close the NearMitra app window before the isolated test'}
    Stop-Process -Id $existing[0].Id;$restore=$true;$null=$existing[0].WaitForExit(3000)
    $desktop=Start-Process -FilePath (Join-Path $workspace 'nearmitra-windows-app/build/box-pilot/NearMitra.exe') -ArgumentList '--minimized' -WindowStyle Hidden -PassThru
    Start-Sleep -Milliseconds 500
    $testArgs=@(('--phone='+$PhoneIP),('--trial='+$Trial));if($EmptyLaneConfirmed){$testArgs+='--ready'}
    if($ShowPreview){$testArgs+='--visible'}
    if($Lane){$testArgs+=('--lane='+$Lane)}
    $testArgs+=('--trials='+$Trials)
    & node (Join-Path $PSScriptRoot 'check_box_pilot_browser.cjs') @testArgs
    if($LASTEXITCODE -ne 0){throw 'Physical camera check failed; inspect the browser result above'}
} finally {
    if($desktop -and -not $desktop.HasExited){Stop-Process -Id $desktop.Id;$null=$desktop.WaitForExit(3000)}
    if($restore){
        if($restoreWindow){$restored=Start-Process -FilePath $installedPath -WindowStyle Hidden -PassThru}
        else{$restored=Start-Process -FilePath $installedPath -ArgumentList '--minimized' -WindowStyle Hidden -PassThru}
        Write-Output ('Restored installed desktop PID '+$restored.Id)
    }
}
