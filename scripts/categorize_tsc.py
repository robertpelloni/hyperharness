"""Run tsc --noEmit and categorize errors for triage."""
import re
import subprocess
import sys
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness\apps\web")
tsc = ROOT / "node_modules/.bin/tsc.CMD"

r = subprocess.run(
    [str(tsc), "--noEmit", "--pretty", "false"],
    capture_output=True, text=True, cwd=str(ROOT), encoding="utf-8", errors="replace",
)
out = (r.stdout or "") + (r.stderr or "")
print("tsc exit", r.returncode)
lines = [ln for ln in out.splitlines() if "error TS" in ln]
print("total error lines:", len(lines))

err_re = re.compile(r"^(.*?)\((\d+),(\d+)\): error (TS\d+): (.*)$")
by_code = Counter()
by_file = Counter()
samples = defaultdict(list)

for ln in lines:
    m = err_re.match(ln.strip())
    if not m:
        print("UNPARSED:", ln[:160])
        continue
    file, line, col, code, msg = m.groups()
    by_code[code] += 1
    by_file[file] += 1
    if len(samples[code]) < 4:
        samples[code].append(f"{file}:{line} {msg[:120]}")

print("\n=== by code ===")
for code, n in by_code.most_common():
    print(f"{code}: {n}")
    for s in samples[code]:
        print("   ", s)

print("\n=== by file (top 20) ===")
for f, n in by_file.most_common(20):
    print(f"{n:4d}  {f}")

# dump full list for later
dump = ROOT.parent / "scripts" / "tsc_errors.txt"
dump.write_text("\n".join(lines) + "\n", encoding="utf-8")
print("\nfull dump:", dump)
