package analytics

import (
	"context"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	iprepository "github.com/Autumn-27/ScopeSentry/internal/repositories/assets/ip"
	"go.mongodb.org/mongo-driver/bson"
)

type AssetLookup interface {
	FindIPAssets(context.Context, []string) (map[string]models.IPAsset, error)
}

type MongoAssetLookup struct {
	repository iprepository.Repository
}

func NewAssetLookup(repository iprepository.Repository) *MongoAssetLookup {
	return &MongoAssetLookup{repository: repository}
}

func (lookup *MongoAssetLookup) FindIPAssets(ctx context.Context, ips []string) (map[string]models.IPAsset, error) {
	unique := uniqueIPs(ips)
	if len(unique) == 0 {
		return map[string]models.IPAsset{}, nil
	}
	assets, err := lookup.repository.Find(ctx, bson.M{"ip": bson.M{"$in": unique}}, nil)
	if err != nil {
		return nil, err
	}
	byIP := make(map[string]models.IPAsset, len(assets))
	for _, asset := range assets {
		if ip := strings.TrimSpace(asset.IP); ip != "" {
			byIP[ip] = asset
		}
	}
	return byIP, nil
}

func uniqueIPs(ips []string) []string {
	seen := make(map[string]struct{}, len(ips))
	unique := make([]string, 0, len(ips))
	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		if ip == "" {
			continue
		}
		if _, exists := seen[ip]; exists {
			continue
		}
		seen[ip] = struct{}{}
		unique = append(unique, ip)
	}
	return unique
}
