param([switch]$Force)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$bundle = Join-Path $root 'internal\toolchain\bundled\windows-amd64'
$manifestPath = Join-Path $bundle 'bundle-manifest.generated.json'
$names = @('yt-dlp.exe','deno.exe','ffmpeg.exe','ffprobe.exe')

function Get-ExpectedHash([string]$ChecksumFile, [string]$FileName) {
    $lines = @(Get-Content -LiteralPath $ChecksumFile)
    $escaped = [regex]::Escape($FileName)

    # GNU sha256sum format: "<hash>  filename" or "<hash> *filename".
    foreach ($line in $lines) {
        if ($line -match "^\s*([0-9a-fA-F]{64})\s+\*?$escaped\s*`$") {
            return $matches[1].ToLowerInvariant()
        }
    }

    # Some releases publish exactly one hash without the filename.
    if ($lines.Count -eq 1 -and $lines[0] -match '^\s*([0-9a-fA-F]{64})\s*$') {
        return $matches[1].ToLowerInvariant()
    }

    # Deno Windows releases use Get-FileHash | Format-List:
    # Algorithm : SHA256
    # Hash      : <64 hexadecimal characters>
    # Path      : C:\...\deno-x86_64-pc-windows-msvc.zip
    $algorithm = ''
    $hash = ''
    $assetPath = ''
    foreach ($line in $lines) {
        if ($line -match '^\s*Algorithm\s*:\s*(\S+)\s*$') {
            $algorithm = $matches[1]
        } elseif ($line -match '^\s*Hash\s*:\s*([0-9a-fA-F]{64})\s*$') {
            $hash = $matches[1]
        } elseif ($line -match '^\s*Path\s*:\s*(.+?)\s*$') {
            $assetPath = $matches[1]
        }
    }
    if ($algorithm -eq 'SHA256' -and $hash -and $assetPath -and
        [IO.Path]::GetFileName($assetPath) -eq $FileName) {
        return $hash.ToLowerInvariant()
    }

    throw "Checksum not found: $FileName"
}
function Assert-Hash([string]$Path, [string]$Expected) {
    $actual = (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $Expected) { throw "SHA-256 mismatch: $Path" }
    return $actual
}
function Test-Tool([string]$Path, [string]$Arg) {
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) { return $false }
    try { & $Path $Arg *> $null; return $LASTEXITCODE -eq 0 } catch { return $false }
}
function Download-File([string]$Url, [string]$Target) {
    Invoke-WebRequest -UseBasicParsing -Uri $Url -OutFile $Target
}

New-Item -ItemType Directory -Path $bundle -Force | Out-Null
if (-not $Force -and (Test-Path -LiteralPath $manifestPath)) {
    $current = Get-Content -LiteralPath $manifestPath -Raw | ConvertFrom-Json
    $valid = ($current.platform -eq 'windows/amd64') -and (@($current.tools).Count -eq 4)
    foreach ($tool in @($current.tools)) {
        $toolPath = Join-Path $bundle $tool.name
        if (-not (Test-Path -LiteralPath $toolPath) -or
            (Get-FileHash -LiteralPath $toolPath -Algorithm SHA256).Hash.ToLowerInvariant() -ne $tool.sha256) { $valid = $false }
    }
    if ($valid) { Write-Host 'Verified tool bundle already prepared.'; return }
}

$temp = Join-Path ([IO.Path]::GetTempPath()) ('yt-downloader-tools-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $temp -Force | Out-Null
try {
    $ytBase = 'https://github.com/yt-dlp/yt-dlp/releases/latest/download'
    $yt = Join-Path $temp 'yt-dlp.exe'
    $ytHashes = Join-Path $temp 'yt-hashes.txt'
    Download-File "$ytBase/yt-dlp.exe" $yt
    Download-File "$ytBase/SHA2-256SUMS" $ytHashes
    $ytHash = Assert-Hash $yt (Get-ExpectedHash $ytHashes 'yt-dlp.exe')

    $denoBase = 'https://github.com/denoland/deno/releases/latest/download'
    $denoZipName = 'deno-x86_64-pc-windows-msvc.zip'
    $denoZip = Join-Path $temp $denoZipName
    $denoHashes = Join-Path $temp 'deno-hashes.txt'
    Download-File "$denoBase/$denoZipName" $denoZip
    Download-File "$denoBase/$denoZipName.sha256sum" $denoHashes
    [void](Assert-Hash $denoZip (Get-ExpectedHash $denoHashes $denoZipName))
    $denoExtract = Join-Path $temp 'deno'
    Expand-Archive -LiteralPath $denoZip -DestinationPath $denoExtract -Force
    $deno = Join-Path $denoExtract 'deno.exe'
    if (-not (Test-Path -LiteralPath $deno)) { throw 'Deno archive missing deno.exe' }

    $ffBase = 'https://github.com/BtbN/FFmpeg-Builds/releases/download/latest'
    $ffZipName = 'ffmpeg-master-latest-win64-lgpl.zip'
    $ffZip = Join-Path $temp $ffZipName
    $ffHashes = Join-Path $temp 'ff-hashes.txt'
    Download-File "$ffBase/$ffZipName" $ffZip
    Download-File "$ffBase/checksums.sha256" $ffHashes
    [void](Assert-Hash $ffZip (Get-ExpectedHash $ffHashes $ffZipName))
    $ffExtract = Join-Path $temp 'ffmpeg'
    Expand-Archive -LiteralPath $ffZip -DestinationPath $ffExtract -Force
    $ffmpeg = (Get-ChildItem -LiteralPath $ffExtract -Filter ffmpeg.exe -File -Recurse | Select-Object -First 1).FullName
    $ffprobe = (Get-ChildItem -LiteralPath $ffExtract -Filter ffprobe.exe -File -Recurse | Select-Object -First 1).FullName
    if (-not $ffmpeg -or -not $ffprobe) { throw 'FFmpeg archive missing tools.' }

    $files = @{'yt-dlp.exe'=$yt;'deno.exe'=$deno;'ffmpeg.exe'=$ffmpeg;'ffprobe.exe'=$ffprobe}
    $meta = @()
    foreach ($name in $names) {
        $source = $files[$name]
        $dest = Join-Path $bundle $name
        Copy-Item -LiteralPath $source -Destination $dest -Force
        $arg = if ($name -match 'ffmpeg|ffprobe') { '-version' } else { '--version' }
        if (-not (Test-Tool $dest $arg)) { throw "Tool failed to run: $name" }
        $sha = (Get-FileHash -LiteralPath $dest -Algorithm SHA256).Hash.ToLowerInvariant()
        $meta += @{name=$name;sha256=$sha}
    }
    $manifest = @{platform='windows/amd64';tools=$meta} | ConvertTo-Json -Depth 5
    [IO.File]::WriteAllText($manifestPath,$manifest,(New-Object Text.UTF8Encoding $false))
    Write-Host 'Windows tool bundle prepared and verified.'
} finally {
    Remove-Item -LiteralPath $temp -Recurse -Force -ErrorAction SilentlyContinue
}
