#!/bin/bash
# Disposable GNOME session and synthetic history. Does not touch the user's clipboard.
set -euo pipefail
repo=$(cd -- "$(dirname -- "$0")/.." && pwd)
if [[ ${1:-} != --inside ]]; then
 make -C "$repo" service picker >/dev/null
 scratch=$(mktemp -d)
 trap 'rm -rf -- "$scratch"' EXIT
 mkdir -p "$scratch/data/gnome-shell/extensions" "$scratch/data/dbus-1/services" "$scratch/config" "$scratch/cache"
 cp -r "$repo/extension/clipboard-manager@local" "$scratch/data/gnome-shell/extensions/"
 sed "s|@SERVICE_EXEC@|$repo/build/clipboard-service|" "$repo/data/org.clipboardmanager.Service.service.in" > "$scratch/data/dbus-1/services/org.clipboardmanager.Service.service"
 XDG_DATA_HOME="$scratch/data" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
  dbus-run-session -- bash "$0" --inside "$repo" "$scratch" 2>"$scratch/session.log"
 exit
fi
repo=$2
scratch=$3
export GSETTINGS_BACKEND=memory MUTTER_DEBUG_DUMMY_MODE_SPECS=1280x720
export WAYLAND_DISPLAY=clipboard-phase5-test GDK_BACKEND=wayland GTK_USE_PORTAL=0 GIO_USE_VFS=local
metrics="$repo/docs/phase5-metrics.json"
gnome-shell --headless --wayland --virtual-monitor=1280x720 --wayland-display="$WAYLAND_DISPLAY" >"$scratch/shell.log" 2>&1 &
shell_pid=$!
trap 'kill "$shell_pid" 2>/dev/null || true; wait "$shell_pid" 2>/dev/null || true' EXIT
for ((i=0; i<100; i++)); do
 gdbus call --session --dest org.gnome.Shell --object-path /org/gnome/Shell --method org.gnome.Shell.Eval '1+1' >/dev/null 2>&1 && break
 kill -0 "$shell_pid"
 sleep .2
done
sleep 2
python3 "$repo/scripts/phase5-metrics.py" sample "$shell_pid" > "$scratch/shell-before.json"
enabled=$(gdbus call --session --dest org.gnome.Shell --object-path /org/gnome/Shell --method org.gnome.Shell.Extensions.EnableExtension clipboard-manager@local)
[[ $enabled == '(true,)' ]]
sleep 2
python3 "$repo/scripts/phase5-metrics.py" sample "$shell_pid" > "$scratch/shell-after.json"
gdbus call --session --dest org.clipboardmanager.Service --object-path /org/clipboardmanager/Service --method org.clipboardmanager.Service.Ping >/dev/null
for ((i=0; i<100; i++)); do
 gdbus call --session --dest org.clipboardmanager.Service --object-path /org/clipboardmanager/Service --method org.clipboardmanager.Service.AddText "phase5 synthetic searchable item $i" >/dev/null
done
service_pid=$(gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus --method org.freedesktop.DBus.GetConnectionUnixProcessID org.clipboardmanager.Service | sed -n 's/.*uint32 \([0-9]*\).*/\1/p')
sleep 1
python3 "$repo/scripts/phase5-metrics.py" sample "$service_pid" > "$scratch/service.json"
for ((i=0; i<5; i++)); do
 CLIPBOARD_PICKER_SMOKE_QUERY=searchable timeout 15s "$repo/build/clipboard-picker" --smoke >> "$scratch/picker.txt"
done
python3 "$repo/scripts/phase5-metrics.py" summarize "$scratch" "$metrics" "$shell_pid" "$service_pid"
cat "$metrics"
