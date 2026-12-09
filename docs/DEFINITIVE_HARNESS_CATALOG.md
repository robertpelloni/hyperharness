# Definitive Harness Catalog (2026)

> **Status: reference catalog.** The comprehensive, categorized inventory of AI
> coding-agent **harness software** — CLI, TUI, Desktop/GUI, and Meta/orchestrator
> — that HyperHarness aims to absorb feature-by-feature. This is the master list
> behind `docs/UNIFIED_HARNESS_ARCHITECTURE.md`.
>
> **Provenance.** Cross-checked from three sources on 2026-12-08:
> 1. **ChatGPT / Codex CLI** (`codex exec`, gpt-6-luna) — real consultation; 34-row baseline table.
> 2. **Web research** — 2026 comparison sets (ide.tools, agentvera, indexagentica, openchamber, llm-tools.chenrui.dev, tomrochette.com surface matrix) with status/license/version currency.
> 3. **Repo ground truth** — the 52 submodules actually vendored in `hyperharness/`.
>
> **Sources that did NOT contribute:** the `gemini` CLI was attempted but failed
> on `401 UNAUTHENTICATED` (OAuth access token where an API key is expected), so
> Google's model contributed nothing here. Its known entries come from the web
> set and repo ground truth instead. No input is fabricated.
>
> **Corrections applied:** ChatGPT mapped "Tabby" to `TabbyML/tabby` (an AI
> code-completion *server*). The **terminal emulator** is `Eugeny/tabby` — used
> below. Trust but verify model output.

**Legend — Vendored column:** ✅ submodule present · ⬜ not yet vendored · 🔒 closed-source (nothing to clone) · ⚰️ defunct

---

## A. Terminal emulators & multiplexers

These supply the terminal-engine features HyperHarness's `hh-pty`/`hh-term-proto`
Rust core absorbs: GPU cell rendering, graphics protocols, tabs/splits, blocks,
multiplexing, plugin surfaces.

| Name | Type | Repo | Language | License | 2026 status | Vendored | Feature to absorb |
|---|---|---|---|---|---|---|---|
| Ghostty | Terminal | ghostty-org/ghostty | Zig | MIT | Active | ⬜ | GPU render, Kitty graphics, low-latency input |
| Kitty | Terminal | kovidgoyal/kitty | C / Python | GPL-3.0 | Active | ⬜ | GPU render, Kitty graphics, Sixel, "kittens", remote ctrl |
| WezTerm | Terminal | wez/wezterm | Rust | MIT | Active | ⬜ | GPU, multiplexer, ligatures, Kitty+Sixel, SSH |
| Alacritty | Terminal | alacritty/alacritty | Rust | Apache-2.0 | Active | ⬜ | Minimal fast GPU renderer (vi mode, search) |
| Tabby (Terminus) | Terminal | Eugeny/tabby | TypeScript | MIT | Active | ⬜ | Tabs, splits, profiles, SSH manager, plugins |
| Hyper | Terminal | vercel/hyper | JavaScript | MIT | Active | ⬜ | JS/TS plugin surface, themes, session restore |
| Wave (waveterm) | Terminal | wavetermdev/waveterm | Go / TS | Apache-2.0 | Active | ⬜ | Block/pane model, web-native, AI blocks |
| Warp | Terminal | (closed) | Rust | Proprietary | Active | 🔒 | **Blocks**, command palette, AI cmd synth, workflows |
| Zellij | Multiplexer | zellij-org/zellij | Rust | MIT | Active | ⬜ | Pane/session model, plugin system |
| tmux | Multiplexer | tmux/tmux | C | ISC | Active | ⬜ | Canonical session/pane/attach semantics |

## B. Agent harnesses — CLI / TUI

The agent-loop, tool-calling, provider-routing, and session semantics to absorb
(feature parity target: exact tool names/params/results).

| Name | Type | Repo | Language | License | 2026 status | Vendored | Note |
|---|---|---|---|---|---|---|---|
| Claude Code | CLI/TUI | anthropics/claude-code | TS | Proprietary | Active | ✅ | Defining workflow; parity reference |
| Codex CLI | CLI/TUI | openai/codex | Rust | Apache-2.0 | Active | ✅ | Sandbox-by-default posture |
| Gemini CLI | CLI/TUI | google-gemini/gemini-cli | TS | Apache-2.0 | Active (API-key/Vertex only) | ✅ | Consumer sign-in moved to Antigravity 2026-06-18 |
| Antigravity CLI (`agy`) | CLI/TUI | (closed) | Go | Proprietary | Active | 🔒 | Google's Gemini CLI successor |
| OpenCode | TUI | anomalyco/opencode | TS | MIT | Active (two lines) | ✅ | Client/server split, 75+ providers |
| Crush | TUI | charmbracelet/crush | Go | FSL-1.1-MIT | Active | ✅ | Best-in-class TUI, sessions |
| Goose | CLI/Desktop | block/goose | Rust | Apache-2.0 | Active | ✅ | Extensions=MCP, recipes, desktop+CLI |
| Aider | CLI | Aider-AI/aider | Python | Apache-2.0 | Low activity (quiet since 2026-05) | ✅ | Git-native pair programming |
| Qwen Code | CLI/TUI | QwenLM/qwen-code | TS | Apache-2.0 | Active | ✅ | Gemini CLI fork, open-weight tuned |
| Copilot CLI | CLI | github/copilot-cli | TS | Proprietary | Active | ✅ | GA 2026-02-25 |
| Factory Droid | CLI | Factory-AI/factory | closed | Proprietary | Active | ✅ | Sandbox + managed settings; cloud "Droid Computers" |
| Amp | CLI/Web | (closed) | — | Proprietary | Active | 🔒 | "Orbs" (hosted machines per thread) |
| Kiro CLI | CLI | (closed; amazon-q-dev-cli predecessor) | — | Proprietary | Active | ✅ (as amazon-q-developer-cli) | AWS; successor to Amazon Q Developer CLI |
| Kimi CLI | CLI | MoonshotAI/kimi-cli | Python | Apache-2.0 | Legacy (archived) | ✅ | `kimi-code` is the active successor |
| Pi | CLI/TUI | badlogic/pi-mono | TS | MIT | Active | ✅ (as pi-cli) | Minimal multi-provider toolkit |
| Oh My Pi | CLI/TUI | code-yeongyu/oh-my-pi | TS | MIT | Active | ⬜ | Batteries-included Pi fork |
| Hermes Agent | CLI | nousresearch/hermes-agent | Python | MIT | Active | ✅ | Nous; agent-loop ideas |
| Mistral Vibe | CLI | mistralai/mistral-vibe | — | Apache-2.0 | Active | ✅ | |
| Grok CLI | CLI | superagent-ai/grok-cli | — | — | Active | ✅ | |
| Cline CLI | CLI | cline/cline | TS | Apache-2.0 | Active | ✅ | Also IDE ext + desktop |
| Kilo CLI | CLI | Kilo-Org/kilocode | TS | MIT | Active | ✅ | OpenCode-fork CLI; VS Code + JetBrains + desktop |
| LLM (simonw) | CLI | simonw/llm | Python | Apache-2.0 | Active | ✅ (as llm-cli) | CLI swiss-army knife |
| Open Interpreter | CLI | OpenInterpreter/open-interpreter | Python | — | Active | ✅ | Local code execution loop |

## C. Agent harnesses — Desktop / GUI / IDE

The multi-pane, diff, review, and command-center UX to absorb.

| Name | Type | Repo | Language | License | 2026 status | Vendored | Note |
|---|---|---|---|---|---|---|---|
| Cursor | IDE | (closed) | — | Proprietary | Active | 🔒 | AI-native VS Code fork; `agent` CLI + cloud agents |
| Devin Desktop (Windsurf) | IDE | (closed) | — | Proprietary | Active | 🔒 | Windsurf→Devin 2026-06-02; Devin Local agent (Rust) |
| Zed | Editor | zeded-industries/zed | Rust | GPL-3.0 | Active | ⬜ | Native editor, ACP agent panel |
| Void | Editor | voideditor/void | TS | Apache-2.0 | Active | ⬜ | Privacy-first VS Code fork |
| PearAI | Editor | trypear/pearai | TS | — | Active | ⬜ | Curated VS Code fork |
| Kiro IDE | IDE | (closed) | — | Proprietary | Active | 🔒 | Spec-driven (requirements→design→tasks) |
| Antigravity | Platform | (closed) | — | Proprietary | Active | 🔒 | Desktop app + IDE + CLI + SDK, one harness |
| JetBrains IDEs | IDE | (closed) | — | Proprietary | Active | 🔒 | Junie agent |
| VS Code + Copilot | Editor | (partial) | TS | MIT editor | Active | 🔒 (Copilot) | Agents window |
| Trae | IDE | (closed) | — | Proprietary | Active | 🔒 | ByteDance VS Code fork |
| Cline Desktop | Desktop | cline/cline | TS | Apache-2.0 | Beta | ✅ | Open-weight model desktop |
| Kilo Desktop | Desktop | Kilo-Org/kilocode | TS | MIT | Active | ✅ | |
| OpenHands Agent Canvas | Web | All-Hands-AI/OpenHands | Python | MIT | Beta (replaces standalone CLI) | ✅ (as openhands) | Orchestrates OpenHands or any ACP agent |
| Jan | Desktop | janhq/jan | TS | Apache-2.0 | Active | ✅ | Local-model desktop |
| Cherry Studio | Desktop | CherryHQ/cherry-studio | TS | — | Active | ✅ | Multi-provider chat desktop |
| Chatbox | Desktop | ChatboxAI/chatbox | TS | — | Active | ✅ | |
| Lobe Chat | Web | lobehub/lobe-chat | TS | — | Active | ✅ | |
| Open WebUI | Web | open-webui/open-webui | Python | — | Active | ✅ | |
| LibreChat | Web | danny-avila/LibreChat | TS | MIT | Active | ✅ | |
| AnythingLLM | Desktop | Mintplex-Labs/anything-llm | JS | — | Active | ✅ | |

## D. Meta-harness / orchestrators / multi-agent runners

The "drive other harnesses as workers" surface — HyperHarness's `meta` target.

| Name | Type | Repo | Language | License | 2026 status | Vendored | Note |
|---|---|---|---|---|---|---|---|
| claude-squad | Meta | smtg-ai/claude-squad | Go | — | Active | ✅ | Manage multiple agent sessions |
| Maestro | Meta | RunMaestro/Maestro | — | — | Active | ✅ | Visual orchestrator |
| Paseo | Meta | getpaseo/paseo | — | — | Active | ✅ | Session handoff / takeover |
| vibe-kanban | Meta | BloopAI/vibe-kanban | — | — | Active | ✅ | Kanban over agents |
| container-use | Meta | dagger/container-use | Go | — | Active | ✅ | Per-agent containers |
| Rowboat | Meta | rowboatlabs/rowboat | — | — | Active | ✅ | Multi-agent builder |
| Jules | Cloud | gemini-cli-extensions/jules | — | — | Active | ✅ | Google cloud dev agent |
| Auggie | CLI | augmentcode/auggie | — | — | Active | ✅ | Augment agent |
| Orca | Meta | stablyai/orca | — | — | Active | ✅ | |
| Bito CLI | CLI | gitbito/CLI | — | — | Active | ✅ | |
| ByteRover CLI | CLI | campfirein/byterover-cli | — | — | Active | ✅ | |
| Code CLI (just-every) | CLI | just-every/code | — | — | Active | ✅ | |
| CodeWhale | CLI | codewhale-hq/CodeWhale | — | — | Active | ✅ | |
| ii-agent | Meta | Intelligent-Internet/ii-agent | — | — | Active | ✅ | |
| **AngelAgent** | Meta | (unverified) | — | — | Needs verification | ⬜ | Named in goal; repo not confirmed — TODO |

## E. Supporting infrastructure (vendored)

| Name | Repo | Note |
|---|---|---|
| LiteLLM | BerriAI/litellm | Provider gateway (the Codex `gateway` provider points at this) |
| Ollama | ollama/ollama | Local model runtime |
| llamafile | Mozilla-Ocho/llamafile | Single-file local models |
| Smithery CLI | smithery-ai/cli | MCP registry client |
| Dolt | dolthub/dolt | SQL version control |
| OmniRoute | robertpelloni/OmniRoute | Routing |
| claude-code-templates | davila7/claude-code-templates | Templates |
| ZCode | zai-org/ZCode | |
| Amazon Q Developer CLI | aws/amazon-q-developer-cli | Predecessor → Kiro CLI |
| Azure AI CLI | Azure/azure-ai-cli | |
| LLM CLI (simonw) | simonw/llm | |

## F. Defunct / deprecated (recorded for completeness)

| Name | Fate | Date |
|---|---|---|
| Roo Code | Shut down; points to ZooCode & Cline | 2026-05-15 |
| Continue | Acquired by Cursor; deprecated | 2026-06 |
| OpenHands standalone CLI | Deprecated → Agent Canvas | 2026 |
| Windsurf | Renamed Devin Desktop | 2026-06-02 |
| Amazon Q Developer | EOS → Kiro (plugins EOS 2027-04-30) | 2026-05-15 |
| Codeium | → Windsurf → Devin Desktop | — |
| Gemini CLI (consumer sign-in) | Moved to Antigravity | 2026-06-18 |
| Kimi CLI (legacy) | Archived → `kimi-code` | 2026 |

---

## Cross-source reconciliation

- **34 rows** from ChatGPT/Codex · **~50 tools** from web sets · **52 submodules** vendored.
- **Vendored coverage:** every major CLI agent harness is already a submodule
  (Claude Code, Codex, Gemini, Aider, OpenCode, Crush, Goose, Qwen, Copilot,
  Factory/Droid, Kilo, Cline, Pi, Hermes, Mistral, Grok, Kimi, LLM, Open
  Interpreter, Amazon Q). Gaps are almost entirely **terminal emulators**
  (Ghostty, Kitty, WezTerm, Alacritty, Tabby, Hyper, Wave, Zellij, tmux) and a
  few editors (Zed, Void, PearAI) + Oh My Pi.
- **Corrections to model output:** Tabby → `Eugeny/tabby` (terminal, not
  `TabbyML/tabby`). Crush license is **FSL-1.1-MIT** (source-available, converts
  to MIT after 2 years) — not plain MIT. Zed is **GPL-3.0-or-later**.
- **Discrepancies flagged:** ChatGPT classified several tools as "GUI" that are
  really CLI/TUI first (Crush, OpenCode); web sets disagree on whether some are
  "IDE" vs "extension." The `Type` column above uses the primary surface.

## How this drives the build

1. **Terminal engine (`hh-pty`/`hh-term-proto`, Rust)** — absorb Section A:
   Ghostty/Kitty/WezTerm GPU rendering + graphics protocols, Warp blocks/palette,
   Wave block-panes, Tabby/Hyper tabs+plugins, Zellij/tmux session semantics.
2. **Agent loop parity** — absorb Section B tool-by-tool with byte-exact schemas.
3. **Desktop/GUI surface** — absorb Section C diff/review/command-center UX.
4. **Meta-harness surface** — absorb Section D orchestration into `hyperharness meta`.
5. **Rust core + Go control plane** — per `docs/UNIFIED_HARNESS_ARCHITECTURE.md`;
   "clone every feature" continues as incremental ports with the low-level core
   (Rust) for hot/memory-thread-critical paths and Go for loose concurrent
   services, prioritizing multithreading and stability.
