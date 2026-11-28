[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$ReleaseDir
)

$ErrorActionPreference = "Stop"
$ReleaseDir = (Resolve-Path -LiteralPath $ReleaseDir).Path
$metadata = Get-Content -LiteralPath (Join-Path $ReleaseDir "release-metadata.json") -Raw | ConvertFrom-Json
$expectedArtifact = "YouTube-Player-Downloader-v$($metadata.version)-portable.exe"
if ($metadata.version -notmatch '^\d+\.\d+\.\d+$' -or
    $metadata.artifact -cne $expectedArtifact -or
    $metadata.platform -ne "windows/amd64" -or
    $metadata.distribution -ne "portable" -or
    $metadata.webview2 -ne "embedded-bootstrapper") {
    throw "Invalid Portable release metadata."
}
$exePath = Join-Path $ReleaseDir $expectedArtifact
$executables = @(Get-ChildItem -LiteralPath $ReleaseDir -Recurse -File -Filter "*.exe")
if ($executables.Count -ne 1 -or $executables[0].FullName -ne $exePath) {
    throw "A Portable release must contain exactly one application EXE."
}
$stream = [IO.File]::OpenRead($exePath)
$reader = New-Object IO.BinaryReader($stream)
try {
    if ($stream.Length -lt 64 -or $reader.ReadUInt16() -ne 0x5a4d) {
        throw "The Portable artifact is not a Windows executable."
    }
    $stream.Position = 60
    $peOffset = $reader.ReadUInt32()
    if ($peOffset -lt 64 -or $peOffset -gt $stream.Length - 6) {
        throw "The Portable artifact has an invalid PE header."
    }
    $stream.Position = $peOffset
    if ($reader.ReadUInt32() -ne 0x00004550 -or $reader.ReadUInt16() -ne 0x8664) {
        throw "The Portable artifact must be a Windows amd64 PE executable."
    }
}
finally {
    $reader.Dispose()
}
$hash = (Get-FileHash -LiteralPath $exePath -Algorithm SHA256).Hash.ToLowerInvariant()
$checksum = (Get-Content -LiteralPath "$exePath.sha256" -Raw).Trim()
if ($metadata.sha256 -cne $hash -or $checksum -cne "$hash  $expectedArtifact") {
    throw "Portable EXE checksum verification failed."
}
$fileInfo = (Get-Item -LiteralPath $exePath).VersionInfo
$expected = [ordered]@{
    FileVersion = $metadata.version
    ProductVersion = $metadata.version
    ProductName = $metadata.product
    CompanyName = $metadata.publisher
}
foreach ($field in $expected.Keys) {
    if ([string]::IsNullOrWhiteSpace([string]$expected[$field]) -or
        [string]$fileInfo.$field -cne [string]$expected[$field]) {
        throw "Portable EXE version metadata mismatch: $field"
    }
}
$expectedTools = @("yt-dlp.exe", "deno.exe", "ffmpeg.exe", "ffprobe.exe")
if ($metadata.bundle.platform -ne "windows/amd64" -or @($metadata.bundle.tools).Count -ne $expectedTools.Count) {
    throw "Invalid embedded tool manifest."
}
foreach ($name in $expectedTools) {
    $entries = @($metadata.bundle.tools | Where-Object { $_.name -ceq $name })
    if ($entries.Count -ne 1 -or $entries[0].sha256 -notmatch '^[a-fA-F0-9]{64}$') {
        throw "Invalid embedded tool manifest entry: $name"
    }
}
Write-Host "Portable release verified: $expectedArtifact"
