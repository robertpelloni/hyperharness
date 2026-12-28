# FEEDBACK.md — HyperHarness tuning inbox

Every item: dated, sourced, statused. Sources in authority order:
Robert's seat verdicts > HH structured logs > lane observations > verification passes.
Worked by the hyperharness lane in a recurring tuning pass: fix → test → commit → mark.

## 2026-12-28 — HH pilot session (Bobbi, HyperNexus lane, verified on pink)

- **F1 [fixed]** No OpenAI-compatible base-URL support: `agent.ResolveProvider`
  ignored `OPENAI_BASE_URL`, so HH could not use the pink LiteLLM gateway
  (or any custom OpenAI-wire endpoint). Fixed: `openAIFromEnv` honors
  `OPENAI_BASE_URL` (base or full /chat/completions URL) + `OPENAI_MODEL`.
  Verified: `hypercode pipe` answered via LiteLLM → MiMo (mimo-pro).
- **F2 [fixed]** Streaming self-deadlock: the StreamChat chunk callback in
  `AgentLoop.Run` wrapped `emit()` in `l.mu.Lock()` while `emit()` takes
  `l.mu.RLock()` — Go RWMutex is not reentrant, so the first streamed chunk
  deadlocked the process ("all goroutines are asleep"). Almost certainly
  means pipe mode had never completed against a live streaming provider.
  Fixed by removing the redundant lock (emit self-synchronizes).
  Verified: pipe completes, exit 0.
- **F3 [fixed]** The `mcp` gateway tool was a stub: search returned a
  placeholder string and tool calls errored ("requires agent runtime
  integration"). Implemented `mcp/gateway.go`: lazy connect to servers in
  `~/.borg/mcp.json` (stdio via command, streamable HTTP via new `url`
  field), tools/list with pagination + cache, search, and real tools/call
  routing. Verified end-to-end: HH connected to https://hypernexus.site/mcp
  (15,888 tools), searched, and called apex-ai-academy__list_courses —
  corroborated in the gateway's own /stats (call #2, 316 ms, no error).
- **F4 [fixed]** The system prompt's tool list is a HARDCODED 15-tool subset
  ("Available: read, write, edit, bash, ...") decoupled from the registry —
  the model cannot use tools it is never told about (this hid `mcp`).
  Interim fix: `mcp` + its calling contract added to the prompt.
  **Proper fix still open:** generate the Available list from the registry
  (or a curated capability summary), so prompt and registry cannot drift.
- **F5 [fixed]** Tool-call dialect intolerance: the loop's parser accepted
  only `<tool_call>{json}</tool_call>`; MiMo emits the
  `<function=name><parameter=k>v</parameter>` XML dialect, whose calls were
  silently dropped. Added `parseFunctionDialect` as a fallback parser.
  Verified: the same MiMo run that failed before now executes its calls.
- **F6 [open]** Xiaomi provider is stale vs the current plan: hardcoded
  `https://api.xiaomi.com/v1/chat/completions` + default model
  `mimo-v2.5-pro`; the live Token Plan is token-plan-sgp + mimo-v2.6-pro.
  Moot for the directed route (HH → LiteLLM), but the direct provider
  should be corrected or removed to avoid a trap.
- **F7 [open]** Fleet-loop readiness gaps for the HH pilot: `pipe` is
  one-shot (no session resume across cycles, no --dir flag — cwd-based),
  and process supervision equivalents to the mimocode loop (caught-up
  markers, report.md cycle) do not exist yet. These are the pilot's
  remaining entry criteria before the hyperharness tab can run on HH.
- **F8 [open]** MCP tools/list against the full HyperNexus registry costs
  159 paginated round-trips per cold process (one-shot pipe runs pay it
  every time). Mitigations to evaluate: persistent HH daemon (serve mode)
  holding the cache, and/or a search endpoint on the HN gateway so clients
  do not have to download the catalogue to search it.
- **F9 [note]** Build on pink requires `-buildvcs=false` + hyper profile
  env when launched from the fleet's WMI/bobbi context (VCS stamping fails
  otherwise). Not an HH defect; recorded so the next builder does not
  rediscover it.
