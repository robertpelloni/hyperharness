# HyperHarness TODO

## Phase 5: Production Refinement
- [x] Implement actual LLM summarization for context compaction
- [x] Add budget enforcement and cost tracking to DirectorAgent
- [x] Fix budget timestamp handling (After → !Before)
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
- [x] Sanitize build scripts (`build.sh`, `start.sh`) for dual-binary targets (`hypercode` and `hyperharness`)

## Phase 6: Ecosystem & Desktop Integration
- [ ] Desktop System Tray integration (`internal/tray` via systray) to manage daemon lifecycle, inspect status, and quit servers cleanly
- [ ] Complete consolidated single-page unified control plane view for operator dashboard
- [ ] MCP marketplace client connector and discovery integration
- [ ] VS Code and JetBrains IDE extensions packaging and distribution pipeline

## Phase 7: Consolidation & Health (2026-12 audit)
- [x] Fix `TestProcessSlashCommandReload` indefinite hang (Windows `.cmd` shim pipes not closed on kill — fixed with `cmd.WaitDelay`)
- [x] Fix `getGitBranch` missing timeout (same hang class)
- [ ] Reconcile submodule upstream divergence (local commits preserved via rebase-abort):
  - `litellm` 140 local vs 20,984 upstream — needs staged merge strategy
  - `amazon-q-developer-cli` 583 local commits ahead
  - `auggie` 128 local commits ahead
  - `llm-cli` 57 local commits ahead
  - `mistral-vibe` 11 local commits ahead
- [ ] Add unit tests for provider `StreamChat` callback paths (SSE parse, error propagation, token accounting)
- [ ] Replace remaining stub tool handlers with production implementations (verify via `/tools`)
- [ ] Sub-agent permission model enforcement in debate + council flows
- [ ] Verify dashboard unified single-page control plane against Pi-Mono reference

## Known Test Gaps
- Full `go test ./...` exceeds 300s from cold cache (many packages); run per-package in CI sharding
- `tui` suite previously hung forever on `/reload` — root cause fixed 2026-12 (WaitDelay), regression-test with subprocess timeout bound
