"""Fix remaining implicit-any params and null-error access sites."""
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")

# --- route.ts filter predicate ---
p = ROOT / "apps/web/src/app/api/trpc/[trpc]/route.ts"
t = p.read_text(encoding="utf-8")
old = "item.args.filter((arg): arg is string => typeof arg === 'string')"
new = "item.args.filter((arg: unknown): arg is string => typeof arg === 'string')"
if old in t:
    t = t.replace(old, new)
    p.write_text(t, encoding="utf-8")
    print("route.ts filter annotated")
else:
    print("route.ts pattern not found")

# --- command/page.tsx map/filter params ---
p = ROOT / "apps/web/src/app/dashboard/command/page.tsx"
t = p.read_text(encoding="utf-8")
t2 = t.replace(
    "        cmd => !filter || cmd.name.toLowerCase().includes(filter.toLowerCase()) || cmd.description?.toLowerCase().includes(filter.toLowerCase())",
    "        (cmd: { name: string; description?: string }) => !filter || cmd.name.toLowerCase().includes(filter.toLowerCase()) || cmd.description?.toLowerCase().includes(filter.toLowerCase())",
)
t2 = t2.replace("{filteredCommands.map(cmd => (", "{filteredCommands.map((cmd: { name: string; description?: string }) => (")
if t2 != t:
    p.write_text(t2, encoding="utf-8")
    print("command/page.tsx map/filter annotated")
else:
    print("command/page.tsx patterns not found")

# --- error.message on Error | null (already inside isError branches) ---
for rel, old, new in [
    (
        "apps/web/src/app/dashboard/chronicle/page.tsx",
        "Failed to load git log: {logQuery.error.message}",
        "Failed to load git log: {logQuery.error?.message ?? 'unknown error'}",
    ),
    (
        "apps/web/src/app/dashboard/chronicle/page.tsx",
        "{statusQuery.error.message}",
        "{statusQuery.error?.message ?? 'unknown error'}",
    ),
    (
        "apps/web/src/app/dashboard/mcp/tools/page.tsx",
        "`: ${shellHistoryQuery.error.message}`",
        "`: ${shellHistoryQuery.error?.message ?? 'unknown error'}`",
    ),
]:
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    if old in t:
        t = t.replace(old, new)
        p.write_text(t, encoding="utf-8")
        print("fixed error.message in", rel)
    else:
        print("pattern not found in", rel, ":", old[:60])

# --- session-details-dialog reason possibly undefined ---
p = ROOT / "apps/web/src/app/dashboard/session/session-details-dialog.tsx"
t = p.read_text(encoding="utf-8")
old = "!['starting', 'restarting', 'stopping'].includes(reason) && 'Pending'"
new = "!['starting', 'restarting', 'stopping'].includes(reason ?? '') && 'Pending'"
if old in t:
    t = t.replace(old, new)
    p.write_text(t, encoding="utf-8")
    print("session-details-dialog reason guard fixed")
else:
    print("session-details-dialog pattern not found")
