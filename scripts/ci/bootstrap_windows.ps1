[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

# CI-only developer compiler preparation; the release SFX is read as archive data.
if (-not $env:RUNNER_TEMP -or -not $env:GITHUB_ENV) { throw 'Use only in an isolated GitHub Actions runner' }
$ciRunnerRoot = [IO.Path]::GetFullPath($env:RUNNER_TEMP).TrimEnd('\', '/')
$ciToolRoot = [IO.Path]::GetFullPath((Join-Path $ciRunnerRoot 'nearmitra-w64devkit-2.12.0'))
if (-not $ciToolRoot.StartsWith($ciRunnerRoot + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) { throw 'Compiler target escapes runner temp' }
if (Test-Path -LiteralPath $ciToolRoot) { throw 'Keep existing tool roots; use a fresh runner' }
New-Item -ItemType Directory -Path $ciToolRoot | Out-Null

$ciArchive = Join-Path $ciToolRoot 'w64devkit-x64-2.12.0.7z.exe'
$ciPartial = $ciArchive + '.partial'
$ciExpectedBytes = 69533216L
$ciExpectedHash = '1d4842404cc394b15e49978707e8995c8ba29da366bcd2c34561381ddd556d5e'
$ciCompilerHash = '5d91a60781895139ee2b37bf19c91ae5cae13f3ec1a16d4c04df13e5dd080dac'
$ciUrl = 'https://github.com/skeeto/w64devkit/releases/download/v2.12.0/w64devkit-x64-2.12.0.7z.exe'

Add-Type -AssemblyName System.Net.Http
$ciClient = [Net.Http.HttpClient]::new()
$ciClient.Timeout = [TimeSpan]::FromMinutes(3)
try {
    $ciResponse = $ciClient.GetAsync($ciUrl, [Net.Http.HttpCompletionOption]::ResponseHeadersRead).GetAwaiter().GetResult()
    $ciResponse.EnsureSuccessStatusCode() | Out-Null
    if ($ciResponse.Content.Headers.ContentLength -and $ciResponse.Content.Headers.ContentLength -ne $ciExpectedBytes) { throw 'Unexpected compiler download length' }
    $ciInput = $ciResponse.Content.ReadAsStreamAsync().GetAwaiter().GetResult()
    $ciOutput = [IO.File]::Open($ciPartial, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write)
    $ciReadDeadline = [Threading.CancellationTokenSource]::new([TimeSpan]::FromMinutes(3))
    try {
        $ciBuffer = [byte[]]::new(65536)
        $ciCount = 0L
        while (($ciRead = $ciInput.ReadAsync($ciBuffer, 0, $ciBuffer.Length, $ciReadDeadline.Token).GetAwaiter().GetResult()) -gt 0) {
            if ($ciCount + $ciRead -gt $ciExpectedBytes) { throw 'Compiler archive exceeds pinned size' }
            $ciOutput.Write($ciBuffer, 0, $ciRead)
            $ciCount += $ciRead
        }
        if ($ciCount -ne $ciExpectedBytes) { throw 'Truncated compiler archive' }
    } finally {
        $ciOutput.Dispose()
        $ciInput.Dispose()
        $ciReadDeadline.Dispose()
        $ciResponse.Dispose()
    }
} finally {
    $ciClient.Dispose()
}
if ((Get-FileHash -LiteralPath $ciPartial -Algorithm SHA256).Hash.ToLowerInvariant() -cne $ciExpectedHash) { throw 'Compiler archive SHA256 mismatch' }
Move-Item -LiteralPath $ciPartial -Destination $ciArchive

$ciTar = Join-Path $env:SystemRoot 'System32/tar.exe'
$ciNames = @(& $ciTar -tf $ciArchive)
if ($LASTEXITCODE) { throw 'Compiler archive listing failed' }
$ciDetails = @(& $ciTar -tvf $ciArchive)
if ($LASTEXITCODE) { throw 'Compiler archive type listing failed' }
if ($ciNames.Count -ne 9703 -or $ciDetails.Count -ne $ciNames.Count) { throw 'Compiler archive entry inventory changed' }
$ciExpanded = 0L
$ciUniqueNames = [Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
$ciExactNames = [Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
$ciNsisDirectoryAliasCount = 0
$ciNsisFirstDirectoryValidated = $false
for ($ciIndex = 0; $ciIndex -lt $ciNames.Count; $ciIndex++) {
    $ciName = [string]$ciNames[$ciIndex]
    $ciParts = $ciName.TrimEnd('/').Split('/')
    if ($ciName.Length -gt 1024 -or $ciName.Contains('\') -or $ciName.Contains(':') -or $ciName.StartsWith('/') -or $ciParts[0] -cne 'w64devkit' -or $ciParts -contains '..' -or $ciParts -contains '.' -or $ciParts -contains '') { throw 'Unsafe compiler archive path' }
    $ciFields = ([string]$ciDetails[$ciIndex]) -split '\s+', 9
    if ($ciFields.Count -ne 9 -or $ciFields[8] -cne $ciName -or $ciFields[0][0] -notin @('d', '-')) { throw 'Unsupported compiler archive entry type' }
    # This hash-pinned upstream archive contains Bin/ and bin/ for two distinct
    # NSIS support files. Windows merges only these zero-byte directory entries;
    # retain rejection of repeated exact names, file collisions and other aliases.
    if ($ciName -ceq 'w64devkit/share/nsis/Bin/') {
        if ($ciFields[0][0] -cne 'd' -or [long]$ciFields[4] -ne 0) { throw 'Unexpected NSIS directory alias type or size' }
        $ciNsisFirstDirectoryValidated = $true
    }
    if (-not $ciExactNames.Add($ciName)) { throw 'Duplicate exact compiler archive path' }
    if (-not $ciUniqueNames.Add($ciName.TrimEnd('/'))) {
        if ($ciName -cne 'w64devkit/share/nsis/bin/' -or -not $ciNsisFirstDirectoryValidated -or
            $ciFields[0][0] -cne 'd' -or [long]$ciFields[4] -ne 0 -or $ciNsisDirectoryAliasCount -ne 0) { throw 'Duplicate Windows compiler archive path' }
        $ciNsisDirectoryAliasCount++
    }
    $ciExpanded += [long]$ciFields[4]
    if ($ciExpanded -gt 1GB) { throw 'Compiler expanded-size ceiling exceeded' }
}
if ($ciExpanded -ne 762570034L -or $ciNsisDirectoryAliasCount -ne 1) { throw 'Compiler archive expanded inventory changed' }
$ciDrive = [IO.DriveInfo]::new([IO.Path]::GetPathRoot($ciToolRoot))
if ($ciDrive.AvailableFreeSpace -lt $ciExpanded + 1GB) { throw 'Insufficient compiler extraction space' }
$ciExtract = Join-Path $ciToolRoot 'extracted'
New-Item -ItemType Directory -Path $ciExtract | Out-Null
& $ciTar -xf $ciArchive -C $ciExtract
if ($LASTEXITCODE) { throw 'Compiler extraction failed' }
$ciEntries = @(Get-ChildItem -LiteralPath $ciExtract -Recurse -Force)
if (@($ciEntries | Where-Object { $_.Attributes -band [IO.FileAttributes]::ReparsePoint }).Count) { throw 'Compiler extraction contains a reparse point' }
$ciFiles = @($ciEntries | Where-Object { -not $_.PSIsContainer })
if ($ciFiles.Count -ne 9446 -or ($ciFiles | Measure-Object -Property Length -Sum).Sum -ne $ciExpanded) { throw 'Compiler extracted inventory mismatch' }
$ciCompiler = Join-Path $ciExtract 'w64devkit/bin/gcc.exe'
if ((Get-FileHash -LiteralPath $ciCompiler -Algorithm SHA256).Hash.ToLowerInvariant() -cne $ciCompilerHash) { throw 'Compiler executable SHA256 mismatch' }
$ciVersion = (& $ciCompiler --version | Out-String)
if ($LASTEXITCODE -or $ciVersion -notmatch '16\.2\.0') { throw 'Compiler version mismatch' }
$ciSynchronization = (& $ciCompiler --print-file-name=libsynchronization.a | Out-String).Trim()
if ($LASTEXITCODE -or -not [IO.Path]::IsPathRooted($ciSynchronization) -or -not (Test-Path -LiteralPath $ciSynchronization -PathType Leaf)) { throw 'Windows race synchronization library unavailable' }

@{
    version = '2.12.0'
    source = $ciUrl
    archiveSHA256 = $ciExpectedHash
    archiveBytes = $ciExpectedBytes
    expandedBytes = $ciExpanded
    compilerSHA256 = $ciCompilerHash
    SFXExecuted = $false
    globalEnvironmentChanged = $false
} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $ciToolRoot 'provenance.json') -Encoding UTF8
"NEARMITRA_CC=$ciCompiler" >> $env:GITHUB_ENV
"CC=$ciCompiler" >> $env:GITHUB_ENV
Write-Output 'Pinned Windows developer race compiler verified; no installer/global PATH change.'
