$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot

Write-Host "==> [1/4] Repo Conventions & Guardrails" -ForegroundColor Cyan
Push-Location $Root
try {
    node scripts/check-conventions.mjs
    if ($LASTEXITCODE -ne 0) { throw "check-conventions failed" }
} finally { Pop-Location }

Write-Host "==> [2/4] Go Vet & Unit Tests" -ForegroundColor Cyan
Push-Location $Root
try {
    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw "go vet failed" }
    go test ./...
    if ($LASTEXITCODE -ne 0) { throw "go test failed" }
} finally { Pop-Location }

Write-Host "==> [3/4] Frontend Typecheck & Unit Tests" -ForegroundColor Cyan
Push-Location "$Root\frontend"
try {
    npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "frontend typecheck failed" }
    npm test
    if ($LASTEXITCODE -ne 0) { throw "frontend test failed" }
} finally { Pop-Location }

Write-Host "==> [4/4] Frontend Production Build" -ForegroundColor Cyan
Push-Location "$Root\frontend"
try {
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "frontend build failed" }
} finally { Pop-Location }

Write-Host "`nALL L1-L2 GATES PASSED!" -ForegroundColor Green
