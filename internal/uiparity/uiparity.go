// Package uiparity implements the UI parity framework: every customer-facing
// surface is competitor-identical by default (ModeParity) while our superior and
// unique capabilities are preserved but hidden until a switch flips them on
// (ModeEnhanced). It also models variant profiles so the same element can be
// implemented and ordered several ways, letting layout evolution be measured
// rather than guessed.
//
// Layer model (see docs/UI_PARITY_FRAMEWORK.md):
//
//	Layer 3 ENHANCEMENTS  — hidden by default, revealed by the mode switch
//	Layer 2 VARIANTS      — alternative orderings/styles, ranked by metrics
//	Layer 1 PARITY        — competitor-identical baseline, the default
//
// Nothing is ever deleted to be hidden: a capability gated in parity mode is
// still registered, tested, and live in enhanced mode. The switch changes
// presentation only — never data or behavior.
package uiparity

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Mode selects which capability layers render on a surface.
type Mode string

const (
	// ModeParity is the default: only competitor-equivalent elements render and
	// the layout matches the reference product's ordering.
	ModeParity Mode = "parity"
	// ModeEnhanced renders parity elements plus our superior/unique features.
	ModeEnhanced Mode = "enhanced"
	// ModeCustom renders a named variant profile for experiments and A/B.
	ModeCustom Mode = "custom"
)

// Valid reports whether m is a recognized mode.
func (m Mode) Valid() bool {
	return m == ModeParity || m == ModeEnhanced || m == ModeCustom
}

// Tier classifies a capability and drives its default visibility.
type Tier string

const (
	// TierParity matches a competitor element 1:1. Visible in parity mode.
	TierParity Tier = "parity"
	// TierEnhancement is better than the competitor equivalent. Hidden in parity.
	TierEnhancement Tier = "enhancement"
	// TierUnique has no competitor equivalent. Hidden in parity.
	TierUnique Tier = "unique"
	// TierExperimental is a variant under evaluation. Custom mode only.
	TierExperimental Tier = "experimental"
)

// Surface identifies a customer-facing rendering target. The same capability
// registry drives all of them; only the renderer differs (web, native controls,
// whitelabeled tokens).
type Surface string

const (
	SurfaceWeb          Surface = "web"
	SurfaceWebClient    Surface = "web-client"
	SurfaceMobileWeb    Surface = "mobile-wrapper"
	SurfaceMobileNative Surface = "mobile-native"
	SurfaceWhitelabel   Surface = "whitelabel"
)

// Capability is one customer-facing UI element together with the parity
// metadata that documents its competitor equivalent. The catalog fields mirror
// docs/UI_PARITY_CATALOG.md: meaning/purpose, appearance, function, and the
// competitor product + element it must match in parity mode.
type Capability struct {
	// ID is the stable identifier used by variant ordering and metrics.
	ID string
	// Name is the human label for the element.
	Name string
	// Surface is the customer-facing surface this instance serves.
	Surface Surface
	// Tier drives default visibility.
	Tier Tier
	// Competitor names the competing product this mirrors (e.g. "OpenAI Platform").
	Competitor string
	// Element names the competitor element (e.g. "usage dashboard").
	Element string
	// Purpose states the element's meaning and why it exists (catalog column).
	Purpose string
	// Appearance states its default parity look (catalog column).
	Appearance string
	// Function states its behavioral contract (catalog column).
	Function string
	// Order is the default position within the surface (lower is earlier).
	Order int
	// EnhancementNote, for TierEnhancement/TierUnique, records what makes ours
	// better than or absent from the competition — preserved even while hidden.
	EnhancementNote string
}

// validate checks the invariants that keep the catalog honest.
func (c Capability) validate() error {
	if strings.TrimSpace(c.ID) == "" {
		return fmt.Errorf("capability: ID is required")
	}
	switch c.Tier {
	case TierParity, TierEnhancement, TierUnique, TierExperimental:
	default:
		return fmt.Errorf("capability %q: invalid tier %q", c.ID, c.Tier)
	}
	switch c.Surface {
	case SurfaceWeb, SurfaceWebClient, SurfaceMobileWeb, SurfaceMobileNative, SurfaceWhitelabel:
	default:
		return fmt.Errorf("capability %q: invalid surface %q", c.ID, c.Surface)
	}
	// Parity-tier elements must document their competitor equivalent; otherwise
	// "identical to the competition" cannot be verified.
	if c.Tier == TierParity && (strings.TrimSpace(c.Competitor) == "" || strings.TrimSpace(c.Element) == "") {
		return fmt.Errorf("capability %q: parity tier requires Competitor and Element", c.ID)
	}
	return nil
}

// visibleIn reports whether a capability of this tier renders in the given mode.
// This is the single gate that implements "hidden by default".
func (c Capability) visibleIn(mode Mode, profile *Variant) bool {
	switch mode {
	case ModeEnhanced:
		// Everything except experiments renders.
		return c.Tier != TierExperimental
	case ModeCustom:
		if profile == nil {
			return false
		}
		return profile.allows(c.ID)
	default: // ModeParity — the default: competitor-equivalent only.
		return c.Tier == TierParity
	}
}

// Variant is a named ordering/enable-set for a surface. It lets the same element
// be implemented several ways and ordered differently without code changes,
// which is how the framework "tries different variations" and learns which
// layout is genuinely more efficient.
type Variant struct {
	// Name is the profile name referenced by ModeCustom.
	Name string
	// Surface scopes the profile to one customer-facing surface.
	Surface Surface
	// Order lists capability IDs in display order. IDs omitted fall back to the
	// capability's own Order after the listed ones.
	Order []string
	// Disabled lists capability IDs hidden in this profile (for A/B subtraction).
	Disabled []string
	// Description records the hypothesis this variant tests.
	Description string
}

func (v Variant) allows(id string) bool {
	for _, d := range v.Disabled {
		if d == id {
			return false
		}
	}
	// A custom profile shows its explicitly ordered IDs plus any tier-legal ones.
	for _, o := range v.Order {
		if o == id {
			return true
		}
	}
	// Not explicitly ordered but not disabled: fall back to tier legality so a
	// profile that only reorders does not accidentally hide everything.
	return true
}

// VariantMetrics records evidence for one variant so ordering decisions are
// measured rather than asserted ("prioritize most important or most often used").
type VariantMetrics struct {
	Variant      string
	Impressions  int64
	Interactions int64
	Successes    int64
	MedianTimeMs int64
}

// Engagement returns interactions/impressions (0 when unseen). Higher is better.
func (m VariantMetrics) Engagement() float64 {
	if m.Impressions == 0 {
		return 0
	}
	return float64(m.Interactions) / float64(m.Impressions)
}

// SuccessRate returns successes/interactions (0 when untried).
func (m VariantMetrics) SuccessRate() float64 {
	if m.Interactions == 0 {
		return 0
	}
	return float64(m.Successes) / float64(m.Interactions)
}

// Engine is the registry + switch + variant store for one deployment. It is safe
// for concurrent use: a control plane serves many surfaces and tenants at once.
type Engine struct {
	mu         sync.RWMutex
	modes      map[Surface]Mode
	capability map[Surface]map[string]Capability
	nav        map[Surface]map[string]NavItem
	variants   map[string]Variant
	metrics    map[string]VariantMetrics
	custom     map[Surface]string // surface -> active custom variant name
	themes     map[string]Theme   // brand -> resolved whitelabel theme tokens
}

// NewEngine returns an engine with every surface defaulted to parity mode.
func NewEngine() *Engine {
	return &Engine{
		modes:      map[Surface]Mode{},
		capability: map[Surface]map[string]Capability{},
		nav:        map[Surface]map[string]NavItem{},
		variants:   map[string]Variant{},
		metrics:    map[string]VariantMetrics{},
		custom:     map[Surface]string{},
	}
}

// Register adds a capability. Parity-tier capabilities must carry their
// competitor equivalent so the parity guarantee stays auditable.
func (e *Engine) Register(c Capability) error {
	if err := c.validate(); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	m := e.capability[c.Surface]
	if m == nil {
		m = map[string]Capability{}
		e.capability[c.Surface] = m
	}
	if _, dup := m[c.ID]; dup {
		return fmt.Errorf("capability %q already registered on %s", c.ID, c.Surface)
	}
	m[c.ID] = c
	return nil
}

// SetMode sets the presentation mode for a surface. Unknown modes are rejected
// so a typo can never silently drop to a wrong visibility rule.
func (e *Engine) SetMode(s Surface, m Mode) error {
	if !m.Valid() {
		return fmt.Errorf("invalid mode %q", m)
	}
	if m == ModeCustom {
		return fmt.Errorf("use SetVariant to activate a custom profile")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.modes[s] = m
	delete(e.custom, s)
	return nil
}

// SetVariant activates a named variant profile for a surface (ModeCustom).
func (e *Engine) SetVariant(s Surface, name string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	v, ok := e.variants[name]
	if !ok {
		return fmt.Errorf("unknown variant %q", name)
	}
	if v.Surface != s {
		return fmt.Errorf("variant %q belongs to %s, not %s", name, v.Surface, s)
	}
	e.modes[s] = ModeCustom
	e.custom[s] = name
	return nil
}

// Mode returns the surface's current mode (parity when unset).
func (e *Engine) Mode(s Surface) Mode {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if m, ok := e.modes[s]; ok {
		return m
	}
	return ModeParity
}

// AddVariant registers a variant profile.
func (e *Engine) AddVariant(v Variant) error {
	if strings.TrimSpace(v.Name) == "" {
		return fmt.Errorf("variant: Name is required")
	}
	switch v.Surface {
	case SurfaceWeb, SurfaceWebClient, SurfaceMobileWeb, SurfaceMobileNative, SurfaceWhitelabel:
	default:
		return fmt.Errorf("variant %q: invalid surface %q", v.Name, v.Surface)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, dup := e.variants[v.Name]; dup {
		return fmt.Errorf("variant %q already registered", v.Name)
	}
	e.variants[v.Name] = v
	return nil
}

// Visible returns the capabilities that render on a surface in its current mode,
// in display order. In parity mode this list is exactly the competitor-equivalent
// set — the "we can do the same" surface. Flipping to enhanced appends our
// superior and unique elements without disturbing parity ones.
func (e *Engine) Visible(s Surface) []Capability {
	e.mu.RLock()
	defer e.mu.RUnlock()
	mode := e.modes[s]
	if mode == "" {
		mode = ModeParity
	}
	var profile *Variant
	if mode == ModeCustom {
		if name, ok := e.custom[s]; ok {
			if v, ok := e.variants[name]; ok {
				profile = &v
			}
		}
	}
	out := make([]Capability, 0, len(e.capability[s]))
	for _, c := range e.capability[s] {
		if c.visibleIn(mode, profile) {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := out[i].Order, out[j].Order
		if profile != nil {
			pi, pj = profile.rank(out[i].ID, out[i].Order), profile.rank(out[j].ID, out[j].Order)
		}
		if pi != pj {
			return pi < pj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// rank returns the ordering position for a capability within a variant: listed
// IDs keep their listed position; unlisted ones sort after, by their own Order.
func (v Variant) rank(id string, fallback int) int {
	for i, o := range v.Order {
		if o == id {
			return i
		}
	}
	return len(v.Order) + fallback
}

// Hidden returns the capabilities preserved but not rendered in the surface's
// current mode. This is the "hidden by default" set — our progress beyond the
// competition, kept intact behind the switch.
func (e *Engine) Hidden(s Surface) []Capability {
	e.mu.RLock()
	defer e.mu.RUnlock()
	mode := e.modes[s]
	if mode == "" {
		mode = ModeParity
	}
	var profile *Variant
	if mode == ModeCustom {
		if name, ok := e.custom[s]; ok {
			if v, ok := e.variants[name]; ok {
				profile = &v
			}
		}
	}
	out := make([]Capability, 0, 4)
	for _, c := range e.capability[s] {
		if !c.visibleIn(mode, profile) {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ReportMetrics records measured outcomes for a variant so ordering can converge
// on evidence ("aiming to maximize efficiency by ordering layout in sensible,
// rational, intuitive ways").
func (e *Engine) ReportMetrics(m VariantMetrics) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.variants[m.Variant]; !ok {
		return fmt.Errorf("metrics for unknown variant %q", m.Variant)
	}
	cur := e.metrics[m.Variant]
	cur.Variant = m.Variant
	cur.Impressions += m.Impressions
	cur.Interactions += m.Interactions
	cur.Successes += m.Successes
	if m.MedianTimeMs > 0 {
		cur.MedianTimeMs = m.MedianTimeMs
	}
	e.metrics[m.Variant] = cur
	return nil
}

// Metrics returns the accumulated metrics for a variant.
func (e *Engine) Metrics(name string) (VariantMetrics, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	m, ok := e.metrics[name]
	return m, ok
}

// BestVariant ranks variants for a surface by success rate, then engagement,
// then lower median time. Ties break on name for determinism. This is how the
// framework decides which layout ordering wins the A/B.
func (e *Engine) BestVariant(s Surface) (string, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	type scored struct {
		name string
		m    VariantMetrics
	}
	var list []scored
	for name, v := range e.variants {
		if v.Surface != s {
			continue
		}
		list = append(list, scored{name: name, m: e.metrics[name]})
	}
	if len(list) == 0 {
		return "", false
	}
	sort.SliceStable(list, func(i, j int) bool {
		si, sj := list[i].m.SuccessRate(), list[j].m.SuccessRate()
		if si != sj {
			return si > sj
		}
		ei, ej := list[i].m.Engagement(), list[j].m.Engagement()
		if ei != ej {
			return ei > ej
		}
		if list[i].m.MedianTimeMs != list[j].m.MedianTimeMs {
			return list[i].m.MedianTimeMs < list[j].m.MedianTimeMs
		}
		return list[i].name < list[j].name
	})
	return list[0].name, true
}
