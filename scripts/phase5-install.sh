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
 make install
 [[ -x $service && -x $picker && -f $activation && -f $extension/extension.js && -f $launcher ]]
 [[ $(stat -c %a "$service") == 755 && $(stat -c %a "$activation") == 644 ]]
 [[ $(ping) == "('ready',)" ]]
 gdbus call --session --dest org.clipboardmanager.Service --object-path /org/clipboardmanager/Service --method org.clipboardmanager.Service.AddText 'phase5 synthetic persistence'
 [[ $(sqlite3 "$database" 'SELECT count(*) FROM entries') == 1 ]]
 make install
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
