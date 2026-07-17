// Package ops 提供运营中心(operation-center)HTTP 处理器(计划 P0-D2)。
package ops

import (
	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/Autumn-27/ScopeSentry/internal/ops/overview"
	"github.com/gin-gonic/gin"
)

var overviewService overview.Service

func init() {
	overviewService = overview.NewService()
}

// Overview 运营中心首页概览卡片。
// @Router /operation-center/overview [get]
func Overview(c *gin.Context) {
	cards, err := overviewService.Overview(c)
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	response.Success(c, gin.H{"list": cards}, "")
}

// Widget 单个指标卡片。
// @Router /operation-center/widgets/{code} [get]
func Widget(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, "api.bad_request", nil)
		return
	}
	card, err := overviewService.Widget(c, code)
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	response.Success(c, card, "")
}

// Metrics 指标字典元数据。
// @Router /operation-center/metadata/metrics [get]
func Metrics(c *gin.Context) {
	defs, err := overviewService.Metrics(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	response.Success(c, gin.H{"list": defs}, "")
}

type resolveDrilldownRequest struct {
	Code   string                 `json:"code" binding:"required"`
	Params map[string]interface{} `json:"params"`
}

// ResolveDrilldown 签发下钻引用(不返回明细)。
// @Router /operation-center/drilldowns/resolve [post]
func ResolveDrilldown(c *gin.Context) {
	var req resolveDrilldownRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "api.bad_request", err)
		return
	}
	dd, err := overviewService.ResolveDrilldown(c, req.Code, req.Params)
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	response.Success(c, dd, "")
}
