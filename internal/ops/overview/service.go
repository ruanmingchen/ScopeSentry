// Package overview 实现运营中心雏形。
// 指标直接复用现有资产统计(实时 live),不依赖 OB 快照。
package overview

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/services/assets/statistics"
	"github.com/gin-gonic/gin"
)

const definitionVersion = "v1"

type builtinMetric struct {
	code        string
	displayName string
	subjectType string
	source      string
	extract     func(*models.StatisticsData) int64
}

var builtinMetrics = []builtinMetric{
	{"asm.asset.total", "资产总数", "asset", "asm", func(s *models.StatisticsData) int64 { return s.AssetCount }},
	{"asm.subdomain.total", "子域名总数", "subdomain", "asm", func(s *models.StatisticsData) int64 { return s.SubdomainCount }},
	{"asm.sensitive.total", "敏感信息总数", "sensitive", "asm", func(s *models.StatisticsData) int64 { return s.SensitiveCount }},
	{"asm.url.total", "URL 总数", "url", "asm", func(s *models.StatisticsData) int64 { return s.UrlCount }},
	{"asm.vulnerability.total", "漏洞总数", "vulnerability", "asm", func(s *models.StatisticsData) int64 { return s.VulnerabilityCount }},
}

// MetricCard 运营中心卡片。
type MetricCard struct {
	MetricCode        string      `json:"metricCode"`
	DisplayName       string      `json:"displayName"`
	Value             interface{} `json:"value"`
	DefinitionVersion string      `json:"definitionVersion"`
	Source            string      `json:"source"` // live
	ComputedAt        time.Time   `json:"computedAt"`
	Stale             bool        `json:"stale"`
}

// Definition 指标元数据(内置字典)。
type Definition struct {
	MetricCode        string `json:"metricCode"`
	DisplayName       string `json:"displayName"`
	DefinitionVersion string `json:"definitionVersion"`
	SubjectType       string `json:"subjectType"`
	SourceSystem      string `json:"sourceSystem"`
	Aggregation       string `json:"aggregation"`
	TimeWindow        string `json:"timeWindow"`
}

// Drilldown 下钻引用(不含明细)。
type Drilldown struct {
	MetricCode        string                 `json:"metricCode"`
	DefinitionVersion string                 `json:"definitionVersion"`
	Params            map[string]interface{} `json:"params"`
	TicketRef         string                 `json:"ticketRef"`
	IssuedAt          time.Time              `json:"issuedAt"`
}

// Service 运营中心服务。
type Service interface {
	Overview(c *gin.Context) ([]MetricCard, error)
	Widget(c *gin.Context, code string) (*MetricCard, error)
	Metrics(ctx context.Context) ([]Definition, error)
	ResolveDrilldown(c *gin.Context, code string, params map[string]interface{}) (*Drilldown, error)
}

type service struct {
	statistics statistics.Service
}

// NewService 创建运营中心服务。
func NewService() Service {
	return &service{statistics: statistics.NewService()}
}

// Overview 返回所有内置指标卡片(实时统计)。
func (s *service) Overview(c *gin.Context) ([]MetricCard, error) {
	data, err := s.statistics.GetStatisticsData(c)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cards := make([]MetricCard, 0, len(builtinMetrics))
	for _, m := range builtinMetrics {
		cards = append(cards, MetricCard{
			MetricCode:        m.code,
			DisplayName:       m.displayName,
			Value:             m.extract(data),
			DefinitionVersion: definitionVersion,
			Source:            "live",
			ComputedAt:        now,
			Stale:             false,
		})
	}
	return cards, nil
}

// Widget 返回单个指标卡片。
func (s *service) Widget(c *gin.Context, code string) (*MetricCard, error) {
	m, ok := lookupBuiltin(code)
	if !ok {
		return nil, fmt.Errorf("unknown metric: %s", code)
	}
	data, err := s.statistics.GetStatisticsData(c)
	if err != nil {
		return nil, err
	}
	return &MetricCard{
		MetricCode:        m.code,
		DisplayName:       m.displayName,
		Value:             m.extract(data),
		DefinitionVersion: definitionVersion,
		Source:            "live",
		ComputedAt:        time.Now(),
		Stale:             false,
	}, nil
}

// Metrics 返回内置指标字典。
func (s *service) Metrics(ctx context.Context) ([]Definition, error) {
	_ = ctx
	out := make([]Definition, 0, len(builtinMetrics))
	for _, m := range builtinMetrics {
		out = append(out, Definition{
			MetricCode:        m.code,
			DisplayName:       m.displayName,
			DefinitionVersion: definitionVersion,
			SubjectType:       m.subjectType,
			SourceSystem:      m.source,
			Aggregation:       "count",
			TimeWindow:        "all",
		})
	}
	return out, nil
}

// ResolveDrilldown 校验指标存在并签发下钻引用(不返明细)。
func (s *service) ResolveDrilldown(c *gin.Context, code string, params map[string]interface{}) (*Drilldown, error) {
	if _, ok := lookupBuiltin(code); !ok {
		return nil, fmt.Errorf("unknown metric: %s", code)
	}
	now := time.Now()
	payload, _ := json.Marshal(map[string]interface{}{
		"code":   code,
		"params": params,
		"iat":    now.Unix(),
	})
	ref := base64.RawURLEncoding.EncodeToString(payload)
	return &Drilldown{
		MetricCode:        code,
		DefinitionVersion: definitionVersion,
		Params:            params,
		TicketRef:         ref,
		IssuedAt:          now,
	}, nil
}

func lookupBuiltin(code string) (builtinMetric, bool) {
	for _, m := range builtinMetrics {
		if m.code == code {
			return m, true
		}
	}
	return builtinMetric{}, false
}
