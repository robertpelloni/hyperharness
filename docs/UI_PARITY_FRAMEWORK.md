# UI Parity Framework — Competitor-Identical by Default, Superior on Command

> **Status: standing product directive + architecture.** Every customer-facing
> surface (web interface, web client, mobile app — whether a wrapper over the web
> client or native controls — and every branded page produced under whitelabel)
> must be **visually identical in layout and function** to comparable
> functionality on competing products *by default*, while **everything that is
> better than or unique to us is preserved in full and hidden behind a switch**.
>
> Engine: `internal/uiparity` (Go) · Element catalog: `docs/UI_PARITY_CATALOG.md`

## 1. The directive, restated

1. **Identify** every element of every competing product: its meaning, purpose,
   appearance, description, and function.
2. **Match** it: our product has the same ability and an equivalent appearance
   and functionality — visually identical in layout and function.
3. **Keep all our progress** — everything that improved beyond the competition
   or is unique to us is retained, never deleted. It is **hidden by default**.
4. **Flip a switch** to reveal our superior functionality. By default we show
   parity and equality so it is *clear* we can do the same; the switch shows we
   can also do much better.
5. **Use this to organize and direct interface evolution**: try different
   variations of the same elements, learn from implementing one element several
   ways, and always move toward maximum efficiency — ordering layouts in
   sensible, rational, intuitive ways, prioritizing the most important / most
   used elements.

## 2. Why this design wins

- **Credibility.** Parity-first proves capability on the customer's own terms.
  "It works exactly like X" is a claim they can verify in one glance.
- **A controlled reveal.** The switch turns every sales conversation into a
  demonstration: here is the industry standard (default) → here is what more
  looks like (switch).
- **A lab for interface evolution.** Multiple implementations of the same
  element, switchable at runtime, are an A/B rig. We learn which layout ordering
  is genuinely more efficient by *having to build it both ways*.
- **Safety in continuity.** Nothing we built is ever lost or regressed. Superior
  work is a capability layer above parity, not a rewrite of it.
- **Whitelabel leverage.** Branded deployments inherit parity automatically;
  brand changes tokens (color, type, logo, voice), never layout logic.

## 3. The three-layer model

Every customer-facing element is built as three layers:

```
┌──────────────────────────────────────────────────────────┐
│ Layer 3: ENHANCEMENTS  (our superior/unique features)     │
│   hidden by default · revealed by capability switch       │
├──────────────────────────────────────────────────────────┤
│ Layer 2: VARIANTS     (alternative implementations)       │
│   A/B layout & interaction experiments, ranked by metrics │
├──────────────────────────────────────────────────────────┤
│ Layer 1: PARITY       (competitor-identical baseline)     │
│   the default surface · visually identical to the market  │
└──────────────────────────────────────────────────────────┘
```

- **Parity layer** is what ships by default and what the customer compares.
- **Variant layer** lets us test different orderings/styles of the *same*
  element without breaking parity.
- **Enhancement layer** holds everything beyond the competition.

## 4. Capability modes (the switch)

The `internal/uiparity` engine exposes a single **mode** per surface (and
per-client override):

| Mode | Behavior | Audience |
|---|---|---|
| `parity` (default) | Only competitor-equivalent elements render. Enhancements hidden. Layout matches the reference product's ordering. | All customers, whitelabel deployments, evaluations |
| `enhanced` | Parity elements **plus** our superior/unique features, in their optimized ordering. | Internal demos, opted-in power users, sales "flip" |
| `custom` | A named variant profile (specific ordering/feature set) for experiments and A/B. | Research, staged rollouts |

Switch semantics:
- **Per-surface**: web, web-client, mobile (wrapper/native), whitelabel can each
  be in a different mode.
- **Per-tenant**: whitelabel tenants can be pinned to `parity` while first-party
  demos run `enhanced`.
- **Instant and reversible**: flipping a switch changes presentation only; no
  data, no backend behavior, no parity guarantees change.
- **Never destructive**: an enhancement hidden in `parity` mode is fully live in
  code and tests; hidden ≠ removed.

## 5. Capability tiers (how elements are classified)

Every element carries a tier that drives its default visibility:

| Tier | Meaning | Default in `parity` | Example |
|---|---|---|---|
| `parity` | Matches a competitor element 1:1 | Visible | Usage chart, API keys table |
| `enhancement` | Better than competitor equivalent | Hidden | Live token-cost optimizer panel |
| `unique` | No competitor equivalent | Hidden | Council deliberation viewer |
| `experimental` | Variant under evaluation | Hidden (custom only) | Alternative metric ordering |

## 6. Variant & layout-evolution system

The directive explicitly asks to *try different variations* and learn by
implementing the same element multiple ways. The engine supports:

- **Variant profiles**: named orderings of the same surface
  (e.g. `openai-layout`, `anthropic-layout`, `our-optimized-layout`).
- **Ordering as data**: each surface's element order is a ranked list
  (priority + frequency weights), not hardcoded — reorder without code changes.
- **Metrics hooks**: each variant records engagement/success metrics so ranking
  is evidence-based, matching "prioritize most important or most often used."
- **Cross-pollination**: implementing the competitor's ordering and our own
  forces us to *understand* their choices (why their layout works) and fold the
  best of both into the next variant — "learning from one another in various
  ways."

## 7. Whitelabel / branded pages

- Whitelabel deployments are **parity mode by default** — a branded page is
  layout-identical to the unbranded reference and to competitors.
- **Theming = tokens**: logo, palette, typography, radius, density, copy voice.
  Never layout structure. This guarantees "resulting branded pages … visually
  identical in layout and function."
- A tenant may be granted `enhanced` individually; the parity guarantee is the
  floor, not the ceiling.
- **Theme variants** ride the same A/B system: different brand treatments of the
  same layout can be tested per-tenant.

## 8. Surfaces in scope (from the repo)

| Surface | Implementation | Parity control point |
|---|---|---|
| Web interface | `apps/web` (Next.js, `src/app/dashboard/*`, 24 routes) | `uiparity` mode drives route/element visibility |
| Web client | same codebase, responsive breakpoints | layout variant profile |
| Mobile (wrapper) | webview over web client | density/copy token overrides |
| Mobile (native) | future native controls | same capability registry, native renderers |
| Whitelabel pages | theme tokens over web | parity floor + brand tokens |
| TUI | `tui/` (operator surface; parity secondary) | variant ordering applies |

## 9. Competitor surface anatomy (summary — full detail in the catalog)

The parity targets, per research (2026-12-08):

- **OpenAI Platform** — model-first IA; usage & limits on the home view; one
  click to playground and billing; per-model/per-key/day cost breakdown;
  restrained sidebar that resists icon-only collapse.
- **Anthropic Console** — three-panel IA (Workbench, Usage, Settings); large
  readable quota meter with current/next tier; calm typography; new features
  introduced *inside* existing IA, never as new tabs.
- **Google AI Studio** — sidebar (Playground, History, Build, My apps, Gallery,
  Dashboard, Docs) + run-settings rail; model selection with price/cutoff/date
  cards; dashboard menu (API keys, Projects, Usage, Rate limit, Spend, Billing,
  Logs).
- **Gateway dashboards (Portkey, Helicone, LiteLLM, OpenRouter, LangSmith)** —
  virtual keys with budgets, request logs with payload inspection, cost/latency
  trends, routing/fallback config, team/role governance.

Each element's meaning/purpose/appearance/function and our equivalent is
specified in `docs/UI_PARITY_CATALOG.md`.

## 10. Rules of implementation

1. **Parity first, always.** Every new surface ships parity mode as default.
2. **Never delete to hide.** Superior work moves to the enhancement layer; it is
   gated, not removed. Tests cover both modes.
3. **Layout is data.** Ordering lives in variant profiles, not in components.
4. **Brand is tokens.** Whitelabel changes tokens, never structure.
5. **Every element documented.** If it isn't in the catalog with
   meaning/purpose/appearance/function and its competitor equivalent, it isn't
   done.
6. **Variants must be measurable.** An alternative ordering ships behind
   `custom` mode with metrics before it can become the default.
7. **The switch is presentation-only.** Modes never alter data, API behavior, or
   parity guarantees.

## 11. Success criteria

- A prospect comparing our default UI side-by-side with OpenAI/Anthropic/Google
  dashboards finds the same elements in the same places doing the same things.
- Flipping to `enhanced` reveals strictly more capability, with no loss.
- Every competitor element in the catalog has a mapped, implemented equivalent.
- Layout ordering is experiment-driven and converges measurably toward lower
  task time / higher success than the competitors we mirror.
- Whitelabel tenants get parity for free; brand changes never break layout.
