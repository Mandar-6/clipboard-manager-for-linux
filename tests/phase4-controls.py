#!/usr/bin/python3
"""Exercise real picker controls through GTK's accessibility interface."""

import sqlite3
import subprocess
import sys
import time

import gi

gi.require_version("Atspi", "2.0")
from gi.repository import Atspi


def find(node, name=None, role=None):
    try:
        if (name is None or node.get_name() == name) and (role is None or node.get_role_name() == role):
            return node
        for index in range(node.get_child_count()):
            found = find(node.get_child_at_index(index), name, role)
            if found is not None:
                return found
    except Exception:
        pass
    return None


def picker_app():
    desktop = Atspi.get_desktop(0)
    for index in range(desktop.get_child_count()):
        app = desktop.get_child_at_index(index)
        if app.get_name() == "clipboard-picker":
            return app
    return None


def wait_for(find_fn, label, seconds=5):
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        result = find_fn()
        if result:
            return result
        time.sleep(0.1)
    raise AssertionError(f"Timed out waiting for {label}")


def click(name):
    button = wait_for(lambda: find(picker_app(), name, "button"), name)
    if not button.do_action(0):
        raise AssertionError(f"Could not activate {name}")


process = subprocess.Popen([sys.argv[1]], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
try:
    app = wait_for(picker_app, "picker accessibility tree")
    entry = wait_for(lambda: find(app, role="entry"), "search entry")
    second = subprocess.run([sys.argv[1]], capture_output=True, timeout=5, check=False)
    if second.returncode != 0 or process.poll() is not None:
        raise AssertionError("Repeated invocation did not reuse the open picker")
    print("PASS repeated invocation reuses the open picker")
    if not entry.set_text_contents("no-match-phase4"):
        raise AssertionError("Could not set search text")
    wait_for(lambda: find(app, "No matches"), "no-results state")
    print("PASS no-results state through search control")
    entry.set_text_contents("")
    click("Pause recording")
    wait_for(lambda: find(app, "Resume recording", "button"), "paused state")
    print("PASS pause control")
    click("Resume recording")
    wait_for(lambda: find(app, "Pause recording", "button"), "resumed state")
    print("PASS resume control")
    click("Clear history")
    alert = wait_for(lambda: find(app, role="alert"), "clear confirmation")
    confirm = wait_for(lambda: find(alert, "Clear history", "button"), "confirm button")
    if not confirm.do_action(0):
        raise AssertionError("Could not confirm clear history")
    wait_for(lambda: find(app, "No history yet"), "cleared history")
    with sqlite3.connect(f"file:{sys.argv[2]}?mode=ro", uri=True) as db:
        if db.execute("SELECT count(*) FROM entries").fetchone()[0] != 0:
            raise AssertionError("Clear button did not remove history")
    print("PASS confirmed clear-history control")
    click("Close")
    process.wait(timeout=5)
    if process.returncode != 0:
        raise AssertionError(f"Picker exited with {process.returncode}")
    print("PASS picker closes without a resident process")
finally:
    if process.poll() is None:
        process.terminate()
        process.wait(timeout=5)
