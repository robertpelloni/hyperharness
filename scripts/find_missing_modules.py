"""Locate missing web modules in the 05b34225 archive commit (git-only, no rglob)."""
import subprocess
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")

candidates = [
    "archive/ts-legacy/apps/web/src/components/TrafficInspector.tsx",
    "archive/ts-legacy/apps/web/src/components/TrafficInspector.ts",
    "archive/ts-legacy/apps/web/src/components/mcp/EditMcpServer.tsx",
    "archive/ts-legacy/apps/web/src/lib/git.ts",
    "archive/ts-legacy/apps/web/src/lib/git/index.ts",
    "apps/web/src/components/TrafficInspector.tsx",
    "apps/web/src/components/mcp/EditMcpServer.tsx",
    "apps/web/src/lib/git.ts",
]
for path in candidates:
    r = subprocess.run(
        ["git", "show", f"05b34225:{path}"],
        capture_output=True, text=True, cwd=str(ROOT),
    )
    print(f"git 05b34225:{path} status={r.returncode} len={len(r.stdout or '')}")

r = subprocess.run(
    ["git", "ls-tree", "-r", "--name-only", "05b34225", "archive/ts-legacy/apps/web/src/"],
    capture_output=True, text=True, cwd=str(ROOT),
)
lines = (r.stdout or "").splitlines()
print("total archive web src files:", len(lines))
for needle in ["Traffic", "EditMcp", "lib/git", "components/mcp", "components/Traffic", "git"]:
    matches = [ln for ln in lines if needle.lower() in ln.lower()][:15]
    print(f"ls-tree {needle!r} -> {matches}")
