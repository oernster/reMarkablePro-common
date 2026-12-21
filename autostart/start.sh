#!/bin/bash
# Starts xovi, so AppLoad with it, once the tablet has opened its home folder
# after a restart; the triple press does the same by hand. It runs on the
# tablet, from xovi-autostart.service.
#
# The tablet drops to emergency mode when its interface (xochitl) fails too
# often, so this backs out: a crash soon after xovi starts puts the stock
# interface back until the next restart. Starts that never finish, as when
# the tablet itself goes down in the first HELD seconds, are counted; after TRIES of them one restart
# is left stock, then it tries again.
#
# The variables below are set only by the test beside this file.
XOVI=${XOVI:-/home/root/xovi}
STATE=${STATE:-/home/root/xovi-autostart}
PROC=${PROC:-/proc}
RELEASE=${RELEASE:-/etc/os-release}
POLL=${POLL:-0.3}     # seconds between looks for a quiet interface
WATCH=${WATCH:-90}    # looks at the interface, a second apart, after the start
TICK=${TICK:-1}       # seconds between those looks
HELD=${HELD:-20}      # looks after which the start counts as finished
BUSY=100              # looks for a quiet interface before starting anyway
TRIES=3

unfinished=$STATE/unfinished

ask() { systemctl show xochitl --property="$1" --value; }
loaded() { grep -q "$XOVI/xovi.so" "$PROC/$(ask MainPID)/maps" 2>/dev/null; }
cpu() { cut -d' ' -f14,15 "$PROC/$(ask MainPID)/stat" 2>/dev/null; }

if loaded; then
    echo 'xovi is already running'
    exit 0
fi

version=$(sed -n 's/^IMG_VERSION="\(.*\)"$/\1/p' "$RELEASE")
if [ "$version" != "$(cat "$STATE/version")" ]; then
    echo "The tablet's software is now $version: set xovi up for it, then install the autostart again"
    exit 0
fi

count=$(cat "$unfinished" 2>/dev/null || echo 0)
if [ "$count" -ge "$TRIES" ]; then
    rm -f "$unfinished"
    echo "$count starts did not finish: leaving this one stock"
    exit 0
fi
echo $((count + 1)) > "$unfinished"
sync

# Restarting the interface while it draws can upset the screen, so wait for
# it to be still, as xovi-tripletap does.
before=$(cpu)
for _ in $(seq "$BUSY"); do
    sleep "$POLL"
    now=$(cpu)
    [ "$now" = "$before" ] && break
    before=$now
done

systemctl reset-failed xochitl
"$XOVI/start"

for look in $(seq "$WATCH"); do
    sleep "$TICK"
    if [ "$(ask NRestarts)" != 0 ] || [ "$(ask ActiveState)" = failed ]; then
        echo 'The interface crashed with xovi: putting the stock one back'
        systemctl reset-failed xochitl
        "$XOVI/stock"
        rm -f "$unfinished"
        exit 1
    fi
    [ "$look" = "$HELD" ] && rm -f "$unfinished"
done
echo 'xovi started'
