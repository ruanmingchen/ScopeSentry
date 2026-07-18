package analytics

import (
	"context"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	repository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
)

func TestDispositionMapsActiveAndUnblockedHistory(t *testing.T) {
	fake := &dispositionFakeRepository{
		dashboardFakeRepository: newDashboardFakeRepository(),
		records: []repository.BlockRecord{
			{ID: 1, SourceIPv4: 0xc0000201, Status: 1},
			{ID: 2, SourceIPv4: 0xc0000202, Status: 0},
		},
	}
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.LatestDisposition(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 2 || result.Rows[0].Status != "active" || result.Rows[1].Status != "unblocked" {
		t.Fatalf("disposition rows = %+v", result.Rows)
	}
	if result.Rows[0].SourceIP != "192.0.2.1" || result.Source != "block_host" {
		t.Fatalf("disposition mapping = %+v", result)
	}
}

type dispositionFakeRepository struct {
	*dashboardFakeRepository
	records []repository.BlockRecord
}

func (fake *dispositionFakeRepository) LatestBlockRecords(ctx context.Context, window repository.TimeWindow, _ int) ([]repository.BlockRecord, error) {
	if err := fake.begin(ctx, "latestDisposition", window); err != nil {
		return nil, err
	}
	return append([]repository.BlockRecord(nil), fake.records...), nil
}
