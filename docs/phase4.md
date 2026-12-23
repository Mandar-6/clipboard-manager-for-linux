# Phase 4: history picker

The GTK4/libadwaita picker is `cmd/clipboard-picker`. It opens on demand and exits when its window closes. The Phase 3 extension owns clipboard restoration, so selected text remains available for manual paste after the picker process exits.

## Build and run

```sh
make picker
./build/clipboard-picker
```

Run this in a GNOME 50 Wayland session with the Phase 2 service and Phase 3 extension available. The picker reads the database at `$XDG_DATA_HOME/clipboard-manager/history.sqlite3`, or `~/.local/share/clipboard-manager/history.sqlite3` when XDG_DATA_HOME is unset. It opens the database read-only and does not create or migrate it. The service creates the database when it starts. Per-user installation and shortcut setup are Phase 5 tasks.

When installing the production extension for the first time with `gnome-extensions install --force build/clipboard-manager@local.shell-extension.zip`, **log out of the GNOME desktop and sign back in** before running `gnome-extensions enable clipboard-manager@local`. Reopening a terminal does not restart GNOME Shell. The files can be present under `~/.local/share/gnome-shell/extensions/clipboard-manager@local` while the still-running Shell reports that the extension does not exist.

## Controls

- Type to search. Results are ordered newest first; only the newest 50 matches and the first 160 Unicode characters of each item are loaded for display.
- Up/Down changes selection while search stays focused. Enter or a mouse click restores the selected item and closes the picker only after the extension confirms success.
- Escape closes the picker. A failed restoration keeps it open and reports the problem.
- Pause/Resume recording calls the extension over session D-Bus. The pause state belongs to the current extension session; it is reset if the extension restarts.
- Clear history asks for confirmation, then calls the service. The picker never writes SQLite directly.

The picker shows distinct states for empty history, no search matches, database errors, and an unavailable clipboard extension. If the database does not exist yet, it shows an empty-history state; a later search retries opening the database.

## Verification

```sh
make test
make integration-picker
```

Reader tests verify read-only opening, bounded previews, exact Unicode and multiline text retrieval, literal search escaping, missing database behavior, and schema rejection. The integration test uses a disposable headless GNOME session, private D-Bus, and synthetic text. It verifies empty history, no search matches, storage errors, mapped window and search focus within that window, pause/resume, confirmed clear history, repeated invocation, exact restoration and manual paste after process exit, and that a missing extension leaves the picker open. It also checks that closing the picker leaves no process. The control checks use GTK's accessibility actions through system Python (`/usr/bin/python3` with Atspi GI). The test does not install into the regular desktop or read its clipboard.

Physical keyboard and mouse interaction still need an interactive desktop check. The headless compositor did not reliably deliver synthetic keyboard input to the picker. See [Track.md](../Track.md) for the acceptance status.

For that check, copy two non-sensitive phrases in other apps, open the picker, type part of one phrase, move with Up/Down, press Enter, and paste into an editor after the picker closes. Reopen it, choose a row with the mouse, paste again, then reopen and press Escape. Check that each close leaves no `clipboard-picker` process. These steps use the regular desktop and should be recorded in Track.md only after they have actually been performed.
