# Packaging contract checks; external commands are mocked, no real Wails build.
[CmdletBinding()]
param()
$ErrorActionPreference = "Stop"
$originalOS = $env:OS
$fixture = Join-Path ([IO.Path]::GetTempPath()) ("yt portable test " + [guid]::NewGuid().ToString("N"))
function Assert-Throws([scriptblock]$Action, [string]$Expected) {
    try { & $Action } catch {
        if ($_.Exception.Message.IndexOf($Expected, [StringComparison]::OrdinalIgnoreCase) -lt 0) { throw }
        return
    }
    throw "Expected rejection: $Expected"
}
try {
    foreach ($dir in @("scripts", "frontend", "build/windows", "internal/toolchain/bundled/windows-amd64")) {
        New-Item -ItemType Directory -Path (Join-Path $fixture $dir) -Force | Out-Null
    }
    foreach ($name in @("build-windows.ps1", "verify-portable.ps1", "windows-info.json")) {
        Copy-Item -LiteralPath (Join-Path $PSScriptRoot $name) -Destination (Join-Path $fixture "scripts")
    }
    Set-Content -LiteralPath (Join-Path $fixture "scripts/prepare-windows-tools.ps1") -Value 'param([switch]$Force)'
    Set-Content -LiteralPath (Join-Path $fixture "scripts/repair-windows-manifest.ps1") -Value 'param()'
    $wailsPath = Join-Path $fixture "wails.json"
    $packagePath = Join-Path $fixture "frontend/package.json"
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot "../wails.json") -Destination $wailsPath
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot "../frontend/package.json") -Destination $packagePath
    $initialVersion = (Get-Content -LiteralPath $wailsPath -Raw | ConvertFrom-Json).info.productVersion
    $parts = $initialVersion.Split(".")
    $patch = "$($parts[0]).$($parts[1]).$([int]$parts[2] + 1)"
    $minor = "$($parts[0]).$([int]$parts[1] + 1).0"
    $major = "$([int]$parts[0] + 1).0.0"
    $bundleDir = Join-Path $fixture "internal/toolchain/bundled/windows-amd64"
    $tools = @(foreach ($name in @("yt-dlp.exe", "deno.exe", "ffmpeg.exe", "ffprobe.exe")) {
        $path = Join-Path $bundleDir $name
        [IO.File]::WriteAllBytes($path, [byte[]](1, 2, 3))
        @{name=$name;sha256=(Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant()}
    })
    @{platform="windows/amd64";tools=$tools} | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $bundleDir "bundle-manifest.generated.json")
    $mockBuildFailure = $false
    function go { $global:LASTEXITCODE = 0 }
    function wails {
        if ($args -contains "-nsis" -or ($args -join " ") -notlike "*-webview2 embed*") { throw "Unexpected build strategy" }
        if ($mockBuildFailure) { $global:LASTEXITCODE = 1; return }
        $output = $args[[Array]::IndexOf($args, "-o") + 1]
        $config = Get-Content -LiteralPath $wailsPath -Raw | ConvertFrom-Json
        $resource = Get-Content -LiteralPath (Join-Path $fixture "build/windows/info.json") -Raw
        $resource = [regex]::Replace($resource, '{{\.Info\.(\w+)}}', [Text.RegularExpressions.MatchEvaluator]{
            param($match)
            $property = $match.Groups[1].Value
            $encoded = [string]($config.info.$property | ConvertTo-Json -Compress)
            return $encoded.Substring(1, $encoded.Length - 2)
        })
        $resource = $resource | ConvertFrom-Json
        if ($resource.fixed.file_version -cne $config.info.productVersion -or $resource.fixed.product_version -cne $config.info.productVersion) { throw "Invalid fixed version resource" }
        $script:mockVersionInfo = $resource.info.'0000'
        New-Item -ItemType Directory -Path "build/bin" -Force | Out-Null
        $bytes = New-Object byte[] 256
        $bytes[0] = 0x4d; $bytes[1] = 0x5a; $bytes[60] = 128
        $bytes[128] = 0x50; $bytes[129] = 0x45
        $bytes[132] = 0x64; $bytes[133] = 0x86
        [IO.File]::WriteAllBytes((Join-Path (Get-Location) "build/bin/$output"), $bytes)
        $global:LASTEXITCODE = 0
    }
    function Get-Item { param([string]$LiteralPath) [pscustomobject]@{VersionInfo=$script:mockVersionInfo} }
    function Assert-Version([string]$Expected) {
        $config = Get-Content -LiteralPath $wailsPath -Raw | ConvertFrom-Json
        $package = Get-Content -LiteralPath $packagePath -Raw | ConvertFrom-Json
        if ($config.info.productVersion -cne $Expected -or $package.version -cne $Expected) { throw "Version mismatch" }
        & (Join-Path $fixture "scripts/verify-portable.ps1") -ReleaseDir (Join-Path $fixture "build/portable/v$Expected")
    }
    $env:OS = "Windows_NT"
    $build = Join-Path $fixture "scripts/build-windows.ps1"
    $verify = Join-Path $fixture "scripts/verify-portable.ps1"
    & $build
    Assert-Version $patch
    $release = Join-Path $fixture "build/portable/v$patch"
    $exe = Join-Path $release "YouTube-Player-Downloader-v$patch-portable.exe"
    $bytes = [IO.File]::ReadAllBytes($exe)
    $bytes[255] = 1
    [IO.File]::WriteAllBytes($exe, $bytes)
    Assert-Throws { & $verify -ReleaseDir $release } "checksum"
    $bytes[133] = 0x14
    [IO.File]::WriteAllBytes($exe, $bytes)
    Assert-Throws { & $verify -ReleaseDir $release } "amd64 PE"
    & $build -NoVersionBump
    Assert-Version $patch
    Copy-Item -LiteralPath $exe -Destination (Join-Path $release "Setup.exe")
    Assert-Throws { & $verify -ReleaseDir $release } "exactly one"
    Remove-Item -LiteralPath (Join-Path $release "Setup.exe")
    $beforeWails = [Convert]::ToBase64String([IO.File]::ReadAllBytes($wailsPath))
    $beforePackage = [Convert]::ToBase64String([IO.File]::ReadAllBytes($packagePath))
    $mockBuildFailure = $true
    Assert-Throws { & $build } "Wails build failed"
    $mockBuildFailure = $false
    if ([Convert]::ToBase64String([IO.File]::ReadAllBytes($wailsPath)) -cne $beforeWails -or
        [Convert]::ToBase64String([IO.File]::ReadAllBytes($packagePath)) -cne $beforePackage) { throw "Versions not restored" }
    Assert-Version $patch
    Remove-Item -LiteralPath (Join-Path $bundleDir "deno.exe")
    Assert-Throws { & $build } "Missing bundled tool"
    [IO.File]::WriteAllBytes((Join-Path $bundleDir "deno.exe"), [byte[]](9))
    Assert-Throws { & $build } "checksum mismatch"
    [IO.File]::WriteAllBytes((Join-Path $bundleDir "deno.exe"), [byte[]](1, 2, 3))
    & $build -Minor
    Assert-Version $minor
    & $build -Major
    Assert-Version $major
    Assert-Throws { & $build -Major -Minor } "parameter set"
    Write-Host "Portable packaging contract checks passed."
} finally {
    $env:OS = $originalOS
    Remove-Item -LiteralPath $fixture -Recurse -Force -ErrorAction SilentlyContinue
}
