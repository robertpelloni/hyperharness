# PARITY.md — HyperHarness + HyperNexus vs the majors

Living comparison, updated each tuning pass. Claims carry a verifier + date;
anything unverified is labeled as such. (Initial version: Bobbi,
2026-12-28, from live probes on pink.)

| Axis | HyperHarness + HyperNexus | mimocode | Pi | Muse / Codex class |
|---|---|---|---|---|
| Runtime maturity | Alpha (v0.5.0-alpha.7). Headless `pipe` mode PROVEN 2026-12-28 (Bobbi): completes prompts + tool tasks on MiMo via pink LiteLLM. No fleet soak yet. | Fleet-proven: 12 tabs daily | Proven single-agent | Commercial-grade polish |
| Tool calling | Text-protocol (XML tool_call tags). JSON dialect + function/parameter dialect both parsed (F5, 2026-12-28). Registry holds hundreds of parity tools, but the system prompt advertises a hardcoded 15 + mcp (F4 — generation-from-registry still open). | Native tool calling, proven incl. large writes | Native | Native, heavily tuned |
| MCP | CONSUMES any MCP server via ~/.borg/mcp.json — stdio + streamable HTTP (F3, 2026-12-28) — and HyperNexus SERVES a live 15,888-tool registry at hypernexus.site/mcp (verified two-sided via /stats). Strongest axis: HH+HN are MCP infrastructure, not just clients. | Consumes MCP | Consumes MCP | Consumes MCP |
| Providers / routing | Env-cascade providers with hardcoded endpoints; OpenAI-compatible base URL now supported (F1) → routes DIRECT to MiMo (LiteLLM removed 2026-12-29) (live), Cohere-via-Bifrost, etc. Xiaomi direct provider stale (F6). | Multi-provider incl. Bifrost VK routing | Multi-provider | Single-vendor tuned |
| Session / memory | Pipe session persistence SHIPPED 2026-12-29 (F7): --session/--fresh/--dir, atomic JSON history per tab; fleet pilot running on the hyperharness tab. Fleet memory files remain the deep layer. | Shared session DB, --continue semantics | Session files | Strong local memory |
| Fleet supervision | Not yet: loop/watchdog stack is mimocode-shaped. Pilot adapts it per tab (F7). | Native habitat | No | No |
| Ecosystem | Vendored reference forest + HyperNexus skills library: raw material, not yet an ecosystem. | Small | Small | Marketplaces, plugins, docs |

## Scoreboard (2026-12-28)
- Ahead: MCP infrastructure (registry size, live endpoint, two-sided verified calls).
- At parity after today's fixes: basic headless agent work on a major model route.
- Behind: runtime soak, session persistence, prompt/registry drift (F4 proper fix), ecosystem.
- The migration program (one tab at a time, five-point done-bar per tab)
  is the machine for closing the soak gap; this file is re-scored each pass.

## Route matrix â€” same task, three ways to MiMo (2026-12-28, Bobbi)

Task (identical for every route, one run each): connect the mcp tool to
hypernexus, search "courses", call apex-ai-academy__list_courses, report
the first course title. Correct answer: "Set up your first agent".
Every passing run is corroborated in the gateway /stats tool-call count.

| Route | Result | Wall time | Notes |
|---|---|---|---|
| HH â†’ MiMo DIRECT (native Xiaomi provider â†’ token-plan-sgp) | PASS | 26.0 s | Needed the F6 fix in ResolveProvider's own table (a second provider table existed and was patched first â€” both now fixed). First attempt failed on the stale default host api.xiaomi.com (DNS); second on a stale key copy (see F10). |
| HH â†’ Bifrost â†’ pink LiteLLM â†’ MiMo | PASS | 32.8 s | The chain as it exists after the 2026-12-28 Bifrost fix (Bifrost's MiMo provider rides the LiteLLM hop â€” there is no direct Bifrostâ†’Xiaomi leg until Robert enters the new key in Bifrost admin). Slowest: two gateway hops + full HN tools/list pagination per cold process. |
| HH â†’ pink LiteLLM â†’ MiMo | PASS (route RETIRED 2026-12-29 - LiteLLM removed everywhere on Robert's ruling; pilot now runs the DIRECT route) | 21.6 s | Fastest of the three in this single-run comparison; fewest hops. This is the route AngelAgent's demo tenant uses. |

Caveats: n=1 per route, cold MCP cache each run (159-page tools/list
dominates the shared cost â€” see F8), home-network variance applies.
Token counts are not comparable yet: `pipe` does not print usage (F11).
Ordering held across the day's other runs too (LiteLLM route consistently
the snappiest), but treat the gaps as indicative, not measured fact.

