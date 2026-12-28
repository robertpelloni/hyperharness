"""Fix trpc ProcedureHooks typing (recursive any-node) and sonner next-themes dep."""
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")

# --- 1. sonner.tsx: drop next-themes (not a dep; sonner accepts theme="system") ---
sonner = ROOT / "packages/ui/src/components/sonner.tsx"
sonner.write_text(
    '''"use client"

import * as React from "react"
import { Toaster as Sonner } from "sonner"

type ToasterProps = React.ComponentProps<typeof Sonner>

// Theme is resolved without next-themes: the dashboard does not wrap the app in
// ThemeProvider, and Sonner's "system" default already follows prefers-color-scheme.
const Toaster = ({ ...props }: ToasterProps) => {
  return (
    <Sonner
      theme="system"
      className="toaster group"
      toastOptions={{
        classNames: {
          toast:
            "group toast group-[.toaster]:bg-background group-[.toaster]:text-foreground group-[.toaster]:border-border group-[.toaster]:shadow-lg",
          description: "group-[.toast]:text-muted-foreground",
          actionButton:
            "group-[.toast]:bg-primary group-[.toast]:text-primary-foreground",
          cancelButton:
            "group-[.toast]:bg-muted group-[.toast]:text-muted-foreground",
        },
      }}
      {...props}
    />
  )
}

export { Toaster }
''',
    encoding="utf-8",
)
print("sonner.tsx rewritten (no next-themes)")

# --- 2. package.json: add @radix-ui/react-toast (legacy use-toast needs it) ---
pkg = ROOT / "packages/ui/package.json"
t = pkg.read_text(encoding="utf-8")
if "@radix-ui/react-toast" not in t:
    t = t.replace(
        '"@radix-ui/react-switch": "^1.2.6",',
        '"@radix-ui/react-switch": "^1.2.6",\n    "@radix-ui/react-toast": "^1.2.4",',
    )
    pkg.write_text(t, encoding="utf-8")
    print("added @radix-ui/react-toast dep")
else:
    print("react-toast dep already present")

# --- 3. trpc.ts: recursive TrpcNode so hook callbacks get parameter types ---
trpc = ROOT / "packages/ui/src/utils/trpc.ts"
t = trpc.read_text(encoding="utf-8")

old_iface = '''interface ProcedureHooks {
  useQuery: (
    input?: unknown,
    options?: Partial<UseQueryOptions<unknown, Error, unknown, QueryKey>>,
  ) => {
    data: unknown;
    error: Error | null;
    isLoading: boolean;
    isFetching: boolean;
    refetch: () => void;
  };
  useMutation: (
    options?: MutationFnOptions<TInput, TOutput>,
  ) => {
    mutate: (input: unknown) => void;
    mutateAsync: (input: unknown) => Promise<unknown>;
    isLoading: boolean;
    error: Error | null;
    data: unknown;
    reset: () => void;
  };
  useSubscription: (
    input?: unknown,
    options?: {
      onData?: (data: unknown) => void;
      onError?: (err: Error) => void;
    },
  ) => { status: string; data: unknown; error: Error | null };
}'''

# The current file may have MutationFnOptions already replaced; grab current interface.
import re
m = re.search(r"interface ProcedureHooks \{.*?\n\}", t, re.S)
if not m:
    print("ProcedureHooks interface not found!")
else:
    new_iface = '''/**
 * Per-call options with typed callback parameters so `onError: (error) =>`
 * at the call site infers `error: Error` under noImplicitAny.
 */
export interface TrpcQueryOptions {
  enabled?: boolean;
  refetchInterval?: number | false;
  staleTime?: number;
  select?: (data: any) => any;
  placeholderData?: any;
  onSuccess?: (data: any) => void;
  onError?: (error: Error) => void;
  [key: string]: any;
}

export interface TrpcMutationOptions {
  onSuccess?: (data: any, variables: any, context: any) => void | Promise<void>;
  onError?: (error: Error, variables: any, context: any) => void | Promise<void>;
  onSettled?: (data: any, variables: any, context: any) => void | Promise<void>;
  [key: string]: any;
}

interface ProcedureHooks {
  useQuery: (
    input?: unknown,
    options?: TrpcQueryOptions,
  ) => {
    data: any;
    error: Error | null;
    isLoading: boolean;
    isFetching: boolean;
    refetch: () => void;
  };
  useMutation: (
    options?: TrpcMutationOptions,
  ) => {
    mutate: (input: any) => void;
    mutateAsync: (input: any) => Promise<any>;
    isLoading: boolean;
    error: Error | null;
    data: any;
    reset: () => void;
  };
  useSubscription: (
    input?: unknown,
    options?: {
      onData?: (data: any) => void;
      onError?: (err: Error) => void;
    },
  ) => { status: string; data: any; error: Error | null };
}'''
    t = t[: m.start()] + new_iface + t[m.end() :]
    print("replaced ProcedureHooks")

# Replace the deep-any export with recursive TrpcNode
old_exp = '''/**
 * Deep-any tRPC-shaped proxy.
 *
 * The archived AppRouter is not wired to the Go control plane, so there is no
 * shared procedure type to import. Pages call `trpc.<router>.<proc>.useQuery()`
 * and historically received typed results; without that router we type the
 * proxy as `any` so call sites compile and runtime errors surface as query
 * error states instead of `unknown` property-access failures.
 */
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type TrpcRouterProxy = {
  useUtils: () => any;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  [key: string]: any;
};

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export const trpc: TrpcRouterProxy = createTrpcProxy() as any;'''

new_exp = '''/**
 * Recursive procedure node: every property is another node, while the three
 * hook names resolve to the typed `ProcedureHooks` signatures above.
 *
 * The archived AppRouter is not wired to the Go control plane, so there is no
 * shared procedure type to import. This shape keeps `trpc.<router>.<proc>.useQuery()`
 * compiling with callback parameter inference (no implicit any) while remaining
 * open-ended on nested router names.
 */
type TrpcNode = ProcedureHooks & {
  [key: string]: TrpcNode;
};

export type TrpcRouterProxy = TrpcNode & {
  useUtils: () => any;
};

export const trpc: TrpcRouterProxy = createTrpcProxy() as TrpcRouterProxy;'''

if old_exp in t:
    t = t.replace(old_exp, new_exp)
    print("replaced TrpcRouterProxy export")
else:
    print("export block not found; dumping tail:")
    print(t[-800:])

trpc.write_text(t, encoding="utf-8")
print("trpc.ts written")
