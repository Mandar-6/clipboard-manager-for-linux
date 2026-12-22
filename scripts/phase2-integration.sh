#!/bin/bash
set -euo pipefail
repo=$(cd -- "$(dirname -- "$0")/.." && pwd)
if [[ ${1:-} != --inside ]]; then
 scratch=$(mktemp -d)
 trap 'rm -rf -- "$scratch"' EXIT
 mkdir -p "$scratch/dbus-1/services"
 sed "s|@SERVICE_EXEC@|$repo/build/clipboard-service|" "$repo/data/org.clipboardmanager.Service.service.in" > "$scratch/dbus-1/services/org.clipboardmanager.Service.service"
 XDG_DATA_HOME="$scratch" dbus-run-session -- bash "$0" --inside "$repo" "$scratch"
 exit
fi
repo=$2
scratch=$3
call(){ gdbus call --session --dest org.clipboardmanager.Service --object-path /org/clipboardmanager/Service --method "org.clipboardmanager.Service.$1" "${@:2}"; }
[[ $(call Ping) == *ready* ]]
call AddText 'phase2 synthetic text' >/dev/null
[[ -f "$scratch/clipboard-manager/history.sqlite3" ]]
[[ $(stat -c %a "$scratch/clipboard-manager/history.sqlite3") == 600 ]]
[[ $(stat -c %a "$scratch/clipboard-manager") == 700 ]]
[[ $(sqlite3 "$scratch/clipboard-manager/history.sqlite3" 'SELECT text FROM entries') == 'phase2 synthetic text' ]]
pid=$(pgrep -u "$USER" -f "^$repo/build/clipboard-service$" | head -1)
[[ -n $pid ]]
if grep -qiE 'libgtk|libadwaita' "/proc/$pid/maps"; then echo 'GTK loaded by service' >&2; exit 1; fi
kill "$pid"
for i in {1..40}; do if ! kill -0 "$pid" 2>/dev/null; then break; fi; sleep .1; done
[[ $(call Ping) == *ready* ]]
call Clear >/dev/null
[[ $(sqlite3 "$scratch/clipboard-manager/history.sqlite3" 'SELECT count(*) FROM entries') == 0 ]]
echo 'PASS D-Bus activation, permissions, add, GTK-free process, restart and clear'
