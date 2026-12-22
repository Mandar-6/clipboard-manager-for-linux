# Phase 2: history service

Phase 2 provides persistent text history without loading GTK. Clipboard capture from the GNOME extension is scheduled for Phase 3; the history picker is scheduled for Phase 4.

## Build and verify

```sh
make service
make test
make integration-service
```

The focused service tests and D-Bus integration passed. A complete Phase 1 + Phase 2 rerun on 2026-12-22 passed `go test ./...`, JavaScript policy and syntax checks, and both isolated integration scripts.

`make integration-service` creates a disposable XDG data directory and a private D-Bus session. It checks first-call activation, add, user-only permissions, absence of GTK/libadwaita in the service process, service restart after termination, and clear.

## Storage

The service stores `history.sqlite3` under `$XDG_DATA_HOME/clipboard-manager`, or `~/.local/share/clipboard-manager` when XDG_DATA_HOME is unset. The directory is mode `0700` and the database is mode `0600`. The service sets umask `0077` for SQLite journal/WAL files. SQLite WAL mode permits future read-only picker queries while the service remains the sole writer.

The schema version is 1 (`PRAGMA user_version`). Opening a database with an unknown version or failed integrity check returns an error and leaves the file in place. The service does not attempt recovery by deleting data.

Text is stored exactly as received. Empty strings, invalid UTF-8, embedded NUL, and content over 256 KiB are rejected. Exact duplicate content replaces its earlier entry and moves to the newest position. Oldest entries are removed in the same transaction until no more than 500 entries and 20 MiB of retained UTF-8 payload remain. Database metadata, free pages, and WAL files are additional disk usage.

`Search` performs bounded substring matching and escapes literal `%`, `_`, and backslash. SQLite's built-in `LIKE` ignores ASCII case; it does not provide full Unicode case folding. Results are newest first and limited to 1–100 rows per call.

## D-Bus contract

The session bus activation template is `data/org.clipboardmanager.Service.service.in`. Replace `@SERVICE_EXEC@` with the absolute path to the built service binary and install the resulting file under `$XDG_DATA_HOME/dbus-1/services/org.clipboardmanager.Service.service`. The production installer is Phase 5 work.

- Bus name and interface: `org.clipboardmanager.Service`
- Object path: `/org/clipboardmanager/Service`
- `AddText(s text)`: validate and store a text item. Invalid content returns `org.clipboardmanager.Error.InvalidText`.
- `Clear()`: remove all stored entries.
- `Ping() → s`: returns `ready` for activation and health checks.

Search is an in-process storage API; the Phase 4 picker will open SQLite read-only. These methods are accessible to applications in the same user session. Clipboard contents are not written to application logs.

## Example using a private session

```sh
make integration-service
```

The integration script uses a synthetic text fixture and does not touch the regular GNOME session or its clipboard.
