package analytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	repository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
)

func TestSourceProfilesReturnExplicitTotalAndTopNMetadata(t *testing.T) {
	fake := &sourceProfileFakeRepository{
		dashboardFakeRepository: newDashboardFakeRepository(),
		records: []repository.SourceRecord{
			{SourceIP: "10.0.0.8", Location: "", Count: 7, TopThreat: "credential_attack"},
			{SourceIP: "198.51.100.8", Location: "US", Count: 3, TopThreat: "web_attack"},
		},
	}
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.SourceProfiles(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Total == nil || *result.Total != 4 || !result.IsTopN || result.Limit != 20 {
		t.Fatalf("source profile metadata = %+v", result)
	}
	if len(result.Rows) != 2 || result.Rows[0].NetworkZone != "internal" || result.Rows[1].NetworkZone != "external" {
		t.Fatalf("source profile rows = %+v", result.Rows)
	}
	if result.Rows[0].Location != "unknown" || result.Source != "api_vulnerabilities" {
		t.Fatalf("source profile semantics = %+v", result)
	}
}

func TestSourceProfilesDegradeCountWithoutInventingTotal(t *testing.T) {
	fake := &sourceProfileFakeRepository{
		dashboardFakeRepository: newDashboardFakeRepository(),
		records:                 []repository.SourceRecord{},
	}
	fake.failures["activeSourceCount"] = errors.New("count unavailable")
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.SourceProfiles(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != nil || len(result.DegradedItems) != 1 || result.DegradedItems[0] != "sourceTotal" {
		t.Fatalf("degraded source profile = %+v", result)
	}
}

type sourceProfileFakeRepository struct {
	*dashboardFakeRepository
	records []repository.SourceRecord
}

func (fake *sourceProfileFakeRepository) TopSources(ctx context.Context, window repository.TimeWindow, _ int) ([]repository.SourceRecord, error) {
	if err := fake.begin(ctx, "topSources", window); err != nil {
		return nil, err
	}
	return append([]repository.SourceRecord(nil), fake.records...), nil
}
