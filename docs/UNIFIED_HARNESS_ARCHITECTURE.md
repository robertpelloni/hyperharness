# HyperHarness — Unified Multi-Surface Harness Architecture

> **Status: project goal / target architecture.** This document defines the
> destination for HyperHarness: one harness that absorbs the best of every
> terminal emulator and agent framework, federates the sessions of every other
> tool, runs as CLI + TUI + GUI + meta-harness, and is bound tightly to
> HyperNexus. It is the standing goal the roadmap drives toward. Items marked
> _(target)_ are designed but not yet built; see `ROADMAP.md` for status.

## 1. North star

Build **the single most capable, efficient, and complete agent harness** — one
binary family that:

- Combines the best terminal technology (Tabby, Hyper, Warp, Ghostty, Kitty,
  Wave) into an embedded, GPU-accelerated terminal engine that is faster and
  more capable than any of them individually.
- Combines the best agent-loop and orchestration ideas (Hermes, AngelAgent, and
  every other CLI/TUI/GUI harness we have ported) into one coherent control
  plane.
- Manages **our own sessions and every other tool's sessions better than they
  do** — a universal session federation layer.
- Runs on every surface: **CLI, TUI, GUI, and a meta-harness** that drives the
  others, all sharing one core and one memory.
- Is **tightly knit with HyperNexus**: best memory, best native tools, best MCP,
  best terminals, all routed through the HyperNexus control plane.
- Uses the **right language for each job**: Rust for the critical, hot,
  memory-and-thread-sensitive components; Go for the loose, concurrent,
  process-and-network-heavy services.

This is deliberately ambitious. The value is in the *convergence*: every
capability that today lives in a separate tool becomes one well-integrated,
observable, recoverable system.

## 2. Why convergence (the problem)

Today a serious operator runs many excellent but fragmented tools:

| Concern | Best-in-class today | Fragmentation cost |
|---|---|---|
| Terminal emulation | Ghostty, Kitty, Warp | Three renderers, no shared session model |
| Terminal UX | Hyper, Tabby, Wave (tabs, splits, blocks) | Each has its own plugin/pane model |
| Agent loop | Hermes, AngelAgent, Claude, Crush | Incompatible tools, prompts, session formats |
| Sessions | Every CLI/IDE keeps its own JSONL | No cross-tool continuity or search |
| Memory | HyperNexus L2, local stores | Not wired into every surface |
| MCP | HyperNexus bridge, per-tool clients | Duplicated connections, no pooling |
| Orchestration | hypercode swarm/council | Not reachable from every harness |

The cost is duplicated context, duplicated connections, and no single source of
truth. Convergence removes the seams.

## 3. Surfaces (CLI + TUI + GUI + meta)

Four surfaces, one core. All four talk to the same `core` over the same RPC and
share the same sessions, memory, and tool registry.

1. **CLI (`hyperharness`)** — non-interactive and interactive terminal agent.
   Scriptable, pipeable, headless-friendly. This is the primitive every other
   surface builds on. _(CLI loop exists; polish ongoing.)_
2. **TUI (`hyperharness tui`)** — full-screen terminal dashboard: session
   browser, live tool/LLM traffic inspector, memory explorer, council viewer.
   The operator's cockpit for a single terminal. _(dashboard scaffold exists;
   full TUI ongoing.)_
3. **GUI (`hyperharness gui`)** — desktop app (webview over the same core) with
   tabs, split panes, drag-drop blocks, and rich diffs. Targets the Warp/Wave
   "block" UX and Ghostty-class rendering via the embedded terminal engine.
   _(target)_
4. **Meta-harness (`hyperharness meta`)** — the orchestration surface that
   drives *other* harnesses as workers: spawn/monitor/control Claude, Crush,
   Codex, Gemini, Aider, etc., collect their results, and fold their sessions
   back into federation. _(target; subagent manager is the seed.)_

Every surface is a thin client. Logic lives once, in the core.

## 4. Language split (Rust core + Go control plane)

The single most important structural decision: **use the right language per
component**, not one language for everything.

### Rust — critical, hot, memory- and thread-sensitive

Rust gives zero-cost abstractions, fearless concurrency, no GC pauses, and
tight OS/resource control. Ideal for the components where latency, throughput,
and memory safety under load matter most:

| Crate | Responsibility | Why Rust |
|---|---|---|
| `hh-pty` | PTY spawn/IO, terminal emulation, GPU renderer (Vulkan/Metal/WGPU), scrollback | Frame-budget rendering, no GC jitter, memory-safe concurrent buffers |
| `hh-net` | Low-level networking: sockets, TLS, HTTP/3, WebSocket, stream framing | Tight memory management, async IO, OS resource handling |
| `hh-sched` | The execution kernel: work-stealing task scheduler, cancellation, priority | Multithreading without data races, deterministic shutdown |
| `hh-store` | Hot-path storage: vector index, FTS5, cache, WAL, page cache | Predictable latency, zero-copy reads |
| `hh-crypto` | Secret sealing, key handling, hashing | Constant-time, memory-safe (no secrets left in GC heap) |
| `hh-term-proto` | Terminal protocol encode/decode (Kitty graphics, Sixel, OSC) | Byte-level parsing, hot path |

Rust components ship as a single optimized binary and are embedded by, or
exposed over IPC to, the Go layer.

### Go — loose, concurrent, process- and network-heavy services

Go's goroutines ("virtual threads"), simple concurrency, and fast compile make
it ideal for the many-process, many-connection service layer where developer
velocity and loose coupling win:

| Package | Responsibility | Why Go |
|---|---|---|
| `internal/orchestrator` | Control plane, REST/tRPC, routing | Many concurrent sessions, simple fan-out |
| `tools/` | Tool registry + 1:1 parity surface | Hot-swappable, fast iteration |
| `internal/subagents`, council, swarm | Multi-agent orchestration | Many lightweight processes |
| `internal/mcp` (bridge) | MCP lifecycle, pooling, discovery | Many long-lived connections |
| `llm/providers` | Provider routing, fallbacks | Concurrent quota/budget tracking |
| Daemons (`borgd`, `borgmcpd`, `borgmemd`, `borgingest`) | Background services | Cheap goroutine-per-job |
| Session federation | Import/normalize/persist sessions | Concurrent parsers |

### The boundary

Go owns the **control plane and everything loose**. Rust owns **everything hot
or resource-critical**. They communicate over a narrow, versioned IPC (Unix
socket / named pipe / in-process FFI). Go never touches raw sockets for
high-throughput paths; Rust never owns business logic. This keeps the critical
path fast and safe without sacrificing iteration speed where it matters.

## 5. Terminal engine — absorbing Tabby, Hyper, Warp, Ghostty, Kitty, Wave

Rather than run six terminals, we take the best ideas into one engine
(`hh-pty` + `hh-term-proto`), exposed through all surfaces:

- **From Ghostty/Kitty** _(target)_: GPU-accelerated cell rendering, Kitty
  graphics protocol, Sixel, ligatures, correct wide-char/emoji handling, low
  input latency.
- **From Warp** _(target)_: *blocks* (command + output as a first-class object),
  command palette, AI command synthesis, output sharing, workflows.
- **From Wave** _(target)_: block/pane model, remote context blocks, web-native
  embedding.
- **From Tabby** _(target)_: GPU terminal core, split panes, profile system,
  SSH connection management.
- **From Hyper** _(target)_: extensible plugin surface (JS/TS), themes, session
  restore, clean tab UX.

The engine is a Rust library; the CLI/TUI use it inline, the GUI embeds it via
the webview's terminal widget. One renderer, one scrollback model, one set of
features everywhere.

## 6. Session federation — better than every native tool

The differentiating promise: **HyperHarness manages every tool's sessions better
than that tool does.**

- **Universal import** _(target)_: detect and parse the session/history formats
  of every harness (Claude Code, Crush, Codex, Gemini, Aider, OpenCode, Goose,
  Tabby/Hyper/Warp/Wave terminal transcripts) into one normalized session model.
- **Unified model**: a session is a DAG of turns, tool calls, edits, subagent
  spawns, and terminal blocks — richer than any single source's flat log.
- **Cross-tool continuity**: resume a session *as* any compatible harness; move
  work between CLI, TUI, GUI, and meta without losing context.
- **Better recall**: every session is embedded in HyperNexus L2 and searchable
  across all tools at once (semantic + keyword).
- **Live capture** _(target)_: terminal blocks and agent turns stream into the
  session model in real time, so the meta-harness sees what every worker is
  doing.

## 7. HyperNexus integration (the "best everything")

HyperNexus is the substrate that makes the convergence coherent:

- **Memory** _(target deepening)_: L2 vector memory is the canonical store for
  every surface and every federated session. `hh-store` is the hot cache; HN L2
  is the durable truth.
- **Native tools**: HyperNexus kernel/registry tools are first-class in the tool
  registry, reachable from every surface.
- **MCP** _(target)_: one MCP bridge (pooled, discovered, ranked) instead of
  per-tool clients. Tool discovery (60+ servers) feeds the registry.
- **Knowledge graph** _(target)_: entities/relations from sessions and repos
  live in HN L3 and inform routing and recall.
- **Sessions & bus** _(target)_: HyperNexus session bus is the transport for
  meta-harness dispatch across harnesses and machines.
- **Billing/quota** _(target)_: provider budget enforcement routes through HN
  billing status.
- **Security/enclave**: secrets and capability gating route through the HN
  enclave (VRL-1) and enterprise RBAC.

## 8. Design principles (inherited + extended)

1. **Right language per component** — Rust for hot/critical, Go for loose/
   concurrent. (new)
2. **Local-first, cloud-aware** — full local sovereignty, seamless remote.
3. **Truth over hype** — every surface reflects real runtime state.
4. **Visible systems** — LLM traffic, tool calls, MCP traffic, terminal blocks
   all inspectable.
5. **Interoperability over reinvention** — wrap/assimilate the best (ripgrep,
   SQLite, LanceDB, ghostty/kitty protocols) rather than reimplement poorly.
6. **Continuity over novelty** — recovery, crash resilience, session
   persistence first.
7. **One core, many surfaces** — never fork logic per UI.

## 9. What we are not doing

- Not forking six terminal codebases — we absorb *ideas*, we do not vendor six
  renderers.
- Not rewriting the whole Go codebase in Rust — only the hot path.
- Not sacrificing the reliability already achieved in Phases 1–6 for reach.

## 10. Success criteria

- One binary family (`hyperharness`) with CLI, TUI, GUI, and meta surfaces
  sharing one core and one session store.
- Terminal engine matches or beats Ghostty/Warp on latency and features.
- Every major harness's sessions import, search, and resume through us.
- Rust core components carry the hot paths with measured latency/throughput
  wins over the all-Go baseline.
- HyperNexus is the single memory/tool/MCP/billing substrate for all surfaces.
