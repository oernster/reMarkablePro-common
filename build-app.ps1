# Builds a reMarkablePro app's AppLoad folder in <Root>\build\<Name>, as each
# app's build.ps1 asks: the repository's gate first (nothing is built if it
# fails), then the linux/arm64 binary with VERSION stamped in, the icon its
# cmd/genicon scales from the app's logo and its manifest with the version
# added.
#
#   -Root     the app's repository
#   -Name     the app's folder, its binary and its cmd/<Name> package
param(
    [Parameter(Mandatory)][string]$Root,
    [Parameter(Mandatory)][string]$Name
)
$ErrorActionPreference = 'Stop'
Set-Location $Root

& (Join-Path $Root 'test.ps1')
if ($LASTEXITCODE -ne 0) { throw 'The gate failed; nothing was built.' }

$version = (Get-Content VERSION -Raw).Trim()
$out = Join-Path $Root "build\$Name"
if (Test-Path $out) { Remove-Item $out -Recurse -Force }
New-Item -ItemType Directory -Force $out | Out-Null

Write-Host "== building $Name $version for linux/arm64"
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'
try {
    go build -trimpath -ldflags "-s -w -X main.version=$version" -o (Join-Path $out $Name) "./cmd/$Name"
    if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
} finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
}

Write-Host '== drawing the icon'
go run ./cmd/genicon (Join-Path $out 'icon.png')
if ($LASTEXITCODE -ne 0) { throw 'genicon failed' }

Write-Host '== writing the manifest'
$manifest = Get-Content appload\external.manifest.json -Raw | ConvertFrom-Json
$manifest | Add-Member -NotePropertyName version -NotePropertyValue $version
$manifest | ConvertTo-Json | Set-Content (Join-Path $out 'external.manifest.json')

Get-ChildItem $out | Select-Object Name, Length | Format-Table -AutoSize
Write-Host "Built $Name $version in $out"
