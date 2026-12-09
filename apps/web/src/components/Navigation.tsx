"use client";

// Navigation — the live dashboard sidebar/topbar, driven by the uiparity engine.
//
// Unlike the archived static nav (which hardcoded CORE_NAV_ITEMS /
// LABS_NAV_ITEMS), this renders from GET /uiparity/{surface}/nav: the engine is
// the source of truth for which routes show and in what order. The ParitySwitch
// flips parity<->enhanced, and because visibility comes from the same state
// object the nav re-renders automatically — parity shows only competitor-
// equivalent routes; enhanced reveals our distinctive ones (council, director,
// chronicle, ...).

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useUIParity, type UINavItem } from "@/hooks/useUIParity";
import { ParitySwitch } from "@/components/ParitySwitch";

const GROUP_TITLES: Record<string, string> = {
    core: "",
    mcp: "MCP",
    labs: "Labs",
};

function groupItems(items: UINavItem[]): Array<[string, UINavItem[]]> {
    const order = ["core", "mcp", "labs"];
    const byGroup = new Map<string, UINavItem[]>();
    for (const it of items) {
        const list = byGroup.get(it.group) ?? [];
        list.push(it);
        byGroup.set(it.group, list);
    }
    // Preserve the engine's ordering within each group (already sorted by
    // group+order+id server-side); just bucket them here.
    return order
        .filter((g) => byGroup.has(g))
        .map((g) => [g, byGroup.get(g) as UINavItem[]]);
}

export function Navigation() {
    const pathname = usePathname() || "";
    const parity = useUIParity("web");
    const { state, loading, error } = parity;

    const isActive = (route: string) =>
        route === "/" ? pathname === "/" : pathname === route || pathname.startsWith(route + "/");

    const items = state?.visible ?? [];
    const groups = groupItems(items);

    return (
        <nav
            suppressHydrationWarning
            className="w-full bg-white dark:bg-zinc-900 border-b border-zinc-200 dark:border-zinc-800 px-6 py-3 flex items-center justify-between gap-4 sticky top-0 z-50"
        >
            <div className="flex items-center gap-4 min-w-0">
                <Link
                    href="/dashboard"
                    className="text-xl font-bold bg-gradient-to-r from-blue-500 to-purple-500 bg-clip-text text-transparent shrink-0"
                >
                    borg
                </Link>

                <div className="hidden lg:flex items-center gap-4 min-w-0 overflow-x-auto">
                    {loading && (
                        <span className="text-xs text-zinc-400" aria-live="polite">
                            Loading navigation…
                        </span>
                    )}
                    {error && (
                        <span
                            className="text-xs text-red-500"
                            role="alert"
                            title="Could not reach the uiparity control-plane API."
                        >
                            Navigation unavailable: {error}
                        </span>
                    )}
                    {!loading &&
                        !error &&
                        groups.map(([group, list]) => (
                            <div key={group} className="flex items-center gap-3">
                                {group !== "core" && (
                                    <span className="text-[10px] uppercase tracking-wide text-zinc-400">
                                        {GROUP_TITLES[group]}
                                    </span>
                                )}
                                {list.map((item) => (
                                    <Link
                                        key={item.id}
                                        href={item.route}
                                        title={item.description}
                                        aria-label={`${item.label}: ${item.description}`}
                                        suppressHydrationWarning
                                        className={`text-sm font-medium whitespace-nowrap transition-colors ${
                                            isActive(item.route)
                                                ? "text-blue-500"
                                                : "text-zinc-500 dark:text-zinc-400 hover:text-zinc-900 dark:hover:text-zinc-100"
                                        }`}
                                    >
                                        {item.label}
                                    </Link>
                                ))}
                            </div>
                        ))}
                </div>
            </div>

            <div className="flex items-center gap-3 shrink-0">
                {state && (
                    <span className="hidden sm:inline text-[10px] text-zinc-400">
                        {items.length} routes
                    </span>
                )}
                <ParitySwitch parity={parity} />
            </div>
        </nav>
    );
}
