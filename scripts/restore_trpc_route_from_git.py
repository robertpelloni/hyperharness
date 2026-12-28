#!/usr/bin/env python3
"""Restore the Next tRPC [trpc] route.ts from complete git history."""
from __future__ import annotations

import subprocess
from pathlib import Path

REV = "05b34225"
GIT_PATH = "archive/ts-legacy/apps/web/src/app/api/trpc/[trpc]/route.ts"
LIVE = Path("apps/web/src/app/api/trpc/[trpc]/route.ts")

proc = subprocess.run(
    ["git", "show", f"{REV}:{GIT_PATH}"],
    capture_output=True,
    text=True,
    encoding="utf-8",
    errors="replace",
)
if proc.returncode != 0:
    print("FAILED", proc.stderr[:500])
else:
    LIVE.parent.mkdir(parents=True, exist_ok=True)
    LIVE.write_text(proc.stdout, encoding="utf-8")
    print(f"restored {LIVE} ({len(proc.stdout)} bytes)")
