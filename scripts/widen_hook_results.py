"""Widen trpc hook result types to the react-query surface pages actually use."""
from pathlib import Path

ROOT = Path(r"C:\Users\hyper\workspace\hyperharness")
trpc = ROOT / "packages/ui/src/utils/trpc.ts"
t = trpc.read_text(encoding="utf-8")

old = """interface ProcedureHooks {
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
}"""

new = """interface QueryResult {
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
}"""

if old in t:
    t = t.replace(old, new, 1)
    print("ProcedureHooks widened")
else:
    print("ProcedureHooks block not found")

# Callbacks should accept any return value (toast.error returns an id).
t = t.replace(
    "onSuccess?: (data: any, variables: any, context: any) => void | Promise<void>;",
    "onSuccess?: (data: any, variables: any, context: any) => any;",
)
t = t.replace(
    "onError?: (error: Error, variables: any, context: any) => void | Promise<void>;",
    "onError?: (error: Error, variables: any, context: any) => any;",
)
t = t.replace(
    "onSettled?: (data: any, variables: any, context: any) => void | Promise<void>;",
    "onSettled?: (data: any, variables: any, context: any) => any;",
)
t = t.replace(
    "onSuccess?: (data: any) => void;",
    "onSuccess?: (data: any) => any;",
)
t = t.replace(
    "onError?: (error: Error) => void;",
    "onError?: (error: Error) => any;",
)
print("callback return types loosened")

# Update useQuery implementation return to match QueryResult
old_qr = """      return {
        data: result.data,
        error: (result.error as Error | null) ?? null,
        isLoading: result.isLoading,
        isFetching: result.isFetching,
        refetch: () => {
          void queryClient.invalidateQueries({ queryKey: ["trpc", ...path.split(".")] });
        },
      };"""
new_qr = """      const error = (result.error as Error | null) ?? null;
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
      };"""
if old_qr in t:
    t = t.replace(old_qr, new_qr, 1)
    print("useQuery return widened")
else:
    print("useQuery return block not found")

old_mr = """      return {
        mutate: (input) => mutation.mutate(input as never),
        mutateAsync: (input) => mutation.mutateAsync(input as never),
        isLoading: mutation.isPending,
        error: (mutation.error as Error | null) ?? null,
        data: mutation.data,
        reset: () => mutation.reset(),
      };"""
new_mr = """      return {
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
      };"""
if old_mr in t:
    t = t.replace(old_mr, new_mr, 1)
    print("useMutation return widened")
else:
    print("useMutation return block not found")

old_sub = "      return { status, data, error };"
new_sub = "      return { status, data, error, isError: error !== null };"
if old_sub in t:
    t = t.replace(old_sub, new_sub, 1)
    print("useSubscription return widened")
else:
    print("useSubscription return not found")

trpc.write_text(t, encoding="utf-8")
print("trpc.ts written")
