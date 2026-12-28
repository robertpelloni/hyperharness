#!/usr/bin/env python3
"""Dump the full import bindings for missing local modules."""
from __future__ import annotations

import re
from pathlib import Path

targets = {
    "council-page-normalizers",
    "integration-catalog",
    "logs-page-normalizers",
    "mcp-dashboard-utils",
    "memory-dashboard-utils",
    "session-create-dialog",
    "session-details-dialog",
    "session-page-normalizers",
    "actions",
    "ai-tool-directory",
}

root = Path("apps/web/src")
for p in sorted(root.rglob("page.tsx")):
    text = p.read_text(encoding="utf-8", errors="replace")
    # multi-line import from "./x"
    for m in re.finditer(
        r'import\s+(\{[\s\S]*?\}|[\w*]+)\s+from\s+["\']\./([^"\']+)["\']',
        text,
    ):
        spec = m.group(2)
        if spec in targets or any(spec.endswith(t) for t in targets):
            print(f"\n===== {p.as_posix()} :: ./{spec} =====")
            print(m.group(0)[:2000])
