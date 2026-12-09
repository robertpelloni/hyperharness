package uiparity

import "testing"

// TestSeedStandardSurfaceCoverage proves the catalog seed produces a real,
// tracked coverage number against the default competitor floor — and that our
// enhancement/unique capabilities are present but hidden by default.
func TestSeedStandardSurfaceCoverage(t *testing.T) {
	e := NewEngine()
	if err := SeedStandardSurface(e); err != nil {
		t.Fatalf("seed: %v", err)
	}
	catalog := DefaultCatalog()

	// Web parity-critical elements: all should be covered by the seed, so the
	// audit reports no gaps and coverage is 1.0.
	gaps := e.AuditParity(SurfaceWeb, catalog)
	if len(gaps) != 0 {
		t.Errorf("web parity gaps = %+v, want none (seed covers the floor)", gaps)
	}
	if cov := e.Coverage(SurfaceWeb, catalog); cov != 1.0 {
		t.Errorf("web coverage = %v, want 1.0", cov)
	}

	// The hidden set must contain our superiority, preserved and documented.
	hid := e.Hidden(SurfaceWeb)
	wantHidden := map[string]bool{
		"web.cost-optimizer":               true,
		"web.cross-harness-logs":           true,
		"web.per-key-hard-caps":            true,
		"web.federated-prompt-versioning":  true,
		"web.council-viewer":               true,
	}
	seen := map[string]bool{}
	for _, c := range hid {
		seen[c.ID] = true
		if c.EnhancementNote == "" {
			t.Errorf("hidden capability %q lost its EnhancementNote", c.ID)
		}
	}
	for id := range wantHidden {
		if !seen[id] {
			t.Errorf("expected %q preserved-but-hidden in parity mode, not found in hidden set %v", id, keys(seen))
		}
	}

	// Parity mode must NOT reveal any of them.
	for _, c := range e.Visible(SurfaceWeb) {
		if wantHidden[c.ID] {
			t.Errorf("parity mode leaked enhancement/unique %q", c.ID)
		}
	}

	// Flipping the switch reveals them all.
	if err := e.SetMode(SurfaceWeb, ModeEnhanced); err != nil {
		t.Fatal(err)
	}
	after := map[string]bool{}
	for _, c := range e.Visible(SurfaceWeb) {
		after[c.ID] = true
	}
	for id := range wantHidden {
		if !after[id] {
			t.Errorf("enhanced mode failed to reveal %q", id)
		}
	}
}

// TestDefaultCatalogShape sanity-checks the transcription kept its structure.
func TestDefaultCatalogShape(t *testing.T) {
	cat := DefaultCatalog()
	if len(cat) < 30 {
		t.Fatalf("catalog too small: %d elements", len(cat))
	}
	surfaces := map[Surface]int{}
	required := 0
	for _, ce := range cat {
		surfaces[ce.Surface]++
		if ce.Required {
			required++
		}
		if ce.Purpose == "" || ce.Appearance == "" || ce.Function == "" {
			t.Errorf("catalog element %s/%s missing meaning/appearance/function", ce.Competitor, ce.Element)
		}
	}
	// Every in-scope surface must be represented.
	for _, s := range []Surface{SurfaceWeb, SurfaceMobileWeb, SurfaceMobileNative, SurfaceWhitelabel} {
		if surfaces[s] == 0 {
			t.Errorf("surface %q has no catalog elements", s)
		}
	}
	if required == 0 {
		t.Error("no required (parity-critical) elements — audit would be meaningless")
	}
}

// TestCoverageIsTrackedNumber shows the number moves as parity work lands:
// a partially-seeded surface reports partial coverage and a named gap.
func TestCoverageIsTrackedNumber(t *testing.T) {
	e := NewEngine()
	// Register only one of the two required elements for a tiny fake surface set.
	if err := e.Register(Capability{
		ID: "partial.a", Name: "A", Surface: SurfaceWeb, Tier: TierParity,
		Competitor: "All", Element: "app shell",
	}); err != nil {
		t.Fatal(err)
	}
	req := []CompetitorElement{
		{Competitor: "All", Element: "app shell", Surface: SurfaceWeb, Required: true},
		{Competitor: "All", Element: "billing page", Surface: SurfaceWeb, Required: true},
	}
	if cov := e.Coverage(SurfaceWeb, req); cov != 0.5 {
		t.Errorf("coverage = %v, want 0.5", cov)
	}
	gaps := e.AuditParity(SurfaceWeb, req)
	if len(gaps) != 1 || gaps[0].Element != "billing page" {
		t.Errorf("gaps = %+v, want exactly [billing page]", gaps)
	}
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
