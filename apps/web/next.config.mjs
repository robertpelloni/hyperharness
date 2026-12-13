/** @type {import('next').NextConfig} */
const nextConfig = {
  // @borg/ui ships TypeScript source from the workspace; Next must transpile it.
  transpilePackages: ["@borg/ui", "@borg/core"],
  // No rewrite for /api/trpc: the App Router handler at
  // app/api/trpc/[trpc]/route.ts already walks HYPERCODE_TRPC_UPSTREAM and the
  // default upstream list, then answers from local dashboard compat fallback.
  // A rewrite here would shadow that handler and (with the old default)
  // proxy tRPC at whatever happens to sit on :4000 (often LiteLLM, which 404s).
  async rewrites() {
    return [];
  },
};

export default nextConfig;
