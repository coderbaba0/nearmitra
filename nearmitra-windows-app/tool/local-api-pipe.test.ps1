# Synthetic local pipe only. Never use the desktop's production pipe name.
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'local-api.ps1')
function Test-FixturePipe([string]$Payload,[bool]$ExpectFailure) {
    $name = 'NearMitra.UIBootstrap.v1.test-'+[Guid]::NewGuid().ToString('N')
    $serverJob = Start-Job -ArgumentList $name,$Payload -ScriptBlock {
        param($name,$payload)
        $ErrorActionPreference = 'Stop'
        $sid = [Security.Principal.WindowsIdentity]::GetCurrent().User
        $security = [IO.Pipes.PipeSecurity]::new()
        $security.SetOwner($sid)
        $security.SetAccessRuleProtection($true,$false)
        $security.AddAccessRule([IO.Pipes.PipeAccessRule]::new([Security.Principal.SecurityIdentifier]::new('S-1-5-2'),[IO.Pipes.PipeAccessRights]::FullControl,[Security.AccessControl.AccessControlType]::Deny))
        $security.AddAccessRule([IO.Pipes.PipeAccessRule]::new($sid,[IO.Pipes.PipeAccessRights]::FullControl,[Security.AccessControl.AccessControlType]::Allow))
        $server = [IO.Pipes.NamedPipeServerStream]::new($name,[IO.Pipes.PipeDirection]::Out,1,[IO.Pipes.PipeTransmissionMode]::Byte,[IO.Pipes.PipeOptions]::Asynchronous,4096,4096,$security)
        try {
            Write-Output 'READY'
            if (-not $server.WaitForConnectionAsync().Wait(5000)) { throw 'Fixture connection timed out' }
            $bytes = [Text.Encoding]::UTF8.GetBytes($payload)
            $server.Write($bytes,0,$bytes.Length)
            $server.Flush()
        } finally { $server.Dispose() }
    }
    try {
        $watch = [Diagnostics.Stopwatch]::StartNew()
        while ((Receive-Job $serverJob -Keep) -notcontains 'READY') {
            if ($watch.Elapsed.TotalSeconds -gt 5 -or $serverJob.State -eq 'Failed') { throw 'Fixture server unavailable' }
            Start-Sleep -Milliseconds 20
        }
        $failed = $false
        try { $observed = Read-NearMitraBootstrapPipe $name } catch { $failed=$true }
        if ($ExpectFailure -ne $failed) { throw 'Unexpected fixture read outcome' }
        if (-not $ExpectFailure -and $observed -cne $Payload) { throw 'Fixture contents differ' }
    } finally { Stop-Job $serverJob -ErrorAction SilentlyContinue; Remove-Job $serverJob -Force -ErrorAction SilentlyContinue }
}
Test-FixturePipe 'synthetic bootstrap owner fixture' $false
Test-FixturePipe ('x'*5000) $true

# Inject metadata only after real-pipe owner/bounds fixtures. No production pipe
# connection, gateway request or desktop session is used by these cases.
$originalReader = (Get-Item Function:Read-NearMitraBootstrapPipe).ScriptBlock
try {
    $script:testBootstrap = @{version=1;available=$true;origin='http://127.0.0.1:43880';ticket=('a'*64);expires_at=[DateTimeOffset]::UtcNow.AddSeconds(30).ToString('o')}
    function Read-NearMitraBootstrapPipe([string]$PipeName) { return ($script:testBootstrap | ConvertTo-Json -Compress) }
    $valid = Get-NearMitraLocalTicket
    if ($valid.origin -cne 'http://127.0.0.1:43880' -or $valid.ticket.Length -ne 64) { throw 'Valid fixture rejected' }
    foreach ($case in @('version','available','origin','ticket','expires_at')) {
        $saved = $script:testBootstrap[$case]
        $script:testBootstrap[$case] = switch ($case) {
            version { '1' }
            available { 'true' }
            origin { 'http://127.0.0.1:9999' }
            ticket { 'invalid' }
            expires_at { [DateTimeOffset]::UtcNow.AddSeconds(-1).ToString('o') }
        }
        $failed=$false
        try { $null=Get-NearMitraLocalTicket } catch { $failed=$true }
        if (-not $failed) { throw 'Invalid fixture metadata accepted' }
        $script:testBootstrap[$case] = $saved
    }
} finally { Set-Item Function:Read-NearMitraBootstrapPipe $originalReader }
Write-Output 'LOCAL_PIPE_OWNER_AND_BOUNDS=PASS'
