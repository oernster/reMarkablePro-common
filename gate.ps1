# The gate every reMarkablePro repository runs, from its own test.ps1:
# formatting, vet on this machine and on the tablet's target, staticcheck,
# the whole suite and the coverage floor. Exit code 0 means every step
# passed; a repository's build.ps1 runs its test.ps1 first and stops on a
# failure.
#
#   -Root     the repository to check
#   -Format   the folders gofmt checks, relative to Root
#   -Floored  the packages held at the floor, relative to Root
#   -Name     names the temporary coverage file
param(
    [Parameter(Mandatory)][string]$Root,
    [Parameter(Mandatory)][string[]]$Format,
    [Parameter(Mandatory)][string[]]$Floored,
    [Parameter(Mandatory)][string]$Name
)
$ErrorActionPreference = 'Stop'
Set-Location $Root

# Layers held at 100%: the ones a machine can exercise with no network, no
# device and no clock (each repository's TESTING.md explains the others).
$floor = 100.0

function Step($title) { Write-Host "== $title" }
function Fail($message) { Write-Host "FAIL: $message"; exit 1 }

Step 'gofmt'
$unformatted = gofmt -l @Format
if ($unformatted) { Fail "not gofmt-clean: $unformatted" }

Step 'go vet (this machine)'
go vet ./...
if ($LASTEXITCODE -ne 0) { Fail 'go vet' }

Step 'go vet (linux/arm64, the tablet)'
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'
try {
    go vet ./...
    if ($LASTEXITCODE -ne 0) { Fail 'go vet linux/arm64' }
} finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
}

Step 'staticcheck'
go run honnef.co/go/tools/cmd/staticcheck@latest ./...
if ($LASTEXITCODE -ne 0) { Fail 'staticcheck' }

Step 'tests'
go test -count=1 ./...
if ($LASTEXITCODE -ne 0) { Fail 'tests' }

Step "coverage floor ($floor%) on $($Floored -join ', ')"
$profile = Join-Path ([IO.Path]::GetTempPath()) "$Name.cov"
go test -count=1 -coverprofile="$profile" @Floored | Out-Null
if ($LASTEXITCODE -ne 0) { Fail 'coverage run' }
$report = go tool cover -func="$profile"
Remove-Item $profile
$short = $report | Where-Object { $_ -notmatch '^total:' -and $_ -notmatch '\s100\.0%$' }
$total = [double](($report | Where-Object { $_ -match '^total:' }) -replace '.*\s([\d.]+)%$', '$1')
if ($total -lt $floor) {
    $short | ForEach-Object { Write-Host "  $_" }
    Fail "coverage $total% is below $floor%"
}
Write-Host "coverage $total%"
Write-Host 'PASS'
exit 0
