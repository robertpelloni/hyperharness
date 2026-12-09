// Package uiparity — navigation parity.
//
// The dashboard's routes are themselves a parity surface: in "parity" mode the
// app should show only the navigation a competitor's dashboard shows, and the
// "enhanced" flip reveals our extra routes (council, director, chronicle, ...).
// This file models each dashboard route as a NavItem with a Tier so the same
// mode switch that governs UI elements also governs which routes render.
//
// NavItems live in their own registry (Engine.nav), deliberately separate from
// the competitor-element capability catalog (Engine.capability) so that parity
// coverage — which is computed from the []CompetitorElement catalog — is never
// affected by route bookkeeping.
package uiparity

import (
	"fmt"
	"sort"
)

// NavItem is one dashboard route whose visibility and ordering are governed by
// the surface's parity mode.
type NavItem struct {
	// ID is the stable identifier (e.g. "route.dashboard.council").
	ID string `json:"id"`
	// Route is the href the frontend navigates to (e.g. "/dashboard/council").
	Route string `json:"route"`
	// Label is the human label rendered in the nav (e.g. "Council").
	Label string `json:"label"`
	// Group buckets the item in the sidebar (core | mcp | labs).
	Group string `json:"group"`
	// Description is the tooltip / aria text for the item.
	Description string `json:"description"`
	// Surface is the customer-facing surface this route serves.
	Surface Surface `json:"surface"`
	// Tier drives default visibility, exactly as Capability.Tier does:
	// parity routes render in parity mode; enhancement/unique routes reveal on
	// the enhanced flip.
	Tier Tier `json:"tier"`
	// Order is the default position within its group (lower is earlier).
	Order int `json:"order"`
}

// NavGroup constants bucket nav items in the sidebar.
const (
	NavGroupCore = "core"
	NavGroupMCP  = "mcp"
	NavGroupLabs = "labs"
)

// visibleIn reports whether the nav item renders under the given mode. It
// mirrors Capability.visibleIn so routes and UI elements flip together.
func (n NavItem) visibleIn(mode Mode) bool {
	switch mode {
	case ModeEnhanced:
		return n.Tier != TierExperimental
	case ModeCustom:
		// Custom A/B profiles govern UI elements; routes fall back to parity.
		return n.Tier == TierParity
	default: // ModeParity — competitor-equivalent routes only.
		return n.Tier == TierParity
	}
}

// RegisterNav adds a nav item to the engine. It rejects empty fields and
// duplicate IDs within a surface.
func (e *Engine) RegisterNav(n NavItem) error {
	if n.ID == "" {
		return fmt.Errorf("nav item id is required")
	}
	if n.Route == "" {
		return fmt.Errorf("nav item %q: route is required", n.ID)
	}
	if n.Label == "" {
		return fmt.Errorf("nav item %q: label is required", n.ID)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.nav == nil {
		e.nav = map[Surface]map[string]NavItem{}
	}
	m := e.nav[n.Surface]
	if m == nil {
		m = map[string]NavItem{}
		e.nav[n.Surface] = m
	}
	if _, dup := m[n.ID]; dup {
		return fmt.Errorf("nav item %q already registered on %s", n.ID, n.Surface)
	}
	m[n.ID] = n
	return nil
}

// NavItems returns every registered nav item for a surface (visible and hidden),
// ordered by Group rank then Order then ID. The frontend uses the union of
// Nav() and NavHidden() to know the full route space.
func (e *Engine) NavItems(s Surface) []NavItem {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.navSorted(s, nil)
}

// Nav returns the nav items visible on the surface under its current mode,
// ordered for rendering. This is what the sidebar renders.
func (e *Engine) Nav(s Surface) []NavItem {
	e.mu.RLock()
	defer e.mu.RUnlock()
	mode := e.modes[s]
	if mode == "" {
		mode = ModeParity
	}
	return e.navSorted(s, func(n NavItem) bool { return n.visibleIn(mode) })
}

// NavHidden returns the nav items preserved but not rendered in the surface's
// current mode — the "hidden by default" set that the enhanced flip reveals.
func (e *Engine) NavHidden(s Surface) []NavItem {
	e.mu.RLock()
	defer e.mu.RUnlock()
	mode := e.modes[s]
	if mode == "" {
		mode = ModeParity
	}
	return e.navSorted(s, func(n NavItem) bool { return !n.visibleIn(mode) })
}

// navSorted collects the surface's nav items passing filter (nil = all) and
// returns them in stable render order. Callers hold at least a read lock.
func (e *Engine) navSorted(s Surface, filter func(NavItem) bool) []NavItem {
	out := make([]NavItem, 0, len(e.nav[s]))
	for _, n := range e.nav[s] {
		if filter == nil || filter(n) {
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		gi, gj := navGroupRank(out[i].Group), navGroupRank(out[j].Group)
		if gi != gj {
			return gi < gj
		}
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// navGroupRank orders the sidebar buckets: core first, then mcp, then labs.
func navGroupRank(g string) int {
	switch g {
	case NavGroupCore:
		return 0
	case NavGroupMCP:
		return 1
	case NavGroupLabs:
		return 2
	default:
		return 3
	}
}
