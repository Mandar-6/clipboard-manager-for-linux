# Phase 3: GNOME clipboard capture

The production GNOME Shell 50 extension is `extension/clipboard-manager@local`. It reads plain text from the Wayland clipboard on ownership changes and sends accepted text to the Phase 2 Go service through the local session D-Bus. It does not keep a clipboard history inside GNOME Shell. The Phase 1 prototype remains available for its feasibility tests.

## Build and verification

```sh
make service extension-prod
make test
make integration-service
make integration-capture
make integration-capture-outage
```

The capture integration tests run in a disposable headless GNOME session with a private D-Bus and XDG data directory. They do not install or enable the extension in your regular desktop. The test verifies native Wayland and XWayland capture, pause/resume, sensitive MIME hints, oversized content, rapid copies, restore suppression, disable/re-enable cleanup, and persistence in SQLite. A test-only extension changes the isolated Shell from `user` to `unlock-dialog` and back; the capture extension stops in `unlock-dialog`, clipboard text copied there is absent from SQLite, and a new copy after returning to `user` is stored. The outage test substitutes a failing D-Bus activation target and checks that Shell stays alive and reports `service-error` without storing the item. The Phase 2 integration test verifies the corrected first-call activation order.

## Capture behavior

The extension listens only to `Meta.SelectionType.SELECTION_CLIPBOARD`. It prefers UTF-8 plain-text MIME types and skips content advertising `x-kde-passwordManagerHint`. It transfers at most 256 KiB plus one byte, rejects larger or invalid text, and cancels stalled reads after two seconds. A changed owner cancels the previous read or D-Bus request, so rapid copies can discard intermediate states. The service validates text again before committing it.

Clipboard text is passed to `org.clipboardmanager.Service.AddText(s)` on the session bus. No text is sent over the network or written to extension logs. The service is activated on the first accepted copy. If it is unavailable, the extension reports `service-error` and tries again on the next copy.

## Extension D-Bus interface

Bus/interface: `org.gnome.Shell.Extensions.ClipboardManager`

Object path: `/org/gnome/Shell/Extensions/ClipboardManager`

- `SetPaused(b paused)`: pause or resume recording for this extension session; pending work is cancelled when paused.
- `GetStatus() -> (u stored, b paused, s state)`: report accepted service calls and diagnostic state, without exposing clipboard text.
- `SetText(s text)`: place a selected item on the clipboard. This is for the Phase 4 picker and is not recorded again.

Disabling the extension cancels work and disconnects selection and session signals. Locking the session cancels pending work and prevents new capture while locked. The isolated test verifies GNOME's session-mode lifecycle, but does not exercise a physical screen lock or authentication. An interactive lock/unlock check on the regular desktop remains pending.

## Installation status

The extension package is produced by `make extension-prod`. Per-user installation and startup setup belong to Phase 5. The production picker belongs to Phase 4.
