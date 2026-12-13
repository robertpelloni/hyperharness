/**
 * Normalize raw `trpc.logs.*` payloads into the shapes the Logs dashboard renders.
 *
 * The Go control plane is the source of truth for execution history; these
 * helpers tolerate partial / legacy field names so the page can show real data
 * without lying when a field is absent.
 */

export type LogLevel = "info" | "warn" | "error";

export interface NormalizedLogEntry {
  id: string;
  timestamp: string;
  level: LogLevel;
  serverName: string;
  toolName: string;
  durationMs: number;
  message: string | null;
  error: string | null;
}

export interface NormalizedLogSummary {
  totals: {
    totalCalls: number;
    successRate: number;
    errorCount: number;
    avgDurationMs: number;
  };
  topTools: Array<{ name: string; count: number; errors: number }>;
}

const EMPTY_SUMMARY: NormalizedLogSummary = {
  totals: { totalCalls: 0, successRate: 0, errorCount: 0, avgDurationMs: 0 },
  topTools: [],
};

function asString(value: unknown, fallback = ""): string {
  if (typeof value === "string") return value;
  if (typeof value === "number" || typeof value === "boolean") return String(value);
  return fallback;
}

function asNumber(value: unknown, fallback = 0): number {
  if (typeof value === "number" && Number.isFinite(value)) return value;
  if (typeof value === "string" && value.trim() !== "") {
    const parsed = Number(value);
    if (Number.isFinite(parsed)) return parsed;
  }
  return fallback;
}

function toIso(value: unknown): string {
  if (typeof value === "number" && Number.isFinite(value)) {
    // Heuristic: values past year 2100 in ms are already epoch ms.
    return new Date(value).toISOString();
  }
  if (typeof value === "string" && value.trim()) {
    const parsed = new Date(value);
    if (!Number.isNaN(parsed.getTime())) return parsed.toISOString();
    return value;
  }
  return new Date(0).toISOString();
}

function normalizeLevel(value: unknown, entry: Record<string, unknown>): LogLevel {
  const raw = asString(value).toLowerCase();
  if (raw === "error" || raw === "warn" || raw === "warning" || raw === "info") {
    return raw === "warning" ? "warn" : (raw as LogLevel);
  }
  if (entry.error) return "error";
  if (raw === "debug" || raw === "trace") return "info";
  return "info";
}

export function normalizeLogEntries(input: unknown): NormalizedLogEntry[] {
  const list = Array.isArray(input)
    ? input
    : Array.isArray((input as { items?: unknown })?.items)
      ? ((input as { items: unknown[] }).items)
      : Array.isArray((input as { logs?: unknown })?.logs)
        ? ((input as { logs: unknown[] }).logs)
        : [];

  return list.map((raw, index) => {
    const entry = (raw && typeof raw === "object" ? raw : {}) as Record<string, unknown>;
    return {
      id: asString(entry.id ?? entry.logId ?? entry.uuid, `log-${index}`),
      timestamp: toIso(entry.timestamp ?? entry.ts ?? entry.time ?? entry.createdAt),
      level: normalizeLevel(entry.level ?? entry.severity, entry),
      serverName: asString(entry.serverName ?? entry.server ?? entry.mcpServer, "System"),
      toolName: asString(entry.toolName ?? entry.tool ?? entry.name, "unknown"),
      durationMs: asNumber(entry.durationMs ?? entry.duration ?? entry.elapsedMs, 0),
      message: entry.message == null ? null : asString(entry.message),
      error: entry.error == null ? null : asString(entry.error),
    };
  });
}

export function normalizeLogSummary(input: unknown): NormalizedLogSummary {
  if (!input || typeof input !== "object" || Array.isArray(input)) {
    return EMPTY_SUMMARY;
  }
  const record = input as Record<string, unknown>;
  const totalsRaw = (record.totals ?? record.summary ?? record) as Record<string, unknown>;
  const totalCalls = asNumber(totalsRaw.totalCalls ?? totalsRaw.calls ?? totalsRaw.total, 0);
  const errorCount = asNumber(totalsRaw.errorCount ?? totalsRaw.errors, 0);
  const successRateRaw = asNumber(totalsRaw.successRate, Number.NaN);
  const successRate = Number.isFinite(successRateRaw)
    ? successRateRaw
    : totalCalls > 0
      ? Math.round(((totalCalls - errorCount) / totalCalls) * 1000) / 10
      : 0;

  const topToolsRaw = Array.isArray(record.topTools)
    ? record.topTools
    : Array.isArray(record.tools)
      ? record.tools
      : [];

  const topTools = topToolsRaw
    .map((raw) => {
      const tool = (raw && typeof raw === "object" ? raw : {}) as Record<string, unknown>;
      return {
        name: asString(tool.name ?? tool.tool ?? tool.toolName, "unknown"),
        count: asNumber(tool.count ?? tool.calls, 0),
        errors: asNumber(tool.errors ?? tool.errorCount, 0),
      };
    })
    .filter((tool) => tool.name && tool.count > 0)
    .sort((a, b) => b.count - a.count);

  return {
    totals: {
      totalCalls,
      successRate,
      errorCount,
      avgDurationMs: asNumber(totalsRaw.avgDurationMs ?? totalsRaw.averageDurationMs, 0),
    },
    topTools,
  };
}

export function filterLogEntries(
  entries: NormalizedLogEntry[],
  searchQuery: string,
): NormalizedLogEntry[] {
  const q = searchQuery.trim().toLowerCase();
  if (!q) return entries;
  return entries.filter((entry) => {
    const haystack = [
      entry.serverName,
      entry.toolName,
      entry.message ?? "",
      entry.error ?? "",
    ]
      .join(" ")
      .toLowerCase();
    return haystack.includes(q);
  });
}

export function filterLogEntriesByLevel(
  entries: NormalizedLogEntry[],
  level: string,
): NormalizedLogEntry[] {
  if (!level || level === "all") return entries;
  const wanted = level === "warning" ? "warn" : level.toLowerCase();
  return entries.filter((entry) => entry.level === wanted);
}
