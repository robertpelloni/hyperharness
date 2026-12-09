package uiparity

import (
	"fmt"
	"strings"
)

// Theme is the whitelabel brand token set. The framework's hard rule: branding
// changes tokens — color, type, logo, density, voice — and NEVER layout
// structure. This type deliberately has no layout fields so "branded pages are
// visually identical in layout and function" is enforced by construction.
type Theme struct {
	// Brand is the tenant/brand label.
	Brand string `json:"brand"`
	// Logo is the logo asset reference (URL or embedded name).
	Logo string `json:"logo"`
	// Palette carries the brand colors.
	Palette Palette `json:"palette"`
	// Typography is the brand type scale/tokens.
	Typography Typography `json:"typography"`
	// Radius is the brand corner-radius token (px).
	Radius int `json:"radius"`
	// Density is "compact" | "cozy" | "comfortable".
	Density string `json:"density"`
	// Voice is the copy tone token (e.g. "formal", "friendly").
	Voice string `json:"voice"`
	// Favicon is the branded favicon asset reference.
	Favicon string `json:"favicon"`
}

// Palette holds brand colors. Empty fields fall back to the platform default so
// a partial brand spec never renders a broken surface.
type Palette struct {
	Primary    string `json:"primary"`
	Secondary  string `json:"secondary"`
	Background string `json:"background"`
	Surface    string `json:"surface"`
	Text       string `json:"text"`
	Muted      string `json:"muted"`
	Accent     string `json:"accent"`
}

// Typography holds brand type tokens.
type Typography struct {
	FontFamily string `json:"fontFamily"`
	MonoFamily string `json:"monoFamily"`
	BaseSizePx int    `json:"baseSizePx"`
	Scale      string `json:"scale"` // e.g. "1.2" major-third ratio
}

var validDensities = map[string]bool{"compact": true, "cozy": true, "comfortable": true}

// validate enforces the theming invariants.
func (t Theme) validate() error {
	if strings.TrimSpace(t.Brand) == "" {
		return fmt.Errorf("theme: Brand is required")
	}
	if t.Density != "" && !validDensities[t.Density] {
		return fmt.Errorf("theme %q: invalid density %q", t.Brand, t.Density)
	}
	if t.Radius < 0 {
		return fmt.Errorf("theme %q: Radius must be >= 0", t.Brand)
	}
	return nil
}

// DefaultPalette is the platform palette used to fill brand gaps.
var DefaultPalette = Palette{
	Primary:    "#4f46e5",
	Secondary:  "#0ea5e9",
	Background: "#0b1020",
	Surface:    "#141a2e",
	Text:       "#e6e9f2",
	Muted:      "#9aa3b8",
	Accent:     "#22d3ee",
}

// DefaultTypography is the platform type stack used to fill brand gaps.
var DefaultTypography = Typography{
	FontFamily: "Inter, system-ui, sans-serif",
	MonoFamily: "JetBrains Mono, ui-monospace, monospace",
	BaseSizePx: 15,
	Scale:      "1.2",
}

// Resolve fills brand gaps with platform defaults and returns the effective
// tokens a renderer should use. Layout is identical for every theme; only the
// token values differ.
func (t Theme) Resolve() Theme {
	if t.Palette.Primary == "" {
		t.Palette.Primary = DefaultPalette.Primary
	}
	if t.Palette.Secondary == "" {
		t.Palette.Secondary = DefaultPalette.Secondary
	}
	if t.Palette.Background == "" {
		t.Palette.Background = DefaultPalette.Background
	}
	if t.Palette.Surface == "" {
		t.Palette.Surface = DefaultPalette.Surface
	}
	if t.Palette.Text == "" {
		t.Palette.Text = DefaultPalette.Text
	}
	if t.Palette.Muted == "" {
		t.Palette.Muted = DefaultPalette.Muted
	}
	if t.Palette.Accent == "" {
		t.Palette.Accent = DefaultPalette.Accent
	}
	if t.Typography.FontFamily == "" {
		t.Typography.FontFamily = DefaultTypography.FontFamily
	}
	if t.Typography.MonoFamily == "" {
		t.Typography.MonoFamily = DefaultTypography.MonoFamily
	}
	if t.Typography.BaseSizePx == 0 {
		t.Typography.BaseSizePx = DefaultTypography.BaseSizePx
	}
	if t.Typography.Scale == "" {
		t.Typography.Scale = DefaultTypography.Scale
	}
	if t.Density == "" {
		t.Density = "comfortable"
	}
	if t.Voice == "" {
		t.Voice = "neutral"
	}
	return t
}

// SetTheme registers a whitelabel theme for a brand/tenant.
func (e *Engine) SetTheme(t Theme) error {
	if err := t.validate(); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.themes == nil {
		e.themes = map[string]Theme{}
	}
	e.themes[t.Brand] = t.Resolve()
	return nil
}

// Theme returns the effective theme for a brand (resolved with platform
// defaults). An unknown brand yields the default theme so a whitelabel page is
// never unthemed.
func (e *Engine) Theme(brand string) Theme {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if t, ok := e.themes[brand]; ok {
		return t
	}
	return Theme{Brand: brand}.Resolve()
}
