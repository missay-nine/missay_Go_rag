param(
    [string]$Port,
    [string]$BaseUrl,
    [string]$EmbeddingModel,
    [string]$ChatModel
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot

if ([string]::IsNullOrWhiteSpace($env:DASHSCOPE_API_KEY)) {
    throw "DASHSCOPE_API_KEY is not set. Please run: `$env:DASHSCOPE_API_KEY='your-key'"
}

if ($Port) {
    $env:APP_HTTP_PORT = $Port
}
if ($BaseUrl) {
    $env:DASHSCOPE_BASE_URL = $BaseUrl
}
if ($EmbeddingModel) {
    $env:DASHSCOPE_EMBEDDING_MODEL = $EmbeddingModel
}
if ($ChatModel) {
    $env:DASHSCOPE_CHAT_MODEL = $ChatModel
}

Write-Host "==> Starting GoRAG" -ForegroundColor Cyan
Write-Host "APP_HTTP_PORT=$($env:APP_HTTP_PORT)" -ForegroundColor DarkGray
Write-Host "DASHSCOPE_BASE_URL=$($env:DASHSCOPE_BASE_URL)" -ForegroundColor DarkGray
Write-Host "DASHSCOPE_EMBEDDING_MODEL=$($env:DASHSCOPE_EMBEDDING_MODEL)" -ForegroundColor DarkGray
Write-Host "DASHSCOPE_CHAT_MODEL=$($env:DASHSCOPE_CHAT_MODEL)" -ForegroundColor DarkGray

Push-Location $repoRoot
try {
    go run .
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }
} finally {
    Pop-Location
}
