// Live endpoint check for internal/uiparity over HTTP (same Handler Fiber mounts).
// Run: go run ./scripts/uiparity_endpoints
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/robertpelloni/hyperharness/internal/uiparity"
)

type navPayload struct {
	Surface string `json:"surface"`
	Mode    string `json:"mode"`
	Visible []any  `json:"visible"`
	Hidden  []any  `json:"hidden"`
	All     []any  `json:"all"`
}

func main() {
	eng := uiparity.NewEngine()
	if err := uiparity.SeedStandardSurface(eng); err != nil {
		panic(err)
	}
	if err := uiparity.SeedDashboardNav(eng); err != nil {
		panic(err)
	}
	h := uiparity.NewHandler(eng, nil)

	checks := []struct {
		method string
		path   string
		body   string
	}{
		{"GET", "/uiparity/web", ""},
		{"GET", "/uiparity/web/nav", ""},
		{"GET", "/uiparity/web/coverage", ""},
		{"POST", "/uiparity/web/mode", `{"mode":"enhanced"}`},
		{"GET", "/uiparity/web/nav", ""},
		{"POST", "/uiparity/theme", `{"brand":"acme","density":"comfortable"}`},
		{"GET", "/uiparity/theme/acme", ""},
	}

	fail := 0
	for _, c := range checks {
		var req *http.Request
		if c.body != "" {
			req = httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
			req.Header.Set("Content-Type", "application/json")
		} else {
			req = httptest.NewRequest(c.method, c.path, nil)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		resp := rec.Result()
		payload, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		preview := strings.ReplaceAll(string(payload), "\n", " ")
		if len(preview) > 160 {
			preview = preview[:160] + "…"
		}
		status := "OK"
		if resp.StatusCode >= 400 {
			status = "FAIL"
			fail++
		}
		// Nav endpoints must return a non-empty route set: the sidebar is dead
		// if visible+hidden+all are all empty (the P0 this check exists to catch).
		if strings.HasSuffix(c.path, "/nav") && resp.StatusCode < 400 {
			var nav navPayload
			if err := json.Unmarshal(payload, &nav); err != nil {
				fmt.Printf("FAIL %s %s -> %d (invalid nav JSON: %v)\n", c.method, c.path, resp.StatusCode, err)
				fail++
				continue
			}
			total := len(nav.Visible) + len(nav.Hidden) + len(nav.All)
			if total == 0 {
				fmt.Printf("FAIL %s %s -> %d (nav empty: visible=%d hidden=%d all=%d)\n",
					c.method, c.path, resp.StatusCode, len(nav.Visible), len(nav.Hidden), len(nav.All))
				fail++
				continue
			}
			// Parity mode must keep enhancement/unique routes as hidden (not drop them).
			if nav.Mode == "parity" && len(nav.Hidden) == 0 {
				fmt.Printf("FAIL %s %s -> %d (parity nav has no hidden routes to reveal on flip)\n",
					c.method, c.path, resp.StatusCode)
				fail++
				continue
			}
			preview = fmt.Sprintf("mode=%s visible=%d hidden=%d all=%d",
				nav.Mode, len(nav.Visible), len(nav.Hidden), len(nav.All))
		}
		fmt.Printf("%-4s %s %s -> %d %s\n", status, c.method, c.path, resp.StatusCode, preview)
	}
	if fail > 0 {
		fmt.Printf("\n%d endpoint check(s) failed\n", fail)
		panic("uiparity endpoint check failed")
	}
	fmt.Println("\nAll uiparity endpoint checks passed.")
}
