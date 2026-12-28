#!/usr/bin/env python3
"""Validate package.json files under packages/ and apps/ and list names."""
from __future__ import annotations

import json
from pathlib import Path

root = Path(".")
for folder in ("packages", "apps"):
    base = root / folder
    if not base.exists():
        continue
    for p in sorted(base.rglob("package.json")):
        raw = p.read_text(encoding="utf-8", errors="replace")
        try:
            data = json.loads(raw)
        except json.JSONDecodeError as exc:
            print(f"PARSE_FAIL {p.as_posix()} :: {exc}")
            continue
        name = data.get("name", "<unnamed>")
        print(f"OK {name} <= {p.as_posix()}")
