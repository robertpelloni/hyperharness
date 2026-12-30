# FEEDBACK.md â€” HyperHarness tuning inbox

Every item: dated, sourced, statused. Sources in authority order:
Robert's seat verdicts > HH structured logs > lane observations > verification passes.
Worked by the hyperharness lane in a recurring tuning pass: fix â†’ test â†’ commit â†’ mark.

## 2026-12-28 â€” HH pilot session (Bobbi, HyperNexus lane, verified on pink)

- **F1 [fixed]** No OpenAI-compatible base-URL support: `agent.ResolveProvider`
  ignored `OPENAI_BASE_URL`, so HH could not use the pink LiteLLM gateway
  (or any custom OpenAI-wire endpoint). Fixed: `openAIFromEnv` honors
  `OPENAI_BASE_URL` (base or full /chat/completions URL) + `OPENAI_MODEL`.
  Verified: `hypercode pipe` answered via LiteLLM â†’ MiMo (mimo-pro).
- **F2 [fixed]** Streaming self-deadlock: the StreamChat chunk callback in
  `AgentLoop.Run` wrapped `emit()` in `l.mu.Lock()` while `emit()` takes
  `l.mu.RLock()` â€” Go RWMutex is not reentrant, so the first streamed chunk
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
  (15,888 tools), searched, and called apex-ai-academy__list_courses â€”
  corroborated in the gateway's own /stats (call #2, 316 ms, no error).
- **F4 [fixed]** The system prompt's tool list is a HARDCODED 15-tool subset
  ("Available: read, write, edit, bash, ...") decoupled from the registry â€”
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
  Moot for the directed route (HH â†’ LiteLLM), but the direct provider
  should be corrected or removed to avoid a trap.
- **F7 [open]** Fleet-loop readiness gaps for the HH pilot: `pipe` is
  one-shot (no session resume across cycles, no --dir flag â€” cwd-based),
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

## 2026-12-28 (later) Ã¢â‚¬â€ route-matrix session (Bobbi, verified on pink)

- **F6 [fixed Ã¢â‚¬â€ both tables]** The Xiaomi staleness lived in TWO provider
  tables: patching the selection table (line ~158) did not affect
  `ResolveProvider`'s own table (lines ~205Ã¢â‚¬â€œ206), which pipe actually
  uses. Both now default to mimo-v2.6-pro and honor
  XIAOMI_BASE_URL/MIMO_BASE_URL via `xiaomiBaseFromEnv()`. Verified:
  direct route completes the MCP task (26.0 s). Lesson filed for the
  lane: HH has duplicate provider tables (agent/loop.go Ãƒâ€”2,
  internal/ai/llm.go, llm/providers.go) Ã¢â‚¬â€ deduplication is a real
  refactor item, not a drive-by.
- **F10 [trap Ã¢â‚¬â€ ops]** `C:\gateway\gateway.env` still holds the OLD
  December MiMo key (tp-, 51 chars, quota-exhausted); the live key is the
  renewed one (ttp-, 52) in hyper's registry Environment, which
  start-gateway.ps1 prefers at launch. Anything reading the FILE value
  directly gets instant 429s. File refresh is Robert's credential call;
  flagged to main 2026-12-28.
- **F11 [open]** `hypercode pipe` prints no token usage, though the loop
  tracks totals internally. Route comparisons (and fleet cost accounting)
  need usage on stdout or in the exit summary. Small fix, high value.
- **Route matrix result:** all three MiMo routes pass the identical MCP
  task Ã¢â‚¬â€ DIRECT 26.0 s, Bifrost chain 32.8 s, LiteLLM 21.6 s (n=1 each).
  Full table in PARITY.md.

## 2026-12-29 - HH fleet pilot, bar 1 (Bobbi, verified on pink)

- **F7 [fixed]** Session persistence for headless pipe: agent loop gained
  History() / LoadHistory() / Totals(); `pipe` gained --session <file>
  (load before, atomic save after - including on error), --fresh, --dir,
  and --max-turns. Agent events (deltas, tool calls) stream to stdout so
  a supervisor sees live progress. Proof: two sequential pipe processes
  sharing one session file - run 1 stored a codeword, run 2 loaded the
  session and answered it; history grew 2 -> 4 messages.
- **F11 [re-confirmed live]** Totals() reads 0 in / 0 out on the LiteLLM
  streaming route - the provider returns no usage in stream chunks, so
  the loop accumulators stay at zero. Fleet cost accounting still needs
  a usage source (LiteLLM response headers or a non-streaming final
  call). Not a pilot blocker.

## 2026-12-29 - LiteLLM removed everywhere (Robert ruling)

- Robert: "dont use litellm for bifrost please or litellm at all really".
  HH consequences: the pilot tab route is now MiMo DIRECT (native Xiaomi
  provider, token-plan-sgp) - the Dec 28 matrix route 1. The loop no
  longer reads the LiteLLM gateway key; it takes MIMO_API_KEY from the
  user registry env and clears OPENAI_* so ResolveProvider picks the
  Xiaomi branch. The LiteLLM route (route 3 in the matrix) is RETIRED:
  it remains in the matrix table as a dated historical result, not an
  available route. Pink LiteLLM service stopped after AA and Bifrost
  were re-piped (AA direct, Bifrost direct pending Robert key entry).


## F12 â€” No tool-call timeout / no stream read deadline (filed 2026-12-29)
In pipe mode a hung tool call blocks the cycle indefinitely: on 2026-12-29 the pilot cycle's `git push` over the fleet jump never returned, the process stayed alive, and the session file froze â€” every liveness signal read "running" while no work completed. Add (a) a per-tool-call timeout and (b) a stream inactivity deadline in the pipe loop; on timeout, end the turn with a recorded error, persist the session, and exit nonzero so the supervisor can rotate. Until F12 lands, HyperHarness must not be the sole route for a second tab.

**FIXED 2026-12-30** (HyperNexus lane, main-approved recommendation #1): per-tool-call deadline (callWithDeadline in agent/loop.go; default 600s, HH_TOOL_TIMEOUT_SECONDS) + stream inactivity deadline (a watchdog cancels the stream context after 300s without a chunk, HH_STREAM_INACTIVITY_SECONDS; the GenerateText fallback carries the same no-response bound). On timeout the turn ends with a recorded F12 error, pipe persists the session and exits nonzero so the supervisor rotates. Tests: agent/loop_f12_test.go (5 tests, all pass; full agent suite green). Live proof: a pipe run against MiMo with a 5s tool deadline cut a 60-second ping at 5.0004s, exited 1, session persisted. The Dec 29 hung cycle (git push, ~7h frozen) was killed to rotate the tab onto the fixed binary.
