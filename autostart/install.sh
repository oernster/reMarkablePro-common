#!/bin/bash
# Puts xovi-autostart.service in place on the tablet; "remove" takes it out
# again. It runs on the tablet, sent there by autostart.ps1 or
# autostart.sh.
#
# /etc on the tablet is held in memory over the system partition's own, so
# the unit is written to both: the partition's keeps it across a restart,
# the one in memory makes it known now. The partition is made writable only
# while that is done.
set -euo pipefail

home=/home/root/xovi-autostart
unit=xovi-autostart.service
wants=home.mount.wants

if [ "${1:-}" != remove ]; then
    [ -x /home/root/xovi/start ] || { echo 'xovi is not installed: see SETUP.md step 6.'; exit 1; }
    chmod +x "$home/start.sh"
    sed -n 's/^IMG_VERSION="\(.*\)"$/\1/p' /etc/os-release > "$home/version"
    rm -f "$home/unfinished"
fi

system=$(mktemp -d)
finish() {
    if mountpoint -q "$system"; then umount "$system"; fi
    rmdir "$system"
    mount -o remount,ro /
}
trap finish EXIT
mount -o remount,rw /
mount --bind / "$system"

for units in "$system/etc/systemd/system" /etc/systemd/system; do
    if [ "${1:-}" = remove ]; then
        rm -f "$units/$wants/$unit" "$units/$unit"
    else
        mkdir -p "$units/$wants"
        cp "$home/$unit" "$units/$unit"
        ln -sf "/etc/systemd/system/$unit" "$units/$wants/$unit"
    fi
done
sync
systemctl daemon-reload

if [ "${1:-}" = remove ]; then
    rm -rf "$home"
    echo 'Removed: xovi starts only with three presses of the power button.'
else
    systemctl start --no-block "$unit"
    echo 'Installed: AppLoad comes back by itself after every restart.'
fi
