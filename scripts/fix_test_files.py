"""Fix test-file type errors: memory-dashboard-utils.test.ts and hypercode-runtime.test.ts."""
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")

# --- 1. memory test: wrap orphaned expects in it(), add content to factRecord ---
p = ROOT / "apps/web/src/app/dashboard/memory/memory-dashboard-utils.test.ts"
t = p.read_text(encoding="utf-8")

old_fact = """    const factRecord = {
        createdAt: '2026-03-12T10:00:00.000Z',
        metadata: { source: 'dashboard', type: 'working' },
    };"""
new_fact = """    const factRecord = {
        content: 'The memory control plane already routes facts through a dedicated procedure.',
        createdAt: '2026-03-12T10:00:00.000Z',
        metadata: { source: 'dashboard', type: 'working' },
    };"""
if old_fact in t:
    t = t.replace(old_fact, new_fact, 1)
    print("factRecord.content added")
else:
    print("factRecord pattern not found")

old_orphan = """        expect(getMemoryRecordKind(factRecord)).toBe('fact');"""
new_orphan = """    it('classifies record kinds', () => {
        expect(getMemoryRecordKind(factRecord)).toBe('fact');"""
if old_orphan in t:
    t = t.replace(old_orphan, new_orphan, 1)
    print("wrapped orphan expects in it()")
else:
    print("orphan expect pattern not found")

p.write_text(t, encoding="utf-8")

# --- 2. hypercode-runtime: implement readLocalStartupProvenance + alias ---
p = ROOT / "apps/web/src/lib/hypercode-runtime.ts"
t = p.read_text(encoding="utf-8")

old_type = """type HyperCodeLockRecord = {
  port?: number;
  host?: string;
};"""
new_type = """type HyperCodeLockRecord = {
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
};"""
if old_type in t:
    t = t.replace(old_type, new_type, 1)
    print("lock record type extended")
else:
    print("lock record type not found")

# Append provenance reader + lowercase alias if missing
if "readLocalStartupProvenance" not in t:
    t = t.rstrip() + """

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
"""
    print("appended readLocalStartupProvenance + alias")
else:
    print("readLocalStartupProvenance already present")

p.write_text(t, encoding="utf-8")
print("done")
