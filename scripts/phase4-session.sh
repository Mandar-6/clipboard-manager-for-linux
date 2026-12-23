#!/bin/bash
set -euo pipefail
repo=$(cd -- "$(dirname -- "$0")/.." && pwd)
if [[ ${1:-} != --inside ]]; then
 scratch=$(mktemp -d)
 trap 'rm -rf -- "$scratch"' EXIT
 mkdir -p "$scratch/data/gnome-shell/extensions" "$scratch/data/dbus-1/services" "$scratch/config" "$scratch/cache"
 cp -r "$repo/extension/clipboard-manager@local" "$scratch/data/gnome-shell/extensions/"
 sed "s|@SERVICE_EXEC@|$repo/build/clipboard-service|" "$repo/data/org.clipboardmanager.Service.service.in" > "$scratch/data/dbus-1/services/org.clipboardmanager.Service.service"
 XDG_DATA_HOME="$scratch/data" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" dbus-run-session -- bash "$0" --inside "$repo" "$scratch"
 exit
fi
repo=$2
scratch=$3
export GSETTINGS_BACKEND=memory MUTTER_DEBUG_DUMMY_MODE_SPECS=1280x720
export WAYLAND_DISPLAY=clipboard-phase4-test GDK_BACKEND=wayland GTK_USE_PORTAL=0 GIO_USE_VFS=local
gnome-shell --headless --wayland --virtual-monitor=1280x720 --wayland-display="$WAYLAND_DISPLAY" >"$repo/build/phase4-shell.log" 2>&1 &
shell_pid=$!
trap 'kill "$shell_pid" 2>/dev/null || true; wait "$shell_pid" 2>/dev/null || true' EXIT
for ((i=0; i<100; i++)); do
 enabled=$(gdbus call --session --dest org.gnome.Shell --object-path /org/gnome/Shell --method org.gnome.Shell.Extensions.EnableExtension clipboard-manager@local 2>/dev/null || true)
 if [[ $enabled == '(true,)' ]]; then break; fi
 kill -0 "$shell_pid" || { cat "$repo/build/phase4-shell.log"; exit 1; }
 sleep .2
done
[[ $enabled == '(true,)' ]] || { echo 'Extension did not enable' >&2; exit 1; }
timeout 40s gjs -m "$repo/tests/phase4-session.js" "$repo/build/clipboard-picker"
gnome-extensions enable clipboard-manager@local
timeout 25s /usr/bin/python3 "$repo/tests/phase4-controls.py" "$repo/build/clipboard-picker" "$XDG_DATA_HOME/clipboard-manager/history.sqlite3"
mkdir -p "$scratch/error-data/clipboard-manager"
sqlite3 "$scratch/error-data/clipboard-manager/history.sqlite3" 'PRAGMA user_version = 42'
error_state=$(XDG_DATA_HOME="$scratch/error-data" timeout 10s "$repo/build/clipboard-picker" --smoke)
[[ $error_state == *'state="History unavailable"'* ]] || { echo 'Picker did not show storage-error state' >&2; exit 1; }
echo 'PASS storage-error state'
