#!/usr/bin/env python3
"""Scaffold @borg/ui from archive/ts-legacy shadcn components.

Rewrites archive-only import aliases (`@/lib/utils`, `@/components/ui/*`)
to package-relative imports so packages/ui can build standalone.
"""
from __future__ import annotations

import re
import shutil
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ARCHIVE_UI = ROOT / "archive" / "ts-legacy" / "packages" / "ui" / "src"
ARCHIVE_CO_UI = ROOT / "archive" / "ts-legacy" / "apps" / "cloud-orchestrator" / "components" / "ui"
DEST = ROOT / "packages" / "ui" / "src"

# Components apps/web imports from @borg/ui (plus their radix/cva deps).
COMPONENTS = [
    "badge",
    "button",
    "card",
    "dialog",
    "input",
    "label",
    "progress",
    "scroll-area",
    "select",
    "separator",
    "sheet",
    "switch",
    "table",
    "tabs",
    "textarea",
    "tooltip",
    "sonner",
    "toaster",
    "use-toast",
    "toast",
    "dropdown-menu",
    "avatar",
    "command",
]

# Prefer archive packages/ui/components/ui; fall back to cloud-orchestrator.
def src_for(name: str) -> Path | None:
    for base in (ARCHIVE_UI / "components" / "ui", ARCHIVE_CO_UI):
        for ext in (".tsx", ".ts"):
            p = base / f"{name}{ext}"
            if p.exists():
                return p
    return None


def rewrite_imports(text: str, dest_rel: str) -> str:
    # @/lib/utils -> relative lib/utils from components/ui/*
    text = text.replace('from "@/lib/utils"', 'from "../lib/utils"')
    text = text.replace("from '@/lib/utils'", "from '../lib/utils'")
    # @/components/ui/x -> ./x (same directory)
    text = re.sub(r'from "@/components/ui/([^"]+)"', r'from "./\1"', text)
    text = re.sub(r"from '@/components/ui/([^']+)'", r"from './\1'", text)
    # @/components/use-toast etc.
    text = re.sub(r'from "@/components/([^"]+)"', r'from "./\1"', text)
    return text


def main() -> None:
    DEST.mkdir(parents=True, exist_ok=True)
    (DEST / "components").mkdir(exist_ok=True)
    (DEST / "lib").mkdir(exist_ok=True)
    (DEST / "hooks").mkdir(exist_ok=True)

    # lib/utils.ts (cn helper)
    utils = ARCHIVE_UI / "lib" / "utils.ts"
    if utils.exists():
        shutil.copy2(utils, DEST / "lib" / "utils.ts")
    else:
        (DEST / "lib" / "utils.ts").write_text(
            'import { clsx, type ClassValue } from "clsx"\n'
            'import { twMerge } from "tailwind-merge"\n\n'
            "export function cn(...inputs: ClassValue[]) {\n"
            "  return twMerge(clsx(inputs))\n"
            "}\n",
            encoding="utf-8",
        )

    # endpoints helper (resolveTrpcHttpUrl etc.)
    endpoints = ARCHIVE_UI / "lib" / "endpoints.ts"
    if endpoints.exists():
        shutil.copy2(endpoints, DEST / "lib" / "endpoints.ts")

    copied = []
    missing = []
    for name in COMPONENTS:
        src = src_for(name)
        if src is None:
            missing.append(name)
            continue
        dest = DEST / "components" / f"{name}{src.suffix}"
        dest.write_text(rewrite_imports(src.read_text(encoding="utf-8"), str(dest)), encoding="utf-8")
        copied.append(dest.name)

    # PromptLibrary component used by dashboard/prompts/page.tsx
    pl = ARCHIVE_UI / "components" / "PromptLibrary.tsx"
    if pl.exists():
        (DEST / "components" / "PromptLibrary.tsx").write_text(
            rewrite_imports(pl.read_text(encoding="utf-8"), "components/PromptLibrary.tsx"),
            encoding="utf-8",
        )
        copied.append("PromptLibrary.tsx")

    # Barrel index.ts
    exports = []
    for f in sorted((DEST / "components").glob("*.ts*")):
        if f.name.endswith(".test.tsx") or f.name.endswith(".test.ts"):
            continue
        stem = f.stem
        # strip .d if any
        exports.append(f'export * from "./components/{stem}"')
    exports.append('export * from "./lib/utils"')
    if (DEST / "lib" / "endpoints.ts").exists():
        exports.append('export * from "./lib/endpoints"')
    (DEST / "index.ts").write_text("\n".join(exports) + "\n", encoding="utf-8")

    print(f"copied={len(copied)} missing={missing}")
    for c in copied:
        print("  ", c)


if __name__ == "__main__":
    main()
