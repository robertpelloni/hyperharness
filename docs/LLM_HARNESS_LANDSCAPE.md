# LLM Harness & Interface Landscape

**Generated:** 2026-06-14 · **Scope:** major + minor open-source LLM "harness" projects (CLI / TUI / desktop / GUI interfaces) and meta-harnesses (orchestrators that launch other agents), for tool-parity study and reference.

This is the canonical inventory. Every open-source harness with a clonable repo is vendored as a git submodule (see `docs/SUBMODULES.md` and `docs/SUBMODULE_VERSIONS.json`). Proprietary / non-clonable products are catalogued here as **catalog-only** (no submodule) so the landscape is complete without vendoring closed source.

**Categories:**
- **CLI/TUI agent** — a coding/agent harness driven from the terminal.
- **Desktop/GUI** — a graphical LLM client or agent environment.
- **Meta-harness** — launches, parallelizes, and supervises *other* agents (worktrees, review, task boards).

---

## 1. Vendored — CLI / TUI agent harnesses

| Harness | Repo | License | Language | Notes |
| :-- | :-- | :-- | :-- | :-- |
| Codex CLI | `openai/codex` | Apache-2.0 | Rust | OpenAI's terminal agent; sandboxed execution default. |
| OpenCode | `anomalyco/opencode` | MIT | TypeScript | Client/server split; 75+ providers; most-starred in class. |
| Aider | `paul-gauthier/aider` | Apache-2.0 | Python | Git-first pair programmer; auto-commits every change. |
| Goose | `block/goose` → AAIF/Linux Foundation | Apache-2.0 | Rust | General agent (code + non-code); desktop + CLI; 85+ providers. |
| Cline | `cline/cline` | Apache-2.0 | TypeScript | VS Code agent core + CLI; plan/act TUI. |
| OpenHands | `All-Hands-AI/OpenHands` | MIT | TypeScript | "Agent Canvas" self-hosted control center; Docker sandbox; ACP. |
| CodeWhale | `codewhale-hq/CodeWhale` | MIT | Rust | Started as `deepseek-tui`; sub-agents, fleets, OS sandboxing, receipts. |
| Qwen Code | `dinoanderson/qwen_cli_coder` (fork) | Apache-2.0 | TypeScript | Plan mode, sub-agents, skills, SDK. |
| Gemini CLI | `google-gemini/gemini-cli` | Apache-2.0 | TypeScript | First-party Gemini; free tier. |
| Copilot CLI | `github/copilot-cli` | Proprietary* | TypeScript | *Vendored for study; GitHub's terminal agent. |
| Crush | `charmbracelet/crush` | FSL-1.1-MIT (source-available) | Go | Polished TUI; LSP context, MCP, Agent Skills. Not OSI OSS. |
| Amazon Q CLI | `aws/amazon-q-developer-cli` | Apache-2.0 | Rust | AWS coding agent. |
| Auggie | `augmentcode/auggie` | Proprietary* | — | Augment Code CLI; vendored for study. |
| Azure AI CLI | `Azure/azure-ai-cli` | MIT | — | Azure agent CLI. |
| Factory | `Factory-AI/factory` | Proprietary* | — | Factory Droid CLI. |
| Grok CLI | `superagent-ai/grok-cli` | MIT | TypeScript | Community xAI Grok CLI. |
| Kimi CLI | `MoonshotAI/kimi-cli` | — | — | Moonshot Kimi terminal agent. |
| Mistral Vibe | `mistralai/mistral-vibe` | Apache-2.0 | — | Mistral terminal agent. |
| Kilo Code | `Kilo-Org/kilocode` | MIT | TypeScript | OpenCode fork inside Kilo's IDE/CLI platform. |
| Code CLI | `just-every/code` | — | — | Multi-model `code` CLI. |
| Hermes Agent | `nousresearch/hermes-agent` | — | — | NousResearch agent. |
| Open Interpreter | `OpenInterpreter/open-interpreter` | Apache-2.0 | Rust | Codex-style harness tuned for cheap models. |
| Pi | `badlogic/pi-mono` | MIT | TypeScript | Minimal harness you extend yourself. |
| Bito CLI | `gitbito/CLI` | — | — | Bito coding CLI. |
| ByteRover CLI | `campfirein/byterover-cli` | — | — | Memory-layer agent CLI. |
| Rowboat | `rowboatlabs/rowboat` | — | — | Multi-agent builder. |
| Smithery CLI | `smithery-ai/cli` | — | — | MCP registry/build CLI. |
| LLM CLI | `simonw/llm` | Apache-2.0 | Python | swyx's `llm` — model-agnostic prompt CLI + plugins. |
| Adrenaline | `shobrook/adrenaline` | — | — | Codebase Q&A / debugging agent. |
| Claude Code (templates) | `davila7/claude-code-templates` | — | — | Community Claude Code skill/command templates. |

## 2. Vendored — Desktop / GUI interfaces

| Harness | Repo | License | Notes |
| :-- | :-- | :-- | :-- |
| Cherry Studio | `CherryHQ/cherry-studio` | AGPL-3.0 | Desktop model aggregator; agents, MCP, knowledge bases. |
| Jan | `janhq/jan` | Apache-2.0 | Local-first desktop client; bundled llama.cpp engine. |
| AnythingLLM | `Mintplex-Labs/anything-llm` | MIT | Desktop + Docker; doc chat, agents, pluggable vector DBs. |
| LibreChat | `danny-avila/LibreChat` | MIT | Self-hosted multi-user chat web/desktop. |
| LobeChat | `lobehub/lobe-chat` | Apache-2.0 | Desktop/web chat framework; plugins, TTS, vision. |
| Chatbox | `ChatboxAI/chatbox` | — | Cross-platform desktop LLM client. |
| Open WebUI | `open-webui/open-webui` | Custom (BSD-like + branding) | Self-hosted browser UI; multi-user, offline, ACP agents. |

## 3. Vendored — Meta-harnesses / orchestrators

| Harness | Repo | License | Form | Notes |
| :-- | :-- | :-- | :-- | :-- |
| Paseo | `getpaseo/paseo` | Apache-2.0 | Desktop/mobile/web/CLI | Parallel agents in worktrees; E2E-encrypted relay; 848 plugins. |
| Orca | `stablyai/orca` | MIT | Desktop IDE | 164k★; agent IDE; Bots reachable from Slack/Linear/GitHub; worktrees. |
| Maestro | `RunMaestro/Maestro` | AGPL-3.0 | Desktop | Auto Run + playbooks; group chat; mobile remote; `maestro-cli`. |
| ZCode | `zai-org/ZCode` | — | Desktop + CLI | Z.ai agentic dev env tuned for GLM; needs TUI-bearing `zcode` CLI. |
| Claude Squad | `smtg-ai/claude-squad` | AGPL-3.0 | TUI | tmux + git worktrees per agent; `cs`. |
| Container Use | `dagger/container-use` | Apache-2.0 | MCP + CLI | Container + branch per agent. |
| Vibe Kanban | `BloopAI/vibe-kanban` | Apache-2.0 | Web + CLI | Kanban task board; 10+ agents; community-maintained (Bloop shut down Apr 2026). |

## 4. Catalog-only — proprietary / non-clonable (no submodule)

These are tracked for landscape completeness. They define workflows the open tools implement, but cannot be vendored.

| Product | Maker | Status | Interface | Note |
| :-- | :-- | :-- | :-- | :-- |
| Claude Code | Anthropic | Source-available, no OSS license | Terminal, IDE, desktop, web, mobile | Reference harness; a community mirror is vendored above. |
| Claude Desktop | Anthropic | Proprietary | Desktop | MCP host / desktop client. |
| ChatGPT Desktop | OpenAI | Proprietary | Desktop | ChatGPT desktop app. |
| Google Antigravity | Google | Proprietary (Google terms) | IDE/desktop/CLI/SDK | Agent-first IDE for agent teams. |
| Cursor CLI | Cursor | Proprietary | Terminal, IDE | Cursor's agent CLI. |
| Conductor | Melty Labs (→ Meta) | Proprietary | Mac app | Parallel Claude Code/Codex/Cursor workspaces. |
| cmux | — | GPL-3.0 | Mac terminal | Agent-attention terminal on Ghostty. |
| Amp | Sourcegraph | Proprietary | IDE/CLI | Agentic coding. |

---

## Coverage summary

- **52 submodules** vendored total (34 pre-existing + 18 added this pass).
- **18 added this pass:** codex, paseo, orca, maestro, zcode, codewhale, cline, openhands, cherry-studio, jan, anything-llm, librechat, lobe-chat, chatbox, open-webui, claude-squad, container-use, vibe-kanban.
- **~10 catalog-only** proprietary products documented for completeness.

## Tool-parity relevance

Each vendored CLI/TUI harness is a candidate source for porting native tool implementations into hyperharness's Go tool registry (see `docs/analysis/*.md` for per-harness feature profiles and `tools/*_parity.go` for prior ports). Meta-harnesses inform orchestration/worktree/review patterns rather than individual tool ports.
