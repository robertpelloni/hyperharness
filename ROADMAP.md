# HyperHarness Roadmap

## Phase 1: Foundation (COMPLETE ✅)
- [x] Port Pi's core tools to Go (read, write, edit, bash, grep, find, ls)
- [x] Tool registry with JSON Schema parameters
- [x] Session management with JSONL persistence
- [x] Memory system with knowledge base
- [x] Agent loop with streaming support

## Phase 2: Tool Parity (COMPLETE ✅)
- [x] 145+ tool surfaces from 15+ CLI harnesses
- [x] Exact tool names and parameter schemas matching source harnesses
- [x] Claude Code parity (28 tools): Agent, TodoWrite, WebSearch, LSP, Skills, etc.
- [x] Crush parity (18 tools): Background jobs, batch, diagnostics
- [x] Gemini CLI, OpenCode, Kimi, Goose, Cursor, Windsurf, Copilot, etc.
- [x] Delegation pattern: all tools delegate to foundation pi tools

## Phase 3: Infrastructure (COMPLETE ✅)
- [x] Borg Core Engine with adapter pattern
- [x] RPC system (JSON-RPC 2.0 with TCP/Unix)
- [x] Context manager (compaction, injection, token estimation)
- [x] Subagent manager (10 types)
- [x] Skill system (discovery, built-ins)
- [x] Extension manager (MCP lifecycle)
- [x] File system utilities
- [x] Provider system (15+ LLM providers)
- [x] Unified Harness integration layer

## Phase 4: Deep Integration (COMPLETE ✅)
- [x] Wire LSP tool to actual language server connections
- [x] Implement live WebSearch with Exa/Brave API
- [x] Implement live WebFetch with HTTP client
- [x] Wire TodoWrite to session persistence
- [x] Wire Agent tool to actual subagent spawning
- [x] Implement live MCP stdio transport (spawn/communicate with real servers)
- [x] Wire context compaction to actual LLM summarization
- [x] Connect knowledge base to SQLite backend with FTS5
- [x] Implement Smithery registry live discovery

## Phase 5: Production & Autonomous Core (COMPLETE ✅)
- [x] Integrate NPM `pi-package` plugins into TS PluginManager
- [x] Synchronize Memory Isolation and FTS5 to TypeScript client
- [x] Sync parity tools (Claude, Crush) to TS `tools/parity` folder
- [x] Performance benchmarks (sub-ms tool dispatch)
- [x] End-to-end integration tests with real AI models
- [x] Plugin system (Go plugins for custom tools)
- [x] Multi-agent orchestration (council debates, director mode)
- [x] Token streaming with SSE
- [x] Cost tracking and budget enforcement
- [x] Data ingestion and preprocessing module (`internal/ingest`)
- [x] CLI interface for knowledge base ingestion (`hypercode ingest`)
- [x] LLM-driven task decomposition in Council Director
- [x] Multi-agent execution loop with real tool-calling capabilities
- [x] Autonomous Autopilot mode using Director-Worker paradigm
- [x] Self-correction retry logic for subagent task failures
- [x] Cleaned repository manifests and build sanitization

## Phase 6: Ecosystem & Desktop Harness (IN PROGRESS 🚀)
- [x] Daemon hardening and crash recovery (`cmd/serve.go`)
- [x] Auto-restart logic (`cmd/serve.go`)
- [x] Comprehensive observability hooks (`cmd/serve.go`, `tui/dashboard.go`)
- [x] Resident Desktop System Tray manager (native OS tray icon, server start/stop/status, quick launch) — landed f1e1c50b, live `serve --tray` verified 2026-12-20
- [ ] Unified Consolidated Operator Dashboard (all control surfaces unified into single cohesive layout)
- [ ] VS Code extension distribution
- [ ] JetBrains plugin distribution
- [ ] Neovim integration
- [ ] CI/CD GitHub Action
- [ ] MCP marketplace integration
- [ ] Cloud-hosted version

## Phase 7: Repository Health & Convergence (2026-12)
- [x] Rebase-recovery protocol: all 5 stuck submodule rebases (litellm, amazon-q, auggie, llm-cli, mistral-vibe) safely aborted with zero progress loss (140/583/128/57/11 local commits preserved)
- [x] Subprocess hang hardening (`cmd.WaitDelay` on all exec probes) — fixes TUI `/reload` freeze
- [ ] Long-horizon: staged upstream reconciliation for forked CLI submodules (litellm especially: 20,984 upstream commits)
- [ ] Streaming unit-test coverage for all provider `StreamChat` implementations
- [ ] Full parity audit: hyperharness TUI vs pi-mono reference (snapshot tests)
- [ ] Production deployment pipeline (systemd + dashboard sync)

## Phase 8: Unified Multi-Surface Harness — CLI + TUI + GUI + Meta (GOAL 🎯)
> Full architecture: `docs/UNIFIED_HARNESS_ARCHITECTURE.md`. This is the standing
> north-star: one harness absorbing the best of Tabby/Hyper/Warp/Ghostty/Kitty/Wave
> terminals + Hermes/AngelAgent orchestration, federating every harness's sessions,
> tightly bound to HyperNexus, with a Rust core + Go control plane.
- [ ] Surface convergence: single core serving CLI, TUI, GUI, and meta-harness (one logic, many thin clients)
- [ ] GUI surface (webview over core): tabs, split panes, drag-drop blocks, rich diffs
- [ ] Meta-harness surface: drive other harnesses (Claude, Crush, Codex, Gemini, Aider) as workers
- [ ] HyperNexus as single substrate: memory + tools + MCP + billing for all surfaces

## Phase 9: Rust Core for Critical/Hot Components (GOAL 🦀)
> Right language per job: Rust for memory/thread-sensitive hot paths (no GC jitter,
> tight OS/resource handling); Go for loose, concurrent, process/network-heavy services.
- [ ] `hh-pty` — PTY spawn/IO + terminal emulation + GPU renderer (Vulkan/Metal/WGPU)
- [ ] `hh-net` — low-level networking: sockets, TLS, WebSocket, stream framing
- [ ] `hh-sched` — work-stealing execution kernel with cancellation + priority
- [ ] `hh-store` — hot-path storage: vector index, FTS5, cache, WAL (Rust), feeding HyperNexus L2 as durable truth
- [ ] `hh-crypto` — secret sealing / key handling (constant-time, memory-safe)
- [ ] `hh-term-proto` — Kitty graphics / Sixel / OSC encode+decode
- [ ] Narrow versioned IPC boundary: Go = control plane + loose services; Rust = hot/resource-critical path

## Phase 10: Terminal Engine — Absorb Tabby/Hyper/Warp/Ghostty/Kitty/Wave (GOAL 🖥️)
- [ ] Ghostty/Kitty: GPU cell rendering, Kitty graphics, Sixel, ligatures, wide-char/emoji, low input latency
- [ ] Warp: blocks (command+output as first-class objects), command palette, AI command synthesis, workflows
- [ ] Wave: block/pane model, remote context blocks, web-native embedding
- [ ] Tabby: GPU core, split panes, profile system, SSH connection management
- [ ] Hyper: JS/TS plugin surface, themes, session restore, clean tab UX
- [ ] One renderer + one scrollback model shared across CLI/TUI/GUI

## Phase 11: Universal Session Federation (GOAL 🌐)
> Manage every tool's sessions better than that tool does.
- [ ] Universal import: detect + parse session/history formats of every harness into one normalized session model
- [ ] Unified session model: DAG of turns, tool calls, edits, subagent spawns, terminal blocks
- [ ] Cross-tool continuity: resume a session as any compatible harness; move work CLI↔TUI↔GUI↔meta
- [ ] Cross-tool recall: every session embedded + searchable in HyperNexus L2 (semantic + keyword)
- [ ] Live capture: terminal blocks + agent turns stream into the session model in real time
