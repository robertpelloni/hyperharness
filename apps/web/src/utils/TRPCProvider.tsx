"use client";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { attachQueryClient, trpc } from "@borg/ui";
import React, { useState } from "react";

/**
 * Client boundary for the dashboard. The tRPC-shaped client is fetch-backed
 * (see packages/ui/src/utils/trpc.ts); this provider only supplies the
 * react-query cache that backs its hooks.
 */
export function TRPCProvider({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(() => {
    const client = new QueryClient({
      defaultOptions: {
        queries: {
          retry: 1,
          refetchOnWindowFocus: false,
        },
      },
    });
    attachQueryClient(client);
    return client;
  });

  // trpc is a stable Proxy; referenced so the bundler keeps the export live.
  void trpc;

  return (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
}
