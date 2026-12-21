# Makes AppLoad come back by itself each time the tablet restarts, by putting
# the autostart folder's service on it over SSH; -Remove takes it out again.
# xovi must be installed first (SETUP.md step 6). Run it again after a
# reMarkable software update, once xovi is set up for the new software.
#
#   -Tablet  the tablet's address
#   -Remove  take the service out
param(
    [Parameter(Mandatory)][string]$Tablet,
    [switch]$Remove
)
$ErrorActionPreference = 'Stop'

$home_ = '/home/root/xovi-autostart'
$files = 'start.sh', 'install.sh', 'xovi-autostart.service' | ForEach-Object { Join-Path $PSScriptRoot "autostart\$_" }

ssh "root@$Tablet" "mkdir -p $home_"
if ($LASTEXITCODE -ne 0) { throw "Cannot reach $Tablet over SSH." }
scp $files "root@${Tablet}:$home_/"
if ($LASTEXITCODE -ne 0) { throw 'Copying the autostart failed.' }
$action = if ($Remove) { 'remove' } else { '' }
ssh "root@$Tablet" "bash $home_/install.sh $action"
if ($LASTEXITCODE -ne 0) { throw 'Setting up the autostart on the tablet failed.' }
