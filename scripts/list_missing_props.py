"""List missing hook properties and remaining hard errors from tsc."""
import re
import subprocess
from collections import Counter
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness\apps\web")
tsc = ROOT / "node_modules/.bin/tsc.CMD"
r = subprocess.run(
    [str(tsc), "--noEmit", "--pretty", "false"],
    capture_output=True, text=True, cwd=str(ROOT), encoding="utf-8", errors="replace",
)
lines = [ln for ln in (r.stdout or "").splitlines() if "error TS" in ln]
props = Counter()
for ln in lines:
    m = re.search(r"Property '([^']+)' does not exist", ln)
    if m:
        props[m.group(1)] += 1
    if "Expected" in ln and "arguments" in ln:
        print("ARITY", ln[:180])
    if "TS2322" in ln or "TS2345" in ln or "TS7006" in ln or "TS18047" in ln:
        print(ln[:200])
print("missing props:", props.most_common())
print("total errors:", len(lines))
