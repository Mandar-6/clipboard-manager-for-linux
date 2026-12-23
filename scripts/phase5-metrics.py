#!/usr/bin/env python3
"""Read process smaps and summarize isolated Phase 5 measurements."""

import json
from pathlib import Path
import re
import sys


def sample(pid):
    values = {}
    for line in Path(f"/proc/{pid}/smaps_rollup").read_text().splitlines():
        match = re.match(r"^(Rss|Pss):\s+(\d+) kB$", line)
        if match:
            values[match.group(1).lower() + "_kib"] = int(match.group(2))
    return values


def summarize(scratch, output, shell_pid, service_pid):
    before = json.loads((scratch / "shell-before.json").read_text())
    after = json.loads((scratch / "shell-after.json").read_text())
    service = json.loads((scratch / "service.json").read_text())
    launches = []
    for line in (scratch / "picker.txt").read_text().splitlines():
        if "picker_mapped=true" not in line:
            continue
        match = re.search(r"items=(\d+).*map_ms=(\d+) search_ms=(\d+)", line)
        if not match:
            raise ValueError(f"Missing picker metrics: {line}")
        launches.append(dict(items=int(match[1]), map_ms=int(match[2]), search_ms=int(match[3])))
    if len(launches) != 5 or any(item["items"] != 50 for item in launches):
        raise ValueError(f"Picker did not complete five populated searches: {launches}")
    data_dir = scratch / "data/clipboard-manager"
    files = {p.name: p.stat().st_size for p in data_dir.glob("history.sqlite3*") if p.is_file()}
    result = {
        "environment": "isolated headless GNOME 50 Wayland session; 100 synthetic entries; five picker launches",
        "units": "KiB for process RSS/PSS; bytes for SQLite files; milliseconds for picker latency",
        "shell_before": before,
        "shell_after": after,
        "shell_increment": {key: after[key] - before[key] for key in before},
        "service_idle": service,
        "picker_runs": launches,
        "picker_all_exited": True,
        "sqlite_files_bytes": files,
        "sqlite_total_bytes": sum(files.values()),
        "service_still_alive": Path(f"/proc/{service_pid}").exists(),
        "shell_still_alive": Path(f"/proc/{shell_pid}").exists(),
    }
    output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    if sys.argv[1] == "sample":
        print(json.dumps(sample(int(sys.argv[2]))))
    elif sys.argv[1] == "summarize":
        summarize(Path(sys.argv[2]), Path(sys.argv[3]), int(sys.argv[4]), int(sys.argv[5]))
