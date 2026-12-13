"use client";

/**
 * Fetch-backed tRPC-shaped client for the HyperHarness dashboard.
 *
 * Why not `@trpc/react-query` against a typed AppRouter?
 * The archived typed router lives in `archive/ts-legacy` and is not wired to
 * the Go control plane that actually serves this dashboard. This client keeps
 * the call shape every page already uses (`trpc.<router>.<proc>.useQuery`) while
 * talking HTTP to the live server, so pages surface real error states instead
 * of dead stubs.
 */
import * as React from "react";
import {
  useQuery,
  useMutation,
  useQueryClient,
  type UseQueryOptions,
  type QueryKey,
  type QueryClient,
} from "@tanstack/react-query";

type AnyRecord = Record<string, unknown>;

export interface TrpcRequestResult<T = unknown> {
  result?: { data: T };
  data?: T;
  error?: { message?: string; code?: string; data?: unknown };
}

function resolveBase(): string {
  const fromEnv = process.env.NEXT_PUBLIC_TRPC_URL?.trim();
  if (fromEnv) {
    const trimmed = fromEnv.replace(/\/$/, "");
    return trimmed.endsWith("/trpc") || trimmed.endsWith("/api/trpc")
      ? trimmed
      : `${trimmed}/api/trpc`;
  }
  if (typeof window !== "undefined") {
    return `${window.location.origin}/api/trpc`;
  }
  return "http://localhost:4000/api/trpc";
}

function encodeInput(input: unknown): string {
  if (input === undefined || input === null) return "";
  return `?input=${encodeURIComponent(JSON.stringify(input))}`;
}

async function requestProcedure<T>(
  path: string,
  input: unknown,
  kind: "query" | "mutation" | "subscription",
): Promise<T> {
  const base = resolveBase();
  const url = `${base}/${path}${kind === "query" ? encodeInput(input) : ""}`;
  const res = await fetch(url, {
    method: kind === "query" ? "GET" : "POST",
    headers: { "content-type": "application/json" },
    body: kind === "query" ? undefined : JSON.stringify(input ?? {}),
    credentials: "include",
  });

  const text = await res.text();
  let payload: TrpcRequestResult<T> | T | null = null;
  try {
    payload = text ? (JSON.parse(text) as TrpcRequestResult<T> | T) : null;
  } catch {
    payload = null;
  }

  if (!res.ok) {
    const errObj = payload as TrpcRequestResult<T> | null;
    const message =
      errObj?.error?.message ||
      (typeof payload === "string" && payload) ||
      `Request failed (${res.status})`;
    throw new Error(message);
  }

  if (payload && typeof payload === "object" && "error" in (payload as AnyRecord)) {
    const err = (payload as TrpcRequestResult<T>).error;
    if (err) throw new Error(err.message || "Procedure failed");
  }

  if (payload && typeof payload === "object" && "result" in (payload as AnyRecord)) {
    return (payload as TrpcRequestResult<T>).result!.data as T;
  }
  return payload as T;
}

function procKey(path: string, input?: unknown): QueryKey {
  return ["trpc", ...path.split("."), input ?? null];
}

// Loose options bag: react-query's UseMutationOptions is invariant in its
// context param, so a strict alias forces every call site to spell out four
// type args. Pages pass a partial onSuccess/onError shape; keep it permissive.
// eslint-disable-next-line @typescript-eslint/no-explicit-any
type MutationFnOptions<TInput = unknown, TOutput = unknown> = any;

/**
 * Per-call options with typed callback parameters so `onError: (error) =>`
 * at the call site infers `error: Error` under noImplicitAny.
 */
export interface TrpcQueryOptions {
  enabled?: boolean;
  refetchInterval?: number | false;
  staleTime?: number;
  select?: (data: any) => any;
  placeholderData?: any;
  onSuccess?: (data: any) => any;
  onError?: (error: Error) => any;
  [key: string]: any;
}

export interface TrpcMutationOptions {
  onSuccess?: (data: any, variables: any, context: any) => any;
  onError?: (error: Error, variables: any, context: any) => any;
  onSettled?: (data: any, variables: any, context: any) => any;
  [key: string]: any;
}

interface QueryResult {
  data: any;
  error: Error | null;
  isLoading: boolean;
  isFetching: boolean;
  isPending: boolean;
  isError: boolean;
  isSuccess: boolean;
  status: 'pending' | 'error' | 'success';
  refetch: () => void;
}

interface MutationResult {
  mutate: (input?: any) => void;
  mutateAsync: (input?: any) => Promise<any>;
  isLoading: boolean;
  isPending: boolean;
  isError: boolean;
  isSuccess: boolean;
  error: Error | null;
  data: any;
  variables: any;
  reset: () => void;
}

interface ProcedureHooks {
  useQuery: (input?: unknown, options?: TrpcQueryOptions) => QueryResult;
  useMutation: (options?: TrpcMutationOptions) => MutationResult;
  useSubscription: (
    input?: unknown,
    options?: {
      onData?: (data: any) => void;
      onError?: (err: Error) => void;
    },
  ) => { status: string; data: any; error: Error | null; isError: boolean };
}

const hookCache = new Map<string, ProcedureHooks>();

function getProcedureHooks(path: string): ProcedureHooks {
  const cached = hookCache.get(path);
  if (cached) return cached;

  const hooks: ProcedureHooks = {
    useQuery(input, options) {
      const queryClient = useQueryClient();
      const key = procKey(path, input);
      const result = useQuery({
        queryKey: key,
        queryFn: () => requestProcedure(path, input, "query"),
        ...options,
      });
      const error = (result.error as Error | null) ?? null;
      return {
        data: result.data,
        error,
        isLoading: result.isLoading,
        isFetching: result.isFetching,
        isPending: result.isLoading,
        isError: result.isError,
        isSuccess: result.isSuccess,
        status: (result.isPending ? 'pending' : result.isError ? 'error' : 'success') as QueryResult['status'],
        refetch: () => {
          void queryClient.invalidateQueries({ queryKey: ["trpc", ...path.split(".")] });
        },
      };
    },
    useMutation(options) {
      const queryClient = useQueryClient();
      const mutation = useMutation({
        mutationFn: (input: unknown) => requestProcedure(path, input, "mutation"),
        ...options,
        onSuccess: (data, vars, ctx) => {
          void queryClient.invalidateQueries({
            queryKey: ["trpc", ...path.split(".").slice(0, -1)],
          });
          options?.onSuccess?.(data as never, vars as never, ctx as never);
        },
      });
      return {
        mutate: (input?: any) => mutation.mutate(input as never),
        mutateAsync: (input?: any) => mutation.mutateAsync(input as never),
        isLoading: mutation.isPending,
        isPending: mutation.isPending,
        isError: mutation.isError,
        isSuccess: mutation.isSuccess,
        error: (mutation.error as Error | null) ?? null,
        data: mutation.data,
        variables: mutation.variables,
        reset: () => mutation.reset(),
      };
    },
    useSubscription(input, options) {
      const [status, setStatus] = React.useState("idle");
      const [data, setData] = React.useState<unknown>(undefined);
      const [error, setError] = React.useState<Error | null>(null);
      const optionsRef = React.useRef(options);
      optionsRef.current = options;

      React.useEffect(() => {
        let cancelled = false;
        setStatus("connecting");

        const tick = () => {
          requestProcedure(path, input, "query")
            .then((payload) => {
              if (cancelled) return;
              setData(payload);
              setStatus("open");
              optionsRef.current?.onData?.(payload);
            })
            .catch((err: Error) => {
              if (cancelled) return;
              setError(err);
              setStatus("error");
              optionsRef.current?.onError?.(err);
            });
        };

        tick();
        const timer = window.setInterval(tick, 5000);
        return () => {
          cancelled = true;
          window.clearInterval(timer);
        };
      }, [path, JSON.stringify(input ?? null)]);

      return { status, data, error, isError: error !== null };
    },
  };

  hookCache.set(path, hooks);
  return hooks;
}

const HOOK_NAMES = new Set([
  "useQuery",
  "useMutation",
  "useSubscription",
]);

/** Module-level client, set by TRPCProvider so useUtils() can invalidate. */
let sharedQueryClient: QueryClient | null = null;

export function attachQueryClient(client: QueryClient): void {
  sharedQueryClient = client;
}

function createUtilsProxy(): AnyRecord {
  return new Proxy({} as AnyRecord, {
    get(_target, router) {
      if (typeof router !== "string") return undefined;
      return new Proxy({} as AnyRecord, {
        get(_t, proc) {
          if (typeof proc !== "string") return undefined;
          const prefix = ["trpc", ...`${router}.${proc}`.split(".")];
          return {
            invalidate: () => {
              void sharedQueryClient?.invalidateQueries({ queryKey: prefix });
            },
            refetch: () => {
              void sharedQueryClient?.invalidateQueries({ queryKey: prefix });
            },
          };
        },
      });
    },
  });
}

function createTrpcProxy(prefix = ""): AnyRecord {
  return new Proxy({} as AnyRecord, {
    get(_target, prop) {
      if (typeof prop !== "string") return undefined;
      if (prop === "useUtils") {
        return () => createUtilsProxy();
      }
      // `trpc.a.b.useQuery` — hooks live on the procedure path `a.b`.
      if (HOOK_NAMES.has(prop) && prefix) {
        return getProcedureHooks(prefix)[prop as keyof ProcedureHooks];
      }
      const path = prefix ? `${prefix}.${prop}` : prop;
      return createTrpcProxy(path);
    },
  });
}

/**
 * Recursive procedure node: every property is another node, while the three
 * hook names resolve to the typed ProcedureHooks signatures above.
 *
 * The archived AppRouter is not wired to the Go control plane, so there is no
 * shared procedure type to import. This shape keeps trpc.<router>.<proc>.useQuery()
 * compiling with callback parameter inference (no implicit any) while remaining
 * open-ended on nested router names.
 */
type TrpcNode = ProcedureHooks & {
  [key: string]: TrpcNode;
};

export type TrpcRouterProxy = TrpcNode & {
  useUtils: () => any;
};

export const trpc: TrpcRouterProxy = createTrpcProxy() as TrpcRouterProxy;

export { resolveBase as resolveTrpcBaseUrl };
