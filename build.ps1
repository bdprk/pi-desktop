param(
    [string]$Version = "",
    [string]$Output = "pi-desktop.exe"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Push-Location $root
try {
    if (-not $Version) {
        try {
            $tag = (git describe --tags --always 2>$null | Select-Object -First 1)
            if ($LASTEXITCODE -eq 0 -and $tag) { $Version = $tag.Trim().TrimStart("v") }
        } catch { }
    }
    if (-not $Version) { $Version = "0.1.0" }

    $full = if ([System.IO.Path]::IsPathRooted($Output)) {
        [System.IO.Path]::GetFullPath($Output)
    } else {
        [System.IO.Path]::GetFullPath((Join-Path $root $Output))
    }
    $outDir = Split-Path -Parent $full
    if ($outDir -and -not (Test-Path -LiteralPath $outDir)) {
        New-Item -ItemType Directory -Force -Path $outDir | Out-Null
    }

    Write-Host "Building Pi Desktop $Version -> $full"
    go build -trimpath -ldflags="-s -w -H=windowsgui -X main.appVersion=$Version" -o $full .
    if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE" }

    if (-not (Test-Path -LiteralPath $full)) { throw "build output not found: $full" }
    $bytes = [System.IO.File]::ReadAllBytes($full)
    if ($bytes.Length -lt 256) { throw "build output is too small: $full" }
    $peOffset = [BitConverter]::ToInt32($bytes, 0x3c)
    if ($peOffset -le 0 -or $peOffset + 92 -ge $bytes.Length) { throw "invalid PE header: $full" }
    $subsystem = [BitConverter]::ToUInt16($bytes, $peOffset + 24 + 68)
    $subsystemName = switch ($subsystem) {
        2 { "WINDOWS_GUI" }
        3 { "WINDOWS_CUI" }
        default { "UNKNOWN($subsystem)" }
    }
    Write-Host "PE subsystem: $subsystem ($subsystemName)"
    if ($subsystem -ne 2) { throw "expected WINDOWS_GUI subsystem (2), got $subsystem" }
    Write-Host "Built: $full"
} finally {
    Pop-Location
}
