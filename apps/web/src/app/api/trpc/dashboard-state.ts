import { existsSync } from 'node:fs';
import fs from 'node:fs/promises';
import path from 'node:path';
import { createRequire } from 'node:module';
import { spawn, type ChildProcess } from 'node:child_process';

// Node 24 ships node:sqlite, but @types/node in this workspace predates it,
// so load it through createRequire with a narrow local shape.
type SqliteStatement = {
  get(...params: unknown[]): unknown;
  all(...params: unknown[]): unknown[];
};
type SqliteDatabase = {
  prepare(sql: string): SqliteStatement;
  close(): void;
};
type SqliteModule = {
  DatabaseSync: new (path: string, options?: { readOnly?: boolean }) => SqliteDatabase;
};
const nodeRequire = createRequire(path.join(process.cwd(), 'noop.js'));
function loadNodeSqlite(): SqliteModule {
  return nodeRequire('node:sqlite') as SqliteModule;
}

/**
 * Real dashboard-state telemetry for the local tRPC compat layer.
 *
 * Replaces the honest-empty `source: 'compat-fallback'` shapes for:
 *   - borgContext.list / getPrompt  (persisted context-file set + canonical prompt-cycle.txt)
 *   - tests.status / results        (live `go test -json` watcher)
 *   - getTaskStatus                 (live read of .borg_queue.db)
 *   - billing.getStatus             (shape-correct honest zeros — no billing engine exists)
 *
 * Never fabricates activity: an empty store reads back as empty, a stopped
 * watcher reports isRunning:false, and an empty job queue reports idle.
 */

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
    if (existsSync(path.join(candidate, 'pnpm-workspace.yaml'))) {
      return candidate;
    }
  }
  return path.resolve(process.cwd(), '..', '..');
}

function resolveDataPath(name: string): string {
  const configured = process.env.HYPERCODE_DATA_DIR?.trim();
  if (configured) {
    return path.join(configured, name);
  }
  const candidates = [
    path.resolve(process.cwd(), 'data', name),
    path.resolve(process.cwd(), '..', 'data', name),
    path.resolve(resolveRepoRoot(), 'data', name),
  ];
  for (const candidate of candidates) {
    if (existsSync(path.dirname(candidate))) {
      return candidate;
    }
  }
  return candidates[candidates.length - 1];
}

async function readJsonFile<T>(filePath: string, fallback: T): Promise<T> {
  try {
    const raw = await fs.readFile(filePath, 'utf8');
    return JSON.parse(raw) as T;
  } catch {
    return fallback;
  }
}

async function writeJsonFile(filePath: string, value: unknown): Promise<void> {
  await fs.mkdir(path.dirname(filePath), { recursive: true });
  await fs.writeFile(filePath, `${JSON.stringify(value, null, 2)}\n`, 'utf8');
}

// ---------------------------------------------------------------------------
// borgContext — persisted context-file set + assembled prompt string
// ---------------------------------------------------------------------------

const CONTEXT_FILES_STORE = 'context-files.json';

export async function readContextFiles(): Promise<string[]> {
  const raw = await readJsonFile<unknown>(resolveDataPath(CONTEXT_FILES_STORE), []);
  const list = Array.isArray(raw) ? raw : Array.isArray((raw as { files?: unknown }).files) ? (raw as { files: unknown[] }).files : [];
  return list.filter((entry): entry is string => typeof entry === 'string' && entry.trim().length > 0);
}

export async function writeContextFiles(files: string[]): Promise<string[]> {
  const unique = [...new Set(files.map((f) => f.trim()).filter(Boolean))];
  await writeJsonFile(resolveDataPath(CONTEXT_FILES_STORE), unique);
  return unique;
}

export async function addContextFile(filePath: string): Promise<string[]> {
  const current = await readContextFiles();
  if (!current.includes(filePath)) current.push(filePath);
  return writeContextFiles(current);
}

export async function removeContextFile(filePath: string): Promise<string[]> {
  const current = await readContextFiles();
  return writeContextFiles(current.filter((f) => f !== filePath));
}

export async function clearContextFiles(): Promise<string[]> {
  return writeContextFiles([]);
}

/**
 * Returns the assembled context prompt as a plain string (the Context page
 * reads `typeof data === 'string'`). Header is the canonical builder prompt
 * (prompt-cycle.txt) when present; each context file contributes a section.
 */
export async function buildContextPrompt(): Promise<string> {
  const repoRoot = resolveRepoRoot();
  const files = await readContextFiles();
  const sections: string[] = [];

  const promptPath = path.join(repoRoot, 'prompt-cycle.txt');
  if (existsSync(promptPath)) {
    const canonical = (await fs.readFile(promptPath, 'utf8')).trim();
    if (canonical) sections.push(`# Canonical builder prompt (prompt-cycle.txt)\n\n${canonical}`);
  }

  for (const rel of files) {
    const abs = path.isAbsolute(rel) ? rel : path.join(repoRoot, rel);
    try {
      const content = (await fs.readFile(abs, 'utf8')).trim();
      sections.push(`# context: ${rel}\n\n${content}`);
    } catch {
      // Honest gap: listed but unreadable — show it, do not silently drop.
      sections.push(`# context: ${rel}\n\n(unreadable at prompt assembly)`);
    }
  }

  return sections.join('\n\n---\n\n');
}

// ---------------------------------------------------------------------------
// tests — live watcher over `go test -json`
// ---------------------------------------------------------------------------

export type DashboardTestResult = {
  file: string;
  status: 'pass' | 'fail' | 'running' | string;
  timestamp: number;
  output?: string;
};

export type DashboardTestsState = {
  isRunning: boolean;
  results: Record<string, DashboardTestResult>;
  startedAt: number | null;
  finishedAt: number | null;
  source: string;
};

const TESTS_STATE_STORE = 'test-run-state.json';
const TEST_PACKAGES = ['./internal/ai/', './llm/'];

let runningTestChild: ChildProcess | null = null;
// Serialize test-state writes: stdout flushes and finalize() fire many async
// writes, and an interleaved stale write can clobber isRunning:false on close.
let testsStateWriteChain: Promise<unknown> = Promise.resolve();

export async function readTestsState(): Promise<DashboardTestsState> {
  const raw = await readJsonFile<Partial<DashboardTestsState>>(resolveDataPath(TESTS_STATE_STORE), {});
  const results: Record<string, DashboardTestResult> = {};
  if (raw.results && typeof raw.results === 'object' && !Array.isArray(raw.results)) {
    for (const [key, value] of Object.entries(raw.results)) {
      if (!value || typeof value !== 'object') continue;
      const entry = value as Partial<DashboardTestResult>;
      results[key] = {
        file: typeof entry.file === 'string' ? entry.file : key,
        status: typeof entry.status === 'string' ? entry.status : 'unknown',
        timestamp: typeof entry.timestamp === 'number' ? entry.timestamp : 0,
        output: typeof entry.output === 'string' ? entry.output : undefined,
      };
    }
  }
  return {
    isRunning: raw.isRunning === true,
    results,
    startedAt: typeof raw.startedAt === 'number' ? raw.startedAt : null,
    finishedAt: typeof raw.finishedAt === 'number' ? raw.finishedAt : null,
    source: typeof raw.source === 'string' ? raw.source : 'test-run-state',
  };
}

export async function writeTestsState(state: DashboardTestsState): Promise<DashboardTestsState> {
  const snapshot = state;
  testsStateWriteChain = testsStateWriteChain.then(() => writeJsonFile(resolveDataPath(TESTS_STATE_STORE), snapshot));
  await testsStateWriteChain;
  return snapshot;
}

export function buildTestsResultsList(state: DashboardTestsState): DashboardTestResult[] {
  return Object.values(state.results).sort((a, b) => b.timestamp - a.timestamp);
}

type GoTestEvent = {
  Action?: string;
  Test?: string;
  Package?: string;
  Output?: string;
  Elapsed?: number;
};

function packageToKey(pkg: string): string {
  return pkg.replace(/^\.\//, '').replace(/\/$/, '') || pkg;
}

export async function startTestsRun(repoRoot = resolveRepoRoot()): Promise<DashboardTestsState> {
  if (runningTestChild) {
    return readTestsState();
  }

  const startedAt = Date.now();
  const initial: DashboardTestsState = {
    isRunning: true,
    results: {},
    startedAt,
    finishedAt: null,
    source: 'go-test-json',
  };
  await writeTestsState(initial);

  const child = spawn('go', ['test', '-json', ...TEST_PACKAGES], {
    cwd: repoRoot,
    env: { ...process.env },
    windowsHide: true,
  });
  runningTestChild = child;

  const results: Record<string, DashboardTestResult> = {};
  let buffer = '';

  const persist = (extra: Partial<DashboardTestsState> = {}) => {
    void writeTestsState({
      ...initial,
      ...extra,
      results: { ...results },
    });
  };

  child.stdout?.on('data', (chunk: Buffer) => {
    buffer += chunk.toString('utf8');
    let newline = buffer.indexOf('\n');
    while (newline >= 0) {
      const line = buffer.slice(0, newline).trim();
      buffer = buffer.slice(newline + 1);
      newline = buffer.indexOf('\n');
      if (!line) continue;
      let event: GoTestEvent;
      try {
        event = JSON.parse(line) as GoTestEvent;
      } catch {
        continue;
      }
      const key = event.Test
        ? `${packageToKey(event.Package ?? '')}/${event.Test}`
        : packageToKey(event.Package ?? 'unknown');
      const previous = results[key];
      const output = event.Output ? (previous?.output ?? '') + event.Output : previous?.output;
      if (event.Action === 'pass') {
        results[key] = { file: key, status: 'pass', timestamp: Date.now(), output };
      } else if (event.Action === 'fail') {
        results[key] = { file: key, status: 'fail', timestamp: Date.now(), output };
      } else if (event.Action === 'run' || event.Action === 'start') {
        results[key] = { file: key, status: 'running', timestamp: Date.now(), output };
      } else if (event.Action === 'output' && !results[key]) {
        results[key] = { file: key, status: 'running', timestamp: Date.now(), output };
      }
      persist();
    }
  });

  let finalized = false;
  const finalize = (failed: boolean) => {
    if (finalized) return;
    finalized = true;
    runningTestChild = null;
    for (const entry of Object.values(results)) {
      if (entry.status === 'running') entry.status = failed ? 'fail' : 'pass';
    }
    persist({ isRunning: false, finishedAt: Date.now() });
  };

  child.on('error', () => {
    results['go-test'] = {
      file: 'go-test',
      status: 'fail',
      timestamp: Date.now(),
      output: 'go test spawn failed (is Go on PATH?)',
    };
    finalize(true);
  });
  // 'exit' fires when the process dies even if a stdio pipe is held open;
  // 'close' is the stdio-drained signal. Whichever comes first wins (idempotent).
  child.on('exit', (code) => {
    finalize(code !== 0 && code !== null);
  });
  child.on('close', (code) => {
    finalize(code !== 0 && code !== null);
  });

  return { ...initial, results: { ...results } };
}

export async function stopTestsRun(): Promise<DashboardTestsState> {
  if (runningTestChild) {
    runningTestChild.kill('SIGTERM');
    runningTestChild = null;
    const state = await readTestsState();
    for (const entry of Object.values(state.results)) {
      if (entry.status === 'running') entry.status = 'fail';
    }
    return writeTestsState({ ...state, isRunning: false, finishedAt: Date.now(), source: 'go-test-json' });
  }
  return readTestsState();
}

// ---------------------------------------------------------------------------
// getTaskStatus — live read of .borg_queue.db (idle when the queue is empty)
// ---------------------------------------------------------------------------

export async function buildTaskStatus(): Promise<{
  status: 'idle' | 'processing' | 'busy';
  taskId: string | null;
  progress: number;
  source: string;
}> {
  const repoRoot = resolveRepoRoot();
  const queueDb = path.join(repoRoot, '.borg_queue.db');
  if (!existsSync(queueDb)) {
    return { status: 'idle', taskId: null, progress: 0, source: 'no-queue-store' };
  }

  try {
    const { DatabaseSync } = loadNodeSqlite();
    const db = new DatabaseSync(queueDb, { readOnly: true });
    try {
      const row = db
        .prepare(
          `SELECT id, type, status, attempts, max_attempts FROM queue_jobs
           WHERE status IN ('pending','running','active','processing')
           ORDER BY created_at ASC LIMIT 1`,
        )
        .get() as { id?: number | string; type?: string; status?: string; attempts?: number; max_attempts?: number } | undefined;

      const jobRow = db
        .prepare(
          `SELECT id, status FROM job_queue
           WHERE status IN ('pending','running','active','processing')
           ORDER BY created_at ASC LIMIT 1`,
        )
        .get() as { id?: number | string; status?: string } | undefined;

      const active = row ?? jobRow;
      if (!active) {
        return { status: 'idle', taskId: null, progress: 0, source: 'queue-db' };
      }

      const attempts = typeof row?.attempts === 'number' ? row.attempts : 0;
      const maxAttempts = typeof row?.max_attempts === 'number' && row.max_attempts > 0 ? row.max_attempts : 1;
      const progress = Math.min(100, Math.round((attempts / maxAttempts) * 100));
      return {
        status: 'processing',
        taskId: `job-${active.id ?? 'unknown'}`,
        progress,
        source: 'queue-db',
      };
    } finally {
      db.close();
    }
  } catch (error) {
    return {
      status: 'idle',
      taskId: null,
      progress: 0,
      source: `queue-db-error:${error instanceof Error ? error.message : 'unknown'}`,
    };
  }
}

// ---------------------------------------------------------------------------
// billing.getStatus — no billing engine on this plane; honest zeros, shaped
// so the page's getBillingUsageSummary() reads a real (zero) usage block.
// ---------------------------------------------------------------------------

export function buildBillingStatus() {
  return {
    status: 'unknown',
    connected: false,
    usage: {
      currentMonth: 0,
      limit: 0,
      breakdown: [],
    },
    source: 'no-billing-engine',
  };
}
