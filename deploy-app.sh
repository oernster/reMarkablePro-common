#!/usr/bin/env bash
# Copies an app's build/<name> folder to the tablet's AppLoad folder over SSH
# on Linux and macOS, as each app's deploy.sh asks; the same steps as
# deploy-app.ps1. It never touches the settings file unless one is named to
# upload. The app must be closed on the tablet first: a running binary
# cannot be replaced. A build later than the published version is refused
# (cmd/maydeploy), which needs a network.
#
#   deploy-app.sh <root> <name> <config name> <tablet> [settings file]
#
#   root           the app's repository
#   name           the app's folder and binary name
#   config name    the app's settings folder under the tablet's config home
#   tablet         the tablet's address
#   settings file  a settings file to upload (optional)
set -euo pipefail

root=$1
name=$2
config_name=$3
tablet=$4
settings_file=${5:-}
common=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$root"

# Folders on the tablet (measured on a Paper Pro with AppLoad 0.6.0). The
# settings folder matches the app's own lookup: the user's config home plus
# the app's config name.
app_dir="/home/root/xovi/exthome/appload/$name"
settings_dir="/home/root/.config/$config_name"
build="$root/build/$name"
label=$(sed -n 's/^[[:space:]]*"name":[[:space:]]*"\(.*\)",*[[:space:]]*$/\1/p' appload/external.manifest.json)

[ -f "$build/$name" ] || { echo 'Nothing built yet: run ./build.sh first.'; exit 1; }

go -C "$common" run ./cmd/maydeploy "$name" "$build/external.manifest.json" || { echo 'Nothing was copied to the tablet.'; exit 1; }

ssh "root@$tablet" "mkdir -p $app_dir" || { echo "Cannot reach $tablet over SSH."; exit 1; }
scp "$build"/* "root@$tablet:$app_dir/" || { echo "Copying the app failed (is $label still open on the tablet?)."; exit 1; }
ssh "root@$tablet" "chmod +x $app_dir/$name" || { echo 'Marking the binary executable failed.'; exit 1; }

if [ -n "$settings_file" ]; then
    ssh "root@$tablet" "mkdir -p $settings_dir"
    scp "$settings_file" "root@$tablet:$settings_dir/settings.json" || { echo 'Copying the settings failed.'; exit 1; }
    echo "Settings uploaded to $settings_dir/settings.json"
fi
echo "Deployed to $tablet. Open AppLoad on the tablet and start $label."
