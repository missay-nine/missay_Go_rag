param(
    [string]$Output = "bin/gorag.exe"
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
$outputPath = Join-Path $repoRoot $Output
$outputDir = Split-Path -Parent $outputPath

if (-not (Test-Path $outputDir)) {
    New-Item -ItemType Directory -Path $outputDir | Out-Null
}

Push-Location $repoRoot
try {
    Write-Host "==> go build -o $Output ." -ForegroundColor Cyan
    go build -o $Output .
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }

    Write-Host "==> Build completed: $outputPath" -ForegroundColor Green
} finally {
    Pop-Location
}
