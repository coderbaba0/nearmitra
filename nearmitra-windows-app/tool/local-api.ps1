param(
    [ValidateSet('None','Ticket','Session')][string]$Mode = 'None',
    [string]$BaseUri = 'http://127.0.0.1:43880'
)
# Local QA clients only. No fallback to anonymous API access or remote pipe.
# Current-user ownership is checked before reading any bootstrap bytes.
$script:NearMitraLocalSessions = @{}
function Get-NearMitraOrigin([string]$Value) {
    $valueWithoutSlash = $Value.TrimEnd('/')
    $parsed = $null
    if (-not [Uri]::TryCreate($valueWithoutSlash,[UriKind]::Absolute,[ref]$parsed) -or
        $valueWithoutSlash -cnotmatch '^http://127\.0\.0\.1:[0-9]{1,5}$' -or
        $parsed.Port -lt 1 -or $parsed.Port -gt 65535) {
        throw 'Use the configured canonical local NearMitra origin.'
    }
    return $valueWithoutSlash
}
function Read-NearMitraBootstrapPipe([string]$PipeName) {
    $sid = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
    if ($PipeName -cne ('NearMitra.UIBootstrap.v1.'+$sid) -and $PipeName -cnotmatch '^NearMitra\.UIBootstrap\.v1\.test-[0-9a-f]{32}$') {
        throw 'Unsupported local bootstrap pipe name.'
    }
    $pipe = [IO.Pipes.NamedPipeClientStream]::new('.',$PipeName,[IO.Pipes.PipeDirection]::In,[IO.Pipes.PipeOptions]::Asynchronous)
    try {
        $pipe.Connect(2000)
        $owner = $pipe.GetAccessControl().GetOwner([Security.Principal.SecurityIdentifier]).Value
        if ($owner -cne $sid) { throw 'Unexpected bootstrap owner.' }
        $watch = [Diagnostics.Stopwatch]::StartNew()
        $memory = [IO.MemoryStream]::new()
        try {
            $buffer = [byte[]]::new(512)
            do {
                $remaining = 2000 - [int]$watch.ElapsedMilliseconds
                if ($remaining -le 0) { throw 'Bootstrap timed out.' }
                $read = $pipe.ReadAsync($buffer,0,$buffer.Length)
                if (-not $read.Wait($remaining)) { throw 'Bootstrap timed out.' }
                $count = $read.Result
                if ($count -gt 0) { $memory.Write($buffer,0,$count) }
                if ($memory.Length -gt 4096) { throw 'Oversized bootstrap.' }
            } while ($count -gt 0)
            return [Text.UTF8Encoding]::new($false,$true).GetString($memory.ToArray())
        } finally { $memory.Dispose() }
    } catch {
        # Do not echo received JSON, tokens, or exception payloads.
        throw 'Verified local NearMitra bootstrap unavailable. Start the current desktop as this Windows user.'
    } finally { $pipe.Dispose() }
}
function Get-NearMitraLocalTicket([string]$BaseUri = 'http://127.0.0.1:43880') {
    $origin = Get-NearMitraOrigin $BaseUri
    $sid = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
    try {
        $ticket = (Read-NearMitraBootstrapPipe ('NearMitra.UIBootstrap.v1.'+$sid)) | ConvertFrom-Json
        $expiry = [DateTimeOffset]::Parse([string]$ticket.expires_at)
        $now = [DateTimeOffset]::UtcNow
        if ($ticket.version -isnot [int] -or $ticket.version -ne 1 -or $ticket.available -isnot [bool] -or $ticket.available -ne $true -or
            $ticket.origin -cne $origin -or [string]$ticket.ticket -cnotmatch '^[0-9a-f]{64}$' -or
            $expiry -le $now -or $expiry -gt $now.AddMinutes(1)) { throw 'Invalid bootstrap.' }
        return [pscustomobject]@{version=1;available=$true;origin=$origin;ticket=[string]$ticket.ticket;expires_at=$expiry.ToString('o')}
    } catch { throw 'Verified local NearMitra bootstrap unavailable. Start the current desktop as this Windows user.' }
}
function Get-NearMitraLocalSession([string]$BaseUri = 'http://127.0.0.1:43880') {
    $origin = Get-NearMitraOrigin $BaseUri
    $cached = $script:NearMitraLocalSessions[$origin]
    if ($cached -and $cached.expires_at -gt [DateTimeOffset]::UtcNow.AddSeconds(1)) { return $cached }
    $ticket = Get-NearMitraLocalTicket $origin
    Add-Type -AssemblyName System.Net.Http
    $handler = [Net.Http.HttpClientHandler]::new()
    $handler.AllowAutoRedirect = $false
    $client = [Net.Http.HttpClient]::new($handler)
    $client.Timeout = [TimeSpan]::FromSeconds(2)
    $client.MaxResponseContentBufferSize = 4096
    try {
        $body = [Net.Http.StringContent]::new((@{ticket=$ticket.ticket}|ConvertTo-Json -Compress),[Text.Encoding]::UTF8,'application/json')
        try { $response = $client.PostAsync(($origin+'/api/local/session'),$body).GetAwaiter().GetResult() } finally { $body.Dispose() }
        try {
            if (-not $response.IsSuccessStatusCode) { throw 'Exchange denied.' }
            $responseText = $response.Content.ReadAsStringAsync().GetAwaiter().GetResult()
            if ([Text.Encoding]::UTF8.GetByteCount($responseText) -gt 4096) { throw 'Oversized session.' }
            $session = $responseText | ConvertFrom-Json
            $expiry = [DateTimeOffset]::Parse([string]$session.expires_at)
            if ($session.version -isnot [int] -or $session.version -ne 1 -or [string]$session.token -cnotmatch '^[0-9a-f]{64}$' -or
                $expiry -le [DateTimeOffset]::UtcNow -or $expiry -gt [DateTimeOffset]::UtcNow.AddHours(24)) { throw 'Invalid session.' }
            $cached = [pscustomobject]@{token=[string]$session.token;expires_at=$expiry}
            $script:NearMitraLocalSessions[$origin] = $cached
            return $cached
        } finally { $response.Dispose() }
    } catch { throw 'Local NearMitra session unavailable; no operation was retried.' }
    finally { $client.Dispose(); $handler.Dispose() }
}
function Get-NearMitraLocalHeaders([string]$Uri, [System.Collections.IDictionary]$Headers) {
    $parsed = [Uri]$Uri
    $origin = Get-NearMitraOrigin ($parsed.GetLeftPart([UriPartial]::Authority))
    $copy = @{}
    if ($Headers) { foreach ($key in $Headers.Keys) { $copy[$key] = $Headers[$key] } }
    $copy.Remove('X-NearMitra-Session')
    if ($parsed.AbsolutePath.StartsWith('/api/')) { $copy['X-NearMitra-Session'] = (Get-NearMitraLocalSession $origin).token }
    return $copy
}
function Invoke-NearMitraRestMethod {
    [CmdletBinding()]
    param([Parameter(Mandatory,Position=0)][string]$Uri,[string]$Method='Get',[System.Collections.IDictionary]$Headers,
          [object]$Body,[string]$ContentType,[int]$TimeoutSec=100,[switch]$UseBasicParsing)
    $argsCopy = @{} + $PSBoundParameters
    $argsCopy.Headers = Get-NearMitraLocalHeaders $Uri $Headers
    $argsCopy.MaximumRedirection = 0
    try { Microsoft.PowerShell.Utility\Invoke-RestMethod @argsCopy }
    catch {
        if ($_.Exception.Response -and [int]$_.Exception.Response.StatusCode -eq 401) {
            $origin = ([Uri]$Uri).GetLeftPart([UriPartial]::Authority)
            $script:NearMitraLocalSessions.Remove($origin)
        }
        throw
    }
}
function Invoke-NearMitraWebRequest {
    [CmdletBinding()]
    param([Parameter(Mandatory,Position=0)][string]$Uri,[string]$Method='Get',[System.Collections.IDictionary]$Headers,
          [object]$Body,[string]$ContentType,[int]$TimeoutSec=100,[switch]$UseBasicParsing)
    $argsCopy = @{} + $PSBoundParameters
    $argsCopy.Headers = Get-NearMitraLocalHeaders $Uri $Headers
    $argsCopy.MaximumRedirection = 0
    try { Microsoft.PowerShell.Utility\Invoke-WebRequest @argsCopy }
    catch {
        if ($_.Exception.Response -and [int]$_.Exception.Response.StatusCode -eq 401) {
            $origin = ([Uri]$Uri).GetLeftPart([UriPartial]::Authority)
            $script:NearMitraLocalSessions.Remove($origin)
        }
        throw
    }
}
if ($Mode -eq 'Ticket') { Get-NearMitraLocalTicket $BaseUri | ConvertTo-Json -Compress }
elseif ($Mode -eq 'Session') {
    $session = Get-NearMitraLocalSession $BaseUri
    @{version=1;token=$session.token;expires_at=$session.expires_at.ToString('o')} | ConvertTo-Json -Compress
}
