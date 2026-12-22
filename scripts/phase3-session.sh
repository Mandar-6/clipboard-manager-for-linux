#!/bin/bash
set -euo pipefail
repo=$(cd -- "$(dirname -- "$0")/.." && pwd)
if [[ ${1:-} != --inside ]]; then
 scratch=$(mktemp -d)
 trap 'rm -rf -- "$scratch"' EXIT
 mkdir -p "$scratch/data/gnome-shell/extensions" "$scratch/data/dbus-1/services" "$scratch/config" "$scratch/cache"
 cp -r "$repo/extension/clipboard-manager@local" "$scratch/data/gnome-shell/extensions/"
 cp -r "$repo/tests/mode-control@local" "$scratch/data/gnome-shell/extensions/"
 if [[ ${PHASE3_OUTAGE:-0} == 1 ]]; then
  sed 's|@SERVICE_EXEC@|/bin/false|' "$repo/data/org.clipboardmanager.Service.service.in" > "$scratch/data/dbus-1/services/org.clipboardmanager.Service.service"
 else
  sed "s|@SERVICE_EXEC@|$repo/build/clipboard-service|" "$repo/data/org.clipboardmanager.Service.service.in" > "$scratch/data/dbus-1/services/org.clipboardmanager.Service.service"
 fi
 XDG_DATA_HOME="$scratch/data" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" dbus-run-session -- bash "$0" --inside "$repo" "$scratch"
 exit
fi
repo=$2
scratch=$3
export GSETTINGS_BACKEND=memory MUTTER_DEBUG_DUMMY_MODE_SPECS=1280x720
export WAYLAND_DISPLAY=clipboard-phase3-test GDK_BACKEND=wayland GTK_USE_PORTAL=0 GIO_USE_VFS=local
gnome-shell --headless --wayland --virtual-monitor=1280x720 --wayland-display="$WAYLAND_DISPLAY" >"$repo/build/phase3-shell.log" 2>&1 &
shell_pid=$!
trap 'kill "$shell_pid" 2>/dev/null || true; wait "$shell_pid" 2>/dev/null || true' EXIT
for ((i=0; i<100; i++)); do
 enabled=$(gdbus call --session --dest org.gnome.Shell --object-path /org/gnome/Shell --method org.gnome.Shell.Extensions.EnableExtension clipboard-manager@local 2>/dev/null || true)
 if [[ $enabled == '(true,)' ]]; then break; fi
 kill -0 "$shell_pid" || { cat "$repo/build/phase3-shell.log"; exit 1; }
 sleep .2
done
[[ $enabled == '(true,)' ]] || { echo 'Extension did not enable' >&2; exit 1; }
enabled=$(gdbus call --session --dest org.gnome.Shell --object-path /org/gnome/Shell --method org.gnome.Shell.Extensions.EnableExtension mode-control@local)
[[ $enabled == '(true,)' ]] || { echo 'Session mode test fixture did not enable' >&2; exit 1; }
if [[ ${PHASE3_OUTAGE:-0} == 1 ]]; then
 timeout 20s gjs -m "$repo/tests/phase3-outage.js"
 exit
fi
timeout 50s gjs -m "$repo/tests/phase3-session.js"
timeout 30s gjs -m "$repo/tests/phase3-lock.js"
[[ $(sqlite3 "$scratch/data/clipboard-manager/history.sqlite3" 'SELECT count(*) FROM entries') == 4 ]]
[[ $(sqlite3 "$scratch/data/clipboard-manager/history.sqlite3" "SELECT count(*) FROM entries WHERE text='locked-copy-should-not-store'") == 0 ]]
[[ $(sqlite3 "$scratch/data/clipboard-manager/history.sqlite3" "SELECT count(*) FROM entries WHERE text='copy-after-unlock'") == 1 ]]
[[ $(sqlite3 "$scratch/data/clipboard-manager/history.sqlite3" "SELECT count(*) FROM entries WHERE text='synthetic-secret' OR length(text)>262144") == 0 ]]
echo 'PASS persisted expected items only'
# GNOME's nested XWayland address is emitted by Mutter at startup.
xdisplay=$(sed -n 's/.*Using public X11 display \(:[0-9]*\).*/\1/p' "$repo/build/phase3-shell.log" | head -1)
if [[ -n $xdisplay ]]; then
 xauth_path=$(pgrep -af "^/usr/bin/Xwayland $xdisplay " | sed -n 's/.* -auth \([^ ]*\).*/\1/p' | head -1)
 [[ -n $xauth_path ]] || { echo 'XWayland auth file unavailable' >&2; exit 1; }
 DISPLAY="$xdisplay" XAUTHORITY="$xauth_path" GDK_BACKEND=x11 timeout 10s gjs -m "$repo/tests/phase3-x11.js"
 [[ $(sqlite3 "$scratch/data/clipboard-manager/history.sqlite3" "SELECT count(*) FROM entries WHERE text='xwayland-phase3'") == 1 ]]
 echo 'PASS XWayland clipboard capture'
else
 echo 'XWayland display unavailable' >&2
 exit 1
fi
