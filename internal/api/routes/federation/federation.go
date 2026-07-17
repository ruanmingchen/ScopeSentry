// Package federation 注册北向只读联邦 API 顶层路由(计划 P0-E4)。
// 独立于 /api:健康检查公开, 数据接口全部经 Federation HMAC 中间件。
package federation

import (
	fedHandler "github.com/Autumn-27/ScopeSentry/internal/api/handlers/federation"
	"github.com/Autumn-27/ScopeSentry/internal/api/middleware"
	"github.com/Autumn-27/ScopeSentry/internal/platform/external"
	"github.com/gin-gonic/gin"
)

// RegisterFederationRoutes 在引擎根注册 /federation 顶层路由。
func RegisterFederationRoutes(router *gin.Engine) {
	grp := router.Group("/federation/v1")

	// 健康检查:无需签名。
	grp.GET("/health", fedHandler.Health)

	// 只读数据:HMAC 验签 + 时间窗 + nonce 防重放。
	secured := grp.Group("")
	secured.Use(middleware.FederationHMACMiddleware(external.NewRegistry()))
	{
		secured.GET("/overview", fedHandler.Overview)
		secured.GET("/widgets/:code", fedHandler.Widget)
		secured.GET("/metrics/metadata", fedHandler.Metadata)
	}
}
