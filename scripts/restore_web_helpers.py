#!/usr/bin/env python3
"""Copy archived dashboard helper modules back into apps/web/src.

The archive holds the implementations that current pages still import;
this restores them into the live tree without touching archive/.
"""
from __future__ import annotations

import re
import shutil
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ARCH = ROOT / "archive" / "ts-legacy" / "apps" / "web" / "src"
LIVE = ROOT / "apps" / "web" / "src"

# (archive relative path, live relative path)
COPIES = [
    ("app/dashboard/council/council-page-normalizers.ts", "app/dashboard/council/council-page-normalizers.ts"),
    ("app/dashboard/council/council-page-normalizers.test.ts", "app/dashboard/council/council-page-normalizers.test.ts"),
    ("app/dashboard/integrations/integration-catalog.ts", "app/dashboard/integrations/integration-catalog.ts"),
    ("app/dashboard/integrations/integration-catalog.test.ts", "app/dashboard/integrations/integration-catalog.test.ts"),
    ("app/dashboard/mcp/mcp-dashboard-utils.ts", "app/dashboard/mcp/mcp-dashboard-utils.ts"),
    ("app/dashboard/mcp/mcp-dashboard-utils.test.ts", "app/dashboard/mcp/mcp-dashboard-utils.test.ts"),
    ("app/dashboard/mcp/ai-tools/ai-tool-directory.ts", "app/dashboard/mcp/ai-tools/ai-tool-directory.ts"),
    ("app/dashboard/mcp/ai-tools/ai-tool-directory.test.ts", "app/dashboard/mcp/ai-tools/ai-tool-directory.test.ts"),
    ("app/dashboard/memory/memory-dashboard-utils.ts", "app/dashboard/memory/memory-dashboard-utils.ts"),
    ("app/dashboard/memory/memory-dashboard-utils.test.ts", "app/dashboard/memory/memory-dashboard-utils.test.ts"),
    ("app/dashboard/session/session-create-dialog.tsx", "app/dashboard/session/session-create-dialog.tsx"),
    ("app/dashboard/session/session-create-dialog-utils.ts", "app/dashboard/session/session-create-dialog-utils.ts"),
    ("app/dashboard/session/session-details-dialog.tsx", "app/dashboard/session/session-details-dialog.tsx"),
    ("app/dashboard/session/session-page-normalizers.ts", "app/dashboard/session/session-page-normalizers.ts"),
    ("app/dashboard/session/session-page-normalizers.test.ts", "app/dashboard/session/session-page-normalizers.test.ts"),
    ("app/dashboard/submodules/actions.ts", "app/dashboard/submodules/actions.ts"),
    ("app/dashboard/submodules/submodules-page-normalizers.ts", "app/dashboard/submodules/submodules-page-normalizers.ts"),
    ("components/council/DebateVisualizer.tsx", "components/council/DebateVisualizer.tsx"),
    ("components/PageStatusBanner.tsx", "components/PageStatusBanner.tsx"),
    ("lib/mcp-import.ts", "lib/mcp-import.ts"),
    ("lib/mcp-import.test.ts", "lib/mcp-import.test.ts"),
]


def rewrite_common(text: str) -> str:
    # Keep package imports intact; only normalize known alias forms.
    text = text.replace("@hypercode/ui", "@borg/ui")
    text = text.replace("@hypercode/core", "@borg/core")
    return text


def main() -> None:
    copied = []
    for src_rel, dest_rel in COPIES:
        src = ARCH / src_rel
        dest = LIVE / dest_rel
        if not src.exists():
            print(f"MISSING archive: {src_rel}")
            continue
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_text(rewrite_common(src.read_text(encoding="utf-8")), encoding="utf-8")
        copied.append(dest_rel)
    print(f"copied {len(copied)} files")
    for c in copied:
        print(" ", c)


if __name__ == "__main__":
    main()
