#!/usr/bin/env python3
"""One-command GNOME Wayland setup with dependency and service checks."""

import ast
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys


ROOT = Path(__file__).resolve().parents[1]
UUID = "clipboard-manager@local"
PACKAGE_FOR_COMMAND = {
    "go": "golang-go",
    "make": "build-essential",
    "gcc": "build-essential",
    "pkg-config": "pkg-config",
    "gdbus": "libglib2.0-bin",
    "gsettings": "libglib2.0-bin",
}
PACKAGE_FOR_MODULE = {
    "gtk4": "libgtk-4-dev",
    "libadwaita-1": "libadwaita-1-dev",
    "sqlite3": "libsqlite3-dev",
    "gobject-introspection-1.0": "libgirepository1.0-dev",
}


def run(*args, **kwargs):
    return subprocess.run(args, text=True, check=True, **kwargs)


def check_session():
    desktop = os.environ.get("XDG_CURRENT_DESKTOP", "")
    if os.environ.get("XDG_SESSION_TYPE") != "wayland" or "GNOME" not in desktop.upper():
        raise RuntimeError("Run setup from a GNOME Wayland desktop session, not a TTY or X11 session")
    if not os.environ.get("DBUS_SESSION_BUS_ADDRESS"):
        raise RuntimeError("No session D-Bus address found; open a terminal in your GNOME session")


def dependencies():
    missing = {package for command, package in PACKAGE_FOR_COMMAND.items()
               if shutil.which(command) is None}
    if shutil.which("pkg-config"):
        for module, package in PACKAGE_FOR_MODULE.items():
            if subprocess.run(["pkg-config", "--exists", module], check=False).returncode != 0:
                missing.add(package)
    else:
        missing.update(PACKAGE_FOR_MODULE.values())
    if shutil.which("gnome-extensions") is None:
        missing.add("gnome-shell")
    return sorted(missing)


def install_dependencies(packages):
    if not packages:
        print("Build dependencies: ready", flush=True)
        return
    if shutil.which("apt-get") is None or shutil.which("sudo") is None:
        raise RuntimeError(f"Install these Ubuntu packages first: {' '.join(packages)}")
    print(f"Installing missing Ubuntu packages: {' '.join(packages)}", flush=True)
    print("sudo may ask for your password.", flush=True)
    run("sudo", "apt-get", "install", "-y", *packages)
    remaining = dependencies()
    if remaining:
        raise RuntimeError(f"Dependencies are still missing after apt: {' '.join(remaining)}")


def get_string_array(key):
    output = run("gsettings", "get", "org.gnome.shell", key, capture_output=True).stdout.strip()
    if output.startswith("@as "):
        output = output[4:]
    values = ast.literal_eval(output)
    if not isinstance(values, list) or not all(isinstance(value, str) for value in values):
        raise RuntimeError(f"Unexpected GNOME setting for {key}: {output}")
    return values


def set_string_array(key, values):
    run("gsettings", "set", "org.gnome.shell", key, json.dumps(values))
    if get_string_array(key) != values:
        raise RuntimeError(f"GNOME did not retain the {key} setting")


def enable_for_next_login():
    enabled = get_string_array("enabled-extensions")
    disabled = get_string_array("disabled-extensions")
    if UUID in disabled:
        set_string_array("disabled-extensions", [value for value in disabled if value != UUID])
    if UUID not in enabled:
        set_string_array("enabled-extensions", enabled + [UUID])
    if run("gsettings", "get", "org.gnome.shell", "disable-user-extensions",
           capture_output=True).stdout.strip() == "true":
        raise RuntimeError("GNOME's global user-extension switch is off; turn it on in the Extensions app")
    print("GNOME extension: enabled for the next login", flush=True)


def check_service():
    response = run("gdbus", "call", "--session", "--dest", "org.clipboardmanager.Service",
                   "--object-path", "/org/clipboardmanager/Service",
                   "--method", "org.clipboardmanager.Service.Ping",
                   capture_output=True, timeout=10).stdout.strip()
    if response != "('ready',)":
        raise RuntimeError(f"History service did not respond as expected: {response}")
    print("History service: ready", flush=True)


def main():
    if len(sys.argv) != 1:
        raise RuntimeError("Usage: ./setup.sh")
    check_session()
    install_dependencies(dependencies())
    run(sys.executable, str(ROOT / "scripts/manage-install.py"), "install")
    enable_for_next_login()
    check_service()
    print("\nSetup complete. Log out of GNOME and sign back in to load the extension.")
    print("Open Clipboard Manager from Applications, or assign a custom keyboard shortcut.")
    print("Your existing clipboard history and other GNOME extensions were kept.")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, SyntaxError, RuntimeError, subprocess.CalledProcessError,
            subprocess.TimeoutExpired) as error:
        print(f"Setup stopped: {error}", file=sys.stderr)
        sys.exit(1)
