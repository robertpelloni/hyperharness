#!/usr/bin/env python3
"""Enumerate named imports from @borg/ui across apps/web."""
from __future__ import annotations

import collections
import re
from pathlib import Path

root = Path("apps/web/src")
imports: collections.Counter[str] = collections.Counter()
defaults: list[tuple[str, str]] = []

for p in root.rglob("*"):
    if p.suffix not in {".ts", ".tsx"}:
        continue
    text = p.read_text(encoding="utf-8", errors="replace")
    for m in re.finditer(r'import\s+\{([^}]+)\}\s+from\s+["\']@borg/ui["\']', text):
        for name in m.group(1).split(","):
            name = name.strip().split(" as ")[0].strip()
            if name:
                imports[name] += 1
    for m in re.finditer(r'import\s+(\w+)\s+from\s+["\']@borg/ui["\']', text):
        defaults.append((m.group(1), str(p)))

print("named imports from @borg/ui:")
for k, v in imports.most_common():
    print(f"  {k}: {v}")
print("default imports:")
for name, path in defaults:
    print(f"  {name} <- {path}")
