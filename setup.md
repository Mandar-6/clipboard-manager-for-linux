# Setup: Ubuntu GNOME Wayland

This guide installs the app for your user on Ubuntu 26.04 with GNOME 50. Run it from a GNOME Wayland session. No SQLite server or database credentials are needed.

The setup command checks for Go, make, a C compiler, pkg-config, GTK4, libadwaita, SQLite, and GObject Introspection development files. If Ubuntu packages are missing, it runs `sudo apt-get install` for only those packages and may ask for your password. `sqlite3` is optional for the diagnostic query below.

## 1. First-time setup

Open a terminal in your GNOME desktop session:

```sh
cd ~/Desktop/MyRepos/clipboard-manager-for-linux
./setup.sh
```

This builds the service and picker, installs both under `~/.local/bin`, installs D-Bus activation and a GNOME application launcher under your XDG data directory, copies the extension, enables it for the next GNOME login, and checks that the service responds. Existing history and other GNOME extensions are preserved. The installer itself runs as your user; only missing Ubuntu packages require `sudo`. gotk4 may print non-fatal CGo `free` warnings.

For later source changes, run `make update`. To inspect installed files, run `make install-status`. Both commands replace the installed binaries and extension. Log out and back in after a new extension install or JavaScript update so GNOME Shell reloads it.

**Save your work, log out of the GNOME desktop from its system menu, then sign back in.** A new terminal or screen lock does not reload a newly installed Shell extension.

## 2. Open it

After signing back in, open **Clipboard Manager** from Applications. You can also assign a keyboard shortcut. The setup command enables the extension for the new session, so there is no separate enable command. To check its state if something seems wrong, run:

```sh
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

The extension should show as enabled. `GetStatus` returns a count, pause flag, and state; `Ping` returns `('ready',)`. If the extension is disabled, run `gnome-extensions enable clipboard-manager@local`. The service creates `~/.local/share/clipboard-manager/history.sqlite3` on startup. Its directory has mode `0700` and the database file `0600`.

## 3. Daily use

The enabled extension captures new text copies automatically, and D-Bus starts the history service when needed. To open the manager, run **only** the picker:

```sh
"$HOME/.local/bin/clipboard-picker"
```

Type to search, use Up/Down and Enter or click a row, then paste manually into another app. Escape closes the picker. The header provides Pause/Resume recording and confirmed Clear history.

The installer adds a **Clipboard Manager** application launcher. To use a key combination, open **Settings → Keyboard → View and Customize Shortcuts → Custom Shortcuts**, add a shortcut named `Clipboard Manager`, set its command to the absolute path of `~/.local/bin/clipboard-picker` (for this laptop, `/home/mandar/.local/bin/clipboard-picker`), and choose an unused key combination. Shortcut assignment is manual so the installer does not overwrite your existing GNOME bindings. An existing shortcut such as Super+C keeps working. You do not need to run the SQLite command each time.

## 4. Optional SQLite check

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

## 5. Uninstall

From the repository, run `make uninstall` to remove the installed binaries, D-Bus activation file, launcher, and extension. Your SQLite history stays on disk. To remove history too, run `python3 scripts/manage-install.py uninstall --delete-history`; this permanently deletes the database and its SQLite sidecar files. Log out and back in after removal to unload cached Shell extension code.

History is plain text on disk. Password-manager hints are skipped when present, but not every application marks sensitive text; pause recording before copying something you do not want saved. The service creates the history directory with mode `0700` and the database with mode `0600`. The history database is a local SQLite file, and its count command is only diagnostic.
