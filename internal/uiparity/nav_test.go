package uiparity

import (
	"testing"
)

// TestNavParityModeHidesUniqueAndEnhancement pins the core disclosure rule:
// parity mode renders only competitor-equivalent routes; the distinctive ones
// stay registered but hidden until the enhanced flip.
func TestNavParityModeHidesUniqueAndEnhancement(t *testing.T) {
	e := NewEngine()
	if err := SeedDashboardNav(e); err != nil {
		t.Fatalf("SeedDashboardNav: %v", err)
	}

	visible := e.Nav(SurfaceWeb)
	for _, n := range visible {
		if n.Tier != TierParity {
			t.Errorf("parity mode leaked %s (tier %s)", n.ID, n.Tier)
		}
	}

	// A distinctive route must be hidden by default, then revealed on flip.
	foundHidden := false
	for _, n := range e.NavHidden(SurfaceWeb) {
		if n.ID == "route.council" {
			foundHidden = true
		}
	}
	if !foundHidden {
		t.Error("route.council should be hidden in parity mode")
	}

	if err := e.SetMode(SurfaceWeb, ModeEnhanced); err != nil {
		t.Fatalf("SetMode enhanced: %v", err)
	}
	revealed := false
	for _, n := range e.Nav(SurfaceWeb) {
		if n.ID == "route.council" {
			revealed = true
		}
	}
	if !revealed {
		t.Error("route.council should be visible in enhanced mode")
	}
}

// TestNavOrderingAndGroups checks that render order is group (core < mcp <
// labs) then Order then ID, so the sidebar layout is deterministic.
func TestNavOrderingAndGroups(t *testing.T) {
	e := NewEngine()
	for _, n := range []NavItem{
		{ID: "route.b", Route: "/b", Label: "B", Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 2},
		{ID: "route.a", Route: "/a", Label: "A", Group: NavGroupCore, Surface: SurfaceWeb, Tier: TierParity, Order: 1},
		{ID: "route.c", Route: "/c", Label: "C", Group: NavGroupLabs, Surface: SurfaceWeb, Tier: TierParity, Order: 0},
	} {
		if err := e.RegisterNav(n); err != nil {
			t.Fatalf("RegisterNav(%s): %v", n.ID, err)
		}
	}
	got := e.Nav(SurfaceWeb)
	want := []string{"route.a", "route.b", "route.c"}
	if len(got) != len(want) {
		t.Fatalf("got %d items, want %d", len(got), len(want))
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Errorf("position %d = %s, want %s", i, got[i].ID, id)
		}
	}
}

// TestNavItemsReflectsFullRouteSpace returns visible+hidden union regardless of
// mode — the frontend uses it to know the complete route set.
func TestNavItemsReflectsFullRouteSpace(t *testing.T) {
	e := NewEngine()
	if err := SeedDashboardNav(e); err != nil {
		t.Fatalf("SeedDashboardNav: %v", err)
	}
	if err := e.SetMode(SurfaceWeb, ModeParity); err != nil {
		t.Fatalf("SetMode parity: %v", err)
	}
	all := e.NavItems(SurfaceWeb)
	if len(all) != len(e.Nav(SurfaceWeb))+len(e.NavHidden(SurfaceWeb)) {
		t.Errorf("NavItems(%d) != Nav(%d)+NavHidden(%d)",
			len(all), len(e.Nav(SurfaceWeb)), len(e.NavHidden(SurfaceWeb)))
	}
	if len(all) != 26 {
		t.Errorf("expected 26 seeded routes, got %d", len(all))
	}
}

// TestRegisterNavRejectsDuplicatesAndEmpty guards the registry's invariants.
func TestRegisterNavRejectsDuplicatesAndEmpty(t *testing.T) {
	e := NewEngine()
	base := NavItem{ID: "route.x", Route: "/x", Label: "X", Surface: SurfaceWeb, Tier: TierParity}
	if err := e.RegisterNav(base); err != nil {
		t.Fatalf("first RegisterNav: %v", err)
	}
	if err := e.RegisterNav(base); err == nil {
		t.Error("duplicate id should error")
	}
	if err := e.RegisterNav(NavItem{Route: "/y", Label: "Y", Surface: SurfaceWeb}); err == nil {
		t.Error("empty id should error")
	}
	if err := e.RegisterNav(NavItem{ID: "route.y", Label: "Y", Surface: SurfaceWeb}); err == nil {
		t.Error("empty route should error")
	}
}
