# HyperHarness (HyperCode)

A **text-protocol agent harness** in Go: the model drives tools by emitting
structured tool calls in its reply text, which the harness parses and executes
— so any OpenAI-compatible model can run a full agent loop with no native
function-calling requirement. The binary is `hypercode`.

- **Repo:** `robertpelloni/hyperharness`
- **Status:** Alpha, in active development. As of **2026-12-29** HyperHarness
  is being **piloted as the runner for one fleet tab** (the `hyperharness`
  tab on Robert's pink workstation), one tab at a time, verified, with
  rollback to the previous runner preserved. It is not a public product yet.
- **License:** no `LICENSE` file yet — the licensing decision is Robert's and
  is still open. (The sibling projects HyperNexus, TormentNexus, and
  AngelAgent settled on AGPL-3.0 on 2026-12-29; that settlement does not
  extend to this repo until he says so.)

## What works today

- **Pipe mode** (`hypercode pipe`) — headless agent loop over stdin/stdout
  with JSON events, built for supervisor scripts.
- **Session persistence** — `--session <file>` saves the full conversation
  atomically after every turn and reloads it on the next process, so a
  supervised loop keeps continuity across restarts (verified: context
  survives across separate processes).
- **MCP gateway** — connects to the HyperNexus public MCP endpoint and can
  search and call the live registry corpus (**2,768 servers / 15,888 tools**
  as of 2026-12-28), with lazy connection and a tools/list cache.
- **Provider routes** — direct OpenAI-compatible endpoints (the pilot runs
  direct against Xiaomi MiMo `mimo-v2.6-pro`) or via the Bifrost gateway.
  MiMo's `<function=>` tool-call dialect is parsed alongside the canonical
  `<tool_call>` form.

## Known issues (tracked in `FEEDBACK.md`)

- **F12 — no per-tool-call timeout and no stream inactivity deadline** in
  pipe mode: one hung tool call wedged a pilot cycle silently on 2026-12-29.
  This is the gating defect for migrating a second fleet tab.
- Token totals can read 0 on streaming routes whose provider omits usage
  chunks (F11).

## Docs

- `PARITY.md` — the route/feature parity matrix against the harnesses this
  project studies, with measured route timings.
- `FEEDBACK.md` — the defect and ruling log (F1–F12). Where docs conflict
  with the code, believe the code.

## A note on the tree

The bulk of this repo is **reference submodules** — the harness codebases
under study for parity work (directories named after the harnesses:
`claude-code`, `aider`, `cline`, `gemini-cli`, …). The project's own code is
Go: module `github.com/robertpelloni/hyperharness` (`cmd/`, `agent/`,
`mcp/`, `tools/`, `foundation/`).

## Build & run

Prerequisite: Go (see `go.mod` for the toolchain version).

```bash
git clone https://github.com/robertpelloni/hyperharness.git
cd hyperharness
go build -buildvcs=false -o hypercode ./cmd   # layout per go.mod
./hypercode pipe --help
```
