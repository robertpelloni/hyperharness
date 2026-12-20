# Handoff Document

## Current Session Summary

- **Loop tick 2026-12-20 (cycle report in report.md)**: feature-branch reconciliation verified complete; StreamChat unit tests verified green; apps/web root `/` 404 fixed with redirect to `/dashboard`; VERSION drift reconciled to `0.5.0-alpha.7`.
- **PROMPT ADOPTION v3 (2026-12-18)**: prompt-cycle.txt is canonical builder prompt v3 (One UI by Default, Robert Dec 18 FINAL 22:41), SHA-256 33c2adec2c05d3bdb87b05061deee4af519aa06ceed6b3f7d92422ca3f9f2340.
- **System Tray Landed (f1e1c50b)**: internal/tray wired into `serve --tray`. Live: `hyperharness.exe serve --tray` pid was running, `GET :8080/health` -> `{"daemon":"fiber","status":"hypercode_active","version":"0.5.0-alpha.7"}` (verified 2026-12-20).
- **Loop armed**: cron job `fd37e322` `*/30 * * * *` (user asked 29m, rounded to 30m).

## Next Steps for Successor Models / Turns

1. One UI by Default audit of apps/web against Robert Dec 18 FINAL 22:41 ruling (no hidden Advanced mode) — 25 dashboard routes exist under `/dashboard/**`.
2. Full route crawl QA on `:3200` via Playwright MCP or Edge CDP `:9222` (console errors, 4xx/5xx, dead controls).
3. Staged upstream reconciliation for forked CLI submodules — litellm 140 vs 20,984 upstream (do NOT blind rebase; guardrail: two repo wipes). Also amazon-q-developer-cli 583, auggie 128, llm-cli 57, mistral-vibe 11.
4. Duplicate StreamChat implementations: `llm/providers.go` vs `internal/ai/llm.go` — merge duplicate code paths.
5. Continue agent execution loops and memory FTS5 integration in agent/.
6. Full parity audit: hyperharness TUI vs pi-mono reference (snapshot tests).
7. ROADMAP Phase 6 still lists System Tray unchecked — tick it (landed f1e1c50b).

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
