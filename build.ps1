param(
    [string]$Version = "",
    [string]$Output = "pi-desktop.exe",
    [string]$MemlogExe = ""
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

    # Bundle the memlog long-term-memory engine next to pi-desktop.exe so the
    # app picks it up automatically (lookup order: MEMLOG_EXE env, next to the
    # pi-desktop binary, PATH). Source order: -MemlogExe, $env:MEMLOG_EXE,
    # sibling ..\memlog\memlog.exe, existing memlog.exe in the output folder.
    $memlogCandidates = @()
    if ($MemlogExe) { $memlogCandidates += $MemlogExe }
    if ($env:MEMLOG_EXE) { $memlogCandidates += $env:MEMLOG_EXE }
    $memlogCandidates += (Join-Path $root "..\memlog\memlog.exe")
    if ($outDir) { $memlogCandidates += (Join-Path $outDir "memlog.exe") }
    $memlogSource = $memlogCandidates |
        Where-Object { $_ -and (Test-Path -LiteralPath $_) } |
        Select-Object -First 1
    if ($memlogSource) {
        $memlogSource = [System.IO.Path]::GetFullPath($memlogSource)
        $memlogTarget = Join-Path $outDir "memlog.exe"
        if ($memlogSource -ne $memlogTarget) {
            Copy-Item -LiteralPath $memlogSource -Destination $memlogTarget -Force
            Write-Host "Bundled memlog engine: $memlogSource -> $memlogTarget"
        }
        else {
            Write-Host "memlog engine already bundled: $memlogTarget"
        }
    }
    else {
        Write-Warning "memlog.exe not found; long-term memory search stays unavailable until memlog.exe is placed next to pi-desktop.exe"
    }
    Write-Host "Built: $full"
} finally {
    Pop-Location
}
