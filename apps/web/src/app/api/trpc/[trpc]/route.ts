import { createHash } from 'node:crypto';
import { existsSync } from 'node:fs';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';

import { normalizeImportedServerType } from '../../../../lib/mcp-import';
import { resolveUpstreamBases } from '../../../../lib/trpc-upstream';
import {
  addContextFile,
  buildBillingStatus,
  buildContextPrompt,
  buildTaskStatus,
  buildTestsResultsList,
  clearContextFiles,
  readContextFiles,
  readTestsState,
  removeContextFile,
  startTestsRun,
  stopTestsRun,
} from '../dashboard-state';

export const runtime = 'nodejs';

// Async exec only â€” execFileSync blocks the Next.js event loop and stalls every
// in-flight request whenever a child process is slow under load.
const execFileAsync = promisify(execFile);

function resolveRepoRoot(): string {
  const candidates = [
    process.cwd(),
    path.resolve(process.cwd(), '..'),
    path.resolve(process.cwd(), '..', '..'),
  ];

  for (const candidate of candidates) {
    if (existsSync(path.join(candidate, 'mcp.jsonc')) || existsSync(path.join(candidate, 'mcp.json'))) {
      return candidate;
    }
  }

  for (const candidate of candidates) {
    if (existsSync(path.join(candidate, 'pnpm-workspace.yaml'))) {
      return candidate;
    }
  }

  return path.resolve(process.cwd(), '..', '..');
}

const LEGACY_REPO_ROOT = resolveRepoRoot();
const LEGACY_MCP_JSONC_PATH = path.join(LEGACY_REPO_ROOT, 'mcp.jsonc');
const LEGACY_MCP_JSON_PATH = path.join(LEGACY_REPO_ROOT, 'mcp.json');
const JSONC_HEADER = `// HyperCode MCP configuration\n// This file is HyperCode-owned and may include cached server metadata under mcpServers.<name>._meta.\n`;

function resolveHyperCodeConfigDir(): string {
  const configuredDir = process.env.HYPERCODE_CONFIG_DIR?.trim();
  if (configuredDir) {
    return configuredDir;
  }

  return path.join(os.homedir(), '.hypercode');
}

function resolvePrimaryMcpPaths(): { jsoncPath: string; jsonPath: string } {
  const configDir = resolveHyperCodeConfigDir();
  return {
    jsoncPath: path.join(configDir, 'mcp.jsonc'),
    jsonPath: path.join(configDir, 'mcp.json'),
  };
}

function resolveMcpReadCandidates(): Array<{ filePath: string; allowComments: boolean }> {
  const primaryPaths = resolvePrimaryMcpPaths();
  return [
    { filePath: primaryPaths.jsoncPath, allowComments: true },
    { filePath: primaryPaths.jsonPath, allowComments: false },
    { filePath: LEGACY_MCP_JSONC_PATH, allowComments: true },
    { filePath: LEGACY_MCP_JSON_PATH, allowComments: false },
  ];
}

type LocalMcpServerEntry = {
  command?: string;
  args?: string[];
  env?: Record<string, string>;
  url?: string;
  disabled?: boolean;
  description?: string | null;
  type?: 'STDIO' | 'SSE' | 'STREAMABLE_HTTP';
  bearerToken?: string;
  headers?: Record<string, string>;
  _meta?: {
    uuid?: string;
    status?: string;
    metadataSource?: string;
    toolCount?: number;
    lastSuccessfulBinaryLoadAt?: string | null;
    crashCount?: number;
    maxAttempts?: number;
  } | null;
};

type LocalMcpConfig = {
  mcpServers: Record<string, LocalMcpServerEntry>;
};

type LocalManagedServerRecord = {
  uuid: string;
  name: string;
  description: string | null;
  type: 'STDIO' | 'SSE' | 'STREAMABLE_HTTP';
  command: string | null;
  args: string[];
  env: Record<string, string>;
  url: string | null;
  bearerToken: string | null;
  headers: Record<string, string>;
  _meta: {
    uuid: string;
    status: string;
    metadataSource: string;
    toolCount: number;
    lastSuccessfulBinaryLoadAt: string | null;
    crashCount: number;
    maxAttempts: number;
  };
};

const LOCAL_COMPAT_METADATA_SOURCE = 'local-config-fallback';

const LEGACY_COMPAT_RESPONSE_KEYS = {
  'mcpServers.list': 'mcpServers.list',
  'mcp.listServers': 'mcpServers.list',
  'tools.list': 'tools.list',
  'mcp.listTools': 'tools.list',
  'mcp.getStatus': 'mcp.getStatus',
  'mcp.traffic': 'mcp.traffic',
  'session.list': 'session.list',
  'billing.getProviderQuotas': 'billing.getProviderQuotas',
  'billing.getFallbackChain': 'billing.getFallbackChain',
} as const;

type LegacyCompatProcedure = keyof typeof LEGACY_COMPAT_RESPONSE_KEYS;
type LegacyCompatResponseKey = typeof LEGACY_COMPAT_RESPONSE_KEYS[LegacyCompatProcedure];

const LOCAL_COMPAT_RESPONSE_KEYS = {
  ...LEGACY_COMPAT_RESPONSE_KEYS,
  startupStatus: 'startupStatus',
  'mcp.getWorkingSet': 'mcp.getWorkingSet',
  'mcp.getToolSelectionTelemetry': 'mcp.getToolSelectionTelemetry',
  'mcp.searchTools': 'mcp.searchTools',
  'mcp.getToolPreferences': 'mcp.getToolPreferences',
  'mcp.getJsoncEditor': 'mcp.getJsoncEditor',
  'mcpServers.get': 'mcpServers.get',
  'apiKeys.list': 'apiKeys.list',
  'savedScripts.list': 'savedScripts.list',
  'tools.detectCliHarnesses': 'tools.detectCliHarnesses',
  'tools.detectExecutionEnvironment': 'tools.detectExecutionEnvironment',
  'tools.detectInstallSurfaces': 'tools.detectInstallSurfaces',
  'expert.getStatus': 'expert.getStatus',
  'session.getState': 'session.getState',
  'agentMemory.stats': 'agentMemory.stats',
  'shell.getSystemHistory': 'shell.getSystemHistory',
  'serverHealth.check': 'serverHealth.check',
  // metrics.getStats: the live Fiber control plane has no /api/metrics/stats yet
  // (the full MetricsService lives in go_submodule_backup). Serve real process
  // heap/RSS/load from this Node runtime so the dashboard never 502s; event
  // series stay empty until the service is ported â€” zeros, not fiction.
  'metrics.getStats': 'metrics.getStats',
  'metrics.systemSnapshot': 'metrics.systemSnapshot',
  // Load-time dashboard reads with no live tRPC upstream (nothing listens on
  // :3100/:4001/:3847/:3001). Each page gets an honest empty/degraded shape
  // so it renders instead of 502-spinning on "Loadingâ€¦".
  'session.catalog': 'session.catalog',
  'session.logs': 'session.logs',
  'session.attachInfo': 'session.attachInfo',
  'session.health': 'session.health',
  'audit.list': 'audit.list',
  'autonomy.getLevel': 'autonomy.getLevel',
  'billing.getStatus': 'billing.getStatus',
  'billing.getCostHistory': 'billing.getCostHistory',
  'billing.getModelPricing': 'billing.getModelPricing',
  'billing.getTaskRoutingRules': 'billing.getTaskRoutingRules',
  'borgContext.list': 'borgContext.list',
  'borgContext.getPrompt': 'borgContext.getPrompt',
  'browser.status': 'browser.status',
  'commands.list': 'commands.list',
  'council.listSessions': 'council.listSessions',
  'directorConfig.get': 'directorConfig.get',
  'git.getStatus': 'git.getStatus',
  'git.getLog': 'git.getLog',
  'logs.list': 'logs.list',
  'logs.summary': 'logs.summary',
  'mcp.getWorkingSetEvictionHistory': 'mcp.getWorkingSetEvictionHistory',
  'memory.getAgentStats': 'memory.getAgentStats',
  'memory.getCrossSessionMemoryLinks': 'memory.getCrossSessionMemoryLinks',
  'memory.getMemoryTimelineWindow': 'memory.getMemoryTimelineWindow',
  'memory.getRecentObservations': 'memory.getRecentObservations',
  'memory.getRecentSessionSummaries': 'memory.getRecentSessionSummaries',
  'memory.getRecentUserPrompts': 'memory.getRecentUserPrompts',
  'memory.searchAgentMemory': 'memory.searchAgentMemory',
  'memory.searchMemoryPivot': 'memory.searchMemoryPivot',
  'memory.searchObservations': 'memory.searchObservations',
  'memory.searchSessionSummaries': 'memory.searchSessionSummaries',
  'memory.searchUserPrompts': 'memory.searchUserPrompts',
  'skills.list': 'skills.list',
  'tests.status': 'tests.status',
  'tests.results': 'tests.results',
  // Root-level (non-namespaced) procedures the director page polls.
  'getTaskStatus': 'getTaskStatus',
  // Integrations page external-client matrix (was a hard 502).
  'mcpServers.syncTargets': 'mcpServers.syncTargets',
} as const;

type LocalCompatProcedure = keyof typeof LOCAL_COMPAT_RESPONSE_KEYS;
type LocalCompatResponseKey = typeof LOCAL_COMPAT_RESPONSE_KEYS[LocalCompatProcedure];

const LEGACY_COMPAT_RESPONSES: Record<LegacyCompatResponseKey, unknown> = {
  'mcpServers.list': [],
  'tools.list': [],
  'mcp.getStatus': {
    initialized: false,
    serverCount: 0,
    toolCount: 0,
    connectedCount: 0,
  },
  'mcp.traffic': [],
  'session.list': [],
  'billing.getProviderQuotas': [],
  'billing.getFallbackChain': { chain: [] },
};

const LEGACY_MCP_PROCEDURES = new Set(Object.keys(LEGACY_COMPAT_RESPONSE_KEYS));
const LOCAL_COMPAT_PROCEDURES = new Set(Object.keys(LOCAL_COMPAT_RESPONSE_KEYS));
const LOCAL_OPERATOR_MUTATION_PROCEDURES = new Set([
  'savedScripts.create',
  'savedScripts.update',
  'savedScripts.delete',
  'savedScripts.execute',
]);
const LOCAL_MCP_MUTATION_PROCEDURES = new Set([
  'mcpServers.create',
  'mcpServers.update',
  'mcpServers.delete',
  'mcpServers.reloadMetadata',
  'mcpServers.clearMetadataCache',
  'serverHealth.reset',
]);
const LOCAL_COMPAT_MUTATION_PROCEDURES = new Set([
  ...LOCAL_MCP_MUTATION_PROCEDURES,
  ...LOCAL_OPERATOR_MUTATION_PROCEDURES,
]);
// Dashboard-state mutations backed by data/*.json stores (see dashboard-state.ts).
const LOCAL_DASHBOARD_STATE_MUTATION_PROCEDURES = new Set([
  'borgContext.add',
  'borgContext.remove',
  'borgContext.clear',
  'tests.start',
  'tests.stop',
]);

const LEGACY_MCP_SERVERS_LIST_PROCEDURES = [
  'mcpServers.list',
  'frontend.mcpServers.list',
  'frontend.frontend.mcpServers.list',
] as const;

const LEGACY_MCP_BULK_IMPORT_PROCEDURES = [
  'mcpServers.bulkImport',
  'frontend.mcpServers.bulkImport',
  'frontend.frontend.mcpServers.bulkImport',
] as const;

function getLegacyCompatResponseKey(procedureName: string): LegacyCompatResponseKey | null {
  return LEGACY_COMPAT_RESPONSE_KEYS[procedureName as LegacyCompatProcedure] ?? null;
}

function getLocalCompatResponseKey(procedureName: string): LocalCompatResponseKey | null {
  return LOCAL_COMPAT_RESPONSE_KEYS[procedureName as LocalCompatProcedure] ?? null;
}

function buildUpstreamUrl(req: Request, upstreamBase: string): URL {
  const incomingUrl = new URL(req.url);
  const normalizedBase = upstreamBase.replace(/\/$/, '');
  const pathMatch = incomingUrl.pathname.match(/\/api\/trpc\/?(.*)$/);
  const procedurePath = pathMatch?.[1] ? `/${pathMatch[1]}` : '';
  const upstreamUrl = new URL(`${normalizedBase}${procedurePath}`);
  upstreamUrl.search = incomingUrl.search;

  if (isBulkImportRequest(req)) {
    upstreamUrl.searchParams.delete('batch');
  }

  return upstreamUrl;
}

function getProcedureNames(req: Request): string[] {
  const incomingUrl = new URL(req.url);
  const pathMatch = incomingUrl.pathname.match(/\/api\/trpc\/?(.*)$/);
  const procedureSegment = pathMatch?.[1] ?? '';

  if (!procedureSegment) {
    return [];
  }

  return procedureSegment
    .split(',')
    .map((name) => name.trim())
    .filter(Boolean);
}

function isLegacyMcpRequest(req: Request): boolean {
  const procedures = getProcedureNames(req);
  return procedures.length > 0 && procedures.every((name) => LEGACY_MCP_PROCEDURES.has(name));
}

function canFallbackLocally(req: Request): boolean {
  const procedures = getProcedureNames(req);
  return procedures.length > 0 && procedures.every((name) =>
    LOCAL_COMPAT_PROCEDURES.has(name) ||
    LOCAL_COMPAT_MUTATION_PROCEDURES.has(name) ||
    LOCAL_DASHBOARD_STATE_MUTATION_PROCEDURES.has(name) ||
    name === 'mcpServers.bulkImport',
  );
}

function buildLocalServerUuid(name: string, persistedUuid?: string | null): string {
  const normalizedPersistedUuid = persistedUuid?.trim();
  if (normalizedPersistedUuid) {
    return normalizedPersistedUuid;
  }

  return `local-${createHash('sha256').update(name.trim().toLowerCase()).digest('hex').slice(0, 24)}`;
}

function sanitizeNumericMetadata(value: unknown, fallback = 0): number {
  return typeof value === 'number' && Number.isFinite(value) ? value : fallback;
}

function buildLocalServerMeta(
  name: string,
  server: LocalMcpServerEntry,
  overrides?: Partial<LocalManagedServerRecord['_meta']>,
): LocalManagedServerRecord['_meta'] {
  const existing = server._meta ?? {};
  const uuid = buildLocalServerUuid(name, overrides?.uuid ?? existing.uuid ?? null);
  const nextStatus = typeof (overrides?.status ?? existing.status) === 'string'
    ? String(overrides?.status ?? existing.status).trim() || (server.disabled ? 'disabled' : 'pending')
    : (server.disabled ? 'disabled' : 'pending');

  return {
    uuid,
    status: nextStatus,
    metadataSource: typeof (overrides?.metadataSource ?? existing.metadataSource) === 'string'
      ? String(overrides?.metadataSource ?? existing.metadataSource).trim() || LOCAL_COMPAT_METADATA_SOURCE
      : LOCAL_COMPAT_METADATA_SOURCE,
    toolCount: sanitizeNumericMetadata(overrides?.toolCount ?? existing.toolCount, 0),
    lastSuccessfulBinaryLoadAt: overrides?.lastSuccessfulBinaryLoadAt ?? existing.lastSuccessfulBinaryLoadAt ?? null,
    crashCount: sanitizeNumericMetadata(overrides?.crashCount ?? existing.crashCount, 0),
    maxAttempts: sanitizeNumericMetadata(overrides?.maxAttempts ?? existing.maxAttempts, 0),
  };
}

function buildLocalManagedServerRecord(name: string, server: LocalMcpServerEntry): LocalManagedServerRecord {
  const type = server.type ?? normalizeImportedServerType({
    type: undefined,
    url: typeof server.url === 'string' ? server.url : undefined,
  });
  const meta = buildLocalServerMeta(name, server);

  return {
    uuid: meta.uuid,
    name,
    description: server.description ?? null,
    type,
    command: server.command ?? null,
    args: Array.isArray(server.args) ? server.args.filter((arg): arg is string => typeof arg === 'string') : [],
    env: server.env ?? {},
    url: server.url ?? null,
    bearerToken: server.bearerToken ?? null,
    headers: server.headers ?? {},
    _meta: meta,
  };
}

function findLocalServerByUuid(config: LocalMcpConfig, uuid: string): { name: string; server: LocalMcpServerEntry } | null {
  for (const [name, server] of Object.entries(config.mcpServers)) {
    if (buildLocalServerUuid(name, server._meta?.uuid ?? null) === uuid) {
      return { name, server }; 
    }
  }

  return null;
}

function upsertLocalServerMeta(
  config: LocalMcpConfig,
  name: string,
  overrides?: Partial<LocalManagedServerRecord['_meta']>,
): LocalManagedServerRecord['_meta'] {
  const server = config.mcpServers[name];
  const meta = buildLocalServerMeta(name, server, overrides);
  server._meta = meta;
  return meta;
}

function extractTrpcData(payload: unknown): unknown {
  if (!payload || typeof payload !== 'object') {
    return undefined;
  }

  const maybeResult = (payload as { result?: { data?: unknown } }).result;
  const data = maybeResult?.data;
  if (!data || typeof data !== 'object') {
    return data;
  }

  const maybeJson = (data as { json?: unknown }).json;
  return maybeJson ?? data;
}

function normalizeServerList(data: unknown): unknown[] {
  if (Array.isArray(data)) {
    return data;
  }

  if (data && typeof data === 'object') {
    const maybeEnvelope = data as { success?: boolean; data?: unknown[] };
    if (Array.isArray(maybeEnvelope.data) && maybeEnvelope.success !== false) {
      return maybeEnvelope.data;
    }
  }

  return [];
}

function buildStatusFromServers(servers: unknown[]): {
  initialized: boolean;
  serverCount: number;
  toolCount: number;
  connectedCount: number;
} {
  const connectedCount = servers.filter((server) => {
    if (!server || typeof server !== 'object') {
      return false;
    }

    const row = server as { error_status?: unknown; status?: unknown };
    if (typeof row.status === 'string' && row.status.toLowerCase() === 'connected') {
      return true;
    }

    return row.error_status === 'NONE';
  }).length;

  return {
    initialized: true,
    serverCount: servers.length,
    toolCount: 0,
    connectedCount,
  };
}

function stripJsonComments(content: string): string {
  let result = '';
  let inString = false;
  let stringDelimiter = '"';
  let isEscaped = false;

  for (let index = 0; index < content.length; index += 1) {
    const current = content[index];
    const next = content[index + 1];

    if (inString) {
      result += current;

      if (isEscaped) {
        isEscaped = false;
        continue;
      }

      if (current === '\\') {
        isEscaped = true;
        continue;
      }

      if (current === stringDelimiter) {
        inString = false;
      }

      continue;
    }

    if (current === '"' || current === "'") {
      inString = true;
      stringDelimiter = current;
      result += current;
      continue;
    }

    if (current === '/' && next === '/') {
      while (index < content.length && content[index] !== '\n') {
        index += 1;
      }

      if (index < content.length) {
        result += content[index];
      }

      continue;
    }

    if (current === '/' && next === '*') {
      index += 2;

      while (index < content.length && !(content[index] === '*' && content[index + 1] === '/')) {
        index += 1;
      }

      index += 1;
      continue;
    }

    result += current;
  }

  return result;
}

function stripTrailingCommas(content: string): string {
  return content.replace(/,\s*([}\]])/g, '$1');
}

function parseLocalMcpConfig(raw: string, allowComments: boolean): LocalMcpConfig {
  const source = allowComments ? stripTrailingCommas(stripJsonComments(raw)) : raw;
  const parsed = JSON.parse(source) as LocalMcpConfig;

  return {
    mcpServers: parsed?.mcpServers && typeof parsed.mcpServers === 'object' ? parsed.mcpServers : {},
  };
}

async function loadLocalMcpConfig(): Promise<LocalMcpConfig> {
  let lastParseError: unknown;

  for (const { filePath, allowComments } of resolveMcpReadCandidates()) {
    try {
      const raw = await fs.readFile(filePath, 'utf-8');
      return parseLocalMcpConfig(raw, allowComments);
    } catch (error) {
      const errorCode = (error as NodeJS.ErrnoException).code;
      if (errorCode === 'ENOENT') {
        continue;
      }

      if (error instanceof SyntaxError) {
        lastParseError = error;
        continue;
      }

      throw error;
    }
  }

  if (lastParseError) {
    console.warn('[trpc route] Falling back to empty/local MCP config after parse failure:', lastParseError);
  }

  return { mcpServers: {} };
}

async function writeLocalMcpConfig(config: LocalMcpConfig): Promise<void> {
  const { jsoncPath, jsonPath } = resolvePrimaryMcpPaths();
  await fs.mkdir(path.dirname(jsoncPath), { recursive: true });

  await Promise.all([
    fs.writeFile(jsoncPath, `${JSONC_HEADER}${JSON.stringify(config, null, 2)}\n`, 'utf-8'),
    fs.writeFile(jsonPath, `${JSON.stringify({ mcpServers: config.mcpServers }, null, 2)}\n`, 'utf-8'),
  ]);
}

async function readLocalMcpSource(): Promise<{ path: string; content: string }> {
  const primaryPaths = resolvePrimaryMcpPaths();

  for (const { filePath } of resolveMcpReadCandidates()) {
    try {
      const content = await fs.readFile(filePath, 'utf-8');
      return { path: filePath, content };
    } catch (error) {
      const errorCode = (error as NodeJS.ErrnoException).code;
      if (errorCode === 'ENOENT') {
        continue;
      }

      throw error;
    }
  }

  return {
    path: primaryPaths.jsoncPath,
    content: `${JSONC_HEADER}${JSON.stringify({ mcpServers: {} }, null, 2)}\n`,
  };
}

function mapConfigToServerList(config: LocalMcpConfig): unknown[] {
  return Object.entries(config.mcpServers).map(([name, server]) => {
    const managedServer = buildLocalManagedServerRecord(name, server);

    return {
      uuid: managedServer.uuid,
      name,
      status: server.disabled ? 'disabled' : 'configured',
      toolCount: managedServer._meta.toolCount,
      config: {
        command: server.command ?? server.url ?? 'configured',
        args: server.args ?? [],
        env: Object.keys(server.env ?? {}),
      },
      _meta: managedServer._meta,
    };
  });
}

function buildLocalStartupStatus(servers: unknown[]): {
  status: 'starting' | 'degraded';
  ready: false;
  summary: string;
  checks: {
    mcpAggregator: {
      ready: boolean;
      initialization: 'compat-fallback';
      serverCount: number;
      connectedCount: number;
      persistedServerCount: number;
      persistedToolCount: number;
      configuredServerCount: number;
      liveReady: boolean;
      advertisedServerCount: number;
      advertisedToolCount: number;
      advertisedAlwaysOnServerCount: number;
      advertisedAlwaysOnToolCount: number;
      inventoryReady: false;
      warmupInProgress: true;
    };
    configSync: {
      ready: boolean;
      status: {
        inProgress: false;
        lastCompletedAt: null;
        lastServerCount: number;
        lastToolCount: number;
      };
    };
    sessionSupervisor: {
      ready: false;
      sessionCount: number;
      restore: null;
    };
    browser: {
      ready: false;
      active: false;
      pageCount: number;
    };
    memory: {
      ready: false;
      initialized: false;
      agentMemory: false;
    };
    extensionBridge: {
      ready: false;
      acceptingConnections: false;
      clientCount: number;
      hasConnectedClients: false;
      clients: never[];
      supportedCapabilities: never[];
      supportedHookPhases: never[];
    };
    executionEnvironment: {
      ready: false;
      preferredShellId: null;
      preferredShellLabel: null;
      shellCount: number;
      verifiedShellCount: number;
      toolCount: number;
      verifiedToolCount: number;
      harnessCount: number;
      verifiedHarnessCount: number;
      supportsPowerShell: false;
      supportsPosixShell: false;
      notes: never[];
    };
  };
} {
  const status = buildStatusFromServers(servers);
  const serverCount = status.serverCount;
  const connectedCount = status.connectedCount;

  return {
    status: serverCount > 0 ? 'degraded' : 'starting',
    ready: false,
    summary: serverCount > 0
      ? `Using local MCP config fallback for ${serverCount} configured server(s); live startup telemetry is unavailable.`
      : 'No live HyperCode core upstream is available yet; showing local compatibility fallback.',
    checks: {
      mcpAggregator: {
        ready: serverCount > 0,
        liveReady: serverCount > 0,
        initialization: 'compat-fallback',
        serverCount,
        connectedCount,
        persistedServerCount: serverCount,
        persistedToolCount: 0,
        configuredServerCount: serverCount,
        advertisedServerCount: serverCount,
        advertisedToolCount: 0,
        advertisedAlwaysOnServerCount: 0,
        advertisedAlwaysOnToolCount: 0,
        inventoryReady: false,
        warmupInProgress: true,
      },
      configSync: {
        ready: serverCount > 0,
        status: {
          inProgress: false,
          lastCompletedAt: null,
          lastServerCount: serverCount,
          lastToolCount: 0,
        },
      },
      sessionSupervisor: {
        ready: false,
        sessionCount: 0,
        restore: null,
      },
      browser: {
        ready: false,
        active: false,
        pageCount: 0,
      },
      memory: {
        ready: false,
        initialized: false,
        agentMemory: false,
      },
      extensionBridge: {
        ready: false,
        acceptingConnections: false,
        clientCount: 0,
        hasConnectedClients: false,
        clients: [],
        supportedCapabilities: [],
        supportedHookPhases: [],
      },
      executionEnvironment: {
        ready: false,
        preferredShellId: null,
        preferredShellLabel: null,
        shellCount: 0,
        verifiedShellCount: 0,
        toolCount: 0,
        verifiedToolCount: 0,
        harnessCount: 0,
        verifiedHarnessCount: 0,
        supportsPowerShell: false,
        supportsPosixShell: false,
        notes: [],
      },
    },
  };
}

function resolveNativeStatusBases(): string[] {
  return Array.from(new Set(
    resolveUpstreamBases()
      .map((base) => base.replace(/\/trpc\/?$/i, '').trim())
      .filter(Boolean),
  ));
}

async function fetchNativeControlPlaneData<T>(endpointPath: string, init?: RequestInit): Promise<T | null> {
  for (const base of resolveNativeStatusBases()) {
    try {
      const response = await fetch(`${base}${endpointPath}`, {
        cache: 'no-store',
        ...init,
      });
      if (!response.ok) {
        continue;
      }

      const payload = await response.json() as { success?: unknown; data?: unknown };
      if (payload.success !== true) {
        continue;
      }

      return (payload.data as T | undefined) ?? null;
    } catch {
      // Try the next native control-plane base.
    }
  }

  return null;
}

async function fetchProcedureData(
  upstreamBases: string[],
  headers: Headers,
  procedureNames: string[],
): Promise<unknown | undefined> {
  for (const upstreamBase of upstreamBases) {
    for (const procedureName of procedureNames) {
      const normalizedBase = upstreamBase.replace(/\/$/, '');
      const procedureUrl = new URL(`${normalizedBase}/${procedureName}`);
      procedureUrl.searchParams.set('input', '{}');

      try {
        const response = await fetch(procedureUrl, {
          method: 'GET',
          headers,
        });

        if (!response.ok) {
          continue;
        }

        const json = await response.json();
        return extractTrpcData(json);
      } catch {
        // Try next candidate URL.
      }
    }
  }

  return undefined;
}

async function tryResolveLegacyMcpResponse(
  req: Request,
  upstreamBases: string[],
  headers: Headers,
): Promise<Response | null> {
  if (!isLegacyMcpRequest(req)) {
    return null;
  }

  const procedures = getProcedureNames(req);
  const isBatch = new URL(req.url).searchParams.get('batch') === '1';

  const rawServers = await fetchProcedureData(upstreamBases, headers, [...LEGACY_MCP_SERVERS_LIST_PROCEDURES]);
  const localConfig = await loadLocalMcpConfig();
  const normalizedServers = normalizeServerList(rawServers);
  const effectiveServers = normalizedServers.length > 0 ? normalizedServers : mapConfigToServerList(localConfig);
  const status = buildStatusFromServers(effectiveServers);

  const dataByResponseKey: Record<LegacyCompatResponseKey, unknown> = {
    'mcpServers.list': effectiveServers,
    'tools.list': LEGACY_COMPAT_RESPONSES['tools.list'],
    'mcp.getStatus': status,
    'mcp.traffic': LEGACY_COMPAT_RESPONSES['mcp.traffic'],
    'session.list': LEGACY_COMPAT_RESPONSES['session.list'],
    'billing.getProviderQuotas': LEGACY_COMPAT_RESPONSES['billing.getProviderQuotas'],
    'billing.getFallbackChain': LEGACY_COMPAT_RESPONSES['billing.getFallbackChain'],
  };

  if (!procedures.every((name) => getLegacyCompatResponseKey(name))) {
    return null;
  }

  const entries = procedures.map((procedureName) => ({
    result: {
      data: dataByResponseKey[getLegacyCompatResponseKey(procedureName) ?? 'mcp.getStatus'],
    },
  }));

  return new Response(JSON.stringify(isBatch ? entries : entries[0]), {
    status: 200,
    headers: {
      'content-type': 'application/json',
      'x-hypercode-trpc-compat': 'legacy-mcp-dashboard-bridge',
    },
  });
}

function buildLegacyCompatResponse(req: Request): Response | null {
  return null;
}

async function buildPreferredSavedScriptsList(): Promise<unknown[]> {
  const scripts = await fetchNativeControlPlaneData<unknown[]>('/api/scripts');
  return Array.isArray(scripts) ? scripts : [];
}

// ---------------------------------------------------------------------------
// Fiber control-plane proxy (:8080) â€” real telemetry, no fabricated data.
// The Go `hyperharness serve` plane is the source of truth for supervised
// sessions (SQLite-backed /api/v1/sessions). Plain JSON, no {success,data}
// envelope, so this is a separate fetcher from fetchNativeControlPlaneData.
// ---------------------------------------------------------------------------

function resolveFiberBases(): string[] {
  const fromEnv = process.env.HYPERCODE_CONTROL_PLANE_URL;
  const bases = [
    fromEnv ?? 'http://127.0.0.1:8080',
    'http://localhost:8080',
  ];
  return Array.from(new Set(bases.filter(Boolean)));
}

async function fetchFiberJson<T>(endpointPath: string): Promise<T | null> {
  for (const base of resolveFiberBases()) {
    try {
      const response = await fetch(`${base}${endpointPath}`, {
        cache: 'no-store',
        // A hung control plane must not stall the dashboard read.
        signal: AbortSignal.timeout(2500),
      });
      if (!response.ok) continue;
      return (await response.json()) as T;
    } catch {
      // Plane down or unreachable â€” try the next base.
    }
  }
  return null;
}

/** Real supervised sessions from the Fiber plane's SQLite store. */
async function buildRealSessionList(): Promise<unknown[]> {
  const payload = await fetchFiberJson<{ sessions?: unknown[] }>('/api/v1/sessions');
  return Array.isArray(payload?.sessions) ? payload.sessions : [];
}

/**
 * Real Edge CDP attachment state from the local DevTools endpoint.
 * Counts actual `type: 'page'` targets — not a guessed number.
 */
async function buildRealBrowserStatus(): Promise<unknown> {
  const fromEnv = process.env.HYPERCODE_CDP_URL;
  const bases = Array.from(
    new Set([fromEnv ?? 'http://127.0.0.1:9222', 'http://localhost:9222'].filter(Boolean)),
  );
  for (const base of bases) {
    try {
      const response = await fetch(`${base}/json/list`, {
        cache: 'no-store',
        // A hung DevTools endpoint must not stall the dashboard read.
        signal: AbortSignal.timeout(2500),
      });
      if (!response.ok) continue;
      const targets = (await response.json()) as Array<{ type?: string }>;
      const pageCount = Array.isArray(targets)
        ? targets.filter((t) => t?.type === 'page').length
        : 0;
      return { connected: true, pageCount, source: 'local-cdp-probe' };
    } catch {
      // CDP not reachable on this base — try the next.
    }
  }
  return { connected: false, pageCount: 0, source: 'compat-fallback' };
}

/** Real Fiber control-plane health from `/health`. */
async function buildRealSessionHealth(): Promise<unknown> {
  const payload = await fetchFiberJson<{ daemon?: string; status?: string; version?: string }>('/health');
  if (payload && typeof payload.status === 'string') {
    return {
      status: payload.status,
      daemon: payload.daemon ?? 'fiber',
      version: payload.version ?? null,
      source: 'fiber-/health',
    };
  }
  return { status: 'unavailable', source: 'compat-fallback' };
}

// Known session-capable CLI harnesses we detect on PATH. Ids match the
// session-create-dialog catalog contract (id/name/command/category/...).
interface DetectedHarness {
  id: string;
  name: string;
  command: string;
  homepage: string;
  category: 'cli' | 'cloud' | 'editor';
  sessionCapable: boolean;
  installed: boolean;
  resolvedPath: string | null;
  version: string | null;
  detectionError: string | null;
}

const KNOWN_HARNESS_BINARIES: Array<{ id: string; name: string; command: string; homepage: string; category: DetectedHarness['category'] }> = [
  { id: 'claude-code', name: 'Claude Code', command: 'claude', homepage: 'https://claude.ai/code', category: 'cli' },
  { id: 'codex', name: 'Codex CLI', command: 'codex', homepage: 'https://github.com/openai/codex', category: 'cli' },
  { id: 'gemini-cli', name: 'Gemini CLI', command: 'gemini', homepage: 'https://github.com/google-gemini/gemini-cli', category: 'cli' },
  { id: 'aider', name: 'Aider', command: 'aider', homepage: 'https://aider.chat', category: 'cli' },
  { id: 'opencode', name: 'OpenCode', command: 'opencode', homepage: 'https://opencode.ai', category: 'cli' },
  { id: 'goose', name: 'Goose', command: 'goose', homepage: 'https://block.github.io/goose', category: 'cli' },
  { id: 'crush', name: 'Crush', command: 'crush', homepage: 'https://github.com/charmbracelet/crush', category: 'cli' },
  { id: 'qwen-code', name: 'Qwen Code', command: 'qwen', homepage: 'https://github.com/QwenLM/qwen-code', category: 'cli' },
  { id: 'copilot-cli', name: 'GitHub Copilot CLI', command: 'copilot', homepage: 'https://github.com/features/copilot', category: 'cli' },
  { id: 'amazon-q', name: 'Amazon Q Developer CLI', command: 'q', homepage: 'https://aws.amazon.com/q/developer', category: 'cli' },
];

async function detectHarnessBinary(command: string): Promise<{ installed: boolean; resolvedPath: string | null; error: string | null }> {
  try {
    const { stdout } = await execFileAsync('where', [command], {
      encoding: 'utf8',
      timeout: 3000,
      windowsHide: true,
    });
    const first = stdout.trim().split('\n').map((l) => l.trim()).filter(Boolean)[0];
    return { installed: Boolean(first), resolvedPath: first ?? null, error: null };
  } catch {
    // `where` exits non-zero when the binary is absent â€” that is a clean miss.
    return { installed: false, resolvedPath: null, error: null };
  }
}

/** Real PATH detection of session-capable CLI harnesses. */
async function buildRealHarnessCatalog(): Promise<DetectedHarness[]> {
  return Promise.all(KNOWN_HARNESS_BINARIES.map(async (spec) => {
    const detection = await detectHarnessBinary(spec.command);
    return {
      id: spec.id,
      name: spec.name,
      command: spec.command,
      homepage: spec.homepage,
      category: spec.category,
      sessionCapable: true,
      installed: detection.installed,
      resolvedPath: detection.resolvedPath,
      version: null,
      detectionError: detection.error,
    };
  }));
}

// ---------------------------------------------------------------------------
// Local git telemetry (compat fallback for git.getStatus / git.getLog).
// Real `git log` / `git status --porcelain` output â€” never fabricated history.
// ---------------------------------------------------------------------------

interface LocalGitCommit {
  hash: string;
  shortHash: string;
  subject: string;
  author: string;
  date: string;
  body: string;
}

interface LocalGitStatus {
  branch: string;
  ahead: number;
  behind: number;
  staged: string[];
  unstaged: string[];
  untracked: string[];
  conflicted: string[];
  clean: boolean;
}

/** Run a git command with a short timeout. Returns null on any failure. */
async function runGit(args: string[], timeoutMs = 3000): Promise<string | null> {
  try {
    const { stdout } = await execFileAsync('git', args, {
      cwd: resolveRepoRoot(),
      encoding: 'utf8',
      timeout: timeoutMs,
      windowsHide: true,
    });
    return stdout;
  } catch {
    return null;
  }
}

const GIT_PRETTY_SEP = '||GITSEP||';

async function buildLocalGitLog(limit = 20): Promise<LocalGitCommit[]> {
  const fmt = ['%H', '%h', '%s', '%an', '%aI', '%b'].join(GIT_PRETTY_SEP);
  const out = await runGit(['log', `-n${Math.max(1, Math.min(100, limit))}`, `--pretty=format:${fmt}`]);
  if (!out) return [];
  return out
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.length > 0)
    .map((line) => {
      const parts = line.split(GIT_PRETTY_SEP);
      return {
        hash: parts[0] ?? '',
        shortHash: parts[1] ?? '',
        subject: parts[2] ?? '',
        author: parts[3] ?? '',
        date: parts[4] ?? '',
        body: (parts[5] ?? '').trim(),
      };
    })
    .filter((c) => c.hash.length > 0);
}

async function buildLocalGitStatus(): Promise<LocalGitStatus> {
  const branch = ((await runGit(['rev-parse', '--abbrev-ref', 'HEAD'])) ?? 'unknown').trim();

  // ahead/behind vs origin/<branch>; falls back to 0/0 if no upstream is set.
  let ahead = 0;
  let behind = 0;
  const ab = await runGit(['rev-list', '--left-right', '--count', `HEAD...@{upstream}`]);
  if (ab) {
    const m = ab.trim().split(/\s+/);
    if (m.length >= 2) {
      ahead = Number.parseInt(m[0] ?? '0', 10) || 0;
      behind = Number.parseInt(m[1] ?? '0', 10) || 0;
    }
  }

  const staged: string[] = [];
  const unstaged: string[] = [];
  const untracked: string[] = [];
  const conflicted: string[] = [];

  // -uno hides untracked-as-unstaged noise from submodules; we collect ?? separately.
  const porcelain = await runGit(['status', '--porcelain', '-uall']);
  if (porcelain) {
    for (const line of porcelain.split('\n')) {
      if (!line || line.length < 4) continue;
      const code = line.slice(0, 2);
      const file = line.slice(3).trim();
      if (code === '??') {
        untracked.push(file);
      } else if (code === 'AA' || code === 'DD' || code === 'UU' || code === 'AU' || code === 'UA' || code === 'DU' || code === 'UD') {
        conflicted.push(file);
      } else {
        if (code[0] && code[0] !== ' ' && code[0] !== '?') staged.push(file);
        if (code[1] && code[1] !== ' ' && code[1] !== '?') unstaged.push(file);
      }
    }
  }

  return {
    branch,
    ahead,
    behind,
    staged,
    unstaged,
    untracked,
    conflicted,
    clean: staged.length === 0 && unstaged.length === 0 && untracked.length === 0 && conflicted.length === 0,
  };
}

function buildLocalMetricsStats(): unknown {
  const mem = process.memoryUsage();
  const load = os.loadavg();
  return {
    windowMs: 3600000,
    totalEvents: 0,
    counts: {},
    averages: {
      memoryHeap: mem.heapUsed,
      memoryRss: mem.rss,
      systemLoad: load[0] ?? 0,
    },
    counters: {},
    gauges: {},
    histograms: {},
    series: [],
  };
}

// Real execution logs from the Go control plane's NDJSON sink (`hyperharness.log`).
// Entries are `{level,timestamp,caller,msg}`; the logs-page normalizers accept
// this shape. The file is tailed (2 MB cap) so a runaway log cannot OOM the route.
type RealLogEntry = {
  id: string;
  timestamp: string;
  level: string;
  serverName: string;
  toolName: string;
  durationMs: number;
  message: string | null;
  error: string | null;
};

type RealLogsResult = {
  list: RealLogEntry[];
  summary: {
    totals: { totalCalls: number; successRate: number; errorCount: number; avgDurationMs: number };
    topTools: Array<{ name: string; count: number; errors: number }>;
    source: string;
  };
};

function resolveLogFilePath(): string {
  const fromEnv = process.env.HYPERHARNESS_LOG?.trim();
  if (fromEnv) return fromEnv;
  return path.join(LEGACY_REPO_ROOT, 'hyperharness.log');
}

async function buildRealLogs(limit = 100): Promise<RealLogsResult> {
  const empty: RealLogsResult = {
    list: [],
    summary: {
      totals: { totalCalls: 0, successRate: 0, errorCount: 0, avgDurationMs: 0 },
      topTools: [],
      source: 'hyperharness.log',
    },
  };

  const logPath = resolveLogFilePath();
  let raw = '';
  try {
    const stat = await fs.stat(logPath);
    const maxBytes = 2 * 1024 * 1024;
    if (stat.size > maxBytes) {
      const handle = await fs.open(logPath, 'r');
      try {
        const buf = Buffer.alloc(maxBytes);
        await handle.read(buf, 0, maxBytes, stat.size - maxBytes);
        raw = buf.toString('utf8');
      } finally {
        await handle.close();
      }
    } else {
      raw = await fs.readFile(logPath, 'utf8');
    }
  } catch {
    return empty;
  }

  const entries: RealLogEntry[] = [];
  for (const line of raw.split('\n')) {
    const trimmed = line.trim();
    if (!trimmed.startsWith('{')) continue;
    let obj: Record<string, unknown>;
    try {
      obj = JSON.parse(trimmed) as Record<string, unknown>;
    } catch {
      continue;
    }
    const levelRaw = String(obj.level ?? 'info').toLowerCase();
    const level = levelRaw === 'warning' ? 'warn' : levelRaw;
    const msg = obj.msg == null ? null : String(obj.msg);
    const caller = obj.caller == null ? '' : String(obj.caller);
    // caller looks like "cmd/serve.go:497" — package is the closest thing to a
    // server name; a "[Tag] rest" msg prefix is the closest thing to a tool name.
    const serverName = caller.split('/')[0] || 'hyperharness';
    let toolName = caller || 'unknown';
    let message = msg;
    const bracket = msg?.match(/^\[([^\]]+)\]\s*([\s\S]*)$/);
    if (bracket) {
      toolName = bracket[1] || toolName;
      message = bracket[2] ?? msg;
    }
    entries.push({
      id: `log-${entries.length}`,
      timestamp: String(obj.timestamp ?? obj.time ?? ''),
      level,
      serverName,
      toolName,
      durationMs: 0,
      message,
      error: level === 'error' ? (msg ?? '') : null,
    });
  }

  // Newest first; summary aggregates over every parsed entry, not just the page slice.
  entries.reverse();
  const byTool = new Map<string, { count: number; errors: number }>();
  let errorCount = 0;
  for (const entry of entries) {
    if (entry.level === 'error') errorCount += 1;
    const key = entry.toolName || 'unknown';
    const cur = byTool.get(key) ?? { count: 0, errors: 0 };
    cur.count += 1;
    if (entry.level === 'error') cur.errors += 1;
    byTool.set(key, cur);
  }
  const totalCalls = entries.length;
  const topTools = [...byTool.entries()]
    .map(([name, v]) => ({ name, count: v.count, errors: v.errors }))
    .sort((a, b) => b.count - a.count)
    .slice(0, 10);

  return {
    list: entries.slice(0, Math.max(1, Math.min(1000, limit))),
    summary: {
      totals: {
        totalCalls,
        successRate: totalCalls > 0 ? Math.round(((totalCalls - errorCount) / totalCalls) * 1000) / 10 : 0,
        errorCount,
        avgDurationMs: 0,
      },
      topTools,
      source: 'hyperharness.log',
    },
  };
}

function buildLocalSystemSnapshot(): unknown {
  const mem = process.memoryUsage();
  const cpus = os.cpus();
  const totalMem = os.totalmem();
  const freeMem = os.freemem();
  return {
    timestamp: Date.now(),
    process: {
      heapUsed: mem.heapUsed,
      heapTotal: mem.heapTotal,
      rss: mem.rss,
      external: mem.external,
      uptimeSeconds: Math.round(process.uptime()),
      pid: process.pid,
    },
    system: {
      totalMemory: totalMem,
      freeMemory: freeMem,
      usedMemory: totalMem - freeMem,
      memoryUsagePercent: Math.round(((totalMem - freeMem) / totalMem) * 100),
      cpuCount: cpus.length,
      cpuModel: cpus[0]?.model ?? 'unknown',
      loadAvg: os.loadavg(),
      platform: os.platform(),
      arch: os.arch(),
      hostname: os.hostname(),
    },
  };
}

async function buildLocalCompatResponse(req: Request, body?: string): Promise<Response | null> {
  const procedureNames = getProcedureNames(req);
  if (procedureNames.length === 0) {
    return null;
  }

  const isBatch = new URL(req.url).searchParams.get('batch') === '1';
  const procedureInputs = extractTrpcProcedureInputs(body, req);
  const localConfig = await loadLocalMcpConfig();
  const localConfigSource = await readLocalMcpSource();
  const localServers = mapConfigToServerList(localConfig);
  const localStatus = buildStatusFromServers(localServers);
  const localStartupStatus = buildLocalStartupStatus(localServers);
  const savedScripts = await buildPreferredSavedScriptsList();

  // Resolve real-data builders ONLY for keys this request actually asks for.
  // This map used to evaluate every builder eagerly (three harness-catalog
  // PATH probes + git + Fiber + CDP) on every single read, which stalled each
  // tRPC call by ~25s under load. Gate them behind the requested procedure set.
  const neededKeys = new Set<LocalCompatResponseKey>();
  for (const name of procedureNames) {
    const key = getLocalCompatResponseKey(name);
    if (key) neededKeys.add(key);
  }

  const wantHarness =
    neededKeys.has('tools.detectCliHarnesses') ||
    neededKeys.has('session.catalog') ||
    neededKeys.has('tools.detectExecutionEnvironment');
  const harnessCatalog: DetectedHarness[] = wantHarness ? await buildRealHarnessCatalog() : [];

  // Real NDJSON execution logs (hyperharness.log tail). One parse serves both
  // logs.list and logs.summary so a batch does not read the file twice.
  const wantLogs = neededKeys.has('logs.list') || neededKeys.has('logs.summary');
  let logsData: RealLogsResult | null = null;
  if (wantLogs) {
    let logsLimit = 100;
    for (let i = 0; i < procedureNames.length; i += 1) {
      if (getLocalCompatResponseKey(procedureNames[i] ?? '') === 'logs.list') {
        const input = procedureInputs[i];
        if (input && typeof input === 'object') {
          const lim = Number((input as { limit?: unknown }).limit);
          if (Number.isFinite(lim) && lim > 0) logsLimit = Math.floor(lim);
        }
        break;
      }
    }
    logsData = await buildRealLogs(logsLimit);
  }

  const dataByResponseKey: Record<LocalCompatResponseKey, unknown> = {
    'mcpServers.list': localServers,
    'tools.list': LEGACY_COMPAT_RESPONSES['tools.list'],
    'mcp.getStatus': localStatus,
    'mcp.traffic': LEGACY_COMPAT_RESPONSES['mcp.traffic'],
    // Real supervised sessions from the Fiber plane's SQLite store (:8080).
    'session.list': neededKeys.has('session.list') ? await buildRealSessionList() : [],
    'billing.getProviderQuotas': LEGACY_COMPAT_RESPONSES['billing.getProviderQuotas'],
    'billing.getFallbackChain': LEGACY_COMPAT_RESPONSES['billing.getFallbackChain'],
    startupStatus: localStartupStatus,
    'mcp.getWorkingSet': {
      tools: [],
      limits: {
        maxLoadedTools: 24,
        maxHydratedSchemas: 8,
      },
    },
    'mcp.getToolSelectionTelemetry': [],
    'mcp.searchTools': [],
    'mcp.getToolPreferences': {
      importantTools: [],
      alwaysLoadedTools: ['search_tools', 'read_file', 'write_file', 'grep_search', 'execute_command', 'browser__open'],
    },
    'mcp.getJsoncEditor': {
      path: localConfigSource.path,
      content: localConfigSource.content,
    },
    'mcpServers.get': undefined,
    'apiKeys.list': [],
    'savedScripts.list': savedScripts,
    // Real PATH detection of session-capable CLI harnesses (where/Get-Command).
    'tools.detectCliHarnesses': harnessCatalog,
    'tools.detectExecutionEnvironment': {
      os: 'unknown',
      summary: {
        ready: false,
        preferredShellId: null,
        preferredShellLabel: null,
        shellCount: 0,
        verifiedShellCount: 0,
        toolCount: 0,
        verifiedToolCount: 0,
        harnessCount: 0,
        verifiedHarnessCount: 0,
        supportsPowerShell: false,
        supportsPosixShell: false,
        notes: [],
      },
      shells: [],
      tools: [],
      harnesses: harnessCatalog,
    },
    'tools.detectInstallSurfaces': [],
    'expert.getStatus': {},
    'session.getState': {
      isAutoDriveActive: false,
      activeGoal: null,
    },
    'agentMemory.stats': {
      session: 0,
      working: 0,
      longTerm: 0,
      total: 0,
    },
    'shell.getSystemHistory': [],
    'serverHealth.check': {
      status: 'unavailable',
      crashCount: 0,
      maxAttempts: 0,
    },
    // Real process numbers from this Node runtime. Event counts/series stay
    // empty until MetricsService is ported from go_submodule_backup.
    'metrics.getStats': buildLocalMetricsStats(),
    'metrics.systemSnapshot': buildLocalSystemSnapshot(),
    // Honest empties for load-time reads with no live upstream. Normalizers
    // on each page tolerate these shapes; never fabricate activity.
    // Real PATH detection â€” session.catalog is the installed-harness inventory
    // (id/name/command/installed/resolvedPath), not running sessions.
    'session.catalog': harnessCatalog,
    'session.logs': [],
    'session.attachInfo': {},
    // Real Fiber control-plane health from `/health`.
    'session.health': neededKeys.has('session.health')
      ? await buildRealSessionHealth()
      : { status: 'unavailable', source: 'compat-fallback' },
    'audit.list': [],
    // normalizeDirectorAutonomyLevel expects the raw string 'high'|'medium'|'low'.
    'autonomy.getLevel': 'unknown',
    // Honest zeros shaped for getBillingUsageSummary — no billing engine here.
    'billing.getStatus': buildBillingStatus(),
    'billing.getCostHistory': [],
    'billing.getModelPricing': [],
    'billing.getTaskRoutingRules': [],
    // Real persisted context-file set + assembled prompt string (the Context
    // page reads `typeof data === 'string'`, so getPrompt must be a string).
    'borgContext.list': neededKeys.has('borgContext.list') ? await readContextFiles() : [],
    'borgContext.getPrompt': neededKeys.has('borgContext.getPrompt') ? await buildContextPrompt() : '',
    // Real Edge CDP attachment state (live `/json/list` page count).
    'browser.status': neededKeys.has('browser.status')
      ? await buildRealBrowserStatus()
      : { connected: false, pageCount: 0, source: 'compat-fallback' },
    'commands.list': [],
    'council.listSessions': [],
    'directorConfig.get': {},
    // Real repo telemetry from local `git status --porcelain` / `git log`.
    'git.getStatus': neededKeys.has('git.getStatus') ? await buildLocalGitStatus() : null,
    'git.getLog': neededKeys.has('git.getLog') ? await buildLocalGitLog(20) : [],
    // Real NDJSON execution logs from hyperharness.log (Go control-plane sink).
    'logs.list': logsData ? logsData.list : [],
    'logs.summary': logsData
      ? logsData.summary
      : {
          totals: { totalCalls: 0, successRate: 0, errorCount: 0, avgDurationMs: 0 },
          topTools: [],
          source: 'compat-fallback',
        },
    'mcp.getWorkingSetEvictionHistory': [],
    'memory.getAgentStats': { session: 0, working: 0, longTerm: 0, total: 0, source: 'compat-fallback' },
    'memory.getCrossSessionMemoryLinks': [],
    'memory.getMemoryTimelineWindow': { points: [], source: 'compat-fallback' },
    'memory.getRecentObservations': [],
    'memory.getRecentSessionSummaries': [],
    'memory.getRecentUserPrompts': [],
    'memory.searchAgentMemory': [],
    'memory.searchMemoryPivot': [],
    'memory.searchObservations': [],
    'memory.searchSessionSummaries': [],
    'memory.searchUserPrompts': [],
    'skills.list': [],
    // Real `go test -json` watcher state (data/test-run-state.json).
    'tests.status': neededKeys.has('tests.status')
      ? await readTestsState()
      : { isRunning: false, results: {}, startedAt: null, finishedAt: null, source: 'not-requested' },
    'tests.results': neededKeys.has('tests.results')
      ? buildTestsResultsList(await readTestsState())
      : [],
    // Real queue-db read — idle when .borg_queue.db has no pending/running jobs.
    'getTaskStatus': neededKeys.has('getTaskStatus')
      ? await buildTaskStatus()
      : { status: 'idle', taskId: null, progress: 0, source: 'not-requested' },
    // Honest empty: no client config files were probed this runtime.
    'mcpServers.syncTargets': [],
  };

  const compatEntries = procedureNames.map((procedureName, index) => {
    const responseKey = getLocalCompatResponseKey(procedureName);
    if (!responseKey) {
      return null;
    }

    let data = dataByResponseKey[responseKey];

    if (responseKey === 'mcpServers.get') {
      const input = procedureInputs[index];
      const uuid = input && typeof input === 'object' ? String((input as { uuid?: unknown }).uuid ?? '') : '';
      const match = uuid ? findLocalServerByUuid(localConfig, uuid) : null;
      if (!match) {
        return {
          error: {
            code: 'NOT_FOUND',
            message: 'Configured MCP server unavailable in local dashboard fallback.',
            data: {
              procedure: 'mcpServers.get',
              fallback: 'local-dashboard-fallback',
            },
          },
        };
      }
      data = buildLocalManagedServerRecord(match.name, match.server);
    }

    if (responseKey === 'serverHealth.check') {
      const input = procedureInputs[index];
      const uuid = input && typeof input === 'object' ? String((input as { serverUuid?: unknown }).serverUuid ?? '') : '';
      const match = uuid ? findLocalServerByUuid(localConfig, uuid) : null;
      const meta = match ? buildLocalServerMeta(match.name, match.server) : null;
      data = {
        status: match
          ? (meta?.status === 'ready' ? 'ready' : meta?.status === 'disabled' ? 'disabled' : 'unavailable')
          : 'unavailable',
        crashCount: meta?.crashCount ?? 0,
        maxAttempts: meta?.maxAttempts ?? 0,
      };
    }

    return {
      result: {
        data,
      },
    };
  });

  if (compatEntries.some((entry) => entry === null)) {
    return null;
  }

  const payload = isBatch ? compatEntries : compatEntries[0];
  return new Response(JSON.stringify(payload), {
    status: 200,
    headers: {
      'content-type': 'application/json',
      'x-hypercode-trpc-compat': 'local-dashboard-fallback',
    },
  });
}

function normalizeTrpcPayload(payload: unknown): unknown[] {
  if (Array.isArray(payload)) {
    return payload;
  }

  if (payload && typeof payload === 'object') {
    return [payload];
  }

  return [];
}

function extractLegacyResponseData(entry: unknown): unknown {
  if (!entry || typeof entry !== 'object') {
    return undefined;
  }

  const result = (entry as { result?: { data?: unknown } }).result;
  if (!result || typeof result !== 'object') {
    return undefined;
  }

  return result.data;
}

function isLegacyResponseEffectivelyEmpty(req: Request, payload: unknown): boolean {
  const procedures = getProcedureNames(req);
  const entries = normalizeTrpcPayload(payload);

  if (procedures.length === 0 || entries.length === 0) {
    return false;
  }

  return procedures.every((procedureName, index) => {
    const responseKey = getLegacyCompatResponseKey(procedureName);
    if (!responseKey) {
      return false;
    }

    const data = extractLegacyResponseData(entries[index]);

    if (responseKey === 'mcpServers.list' || responseKey === 'tools.list' || responseKey === 'mcp.traffic' || responseKey === 'session.list' || responseKey === 'billing.getProviderQuotas') {
      return Array.isArray(data) && data.length === 0;
    }

    if (responseKey === 'billing.getFallbackChain') {
      return Boolean(data) && typeof data === 'object' && Array.isArray((data as { chain?: unknown[] }).chain) && ((data as { chain?: unknown[] }).chain?.length ?? 0) === 0;
    }

    if (responseKey === 'mcp.getStatus') {
      return Boolean(data)
        && typeof data === 'object'
        && Number((data as { serverCount?: unknown }).serverCount ?? 0) === 0
        && Number((data as { toolCount?: unknown }).toolCount ?? 0) === 0
        && Number((data as { connectedCount?: unknown }).connectedCount ?? 0) === 0;
    }

    return false;
  });
}

async function shouldPreferLocalCompat(req: Request, upstreamResponse: Response): Promise<boolean> {
  if (!isLegacyMcpRequest(req) || !upstreamResponse.ok) {
    return false;
  }

  const localConfig = await loadLocalMcpConfig();
  if (Object.keys(localConfig.mcpServers).length === 0) {
    return false;
  }

  try {
    const payload = await upstreamResponse.clone().json();
    return isLegacyResponseEffectivelyEmpty(req, payload);
  } catch {
    return false;
  }
}

function cloneHeaders(req: Request): Headers {
  const headers = new Headers(req.headers);
  headers.delete('host');
  headers.delete('content-length');
  return headers;
}

function isBatchRequest(req: Request): boolean {
  return new URL(req.url).searchParams.get('batch') === '1';
}

function isBulkImportRequest(req: Request): boolean {
  const procedures = getProcedureNames(req);
  return req.method === 'POST' && procedures.length === 1 && procedures[0] === 'mcpServers.bulkImport';
}

function buildTrpcResponse(req: Request, data: unknown, init?: ResponseInit): Response {
  const payload = isBatchRequest(req)
    ? [{ result: { data } }]
    : { result: { data } };

  return new Response(JSON.stringify(payload), {
    status: init?.status ?? 200,
    statusText: init?.statusText,
    headers: {
      'content-type': 'application/json',
      ...(init?.headers ?? {}),
    },
  });
}

function parseTrpcInputEntries(parsed: unknown, req: Request): unknown[] {
  if (isBatchRequest(req) && parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
    return Object.entries(parsed as Record<string, unknown>)
      .sort(([left], [right]) => Number(left) - Number(right))
      .map(([, value]) => {
        if (value && typeof value === 'object' && 'json' in (value as Record<string, unknown>)) {
          return (value as { json?: unknown }).json;
        }

        return value;
      });
  }

  if (parsed && typeof parsed === 'object' && 'json' in (parsed as Record<string, unknown>)) {
    return [(parsed as { json?: unknown }).json];
  }

  return [parsed];
}

function extractTrpcProcedureInputs(body: string | undefined, req: Request): unknown[] {
  const sources = body
    ? [body, new URL(req.url).searchParams.get('input')]
    : [new URL(req.url).searchParams.get('input')];

  for (const source of sources) {
    if (!source) {
      continue;
    }

    try {
      const parsed = JSON.parse(source) as unknown;
      return parseTrpcInputEntries(parsed, req);
    } catch {
      // Try the next tRPC input source.
    }
  }

  return [];
}

function extractTrpcRequestInput(body: string | undefined, req: Request): unknown {
  return extractTrpcProcedureInputs(body, req)[0];
}

function normalizeBulkImportProxyBody(req: Request, body: string | undefined): string | undefined {
  if (!isBulkImportRequest(req)) {
    return body;
  }

  const input = extractTrpcRequestInput(body, req);
  if (!Array.isArray(input)) {
    return body;
  }

  return JSON.stringify(input);
}

async function tryBridgeBulkImport(
  req: Request,
  upstreamBases: string[],
  headers: Headers,
  body: string | undefined,
): Promise<Response | null> {
  const procedures = getProcedureNames(req);
  if (req.method !== 'POST' || procedures.length !== 1 || procedures[0] !== 'mcpServers.bulkImport') {
    return null;
  }

  const input = extractTrpcRequestInput(body, req);
  if (!Array.isArray(input)) {
    return null;
  }

  const mcpServers: Record<string, {
    type: unknown;
    description: unknown;
    command: unknown;
    args: unknown[];
    env: unknown;
    url: unknown;
    bearerToken: unknown;
    headers: unknown;
  }> = {};

  for (const item of input) {
    if (!item || typeof item !== 'object') {
      continue;
    }

    const name = String(item.name ?? '').trim();
    if (!name) {
      continue;
    }

    mcpServers[name] = {
      type: item.type ?? 'STDIO',
      description: item.description ?? undefined,
      command: item.command ?? undefined,
      args: Array.isArray(item.args) ? item.args : [],
      env: item.env ?? {},
      url: item.url ?? undefined,
      bearerToken: item.bearerToken ?? undefined,
      headers: item.headers ?? {},
    };
  }

  if (Object.keys(mcpServers).length === 0) {
    return buildTrpcResponse(req, { imported: 0, errors: ['No valid MCP servers were provided.'] }, { status: 200 });
  }

  for (const upstreamBase of upstreamBases) {
    const normalizedBase = upstreamBase.replace(/\/$/, '');

    for (const procedureName of LEGACY_MCP_BULK_IMPORT_PROCEDURES) {
      try {
        const response = await fetch(`${normalizedBase}/${procedureName}`, {
          method: 'POST',
          headers,
          body: JSON.stringify({ mcpServers }),
        });

        if (response.status === 404) {
          continue;
        }

        if (!response.ok) {
          continue;
        }

        const json = await response.json();
        return buildTrpcResponse(req, extractTrpcData(json), {
          status: response.status,
          statusText: response.statusText,
          headers: { 'x-hypercode-trpc-compat': 'legacy-mcp-bulk-import-bridge' },
        });
      } catch {
        // Try the next candidate upstream/procedure.
      }
    }
  }

  return null;
}

async function tryLocalBulkImport(req: Request, body: string | undefined): Promise<Response | null> {
  const procedures = getProcedureNames(req);
  if (req.method !== 'POST' || procedures.length !== 1 || procedures[0] !== 'mcpServers.bulkImport') {
    return null;
  }

  const input = extractTrpcRequestInput(body, req);
  if (!Array.isArray(input)) {
    return null;
  }

  const localConfig = await loadLocalMcpConfig();
  let imported = 0;

  for (const item of input) {
    if (!item || typeof item !== 'object') {
      continue;
    }

    const name = String(item.name ?? '').trim();
    if (!name) {
      continue;
    }

    localConfig.mcpServers[name] = {
      command: typeof item.command === 'string' ? item.command : undefined,
      args: Array.isArray(item.args) ? item.args.filter((arg: unknown): arg is string => typeof arg === 'string') : [],
      env: item.env && typeof item.env === 'object'
        ? Object.fromEntries(Object.entries(item.env as Record<string, unknown>).map(([key, value]) => [key, String(value)]))
        : undefined,
      url: typeof item.url === 'string' ? item.url : undefined,
      description: typeof item.description === 'string' ? item.description : null,
      type: normalizeImportedServerType({
        type: typeof item.type === 'string' ? item.type : undefined,
        url: typeof item.url === 'string' ? item.url : undefined,
      }),
      bearerToken: typeof item.bearerToken === 'string' ? item.bearerToken : undefined,
      headers: item.headers && typeof item.headers === 'object'
        ? Object.fromEntries(Object.entries(item.headers as Record<string, unknown>).map(([key, value]) => [key, String(value)]))
        : undefined,
    };
    imported += 1;
  }

  await writeLocalMcpConfig(localConfig);
  return buildTrpcResponse(req, { imported, errors: [] }, {
    status: 200,
    headers: { 'x-hypercode-trpc-compat': 'local-mcp-config-bulk-import' },
  });
}

async function tryLocalOperatorMutation(req: Request, body: string | undefined): Promise<Response | null> {
  const procedures = getProcedureNames(req);
  const procedureName = procedures[0] ?? '';
  if (req.method !== 'POST' || procedures.length !== 1 || !LOCAL_OPERATOR_MUTATION_PROCEDURES.has(procedureName)) {
    return null;
  }

  const input = extractTrpcRequestInput(body, req);
  if (!input || typeof input !== 'object') {
    return buildTrpcResponse(req, undefined, {
      status: 400,
      statusText: 'Invalid local operator compat input',
      headers: { 'x-hypercode-trpc-compat': 'local-operator-action' },
    });
  }

  let endpointPath = '';
  if (procedureName === 'savedScripts.create') {
    endpointPath = '/api/scripts/create';
  } else if (procedureName === 'savedScripts.update') {
    endpointPath = '/api/scripts/update';
  } else if (procedureName === 'savedScripts.delete') {
    endpointPath = '/api/scripts/delete';
  } else if (procedureName === 'savedScripts.execute') {
    endpointPath = '/api/scripts/execute';
  }

  if (!endpointPath) {
    return null;
  }

  const data = await fetchNativeControlPlaneData<unknown>(endpointPath, {
    method: 'POST',
    headers: {
      'content-type': 'application/json',
    },
    body: JSON.stringify(input),
  });
  if (data === null) {
    return null;
  }

  return buildTrpcResponse(req, data, {
    status: 200,
    headers: { 'x-hypercode-trpc-compat': 'local-operator-action' },
  });
}

/**
 * borgContext.add/remove/clear + tests.start/stop — persisted dashboard-state
 * mutations (data/context-files.json, data/test-run-state.json). These used to
 * fall through to upstream 502s from the Context and Tests pages.
 */
async function tryLocalDashboardStateMutation(req: Request, body: string | undefined): Promise<Response | null> {
  const procedures = getProcedureNames(req);
  const procedureName = procedures[0] ?? '';
  if (req.method !== 'POST' || procedures.length !== 1 || !LOCAL_DASHBOARD_STATE_MUTATION_PROCEDURES.has(procedureName)) {
    return null;
  }

  const input = extractTrpcRequestInput(body, req);
  const inputRecord = input && typeof input === 'object' ? (input as Record<string, unknown>) : {};

  let data: unknown;
  if (procedureName === 'borgContext.add') {
    const filePath = typeof inputRecord.filePath === 'string' ? inputRecord.filePath : '';
    if (!filePath.trim()) {
      return buildTrpcResponse(req, undefined, {
        status: 400,
        statusText: 'filePath required',
        headers: { 'x-hypercode-trpc-compat': 'local-dashboard-state' },
      });
    }
    data = await addContextFile(filePath.trim());
  } else if (procedureName === 'borgContext.remove') {
    const filePath = typeof inputRecord.filePath === 'string' ? inputRecord.filePath : '';
    data = await removeContextFile(filePath);
  } else if (procedureName === 'borgContext.clear') {
    data = await clearContextFiles();
  } else if (procedureName === 'tests.start') {
    data = await startTestsRun();
  } else if (procedureName === 'tests.stop') {
    data = await stopTestsRun();
  } else {
    return null;
  }

  return buildTrpcResponse(req, data, {
    status: 200,
    headers: { 'x-hypercode-trpc-compat': 'local-dashboard-state' },
  });
}

async function tryLocalManagedServerMutation(req: Request, body: string | undefined): Promise<Response | null> {
  const procedures = getProcedureNames(req);
  if (req.method !== 'POST' || procedures.length !== 1 || !LOCAL_MCP_MUTATION_PROCEDURES.has(procedures[0] ?? '')) {
    return null;
  }

  const input = extractTrpcRequestInput(body, req);
  if (!input || typeof input !== 'object') {
    return buildTrpcResponse(req, undefined, {
      status: 400,
      statusText: 'Invalid local MCP compat input',
      headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
    });
  }

  const localConfig = await loadLocalMcpConfig();
  const procedureName = procedures[0] ?? '';

  if (procedureName === 'mcpServers.create') {
    const name = String((input as { name?: unknown }).name ?? '').trim();
    if (!name) {
      return buildTrpcResponse(req, undefined, {
        status: 400,
        statusText: 'Server name is required',
        headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
      });
    }

    if (localConfig.mcpServers[name]) {
      return buildTrpcResponse(req, undefined, {
        status: 409,
        statusText: 'Server already exists',
        headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
      });
    }

    localConfig.mcpServers[name] = {
      command: typeof (input as { command?: unknown }).command === 'string' ? (input as { command?: string }).command : undefined,
      args: Array.isArray((input as { args?: unknown[] }).args)
        ? (input as { args?: unknown[] }).args?.filter((arg): arg is string => typeof arg === 'string')
        : [],
      env: (input as { env?: unknown }).env && typeof (input as { env?: unknown }).env === 'object'
        ? Object.fromEntries(Object.entries((input as { env?: Record<string, unknown> }).env ?? {}).map(([key, value]) => [key, String(value)]))
        : {},
      url: typeof (input as { url?: unknown }).url === 'string' ? (input as { url?: string }).url : undefined,
      disabled: false,
      description: typeof (input as { description?: unknown }).description === 'string' ? (input as { description?: string }).description : null,
      type: normalizeImportedServerType({
        type: typeof (input as { type?: unknown }).type === 'string' ? (input as { type?: string }).type : undefined,
        url: typeof (input as { url?: unknown }).url === 'string' ? (input as { url?: string }).url : undefined,
      }),
      bearerToken: typeof (input as { bearerToken?: unknown }).bearerToken === 'string' ? (input as { bearerToken?: string }).bearerToken : undefined,
      headers: (input as { headers?: unknown }).headers && typeof (input as { headers?: unknown }).headers === 'object'
        ? Object.fromEntries(Object.entries((input as { headers?: Record<string, unknown> }).headers ?? {}).map(([key, value]) => [key, String(value)]))
        : {},
    };

    upsertLocalServerMeta(localConfig, name);
    await writeLocalMcpConfig(localConfig);

    return buildTrpcResponse(req, buildLocalManagedServerRecord(name, localConfig.mcpServers[name]), {
      status: 200,
      headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
    });
  }

  const localUuid = String((input as { uuid?: unknown; serverUuid?: unknown }).uuid ?? (input as { serverUuid?: unknown }).serverUuid ?? '').trim();
  const match = localUuid ? findLocalServerByUuid(localConfig, localUuid) : null;
  if (!match) {
    return buildTrpcResponse(req, undefined, {
      status: 404,
      statusText: 'Local managed MCP server not found',
      headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
    });
  }

  if (procedureName === 'mcpServers.update') {
    const nextName = typeof (input as { name?: unknown }).name === 'string' && String((input as { name?: unknown }).name).trim()
      ? String((input as { name?: unknown }).name).trim()
      : match.name;
    const existingMeta = buildLocalServerMeta(match.name, match.server);
    const updatedServer: LocalMcpServerEntry = {
      ...match.server,
      description: typeof (input as { description?: unknown }).description === 'string'
        ? (input as { description?: string }).description
        : (input as { description?: null }).description === null
          ? null
          : match.server.description ?? null,
      type: normalizeImportedServerType({
        type: typeof (input as { type?: unknown }).type === 'string'
          ? String((input as { type?: unknown }).type)
          : match.server.type,
        url: typeof (input as { url?: unknown }).url === 'string'
          ? String((input as { url?: unknown }).url)
          : match.server.url,
      }),
      command: typeof (input as { command?: unknown }).command === 'string'
        ? (input as { command?: string }).command
        : (input as { command?: null }).command === null
          ? undefined
          : match.server.command,
      args: Array.isArray((input as { args?: unknown[] }).args)
        ? (input as { args?: unknown[] }).args?.filter((arg): arg is string => typeof arg === 'string')
        : match.server.args ?? [],
      env: (input as { env?: unknown }).env && typeof (input as { env?: unknown }).env === 'object'
        ? Object.fromEntries(Object.entries((input as { env?: Record<string, unknown> }).env ?? {}).map(([key, value]) => [key, String(value)]))
        : match.server.env ?? {},
      url: typeof (input as { url?: unknown }).url === 'string'
        ? (input as { url?: string }).url
        : (input as { url?: null }).url === null
          ? undefined
          : match.server.url,
      bearerToken: typeof (input as { bearerToken?: unknown }).bearerToken === 'string'
        ? (input as { bearerToken?: string }).bearerToken
        : (input as { bearerToken?: null }).bearerToken === null
          ? undefined
          : match.server.bearerToken,
      headers: (input as { headers?: unknown }).headers && typeof (input as { headers?: unknown }).headers === 'object'
        ? Object.fromEntries(Object.entries((input as { headers?: Record<string, unknown> }).headers ?? {}).map(([key, value]) => [key, String(value)]))
        : match.server.headers ?? {},
      _meta: existingMeta,
    };

    if (nextName !== match.name) {
      delete localConfig.mcpServers[match.name];
    }

    localConfig.mcpServers[nextName] = updatedServer;
    upsertLocalServerMeta(localConfig, nextName, { uuid: existingMeta.uuid });
    await writeLocalMcpConfig(localConfig);

    return buildTrpcResponse(req, buildLocalManagedServerRecord(nextName, localConfig.mcpServers[nextName]), {
      status: 200,
      headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
    });
  }

  if (procedureName === 'mcpServers.delete') {
    const deletedServer = buildLocalManagedServerRecord(match.name, match.server);
    delete localConfig.mcpServers[match.name];
    await writeLocalMcpConfig(localConfig);

    return buildTrpcResponse(req, deletedServer, {
      status: 200,
      headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
    });
  }

  if (procedureName === 'mcpServers.reloadMetadata') {
    const mode = typeof (input as { mode?: unknown }).mode === 'string' ? String((input as { mode?: unknown }).mode) : 'binary';
    const metadata = upsertLocalServerMeta(localConfig, match.name, {
      status: 'ready',
      metadataSource: `local-${mode}`,
      toolCount: sanitizeNumericMetadata(match.server._meta?.toolCount, 0),
      lastSuccessfulBinaryLoadAt: new Date().toISOString(),
    });
    await writeLocalMcpConfig(localConfig);

    return buildTrpcResponse(req, {
      server: buildLocalManagedServerRecord(match.name, localConfig.mcpServers[match.name]),
      metadata,
    }, {
      status: 200,
      headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
    });
  }

  if (procedureName === 'mcpServers.clearMetadataCache') {
    const metadata = upsertLocalServerMeta(localConfig, match.name, {
      status: match.server.disabled ? 'disabled' : 'pending',
      metadataSource: LOCAL_COMPAT_METADATA_SOURCE,
      toolCount: 0,
      lastSuccessfulBinaryLoadAt: null,
    });
    await writeLocalMcpConfig(localConfig);

    return buildTrpcResponse(req, {
      server: buildLocalManagedServerRecord(match.name, localConfig.mcpServers[match.name]),
      metadata,
    }, {
      status: 200,
      headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
    });
  }

  if (procedureName === 'serverHealth.reset') {
    upsertLocalServerMeta(localConfig, match.name, {
      crashCount: 0,
      maxAttempts: 0,
    });
    await writeLocalMcpConfig(localConfig);

    return buildTrpcResponse(req, {
      status: 'unavailable',
      crashCount: 0,
      maxAttempts: 0,
    }, {
      status: 200,
      headers: { 'x-hypercode-trpc-compat': 'local-mcp-managed-action' },
    });
  }

  return null;
}

async function handler(req: Request): Promise<Response> {
  const upstreamBases = resolveUpstreamBases();
  const headers = cloneHeaders(req);
  const hasBody = req.method !== 'GET' && req.method !== 'HEAD';
  const body = hasBody ? await req.text() : undefined;
  const upstreamBody = normalizeBulkImportProxyBody(req, body);

  let upstreamResponse: Response | null = null;
  let lastUpstreamUrl = '';
  let lastError: unknown;
  let saw404 = false;

  for (const upstreamBase of upstreamBases) {
    const upstreamUrl = buildUpstreamUrl(req, upstreamBase);
    lastUpstreamUrl = upstreamUrl.toString();

    try {
      const response = await fetch(upstreamUrl, {
        method: req.method,
        headers,
        body: upstreamBody,
      });

      if (response.status === 404) {
        saw404 = true;
        continue;
      }

      if (response.status >= 500 && canFallbackLocally(req)) {
        continue;
      }

      if (isLegacyMcpRequest(req) && (response.status === 401 || response.status === 403)) {
        continue;
      }

      upstreamResponse = response;
      break;
    } catch (error) {
      lastError = error;
    }
  }

  if (!upstreamResponse) {
    const bulkImportBridgeResponse = await tryBridgeBulkImport(req, upstreamBases, headers, body);
    if (bulkImportBridgeResponse) {
      return bulkImportBridgeResponse;
    }

    const localOperatorMutationResponse = await tryLocalOperatorMutation(req, body);
    if (localOperatorMutationResponse) {
      return localOperatorMutationResponse;
    }

    const localDashboardStateMutationResponse = await tryLocalDashboardStateMutation(req, body);
    if (localDashboardStateMutationResponse) {
      return localDashboardStateMutationResponse;
    }

    const localManagedMutationResponse = await tryLocalManagedServerMutation(req, body);
    if (localManagedMutationResponse) {
      return localManagedMutationResponse;
    }

    const localBulkImportResponse = await tryLocalBulkImport(req, body);
    if (localBulkImportResponse) {
      return localBulkImportResponse;
    }

    const bridgeResponse = await tryResolveLegacyMcpResponse(req, upstreamBases, headers);
    if (bridgeResponse) {
      return bridgeResponse;
    }

    const compatResponse = await buildLocalCompatResponse(req, body);
    if (compatResponse) {
      return compatResponse;
    }

    const message = saw404
      ? 'No configured tRPC upstream exposed the requested procedure path'
      : lastError instanceof Error
        ? lastError.message
        : String(lastError ?? 'No upstream responded');
    return new Response(
      JSON.stringify({
        error: 'TRPC_UPSTREAM_UNAVAILABLE',
        message,
        upstream: lastUpstreamUrl,
      }),
      {
        status: 502,
        headers: { 'content-type': 'application/json' },
      },
    );
  }

  if (await shouldPreferLocalCompat(req, upstreamResponse)) {
    const compatResponse = await buildLocalCompatResponse(req, body);
    if (compatResponse) {
      return compatResponse;
    }
  }

  // Detect and handle SSE (Server-Sent Events) for subscriptions
  const isSse = upstreamResponse.headers.get('content-type')?.includes('text/event-stream');
  
  const responseHeaders = new Headers(upstreamResponse.headers);
  if (isSse) {
    responseHeaders.set('Connection', 'keep-alive');
    responseHeaders.set('Cache-Control', 'no-cache, no-transform');
    responseHeaders.set('X-Accel-Buffering', 'no');
  }

  return new Response(upstreamResponse.body, {
    status: upstreamResponse.status,
    statusText: upstreamResponse.statusText,
    headers: responseHeaders,
  });
}

export { handler as GET, handler as POST };
