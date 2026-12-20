# HyperHarness TODO

## Phase 5: Production Refinement
- [x] Implement actual LLM summarization for context compaction
- [x] Add budget enforcement and cost tracking to DirectorAgent
- [x] Fix budget timestamp handling (After -> !Before)
- [x] Feature Registry scaffolding (internal/features)
- [x] Register all extensions as discoverable features
- [x] Markdown renderer (tui/markdown_renderer.go)
- [x] Tool Execution Dispatcher (agents/tool_dispatcher.go)
- [x] Adapter interfaces (internal/adapters/adapters.go)
- [x] Integrate ToolDispatcher + Budget into Director
- [x] Implement Debate Mode for failing code edits
- [x] Optimize subagent tool permissions based on role
- [x] Add real-time streaming status updates to TUI
- [x] Replace stub tool handlers with production implementations
- [x] Add /debate slash command wiring council into TUI
- [x] Add /save and /load session persistence commands
- [x] Resolve legacy merge conflict markers across web UI and package manifests
- [x] Sanitize build scripts (build.sh, start.sh) for dual-binary targets (hypercode and hyperharness)

## Phase 6: Ecosystem & Desktop Integration
- [x] Desktop System Tray integration (internal/tray via systray) to manage daemon lifecycle, inspect status, and quit servers cleanly — landed f1e1c50b (2026-12-18), tests green
- [ ] Complete consolidated single-page unified control plane view for operator dashboard
- [ ] MCP marketplace client connector and discovery integration
- [ ] VS Code and JetBrains IDE extensions packaging and distribution pipeline

## Phase 7: Consolidation & Health (2026-12 audit)
- [x] Fix TestProcessSlashCommandReload indefinite hang (Windows .cmd shim pipes not closed on kill — fixed with cmd.WaitDelay)
- [x] Fix getGitBranch missing timeout (same hang class)
- [ ] Reconcile submodule upstream divergence (local commits preserved via rebase-abort):
  - litellm 140 local vs 20,984 upstream — needs staged merge strategy
  - amazon-q-developer-cli 583 local commits ahead
  - auggie 128 local commits ahead
  - llm-cli 57 local commits ahead
  - mistral-vibe 11 local commits ahead
- [x] Reconcile feature branches into main (verified 2026-12-19: both branches fully merged, 0 ahead of main; feat/... is 109 behind, jules-5435997250800630192 is 105 behind — no stranded work)
- [x] Add unit tests for provider StreamChat callback paths (SSE parse, error propagation, token accounting) — internal/ai/llm_test.go + llm/providers_test.go, both packages PASS (2026-12-19)
- [ ] Replace remaining stub tool handlers with production implementations (verify via /tools)
- [ ] Sub-agent permission model enforcement in debate + council flows
- [ ] Verify dashboard unified single-page control plane against Pi-Mono reference
- [x] One UI by Default audit (Robert Dec 18 FINAL 22:41) against apps/web surfaces — **done 2026-12-20**. Found the uiparity `parity|enhanced` mode was a blanket tier gate hiding 10/27 nav routes (Director, Audit, Tests, Inspector, Chronicle, Council, Command Center, Context, Submodules) behind `state.visible`. Fixed: `Navigation.tsx` now renders `state.all` (nothing gated). ParitySwitch removed from nav (it became a no-op control = Zero-Ambiguity violation). Engine tier metadata kept as competitive-audit catalog only. **Open question for Robert:** is the parity/enhanced mode wanted as a case-by-case *organizational* split on specific surfaces? If so it must reorder/label, never hide.

## Known Test Gaps
- Full go test ./... exceeds 300s from cold cache (many packages); run per-package in CI sharding
- tui suite previously hung forever on /reload — root cause fixed 2026-12 (WaitDelay), regression-test with subprocess timeout bound