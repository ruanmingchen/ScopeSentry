package analytics

import (
	"context"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func (service *Service) linkSourceAssets(ctx context.Context, rows []models.TrafficSourceProfile) bool {
	if service.assetLookup == nil || len(rows) == 0 {
		return false
	}
	ips := make([]string, 0, len(rows))
	for _, row := range rows {
		ips = append(ips, row.SourceIP)
	}
	assets, err := service.assetLookup.FindIPAssets(ctx, uniqueIPs(ips))
	if err != nil {
		return true
	}
	for index := range rows {
		asset, exists := assets[rows[index].SourceIP]
		if !exists {
			continue
		}
		rows[index].AssetMatched = true
		if !asset.ID.IsZero() {
			rows[index].AssetRef = asset.ID.Hex()
		}
	}
	return false
}
