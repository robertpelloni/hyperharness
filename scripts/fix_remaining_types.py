"""Repair trpc.ts export block (mangled \\t/\\a escapes) and fix remaining type errors."""
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")

# --- 1. trpc.ts export block ---
trpc = ROOT / "packages/ui/src/utils/trpc.ts"
t = trpc.read_text(encoding="utf-8")
marker = "/**\n * Deep-any tRPC-shaped proxy."
idx = t.find(marker)
if idx < 0:
    # try to find by unique nearby text
    idx = t.find("export type TrpcRouterProxy")
    if idx > 0:
        # back up to the comment start
        idx = t.rfind("/**", 0, idx)
print("export block idx:", idx)
if idx > 0:
    head = t[:idx]
    tail = """/**
 * Recursive procedure node: every property is another node, while the three
 * hook names resolve to the typed ProcedureHooks signatures above.
 *
 * The archived AppRouter is not wired to the Go control plane, so there is no
 * shared procedure type to import. This shape keeps trpc.<router>.<proc>.useQuery()
 * compiling with callback parameter inference (no implicit any) while remaining
 * open-ended on nested router names.
 */
type TrpcNode = ProcedureHooks & {
  [key: string]: TrpcNode;
};

export type TrpcRouterProxy = TrpcNode & {
  useUtils: () => any;
};

export const trpc: TrpcRouterProxy = createTrpcProxy() as TrpcRouterProxy;

export { resolveBase as resolveTrpcBaseUrl };
"""
    trpc.write_text(head + tail, encoding="utf-8")
    print("trpc.ts export block repaired")

# --- 2. integration-catalog.ts: add default returns after exhaustive switches ---
p = ROOT / "apps/web/src/app/dashboard/integrations/integration-catalog.ts"
t = p.read_text(encoding="utf-8")

# getInstallSurfaceOperatorAction ends with switch then closing brace at former 359-360
old1 = """        case 'mcp-client-sync':
            return {
                label: status === 'ready' ? 'Dashboard action' : 'Bring core online',
                value: status === 'ready' ? '/dashboard/mcp/settings' : 'pnpm run dev',
                detail: status === 'ready'
                    ? 'Open the MCP settings page to preview and write HyperCode-managed client configuration files.'
                    : 'Start HyperCode Core so the config sync page can generate and write managed MCP client configs.',
            };
    }
}"""
new1 = """        case 'mcp-client-sync':
            return {
                label: status === 'ready' ? 'Dashboard action' : 'Bring core online',
                value: status === 'ready' ? '/dashboard/mcp/settings' : 'pnpm run dev',
                detail: status === 'ready'
                    ? 'Open the MCP settings page to preview and write HyperCode-managed client configuration files.'
                    : 'Start HyperCode Core so the config sync page can generate and write managed MCP client configs.',
            };
        default:
            // Surface ids are a closed union today; keep a concrete fallback so
            // a future id cannot make this helper return undefined at runtime.
            return {
                label: 'Review surface',
                value: surface.buildHint,
                detail: 'No install step is recorded for this surface yet. Use the build hint to inspect what is available.',
            };
    }
}"""
if old1 in t:
    t = t.replace(old1, new1, 1)
    print("added default return to getInstallSurfaceOperatorAction")
else:
    print("getInstallSurfaceOperatorAction pattern not found")

old2 = """        case 'mcp-client-sync':
            if (status === 'ready') {
                return {
                    label: 'Open sync dashboard',
                    detail: 'Preview and write HyperCode-managed MCP configs into supported clients from the dashboard.',
                };
            }

            return {
                label: 'Start HyperCode Core',
                detail: 'Bring HyperCode Core online so it can generate and expose the managed MCP config source for client sync.',
            };
    }
}"""
new2 = """        case 'mcp-client-sync':
            if (status === 'ready') {
                return {
                    label: 'Open sync dashboard',
                    detail: 'Preview and write HyperCode-managed MCP configs into supported clients from the dashboard.',
                };
            }

            return {
                label: 'Start HyperCode Core',
                detail: 'Bring HyperCode Core online so it can generate and expose the managed MCP config source for client sync.',
            };
        default:
            return {
                label: 'Review surface',
                detail: 'No next step is recorded for this surface yet. Inspect the integrations page for the current status.',
            };
    }
}"""
if old2 in t:
    t = t.replace(old2, new2, 1)
    print("added default return to getInstallSurfaceNextStep")
else:
    print("getInstallSurfaceNextStep pattern not found")

p.write_text(t, encoding="utf-8")

# --- 3. logs/page.tsx title null -> undefined ---
p = ROOT / "apps/web/src/app/dashboard/logs/page.tsx"
t = p.read_text(encoding="utf-8")
t2 = t.replace("title={log.message}", "title={log.message ?? undefined}")
t2 = t2.replace("title={isError ? log.error : 'Success'}", "title={isError ? (log.error ?? undefined) : 'Success'}")
if t2 != t:
    p.write_text(t2, encoding="utf-8")
    print("logs/page.tsx title props normalized")
else:
    print("logs title props unchanged")

# --- 4. mcp/page.tsx preview.data possibly null ---
p = ROOT / "apps/web/src/app/dashboard/mcp/page.tsx"
t = p.read_text(encoding="utf-8")
old = "{preview.data.servers.length}</span> server{preview.data.servers.length === 1 ? '' : 's'}."
new = "{preview.data?.servers.length ?? 0}</span> server{(preview.data?.servers.length ?? 0) === 1 ? '' : 's'}."
if old in t:
    t = t.replace(old, new)
    p.write_text(t, encoding="utf-8")
    print("mcp preview.data null-guarded")
else:
    print("mcp preview pattern not found")
