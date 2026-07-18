package analytics

import (
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func TestWindowDefaultsToLast24HoursAndTop20(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, 7, 18, 15, 4, 5, 0, location)

	window, err := NormalizeAnalyticsWindow(models.TrafficAnalyticsRequest{}, now, location)
	if err != nil {
		t.Fatalf("NormalizeAnalyticsWindow() error = %v", err)
	}
	if want := now.Add(-24 * time.Hour); !window.Begin.Equal(want) {
		t.Fatalf("Begin = %v, want %v", window.Begin, want)
	}
	if !window.End.Equal(now) {
		t.Fatalf("End = %v, want %v", window.End, now)
	}
	if window.Limit != 20 {
		t.Fatalf("Limit = %d, want 20", window.Limit)
	}
	if got := ResolveBucket(window); got != 15*time.Minute {
		t.Fatalf("ResolveBucket() = %v, want 15m", got)
	}
}

func TestWindowClampsToSevenDaysAndTop50(t *testing.T) {
	location := time.UTC
	now := time.Date(2026, 7, 18, 15, 0, 0, 0, location)
	request := models.TrafficAnalyticsRequest{
		BeginTime: "2026-07-01 00:00:00",
		EndTime:   "2026-07-18 12:00:00",
		Limit:     999,
	}

	window, err := NormalizeAnalyticsWindow(request, now, location)
	if err != nil {
		t.Fatalf("NormalizeAnalyticsWindow() error = %v", err)
	}
	wantEnd := time.Date(2026, 7, 18, 12, 0, 0, 0, location)
	if !window.End.Equal(wantEnd) {
		t.Fatalf("End = %v, want %v", window.End, wantEnd)
	}
	if want := wantEnd.AddDate(0, 0, -7); !window.Begin.Equal(want) {
		t.Fatalf("Begin = %v, want %v", window.Begin, want)
	}
	if window.Limit != 50 {
		t.Fatalf("Limit = %d, want 50", window.Limit)
	}
	if got := ResolveBucket(window); got != time.Hour {
		t.Fatalf("ResolveBucket() = %v, want 1h", got)
	}
}

func TestWindowResolvesFiveMinuteBucketAtSixHours(t *testing.T) {
	end := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	window := TimeWindow{Begin: end.Add(-6 * time.Hour), End: end}
	if got := ResolveBucket(window); got != 5*time.Minute {
		t.Fatalf("ResolveBucket() = %v, want 5m", got)
	}
}

func TestWindowRejectsInvalidOrReversedTimes(t *testing.T) {
	tests := []models.TrafficAnalyticsRequest{
		{BeginTime: "bad"},
		{BeginTime: "2026-07-18 13:00:00", EndTime: "2026-07-18 12:00:00"},
	}
	for _, request := range tests {
		if _, err := NormalizeAnalyticsWindow(request, time.Now(), time.UTC); err == nil {
			t.Fatalf("NormalizeAnalyticsWindow(%+v) error = nil", request)
		}
	}
}

func TestWindowMetaReusesNormalizedBounds(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	window := TimeWindow{
		Begin: time.Date(2026, 7, 17, 10, 0, 0, 0, location),
		End:   time.Date(2026, 7, 18, 10, 0, 0, 0, location),
	}
	dataAsOf := time.Date(2026, 7, 18, 10, 0, 1, 0, location)
	meta := NewAnalyticsMeta(window, dataAsOf, []string{"trend"})

	if meta.BeginTime != "2026-07-17 10:00:00" || meta.EndTime != "2026-07-18 10:00:00" {
		t.Fatalf("meta window = %s..%s", meta.BeginTime, meta.EndTime)
	}
	if !meta.DataAsOf.Equal(dataAsOf) {
		t.Fatalf("DataAsOf = %v, want %v", meta.DataAsOf, dataAsOf)
	}
	if meta.Source != "api_vulnerabilities,network_flow,network_flow_tx,workbench_data,block_host" {
		t.Fatalf("Source = %q", meta.Source)
	}
	if len(meta.DegradedItems) != 1 || meta.DegradedItems[0] != "trend" {
		t.Fatalf("DegradedItems = %#v", meta.DegradedItems)
	}
}
