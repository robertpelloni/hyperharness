#!/usr/bin/env python3
"""Restore complete sources from git history for files truncated by conflict cleanup.

The later commit `19711cff` ("resolve conflict markers") left several modules
mid-file. We take the pre-archive / complete blob from `05b34225`.
"""
from __future__ import annotations

import subprocess
from pathlib import Path

REV = "05b34225"

# git path -> live path
FILES = {
    "archive/ts-legacy/apps/web/src/app/dashboard/integrations/integration-catalog.ts": "apps/web/src/app/dashboard/integrations/integration-catalog.ts",
    "archive/ts-legacy/apps/web/src/app/dashboard/mcp/mcp-dashboard-utils.ts": "apps/web/src/app/dashboard/mcp/mcp-dashboard-utils.ts",
    "archive/ts-legacy/apps/web/src/app/dashboard/memory/memory-dashboard-utils.ts": "apps/web/src/app/dashboard/memory/memory-dashboard-utils.ts",
    "archive/ts-legacy/apps/web/src/app/dashboard/session/session-details-dialog.tsx": "apps/web/src/app/dashboard/session/session-details-dialog.tsx",
    "archive/ts-legacy/apps/web/src/app/dashboard/session/session-create-dialog.tsx": "apps/web/src/app/dashboard/session/session-create-dialog.tsx",
    "archive/ts-legacy/apps/web/src/app/dashboard/session/session-page-normalizers.ts": "apps/web/src/app/dashboard/session/session-page-normalizers.ts",
    "archive/ts-legacy/apps/web/src/app/dashboard/council/council-page-normalizers.ts": "apps/web/src/app/dashboard/council/council-page-normalizers.ts",
    "archive/ts-legacy/apps/web/src/app/dashboard/mcp/ai-tools/ai-tool-directory.ts": "apps/web/src/app/dashboard/mcp/ai-tools/ai-tool-directory.ts",
    "archive/ts-legacy/apps/web/src/app/dashboard/submodules/actions.ts": "apps/web/src/app/dashboard/submodules/actions.ts",
    "archive/ts-legacy/apps/web/src/lib/mcp-import.ts": "apps/web/src/lib/mcp-import.ts",
    "archive/ts-legacy/apps/web/src/lib/hypercode-runtime.ts": "apps/web/src/lib/hypercode-runtime.ts",
    "archive/ts-legacy/apps/web/src/lib/trpc-upstream.ts": "apps/web/src/lib/trpc-upstream.ts",
    "archive/ts-legacy/packages/ui/src/components/PromptLibrary.tsx": "packages/ui/src/components/PromptLibrary.tsx",
}


def git_show(rev: str, path: str) -> str | None:
    proc = subprocess.run(
        ["git", "show", f"{rev}:{path}"],
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    if proc.returncode != 0:
        return None
    return proc.stdout


def main() -> None:
    for git_path, live_path in FILES.items():
        content = git_show(REV, git_path)
        if content is None:
            print(f"MISSING in {REV}: {git_path}")
            continue
        dest = Path(live_path)
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_text(content, encoding="utf-8")
        print(f"restored {live_path} ({len(content)} bytes)")


if __name__ == "__main__":
    main()
