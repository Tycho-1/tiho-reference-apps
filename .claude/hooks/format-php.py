#!/usr/bin/env python3
"""Run Pint on changed PHP files when the agent stops. Never blocks.

It does not run after each edit, because Pint removes an import that is not used yet.
"""
import os
import subprocess
import sys
from pathlib import Path

IMAGE = "documents-app-laravel-test"
ROOT = Path(__file__).resolve().parents[2]
APP = ROOT / "apps/documents-app-laravel"


def run(*command):
    return subprocess.run(command, cwd=APP, capture_output=True, text=True, timeout=45)


try:
    changed = run("git", "diff", "--name-only", "--relative", "--diff-filter=d", "HEAD", "--", "*.php").stdout
    changed += run("git", "ls-files", "--others", "--exclude-standard", "--", "*.php").stdout
    files = [f for f in changed.splitlines() if not f.endswith(".blade.php")]
    if not files or not (APP / "vendor/bin/pint").exists():
        sys.exit(0)
    if run("docker", "image", "inspect", IMAGE).returncode != 0:
        sys.exit(0)
    run("docker", "run", "--rm", "-u", f"{os.getuid()}:{os.getgid()}", "-e", "HOME=/tmp",
        "-v", f"{APP}:/app", "-w", "/app", IMAGE, "vendor/bin/pint", *files)
except (OSError, subprocess.TimeoutExpired):
    pass
