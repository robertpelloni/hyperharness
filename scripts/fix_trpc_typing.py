"""Fix trpc typing exports and @hypercode/ui imports after deep-any change."""
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")

# 1. ui index export
p = ROOT / "packages/ui/src/index.ts"
t = p.read_text(encoding="utf-8")
old = 'export type { TrpcClientShape, TrpcRequestResult } from "./utils/trpc"'
new = 'export type { TrpcRouterProxy, TrpcRequestResult } from "./utils/trpc"'
if old in t:
    t = t.replace(old, new)
    p.write_text(t, encoding="utf-8")
    print("index.ts updated")
else:
    print("index.ts: pattern not found")
    for line in t.splitlines():
        if "Trpc" in line:
            print("  ", line)

# 2. web trpc re-export
p = ROOT / "apps/web/src/utils/trpc.ts"
t = p.read_text(encoding="utf-8")
old = 'export type { TrpcClientShape } from "@borg/ui";'
new = 'export type { TrpcRouterProxy as TrpcClientShape } from "@borg/ui";'
if old in t:
    t = t.replace(old, new)
    p.write_text(t, encoding="utf-8")
    print("web trpc re-export updated")
else:
    print("web trpc: pattern not found")
    print(t[:500])

# 3. drop unused UseMutationOptions import
p = ROOT / "packages/ui/src/utils/trpc.ts"
t = p.read_text(encoding="utf-8")
if "  type UseMutationOptions,\n" in t:
    t = t.replace("  type UseMutationOptions,\n", "")
    p.write_text(t, encoding="utf-8")
    print("removed unused UseMutationOptions import")
else:
    print("UseMutationOptions import already gone or different")

# 4. @hypercode/ui -> @borg/ui
for rel in [
    "apps/web/src/app/dashboard/session/session-create-dialog.tsx",
    "apps/web/src/app/dashboard/session/session-details-dialog.tsx",
]:
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    if "@hypercode/ui" in t:
        p.write_text(t.replace("@hypercode/ui", "@borg/ui"), encoding="utf-8")
        print("rewrote", rel)
    else:
        print("no @hypercode/ui in", rel)
