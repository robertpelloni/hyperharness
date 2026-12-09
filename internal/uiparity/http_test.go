package uiparity

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestHandler returns a handler backed by a seeded engine (so coverage is a
// real number) using the default competitor catalog.
func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	e := NewEngine()
	if err := SeedStandardSurface(e); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return NewHandler(e, nil)
}

func doJSON(t *testing.T, h http.Handler, method, path, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var rdr *strings.Reader
	if body == "" {
		rdr = strings.NewReader("")
	} else {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("invalid JSON response on %s %s: %v (%s)", method, path, err, rec.Body.String())
		}
	}
	return rec, out
}

func TestHTTPSurfaceStateDefaultsToParity(t *testing.T) {
	h := newTestHandler(t)
	rec, body := doJSON(t, h, http.MethodGet, "/uiparity/web", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body["mode"] != string(ModeParity) {
		t.Errorf("default mode = %v, want parity", body["mode"])
	}
	// Coverage over the seeded web surface is complete.
	if cov, _ := body["coverage"].(float64); cov != 1.0 {
		t.Errorf("coverage = %v, want 1.0", cov)
	}
	// Visible must not include hidden superiority.
	visJSON, _ := json.Marshal(body["visible"])
	if strings.Contains(string(visJSON), "cost-optimizer") {
		t.Errorf("parity response leaked enhancement: %s", visJSON)
	}
	// Hidden must include it (preserved).
	hidJSON, _ := json.Marshal(body["hidden"])
	if !strings.Contains(string(hidJSON), "cost-optimizer") {
		t.Errorf("hidden response missing preserved enhancement: %s", hidJSON)
	}
}

func TestHTTPModeSwitch(t *testing.T) {
	h := newTestHandler(t)
	rec, body := doJSON(t, h, http.MethodPost, "/uiparity/web/mode", `{"mode":"enhanced"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%v)", rec.Code, body)
	}
	if body["mode"] != string(ModeEnhanced) {
		t.Errorf("mode = %v, want enhanced", body["mode"])
	}
	visJSON, _ := json.Marshal(body["visible"])
	if !strings.Contains(string(visJSON), "cost-optimizer") {
		t.Errorf("enhanced mode should reveal cost-optimizer: %s", visJSON)
	}

	// Invalid mode rejected with 400.
	rec2, body2 := doJSON(t, h, http.MethodPost, "/uiparity/web/mode", `{"mode":"bogus"}`)
	if rec2.Code != http.StatusBadRequest {
		t.Errorf("bogus mode status = %d, want 400", rec2.Code)
	}
	if _, ok := body2["error"]; !ok {
		t.Errorf("expected error body, got %v", body2)
	}

	// Switching back to parity is reversible.
	rec3, body3 := doJSON(t, h, http.MethodPost, "/uiparity/web/mode", `{"mode":"parity"}`)
	if rec3.Code != http.StatusOK || body3["mode"] != string(ModeParity) {
		t.Errorf("switch back failed: %d %v", rec3.Code, body3)
	}
}

func TestHTTPVariantActivation(t *testing.T) {
	h := newTestHandler(t)
	// Register a variant that hides a capability, then activate it.
	v := Variant{Name: "keys-first", Surface: SurfaceWeb,
		Order: []string{"web.api-keys", "web.app-shell"}, Disabled: []string{"web.cost-optimizer"}}
	if err := h.Engine.AddVariant(v); err != nil {
		t.Fatal(err)
	}
	rec, body := doJSON(t, h, http.MethodPost, "/uiparity/web/variant", `{"variant":"keys-first"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%v)", rec.Code, body)
	}
	if body["mode"] != string(ModeCustom) {
		t.Errorf("mode = %v, want custom", body["mode"])
	}
	vis, _ := body["visible"].([]any)
	if len(vis) == 0 {
		t.Fatal("no visible capabilities in custom variant")
	}
	// First visible should be web.api-keys per the variant order.
	first, _ := vis[0].(map[string]any)
	if first["ID"] != "web.api-keys" {
		t.Errorf("first visible = %v, want web.api-keys", first["ID"])
	}

	// Unknown variant -> 400.
	rec2, _ := doJSON(t, h, http.MethodPost, "/uiparity/web/variant", `{"variant":"nope"}`)
	if rec2.Code != http.StatusBadRequest {
		t.Errorf("unknown variant status = %d, want 400", rec2.Code)
	}
}

func TestHTTPCoverageAndGaps(t *testing.T) {
	h := newTestHandler(t)
	rec, body := doJSON(t, h, http.MethodGet, "/uiparity/web/coverage", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if cov, _ := body["coverage"].(float64); cov != 1.0 {
		t.Errorf("coverage = %v, want 1.0", cov)
	}
	if req, _ := body["required"].(float64); req == 0 {
		t.Error("required count should be > 0")
	}
	if gaps, _ := body["gaps"].([]any); len(gaps) != 0 {
		t.Errorf("gaps = %v, want none", gaps)
	}
}

func TestHTTPThemeRoundTrip(t *testing.T) {
	h := newTestHandler(t)
	rec, body := doJSON(t, h, http.MethodPost, "/uiparity/theme",
		`{"brand":"acme","logo":"acme.svg","palette":{"primary":"#ff5500"},"density":"compact"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%v)", rec.Code, body)
	}
	if body["brand"] != "acme" {
		t.Errorf("brand = %v, want acme", body["brand"])
	}

	// GET the theme back, resolved with defaults.
	rec2, body2 := doJSON(t, h, http.MethodGet, "/uiparity/theme/acme", "")
	if rec2.Code != http.StatusOK {
		t.Fatalf("get status = %d, want 200", rec2.Code)
	}
	pal, _ := body2["palette"].(map[string]any)
	if pal["primary"] != "#ff5500" {
		t.Errorf("primary = %v, want #ff5500", pal["primary"])
	}
	if pal["text"] == "" {
		t.Error("resolved theme should fill text color with platform default")
	}

	// Invalid theme -> 400.
	rec3, _ := doJSON(t, h, http.MethodPost, "/uiparity/theme", `{"brand":"bad","density":"huge"}`)
	if rec3.Code != http.StatusBadRequest {
		t.Errorf("invalid theme status = %d, want 400", rec3.Code)
	}
}

func TestHTTPMetricsRecording(t *testing.T) {
	h := newTestHandler(t)
	v := Variant{Name: "m1", Surface: SurfaceWeb, Order: []string{"web.app-shell"}}
	if err := h.Engine.AddVariant(v); err != nil {
		t.Fatal(err)
	}
	rec, _ := doJSON(t, h, http.MethodPost, "/uiparity/web/metrics",
		`{"variant":"m1","impressions":10,"interactions":8,"successes":6,"medianTimeMs":500}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	m, ok := h.Engine.Metrics("m1")
	if !ok || m.Impressions != 10 || m.Successes != 6 {
		t.Errorf("metrics not recorded: %+v ok=%v", m, ok)
	}

	// Unknown variant -> 400.
	rec2, _ := doJSON(t, h, http.MethodPost, "/uiparity/web/metrics", `{"variant":"ghost"}`)
	if rec2.Code != http.StatusBadRequest {
		t.Errorf("unknown variant metrics status = %d, want 400", rec2.Code)
	}
}

func TestHTTPBadSurfaceAndRoute(t *testing.T) {
	h := newTestHandler(t)
	if rec, _ := doJSON(t, h, http.MethodGet, "/uiparity/nosuch", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("unknown surface status = %d, want 400", rec.Code)
	}
	if rec, _ := doJSON(t, h, http.MethodGet, "/uiparity/web/nope", ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown route status = %d, want 404", rec.Code)
	}
	// Wrong method on a GET-only route.
	if rec, _ := doJSON(t, h, http.MethodPost, "/uiparity/web", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("wrong method status = %d, want 405", rec.Code)
	}
}

// TestHTTPNavReflectsModeFlip drives the endpoint the apps/web sidebar reads:
// GET /uiparity/web/nav returns parity-only routes by default, and after
// POST /uiparity/web/mode {"mode":"enhanced"} the same nav call reveals the
// distinctive routes — the re-render the parity switch depends on.
func TestHTTPNavReflectsModeFlip(t *testing.T) {
	e := NewEngine()
	if err := SeedStandardSurface(e); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := SeedDashboardNav(e); err != nil {
		t.Fatalf("seed nav: %v", err)
	}
	h := NewHandler(e, nil)

	// Default (parity): council is not in visible nav.
	_, body := doJSON(t, h, http.MethodGet, "/uiparity/web/nav", "")
	if body["mode"] != string(ModeParity) {
		t.Fatalf("nav mode = %v, want parity", body["mode"])
	}
	vis, _ := json.Marshal(body["visible"])
	if strings.Contains(string(vis), "route.council") {
		t.Errorf("parity nav leaked unique route: %s", vis)
	}
	hid, _ := json.Marshal(body["hidden"])
	if !strings.Contains(string(hid), "route.council") {
		t.Errorf("parity nav should preserve council as hidden: %s", hid)
	}

	// Flip to enhanced.
	if rec, _ := doJSON(t, h, http.MethodPost, "/uiparity/web/mode", `{"mode":"enhanced"}`); rec.Code != http.StatusOK {
		t.Fatalf("mode flip status = %d, want 200", rec.Code)
	}

	// Now council is visible.
	_, body2 := doJSON(t, h, http.MethodGet, "/uiparity/web/nav", "")
	if body2["mode"] != string(ModeEnhanced) {
		t.Errorf("nav mode after flip = %v, want enhanced", body2["mode"])
	}
	vis2, _ := json.Marshal(body2["visible"])
	if !strings.Contains(string(vis2), "route.council") {
		t.Errorf("enhanced nav should show council: %s", vis2)
	}

	// Wrong method on nav.
	if rec, _ := doJSON(t, h, http.MethodPost, "/uiparity/web/nav", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("wrong method on nav status = %d, want 405", rec.Code)
	}
}
