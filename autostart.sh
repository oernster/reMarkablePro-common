#!/usr/bin/env bash
# Makes AppLoad come back by itself each time the tablet restarts, on Linux
# and macOS; the same steps as autostart.ps1.
#
#   autostart.sh <tablet> [remove]
set -euo pipefail

tablet=${1:?usage: autostart.sh <tablet address> [remove]}
action=${2:-}
home=/home/root/xovi-autostart
cd "$(dirname "$0")/autostart"

ssh "root@$tablet" "mkdir -p $home" || { echo "Cannot reach $tablet over SSH."; exit 1; }
scp start.sh install.sh xovi-autostart.service "root@$tablet:$home/" || { echo 'Copying the autostart failed.'; exit 1; }
ssh "root@$tablet" "bash $home/install.sh $action" || { echo 'Setting up the autostart on the tablet failed.'; exit 1; }
