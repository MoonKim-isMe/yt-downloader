param()

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$windowsBuildDir = Join-Path $root 'build\windows'
if (-not (Test-Path -LiteralPath $windowsBuildDir -PathType Container)) { return }

# Older Wails builds may have generated XML with an unescaped ampersand.
$oldName = 'YouTube Player & Downloader'
$newName = 'YouTube Player and Downloader'
foreach ($manifest in Get-ChildItem -LiteralPath $windowsBuildDir -Filter '*.manifest' -File) {
    $source = [IO.File]::ReadAllText($manifest.FullName)
    if (-not $source.Contains($oldName)) { continue }

    try {
        [void]([xml]$source)
        # Preserve existing valid manifests, including user customizations.
        continue
    } catch {
        $corrected = $source.Replace($oldName, $newName)
        # Do not overwrite a file unless the corrected XML is valid.
        [void]([xml]$corrected)
        [IO.File]::WriteAllText($manifest.FullName, $corrected, (New-Object Text.UTF8Encoding $false))
        Write-Host "Repaired Windows manifest: $($manifest.Name)"
    }
}
