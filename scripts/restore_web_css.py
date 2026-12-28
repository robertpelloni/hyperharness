"""Restore apps/web CSS pipeline from archive commit 05b34225."""
import subprocess
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")
COMMIT = "05b34225"

RESTORES = {
    "archive/ts-legacy/apps/web/src/app/globals.css":
        "apps/web/src/app/globals.css",
    "archive/ts-legacy/apps/web/postcss.config.js":
        "apps/web/postcss.config.js",
}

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
