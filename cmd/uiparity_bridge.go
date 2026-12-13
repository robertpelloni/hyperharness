package cmd

import (
	"bytes"
	"net/http/httptest"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/robertpelloni/hyperharness/internal/uiparity"
)

// mountUIParity exposes the UI-parity engine (internal/uiparity) over the Fiber
// API so customer-facing surfaces (web client, mobile wrapper webview, and
// whitelabeled pages) can drive the parity/enhanced switch and render the right
// capability set.
//
// The engine's handler is a plain net/http.Handler (kept dependency-free on
// purpose). This file is the only place that adapts it to Fiber: it materializes
// a real *http.Request from the Fiber context, runs the handler against a
// response recorder, and replays the result. That keeps routing logic in exactly
// one place (uiparity.Handler) instead of re-registering every route on Fiber.
//
// Routes (relative to the /api/v1 group):
//
//	GET  /uiparity/:surface            -> {mode, visible, hidden, coverage}
//	GET  /uiparity/:surface/nav        -> {surface, mode, visible, hidden, all} nav state
//	POST /uiparity/:surface/mode       -> flip parity|enhanced (the switch)
//	POST /uiparity/:surface/variant    -> activate a custom A/B profile
//	GET  /uiparity/:surface/coverage   -> coverage + gaps vs competitor catalog
//	POST /uiparity/:surface/metrics    -> record A/B outcomes for a variant
//	GET  /uiparity/theme/:brand        -> resolved whitelabel tokens
//	POST /uiparity/theme               -> register/update whitelabel tokens
func mountUIParity(api fiber.Router) {
	// One engine per process; seeded with our current equivalents so coverage is
	// a real tracked number from the first request.
	eng := uiparity.NewEngine()
	if err := uiparity.SeedStandardSurface(eng); err != nil {
		// Seeding is deterministic; a failure means a bug in catalog data. Log
		// and continue with an empty (but valid) engine rather than refuse to boot.
		_ = err
	}
	// Dashboard nav routes drive the sidebar's parity/enhanced visibility. The
	// catalog is idempotent-safe (duplicate IDs error), so seed once here; a
	// failure is a catalog bug and should not block boot.
	if err := uiparity.SeedDashboardNav(eng); err != nil {
		_ = err
	}
	h := uiparity.NewHandler(eng, nil)

	// The engine routes on the path after /uiparity. Fiber gives us the full
	// path under the group; we rebuild the engine's expected shape and delegate.
	serve := func(c *fiber.Ctx) error {
		// Fiber route path -> engine path: "/uiparity/<rest>".
		rest := strings.TrimPrefix(c.Path(), "/api/v1")
		if rest == "" {
			rest = "/uiparity"
		}
		req := httptest.NewRequest(c.Method(), rest, bytes.NewReader(c.Body()))
		// Copy content type so JSON bodies decode as the handler expects.
		if ct := c.Get("Content-Type"); ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		// Replay status + body. The handler sets application/json itself; mirror
		// the recorder's header for fidelity.
		for k, vals := range rec.Header() {
			for _, v := range vals {
				c.Set(k, v)
			}
		}
		c.Status(rec.Code)
		return c.Send(rec.Body.Bytes())
	}

	// Register the surface-scoped and theme routes. Fiber's param style feeds the
	// engine path unchanged, so uiparity.Handler keeps sole ownership of routing.
	// /nav is a longer path than /:surface so it matches its own segment count;
	// register it explicitly so the engine's nav handler is reachable over HTTP.
	api.Get("/uiparity/theme/:brand", serve)
	api.Post("/uiparity/theme", serve)
	api.Get("/uiparity/:surface/nav", serve)
	api.Get("/uiparity/:surface", serve)
	api.Post("/uiparity/:surface/mode", serve)
	api.Post("/uiparity/:surface/variant", serve)
	api.Get("/uiparity/:surface/coverage", serve)
	api.Post("/uiparity/:surface/metrics", serve)
}
