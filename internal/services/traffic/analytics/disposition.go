package analytics

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/netip"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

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

func ipv4Text(value uint32) string {
	if value == 0 {
		return ""
	}
	var bytes [4]byte
	binary.BigEndian.PutUint32(bytes[:], value)
	return netip.AddrFrom4(bytes).String()
}
