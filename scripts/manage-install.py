#!/usr/bin/env python3
"""Install, update, inspect, or remove Clipboard Manager for one user."""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import time


UUID = "clipboard-manager@local"
BUS = "org.clipboardmanager.Service"
ROOT = Path(__file__).resolve().parents[1]
HOME = Path.home()
DATA_HOME = Path(os.environ.get("XDG_DATA_HOME") or HOME / ".local/share")
BIN_DIR = HOME / ".local/bin"
SERVICE_BIN = BIN_DIR / "clipboard-service"
PICKER_BIN = BIN_DIR / "clipboard-picker"
SERVICE_FILE = DATA_HOME / "dbus-1/services/org.clipboardmanager.Service.service"
EXTENSION_DIR = DATA_HOME / "gnome-shell/extensions" / UUID
DESKTOP_FILE = DATA_HOME / "applications/org.clipboardmanager.Picker.desktop"
HISTORY_DIR = DATA_HOME / "clipboard-manager"


def run(*args, check=True, **kwargs):
    return subprocess.run(args, check=check, text=True, **kwargs)


def atomic_file(source, destination, mode):
    destination.parent.mkdir(parents=True, exist_ok=True)
    fd, name = tempfile.mkstemp(prefix=f".{destination.name}.", dir=destination.parent)
    try:
        with os.fdopen(fd, "wb") as output:
            if isinstance(source, Path):
                with source.open("rb") as input_file:
                    shutil.copyfileobj(input_file, output)
            else:
                output.write(source.encode("utf-8"))
        os.chmod(name, mode)
        os.replace(name, destination)
    finally:
        if os.path.exists(name):
            os.unlink(name)


def bus_call(method):
    return run("gdbus", "call", "--session", "--dest", "org.freedesktop.DBus",
               "--object-path", "/org/freedesktop/DBus",
               "--method", f"org.freedesktop.DBus.{method}", BUS,
               check=False, capture_output=True, timeout=3)


def active_service_pid():
    result = bus_call("GetConnectionUnixProcessID")
    if result.returncode != 0:
        if "NameHasNoOwner" in result.stderr or "has no owner" in result.stderr:
            return None
        if "Could not connect" in result.stderr or "Cannot autolaunch" in result.stderr:
            return None
        raise RuntimeError(f"Could not inspect the session service: {result.stderr.strip()}")
    match = re.fullmatch(r"\(uint32 (\d+),\)\s*", result.stdout)
    if not match:
        raise RuntimeError("Unexpected D-Bus process ID response")
    return int(match.group(1))


def stop_installed_service():
    pid = active_service_pid()
    if pid is None:
        return
    try:
        executable = os.readlink(f"/proc/{pid}/exe").removesuffix(" (deleted)")
    except FileNotFoundError:
        return
    if executable != str(SERVICE_BIN):
        raise RuntimeError(f"Service PID {pid} is running from {executable}; refusing to stop it")
    os.kill(pid, signal.SIGTERM)
    for _ in range(40):
        if active_service_pid() is None:
            return
        time.sleep(0.1)
    raise RuntimeError("The installed history service did not stop")


def check_extension_target():
    if EXTENSION_DIR.is_symlink():
        raise RuntimeError(f"Refusing to replace symlink: {EXTENSION_DIR}")
    if EXTENSION_DIR.exists():
        metadata = EXTENSION_DIR / "metadata.json"
        try:
            installed_uuid = json.loads(metadata.read_text())["uuid"]
        except (OSError, ValueError, KeyError):
            installed_uuid = None
        if installed_uuid != UUID:
            raise RuntimeError(f"Refusing to replace an unknown extension: {EXTENSION_DIR}")


def install_extension():
    check_extension_target()
    source = ROOT / "extension" / UUID
    EXTENSION_DIR.parent.mkdir(parents=True, exist_ok=True)
    stage = Path(tempfile.mkdtemp(prefix=f".{UUID}.", dir=EXTENSION_DIR.parent))
    backup = None
    try:
        for name in ("metadata.json", "extension.js", "policy.js"):
            shutil.copy2(source / name, stage / name)
        if EXTENSION_DIR.exists():
            backup = EXTENSION_DIR.parent / f".{UUID}.previous-{os.getpid()}"
            if backup.exists():
                raise RuntimeError(f"Old extension backup already exists: {backup}")
            os.replace(EXTENSION_DIR, backup)
        os.replace(stage, EXTENSION_DIR)
        if backup:
            shutil.rmtree(backup)
    except Exception:
        if backup and backup.exists() and not EXTENSION_DIR.exists():
            os.replace(backup, EXTENSION_DIR)
        raise
    finally:
        if stage.exists():
            shutil.rmtree(stage)


def install():
    if not DATA_HOME.is_absolute() or not HOME.is_absolute():
        raise RuntimeError("HOME and XDG_DATA_HOME must be absolute paths")
    if any(char.isspace() for char in str(SERVICE_BIN)):
        raise RuntimeError("The install path contains whitespace and cannot be used in the D-Bus Exec line")
    check_extension_target()
    run("make", "service", "picker", cwd=ROOT)
    stop_installed_service()
    atomic_file(ROOT / "build/clipboard-service", SERVICE_BIN, 0o755)
    atomic_file(ROOT / "build/clipboard-picker", PICKER_BIN, 0o755)
    service_template = (ROOT / "data/org.clipboardmanager.Service.service.in").read_text()
    atomic_file(service_template.replace("@SERVICE_EXEC@", str(SERVICE_BIN)), SERVICE_FILE, 0o644)
    desktop = ("[Desktop Entry]\nType=Application\nName=Clipboard Manager\n"
               "Comment=Search clipboard history\n"
               f"Exec={PICKER_BIN}\nTryExec={PICKER_BIN}\n"
               "Icon=edit-paste-symbolic\nCategories=Utility;GTK;\nTerminal=false\n")
    atomic_file(desktop, DESKTOP_FILE, 0o644)
    install_extension()
    print("Installed service, picker, desktop launcher, and GNOME extension for this user.")
    print("Log out of the GNOME desktop and sign back in to load the extension code.")
    print(f"If it is still disabled after login, run: gnome-extensions enable {UUID}")
    print(f"History was preserved at {HISTORY_DIR}")


def remove_known_file(path):
    if path.is_dir() and not path.is_symlink():
        raise RuntimeError(f"Expected a file, found a directory: {path}")
    path.unlink(missing_ok=True)


def uninstall(delete_history):
    check_extension_target()
    if delete_history and HISTORY_DIR.is_symlink():
        raise RuntimeError(f"Refusing to delete symlink: {HISTORY_DIR}")
    run("gnome-extensions", "disable", UUID, check=False,
        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=5)
    stop_installed_service()
    for path in (SERVICE_FILE, DESKTOP_FILE, PICKER_BIN, SERVICE_BIN):
        remove_known_file(path)
    if EXTENSION_DIR.exists():
        shutil.rmtree(EXTENSION_DIR)
    if delete_history:
        for suffix in ("", "-wal", "-shm", "-journal"):
            remove_known_file(HISTORY_DIR / f"history.sqlite3{suffix}")
        if HISTORY_DIR.exists() and not any(HISTORY_DIR.iterdir()):
            HISTORY_DIR.rmdir()
        print("Removed the history database and its SQLite sidecar files.")
    else:
        print(f"History preserved at {HISTORY_DIR}")
    print("Removed installed program files. Log out and back in to unload cached extension code.")


def status():
    for label, path in (("service", SERVICE_BIN), ("picker", PICKER_BIN),
                        ("D-Bus activation", SERVICE_FILE), ("extension", EXTENSION_DIR),
                        ("desktop launcher", DESKTOP_FILE), ("history", HISTORY_DIR / "history.sqlite3")):
        print(f"{label}: {'present' if path.exists() else 'absent'} ({path})")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    for name in ("install", "update", "status"):
        commands.add_parser(name)
    remove = commands.add_parser("uninstall")
    remove.add_argument("--delete-history", action="store_true",
                        help="also remove the SQLite history database (default: preserve it)")
    args = parser.parse_args()
    if args.command in ("install", "update"):
        install()
    elif args.command == "uninstall":
        uninstall(args.delete_history)
    else:
        status()


if __name__ == "__main__":
    try:
        main()
    except (OSError, RuntimeError, subprocess.CalledProcessError) as error:
        print(f"Installation error: {error}", file=sys.stderr)
        sys.exit(1)
