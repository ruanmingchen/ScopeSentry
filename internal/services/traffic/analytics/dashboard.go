package analytics

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"sort"
	"sync"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	repository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
)

const dashboardConcurrencyLimit = 4

var (
	ErrInvalidArgument    = errors.New("invalid traffic analytics request")
	ErrServiceUnavailable = errors.New("traffic analytics data source unavailable")
)

type DashboardService interface {
	Overview(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficOverview, error)
	SourceProfiles(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficSourceProfiles, error)
	LoginAnalysis(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficLoginAnalysis, error)
	WorkbenchKPI(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficWorkbenchKPI, error)
	LatestDisposition(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficLatestDisposition, error)
	Statistics(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficStatisticsReport, error)
}

type DashboardOptions struct {
	Now      func() time.Time
	Location *time.Location
}

type Service struct {
	repository repository.Repository
	now        func() time.Time
	location   *time.Location
}

func NewDashboardService(dataRepository repository.Repository, options DashboardOptions) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Location == nil {
		options.Location = time.Local
	}
	return &Service{repository: dataRepository, now: options.Now, location: options.Location}
}

func (service *Service) Overview(ctx context.Context, request models.TrafficAnalyticsRequest) (*models.TrafficOverview, error) {
	window, dataAsOf, err := service.normalize(request)
	if err != nil {
		return nil, err
	}
	repositoryWindow := toRepositoryWindow(window)
	result := &models.TrafficOverview{
		Trend:        []models.TrafficTrendPoint{},
		TopSources:   []models.TrafficSourceSummary{},
		LatestAlerts: []models.TrafficLatestAlert{},
	}

	jobs := []dashboardJob{
		{name: "todayAlertCount", run: func() error {
			value, queryErr := service.repository.CountAlerts(ctx, repositoryWindow)
			result.TodayAlertCount = value
			return queryErr
		}},
		{name: "activeSourceCount", run: func() error {
			value, queryErr := service.repository.CountDistinctSources(ctx, repositoryWindow)
			result.ActiveSourceCount = value
			return queryErr
		}},
		{name: "activeRuleCount", run: func() error {
			value, queryErr := service.repository.CountDistinctRules(ctx, repositoryWindow)
			result.ActiveRuleCount = value
			return queryErr
		}},
		{name: "trend", run: func() error {
			records, queryErr := service.repository.AlertTrend(ctx, repositoryWindow, ResolveBucket(window))
			if queryErr == nil {
				result.Trend = mapTrend(records)
			}
			return queryErr
		}},
		{name: "topSources", run: func() error {
			records, queryErr := service.repository.TopSources(ctx, repositoryWindow, window.Limit)
			if queryErr == nil {
				result.TopSources = mapSourceSummaries(records)
			}
			return queryErr
		}},
		{name: "latestAlerts", run: func() error {
			records, queryErr := service.repository.LatestAlerts(ctx, repositoryWindow, window.Limit)
			if queryErr == nil {
				result.LatestAlerts = mapLatestAlerts(records)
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

func (service *Service) WorkbenchKPI(ctx context.Context, request models.TrafficAnalyticsRequest) (*models.TrafficWorkbenchKPI, error) {
	window, dataAsOf, err := service.normalize(request)
	if err != nil {
		return nil, err
	}
	record, err := service.repository.WorkbenchKPI(ctx, toRepositoryWindow(window))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w", ErrServiceUnavailable)
	}
	result := &models.TrafficWorkbenchKPI{
		TrafficAnalyticsMeta: NewAnalyticsMeta(window, dataAsOf, "workbench_data", nil),
		TodayAlertTotal:      record.TodayAlertTotal,
		DailyTrend:           make([]models.TrafficWorkbenchPoint, 0, len(record.DailyTrend)),
	}
	for _, point := range record.DailyTrend {
		result.DailyTrend = append(result.DailyTrend, models.TrafficWorkbenchPoint{Date: point.Date, Count: point.Count})
	}
	return result, nil
}

func (service *Service) LatestDisposition(ctx context.Context, request models.TrafficAnalyticsRequest) (*models.TrafficLatestDisposition, error) {
	window, dataAsOf, err := service.normalize(request)
	if err != nil {
		return nil, err
	}
	records, err := service.repository.LatestBlockRecords(ctx, toRepositoryWindow(window), window.Limit)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w", ErrServiceUnavailable)
	}
	rows := make([]models.TrafficDispositionItem, 0, len(records))
	for _, record := range records {
		status := "unblocked"
		if record.Status == 1 {
			status = "active"
		}
		rows = append(rows, models.TrafficDispositionItem{
			ID: record.ID, SourceIP: ipv4Text(record.SourceIPv4), Location: record.Location,
			PolicyName: record.PolicyName, StartedAt: record.StartedAt, EndsAt: record.EndsAt,
			AlertID: record.AlertID, Status: status,
		})
	}
	return &models.TrafficLatestDisposition{
		TrafficAnalyticsMeta: NewAnalyticsMeta(window, dataAsOf, "block_host", nil),
		Rows:                 rows, Total: len(rows),
	}, nil
}

func (service *Service) normalize(request models.TrafficAnalyticsRequest) (TimeWindow, time.Time, error) {
	dataAsOf := service.now().In(service.location)
	window, err := NormalizeAnalyticsWindow(request, dataAsOf, service.location)
	if err != nil {
		return TimeWindow{}, time.Time{}, fmt.Errorf("%w: %v", ErrInvalidArgument, err)
	}
	return window, dataAsOf, nil
}

type dashboardJob struct {
	name string
	run  func() error
}

func runDashboardJobs(ctx context.Context, jobs []dashboardJob) ([]string, int) {
	semaphore := make(chan struct{}, dashboardConcurrencyLimit)
	var waitGroup sync.WaitGroup
	var mutex sync.Mutex
	degraded := make([]string, 0)
	succeeded := 0
	for _, job := range jobs {
		job := job
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				mutex.Lock()
				degraded = append(degraded, job.name)
				mutex.Unlock()
				return
			}
			err := job.run()
			mutex.Lock()
			defer mutex.Unlock()
			if err != nil {
				degraded = append(degraded, job.name)
				return
			}
			succeeded++
		}()
	}
	waitGroup.Wait()
	sort.Strings(degraded)
	return degraded, succeeded
}

func toRepositoryWindow(window TimeWindow) repository.TimeWindow {
	return repository.TimeWindow{Begin: window.Begin, End: window.End}
}

func mapTrend(records []repository.TrendRecord) []models.TrafficTrendPoint {
	items := make([]models.TrafficTrendPoint, 0, len(records))
	for _, record := range records {
		items = append(items, models.TrafficTrendPoint{BucketStart: record.BucketStart, AlertCount: record.AlertCount, SourceCount: record.SourceCount})
	}
	return items
}

func mapSourceSummaries(records []repository.SourceRecord) []models.TrafficSourceSummary {
	items := make([]models.TrafficSourceSummary, 0, len(records))
	for _, record := range records {
		items = append(items, models.TrafficSourceSummary{SourceIP: record.SourceIP, Location: record.Location, Count: record.Count, TopThreat: record.TopThreat})
	}
	return items
}

func mapLatestAlerts(records []repository.AlertRecord) []models.TrafficLatestAlert {
	items := make([]models.TrafficLatestAlert, 0, len(records))
	for _, record := range records {
		items = append(items, models.TrafficLatestAlert{
			ID: record.ID, OccurredAt: record.OccurredAt, Severity: analyticsSeverity(record.Severity), ThreatType: record.ThreatType,
			SourceIP: record.SourceIP, DestinationIP: record.DestinationIP, DestinationPort: record.DestinationPort,
			SID: record.SID, FlowID: record.FlowID, TransactionID: record.TransactionID,
		})
	}
	return items
}

func analyticsSeverity(value int) string {
	switch value {
	case 3:
		return "critical"
	case 2:
		return "high"
	case 1:
		return "medium"
	default:
		return "low"
	}
}

func ipv4Text(value uint32) string {
	if value == 0 {
		return ""
	}
	var bytes [4]byte
	binary.BigEndian.PutUint32(bytes[:], value)
	return netip.AddrFrom4(bytes).String()
}
