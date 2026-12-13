"use client";

// useUIParity — the frontend's view of the uiparity engine's dashboard-nav
// state. The Go engine (internal/uiparity) is the source of truth for which
// routes render and in what order under a given parity mode; this hook fetches
// that state and exposes a flip so the sidebar re-renders when the mode changes.
//
// Wire contract (GET /api/v1/uiparity/{surface}/nav):
//   { surface, mode, visible: NavItem[], hidden: NavItem[], all: NavItem[] }
// and (POST /api/v1/uiparity/{surface}/mode) with { mode } to flip parity|enhanced.

import { useCallback, useEffect, useState } from "react";

export type UINavItem = {
    id: string;
    route: string;
    label: string;
    group: string;
    description: string;
    surface: string;
    tier: string;
    order: number;
};

export type UIParityMode = "parity" | "enhanced" | "custom" | "experimental";

export type UINavState = {
    surface: string;
    mode: UIParityMode;
    visible: UINavItem[];
    hidden: UINavItem[];
    all: UINavItem[];
};

// The Go Fiber control plane serves /api/v1/uiparity/... . Override with
// NEXT_PUBLIC_CONTROL_PLANE_URL when the dashboard is served separately.
const BASE = process.env.NEXT_PUBLIC_CONTROL_PLANE_URL ?? "http://localhost:8080";

async function fetchNav(surface: string): Promise<UINavState> {
    const res = await fetch(`${BASE}/api/v1/uiparity/${surface}/nav`, { cache: "no-store" });
    if (!res.ok) {
        throw new Error(`uiparity nav ${surface}: HTTP ${res.status}`);
    }
    return (await res.json()) as UINavState;
}

async function postMode(surface: string, mode: UIParityMode): Promise<void> {
    const res = await fetch(`${BASE}/api/v1/uiparity/${surface}/mode`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ mode }),
    });
    if (!res.ok) {
        throw new Error(`uiparity mode ${surface}: HTTP ${res.status}`);
    }
}

export type UseUIParity = {
    state: UINavState | null;
    loading: boolean;
    error: string | null;
    /** Flip the parity mode and refetch so callers re-render. */
    setMode: (mode: UIParityMode) => Promise<void>;
    /** Re-read current nav state (e.g. after external changes). */
    refresh: () => Promise<void>;
};

export function useUIParity(surface = "web"): UseUIParity {
    const [state, setState] = useState<UINavState | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);

    const refresh = useCallback(async () => {
        try {
            setError(null);
            const next = await fetchNav(surface);
            setState(next);
        } catch (e) {
            setError(e instanceof Error ? e.message : String(e));
        } finally {
            setLoading(false);
        }
    }, [surface]);

    const setMode = useCallback(
        async (mode: UIParityMode) => {
            try {
                setError(null);
                await postMode(surface, mode);
                await refresh();
            } catch (e) {
                setError(e instanceof Error ? e.message : String(e));
            }
        },
        [surface, refresh],
    );

    useEffect(() => {
        void refresh();
    }, [refresh]);

    return { state, loading, error, setMode, refresh };
}
