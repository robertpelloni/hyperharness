"""Restore missing apps/web modules from archive commit 05b34225 (complete versions)."""
import re
import subprocess
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")
COMMIT = "05b34225"

# archive path -> destination relative to repo root
RESTORES = {
    "archive/ts-legacy/apps/web/src/components/TrafficInspector.tsx":
        "apps/web/src/components/TrafficInspector.tsx",
    "archive/ts-legacy/apps/web/src/components/mcp/EditMcpServer.tsx":
        "apps/web/src/components/mcp/EditMcpServer.tsx",
    "archive/ts-legacy/apps/web/src/lib/git.ts":
        "apps/web/src/lib/git.ts",
}

IMPORT_RE = re.compile(
    r'''(?:import|export)\s+(?:type\s+)?(?:[\w*\s{},]+)\s+from\s+['"]([^'"]+)['"]'''
)

for src, dest in RESTORES.items():
    r = subprocess.run(
        ["git", "show", f"{COMMIT}:{src}"],
        capture_output=True, text=True, cwd=str(ROOT), encoding="utf-8",
    )
    if r.returncode != 0:
        print(f"FAIL {src}: {r.stderr[:200]}")
        continue
    out = ROOT / dest
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(r.stdout, encoding="utf-8")
    print(f"restored {dest} ({len(r.stdout)} bytes)")
    imports = IMPORT_RE.findall(r.stdout)
    for imp in imports:
        print(f"    import {imp}")
