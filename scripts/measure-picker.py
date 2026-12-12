#!/usr/bin/env python3
"""Measure the Phase 1 window only; no clipboard reads or writes."""
import json
import pathlib
import subprocess
import time

binary = pathlib.Path(__file__).resolve().parents[1] / 'build/phase1-picker'
results = []
for attempt in range(1, 4):
    started = time.monotonic()
    process = subprocess.Popen([str(binary), '--smoke'], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    peaks = {'Rss': 0, 'Pss': 0}
    try:
        while process.poll() is None:
            if time.monotonic() - started > 15:
                raise TimeoutError('Window did not exit within 15 seconds')
            try:
                for line in pathlib.Path(f'/proc/{process.pid}/smaps_rollup').read_text().splitlines():
                    key, _, rest = line.partition(':')
                    if key in peaks:
                        peaks[key] = max(peaks[key], int(rest.split()[0]))
            except (FileNotFoundError, ProcessLookupError):
                pass
            time.sleep(0.05)
        stdout, stderr = process.communicate()
        if process.returncode:
            raise RuntimeError(stderr)
        mapped = [line for line in stdout.splitlines() if line.startswith('window_mapped_ms=')]
        if not mapped:
            raise RuntimeError('No mapped window was observed')
        results.append({'run': attempt, 'window_mapped_ms': int(mapped[0].split('=')[1]),
                        'sampled_peak_rss_kib': peaks['Rss'], 'sampled_peak_pss_kib': peaks['Pss'],
                        'focus_observation': next((line for line in stdout.splitlines() if line.startswith('window_active=')), 'not reported'),
                        'exited': process.returncode == 0})
    finally:
        if process.poll() is None:
            process.terminate()
            process.wait(timeout=5)
print(json.dumps(results, indent=2))
