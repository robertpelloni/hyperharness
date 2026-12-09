// Package uiparity — dashboard navigation catalog.
//
// SeedDashboardNav registers the live apps/web dashboard routes as NavItems so
// the sidebar's visibility and ordering are driven by the same parity mode that
// governs UI elements. Competitor-equivalent routes (billing, logs, usage,
// prompts, ...) are TierParity and render by default; our distinctive routes
// (council, director, chronicle, ...) are TierEnhancement/TierUnique and reveal
// on the enhanced flip. Order numbers reproduce the intended sidebar layout.
package uiparity

// SeedDashboardNav registers the dashboard's route set on SurfaceWeb. It is
// idempotent-safe: duplicate IDs return an error, so callers should seed once.
func SeedDashboardNav(e *Engine) error {
	items := []NavItem{
		// --- core: always-on operational routes (competitor dashboards have these) ---
		{ID: "route.home", Route: "/dashboard", Label: "Mission Control",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 0,
			Description: "Global system overview and launch point"},
		{ID: "route.billing", Route: "/dashboard/billing", Label: "Providers",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 1,
			Description: "Provider billing, quotas, and fallback chains"},
		{ID: "route.memory", Route: "/dashboard/memory", Label: "Memory",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 2,
			Description: "Cross-session memory and knowledge base"},
		{ID: "route.metrics", Route: "/dashboard/metrics", Label: "Metrics",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 3,
			Description: "Usage, cost, and performance metrics"},
		{ID: "route.logs", Route: "/dashboard/logs", Label: "Logs",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 4,
			Description: "Request and event logs"},
		{ID: "route.session", Route: "/dashboard/session", Label: "Sessions",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 5,
			Description: "Session timelines and control"},
		{ID: "route.integrations", Route: "/dashboard/integrations", Label: "Integrations",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 6,
			Description: "Connected services and providers"},
		{ID: "route.library", Route: "/dashboard/library", Label: "Library",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 7,
			Description: "Reference assets, indexed resources, and docs"},
		{ID: "route.prompts", Route: "/dashboard/prompts", Label: "Prompts",
			Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 8,
			Description: "Prompt library and versioning"},

		// --- mcp: routing / aggregation / tool surfaces ---
		{ID: "route.mcp", Route: "/dashboard/mcp", Label: "MCP",
			Group: NavGroupMCP, Surface: SurfaceWeb, Tier: TierParity, Order: 0,
			Description: "MCP routing, aggregation, and tool orchestration"},
		{ID: "route.mcp.tools", Route: "/dashboard/mcp/tools", Label: "Tools",
			Group: NavGroupMCP, Surface: SurfaceWeb, Tier: TierParity, Order: 1,
			Description: "Advertised tool inventory"},
		{ID: "route.mcp.ai-tools", Route: "/dashboard/mcp/ai-tools", Label: "AI Tools",
			Group: NavGroupMCP, Surface: SurfaceWeb, Tier: TierParity, Order: 2,
			Description: "Model-facing tool catalog"},
		{ID: "route.mcp.search", Route: "/dashboard/mcp/search", Label: "Search",
			Group: NavGroupMCP, Surface: SurfaceWeb, Tier: TierParity, Order: 3,
			Description: "Semantic tool discovery"},
		{ID: "route.mcp.scripts", Route: "/dashboard/mcp/scripts", Label: "Scripts",
			Group: NavGroupMCP, Surface: SurfaceWeb, Tier: TierParity, Order: 4,
			Description: "Saved scripts and run history"},
		{ID: "route.mcp.inspector", Route: "/dashboard/mcp/inspector", Label: "Inspector",
			Group: NavGroupMCP, Surface: SurfaceWeb, Tier: TierEnhancement, Order: 5,
			Description: "Deep MCP request/response inspection"},
		{ID: "route.mcp.system", Route: "/dashboard/mcp/system", Label: "System",
			Group: NavGroupMCP, Surface: SurfaceWeb, Tier: TierParity, Order: 6,
			Description: "System status and startup checks"},

		// --- labs: our distinctive surfaces (hidden in parity, revealed on flip) ---
		{ID: "route.orchestrator", Route: "/dashboard", Label: "Orchestrator",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierUnique, Order: 0,
			Description: "Multi-agent council governance and supervised swarm"},
		{ID: "route.council", Route: "/dashboard/council", Label: "Council",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierUnique, Order: 1,
			Description: "Multi-model consensus and decision sessions"},
		{ID: "route.director", Route: "/dashboard/director", Label: "Director",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierUnique, Order: 2,
			Description: "Autonomy supervisor and orchestration controls"},
		{ID: "route.audit", Route: "/dashboard/audit", Label: "Audit",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierEnhancement, Order: 3,
			Description: "Audit log and trace review"},
		{ID: "route.chronicle", Route: "/dashboard/chronicle", Label: "Chronicle",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierUnique, Order: 4,
			Description: "Historical timeline of actions and outcomes"},
		{ID: "route.command", Route: "/dashboard/command", Label: "Command Center",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierEnhancement, Order: 5,
			Description: "Operational commands and execution controls"},
		{ID: "route.context", Route: "/dashboard/context", Label: "Context",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierEnhancement, Order: 6,
			Description: "Context window management and injection"},
		{ID: "route.submodules", Route: "/dashboard/submodules", Label: "Submodules",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierUnique, Order: 7,
			Description: "Submodule inventory and maintenance visibility"},
		{ID: "route.tests", Route: "/dashboard/tests", Label: "Tests",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierEnhancement, Order: 8,
			Description: "Test runs and coverage"},
		{ID: "route.health", Route: "/dashboard/health", Label: "Health",
			Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierParity, Order: 9,
			Description: "Service health and readiness"},
	}
	for _, it := range items {
		if err := e.RegisterNav(it); err != nil {
			return err
		}
	}
	return nil
}
