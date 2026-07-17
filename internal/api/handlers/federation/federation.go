// Package federation 实现北向只读联邦 API(计划 P0-E4)。
//
// 仅暴露聚合只读数据(概览/组件/指标元数据), 复用运营中心指标口径;按调用方 scope 过滤。
// 绝不暴露写操作与逐条明细(明细走 SSO 跳转到本系统落地页二次鉴权后查看)。
package federation

import (
	"net/http"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/ops/overview"
	"github.com/gin-gonic/gin"
)

var overviewService overview.Service

func init() {
	overviewService = overview.NewService()
}

// Health 存活探针(无需签名)。
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "federation", "version": "v1"})
}

// Overview 只读概览(按 scope 过滤)。
func Overview(c *gin.Context) {
	cards, err := overviewService.Overview(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "overview_failed"})
		return
	}
	cards = filterCardsByScope(cards, scopeFromCtx(c))
	c.JSON(http.StatusOK, gin.H{"list": cards})
}

// Widget 只读单指标(需在 scope 内)。
func Widget(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "code_required"})
		return
	}
	if !scopeAllows(scopeFromCtx(c), code) {
		c.JSON(http.StatusForbidden, gin.H{"error": "scope_denied"})
		return
	}
	card, err := overviewService.Widget(c, code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown_metric"})
		return
	}
	c.JSON(http.StatusOK, card)
}

// Metadata 指标字典元数据(按 scope 过滤)。
func Metadata(c *gin.Context) {
	defs, err := overviewService.Metrics(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "metadata_failed"})
		return
	}
	scope := scopeFromCtx(c)
	filtered := defs[:0]
	for _, d := range defs {
		if scopeAllows(scope, d.MetricCode) {
			filtered = append(filtered, d)
		}
	}
	c.JSON(http.StatusOK, gin.H{"list": filtered})
}

func scopeFromCtx(c *gin.Context) []string {
	v, ok := c.Get("federationScope")
	if !ok {
		return nil
	}
	s, _ := v.([]string)
	return s
}

// scopeAllows 空 scope 或含 "*" 放行;否则要求 metricCode 命中某个 scope 前缀(如 "asm")或精确项。
func scopeAllows(scope []string, metricCode string) bool {
	if len(scope) == 0 {
		return true
	}
	for _, s := range scope {
		if s == "*" || s == metricCode {
			return true
		}
		if strings.HasPrefix(metricCode, s+".") {
			return true
		}
	}
	return false
}

func filterCardsByScope(cards []overview.MetricCard, scope []string) []overview.MetricCard {
	if len(scope) == 0 {
		return cards
	}
	out := make([]overview.MetricCard, 0, len(cards))
	for _, c := range cards {
		if scopeAllows(scope, c.MetricCode) {
			out = append(out, c)
		}
	}
	return out
}
