package analytics

import (
	"fmt"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

const (
	analyticsTimeLayout = "2006-01-02 15:04:05"
	defaultTopN         = 20
	maximumTopN         = 50
	analyticsSource     = "api_vulnerabilities,network_flow,network_flow_tx,workbench_data,block_host"
)

// TimeWindow is the normalized query boundary shared by every analytics component.
type TimeWindow struct {
	Begin time.Time
	End   time.Time
	Limit int
}

// NormalizeAnalyticsWindow applies the common 24-hour default and seven-day cap.
func NormalizeAnalyticsWindow(request models.TrafficAnalyticsRequest, now time.Time, location *time.Location) (TimeWindow, error) {
	if location == nil {
		location = time.Local
	}
	now = now.In(location)

	end, err := parseAnalyticsTime(request.EndTime, now, location)
	if err != nil {
		return TimeWindow{}, fmt.Errorf("endTime: %w", err)
	}
	begin, err := parseAnalyticsTime(request.BeginTime, end.Add(-24*time.Hour), location)
	if err != nil {
		return TimeWindow{}, fmt.Errorf("beginTime: %w", err)
	}
	if begin.After(end) {
		return TimeWindow{}, fmt.Errorf("beginTime must not be after endTime")
	}
	if earliest := end.AddDate(0, 0, -7); begin.Before(earliest) {
		begin = earliest
	}

	limit := request.Limit
	if limit < 1 {
		limit = defaultTopN
	} else if limit > maximumTopN {
		limit = maximumTopN
	}
	return TimeWindow{Begin: begin, End: end, Limit: limit}, nil
}

// ResolveBucket returns the fixed product bucket width for a normalized window.
func ResolveBucket(window TimeWindow) time.Duration {
	duration := window.End.Sub(window.Begin)
	if duration <= 6*time.Hour {
		return 5 * time.Minute
	}
	if duration <= 24*time.Hour {
		return 15 * time.Minute
	}
	return time.Hour
}

// NewAnalyticsMeta preserves one normalized window across a complete response.
func NewAnalyticsMeta(window TimeWindow, dataAsOf time.Time, degradedItems []string) models.TrafficAnalyticsMeta {
	if degradedItems == nil {
		degradedItems = []string{}
	}
	return models.TrafficAnalyticsMeta{
		BeginTime:     window.Begin.Format(analyticsTimeLayout),
		EndTime:       window.End.Format(analyticsTimeLayout),
		DataAsOf:      dataAsOf,
		Source:        analyticsSource,
		DegradedItems: degradedItems,
	}
}

func parseAnalyticsTime(value string, fallback time.Time, location *time.Location) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseInLocation(analyticsTimeLayout, value, location)
	if err != nil {
		return time.Time{}, fmt.Errorf("must use %s", analyticsTimeLayout)
	}
	return parsed, nil
}
