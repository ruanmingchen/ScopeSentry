package analytics

import (
	"context"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	repository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
)

func TestStatisticsReturnsAllMetricsAcrossDays(t *testing.T) {
	fake := &statisticsFakeRepository{
		dashboardFakeRepository: newDashboardFakeRepository(),
		daily: []repository.DailyRecord{
			{Date: "2026-07-17", AlertCount: 3, SourceCount: 2, TargetCount: 1},
			{Date: "2026-07-18", AlertCount: 5, SourceCount: 3, TargetCount: 2},
		},
		severity: []repository.BucketRecord{{Key: "3", Count: 4}},
		rules:    []repository.RuleRecord{{SID: 2100010, Label: "web_attack", Count: 4}},
		sources:  []repository.SourceRecord{{SourceIP: "192.0.2.1", Location: "US", Count: 5}},
		threats:  []repository.BucketRecord{{Key: "web_attack", Count: 6}},
	}
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.Statistics(context.Background(), models.TrafficAnalyticsRequest{
		BeginTime: "2026-07-17 00:00:00", EndTime: "2026-07-18 12:00:00", Limit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.DailyStatistics) != 2 || result.DailyStatistics[1].AlertCount != 5 {
		t.Fatalf("daily statistics = %+v", result.DailyStatistics)
	}
	if len(result.SeverityDistribution) != 1 || result.SeverityDistribution[0].Key != "critical" || result.SeverityDistribution[0].Label != "严重" {
		t.Fatalf("severity distribution = %+v", result.SeverityDistribution)
	}
	if len(result.TopRules) != 1 || result.TopRules[0].MetricCode != "ruleHitCount" || result.TopRules[0].Label != "web_attack" {
		t.Fatalf("top rules = %+v", result.TopRules)
	}
	if len(result.TopSources) != 1 || len(result.ThreatDistribution) != 1 || len(result.MetricDefinitions) < 3 {
		t.Fatalf("statistics components = %+v", result)
	}
	if result.Source != "api_vulnerabilities" || result.Limit != 10 {
		t.Fatalf("statistics meta = %+v", result)
	}
}

func TestStatisticsReturnsNonNilEmptyCollections(t *testing.T) {
	fake := &statisticsFakeRepository{dashboardFakeRepository: newDashboardFakeRepository()}
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.Statistics(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.DailyStatistics == nil || result.SeverityDistribution == nil || result.TopRules == nil ||
		result.TopSources == nil || result.ThreatDistribution == nil || result.MetricDefinitions == nil {
		t.Fatalf("empty collections must be non-nil: %+v", result)
	}
	if len(result.DegradedItems) != 0 {
		t.Fatalf("empty data must not be degraded: %#v", result.DegradedItems)
	}
}

type statisticsFakeRepository struct {
	*dashboardFakeRepository
	daily    []repository.DailyRecord
	severity []repository.BucketRecord
	rules    []repository.RuleRecord
	sources  []repository.SourceRecord
	threats  []repository.BucketRecord
}

func (fake *statisticsFakeRepository) DailyStatistics(ctx context.Context, window repository.TimeWindow) ([]repository.DailyRecord, error) {
	if err := fake.begin(ctx, "dailyStatistics", window); err != nil {
		return nil, err
	}
	return append([]repository.DailyRecord(nil), fake.daily...), nil
}

func (fake *statisticsFakeRepository) SeverityDistribution(ctx context.Context, window repository.TimeWindow) ([]repository.BucketRecord, error) {
	if err := fake.begin(ctx, "severityDistribution", window); err != nil {
		return nil, err
	}
	return append([]repository.BucketRecord(nil), fake.severity...), nil
}

func (fake *statisticsFakeRepository) TopRules(ctx context.Context, window repository.TimeWindow, _ int) ([]repository.RuleRecord, error) {
	if err := fake.begin(ctx, "topRules", window); err != nil {
		return nil, err
	}
	return append([]repository.RuleRecord(nil), fake.rules...), nil
}

func (fake *statisticsFakeRepository) TopSources(ctx context.Context, window repository.TimeWindow, _ int) ([]repository.SourceRecord, error) {
	if err := fake.begin(ctx, "topSources", window); err != nil {
		return nil, err
	}
	return append([]repository.SourceRecord(nil), fake.sources...), nil
}

func (fake *statisticsFakeRepository) ThreatDistribution(ctx context.Context, window repository.TimeWindow) ([]repository.BucketRecord, error) {
	if err := fake.begin(ctx, "threatDistribution", window); err != nil {
		return nil, err
	}
	return append([]repository.BucketRecord(nil), fake.threats...), nil
}
