package analytics

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	iprepository "github.com/Autumn-27/ScopeSentry/internal/repositories/assets/ip"
	analyticsrepository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestAssetLinkMatchesExactIPv4AndIPv6WithOneDeduplicatedLookup(t *testing.T) {
	ipv4ID := primitive.NewObjectID()
	ipv6ID := primitive.NewObjectID()
	dataRepository := &sourceProfileFakeRepository{
		dashboardFakeRepository: newDashboardFakeRepository(),
		records: []analyticsrepository.SourceRecord{
			{SourceIP: "192.0.2.1", Count: 3},
			{SourceIP: "2001:db8::1", Count: 2},
			{SourceIP: "192.0.2.1", Count: 1},
			{SourceIP: "198.51.100.9", Count: 1},
		},
	}
	lookup := &assetLookupFake{assets: map[string]models.IPAsset{
		"192.0.2.1":   {ID: ipv4ID, IP: "192.0.2.1"},
		"2001:db8::1": {ID: ipv6ID, IP: "2001:db8::1"},
	}}
	service := NewDashboardService(dataRepository, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC, AssetLookup: lookup})

	result, err := service.SourceProfiles(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if lookup.calls != 1 || !reflect.DeepEqual(lookup.ips, []string{"192.0.2.1", "2001:db8::1", "198.51.100.9"}) {
		t.Fatalf("asset lookup calls=%d ips=%#v", lookup.calls, lookup.ips)
	}
	if !result.Rows[0].AssetMatched || result.Rows[0].AssetRef != ipv4ID.Hex() ||
		!result.Rows[1].AssetMatched || result.Rows[1].AssetRef != ipv6ID.Hex() {
		t.Fatalf("matched rows = %+v", result.Rows)
	}
	if !result.Rows[2].AssetMatched || result.Rows[3].AssetMatched {
		t.Fatalf("duplicate/unmatched rows = %+v", result.Rows)
	}
}

func TestAssetLinkDegradesWhenMongoLookupFails(t *testing.T) {
	dataRepository := &sourceProfileFakeRepository{
		dashboardFakeRepository: newDashboardFakeRepository(),
		records:                 []analyticsrepository.SourceRecord{{SourceIP: "192.0.2.1", Count: 1}},
	}
	lookup := &assetLookupFake{err: errors.New("mongo unavailable")}
	service := NewDashboardService(dataRepository, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC, AssetLookup: lookup})

	result, err := service.SourceProfiles(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Rows[0].AssetMatched || len(result.DegradedItems) != 1 || result.DegradedItems[0] != "assetLookup" {
		t.Fatalf("degraded asset link = %+v", result)
	}
}

func TestMongoAssetLookupUsesOneExactInQuery(t *testing.T) {
	repository := &ipRepositoryFake{assets: []models.IPAsset{{IP: "192.0.2.1"}, {IP: "2001:db8::1"}}}
	lookup := NewAssetLookup(repository)

	assets, err := lookup.FindIPAssets(context.Background(), []string{"192.0.2.1", "2001:db8::1", "192.0.2.1"})
	if err != nil {
		t.Fatal(err)
	}
	want := bson.M{"ip": bson.M{"$in": []string{"192.0.2.1", "2001:db8::1"}}}
	if repository.findCalls != 1 || !reflect.DeepEqual(repository.filter, want) || len(assets) != 2 {
		t.Fatalf("find calls=%d filter=%#v assets=%#v", repository.findCalls, repository.filter, assets)
	}
}

type assetLookupFake struct {
	assets map[string]models.IPAsset
	err    error
	calls  int
	ips    []string
}

func (fake *assetLookupFake) FindIPAssets(_ context.Context, ips []string) (map[string]models.IPAsset, error) {
	fake.calls++
	fake.ips = append([]string(nil), ips...)
	return fake.assets, fake.err
}

type ipRepositoryFake struct {
	assets    []models.IPAsset
	filter    bson.M
	findCalls int
}

var _ iprepository.Repository = (*ipRepositoryFake)(nil)

func (*ipRepositoryFake) Count(context.Context, bson.M) (int64, error) { return 0, nil }

func (fake *ipRepositoryFake) Find(_ context.Context, filter bson.M, _ *options.FindOptions) ([]models.IPAsset, error) {
	fake.findCalls++
	fake.filter = filter
	return append([]models.IPAsset(nil), fake.assets...), nil
}

func (*ipRepositoryFake) FindWithAggregation(context.Context, mongo.Pipeline) ([]models.IPAsset, error) {
	return nil, nil
}

func (*ipRepositoryFake) CountWithAggregation(context.Context, mongo.Pipeline) (int64, error) {
	return 0, nil
}
