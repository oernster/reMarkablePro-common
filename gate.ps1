# The gate every reMarkablePro repository runs, from its own test.ps1:
# formatting, vet on this machine and on the tablet's target, staticcheck,
# the whole suite and the coverage floor. Exit code 0 means every step
# passed; a repository's build.ps1 runs its test.ps1 first and stops on a
# failure.
#
#   -Root     the repository to check
#   -Format   the folders gofmt checks, relative to Root
#   -Floored  the packages held at the floor, relative to Root
#   -Name     names the folder of temporary files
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

# Everything but the formatting takes no notice of the rest, so it all runs at once.
# Each step's words are kept and shown in its turn.
$kept = Join-Path ([IO.Path]::GetTempPath()) "$Name-gate-$PID"
New-Item -ItemType Directory -Force $kept | Out-Null
$profile = Join-Path $kept 'cover.out'
$go = (Get-Command go).Source
function Begin($title, $file, $words) {
    $p = Start-Process $go -ArgumentList $words -NoNewWindow -PassThru -RedirectStandardOutput (Join-Path $kept "$file.txt") -RedirectStandardError (Join-Path $kept "$file.err")
    $null = $p.Handle  # without it the exit code is lost
    [pscustomobject]@{ Title = $title; File = $file; Run = $p }
}
try {
    $steps = @(Begin 'go vet (this machine)' 'vet' 'vet', './...')
    $env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'
    try { $steps += Begin 'go vet (linux/arm64, the tablet)' 'arm' 'vet', './...' }
    finally { Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED }
    $steps += Begin 'staticcheck' 'static' 'run', 'honnef.co/go/tools/cmd/staticcheck@latest', './...'
    $steps += Begin 'tests' 'tests' 'test', '-count=1', './...'
    $steps += Begin "coverage floor ($floor%) on $($Floored -join ', ')" 'cover' (@('test', '-count=1', "-coverprofile=`"$profile`"") + $Floored)
    $failed = @()
    foreach ($s in $steps) {
        $s.Run.WaitForExit()
        Step $s.Title
        if ($s.File -ne 'cover' -or $s.Run.ExitCode -ne 0) { Get-Content (Join-Path $kept "$($s.File).txt"), (Join-Path $kept "$($s.File).err") | Write-Host }
        if ($s.Run.ExitCode -ne 0) { $failed += $s.Title }
    }
    if ($failed) { Fail ($failed -join '; ') }
    $report = go tool cover -func="$profile"
    # A few statements untested in a large app still round to 100.0, so the record is asked for each that
    # never ran: its lines end in how many statements a part has and how often it ran.
    $short = Get-Content "$profile" | Where-Object { $_ -match '\s[1-9]\d*\s0$' }
} finally {
    Remove-Item -Recurse -Force $kept
}
$total = [double](($report | Where-Object { $_ -match '^total:' }) -replace '.*\s([\d.]+)%$', '$1')
if ($total -lt $floor -or $short) {
    $short | ForEach-Object { Write-Host "  $_" }
    Fail "coverage is below $floor% ($total% in all)"
}
Write-Host "coverage $total%"
Write-Host 'PASS'
exit 0
