# Clipboard Manager for GNOME Wayland

A lightweight, keyboard-friendly clipboard history tool for GNOME on Wayland.

For build, installation, SQLite checks, and first use, follow [setup.md](setup.md).
For daily use, launch `~/.local/bin/clipboard-picker` or assign it a GNOME custom keyboard shortcut; the SQLite command in the setup guide is only a diagnostic check.

> **Status:** Phases 1 and 2 complete. Phase 3 capture and the Phase 4 picker pass isolated integration tests. Real desktop lock and picker interaction checks remain pending. See [Track.md](Track.md) for tasks, acceptance gates, decisions, and the change log.

## Goal

Keep recent copied text available through a fast picker while using little memory when the picker is closed. The first release targets Ubuntu 26.04 with GNOME 50 on Wayland and is intended for local use.

## Planned features

- Automatically capture plain-text clipboard changes.
- Search a bounded history that persists across reboots.
- Select an item with the keyboard or mouse to copy it back to the clipboard.
- Clear saved history and pause recording.
- Skip clipboard content marked sensitive by password managers.

The first release will require a manual paste after choosing an item. Images, file copies, and automatic paste are not part of the initial release.

## Planned architecture

- **GNOME Shell extension (GJS):** Detect clipboard changes on Wayland and send text to the background service over the session D-Bus.
- **Go service:** Store and search history in SQLite without loading GTK while idle.
- **GTK4 picker (gotk4 and libadwaita):** Open on demand, show matching items, and ask the extension to place a selected item on the clipboard.

History is planned to be limited to 500 items, 256 KiB per item, and 20 MiB of retained UTF-8 text. SQLite metadata and journal files add disk overhead. The service will be the only database writer; the picker will read history and send mutation requests over D-Bus.

Clipboard reads will be asynchronous, bounded by size, and timed out to protect Shell responsiveness. History will be stored locally with user-only permissions. Password-manager hints cannot identify every secret, so a pause-recording control is planned. Performance claims will be based on measurements during implementation.

## Development phases

1. Set up the toolchain and verify GTK, GNOME Shell clipboard capture, and restoration after the picker exits.
2. Build and test the Go history service and SQLite storage.
3. Add clipboard capture through the GNOME Shell extension.
4. Build the searchable GTK picker and clipboard restore flow.
5. Add per-user installation, recovery checks, and memory measurements.

Phases 1 and 2 are **complete**. Phase 3 is **implemented with a real desktop lock check pending**. Phase 4 is **implemented with interactive picker checks pending**. Phase 5 is **not started**. Every implementation change must update [Track.md](Track.md) with its phase, verification, and remaining work; this README will track supported behavior and setup instructions.

## Phase 1 development

See [docs/phase1.md](docs/phase1.md) for dependency installation, build commands, isolated GNOME tests, desktop testing, and memory measurements. The prototype extension retains one text item in memory; it does not store history on disk.

## Phase 1 results

- Native Go/GTK4/libadwaita build and extension packaging passed.
- Three policy tests and six isolated GNOME integration scenarios passed, including paste after the picker exits and extension disable/re-enable.
- Three desktop launches mapped in 684 ms, 220 ms, and 248 ms. Each received focus and exited cleanly.
- Sampled peak PSS was approximately 97–102 MiB while the window was open. No picker process remains after closing; history-service and incremental Shell memory are not measured yet.
- The first binding build took approximately 15 minutes; a cached rebuild took 0.12 seconds. Generated CGo wrappers currently emit non-fatal compiler warnings about `free`.

These are prototype measurements on the development laptop. See [measurement details](docs/phase1.md#measurements) and [raw results](docs/phase1-metrics.json) for methodology and limitations. They do not measure the Phase 4 picker.

## Phase 2 service

The Go service stores exact text in SQLite under `$XDG_DATA_HOME/clipboard-manager/history.sqlite3` (default `~/.local/share/clipboard-manager/history.sqlite3`). It moves exact duplicates to the top and evicts oldest entries to enforce the documented limits. It rejects empty, invalid, NUL-containing, and oversized text. Search is bounded to 100 results and uses SQLite substring matching; Unicode case folding is not included.

Build with `make service`; run storage tests with `make test` and the private D-Bus activation/recovery test with `make integration-service`. See [docs/phase2.md](docs/phase2.md) for the D-Bus contract and storage details. A repeatable per-user installer is planned for Phase 5. The production extension connection is implemented in Phase 3. A complete Phase 1 + Phase 2 verification run passed on 2026-12-22: the full Go suite, JavaScript policy and syntax checks, and both isolated integration scripts.

## Phase 3 capture

The production GNOME 50 extension detects plain-text clipboard changes and sends accepted content to the local Go service. It supports pause/resume, skips password-manager sensitivity hints and oversized content, cancels stale work, and avoids recapturing text restored through its D-Bus interface. Native Wayland, XWayland, service-outage, and simulated lock-mode handling passed in isolated GNOME tests. A real desktop lock/unlock check remains pending. See [docs/phase3.md](docs/phase3.md) for the interface, tests, and limitations.

## Phase 4 picker

Build the on-demand GTK4/libadwaita picker with `make picker`, then run `./build/clipboard-picker` from a GNOME Wayland session with the history service and production extension available. Search is focused when the window opens. Up/Down selects a result, Enter or a mouse click copies it back through the extension, and Escape closes the window. Pause/Resume and confirmed Clear history controls are in the header. The picker reads SQLite without write access, loads bounded previews, and fetches full text only on selection. It stays open if restoration fails.

After first installing the production extension from its zip, log out of the **GNOME desktop** and sign back in before enabling it. Opening a new terminal does not reload GNOME Shell; otherwise `gnome-extensions` may say the installed extension does not exist. The Phase 4 setup details are in [docs/phase4.md](docs/phase4.md).

`make integration-picker` passes in a disposable GNOME session for empty and populated history, no search matches, storage errors, search focus, pause/resume, confirmed clear, repeated invocation, exact Unicode and multiline restoration, manual paste after picker exit, missing-extension behavior, and process exit. Physical keyboard and mouse interaction on the regular desktop remain pending. See [docs/phase4.md](docs/phase4.md) for controls, setup, and verification.
