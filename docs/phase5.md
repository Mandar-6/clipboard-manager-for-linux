# Phase 5: per-user setup and measurements

## Install and recovery

`./setup.sh` is the first-run entry point. It checks the GNOME Wayland session and build dependencies, installs missing Ubuntu packages through sudo when needed, calls the per-user installer, adds the extension to GNOME's enabled list while preserving unrelated entries, and verifies D-Bus service activation. A full GNOME logout/login loads the extension. `make update` repeats the program installation. `make uninstall` removes program files while retaining SQLite history. `python3 scripts/manage-install.py uninstall --delete-history` explicitly removes the history database and SQLite sidecar files. See [setup.md](../setup.md) for first use, shortcut assignment, and troubleshooting.

The installer replaces binaries atomically, stops the installed service before replacement, validates the extension target, and does not edit GNOME keyboard bindings. A full GNOME logout/login loads new extension files. The service is activated by D-Bus when needed; the picker is launched on demand. There is no SQLite account or password.

Run `make integration-install` to use temporary HOME/XDG directories and two private D-Bus sessions. It checks install and file permissions, activation, repeated setup/update, preservation of another enabled extension, service termination and reactivation, persistence in a fresh session, automatic extension activation in a new headless GNOME session, uninstall retention, and explicit history deletion. It never uses the regular user database. This passed on 2026-12-23. The user reported that the extension loaded after logout/login and that, after a full laptop restart, Super+C opened the manager and a selected saved record pasted successfully. The reboot result was reported by the user rather than automated.

## Measurements

Run `make measure-phase5`. It starts a disposable headless GNOME Wayland session, enables the extension, stores 100 synthetic text entries through the service, then opens and closes the picker five times with a search query. It reads `/proc/*/smaps_rollup` snapshots and the SQLite file sizes. Raw numbers are in [phase5-metrics.json](phase5-metrics.json).

| Metric | Result |
| --- | ---: |
| Service idle after 100 entries | 13,024 KiB RSS; 11,109 KiB PSS |
| Shell change after extension enable | +264 KiB RSS; +946 KiB PSS |
| Picker mapping, five launches | 215, 150, 142, 187, 198 ms |
| First populated search, five launches | 414, 0, 0, 0, 33 ms |
| SQLite database + WAL + SHM | 1,730,216 bytes |
| Picker processes remaining after five closes | 0 |

These are one-off snapshots on the development laptop, not a long-term steady-state benchmark. Shell incremental memory can move due to unrelated GNOME activity. Search timing is measured from the picker query dispatch until results reach the UI thread; a zero means below the 1 ms timer resolution. The database is in WAL mode, so the WAL and shared-memory files are included. File sizes are logical bytes, not allocated disk blocks. The picker mapping timestamp is not a GPU frame presentation or input-ready benchmark. All data was synthetic.

## Remaining regular-desktop checks

- Check physical Up/Down, Enter, Escape, and mouse selection; selection and paste after a reboot were reported by the user.
- Lock and unlock the real desktop and confirm copies made while locked are not captured, while subsequent copies are.

These require interaction with the user's regular GNOME session and are not claimed as automated passes.
