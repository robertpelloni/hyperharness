#!/usr/bin/env python3
"""Scan restored apps/web + packages/ui sources for merge-conflict markers."""
from __future__ import annotations

from pathlib import Path

ROOTS = [Path("apps/web/src"), Path("packages/ui/src")]
MARKERS = ("<<<<<<<", "=======", ">>>>>>>")

for root in ROOTS:
    for p in sorted(root.rglob("*")):
        if p.suffix not in {".ts", ".tsx", ".js", ".jsx", ".css", ".json"}:
            continue
        try:
            text = p.read_text(encoding="utf-8", errors="replace")
        except OSError:
            continue
        hits = []
        for i, line in enumerate(text.splitlines(), 1):
            if any(line.startswith(m) for m in MARKERS) or line.strip() in ("=======",):
                hits.append(i)
        if hits:
            print(f"{p.as_posix()}: lines {hits[:20]}{'...' if len(hits)>20 else ''}")
