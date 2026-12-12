# Phase 1: toolchain and clipboard feasibility

This prototype contains a native Go/GTK4/libadwaita window and a GNOME 50 extension. It does not implement persistent history. The extension retains at most one accepted text item in memory, reads at most 256 KiB plus one sentinel byte, and cancels transfers after two seconds. Disabling it discards the retained item.

## Build requirements

```sh
sudo apt-get update
sudo apt-get install -y golang-go build-essential pkg-config libgtk-4-dev libadwaita-1-dev libsqlite3-dev libgirepository1.0-dev
make build
make test
make extension
```

Go modules are pinned in go.mod/go.sum. Go 1.24 or newer is required by the selected bindings. Node.js 18 or newer is used only for the small policy test suite; it is not an application dependency. The first build of generated GTK bindings can take several minutes. GTK and libadwaita remain native shared-library dependencies.

## Run the isolated integration test

```sh
bash scripts/phase1-session.sh
```

Run from a graphical GNOME session with access to the render device. The script starts a separate headless GNOME compositor and private D-Bus session, using a temporary extension/configuration directory. It removes the temporary directory and stops the compositor on exit. It does not install or enable the extension in your regular desktop. Diagnostics are written under build/.

The fixture uses synthetic text only. It checks Unicode/whitespace preservation, bounded oversized-content rejection, sensitive MIME skipping, restoration without recapture, paste into a GTK entry after the Go picker process exits, and extension disable/re-enable cleanup.

## Try the prototype on the desktop

```sh
gnome-extensions install --force build/clipboard-manager-phase1@local.shell-extension.zip
```

For a newly installed extension, log out and back in if GNOME does not discover it immediately, then run:

```sh
gnome-extensions enable clipboard-manager-phase1@local
./build/phase1-picker
```

Copy non-sensitive text before opening the window. Choose “Restore latest captured text and close”, then paste into an editor. Alternatively, “Copy test text and close” writes a fixed synthetic string through the extension. An unavailable extension leaves the picker open with an error message.

This extension records clipboard text only in memory and does not log contents. It is a development prototype, not the daily-use application. Remove it after testing:

```sh
gnome-extensions disable clipboard-manager-phase1@local
gnome-extensions uninstall clipboard-manager-phase1@local
```

For a keyboard activation check, create a GNOME Settings custom shortcut pointing to the absolute path of build/phase1-picker. Verify that opening it focuses the window and that selecting an item leaves text pasteable after exit. No shortcut is assigned automatically.

## D-Bus prototype contract

Session bus name/interface: org.gnome.Shell.Extensions.ClipboardManagerPhase1

Object path: /org/gnome/Shell/Extensions/ClipboardManagerPhase1

- SetText(s): validates and publishes text using St.Clipboard; the Shell owns it after the caller exits.
- RestoreLatest(): publishes the last captured item; fails when none is available.
- GetStatus() → (u, u, s): returns capture count, retained UTF-8 byte count, and a diagnostic state. Does not expose clipboard content.

These are temporary Phase 1 interfaces. Phase 2 introduces the independent history service and its documented contract.

## Measurements

```sh
python3 scripts/measure-picker.py
```

The benchmark opens and closes the window three times without accessing the clipboard. It samples process RSS and PSS every 50 ms and records time from main entry to window mapping. This is not first-frame/input-ready latency, and sampled peaks are not exact high-water marks. GPU allocations and incremental Shell memory are not represented by picker PSS. No background service exists yet, so these numbers cannot establish its idle-memory budget.

## Verified results (2026-12-12)

All three policy tests and six isolated GNOME integration scenarios passed. Build and extension packaging passed. The installed toolchain and versions are recorded in Track.md.

| Run | Main-entry to window map | Sampled peak RSS | Sampled peak PSS | Focus and exit |
| --- | --- | --- | --- | --- |
| 1 | 684 ms | 118388 KiB | 101295 KiB | Active, button focused, exited |
| 2 | 220 ms | 118560 KiB | 99173 KiB | Active, button focused, exited |
| 3 | 248 ms | 120152 KiB | 103924 KiB | Active, button focused, exited |

Raw results are in [phase1-metrics.json](phase1-metrics.json). The benchmark ran on the regular desktop without reading or writing clipboard data. The extension integration checks used a disposable GNOME 50 session. The extension has not been installed into the regular desktop by this workflow.

Cold compilation took approximately 15 minutes; the cached rebuild took 0.12 seconds. The generated bindings emit CGo warnings about the declaration of `free`; build and runtime checks succeeded despite these warnings. Full history, search responsiveness, shortcut configuration, incremental Shell memory, and service idle memory belong to later phases.

## Sources used to verify APIs

- https://github.com/diamondburned/gotk4-examples
- https://pkg.go.dev/github.com/diamondburned/gotk4-adwaita/pkg/adw
- https://github.com/GNOME/mutter/blob/50.1/src/core/meta-selection.c
- https://gnome.pages.gitlab.gnome.org/gnome-shell/st/method.Clipboard.set_text.html
