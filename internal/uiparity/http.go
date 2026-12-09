package uiparity

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Handler exposes the parity engine over HTTP so customer-facing surfaces (the
// web client, the mobile wrapper's webview, and whitelabeled pages) can drive
// the switch and render the correct capability set. It is presentation-only:
// every route reads or flips display state, never data or behavior.
//
// Routes (all JSON):
//
//	GET  /uiparity/{surface}                 -> surface state (mode, visible, hidden, coverage)
//	POST /uiparity/{surface}/mode            -> set parity|enhanced (the switch)
//	POST /uiparity/{surface}/variant         -> activate a custom variant profile
//	GET  /uiparity/{surface}/coverage        -> coverage + gaps against the catalog
//	GET  /uiparity/theme/{brand}             -> resolved whitelabel theme tokens
//	POST /uiparity/theme                     -> register/update a whitelabel theme
//	POST /uiparity/{surface}/metrics         -> report A/B metrics for a variant
type Handler struct {
	Engine  *Engine
	Catalog []CompetitorElement
}

// NewHandler builds a handler backed by the given engine and competitor catalog.
// Passing nil catalog falls back to DefaultCatalog().
func NewHandler(e *Engine, catalog []CompetitorElement) *Handler {
	if catalog == nil {
		catalog = DefaultCatalog()
	}
	return &Handler{Engine: e, Catalog: catalog}
}

// surfaceResponse is the wire shape for a surface's state. Field names are
// stable API surface for the clients.
type surfaceResponse struct {
	Surface  Surface      `json:"surface"`
	Mode     Mode         `json:"mode"`
	Visible  []Capability `json:"visible"`
	Hidden   []Capability `json:"hidden"`
	Coverage float64      `json:"coverage"`
}

type modeRequest struct {
	Mode Mode `json:"mode"`
}

type variantRequest struct {
	Variant string `json:"variant"`
}

type metricsRequest struct {
	Variant      string `json:"variant"`
	Impressions  int64  `json:"impressions"`
	Interactions int64  `json:"interactions"`
	Successes    int64  `json:"successes"`
	MedianTimeMs int64  `json:"medianTimeMs"`
}

type coverageResponse struct {
	Surface  Surface     `json:"surface"`
	Coverage float64     `json:"coverage"`
	Gaps     []ParityGap `json:"gaps"`
	Required int         `json:"required"`
	Covered  int         `json:"covered"`
}

// navResponse is the dashboard navigation state for one surface: what the
// sidebar renders under the current mode, plus what the enhanced flip reveals.
type navResponse struct {
	Surface Surface   `json:"surface"`
	Mode    Mode      `json:"mode"`
	Visible []NavItem `json:"visible"`
	Hidden  []NavItem `json:"hidden"`
	All     []NavItem `json:"all"`
}

// ServeHTTP routes requests by path. It intentionally uses a compact path
// switch (no third-party router) so the surface has no dependency weight.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/uiparity"), "/")
	parts := strings.Split(path, "/")

	// /uiparity/theme/... and /uiparity/theme
	if len(parts) >= 1 && parts[0] == "theme" {
		h.routeTheme(w, r, parts[1:])
		return
	}

	// Everything else is /uiparity/{surface}/...
	if len(parts) < 1 || parts[0] == "" {
		writeErr(w, http.StatusBadRequest, "surface is required")
		return
	}
	surface := Surface(parts[0])
	if !validSurface(surface) {
		writeErr(w, http.StatusBadRequest, "unknown surface "+parts[0])
		return
	}

	switch {
	case len(parts) == 1:
		h.routeState(w, r, surface)
	case parts[1] == "mode":
		h.routeMode(w, r, surface)
	case parts[1] == "nav":
		h.routeNav(w, r, surface)
	case parts[1] == "variant":
		h.routeVariant(w, r, surface)
	case parts[1] == "coverage":
		h.routeCoverage(w, r, surface)
	case parts[1] == "metrics":
		h.routeMetrics(w, r, surface)
	default:
		writeErr(w, http.StatusNotFound, "unknown route")
	}
}

func (h *Handler) routeState(w http.ResponseWriter, r *http.Request, s Surface) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	writeJSON(w, http.StatusOK, surfaceResponse{
		Surface:  s,
		Mode:     h.Engine.Mode(s),
		Visible:  h.Engine.Visible(s),
		Hidden:   h.Engine.Hidden(s),
		Coverage: h.Engine.Coverage(s, h.Catalog),
	})
}

func (h *Handler) routeMode(w http.ResponseWriter, r *http.Request, s Surface) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req modeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.Engine.SetMode(s, req.Mode); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, surfaceResponse{
		Surface:  s,
		Mode:     h.Engine.Mode(s),
		Visible:  h.Engine.Visible(s),
		Hidden:   h.Engine.Hidden(s),
		Coverage: h.Engine.Coverage(s, h.Catalog),
	})
}

// routeNav serves the dashboard navigation state for one surface: the routes
// the sidebar renders under the current mode, plus the set the enhanced flip
// reveals. This is the source of truth the apps/web sidebar reads so route
// visibility and ordering re-render when the parity switch flips.
func (h *Handler) routeNav(w http.ResponseWriter, r *http.Request, s Surface) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	writeJSON(w, http.StatusOK, navResponse{
		Surface: s,
		Mode:    h.Engine.Mode(s),
		Visible: h.Engine.Nav(s),
		Hidden:  h.Engine.NavHidden(s),
		All:     h.Engine.NavItems(s),
	})
}

func (h *Handler) routeVariant(w http.ResponseWriter, r *http.Request, s Surface) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req variantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.Engine.SetVariant(s, req.Variant); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, surfaceResponse{
		Surface:  s,
		Mode:     h.Engine.Mode(s),
		Visible:  h.Engine.Visible(s),
		Hidden:   h.Engine.Hidden(s),
		Coverage: h.Engine.Coverage(s, h.Catalog),
	})
}

func (h *Handler) routeCoverage(w http.ResponseWriter, r *http.Request, s Surface) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	gaps := h.Engine.AuditParity(s, h.Catalog)
	required, covered := 0, 0
	for _, ce := range h.Catalog {
		if ce.Surface != s || !ce.Required {
			continue
		}
		required++
	}
	covered = required - len(gaps)
	writeJSON(w, http.StatusOK, coverageResponse{
		Surface:  s,
		Coverage: h.Engine.Coverage(s, h.Catalog),
		Gaps:     gaps,
		Required: required,
		Covered:  covered,
	})
}

func (h *Handler) routeMetrics(w http.ResponseWriter, r *http.Request, s Surface) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req metricsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.Engine.ReportMetrics(VariantMetrics{
		Variant:      req.Variant,
		Impressions:  req.Impressions,
		Interactions: req.Interactions,
		Successes:    req.Successes,
		MedianTimeMs: req.MedianTimeMs,
	}); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "recorded"})
}

func (h *Handler) routeTheme(w http.ResponseWriter, r *http.Request, rest []string) {
	switch r.Method {
	case http.MethodGet:
		if len(rest) < 1 || rest[0] == "" {
			writeErr(w, http.StatusBadRequest, "brand is required")
			return
		}
		writeJSON(w, http.StatusOK, h.Engine.Theme(rest[0]))
	case http.MethodPost:
		var t Theme
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if err := h.Engine.SetTheme(t); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, h.Engine.Theme(t.Brand))
	default:
		writeErr(w, http.StatusMethodNotAllowed, "GET or POST only")
	}
}

func validSurface(s Surface) bool {
	switch s {
	case SurfaceWeb, SurfaceWebClient, SurfaceMobileWeb, SurfaceMobileNative, SurfaceWhitelabel:
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
