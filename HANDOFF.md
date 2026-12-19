# Handoff Document

## Current Session Summary

- **PROMPT ADOPTION v3 (2026-12-18)**: Transition catch-up complete. prompt-cycle.txt is now the canonical builder prompt v3 (One UI by Default, Robert Dec 18 FINAL 22:41), SHA-256 33c2adec2c05d3bdb87b05061deee4af519aa06ceed6b3f7d92422ca3f9f2340 (13,446 bytes, verified). Full transition record in report.md.
- **System Tray Landed (f1e1c50b)**: internal/tray (fyne.io/systray) wired into hypercode serve --tray with Start/Stop/Restart/Quit menu + graceful shutdown. go test ./internal/tray PASS; go build ./cmd/... PASS. Closes Phase 6.1.
- **Merged origin/main (52bfa803)**: BUILDER-PROMPT.md + prompts.txt (canonical builder prompt v2 text, CRLF on disk / LF hash eadb1ac0...). Clean merge, no conflicts.
- **Loop armed**: cron job b4334177 */30 * * * * (user asked 29m, rounded to 30m).

## Next Steps for Successor Models / Turns

1. Reconcile feature branches into main: feat/port-ai-harnesses-to-go-v0.4.4-... (ahead 51), jules-5435997250800630192-a18374ec (ahead 4/behind 7). Never drop work silently.
2. Staged upstream reconciliation for forked CLI submodules — litellm 140 vs 20,984 upstream (do NOT blind rebase; guardrail: two repo wipes). Also amazon-q-developer-cli 583, auggie 128, llm-cli 57, mistral-vibe 11.
3. One UI by Default audit of apps/web against Robert Dec 18 FINAL 22:41 ruling (no hidden Advanced mode).
4. Unit tests for provider StreamChat callback paths (SSE parse, error propagation, token accounting).
5. Continue agent execution loops and memory FTS5 integration in agent/.
6. Full parity audit: hyperharness TUI vs pi-mono reference (snapshot tests).

## Operational Gotchas (2026-12-18 confirmed)
- git: always -c core.fsmonitor=false; use -uno / targeted paths (llamafile + stable-diffusion.cpp submodule porcelain is broken/slow).
- Stale index.lock under C:/Users/hyper/workspace/.git/modules/hyperharness/ — only remove after Get-CimInstance Win32_Process PID audit.
- go build ./... breaks on vendored llamafile (swig) — build ./cmd/... or specific packages.
- Bash tool intermittently times out AFTER successful output; re-check state instead of retrying blindly.
- report.md is the live cycle report; report-fixed.md is the frozen cycle-1 archive.