# Competitor UI Element Catalog

> **Status: reference catalog for UI parity.** The element-by-element anatomy of
> competing customer-facing products — what each element *means*, its *purpose*,
> its *appearance*, its *function* — mapped to our parity target. Every surface
> we ship must match these by default (see `docs/UI_PARITY_FRAMEWORK.md`); our
> superior equivalents live in the enhancement layer, hidden until switched.
>
> **Surfaces in scope:** web interface · web client · mobile (wrapper or native) ·
> whitelabeled branded pages. All must be visually identical in layout and
> function to the comparable competitor functionality.
>
> **Sources:** 2026-12-08 research (ide.tools, AYDesign dashboard patterns,
> devlinkspad console map, TechPP/Datapopcorn AI Studio walkthroughs, gateway
> comparisons). Competitor UIs change; re-verify before pixel-level work.

**Parity status legend:** ✅ implemented · 🔨 target (mapped, to build) · 🌟 our equivalent is enhancement-layer (hidden by default)

---

## A. Global shell (applies to every page)

The chrome that frames all functionality. Competitors converge on a stable
pattern; parity here is table stakes.

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **App shell / canvas** | The stable frame: content area + nav + top bar. Purpose: orientation, never relearn the layout. | Fixed left sidebar, top utility bar, scrollable content region. | Route rendering; persistent chrome across pages. | All | Same 3-region shell for `apps/web` dashboard | 🔨 |
| **Primary sidebar** | The information architecture — where everything lives. Purpose: one-click reach to any major surface. | Collapsible left rail; grouped sections; resists icon-only collapse (OpenAI pattern). | Navigate to Playground/Usage/Billing/Keys/Logs/Settings. | AI Studio sidebar; OpenAI sidebar | Sidebar with same grouping & order | 🔨 |
| **Top utility bar** | Account, search, help, notifications, global actions. Purpose: ever-present controls. | Slim bar; account menu right; search center or ⌘K. | Account switch, plan display, sign-out, global search. | AI Studio bottom cluster; OpenAI top bar | Equivalent top bar | 🔨 |
| **Global search / command palette** | Find anything fast. Purpose: expert efficiency without navigation depth. | ⌘K overlay; fuzzy list; keyboard-first. | Search models, pages, keys, logs; run actions. | AI Studio ⌘/; OpenAI palette | ⌘K palette | 🌟 (ours adds cross-session semantic search) |
| **Collapse menu** | Reclaim horizontal space. | Sidebar collapse toggle/chevron. | Expand/collapse nav. | AI Studio | Same toggle | 🔨 |
| **Theme (light/dark)** | Comfort, brand fit. | Theme toggle in settings. | Switch color scheme. | All | Light/dark toggle | 🔨 |
| **Account / plan widget** | Who am I, what tier, which key. | Avatar + plan label + last-4 of active key. | Switch account, sign out, view plan. | AI Studio account cluster | Same widget | 🔨 |
| **"What's new" bell** | Announce models/features without breaking IA. | Bell icon; hover/click panel. | Model & feature announcements. | AI Studio bell | Announcements panel | 🔨 |
| **Upgrade card / plan CTA** | Monetize at the moment of need. | Card at sidebar bottom showing paid unlocks. | Link to plans/billing. | AI Studio upgrade card | Equivalent card | 🔨 |
| **Status / legal footer** | Trust, compliance. | Footer links: status, terms, privacy. | External links. | All (status.openai.com etc.) | Footer links | 🔨 |

## B. API keys & credentials

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **API keys table** | Manage programmatic access. Purpose: create/revoke credentials safely. | Table: name, prefix (masked), project, created, tier/scopes, actions. | Create, rename, copy, revoke keys. | OpenAI `/api-keys`; Anthropic settings/keys; AI Studio API Keys | Same table | 🔨 |
| **Create key flow** | Mint a scoped credential. | Modal/dialog; name field; scope/project picker; secret shown once. | Generate key; show secret once with copy + warning. | All | Same flow | 🔨 |
| **Key scoping** | Limit blast radius of a leak. | Per-key permissions/model access checkboxes. | Restrict key to models/endpoints. | OpenAI project keys (granular); Anthropic workspace keys | Key scopes | 🌟 (ours can scope per-tool/MCP) |
| **Copy key control** | Reduce secret-handling errors. | Copy icon; "copied" toast. | Clipboard copy of key or ID. | All | Same control | 🔨 |
| **Per-key spend/usage links** | Drill from key → its cost and logs. | Inline links per row. | Navigate to filtered usage/logs. | AI Studio key menu | Same links | 🔨 |
| **Virtual keys + budgets** | Per-project/team governance. | Key card with budget bar, spend to date, reset date. | Set budget caps that hard-stop spend. | LiteLLM/Portkey virtual keys | Budget-scoped credentials | 🌟 (ours enforces, not just alerts) |

## C. Usage & analytics

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Usage home** | Answer "what did I spend and why." | Charts: requests/day, errors, tokens in/out. | Filter by project, key, model, time range. | OpenAI `/usage`; Anthropic usage; AI Studio Usage | Same dashboard | 🔨 |
| **Model dimension filter** | The unit the developer thinks in. | Model selector honored by every chart/table. | Break down cost by model. | OpenAI (first-class model dimension) | Model breakdown everywhere | 🔨 |
| **Per-model cost-per-call** | Cost transparency without digging. | Column in table view (not tooltip-buried). | Show $/call by model. | OpenAI pattern | Cost-per-call column | 🔨 |
| **Time-range control** | Zoom from daily to hourly. | Range picker (24h / 7d / 30d / custom). | Change chart granularity. | All | Range picker | 🔨 |
| **Requests & error breakdown** | Reliability at a glance. | Line chart success vs error; error-type breakdown (429 etc.). | Show failures by type. | AI Studio Usage | Same breakdown | 🔨 |
| **Tokens in/out by model** | Understand cost drivers. | Grouped bars/stacked chart. | Token volume per model. | All | Same chart | 🔨 |
| **CSV export** | Finance-team workflow. | Export button on tables/charts. | Download data. | OpenAI pattern | Export | 🔨 |
| **Free vs paid separation** | Avoid surprise bills. | Visually distinct free-credit vs paid-spend figures. | Show both balances separately. | OpenAI pattern | Separate figures | 🔨 |
| **Live cost optimizer** | Reduce spend proactively. | Panel with live recommendations (routing, caching, model downgrade). | Suggest + apply cost optimizations. | *none* | — | 🌟 **unique** |

## D. Quota, rate limits & spend caps

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Quota meter** | "How close am I to my limits?" — the most-underused pattern. | Large, readable meter on dashboard home; current tier + next-tier requirements together. | Show % of quota used; link to upgrade. | Anthropic (large meter, home-surface) | Large quota meter on home | 🔨 |
| **Rate-limit panel** | Per-model throughput headroom. | Table: RPM/TPM/RPD per model vs peak; red when exceeded. | Show limits & current peak; compare tiers. | AI Studio Rate Limit | Same panel | 🔨 |
| **Spend cap (hard limit)** | Prevent catastrophic runaway bills. | Cap setting with numeric input; email alerts at 50/80%. | Hard-stop API at cap. | OpenAI limits; Anthropic limits | Hard spend cap | 🌟 (ours can cap per-key/team, not just account) |
| **Tier comparison** | Understand growth of limits. | Tier table (free → paid) with limit columns. | Show what upgrades unlock. | AI Studio "Compare tiers" | Tier comparison | 🔨 |
| **Peak usage trends** | Capacity planning. | Trend line of busiest minutes vs limit (red line). | Show peak-over-time. | AI Studio peak trends | Peak trend chart | 🔨 |

## E. Billing

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Billing page** | Set up payment, see invoices. | Payment method, invoices list, credits. | Manage payment, view/download invoices. | OpenAI billing; Anthropic billing; AI Studio Billing | Same page | 🔨 |
| **Billing tier display** | What am I on, what's next. | Current tier badge + upgrade CTA. | Upgrade/manage plan. | All | Tier display | 🔨 |
| **Credits balance** | Track free credits. | Credit amount + expiry. | Show remaining credits. | AI Studio (GCP credits) | Credits display | 🔨 |

## F. Playground / workbench

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Prompt playground** | Test prompts before coding. Purpose: the primary job surface. | Large prompt canvas + output pane; run button. | Send prompt, stream response. | OpenAI Playground; Anthropic Workbench; AI Studio Playground | Playground | 🔨 |
| **Run settings rail** | Model & parameter control. | Right rail: model card, temperature, max tokens, etc. | Adjust generation params. | AI Studio Run settings | Settings rail | 🔨 |
| **Model selection dialog** | Choose the engine. | Card grid: name, price, cutoff, release date; search + filters. | Select model; copy model ID. | AI Studio Model selection | Model picker | 🔨 |
| **Prompt versioning / save-as** | Iterate without losing variants. | Save/version history of prompts. | Save, branch, restore prompt versions. | Anthropic Workbench (versioning) | Prompt versions | 🌟 (ours versions across sessions & harnesses) |
| **Structured output preview** | See JSON cleanly. | JSON viewer with syntax handling. | Preview structured outputs. | OpenAI pattern | JSON preview | 🔨 |
| **Function/tool-calling UI** | Build tool calls visually. | Tool schema editor + call tester. | Define and test tool calls. | OpenAI function UI | Tool-call editor | 🔨 |
| **Prompt history** | Reuse past work. | History list of runs. | Reopen past prompts. | All | History | 🔨 |

## G. Logs & request inspection

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Request log table** | Debug "the model gave a weird answer." | Per-request rows: time, model, status, latency, tokens, cost. | Filter by model/status/latency/key. | OpenAI logs; Anthropic logs; AI Studio Logs | Request log | 🔨 |
| **Request/response payload view** | See exactly what was sent/returned. | Expandable payload panes (JSON). | Inspect full request & response. | Anthropic logs (ships payloads) | Payload inspector | 🌟 (ours correlates across harnesses/multi-agent) |
| **Log filters** | Narrow to the culprit fast. | Filter bar: date, model, status, key, user. | Combined filtering. | All | Filter bar | 🔨 |
| **Log → dataset export** | Turn logs into eval sets. | "Add to dataset" action. | Export logs to eval datasets. | AI Studio Logs & Datasets | Dataset export | 🌟 (ours feeds cross-harness eval) |

## H. Projects, workspaces & teams

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Projects / workspaces** | Separate prod from playground; slice billing. | Project/workspace list with members, keys, spend. | Create, switch, manage projects. | OpenAI projects; Anthropic workspaces; AI Studio Projects | Projects | 🔨 |
| **Members & roles** | Governance. | Member list with role picker (admin/member). | Invite, change role, remove. | All enterprise tiers | RBAC | 🔨 |
| **Per-project budget** | Contain spend per slice. | Budget bar per project. | Set/enforce project budgets. | Portkey/Anthropic per-workspace limits | Project budgets | 🌟 |
| **SSO / SCIM / audit** | Enterprise readiness. | Settings sections for SSO, provisioning, audit log. | Configure SSO; export audit trail. | Portkey/enterprise gateways | SSO + audit | 🔨 |

## I. Models & catalog

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Model catalog** | Browse available engines. | Card/table: name, description, price, context, date. | Search, filter, favorite models. | AI Studio model cards; OpenAI models | Model catalog | 🔨 |
| **Model detail** | Decide fit. | Detail view: strengths, pricing, cutoff, limits. | View specs; copy ID; link docs. | AI Studio model details | Model detail | 🔨 |
| **Pricing table** | Cost planning. | $/1M tokens in/out per model. | Show prices. | All | Pricing table | 🔨 |
| **Model filters (New/Paid/tags)** | Fast discovery. | Tag chips: Featured, New, Paid, modality. | Filter catalog. | AI Studio filters | Tag filters | 🔨 |
| **Multi-provider catalog** | One surface for 30+ providers. | Provider-grouped catalog with unified pricing. | Browse cross-provider models. | OpenRouter (200+ models) | Cross-provider catalog | 🌟 (ours ranks by task-fit) |

## J. Navigation & docs

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Documentation entry** | Learn without leaving. | Sidebar "Documentation" → docs. | Open docs in-app or new tab. | AI Studio in-app docs | Docs entry | 🔨 |
| **API quickstart** | First call in minutes. | Quickstart guide linked from keys page. | Step-by-step first request. | AI Studio quickstart | Quickstart | 🔨 |
| **Changelog / release notes** | Track models & pricing changes. | Changelog page/list. | View release history. | AI Studio changelog | Changelog | 🔨 |
| **Status page link** | Trust during incidents. | External status link. | View service status. | status.openai.com etc. | Status link | 🔨 |

## K. Mobile-specific (wrapper & native)

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Responsive shell** | Same product on small screens. | Bottom nav or collapsible drawer; stacked cards. | Same routes, touch-optimized. | All mobile apps | Responsive shell | 🔨 |
| **Bottom tab bar** | One-thumb navigation. | 4–5 icon tabs (Home, Usage, Playground, Keys, More). | Switch major surfaces. | Mobile conventions | Tab bar | 🔨 |
| **Card stacking** | Dense tables become cards. | List/card views replacing wide tables. | Scrollable key/usage/log lists. | Mobile conventions | Card lists | 🔨 |
| **Native controls (native app)** | Platform-faithful feel. | Platform pickers, switches, sheets. | Same functions via native widgets. | iOS/Android conventions | Native control set | 🌟 (same capability registry, native renderers) |
| **Push / alerts** | Stay informed off-platform. | Push notifications for budget/limits. | Deliver alerts. | Mobile conventions | Push alerts | 🌟 (ours: cross-harness run events too) |

## L. Whitelabeled branded pages

| Element | Meaning & purpose | Appearance | Function | Competitor refs | Our parity target | Status |
|---|---|---|---|---|---|---|
| **Brand token set** | Rebrand without touching layout. | Logo, palette, type, radius, density, voice. | Theme the whole surface. | White-label SaaS convention | Token theming | 🔨 |
| **Parity floor** | A branded page is layout-identical to reference. | Same structure as parity mode. | Guarantee layout/function equality. | This framework | Enforced by engine | 🔨 |
| **Per-tenant mode pin** | Tenant-specific capability. | Tenant config: mode + feature set. | Pin tenant to parity/enhanced. | Enterprise white-label | Tenant mode config | 🔨 |
| **Theme variant A/B** | Test brand treatments. | Alternate token sets per tenant. | Compare brand variants. | This framework | Theme variants | 🌟 |

---

## Cross-competitor synthesis (what every competitor teaches us)

| Competitor | Signature strength | Element to match | Our enhancement beyond it |
|---|---|---|---|
| **OpenAI Platform** | Model-first IA; per-model/day/key cost transparency; cost-per-call visible in table | Usage dashboards, model dimension everywhere | Live cost optimizer; cross-harness attribution |
| **Anthropic Console** | Scope discipline (3-panel IA); big quota meter on home; new features *inside* existing IA | Quota meter, calm IA, no new-tab sprawl | Per-key/team hard caps; session-federation-aware quota |
| **Google AI Studio** | Complete sidebar map; model cards with price/cutoff/date; full dashboard menu | Model picker, dashboard menu structure | Task-fit model ranking; cross-session history |
| **OpenRouter** | Catalog breadth (200+ models, 30+ providers) | Multi-provider catalog | Task-fit ranking; unified tool+model routing |
| **Portkey** | Routing/fallback config; virtual keys with budgets | Fallback config; virtual-key budgets | Hard-enforced budgets; A2A/council-aware routing |
| **Helicone** | Log browsing/filtering; prompt versioning + A/B | Request logs; prompt versioning | Cross-harness log correlation; eval dataset export |
| **LiteLLM** | Proxy virtual keys; per-team spend tracking | Virtual keys, team spend | Native governance, not proxy-bolted |
| **LangSmith** | Evals from production traces | Eval/dataset tooling | Cross-harness eval sets |

## How this drives implementation

1. Every row is a work item: `Status` 🔨 = parity target to build in `apps/web`;
   🌟 = exists/unique → move to enhancement layer, **hidden by default**.
2. "Meaning & purpose" governs the element's behavior spec; "Appearance"
   governs its default (parity) look; "Function" governs its API contract.
3. Mobile and whitelabel rows prove the directive's breadth: identical layout
   and function across wrapper, native, and branded pages — via the same
   capability registry in `internal/uiparity`.
