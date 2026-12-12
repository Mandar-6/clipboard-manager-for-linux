# Clipboard Manager for GNOME Wayland

A lightweight, keyboard-friendly clipboard history tool for GNOME on Wayland.

> **Status:** Planning. The application has not been implemented yet.

## Goal

Keep recent copied text available through a fast picker while using little memory when the picker is closed. The first release targets Ubuntu 26.04 with GNOME 50 on Wayland and is intended for local use.

## Planned features

- Automatically capture plain-text clipboard changes.
- Search a bounded history that persists across reboots.
- Select an item with the keyboard or mouse to copy it back to the clipboard.
- Clear saved history.
- Skip clipboard content marked sensitive by password managers.

The first release will require a manual paste after choosing an item. Images, file copies, and automatic paste are not part of the initial release.

## Planned architecture

- **GNOME Shell extension (GJS):** Detect clipboard changes on Wayland and send text to the background service over the session D-Bus.
- **Go service:** Store and search history in SQLite without loading GTK while idle.
- **GTK4 picker (gotk4 and libadwaita):** Open on demand, show matching items, and ask the extension to place a selected item on the clipboard.

History is planned to be limited to 500 items, 256 KiB per item, and 20 MiB in total. These limits may be adjusted after measuring real usage.

## Development phases

1. Set up the toolchain and verify GTK and GNOME Shell clipboard access.
2. Build and test the Go history service and SQLite storage.
3. Add clipboard capture through the GNOME Shell extension.
4. Build the searchable GTK picker and clipboard restore flow.
5. Add per-user installation, recovery checks, and memory measurements.

Build and installation instructions will be added as each phase is implemented.
