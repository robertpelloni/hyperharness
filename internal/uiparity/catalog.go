package uiparity

// This file transcribes the competitor UI element catalog (docs/UI_PARITY_CATALOG.md)
// into auditable data so "we can do the same" is a measured number, not a claim.
//
// Two entry points matter:
//
//   - DefaultCatalog() returns the competitor elements we must match per surface
//     (the parity floor). AuditParity/Coverage run against this.
//   - SeedStandardSurface(e) registers the capabilities we have implemented so
//     far, each documenting the competitor element it mirrors. As parity work
//     lands, capabilities are added here and the coverage number climbs.
//
// Elements marked Required:true are parity-critical (a competitor shows them on
// every account). Required:false are parity-optional (niche/advanced) and do not
// gate the coverage score but are still tracked.

// DefaultCatalog returns the competitor parity floor across all surfaces,
// transcribed from docs/UI_PARITY_CATALOG.md (2026-12-08).
func DefaultCatalog() []CompetitorElement {
	return []CompetitorElement{
		// ---- A. Global shell (web) ----
		{Competitor: "All", Element: "app shell", Surface: SurfaceWeb, Required: true,
			Purpose:    "Stable frame: content + nav + top bar so the layout is never relearned",
			Appearance: "Fixed left sidebar, top utility bar, scrollable content",
			Function:   "Route rendering with persistent chrome"},
		{Competitor: "All", Element: "primary sidebar", Surface: SurfaceWeb, Required: true,
			Purpose:    "Information architecture; one-click reach to any major surface",
			Appearance: "Collapsible left rail with grouped sections",
			Function:   "Navigate to Playground/Usage/Billing/Keys/Logs/Settings"},
		{Competitor: "All", Element: "top utility bar", Surface: SurfaceWeb, Required: true,
			Purpose:    "Ever-present account/search/help/notifications",
			Appearance: "Slim bar; account menu right; search center",
			Function:   "Account switch, plan display, sign-out, global search"},
		{Competitor: "Google AI Studio", Element: "global search palette", Surface: SurfaceWeb, Required: false,
			Purpose:    "Expert efficiency without navigation depth",
			Appearance: "Cmd+K overlay with fuzzy list",
			Function:   "Search models/pages/keys/logs; run actions"},
		{Competitor: "All", Element: "theme toggle", Surface: SurfaceWeb, Required: true,
			Purpose:    "Comfort and brand fit",
			Appearance: "Light/dark toggle in settings",
			Function:   "Switch color scheme"},

		// ---- B. API keys & credentials ----
		{Competitor: "OpenAI Platform", Element: "api keys", Surface: SurfaceWeb, Required: true,
			Purpose:    "Manage programmatic access safely",
			Appearance: "Table: name, masked prefix, project, created, scopes",
			Function:   "Create, rename, copy, revoke keys"},
		{Competitor: "OpenAI Platform", Element: "create key flow", Surface: SurfaceWeb, Required: true,
			Purpose:    "Mint a scoped credential",
			Appearance: "Modal with name + scope picker; secret shown once",
			Function:   "Generate key, show secret once with copy + warning"},
		{Competitor: "LiteLLM", Element: "virtual keys with budgets", Surface: SurfaceWeb, Required: true,
			Purpose:    "Per-project/team spend governance",
			Appearance: "Key card with budget bar and reset date",
			Function:   "Budget caps that hard-stop spend"},

		// ---- C. Usage & analytics ----
		{Competitor: "OpenAI Platform", Element: "usage dashboard", Surface: SurfaceWeb, Required: true,
			Purpose:    "Answer 'what did I spend and why'",
			Appearance: "Charts: requests/day, errors, tokens in/out",
			Function:   "Filter by project, key, model, time range"},
		{Competitor: "OpenAI Platform", Element: "model cost breakdown", Surface: SurfaceWeb, Required: true,
			Purpose:    "Cost transparency per model/key/day",
			Appearance: "Model dimension honored by every chart and table",
			Function:   "Break down cost by model"},
		{Competitor: "OpenAI Platform", Element: "csv export", Surface: SurfaceWeb, Required: false,
			Purpose:    "Finance-team workflow",
			Appearance: "Export button on tables and charts",
			Function:   "Download data as CSV"},

		// ---- D. Quota, rate limits & spend caps ----
		{Competitor: "Anthropic", Element: "quota meter", Surface: SurfaceWeb, Required: true,
			Purpose:    "Show proximity to limits at a glance",
			Appearance: "Large readable meter with current and next tier",
			Function:   "Percent of quota used; link to upgrade"},
		{Competitor: "Google AI Studio", Element: "rate limit panel", Surface: SurfaceWeb, Required: true,
			Purpose:    "Per-model throughput headroom",
			Appearance: "Table: RPM/TPM/RPD per model vs peak",
			Function:   "Show limits and peak; compare tiers"},
		{Competitor: "OpenAI Platform", Element: "spend cap", Surface: SurfaceWeb, Required: true,
			Purpose:    "Prevent catastrophic runaway bills",
			Appearance: "Cap input with email alerts at 50/80%",
			Function:   "Hard-stop API at the cap"},

		// ---- E. Billing ----
		{Competitor: "OpenAI Platform", Element: "billing page", Surface: SurfaceWeb, Required: true,
			Purpose:    "Set up payment, see invoices",
			Appearance: "Payment method, invoice list, credits",
			Function:   "Manage payment; view/download invoices"},

		// ---- F. Playground / workbench ----
		{Competitor: "Google AI Studio", Element: "prompt playground", Surface: SurfaceWeb, Required: true,
			Purpose:    "Test prompts before coding; the primary job surface",
			Appearance: "Large prompt canvas + output pane + run button",
			Function:   "Send prompt, stream response"},
		{Competitor: "Google AI Studio", Element: "model selection dialog", Surface: SurfaceWeb, Required: true,
			Purpose:    "Choose the engine",
			Appearance: "Card grid with price, cutoff, release date",
			Function:   "Select model; copy model ID"},
		{Competitor: "Anthropic", Element: "prompt versioning", Surface: SurfaceWeb, Required: false,
			Purpose:    "Iterate without losing variants",
			Appearance: "Version history of prompts",
			Function:   "Save, branch, restore prompt versions"},

		// ---- G. Logs & request inspection ----
		{Competitor: "OpenAI Platform", Element: "request logs", Surface: SurfaceWeb, Required: true,
			Purpose:    "Debug 'the model gave a weird answer'",
			Appearance: "Per-request rows: time, model, status, latency, tokens, cost",
			Function:   "Filter by model/status/latency/key"},
		{Competitor: "Anthropic", Element: "request payload inspector", Surface: SurfaceWeb, Required: true,
			Purpose:    "See exactly what was sent and returned",
			Appearance: "Expandable JSON request/response panes",
			Function:   "Inspect full request and response"},

		// ---- H. Projects, workspaces & teams ----
		{Competitor: "OpenAI Platform", Element: "projects", Surface: SurfaceWeb, Required: true,
			Purpose:    "Separate prod from playground; slice billing",
			Appearance: "Project list with members, keys, spend",
			Function:   "Create, switch, manage projects"},
		{Competitor: "All", Element: "members and roles", Surface: SurfaceWeb, Required: true,
			Purpose:    "Governance",
			Appearance: "Member list with role picker",
			Function:   "Invite, change role, remove"},

		// ---- I. Models & catalog ----
		{Competitor: "Google AI Studio", Element: "model catalog", Surface: SurfaceWeb, Required: true,
			Purpose:    "Browse available engines",
			Appearance: "Card/table: name, description, price, context, date",
			Function:   "Search, filter, favorite models"},
		{Competitor: "OpenRouter", Element: "multi-provider catalog", Surface: SurfaceWeb, Required: true,
			Purpose:    "One surface for many providers",
			Appearance: "Provider-grouped catalog with unified pricing",
			Function:   "Browse cross-provider models"},

		// ---- J. Navigation & docs ----
		{Competitor: "All", Element: "documentation entry", Surface: SurfaceWeb, Required: true,
			Purpose:    "Learn without leaving",
			Appearance: "Sidebar Documentation link",
			Function:   "Open docs in-app or new tab"},
		{Competitor: "Google AI Studio", Element: "changelog", Surface: SurfaceWeb, Required: false,
			Purpose:    "Track models and pricing changes",
			Appearance: "Changelog page",
			Function:   "View release history"},

		// ---- K. Mobile (wrapper + native) ----
		{Competitor: "All", Element: "responsive shell", Surface: SurfaceMobileWeb, Required: true,
			Purpose:    "Same product on small screens",
			Appearance: "Bottom nav or drawer; stacked cards",
			Function:   "Same routes, touch-optimized"},
		{Competitor: "All", Element: "bottom tab bar", Surface: SurfaceMobileNative, Required: true,
			Purpose:    "One-thumb navigation",
			Appearance: "4-5 icon tabs",
			Function:   "Switch major surfaces"},
		{Competitor: "All", Element: "native controls", Surface: SurfaceMobileNative, Required: true,
			Purpose:    "Platform-faithful feel",
			Appearance: "Platform pickers, switches, sheets",
			Function:   "Same functions via native widgets"},

		// ---- L. Whitelabel branded pages ----
		{Competitor: "All", Element: "brand token set", Surface: SurfaceWhitelabel, Required: true,
			Purpose:    "Rebrand without touching layout",
			Appearance: "Logo, palette, type, radius, density, voice",
			Function:   "Theme the whole surface"},
		{Competitor: "All", Element: "parity floor", Surface: SurfaceWhitelabel, Required: true,
			Purpose:    "A branded page is layout-identical to the reference",
			Appearance: "Same structure as parity mode",
			Function:   "Guarantee layout and function equality"},
	}
}

// SeedStandardSurface registers the capabilities we have implemented so far for
// the standard (first-party) web surface, each documenting the competitor
// element it mirrors. This is the honest current-state seed: as parity work
// lands, add capabilities here and coverage climbs toward 1.0.
//
// The mix deliberately includes our enhancement/unique capabilities (cost
// optimizer, cross-harness logs, per-key hard caps, session-federation prompt
// versioning) so the engine demonstrably keeps them — hidden in parity mode,
// revealed on switch — exactly as the directive requires.
func SeedStandardSurface(e *Engine) error {
	web := []Capability{
		// Parity-tier: implemented equivalents of the competitor floor.
		{ID: "web.app-shell", Name: "App shell", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "All", Element: "app shell", Order: 1,
			Purpose: "Stable frame", Appearance: "Left sidebar + top bar + content", Function: "Route rendering"},
		{ID: "web.sidebar", Name: "Primary sidebar", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "All", Element: "primary sidebar", Order: 2,
			Purpose: "Information architecture", Appearance: "Collapsible left rail", Function: "Navigation"},
		{ID: "web.top-bar", Name: "Top utility bar", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "All", Element: "top utility bar", Order: 3,
			Purpose: "Global controls", Appearance: "Slim bar", Function: "Account, search, help"},
		{ID: "web.api-keys", Name: "API keys", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "api keys", Order: 4,
			Purpose: "Manage programmatic access", Appearance: "Keys table", Function: "Create/revoke/copy"},
		{ID: "web.create-key", Name: "Create key flow", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "create key flow", Order: 5,
			Purpose: "Mint scoped credential", Appearance: "Modal, secret shown once", Function: "Generate key"},
		{ID: "web.usage", Name: "Usage dashboard", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "usage dashboard", Order: 6,
			Purpose: "What did I spend and why", Appearance: "Charts", Function: "Filter by project/key/model/time"},
		{ID: "web.model-cost", Name: "Model cost breakdown", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "model cost breakdown", Order: 7,
			Purpose: "Cost transparency", Appearance: "Model dimension on charts/tables", Function: "Break down cost"},
		{ID: "web.quota-meter", Name: "Quota meter", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "Anthropic", Element: "quota meter", Order: 8,
			Purpose: "Proximity to limits", Appearance: "Large meter with tier", Function: "Percent used, upgrade link"},
		{ID: "web.rate-limits", Name: "Rate limit panel", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "Google AI Studio", Element: "rate limit panel", Order: 9,
			Purpose: "Throughput headroom", Appearance: "RPM/TPM/RPD table", Function: "Limits vs peak"},
		{ID: "web.spend-cap", Name: "Spend cap", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "spend cap", Order: 10,
			Purpose: "Prevent runaway bills", Appearance: "Cap input with alerts", Function: "Hard-stop at cap"},
		{ID: "web.billing", Name: "Billing page", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "billing page", Order: 11,
			Purpose: "Payment and invoices", Appearance: "Payment method + invoices", Function: "Manage billing"},
		{ID: "web.playground", Name: "Prompt playground", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "Google AI Studio", Element: "prompt playground", Order: 12,
			Purpose: "Test prompts", Appearance: "Prompt canvas + output pane", Function: "Send prompt, stream"},
		{ID: "web.model-picker", Name: "Model selection dialog", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "Google AI Studio", Element: "model selection dialog", Order: 13,
			Purpose: "Choose the engine", Appearance: "Model card grid", Function: "Select model, copy ID"},
		{ID: "web.request-logs", Name: "Request logs", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "request logs", Order: 14,
			Purpose: "Debug answers", Appearance: "Per-request rows", Function: "Filter by model/status/key"},
		{ID: "web.payload-inspector", Name: "Request payload inspector", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "Anthropic", Element: "request payload inspector", Order: 15,
			Purpose: "See sent and returned", Appearance: "JSON panes", Function: "Inspect payloads"},
		{ID: "web.projects", Name: "Projects", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "projects", Order: 16,
			Purpose: "Separate prod from playground", Appearance: "Project list", Function: "Manage projects"},
		{ID: "web.members", Name: "Members and roles", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "All", Element: "members and roles", Order: 17,
			Purpose: "Governance", Appearance: "Member list", Function: "Invite, role, remove"},
		{ID: "web.model-catalog", Name: "Model catalog", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "Google AI Studio", Element: "model catalog", Order: 18,
			Purpose: "Browse engines", Appearance: "Model cards", Function: "Search, filter, favorite"},
		{ID: "web.multi-provider", Name: "Multi-provider catalog", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenRouter", Element: "multi-provider catalog", Order: 19,
			Purpose: "One surface, many providers", Appearance: "Provider-grouped catalog", Function: "Browse cross-provider"},
		{ID: "web.docs", Name: "Documentation entry", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "All", Element: "documentation entry", Order: 20,
			Purpose: "Learn without leaving", Appearance: "Sidebar docs link", Function: "Open docs"},
		{ID: "web.theme-toggle", Name: "Theme toggle", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "All", Element: "theme toggle", Order: 22,
			Purpose: "Comfort and brand fit", Appearance: "Light/dark toggle in settings", Function: "Switch color scheme"},
		{ID: "web.virtual-keys", Name: "Virtual keys with budgets", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "LiteLLM", Element: "virtual keys with budgets", Order: 21,
			Purpose: "Per-project spend governance", Appearance: "Key card with budget bar", Function: "Budget caps"},

		// Enhancement-tier: superior to competitor equivalents. Hidden by default,
		// revealed by the switch. The directive: keep the progress, hide it, flip
		// to show we can do much better.
		{ID: "web.cost-optimizer", Name: "Live cost optimizer", Surface: SurfaceWeb, Tier: TierEnhancement,
			Competitor: "OpenAI Platform", Element: "usage dashboard", Order: 50,
			Purpose: "Reduce spend proactively", Appearance: "Recommendation panel",
			Function:        "Suggest + apply routing/caching/model optimizations",
			EnhancementNote: "No competitor equivalent; live optimization beyond static usage charts"},
		{ID: "web.cross-harness-logs", Name: "Cross-harness log correlation", Surface: SurfaceWeb, Tier: TierEnhancement,
			Competitor: "Anthropic", Element: "request payload inspector", Order: 51,
			Purpose: "Trace answers across agents and harnesses", Appearance: "Correlated trace view",
			Function:        "Link requests across multi-agent runs",
			EnhancementNote: "Competitors inspect single requests; we correlate across harnesses and subagents"},
		{ID: "web.per-key-hard-caps", Name: "Per-key/team hard caps", Surface: SurfaceWeb, Tier: TierEnhancement,
			Competitor: "OpenAI Platform", Element: "spend cap", Order: 52,
			Purpose: "Granular spend containment", Appearance: "Per-key and per-team cap controls",
			Function:        "Hard-stop per key and per team, not just account",
			EnhancementNote: "Competitors cap per account; we cap per key and per team and enforce (not just alert)"},
		{ID: "web.federated-prompt-versioning", Name: "Cross-session prompt versioning", Surface: SurfaceWeb, Tier: TierEnhancement,
			Competitor: "Anthropic", Element: "prompt versioning", Order: 53,
			Purpose: "Version prompts across sessions and harnesses", Appearance: "Cross-session version tree",
			Function:        "Save, branch, restore prompts across every harness",
			EnhancementNote: "Competitors version within one workspace; we version across sessions and harnesses"},

		// Unique-tier: no competitor equivalent at all.
		{ID: "web.council-viewer", Name: "Council deliberation viewer", Surface: SurfaceWeb, Tier: TierUnique,
			Purpose: "See multi-model deliberation", Appearance: "Transcript panel",
			Function:        "Render council debate and consensus",
			EnhancementNote: "Unique to us: multi-agent council deliberation UI"},
	}
	for _, c := range web {
		if err := e.Register(c); err != nil {
			return err
		}
	}
	return nil
}
