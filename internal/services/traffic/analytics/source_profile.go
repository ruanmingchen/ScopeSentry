package analytics

import (
	"context"
	"fmt"
	"net/netip"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func (service *Service) SourceProfiles(ctx context.Context, request models.TrafficAnalyticsRequest) (*models.TrafficSourceProfiles, error) {
	window, dataAsOf, err := service.normalize(request)
	if err != nil {
		return nil, err
	}
	repositoryWindow := toRepositoryWindow(window)
	degraded := make([]string, 0)
	var total *int64
	count, countErr := service.repository.CountDistinctSources(ctx, repositoryWindow)
	if countErr == nil {
		total = &count
	} else {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		degraded = append(degraded, "sourceTotal")
	}

	records, err := service.repository.TopSources(ctx, repositoryWindow, window.Limit)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w", ErrServiceUnavailable)
	}
	rows := make([]models.TrafficSourceProfile, 0, len(records))
	for _, record := range records {
		location := strings.TrimSpace(record.Location)
		if location == "" {
			location = "unknown"
		}
		rows = append(rows, models.TrafficSourceProfile{
			SourceIP: record.SourceIP, Location: location, NetworkZone: sourceNetworkZone(record.SourceIP),
			AlertCount: record.Count, TopThreat: record.TopThreat,
		})
	}
	if service.linkSourceAssets(ctx, rows) {
		degraded = append(degraded, "assetLookup")
	}
	return &models.TrafficSourceProfiles{
		TrafficAnalyticsMeta: NewAnalyticsMeta(window, dataAsOf, "api_vulnerabilities", degraded),
		Rows:                 rows, Total: total, IsTopN: true, Limit: window.Limit,
	}, nil
}

func sourceNetworkZone(value string) string {
	address, err := netip.ParseAddr(strings.TrimSpace(value))
	if err != nil {
		return "unknown"
	}
	address = address.Unmap()
	if address.IsPrivate() || address.IsLoopback() || address.IsLinkLocalUnicast() {
		return "internal"
	}
	return "external"
}
