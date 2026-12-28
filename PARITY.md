# PARITY.md — HyperHarness + HyperNexus vs the majors

Living comparison, updated each tuning pass. Claims carry a verifier + date;
anything unverified is labeled as such. (Initial version: Bobbi,
2026-12-28, from live probes on pink.)

| Axis | HyperHarness + HyperNexus | mimocode | Pi | Muse / Codex class |
|---|---|---|---|---|
| Runtime maturity | Alpha (v0.5.0-alpha.7). Headless `pipe` mode PROVEN 2026-12-28 (Bobbi): completes prompts + tool tasks on MiMo via pink LiteLLM. No fleet soak yet. | Fleet-proven: 12 tabs daily | Proven single-agent | Commercial-grade polish |
| Tool calling | Text-protocol (XML tool_call tags). JSON dialect + function/parameter dialect both parsed (F5, 2026-12-28). Registry holds hundreds of parity tools, but the system prompt advertises a hardcoded 15 + mcp (F4 — generation-from-registry still open). | Native tool calling, proven incl. large writes | Native | Native, heavily tuned |
| MCP | CONSUMES any MCP server via ~/.borg/mcp.json — stdio + streamable HTTP (F3, 2026-12-28) — and HyperNexus SERVES a live 15,888-tool registry at hypernexus.site/mcp (verified two-sided via /stats). Strongest axis: HH+HN are MCP infrastructure, not just clients. | Consumes MCP | Consumes MCP | Consumes MCP |
| Providers / routing | Env-cascade providers with hardcoded endpoints; OpenAI-compatible base URL now supported (F1) → routes via pink LiteLLM to MiMo (live), Cohere-via-Bifrost, etc. Xiaomi direct provider stale (F6). | Multi-provider incl. Bifrost VK routing | Multi-provider | Single-vendor tuned |
| Session / memory | One-shot pipe today; serve/TUI sessions exist; cross-cycle persistence is pilot work (F7). Fleet memory files remain the deep layer. | Shared session DB, --continue semantics | Session files | Strong local memory |
| Fleet supervision | Not yet: loop/watchdog stack is mimocode-shaped. Pilot adapts it per tab (F7). | Native habitat | No | No |
| Ecosystem | Vendored reference forest + HyperNexus skills library: raw material, not yet an ecosystem. | Small | Small | Marketplaces, plugins, docs |

## Scoreboard (2026-12-28)
- Ahead: MCP infrastructure (registry size, live endpoint, two-sided verified calls).
- At parity after today's fixes: basic headless agent work on a major model route.
- Behind: runtime soak, session persistence, prompt/registry drift (F4 proper fix), ecosystem.
- The migration program (one tab at a time, five-point done-bar per tab)
  is the machine for closing the soak gap; this file is re-scored each pass.
