package analytics

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	repository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
)

func TestDashboardOverviewUsesOneWindowAndOneDataAsOf(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	fake := newDashboardFakeRepository()
	service := NewDashboardService(fake, DashboardOptions{Now: func() time.Time { return now }, Location: time.UTC})

	result, err := service.Overview(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.TodayAlertCount != 12 || result.ActiveSourceCount != 4 || result.ActiveRuleCount != 3 {
		t.Fatalf("overview KPIs = %+v", result)
	}
	if len(result.Trend) != 1 || len(result.TopSources) != 1 || len(result.LatestAlerts) != 1 {
		t.Fatalf("overview components = %+v", result)
	}
	if !result.DataAsOf.Equal(now) || result.BeginTime != "2026-07-17 12:00:00" || result.EndTime != "2026-07-18 12:00:00" {
		t.Fatalf("overview meta = %+v", result.TrafficAnalyticsMeta)
	}
	if result.Source != "api_vulnerabilities" {
		t.Fatalf("overview source = %q", result.Source)
	}
	windows := fake.recordedWindows()
	if len(windows) != 6 {
		t.Fatalf("repository windows = %d, want 6", len(windows))
	}
	for _, window := range windows {
		if !window.Begin.Equal(now.Add(-24*time.Hour)) || !window.End.Equal(now) {
			t.Fatalf("repository window = %+v", window)
		}
	}
}

func TestDashboardOverviewDegradesOneFailedComponent(t *testing.T) {
	fake := newDashboardFakeRepository()
	fake.failures["activeRuleCount"] = errors.New("rule count unavailable")
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.Overview(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.DegradedItems) != 1 || result.DegradedItems[0] != "activeRuleCount" {
		t.Fatalf("degraded items = %#v", result.DegradedItems)
	}
	if result.TodayAlertCount != 12 || len(result.Trend) != 1 {
		t.Fatalf("successful components were lost: %+v", result)
	}
}

func TestDashboardOverviewReturnsUnavailableWhenEveryCoreQueryFails(t *testing.T) {
	fake := newDashboardFakeRepository()
	for _, item := range []string{"todayAlertCount", "activeSourceCount", "activeRuleCount", "trend", "topSources", "latestAlerts"} {
		fake.failures[item] = errors.New("offline")
	}
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	_, err := service.Overview(context.Background(), models.TrafficAnalyticsRequest{})
	if !errors.Is(err, ErrServiceUnavailable) {
		t.Fatalf("Overview() error = %v", err)
	}
}

func TestDashboardOverviewTreatsEmptyDataAsSuccess(t *testing.T) {
	fake := newDashboardFakeRepository()
	fake.empty = true
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.Overview(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.DegradedItems == nil || len(result.DegradedItems) != 0 {
		t.Fatalf("empty data must not be degraded: %#v", result.DegradedItems)
	}
	if result.Trend == nil || result.TopSources == nil || result.LatestAlerts == nil {
		t.Fatalf("empty slices must be non-nil: %+v", result)
	}
}

func TestDashboardOverviewHonorsCancellationAndBoundsConcurrency(t *testing.T) {
	fake := newDashboardFakeRepository()
	fake.delay = 20 * time.Millisecond
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})
	if _, err := service.Overview(context.Background(), models.TrafficAnalyticsRequest{}); err != nil {
		t.Fatal(err)
	}
	if got := fake.maximumActive.Load(); got > 4 {
		t.Fatalf("maximum concurrent queries = %d, want <= 4", got)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := service.Overview(cancelled, models.TrafficAnalyticsRequest{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Overview() error = %v", err)
	}
}

func TestDashboardWorkbenchAndLatestDisposition(t *testing.T) {
	fake := newDashboardFakeRepository()
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	workbench, err := service.WorkbenchKPI(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil || workbench.TodayAlertTotal == nil || *workbench.TodayAlertTotal != 11 || len(workbench.DailyTrend) != 1 {
		t.Fatalf("WorkbenchKPI() = %+v, err=%v", workbench, err)
	}
	disposition, err := service.LatestDisposition(context.Background(), models.TrafficAnalyticsRequest{Limit: 5})
	if err != nil || len(disposition.Rows) != 1 || disposition.Rows[0].Status != "active" {
		t.Fatalf("LatestDisposition() = %+v, err=%v", disposition, err)
	}
	if !workbench.DataAsOf.Equal(disposition.DataAsOf) {
		t.Fatalf("dataAsOf differs: %v vs %v", workbench.DataAsOf, disposition.DataAsOf)
	}
	if workbench.Source != "workbench_data" || disposition.Source != "block_host" {
		t.Fatalf("sources = %q, %q", workbench.Source, disposition.Source)
	}
}

func fixedAnalyticsNow() time.Time {
	return time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
}

type dashboardFakeRepository struct {
	mu            sync.Mutex
	windows       []repository.TimeWindow
	failures      map[string]error
	empty         bool
	delay         time.Duration
	active        atomic.Int32
	maximumActive atomic.Int32
}

func newDashboardFakeRepository() *dashboardFakeRepository {
	return &dashboardFakeRepository{failures: map[string]error{}}
}

func (fake *dashboardFakeRepository) begin(ctx context.Context, item string, window repository.TimeWindow) error {
	fake.mu.Lock()
	fake.windows = append(fake.windows, window)
	fake.mu.Unlock()
	active := fake.active.Add(1)
	defer fake.active.Add(-1)
	for {
		maximum := fake.maximumActive.Load()
		if active <= maximum || fake.maximumActive.CompareAndSwap(maximum, active) {
			break
		}
	}
	if fake.delay > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(fake.delay):
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return fake.failures[item]
}

func (fake *dashboardFakeRepository) recordedWindows() []repository.TimeWindow {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	return append([]repository.TimeWindow(nil), fake.windows...)
}

func (fake *dashboardFakeRepository) CountAlerts(ctx context.Context, window repository.TimeWindow) (int64, error) {
	if err := fake.begin(ctx, "todayAlertCount", window); err != nil || fake.empty {
		return 0, err
	}
	return 12, nil
}

func (fake *dashboardFakeRepository) CountDistinctSources(ctx context.Context, window repository.TimeWindow) (int64, error) {
	if err := fake.begin(ctx, "activeSourceCount", window); err != nil || fake.empty {
		return 0, err
	}
	return 4, nil
}

func (fake *dashboardFakeRepository) CountDistinctRules(ctx context.Context, window repository.TimeWindow) (int64, error) {
	if err := fake.begin(ctx, "activeRuleCount", window); err != nil || fake.empty {
		return 0, err
	}
	return 3, nil
}

func (fake *dashboardFakeRepository) AlertTrend(ctx context.Context, window repository.TimeWindow, _ time.Duration) ([]repository.TrendRecord, error) {
	if err := fake.begin(ctx, "trend", window); err != nil || fake.empty {
		return []repository.TrendRecord{}, err
	}
	return []repository.TrendRecord{{BucketStart: window.Begin, AlertCount: 2, SourceCount: 1}}, nil
}

func (fake *dashboardFakeRepository) TopSources(ctx context.Context, window repository.TimeWindow, _ int) ([]repository.SourceRecord, error) {
	if err := fake.begin(ctx, "topSources", window); err != nil || fake.empty {
		return []repository.SourceRecord{}, err
	}
	return []repository.SourceRecord{{SourceIP: "192.0.2.1", Location: "CN", Count: 5}}, nil
}

func (fake *dashboardFakeRepository) LatestAlerts(ctx context.Context, window repository.TimeWindow, _ int) ([]repository.AlertRecord, error) {
	if err := fake.begin(ctx, "latestAlerts", window); err != nil || fake.empty {
		return []repository.AlertRecord{}, err
	}
	return []repository.AlertRecord{{ID: 1, OccurredAt: window.End, SourceIP: "192.0.2.1"}}, nil
}

func (fake *dashboardFakeRepository) WorkbenchKPI(ctx context.Context, window repository.TimeWindow) (*repository.WorkbenchRecord, error) {
	if err := fake.begin(ctx, "workbenchKpi", window); err != nil {
		return nil, err
	}
	total := int64(11)
	return &repository.WorkbenchRecord{TodayAlertTotal: &total, DailyTrend: []repository.WorkbenchPoint{{Date: "2026-07-18", Count: 11}}}, nil
}

func (fake *dashboardFakeRepository) LatestBlockRecords(ctx context.Context, window repository.TimeWindow, _ int) ([]repository.BlockRecord, error) {
	if err := fake.begin(ctx, "latestDisposition", window); err != nil {
		return nil, err
	}
	return []repository.BlockRecord{{ID: 1, SourceIPv4: 0xc0000201, Status: 1, StartedAt: window.End}}, nil
}

func (*dashboardFakeRepository) TopRules(context.Context, repository.TimeWindow, int) ([]repository.RuleRecord, error) {
	return []repository.RuleRecord{}, nil
}
func (*dashboardFakeRepository) SeverityDistribution(context.Context, repository.TimeWindow) ([]repository.BucketRecord, error) {
	return []repository.BucketRecord{}, nil
}
func (*dashboardFakeRepository) ThreatDistribution(context.Context, repository.TimeWindow) ([]repository.BucketRecord, error) {
	return []repository.BucketRecord{}, nil
}
func (*dashboardFakeRepository) DailyStatistics(context.Context, repository.TimeWindow) ([]repository.DailyRecord, error) {
	return []repository.DailyRecord{}, nil
}
func (*dashboardFakeRepository) TransactionsForLoginAnalysis(context.Context, repository.TimeWindow, int) ([]repository.TransactionRecord, error) {
	return []repository.TransactionRecord{}, nil
}
