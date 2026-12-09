"use client";

// ParitySwitch — the dashboard control that flips the uiparity parity mode
// (parity <-> enhanced). It is a thin, self-describing wrapper over
// useUIParity().setMode so the sidebar and any other parity-aware surface
// re-render together when the mode changes. Zero-ambiguity affordance: the
// label states exactly what the toggle does, and it disables while a flip is
// in flight (with an explanatory title) rather than silently no-oping.

import { useState } from "react";
import type { UIParityMode, UseUIParity } from "@/hooks/useUIParity";

export type ParitySwitchProps = {
    /** The parity binding from useUIParity — supplies mode + setMode. */
    parity: UseUIParity;
    /** Optional className for layout placement in the host chrome. */
    className?: string;
};

const MODE_LABEL: Record<string, string> = {
    parity: "Parity view",
    enhanced: "Enhanced view",
    custom: "Custom profile",
    experimental: "Experimental",
};

export function ParitySwitch({ parity, className }: ParitySwitchProps) {
    const [busy, setBusy] = useState(false);
    const mode = parity.state?.mode ?? "parity";
    const next: UIParityMode = mode === "enhanced" ? "parity" : "enhanced";
    const busyTitle = "Switching view…";

    const onToggle = async () => {
        if (busy) return;
        setBusy(true);
        try {
            await parity.setMode(next);
        } finally {
            setBusy(false);
        }
    };

    return (
        <button
            type="button"
            role="switch"
            aria-checked={mode === "enhanced"}
            aria-label={`Switch to ${MODE_LABEL[next] ?? next} view`}
            title={
                busy
                    ? busyTitle
                    : `Currently ${MODE_LABEL[mode] ?? mode}. Click for ${MODE_LABEL[next] ?? next}.`
            }
            disabled={busy}
            onClick={onToggle}
            className={
                className ??
                "inline-flex items-center gap-2 rounded-md border border-zinc-300 dark:border-zinc-700 px-2.5 py-1 text-xs font-medium text-zinc-700 dark:text-zinc-200 hover:bg-zinc-100 dark:hover:bg-zinc-800 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            }
        >
            <span
                aria-hidden
                className={`h-3.5 w-3.5 rounded-full ${
                    mode === "enhanced" ? "bg-emerald-500" : "bg-zinc-400"
                }`}
            />
            {MODE_LABEL[mode] ?? mode}
        </button>
    );
}
