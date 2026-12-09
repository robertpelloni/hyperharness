package uiparity

import (
	"testing"
)

// newFixtureEngine registers a representative mix: a parity element, an
// enhancement, and a unique element — the exact shape the directive cares about
// (competitor-identical by default, superior hidden, revealed on switch).
func newFixtureEngine(t *testing.T) *Engine {
	t.Helper()
	e := NewEngine()
	caps := []Capability{
		{
			ID: "usage-charts", Name: "Usage charts", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "usage dashboard",
			Purpose: "Show what I spent and why", Appearance: "Line + bar charts",
			Function: "Filter usage by project/key/model/time", Order: 1,
		},
		{
			ID: "api-keys", Name: "API keys", Surface: SurfaceWeb, Tier: TierParity,
			Competitor: "OpenAI Platform", Element: "api keys",
			Purpose: "Manage programmatic access", Appearance: "Table of keys",
			Function: "Create/revoke/copy keys", Order: 2,
		},
		{
			ID: "cost-optimizer", Name: "Live cost optimizer", Surface: SurfaceWeb, Tier: TierEnhancement,
			Competitor: "OpenAI Platform", Element: "usage dashboard",
			Purpose: "Reduce spend proactively", Appearance: "Recommendation panel",
			Function: "Suggest + apply routing/caching optimizations", Order: 3,
			EnhancementNote: "No competitor equivalent; live optimization",
		},
		{
			ID: "council-viewer", Name: "Council deliberation viewer", Surface: SurfaceWeb, Tier: TierUnique,
			Purpose: "See multi-agent deliberation", Appearance: "Transcript panel",
			Function: "Render council debate", Order: 4,
			EnhancementNote: "Unique to us",
		},
		{
			ID: "mobile-keys", Name: "API keys", Surface: SurfaceMobileNative, Tier: TierParity,
			Competitor: "Anthropic", Element: "api keys",
			Purpose: "Manage keys on the go", Appearance: "Card list",
			Function: "Create/revoke keys", Order: 1,
		},
	}
	for _, c := range caps {
		if err := e.Register(c); err != nil {
			t.Fatalf("register %s: %v", c.ID, err)
		}
	}
	return e
}

func TestDefaultModeIsParity(t *testing.T) {
	e := newFixtureEngine(t)
	if got := e.Mode(SurfaceWeb); got != ModeParity {
		t.Fatalf("default mode = %q, want %q", got, ModeParity)
	}
}

func TestParityModeHidesEnhancementsByDefault(t *testing.T) {
	e := newFixtureEngine(t)
	vis := e.Visible(SurfaceWeb)
	if len(vis) != 2 {
		t.Fatalf("parity visible count = %d, want 2 (parity only), got %+v", len(vis), ids(vis))
	}
	for _, c := range vis {
		if c.Tier != TierParity {
			t.Errorf("parity mode leaked %q (tier %q)", c.ID, c.Tier)
		}
	}
}

func TestHiddenShowsPreservedEnhancements(t *testing.T) {
	e := newFixtureEngine(t)
	hid := e.Hidden(SurfaceWeb)
	if len(hid) != 2 {
		t.Fatalf("hidden count = %d, want 2 (enhancement + unique), got %+v", len(hid), ids(hid))
	}
	seen := map[string]bool{}
	for _, c := range hid {
		seen[c.ID] = true
		// Hidden, but fully documented — the directive: keep it, don't delete it.
		if c.EnhancementNote == "" {
			t.Errorf("hidden capability %q lost its EnhancementNote", c.ID)
		}
	}
	if !seen["cost-optimizer"] || !seen["council-viewer"] {
		t.Errorf("expected cost-optimizer and council-viewer hidden, got %v", seen)
	}
}

func TestEnhancedModeRevealsEverything(t *testing.T) {
	e := newFixtureEngine(t)
	if err := e.SetMode(SurfaceWeb, ModeEnhanced); err != nil {
		t.Fatal(err)
	}
	vis := e.Visible(SurfaceWeb)
	if len(vis) != 4 {
		t.Fatalf("enhanced visible count = %d, want 4, got %+v", len(vis), ids(vis))
	}
	// Parity elements must remain present and in their order — enhancement
	// reveals ADD to parity, never replace it.
	if vis[0].ID != "usage-charts" || vis[1].ID != "api-keys" {
		t.Errorf("parity ordering disturbed in enhanced mode: %+v", ids(vis))
	}
}

func TestSwitchIsReversibleAndPresentationOnly(t *testing.T) {
	e := newFixtureEngine(t)
	parityFirst := ids(e.Visible(SurfaceWeb))
	_ = e.SetMode(SurfaceWeb, ModeEnhanced)
	_ = e.SetMode(SurfaceWeb, ModeParity)
	if got := ids(e.Visible(SurfaceWeb)); !equal(got, parityFirst) {
		t.Errorf("flipping away and back changed parity surface: %v vs %v", got, parityFirst)
	}
}

func TestSetModeRejectsUnknown(t *testing.T) {
	e := newFixtureEngine(t)
	if err := e.SetMode(SurfaceWeb, Mode("bogus")); err == nil {
		t.Error("expected error for unknown mode")
	}
	// Custom cannot be set directly; it goes through SetVariant.
	if err := e.SetMode(SurfaceWeb, ModeCustom); err == nil {
		t.Error("expected error setting ModeCustom via SetMode")
	}
}

func TestVariantReordersAndSubtracts(t *testing.T) {
	e := newFixtureEngine(t)
	err := e.AddVariant(Variant{
		Name: "usage-first", Surface: SurfaceWeb,
		Order:       []string{"api-keys", "usage-charts"},
		Disabled:    []string{"cost-optimizer"},
		Description: "Hypothesis: keys-first ordering reduces task time",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetVariant(SurfaceWeb, "usage-first"); err != nil {
		t.Fatal(err)
	}
	if e.Mode(SurfaceWeb) != ModeCustom {
		t.Fatalf("SetVariant should select ModeCustom, got %q", e.Mode(SurfaceWeb))
	}
	vis := ids(e.Visible(SurfaceWeb))
	if len(vis) < 2 || vis[0] != "api-keys" || vis[1] != "usage-charts" {
		t.Errorf("variant ordering not applied: %v", vis)
	}
	for _, id := range vis {
		if id == "cost-optimizer" {
			t.Errorf("disabled capability %q leaked into variant", id)
		}
	}
}

func TestSetVariantUnknownRejected(t *testing.T) {
	e := newFixtureEngine(t)
	if err := e.SetVariant(SurfaceWeb, "nope"); err == nil {
		t.Error("expected error for unknown variant")
	}
}

func TestMetricsAndBestVariant(t *testing.T) {
	e := newFixtureEngine(t)
	if err := e.AddVariant(Variant{Name: "A", Surface: SurfaceWeb, Order: []string{"usage-charts"}}); err != nil {
		t.Fatal(err)
	}
	if err := e.AddVariant(Variant{Name: "B", Surface: SurfaceWeb, Order: []string{"api-keys"}}); err != nil {
		t.Fatal(err)
	}
	// A: 8/10 successes; B: 5/10. A should win on success rate.
	_ = e.ReportMetrics(VariantMetrics{Variant: "A", Impressions: 10, Interactions: 10, Successes: 8, MedianTimeMs: 900})
	_ = e.ReportMetrics(VariantMetrics{Variant: "B", Impressions: 10, Interactions: 10, Successes: 5, MedianTimeMs: 400})
	best, ok := e.BestVariant(SurfaceWeb)
	if !ok || best != "A" {
		t.Fatalf("BestVariant = %q (ok=%v), want A", best, ok)
	}
	m, ok := e.Metrics("A")
	if !ok || m.Impressions != 10 || m.SuccessRate() != 0.8 {
		t.Errorf("metrics A wrong: %+v", m)
	}
	// Metrics accumulate.
	_ = e.ReportMetrics(VariantMetrics{Variant: "A", Impressions: 10, Interactions: 10, Successes: 8})
	m2, _ := e.Metrics("A")
	if m2.Impressions != 20 {
		t.Errorf("metrics should accumulate, got impressions %d", m2.Impressions)
	}
}

func TestReportMetricsUnknownVariant(t *testing.T) {
	e := newFixtureEngine(t)
	if err := e.ReportMetrics(VariantMetrics{Variant: "ghost"}); err == nil {
		t.Error("expected error for metrics on unknown variant")
	}
}

func TestRegisterRejectsBadCapability(t *testing.T) {
	e := newFixtureEngine(t)
	// Parity tier without competitor equivalent is not auditable -> reject.
	err := e.Register(Capability{ID: "x", Name: "X", Surface: SurfaceWeb, Tier: TierParity})
	if err == nil {
		t.Error("expected error: parity capability must document Competitor+Element")
	}
	// Duplicate ID rejected.
	dup := Capability{ID: "usage-charts", Name: "Dup", Surface: SurfaceWeb, Tier: TierEnhancement}
	if err := e.Register(dup); err == nil {
		t.Error("expected error for duplicate capability ID")
	}
	// Empty ID rejected.
	if err := e.Register(Capability{Name: "Y", Surface: SurfaceWeb, Tier: TierUnique}); err == nil {
		t.Error("expected error for empty capability ID")
	}
}

func TestWhitelabelThemeIsTokensOnly(t *testing.T) {
	e := newFixtureEngine(t)
	err := e.SetTheme(Theme{
		Brand:   "acme",
		Logo:    "acme.svg",
		Palette: Palette{Primary: "#ff5500"},
		Density: "compact",
		Voice:   "friendly",
	})
	if err != nil {
		t.Fatal(err)
	}
	th := e.Theme("acme")
	if th.Palette.Primary != "#ff5500" {
		t.Errorf("brand primary not applied: %q", th.Palette.Primary)
	}
	// Brand gaps filled with platform defaults so a partial spec renders fine.
	if th.Palette.Text == "" || th.Typography.FontFamily == "" {
		t.Errorf("theme not resolved with defaults: %+v", th)
	}
	if th.Density != "compact" {
		t.Errorf("density token = %q, want compact", th.Density)
	}
	// Unknown brand falls back to default theme (never unthemed).
	def := e.Theme("unknown")
	if def.Palette.Primary != DefaultPalette.Primary {
		t.Errorf("unknown brand should resolve to default palette, got %q", def.Palette.Primary)
	}
	// Invalid theme rejected.
	if err := e.SetTheme(Theme{Brand: "bad", Density: "huge"}); err == nil {
		t.Error("expected error for invalid density")
	}
	if err := e.SetTheme(Theme{Brand: ""}); err == nil {
		t.Error("expected error for empty brand")
	}
}

func TestPerSurfaceModesAreIndependent(t *testing.T) {
	e := newFixtureEngine(t)
	if err := e.SetMode(SurfaceMobileNative, ModeEnhanced); err != nil {
		t.Fatal(err)
	}
	if e.Mode(SurfaceWeb) != ModeParity {
		t.Errorf("web mode should stay parity, got %q", e.Mode(SurfaceWeb))
	}
	if e.Mode(SurfaceMobileNative) != ModeEnhanced {
		t.Errorf("mobile mode should be enhanced, got %q", e.Mode(SurfaceMobileNative))
	}
}

// TestParityAudit drives the "we can do the same" proof: with the fixture's
// parity capabilities registered, the OpenAI usage+keys elements are covered and
// the audit reports no gaps.
func TestParityAudit(t *testing.T) {
	e := newFixtureEngine(t)
	required := []CompetitorElement{
		{Competitor: "OpenAI Platform", Element: "usage dashboard", Surface: SurfaceWeb, Required: true},
		{Competitor: "OpenAI Platform", Element: "api keys", Surface: SurfaceWeb, Required: true},
		{Competitor: "OpenAI Platform", Element: "billing page", Surface: SurfaceWeb, Required: true},
		{Competitor: "Anthropic", Element: "api keys", Surface: SurfaceMobileNative, Required: true},
	}
	gaps := e.AuditParity(SurfaceWeb, required)
	if len(gaps) != 1 || gaps[0].Element != "billing page" {
		t.Fatalf("web gaps = %+v, want only 'billing page'", gaps)
	}
	if cov := e.Coverage(SurfaceWeb, required); cov != 2.0/3.0 {
		t.Errorf("web coverage = %v, want 2/3", cov)
	}
	// Mobile fully covered by its one required element.
	if mg := e.AuditParity(SurfaceMobileNative, required); len(mg) != 0 {
		t.Errorf("mobile should have no gaps, got %+v", mg)
	}
	if cov := e.Coverage(SurfaceMobileNative, required); cov != 1.0 {
		t.Errorf("mobile coverage = %v, want 1.0", cov)
	}
}

// --- helpers ---

func ids(cs []Capability) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.ID
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
