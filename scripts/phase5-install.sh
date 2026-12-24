#!/bin/bash
set -euo pipefail
repo=$(cd -- "$(dirname -- "$0")/.." && pwd)
if [[ ${1:-} != --first && ${1:-} != --second ]]; then
 scratch=$(mktemp -d)
 trap 'rm -rf -- "$scratch"' EXIT
 mkdir -p "$scratch/home" "$scratch/data" "$scratch/config" "$scratch/cache"
 export GOCACHE GOMODCACHE
 GOCACHE=$(go env GOCACHE)
 GOMODCACHE=$(go env GOMODCACHE)
 for phase in --first --second; do
  HOME="$scratch/home" XDG_DATA_HOME="$scratch/data" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
   XDG_SESSION_TYPE=wayland XDG_CURRENT_DESKTOP=GNOME \
   dbus-run-session -- bash "$0" "$phase" "$repo" "$scratch"
 done
 exit
fi
repo=$2
scratch=$3
cd "$repo"
database="$scratch/data/clipboard-manager/history.sqlite3"
service="$scratch/home/.local/bin/clipboard-service"
picker="$scratch/home/.local/bin/clipboard-picker"
activation="$scratch/data/dbus-1/services/org.clipboardmanager.Service.service"
extension="$scratch/data/gnome-shell/extensions/clipboard-manager@local"
launcher="$scratch/data/applications/org.clipboardmanager.Picker.desktop"
ping() {
 gdbus call --session --dest org.clipboardmanager.Service --object-path /org/clipboardmanager/Service --method org.clipboardmanager.Service.Ping
}
if [[ $1 == --first ]]; then
 gsettings set org.gnome.shell enabled-extensions "['other@example']"
 gsettings set org.gnome.shell disabled-extensions "['clipboard-manager@local']"
 ./setup.sh
 [[ $(gsettings get org.gnome.shell enabled-extensions) == *'other@example'* ]]
 [[ $(gsettings get org.gnome.shell enabled-extensions) == *'clipboard-manager@local'* ]]
 [[ $(gsettings get org.gnome.shell disabled-extensions) != *'clipboard-manager@local'* ]]
 [[ -x $service && -x $picker && -f $activation && -f $extension/extension.js && -f $launcher ]]
 [[ $(stat -c %a "$service") == 755 && $(stat -c %a "$activation") == 644 ]]
 [[ $(ping) == "('ready',)" ]]
 gdbus call --session --dest org.clipboardmanager.Service --object-path /org/clipboardmanager/Service --method org.clipboardmanager.Service.AddText 'phase5 synthetic persistence'
 [[ $(sqlite3 "$database" 'SELECT count(*) FROM entries') == 1 ]]
 ./setup.sh
 [[ $(gsettings get org.gnome.shell enabled-extensions) == "['other@example', 'clipboard-manager@local']" ]]
 make update
 [[ $(sqlite3 "$database" 'SELECT count(*) FROM entries') == 1 ]]
 [[ $(ping) == "('ready',)" ]]
 pid=$(gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus --method org.freedesktop.DBus.GetConnectionUnixProcessID org.clipboardmanager.Service | sed -n 's/.*uint32 \([0-9]*\).*/\1/p')
 [[ -n $pid && $(readlink "/proc/$pid/exe") == "$service" ]]
 kill -KILL "$pid"
 for ((i=0; i<50; i++)); do
  if [[ $(ping 2>/dev/null || true) == "('ready',)" ]]; then break; fi
  sleep .1
 done
 [[ $(ping) == "('ready',)" ]]
 [[ $(sqlite3 "$database" 'SELECT count(*) FROM entries') == 1 ]]
 echo 'PASS repeated install, update, service crash recovery, and private database persistence'
else
 [[ $(gsettings get org.gnome.shell enabled-extensions) == *'clipboard-manager@local'* ]]
 [[ $(gsettings get org.gnome.shell enabled-extensions) == *'other@example'* ]]
 export MUTTER_DEBUG_DUMMY_MODE_SPECS=1280x720 WAYLAND_DISPLAY=clipboard-setup-test
 gnome-shell --headless --wayland --virtual-monitor=1280x720 --wayland-display="$WAYLAND_DISPLAY" > "$scratch/setup-shell.log" 2>&1 &
 shell_pid=$!
 trap 'kill "$shell_pid" 2>/dev/null || true; wait "$shell_pid" 2>/dev/null || true' EXIT
 extension_ready=false
 for ((i=0; i<100; i++)); do
  info=$(gnome-extensions info clipboard-manager@local 2>/dev/null || true)
  if [[ $info == *'State: ACTIVE'* ]]; then extension_ready=true; break; fi
  kill -0 "$shell_pid" || { cat "$scratch/setup-shell.log"; exit 1; }
  sleep .2
 done
 [[ $extension_ready == true ]] || { echo 'Extension did not activate after fresh GNOME login' >&2; cat "$scratch/setup-shell.log"; exit 1; }
 echo 'PASS extension automatically active in fresh GNOME session'
 [[ $(ping) == "('ready',)" ]]
 [[ $(sqlite3 "$database" 'SELECT count(*) FROM entries') == 1 ]]
 echo 'PASS fresh session activation and retained history'
 make uninstall
 [[ ! -e $service && ! -e $picker && ! -e $activation && ! -e $extension && ! -e $launcher && -f $database ]]
 echo 'PASS uninstall preserves history by default'
 make install
 [[ $(sqlite3 "$database" 'SELECT count(*) FROM entries') == 1 ]]
 python3 scripts/manage-install.py uninstall --delete-history
 [[ ! -e $database && ! -e $service && ! -e $activation && ! -e $extension ]]
 echo 'PASS explicit history deletion'
fi
