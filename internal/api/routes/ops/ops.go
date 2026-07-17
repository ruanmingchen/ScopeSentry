package ops

import (
	"github.com/Autumn-27/ScopeSentry/internal/api/handlers/ops"
	"github.com/Autumn-27/ScopeSentry/internal/api/routes/common"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/gin-gonic/gin"
)

// RegisterOpsRoutes 注册运营中心(operation-center)路由(计划 P0-D2)。
func RegisterOpsRoutes(api *gin.RouterGroup) {
	routes := models.RouteGroup{
		Path: "/operation-center",
		Routes: []models.Route{
			{
				Method:      "GET",
				Path:        "/overview",
				Handler:     ops.Overview,
				Middlewares: common.WithAuth(),
			},
			{
				Method:      "GET",
				Path:        "/widgets/:code",
				Handler:     ops.Widget,
				Middlewares: common.WithAuth(),
			},
			{
				Method:      "GET",
				Path:        "/metadata/metrics",
				Handler:     ops.Metrics,
				Middlewares: common.WithAuth(),
			},
			{
				Method:      "POST",
				Path:        "/drilldowns/resolve",
				Handler:     ops.ResolveDrilldown,
				Middlewares: common.WithAuth(),
			},
		},
	}
	common.RegisterRouteGroup(api, routes)
}
