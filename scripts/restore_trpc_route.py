#!/usr/bin/env python3
"""Restore the Next tRPC proxy route + upstream resolver from archive."""
from __future__ import annotations

from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ARCH = ROOT / "archive" / "ts-legacy" / "apps" / "web" / "src"
LIVE = ROOT / "apps" / "web" / "src"

COPIES = [
    ("lib/trpc-upstream.ts", "lib/trpc-upstream.ts"),
    ("app/api/trpc/[trpc]/route.ts", "app/api/trpc/[trpc]/route.ts"),
    ("app/api/trpc/[trpc]/route.test.ts", "app/api/trpc/[trpc]/route.test.ts"),
]


def main() -> None:
    for src_rel, dest_rel in COPIES:
        src = ARCH / src_rel
        dest = LIVE / dest_rel
        if not src.exists():
            print("MISSING", src_rel)
            continue
        dest.parent.mkdir(parents=True, exist_ok=True)
        text = src.read_text(encoding="utf-8")
        text = text.replace("@hypercode/ui", "@borg/ui")
        dest.write_text(text, encoding="utf-8")
        print("copied", dest_rel)


if __name__ == "__main__":
    main()
