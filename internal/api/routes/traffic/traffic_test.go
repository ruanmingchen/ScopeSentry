package traffic

import (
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
