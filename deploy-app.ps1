# Copies an app's build\<Name> folder to the tablet's AppLoad folder over
# SSH, as each app's deploy.ps1 asks. It never touches the settings file
# unless -SettingsFile names one to upload. The app must be closed on the
# tablet first: a running binary cannot be replaced. A build later than the
# published version is refused (cmd/maydeploy), which needs a network.
#
#   -Root          the app's repository
#   -Name          the app's folder and binary name
#   -ConfigName    the app's settings folder under the tablet's config home
#   -Tablet        the tablet's address
#   -SettingsFile  a settings file to upload (optional)
param(
    [Parameter(Mandatory)][string]$Root,
    [Parameter(Mandatory)][string]$Name,
    [Parameter(Mandatory)][string]$ConfigName,
    [Parameter(Mandatory)][string]$Tablet,
    [string]$SettingsFile
)
$ErrorActionPreference = 'Stop'
Set-Location $Root

# Folders on the tablet (measured on a Paper Pro with AppLoad 0.6.0). The
# settings folder matches the app's own lookup: the user's config home plus
# the app's config name.
$appDir = "/home/root/xovi/exthome/appload/$Name"
$settingsDir = "/home/root/.config/$ConfigName"
$build = Join-Path $Root "build\$Name"
$label = (Get-Content (Join-Path $Root 'appload\external.manifest.json') -Raw | ConvertFrom-Json).name

if (-not (Test-Path (Join-Path $build $Name))) { throw 'Nothing built yet: run .\build.ps1 first.' }

go -C $PSScriptRoot run ./cmd/maydeploy $Name (Join-Path $build 'external.manifest.json')
if ($LASTEXITCODE -ne 0) { throw 'Nothing was copied to the tablet.' }

ssh "root@$Tablet" "mkdir -p $appDir"
if ($LASTEXITCODE -ne 0) { throw "Cannot reach $Tablet over SSH." }
scp (Join-Path $build '*') "root@${Tablet}:$appDir/"
if ($LASTEXITCODE -ne 0) { throw "Copying the app failed (is $label still open on the tablet?)." }
ssh "root@$Tablet" "chmod +x $appDir/$Name"
if ($LASTEXITCODE -ne 0) { throw 'Marking the binary executable failed.' }

if ($SettingsFile) {
    ssh "root@$Tablet" "mkdir -p $settingsDir"
    scp $SettingsFile "root@${Tablet}:$settingsDir/settings.json"
    if ($LASTEXITCODE -ne 0) { throw 'Copying the settings failed.' }
    Write-Host "Settings uploaded to $settingsDir/settings.json"
}
Write-Host "Deployed to $Tablet. Open AppLoad on the tablet and start $label."
