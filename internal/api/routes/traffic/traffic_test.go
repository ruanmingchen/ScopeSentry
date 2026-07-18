package traffic

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterTrafficRoutesIncludesAnalyticsEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterTrafficRoutes(engine.Group("/api"))

	want := map[string]bool{
		"POST /api/traffic/dashboard/overview":           false,
		"POST /api/traffic/dashboard/source-profiles":    false,
		"POST /api/traffic/dashboard/login-analysis":     false,
		"POST /api/traffic/dashboard/workbench-kpi":      false,
		"POST /api/traffic/dashboard/latest-disposition": false,
		"POST /api/traffic/dashboard/stats-report":       false,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, exists := want[key]; exists {
			want[key] = true
		}
	}
	for route, registered := range want {
		if !registered {
			t.Fatalf("missing route %s", route)
		}
	}
}

func TestRegisterTrafficRoutesIncludesControlReadsAndNoUnguardedWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterTrafficRoutes(engine.Group("/api"))

	wantReads := map[string]bool{
		"GET /api/traffic/engine/protocols":     false,
		"GET /api/traffic/engine/nodes":         false,
		"POST /api/traffic/rules/search":        false,
		"GET /api/traffic/rules/:sid":           false,
		"GET /api/traffic/knowledge/packages":   false,
		"GET /api/traffic/knowledge/temp-rules": false,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, exists := wantReads[key]; exists {
			wantReads[key] = true
		}
		if route.Method == "PATCH" || route.Method == "DELETE" || strings.Contains(route.Path, "/import") || strings.Contains(route.Path, "/upload") {
			t.Fatalf("unguarded traffic write route registered: %s", key)
		}
	}
	for route, registered := range wantReads {
		if !registered {
			t.Fatalf("missing read route %s", route)
		}
	}
}

func TestRegisterTrafficRoutesIncludesWhitelistSearchAndNoWhitelistWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterTrafficRoutes(engine.Group("/api"))

	searchRegistered := false
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if key == "POST /api/traffic/whitelists/search" {
			searchRegistered = true
			continue
		}
		if strings.HasPrefix(route.Path, "/api/traffic/whitelists") {
			t.Fatalf("whitelist write route registered without shared LicenseGuard: %s", key)
		}
		if strings.Contains(route.Path, "/whitelists/publish") {
			t.Fatalf("whitelist publish route registered without shared LicenseGuard: %s", key)
		}
	}
	if !searchRegistered {
		t.Fatal("missing read route POST /api/traffic/whitelists/search")
	}
}

func TestRegisterTrafficRoutesIncludesBlockReadsAndNoResponseWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterTrafficRoutes(engine.Group("/api"))

	wantReads := map[string]bool{
		"POST /api/traffic/blocks/search":         false,
		"POST /api/traffic/blocks/active/search":  false,
		"POST /api/traffic/blocks/history/search": false,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, exists := wantReads[key]; exists {
			wantReads[key] = true
		}
		if key == "POST /api/traffic/blocks" || key == "PATCH /api/traffic/blocks/:id/unblock" {
			t.Fatalf("response write route registered without shared LicenseGuard: %s", key)
		}
	}
	for route, registered := range wantReads {
		if !registered {
			t.Fatalf("missing read route %s", route)
		}
	}
}
