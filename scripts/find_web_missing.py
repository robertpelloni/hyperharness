#!/usr/bin/env python3
"""Find unresolved local imports in apps/web/src after scaffolding."""
from __future__ import annotations

import re
from pathlib import Path

root = Path("apps/web/src")
exts = (".ts", ".tsx", ".js", ".jsx", "/index.ts", "/index.tsx")

missing: dict[str, list[str]] = {}

def resolve(base: Path, spec: str) -> bool:
    if not spec.startswith("."):
        return True  # package import
    target = (base / spec).resolve()
    candidates = [target]
    for e in (".ts", ".tsx", ".js", ".jsx", ".json"):
        candidates.append(Path(str(target) + e))
    for e in ("/index.ts", "/index.tsx", "/index.js"):
        candidates.append(Path(str(target) + e))
    return any(c.exists() for c in candidates)

for p in root.rglob("*"):
    if p.suffix not in {".ts", ".tsx", ".js", ".jsx"}:
        continue
    text = p.read_text(encoding="utf-8", errors="replace")
    for m in re.finditer(r'''from\s+["'](\.[^"']+)["']''', text):
        spec = m.group(1)
        if not resolve(p.parent, spec):
            missing.setdefault(spec, []).append(str(p.as_posix()))
    for m in re.finditer(r'''import\s*\(\s*["'](\.[^"']+)["']\s*\)''', text):
        spec = m.group(1)
        if not resolve(p.parent, spec):
            missing.setdefault(spec, []).append(str(p.as_posix()))

print(f"unresolved relative imports: {len(missing)}")
for spec, files in sorted(missing.items(), key=lambda kv: -len(kv[1])):
    print(f"\n{spec}  ({len(files)} refs)")
    for f in files[:5]:
        print(f"  {f}")
    if len(files) > 5:
        print(f"  ... +{len(files)-5} more")
