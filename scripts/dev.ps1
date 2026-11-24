param([switch]$RefreshTools)

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
if ($env:OS -ne 'Windows_NT') { throw 'Windows 10/11 environment is required.' }

function Require-Version([string]$Command, [string]$Arguments, [version]$Minimum) {
    if (-not (Get-Command $Command -ErrorAction SilentlyContinue)) { throw "$Command is not installed. Minimum version: $Minimum" }
    $output = (& $Command $Arguments 2>&1 | Out-String)
    if ($LASTEXITCODE -ne 0 -or $output -notmatch '(\d+\.\d+(?:\.\d+)?)') { throw "Cannot identify $Command version: $output" }
    $version = [version]$matches[1]
    if ($version -lt $Minimum) { throw "$Command $version is older than minimum $Minimum" }
}

Require-Version 'node' '--version' ([version]'24.0.0')
Require-Version 'go' 'version' ([version]'1.25.0')

if (-not (Get-Command wails -ErrorAction SilentlyContinue)) {
    Write-Host 'Installing Wails v2.15.0 CLI...'
    & go install 'github.com/wailsapp/wails/v2/cmd/wails@v2.15.0'
    if ($LASTEXITCODE -ne 0) { throw 'Wails CLI installation failed.' }
    $goBin = Join-Path ((& go env GOPATH).Trim()) 'bin'
    $env:Path = "$goBin;$env:Path"
}

& (Join-Path $PSScriptRoot 'repair-windows-manifest.ps1')
& (Join-Path $PSScriptRoot 'prepare-windows-tools.ps1') -Force:$RefreshTools
Push-Location (Join-Path $root 'frontend')
try {
    & (Join-Path $PSScriptRoot 'run-yarn.ps1') install
    & (Join-Path $PSScriptRoot 'run-yarn.ps1') build
} finally { Pop-Location }

Push-Location $root
try {
    & wails dev
    if ($LASTEXITCODE -ne 0) { throw 'wails dev failed.' }
} finally { Pop-Location }
