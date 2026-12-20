import { existsSync } from 'node:fs';
import fs from 'node:fs/promises';
import path from 'node:path';

import { NextResponse } from 'next/server';

export const runtime = 'nodejs';

type PromptRecord = {
  id: string;
  version: number;
  description: string;
  template: string;
  updatedAt: string;
};

function resolveStorePath(): string {
  const configured = process.env.HYPERCODE_PROMPTS_PATH?.trim();
  if (configured) {
    return configured;
  }
  const candidates = [
    path.resolve(process.cwd(), 'data', 'prompts.json'),
    path.resolve(process.cwd(), '..', 'data', 'prompts.json'),
    path.resolve(process.cwd(), '..', '..', 'data', 'prompts.json'),
  ];
  for (const candidate of candidates) {
    const dir = path.dirname(candidate);
    if (existsSync(dir)) {
      return candidate;
    }
  }
  return candidates[0];
}

async function readPrompts(): Promise<PromptRecord[]> {
  const storePath = resolveStorePath();
  try {
    const raw = await fs.readFile(storePath, 'utf8');
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed)) {
      return parsed.filter((entry): entry is PromptRecord => {
        return !!entry && typeof entry === 'object' && typeof (entry as PromptRecord).id === 'string';
      });
    }
    if (parsed && typeof parsed === 'object' && Array.isArray((parsed as { prompts?: unknown }).prompts)) {
      return ((parsed as { prompts: PromptRecord[] }).prompts).filter(
        (entry) => !!entry && typeof entry === 'object' && typeof entry.id === 'string',
      );
    }
    return [];
  } catch {
    return [];
  }
}

async function writePrompts(prompts: PromptRecord[]): Promise<void> {
  const storePath = resolveStorePath();
  await fs.mkdir(path.dirname(storePath), { recursive: true });
  await fs.writeFile(storePath, JSON.stringify({ prompts }, null, 2), 'utf8');
}

export async function GET() {
  const prompts = await readPrompts();
  return NextResponse.json(
    {
      prompts,
      source: 'file-store',
      store: resolveStorePath(),
    },
    {
      headers: {
        'x-hypercode-prompts-source': 'file-store',
      },
    },
  );
}

export async function POST(req: Request) {
  let body: unknown;
  try {
    body = await req.json();
  } catch {
    return NextResponse.json({ error: 'Invalid JSON body' }, { status: 400 });
  }

  const record = (body ?? {}) as Partial<PromptRecord>;
  const id = typeof record.id === 'string' ? record.id.trim() : '';
  if (!id) {
    return NextResponse.json({ error: 'Prompt id is required' }, { status: 400 });
  }

  const prompts = await readPrompts();
  const now = new Date().toISOString();
  const existingIndex = prompts.findIndex((p) => p.id === id);
  const next: PromptRecord = {
    id,
    version: existingIndex >= 0 ? prompts[existingIndex].version + 1 : 1,
    description: typeof record.description === 'string' ? record.description : '',
    template: typeof record.template === 'string' ? record.template : '',
    updatedAt: now,
  };

  if (existingIndex >= 0) {
    prompts[existingIndex] = next;
  } else {
    prompts.push(next);
  }

  await writePrompts(prompts);
  return NextResponse.json({ prompt: next, source: 'file-store' }, { status: existingIndex >= 0 ? 200 : 201 });
}
