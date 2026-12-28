# Handoff Document

## Current Session Summary

- **PROMPT ADOPTION v2 (2026-12-28)**: `prompt-cycle.txt` is now the NEW canonical builder prompt (improved edition, 13,170 bytes, SHA-256 `eadb1ac0258f0b376a914ef4eb6907750c9671f63719e8f0fcd9b472d3c14e04`, copied from `prompts-lf.txt`). Supersedes the Dec 18 v1/v3 editions (old on-disk prompt-cycle.txt was 13,546 bytes / SHA `2c0ad6c3…`). Transition recorded in `report.md`. Builder loop continues from the next cycle on this prompt.
- **Push BLOCKED (T3 credentials — Robert)**: `git push` fails — `gh` github.com token `HTTP 401 Bad credentials`, GCM `wincredman` cannot persist and no TTY for prompt. Unpushed: `17d5fff7` (report update) + the adoption commit. Run `gh auth login -h github.com` to unblock. Do not rotate tokens autonomously.
- **Submodules**: `anything-llm`, `byterover-cli`, `cline`, `gemini-cli`, `llamafile`, `wezterm` show nested dirty state (uninitialized/removed nested paths, nested pointer churn). Left untouched — not ours to reset.
- **Loop tick 2026-12-20 (later)**: dead-nav / prompts-API / inspector-WS defect batch landed and pushed. See commit chain below.
- **Commit chain (all pushed to origin/main 2026-12-20):**
  - `98a810d6` — *fix(web): kill dead nav 404s with honest UnbuiltSurface pages; add /api/prompts store; opt-in inspector WS*. 11 UnbuiltSurface placeholder routes; file-backed `GET/POST /api/prompts` (`data/prompts.json`); TrafficInspector WS made opt-in (no more default-`:4000` console error).
  - `0dcb92a6` — *fix(web): local tRPC compat fallbacks for 36 unmapped dashboard reads*. Full 59-procedure curl sweep 200.
  - `3f7d6073` — *fix(web+api): CORS allow dashboard :3200; metrics.getStats local fallback*. Real Node heap/RSS/load.
  - `7f44e1cc` — root `/` 307 → `/dashboard`; VERSION sync.
- **Git telemetry landed** (in `79c82f11`/`715f7f46` chain): `git.getStatus` / `git.getLog` / `logs.list` / `logs.summary` / `browser.status` / `session.health` are real. Remaining honest `compat-fallback` empties: `memory.*`, `tests.status`, `getTaskStatus`, `billing.getStatus`, `borgContext.getPrompt`.
- **PROMPT ADOPTION v3 (2026-12-18)**: prompt-cycle.txt is canonical builder prompt v3 (One UI by Default, Robert Dec 18 FINAL 22:41), SHA-256 33c2adec2c05d3bdb87b05061deee4af519aa06ceed6b3f7d92422ca3f9f2340.
- **System Tray Landed (f1e1c50b)**: internal/tray wired into `serve --tray`. Live: `hyperharness.exe serve --tray` running; `GET :8080/health` -> `{"daemon":"fiber","status":"hypercode_active","version":"0.5.0-alpha.7"}` (verified 2026-12-20).
- **Loop armed**: cron job `dff94def` `*/30 * * * *` (user asked 29m, rounded to 30m). **Cron jobs vanish between ticks — re-arm and confirm with `cron list` every tick.**

## Next Steps for Successor Models / Turns

1. One UI by Default audit of apps/web against Robert Dec 18 FINAL 22:41 ruling (no hidden Advanced mode) — 25 dashboard routes exist under `/dashboard/**`.
2. ~~Full route crawl QA on `:3200`~~ **DONE 2026-12-20**: raw CDP WebSocket crawl, 35 routes → 34/35 then 8/8 focused OK after the dead-link/prompts/inspector fixes. Playwright MCP was down; recipe is in the checkpoint §7.
3. Staged upstream reconciliation for forked CLI submodules — litellm 140 vs 20,984 upstream (do NOT blind rebase; guardrail: two repo wipes). Also amazon-q-developer-cli 583, auggie 128, llm-cli 57, mistral-vibe 11.
4. Duplicate StreamChat implementations: `llm/providers.go` vs `internal/ai/llm.go` — merge duplicate code paths.
5. Continue agent execution loops and memory FTS5 integration in agent/.
6. Full parity audit: hyperharness TUI vs pi-mono reference (snapshot tests).
7. ~~ROADMAP Phase 6 System Tray~~ **TICKED** (landed `f1e1c50b`, ROADMAP updated in `3f7d6073`).
8. **Muse.ai parallel sweep** — still not dispatched; re-probe `/json/list` for the `*(N) Chat — Bobbi*` tab before posting.
9. **One UI by Default audit** of apps/web against Robert Dec 18 FINAL 22:41 (no hidden Advanced mode).
10. **Real telemetry port** — MetricsService / session.catalog still return honest `source: 'compat-fallback'` empties. Real git telemetry landed this tick; the rest is next.

## Operational Gotchas (2026-12-18 confirmed, 2026-12-20 reconfirmed)
- git: always `-c core.fsmonitor=false`; use `-uno` / targeted paths (llamafile + stable-diffusion.cpp submodule porcelain is broken/slow).
- Stale index.lock under C:/Users/hyper/workspace/.git/modules/hyperharness/ — only remove after Get-CimInstance Win32_Process PID audit.
- `go build ./...` breaks on vendored llamafile (swig) — build `./cmd/...` or specific packages.
- Bash tool intermittently times out AFTER successful output; re-check state instead of retrying blindly.
- report.md is the live cycle report; report-fixed.md is the frozen cycle-1 archive.
- Hyperharness web dashboard listens on **:3200** (not :3000 — :3000 is coreconsole/aicrm). Control plane on **:8080**.
- Canonical version file is `VERSION` (no extension) + `internal/buildinfo/buildinfo.go`; keep README/DEPLOY/VERSION.md in sync.

## Claims discipline
- verified = checked live this pass; reported = prior session word; proposed = plan; unknown = not measured.
