package analytics

import (
	"context"
	"strconv"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	repository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
)

func (service *Service) Statistics(ctx context.Context, request models.TrafficAnalyticsRequest) (*models.TrafficStatisticsReport, error) {
	window, dataAsOf, err := service.normalize(request)
	if err != nil {
		return nil, err
	}
	repositoryWindow := toRepositoryWindow(window)
	result := &models.TrafficStatisticsReport{
		DailyStatistics:      []models.TrafficDailyStatistic{},
		SeverityDistribution: []models.TrafficMetricBucket{},
		TopRules:             []models.TrafficRankedMetric{},
		TopSources:           []models.TrafficRankedMetric{},
		ThreatDistribution:   []models.TrafficMetricBucket{},
		MetricDefinitions:    trafficMetricDefinitions(),
		Limit:                window.Limit,
	}
	jobs := []dashboardJob{
		{name: "dailyStatistics", run: func() error {
			records, queryErr := service.repository.DailyStatistics(ctx, repositoryWindow)
			if queryErr == nil {
				result.DailyStatistics = mapDailyStatistics(records)
			}
			return queryErr
		}},
		{name: "severityDistribution", run: func() error {
			records, queryErr := service.repository.SeverityDistribution(ctx, repositoryWindow)
			if queryErr == nil {
				result.SeverityDistribution = mapSeverityDistribution(records)
			}
			return queryErr
		}},
		{name: "topRules", run: func() error {
			records, queryErr := service.repository.TopRules(ctx, repositoryWindow, window.Limit)
			if queryErr == nil {
				result.TopRules = mapRankedRules(records)
			}
			return queryErr
		}},
		{name: "topSources", run: func() error {
			records, queryErr := service.repository.TopSources(ctx, repositoryWindow, window.Limit)
			if queryErr == nil {
				result.TopSources = mapRankedSources(records)
			}
			return queryErr
		}},
		{name: "threatDistribution", run: func() error {
			records, queryErr := service.repository.ThreatDistribution(ctx, repositoryWindow)
			if queryErr == nil {
				result.ThreatDistribution = mapThreatDistribution(records)
			}
			return queryErr
		}},
	}
	degraded, succeeded := runDashboardJobs(ctx, jobs)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if succeeded == 0 {
		return nil, ErrServiceUnavailable
	}
	result.TrafficAnalyticsMeta = NewAnalyticsMeta(window, dataAsOf, "api_vulnerabilities", degraded)
	return result, nil
}

func mapDailyStatistics(records []repository.DailyRecord) []models.TrafficDailyStatistic {
	items := make([]models.TrafficDailyStatistic, 0, len(records))
	for _, record := range records {
		items = append(items, models.TrafficDailyStatistic{
			Date: record.Date, AlertCount: record.AlertCount,
			SourceCount: record.SourceCount, TargetCount: record.TargetCount,
		})
	}
	return items
}

func mapSeverityDistribution(records []repository.BucketRecord) []models.TrafficMetricBucket {
	items := make([]models.TrafficMetricBucket, 0, len(records))
	for _, record := range records {
		key, label := severityDefinition(record.Key)
		items = append(items, models.TrafficMetricBucket{Key: key, Label: label, Count: record.Count})
	}
	return items
}

func severityDefinition(value string) (string, string) {
	switch value {
	case "3":
		return "critical", "严重"
	case "2":
		return "high", "高危"
	case "1":
		return "medium", "中危"
	case "0":
		return "low", "低危"
	default:
		return "unknown", "未知"
	}
}

func mapRankedRules(records []repository.RuleRecord) []models.TrafficRankedMetric {
	items := make([]models.TrafficRankedMetric, 0, len(records))
	for _, record := range records {
		items = append(items, models.TrafficRankedMetric{
			MetricCode: "ruleHitCount", Key: strconv.FormatUint(record.SID, 10), Label: record.Label, Count: record.Count,
		})
	}
	return items
}

func mapRankedSources(records []repository.SourceRecord) []models.TrafficRankedMetric {
	items := make([]models.TrafficRankedMetric, 0, len(records))
	for _, record := range records {
		label := record.Location
		if label == "" {
			label = "unknown"
		}
		items = append(items, models.TrafficRankedMetric{
			MetricCode: "sourceAlertCount", Key: record.SourceIP, Label: label, Count: record.Count,
		})
	}
	return items
}

func mapThreatDistribution(records []repository.BucketRecord) []models.TrafficMetricBucket {
	items := make([]models.TrafficMetricBucket, 0, len(records))
	for _, record := range records {
		label := record.Key
		if record.Key == "unknown" || record.Key == "" {
			label = "未知威胁"
		}
		items = append(items, models.TrafficMetricBucket{Key: record.Key, Label: label, Count: record.Count})
	}
	return items
}

func trafficMetricDefinitions() []models.TrafficMetricDefinition {
	return []models.TrafficMetricDefinition{
		{MetricCode: "alertEventCount", Label: "告警事件数", Unit: "events", Definition: "api_vulnerabilities 在统计窗口内的记录数"},
		{MetricCode: "distinctSourceCount", Label: "独立来源数", Unit: "sources", Definition: "统计窗口内去重后的源 IP 数"},
		{MetricCode: "distinctTargetCount", Label: "独立目标数", Unit: "targets", Definition: "统计窗口内去重后的目的 IP 数"},
		{MetricCode: "ruleHitCount", Label: "规则命中事件数", Unit: "events", Definition: "按 matching_rule 分组后的告警记录数"},
		{MetricCode: "sourceAlertCount", Label: "来源告警事件数", Unit: "events", Definition: "按源 IP 分组后的告警记录数"},
		{MetricCode: "threatTypeCount", Label: "威胁类型事件数", Unit: "events", Definition: "按威胁类型分组后的告警记录数"},
	}
}
