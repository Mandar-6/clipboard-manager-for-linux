# Clipboard Manager — Implementation Tracker

Status: Phases 1 and 2 complete; Phase 3 real desktop lock check pending; Phase 4 remaining interactive desktop checks pending; Phase 5 installation, isolated recovery, measurement, and user-reported reboot check complete.
Last updated: 2026-12-23.

## Tracking rules

- Update this file with every implementation change: phase, behavior, affected files, verification, and blockers.
- Check off tasks only after verification. Distinguish automated results from pending manual checks.
- Update README.md when features, setup, limitations, or phase status change.
- Never include actual clipboard contents in logs or reports.

## Audit decisions

- Target Ubuntu 26.04, GNOME 50, and Wayland first; use Go, SQLite, GJS, and an on-demand GTK4/libadwaita picker.
- Phase 1 must prove capture and restoration, including paste after the picker exits.
- Keep GTK out of the background service. The service is the only SQLite writer; the picker reads history and sends mutations over D-Bus.
- Bound asynchronous clipboard transfers by size and time before buffering the full payload. Enforce limits again in the service and discard stale read completions.
- Preserve text exactly; count UTF-8 bytes without trimming whitespace. Reject invalid UTF-8 and embedded NUL content that cannot be transported as a D-Bus string.
- Limit history to 500 items, 256 KiB per item, and 20 MiB of retained text. SQLite metadata, free pages, and journal files add disk overhead and must be measured separately.
- Use WAL mode and bounded queries for concurrent reads. Start with simple search; add full-text indexing only if measurements justify it.
- Skip PRIMARY selection and known password-manager sensitivity hints. Add pause recording because hints cannot identify every secret. Store history with user-only permissions.
- Service outages must not block Shell. Bound pending work and allow subsequent calls to reactivate the service. Rapid ownership changes may prevent capture of intermediate clipboard states.
- Keep the picker open after failed restoration and report when the extension is unavailable. Suppress duplicate recapture of restored selections.
- Measure memory and latency on the target machine before publishing performance claims.

## Phase 1 — Toolchain and feasibility

Status: Complete. Verified on 2026-12-12; evidence below.

- [x] Verify local repository instructions and installed GNOME, GTK, libadwaita, Go, and SQLite versions.
- [x] Install development dependencies and pin compatible Go modules.
- [x] Build and open a minimal gotk4/libadwaita window.
- [x] Prototype bounded asynchronous clipboard capture in a GNOME 50 extension.
- [x] Prototype extension-owned clipboard restoration over session D-Bus.
- [x] Verify paste after the test picker exits, window activation/focus, and extension cleanup.
- [x] Record baseline RSS/PSS, startup measurements, and reproduction commands.

Acceptance: Native UI, capture, and restoration work on the target session. Resolve feasibility failures before building the full service.

## Phase 2 — History service

Status: Complete. Verified on 2026-12-22.

- [x] Implement a GTK-free Go service with session D-Bus activation and single-instance ownership.
- [x] Create SQLite storage with schema versioning under XDG_DATA_HOME (default ~/.local/share/clipboard-manager).
- [x] Implement exact deduplication, recency ordering, and atomic oldest-first eviction.
- [x] Enforce count, per-item, and retained-text limits.
- [x] Add bounded search and D-Bus add/clear operations; document interfaces and error responses.
- [x] Handle unavailable or corrupt storage without silently deleting history.
- [x] Test persistence, duplicates, Unicode byte boundaries, whitespace, search escaping, eviction, and clearing.
- [x] Verify D-Bus activation and recovery after a service crash.

Acceptance: Storage/service tests pass, activation works, and the background process does not load GTK.

## Phase 3 — Clipboard capture

Status: Implementation complete; isolated session-mode transition verified, real desktop lock/unlock verification pending.

- [x] Connect the production extension to the history service.
- [x] Filter selection types and MIME types; respect sensitivity hints and add pause recording.
- [x] Bound reads and pending requests; handle timeouts, stale callbacks, missing owners, and service outages.
- [x] Disconnect signals, cancel reads, and release D-Bus exports when disabled; suspend capture while locked.
- [x] Test native Wayland and XWayland apps, rapid copies, oversized text, sensitivity hints, and disable/re-enable.
- [x] Verify capture suspension and resumption across a simulated GNOME `user` → `unlock-dialog` → `user` transition in a disposable session.
- [ ] Verify lock/unlock capture suspension interactively on the regular desktop.

Acceptance: Normal copies reach history without Shell stalls or clipboard-content logs.

## Phase 4 — Picker

Status: Implemented. Isolated integration passes; interactive desktop checks pending.

- [x] Build an on-demand GTK4/libadwaita window with focused search and bounded result previews.
- [x] Keep database work off the UI thread and ignore stale search results.
- [x] Implement arrows, Enter, Escape, mouse selection, confirmed clear history, and pause recording controls.
- [x] Open SQLite read-only and route mutations through the service.
- [x] Restore selected text through the extension; close only after success and suppress duplicate recapture.
- [x] Implement empty-history, no-results, storage-error, and extension-unavailable states.
- [x] Verify Unicode, multiline text, focus, and manual paste after exit in an isolated GNOME session.
- [x] Verify no-results, pause/resume, and confirmed clear-history controls through GTK accessibility actions in an isolated session.
- [x] Verify the storage-error UI state and repeated invocation in an isolated session.
- [ ] Verify physical keyboard and mouse workflows interactively on the regular desktop.

Acceptance: Keyboard and mouse workflows pass; closing the picker leaves no resident GTK process.

## Phase 5 — Daily-use setup and measurement

Status: Complete. Isolated checks pass and the user verified launch, record selection, and paste after a full laptop restart.

- [x] Provide repeatable per-user install, update, and uninstall commands for binaries, extension, and D-Bus activation files.
- [x] Preserve history on uninstall unless deletion is explicitly requested.
- [x] Document dependencies, extension enablement, shortcut assignment, data location, privacy limitations, and troubleshooting.
- [x] Test login, reboot persistence, service crashes, extension disable/re-enable, and repeated installation.
- [x] Measure idle service RSS/PSS, incremental Shell memory, picker startup/search latency, disk usage, and repeated open/close behavior.
- [x] Publish measured results and remaining limitations here and in README.md.

The user reported that the extension worked after logout/login and, after a full laptop restart, opened the manager with Super+C, selected a saved record, and pasted it. Isolated tests cover service crash recovery, fresh-session persistence, repeated installs, and extension disable/re-enable. The restart result is user-reported; no automated reboot was performed.

Acceptance: Installation and daily-use checks pass on Ubuntu 26.04 / GNOME 50 Wayland.

## Change log

| Date | Phase | Change | Files | Verification |
| --- | --- | --- | --- | --- |
| 2026-12-12 | Planning | Audited phases; added acceptance gates, lifecycle handling, storage semantics, and tracking rules. | Track.md, README.md | Documentation review. |
| 2026-12-12 | Phase 1 | Added pinned Go/GTK prototype, bounded GJS clipboard bridge, extension package target, policy/integration tests, and benchmark tooling. Fixed fixture readiness/Wayland timing and sampler process-exit race. | cmd/, extension/, tests/, scripts/, Makefile, go.mod, go.sum, package.json, .gitignore, docs/, README.md, Track.md | Build/package passed; 3 policy tests and 6 integration scenarios passed; 3 desktop memory/focus measurements completed. |
| 2026-12-22 | Phase 2 | Added SQLite history store, bounded search, D-Bus service/activation template, storage tests, and private-session integration test. | internal/history/, cmd/clipboard-service/, data/, scripts/phase2-integration.sh, docs/phase2.md, Makefile, go.mod, go.sum, README.md, Track.md | Storage tests and isolated activation/restart test passed; service does not load GTK. |
| 2026-12-22 | Phase 3 | Added production GNOME capture extension, pause and restore D-Bus methods, isolated Wayland/XWayland/outage tests, and fixed service activation race. | extension/clipboard-manager@local/, tests/phase3-*.js, scripts/phase3-session.sh, cmd/clipboard-service/main.go, Makefile, docs/phase3.md, README.md, Track.md | Capture and outage integration passed; interactive lock/unlock pending. |
| 2026-12-22 | Phase 3 | Added isolated session-mode fixture and lock lifecycle test; confirmed clipboard copies during simulated lock are absent from SQLite and capture resumes afterward. | tests/mode-control@local/, tests/phase3-lock.js, scripts/phase3-session.sh, docs/phase3.md, README.md, Track.md | `make integration-capture` passed on GNOME 50; real desktop lock/unlock remains pending. |
| 2026-12-22 | Phase 4 | Added read-only bounded SQLite preview reader, on-demand GTK4/libadwaita picker, async search and D-Bus controls, and isolated picker integration including accessibility control checks. | internal/history/, cmd/clipboard-picker/, tests/phase4-*, scripts/phase4-session.sh, Makefile, docs/phase4.md, README.md, Track.md | Reader tests and isolated GNOME picker workflow passed; physical keyboard/mouse check pending. |
| 2026-12-22 | Phase 4 setup | Confirmed the user service activates and creates a private SQLite database. Documented that a newly installed extension remains invisible to an already-running GNOME Wayland Shell until a full desktop logout and login. | docs/phase4.md, README.md, Track.md | Live service `Ping` returned `ready`; database directory/file modes are `0700`/`0600`; Shell started before extension installation and did not list it. |
| 2026-12-22 | Phase 4 setup | Added a manual guide for build, user installation, GNOME logout/login, D-Bus and SQLite checks, first use, and troubleshooting. | setup.md, README.md, Track.md | Commands and paths reviewed against the current Makefile, service template, extension UUID, and live laptop setup. |
| 2026-12-23 | Phase 4 setup | Confirmed the production extension is available after a full GNOME logout and login. | Track.md | User reported success; live `gnome-extensions info` shows `Enabled: Yes` and `State: ACTIVE`; `GetStatus` responded and the private SQLite database contains five entries. |
| 2026-12-23 | Phase 4 setup | Clarified daily launch and optional SQLite inspection; documented a GNOME custom shortcut for the installed picker. | setup.md, README.md, Track.md | Documentation checked against the installed binary path and GNOME shortcut settings; shortcut creation remains a user action. |
| 2026-12-23 | Phase 5 | Added repeatable per-user install/update/uninstall/status, a desktop launcher, isolated lifecycle test, picker timing fields in smoke output, and disposable GNOME memory/latency measurement. | scripts/manage-install.py, scripts/phase5-install.sh, scripts/measure-phase5.sh, scripts/phase5-metrics.py, cmd/clipboard-picker/main.go, Makefile, setup.md, docs/phase5.md, docs/phase5-metrics.json, README.md, Track.md | Install lifecycle and five-launch measurement passed with synthetic history; full reboot and regular desktop controls pending. |
| 2026-12-23 | Phase 5 verification | Recorded user-reported full restart, Super+C launch, saved-record selection, and successful paste. | Track.md, README.md, docs/phase5.md | Daily-use flow worked after restart; remaining physical controls and lock behavior are tracked under Phases 3 and 4. |
| 2026-12-23 | Phase 5 setup improvement | Added one-command first-run setup with dependency checks, per-user install, GNOME enablement for the next login, and service verification; simplified setup instructions. | setup.sh, scripts/first-run.py, scripts/phase5-install.sh, scripts/manage-install.py, setup.md, README.md, Track.md, docs/phase5.md | Two isolated runs kept unrelated GNOME extension settings, a fresh headless GNOME login loaded the extension automatically, and prior install/recovery/uninstall checks passed. |

## Phase 5 evidence

- Isolated install lifecycle passed: file modes, activation, repeated install and update, service crash/restart, fresh-session history persistence, uninstall retention, and explicit history deletion. No live history was touched.
- The user confirmed the manager opened with Super+C after a full laptop restart and a selected record pasted successfully.
- With 100 synthetic entries, idle service memory measured 13,024 KiB RSS / 11,109 KiB PSS. Extension enablement changed Shell by +264 KiB RSS / +946 KiB PSS in one headless session snapshot. Five picker mappings were 215 / 150 / 142 / 187 / 198 ms; populated search dispatch-to-results was 414 / 0 / 0 / 0 / 33 ms. All picker processes exited. SQLite files were 1,730,216 bytes including WAL and SHM. See [docs/phase5.md](docs/phase5.md) and [raw metrics](docs/phase5-metrics.json).

## Phase 4 evidence

- Read-only reader tests pass for missing database, schema rejection, bounded previews, exact Unicode and multiline retrieval, and literal search escaping.
- Isolated GNOME 50 picker integration passes for empty and populated history, no-results and storage-error states, mapped window with focused search, pause/resume, confirmed clear history, repeated invocation, exact restore and manual paste after picker exit, failed restore leaving the window open, and clean process exit.
- The picker loads at most 50 short previews and fetches full text only when selected. Search and D-Bus work run outside GTK's UI thread; a generation counter drops stale results.
- AT-SPI actions verified search, pause/resume, and clear. Its synthetic keyboard events could not reliably reach the headless window. Physical keyboard and mouse checks remain pending. See [docs/phase4.md](docs/phase4.md).
- The regular desktop now loads the production extension after a full logout and login. The extension is active, its status endpoint responds, and SQLite has stored entries. This does not yet verify every physical keyboard and mouse picker workflow.

## Phase 3 evidence

- Isolated GNOME 50 integration passed: native Wayland and XWayland copies reached SQLite; pause/resume, rapid copies, oversized text, sensitive hints, restore suppression, and disable/re-enable worked.
- Isolated outage test passed: failed D-Bus activation reported `service-error` without a Shell crash or stored item.
- Phase 2 first-call activation race was fixed by exporting methods before owning the service name.
- An isolated GNOME 50 `unlock-dialog` transition disabled the capture extension; a synthetic copy during that mode was absent from SQLite, and a copy after returning to `user` mode was stored. This tests extension lifecycle without locking the regular desktop. A physical screen lock/unlock check is still pending. See [docs/phase3.md](docs/phase3.md) for commands and interface details.

## Phase 2 evidence

- Storage tests pass: persistence, exact text and duplicate ordering, invalid input, both eviction limits, search escaping, clear, permissions, and preservation of unknown/corrupt databases.
- Private-session D-Bus integration passes: activation, add, private permissions, GTK-free process, restart after termination, and clear.
- Build passes with the pinned `mattn/go-sqlite3` driver. SQLite's bundled C code emitted non-fatal compiler warnings. The focused Phase 2 suite passed. A complete verification run on 2026-12-22 also passed `go test ./...`, the three JavaScript policy tests, extension syntax check, and both isolated integration scripts.
- Service interface, storage behavior, and reproduction commands: [docs/phase2.md](docs/phase2.md).
- Production extension capture and picker integration remain in Phases 3 and 4.
- Complete Phase 1 + Phase 2 rerun on 2026-12-22 exited successfully: full Go suite, JavaScript policy and syntax checks, private D-Bus activation/restart, and headless GNOME clipboard capture/restore and lifecycle checks.

## Phase 1 evidence

- Environment: Ubuntu 26.04.1, GNOME Shell 50.1, GJS 1.88.0, Go 1.26.8, GTK 4.22.4, libadwaita 1.9.1, SQLite 3.46.1, gobject-introspection 1.86.0. No repository AGENTS.md was found.
- Development dependencies installed by the user after sudo required interactive authentication.
- Policy tests: 3 passing cases covering exact text, size limits, invalid UTF-8/NUL, and MIME filtering.
- Isolated GNOME 50 integration: all 6 scenarios passed — Unicode capture, exact restore without recapture, oversized rejection, sensitivity hints, paste into a GTK entry after the Go picker exits, and disable/re-enable cleanup and capture.
- Build, Go package compilation (`go test ./...`; no Go unit tests yet), JavaScript syntax checks, and extension packaging passed. Generated CGo wrappers emit compiler warnings about `free`; these did not prevent the build or runtime checks.
- Cold build took approximately 15 minutes; a cached rebuild took 0.12 seconds on this machine.
- Three desktop launches mapped in 684 / 220 / 248 ms, with peak sampled PSS of 101295 / 99173 / 103924 KiB and RSS of 118388 / 118560 / 120152 KiB. All observed windows were active, the restore button had focus, and all processes exited successfully.
- Fixed a sampler race when `/proc/<pid>/smaps_rollup` disappears during process exit; the rerun completed successfully.
- Raw measurements: [docs/phase1-metrics.json](docs/phase1-metrics.json). These measure the open prototype window, not a history service, GPU allocations, or incremental Shell memory. First-frame/input-ready latency and daily-use shortcut behavior remain later-phase checks.
- The extension was enabled only in disposable GNOME test sessions. The regular desktop was used for the window benchmark without clipboard access.
- Reproduction commands and prototype contract: [docs/phase1.md](docs/phase1.md).
