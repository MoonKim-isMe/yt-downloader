param([switch]$RefreshTools)

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
if ($env:OS -ne 'Windows_NT') { throw 'Windows host required for portable EXE build.' }
if (-not (Get-Command wails -ErrorAction SilentlyContinue)) { throw 'Install Wails v2.15.0 CLI first.' }
& (Join-Path $PSScriptRoot 'repair-windows-manifest.ps1')
& (Join-Path $PSScriptRoot 'prepare-windows-tools.ps1') -Force:$RefreshTools
$manifest = Join-Path $root 'internal\toolchain\bundled\windows-amd64\bundle-manifest.generated.json'
if (-not (Test-Path -LiteralPath $manifest)) { throw 'Verified tool manifest is required to package the application.' }
Push-Location (Join-Path $root 'frontend')
try {
    & (Join-Path $PSScriptRoot 'run-yarn.ps1') install
    & (Join-Path $PSScriptRoot 'run-yarn.ps1') build
} finally { Pop-Location }
Push-Location $root
try {
    & go mod download
    if ($LASTEXITCODE -ne 0) { throw 'Go dependency download failed.' }
    & wails build -platform windows/amd64
    if ($LASTEXITCODE -ne 0) { throw 'Wails Windows build failed.' }
    Write-Host 'Build output: build/bin/yt-downloader.exe'
} finally { Pop-Location }
