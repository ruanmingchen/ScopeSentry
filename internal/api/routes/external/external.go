// Package external 注册对接顶层路由(计划 P0-E2)与 /api 下的外部系统管理路由(P0-E5)。
package external

import (
	extHandler "github.com/Autumn-27/ScopeSentry/internal/api/handlers/external"
	"github.com/Autumn-27/ScopeSentry/internal/api/routes/common"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/gin-gonic/gin"
)

// RegisterExternalTopRoutes 在引擎根注册 /external 顶层路由(入站 SSO 消费)。
// SSO 消费本身以 Ticket 签名鉴权, 故不挂用户 JWT 中间件。
func RegisterExternalTopRoutes(router *gin.Engine) {
	grp := router.Group("/external")
	grp.POST("/sso/consume", extHandler.SSOConsume)
	grp.GET("/sso/consume", extHandler.SSOConsume)
}

// RegisterExternalAdminRoutes 在 /api 下注册外部系统管理路由(需登录鉴权)。
func RegisterExternalAdminRoutes(api *gin.RouterGroup) {
	routes := models.RouteGroup{
		Path: "/external-system",
		Routes: []models.Route{
			{Method: "POST", Path: "/register", Handler: extHandler.RegisterSystem, Middlewares: common.WithAuth()},
			{Method: "GET", Path: "/list", Handler: extHandler.ListSystems, Middlewares: common.WithAuth()},
			{Method: "POST", Path: "/credential/issue", Handler: extHandler.IssueCredential, Middlewares: common.WithAuth()},
			{Method: "POST", Path: "/credential/rotate", Handler: extHandler.RotateCredential, Middlewares: common.WithAuth()},
			{Method: "GET", Path: "/credential/list", Handler: extHandler.ListCredentials, Middlewares: common.WithAuth()},
		},
	}
	common.RegisterRouteGroup(api, routes)
}
