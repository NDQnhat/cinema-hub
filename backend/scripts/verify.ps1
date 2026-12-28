param(
    [switch]$Race
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
Push-Location $RepoRoot

try {
    Write-Host "==> go vet ./..."
    go vet ./...
    $vetCode = $LASTEXITCODE

    Write-Host "==> go build ./..."
    go build ./...
    $buildCode = $LASTEXITCODE

    $testArgs = @("test", "-count=1")
    if ($Race) {
        $testArgs += "-race"
    }
    $testArgs += "./..."

    Write-Host "==> go $($testArgs -join ' ')"
    & go @testArgs
    $testCode = $LASTEXITCODE

    Write-Host "VET=$vetCode BUILD=$buildCode TEST=$testCode"

    if ($vetCode -ne 0 -or $buildCode -ne 0 -or $testCode -ne 0) {
        exit 1
    }
    exit 0
}
finally {
    Pop-Location
}
