$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $root "dist"
$output = Join-Path $dist "diacalc.exe"

New-Item -ItemType Directory -Force -Path $dist | Out-Null

Push-Location $root
try {
    go build -trimpath -ldflags="-s -w" -o $output ./cmd/diacalc
    Write-Host "Built $output"
}
finally {
    Pop-Location
}
