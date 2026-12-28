"""Wrap useSearchParams pages in Suspense so Next.js static prerender succeeds."""
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")

def wrap(path: Path, component: str, fallback: str) -> None:
    t = path.read_text(encoding="utf-8")
    if "export default function" in t and "Suspense" in t and t.count("Suspense") > 1:
        print(f"already wrapped: {path.name}")
        return

    # import Suspense
    if "import { Suspense," in t or "Suspense," in t:
        print(f"Suspense already imported: {path.name}")
    else:
        # try common react import lines
        replaced = False
        for old in (
            "import { useEffect, useState } from 'react';",
            'import { useEffect, useState } from "react";',
            "import React, { useEffect, useState } from 'react';",
            "import { useEffect, useMemo, useState } from 'react';",
            'import { useEffect, useMemo, useState } from "react";',
            "import { useCallback, useEffect, useMemo, useRef, useState } from 'react';",
        ):
            if old in t:
                t = t.replace(old, old.replace("import {", "import { Suspense,", 1).replace("import React, {", "import React, { Suspense,", 1), 1)
                replaced = True
                break
        if not replaced:
            # generic: insert after first react import
            import re
            m = re.search(r"import\s+\{([^}]+)\}\s+from\s+['\"]react['\"];", t)
            if m:
                names = m.group(1)
                if "Suspense" not in names:
                    t = t[: m.start()] + f"import {{ Suspense,{names} }} from 'react';" + t[m.end() :]
                    replaced = True
        print(f"import patched={replaced}: {path.name}")

    # rename default export
    t2 = t.replace(f"export default function {component}() {{", f"function {component}() {{", 1)
    if t2 == t:
        # maybe already renamed
        if f"function {component}() {{" in t:
            t2 = t
            print(f"default export already renamed: {path.name}")
        else:
            print(f"component not found: {path.name} {component}")
            return
    t = t2

    if "export default function" in t and "Suspense" in t.split("export default function")[-1]:
        print(f"default already uses Suspense: {path.name}")
        path.write_text(t, encoding="utf-8")
        return

    t = t.rstrip() + f"""

// useSearchParams() requires a Suspense boundary for static prerender.
export default function {component}Page() {{
    return (
        <Suspense fallback={{{fallback}}}>
            <{component} />
        </Suspense>
    );
}}
"""
    path.write_text(t, encoding="utf-8")
    print(f"wrapped: {path.name}")


wrap(
    ROOT / "apps/web/src/app/dashboard/mcp/search/page.tsx",
    "SearchDashboard",
    '<div className="p-8 text-zinc-500 text-sm">Loading search…</div>',
)
wrap(
    ROOT / "apps/web/src/app/dashboard/mcp/inspector/page.tsx",
    "TrafficInspectorPage" if False else "McpInspectorPage",
    '<div className="p-8 text-zinc-500 text-sm">Loading inspector…</div>',
)
