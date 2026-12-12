#!/bin/bash
set -euo pipefail
# Use a disposable data/config tree and a private D-Bus session.
repo=$(cd -- "$(dirname -- "$0")/.." && pwd)
if [[ ${1:-} != --inside ]]; then
    [[ -x "$repo/build/phase1-picker" ]] || { echo "Run make build first." >&2; exit 1; }
    scratch=$(mktemp -d)
    trap 'rm -rf -- "$scratch"' EXIT
    mkdir -p "$scratch/data/gnome-shell/extensions" "$scratch/config" "$scratch/cache"
    cp -r "$repo/extension/clipboard-manager-phase1@local" "$scratch/data/gnome-shell/extensions/"
    XDG_DATA_HOME="$scratch/data" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
        dbus-run-session -- bash "$0" --inside "$repo"
    exit
fi
repo=$2
export GSETTINGS_BACKEND=memory
export MUTTER_DEBUG_DUMMY_MODE_SPECS=1280x720
export WAYLAND_DISPLAY=clipboard-phase1-test
# The standard user mode permits user extensions; enable through D-Bus below.
gnome-shell --headless --wayland --virtual-monitor=1280x720 --wayland-display="$WAYLAND_DISPLAY" >"$repo/build/phase1-shell.log" 2>&1 &
shell_pid=$!
trap 'kill "$shell_pid" 2>/dev/null || true; wait "$shell_pid" 2>/dev/null || true' EXIT
for ((i=0; i<100; i++)); do
    enabled=$(gdbus call --session --dest org.gnome.Shell --object-path /org/gnome/Shell --method org.gnome.Shell.Extensions.EnableExtension clipboard-manager-phase1@local 2>/dev/null || true)
    if [[ $enabled == '(true,)' ]]; then
        break
    fi
    kill -0 "$shell_pid" || { cat "$repo/build/phase1-shell.log"; exit 1; }
    sleep .2
done
gdbus call --session --dest org.gnome.Shell --object-path /org/gnome/Shell --method org.gnome.Shell.Extensions.GetExtensionInfo clipboard-manager-phase1@local
export GDK_BACKEND=wayland
export GTK_USE_PORTAL=0
export GIO_USE_VFS=local
# Run bounded tests; a failure cannot leave the nested compositor alive.
timeout 40s gjs -m "$repo/tests/session.js" "$repo/build/phase1-picker"
