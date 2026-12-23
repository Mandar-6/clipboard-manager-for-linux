# Manual setup: Ubuntu GNOME Wayland

This guide runs the current development build on Ubuntu 26.04 with GNOME 50. Phase 5 will add a repeatable installer. The development dependencies are already present on the development laptop; no SQLite server or database credentials are needed.

## 1. Build

Open a terminal in your GNOME desktop session:

```sh
cd ~/Desktop/MyRepos/clipboard-manager-for-linux
make service picker extension-prod
```

This creates `build/clipboard-service`, `build/clipboard-picker`, and `build/clipboard-manager@local.shell-extension.zip`. gotk4 may print non-fatal CGo `free` warnings.

## 2. Install for your user

```sh
install -Dm755 build/clipboard-service "$HOME/.local/bin/clipboard-service"
install -Dm755 build/clipboard-picker "$HOME/.local/bin/clipboard-picker"
mkdir -p "$HOME/.local/share/dbus-1/services"
sed "s|@SERVICE_EXEC@|$HOME/.local/bin/clipboard-service|" \
  data/org.clipboardmanager.Service.service.in \
  > "$HOME/.local/share/dbus-1/services/org.clipboardmanager.Service.service"
gnome-extensions install --force --print-uuid \
  build/clipboard-manager@local.shell-extension.zip
```

The last command should print `clipboard-manager@local`. These paths match the development laptop, where `XDG_DATA_HOME` is unset. If you set that variable, install the D-Bus file under `$XDG_DATA_HOME/dbus-1/services`. Run these commands as your normal user, without `sudo`.

**Save your work, log out of the GNOME desktop from its system menu, then sign back in.** A new terminal or a screen lock does not restart GNOME Shell. The newly installed extension may remain invisible until this full logout and login.

## 3. Enable and verify

After signing back in, run:

```sh
gnome-extensions enable clipboard-manager@local
gnome-extensions info clipboard-manager@local
gdbus call --session \
  --dest org.gnome.Shell.Extensions.ClipboardManager \
  --object-path /org/gnome/Shell/Extensions/ClipboardManager \
  --method org.gnome.Shell.Extensions.ClipboardManager.GetStatus
gdbus call --session \
  --dest org.clipboardmanager.Service \
  --object-path /org/clipboardmanager/Service \
  --method org.clipboardmanager.Service.Ping
```

The extension should show as enabled. `GetStatus` returns a count, pause flag, and state; `Ping` returns `('ready',)`. The service creates `~/.local/share/clipboard-manager/history.sqlite3` on startup. Its directory has mode `0700` and the database file `0600`.

## 4. Daily use

The enabled extension captures new text copies automatically, and D-Bus starts the history service when needed. To open the manager, run **only** the picker:

```sh
"$HOME/.local/bin/clipboard-picker"
```

Type to search, use Up/Down and Enter or click a row, then paste manually into another app. Escape closes the picker. The header provides Pause/Resume recording and confirmed Clear history.

To avoid typing the picker command each time, open **Settings → Keyboard → View and Customize Shortcuts → Custom Shortcuts**, add a shortcut named `Clipboard Manager`, and set its command to `/home/mandar/.local/bin/clipboard-picker`. Choose an unused key combination. GNOME will then launch the picker when you press that combination. A desktop launcher and automatic shortcut setup belong to Phase 5.

## 5. Optional SQLite check

The following command is for checking the number of saved items; it is **not required** to open or use the picker. Copy a non-sensitive phrase first if you want to verify capture:

```sh
sqlite3 -readonly "$HOME/.local/share/clipboard-manager/history.sqlite3" \
  'SELECT count(*) FROM entries;'
```

SQLite is an embedded file database: there is no host, port, username, or password. The service writes it; the picker reads it. To inspect the schema without printing clipboard text, run `sqlite3 -readonly "$HOME/.local/share/clipboard-manager/history.sqlite3"`, then `.tables`, `.schema entries`, and `.quit`. If `XDG_DATA_HOME` is set, use `$XDG_DATA_HOME/clipboard-manager/history.sqlite3` instead.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| `Extension “clipboard-manager@local” does not exist` | Confirm the files exist under `~/.local/share/gnome-shell/extensions/clipboard-manager@local`, then fully log out of GNOME and sign back in. |
| Picker says `Extension unavailable` | Run `gnome-extensions info clipboard-manager@local` and `GetStatus` above; enable the extension. |
| Picker says `No history yet` | Copy new text after enabling the extension. Check `Ping` and the SQLite item count. |
| `Ping` fails | Check the D-Bus `.service` file and that its `Exec=` path points to the installed executable. |
| Terminal prints Vulkan `INFO` messages | These graphics diagnostics did not stop startup if the picker window opened. |

History is plain text on disk. Password-manager hints are skipped when present, but not every application marks sensitive text; pause recording before copying something you do not want saved. Source changes require rebuilding and reinstalling the binaries. Extension JavaScript changes require repackaging, reinstalling, and a new GNOME login.
