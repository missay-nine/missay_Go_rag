param(
    [switch]$SkipVet
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot

function Invoke-Step {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name,
        [Parameter(Mandatory = $true)]
        [scriptblock]$Action
    )

    Write-Host "==> $Name" -ForegroundColor Cyan
    & $Action
    if ($LASTEXITCODE -ne 0) {
        throw "$Name failed, exit code: $LASTEXITCODE"
    }
}

Push-Location $repoRoot
try {
    Invoke-Step -Name "go test ./..." -Action { go test ./... }

    if (-not $SkipVet) {
        Invoke-Step -Name "go vet ./..." -Action { go vet ./... }
    }

    Write-Host "==> Checks completed" -ForegroundColor Green
} finally {
    Pop-Location
}
