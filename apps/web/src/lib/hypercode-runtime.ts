import { existsSync, readFileSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';

type HyperCodeLockRecord = {
  instanceId?: string;
  pid?: number;
  port?: number;
  host?: string;
  createdAt?: string;
};

export type LocalStartupProvenance = {
  requestedPort: number | null;
  activePort: number | null;
  portDecision: string;
  portReason: string;
  updatedAt: string | null;
};

function resolveBrowserHost(host: string): string {
  return host === '0.0.0.0' || host === '::' || host === '[::]'
    ? '127.0.0.1'
    : host;
}

export function resolveHyperCodeConfigDir(): string {
  const configuredDir = process.env.HYPERCODE_CONFIG_DIR?.trim() || process.env.HYPERCODE_CONFIG_DIR?.trim();
  if (configuredDir) {
    return configuredDir;
  }

  return path.join(os.homedir(), '.hypercode');
}

export function resolveHyperCodeLockPath(): string {
  return path.join(resolveHyperCodeConfigDir(), 'lock');
}

export function resolveLockedHyperCodeBase(): string | null {
  const lockPath = resolveHyperCodeLockPath();
  if (!existsSync(lockPath)) {
    return null;
  }

  try {
    const parsed = JSON.parse(readFileSync(lockPath, 'utf8')) as HyperCodeLockRecord;
    if (!parsed || typeof parsed.port !== 'number' || parsed.port <= 0) {
      return null;
    }

    const host = typeof parsed.host === 'string' && parsed.host.trim().length > 0
      ? resolveBrowserHost(parsed.host.trim())
      : '127.0.0.1';

    return `http://${host}:${parsed.port}`;
  } catch {
    return null;
  }
}

/**
 * Port provenance for operators debugging why the dashboard talks to a given
 * control-plane port. When only a legacy lock file is available we say so
 * instead of inventing a richer decision trail.
 */
export function readLocalStartupProvenance(): LocalStartupProvenance {
  const lockPath = resolveHyperCodeLockPath();
  if (!existsSync(lockPath)) {
    return {
      requestedPort: null,
      activePort: null,
      portDecision: 'no lock record',
      portReason: 'No HyperCode lock file is present, so no control-plane port can be derived.',
      updatedAt: null,
    };
  }

  try {
    const parsed = JSON.parse(readFileSync(lockPath, 'utf8')) as HyperCodeLockRecord;
    const port = typeof parsed.port === 'number' && parsed.port > 0 ? parsed.port : null;
    return {
      requestedPort: port,
      activePort: port,
      portDecision: 'derived from lock record',
      portReason:
        'Detailed startup port provenance was unavailable; using the current control-plane lock port.',
      updatedAt: typeof parsed.createdAt === 'string' ? parsed.createdAt : null,
    };
  } catch {
    return {
      requestedPort: null,
      activePort: null,
      portDecision: 'unreadable lock record',
      portReason: 'The HyperCode lock file exists but could not be parsed as JSON.',
      updatedAt: null,
    };
  }
}

// Lowercase-c alias matching the test and older call sites.
export { resolveLockedHyperCodeBase as resolveLockedHypercodeBase };
