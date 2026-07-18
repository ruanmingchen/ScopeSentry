package whitelist

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	whitelistrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/whitelist"
)

func TestServiceMatchesIPAcrossExactCIDRAndRangeTargets(t *testing.T) {
	repository := &fakeRepository{overlapRows: []whitelistrepo.Record{
		{ID: 1, Value: "192.0.2.10", ThreatType: "ip", ThreatTypeSub: "src", WhiteType: 2},
		{ID: 2, Value: "198.51.100.0/24", ThreatType: "ip", ThreatTypeSub: "both", WhiteType: 3},
		{ID: 3, Value: "203.0.113.10-203.0.113.20", ThreatType: "ip", ThreatTypeSub: "both", WhiteType: 3},
	}}
	service := NewService(repository, nil)

	for _, value := range []string{"192.0.2.10", "198.51.100.99", "203.0.113.15"} {
		matched, err := service.MatchesIP(
			context.Background(), netip.MustParseAddr(value),
			models.WhitelistInternalAssetIP, models.WhitelistMonitoredIPRange,
		)
		if err != nil || !matched {
			t.Fatalf("MatchesIP(%s) = %v, %v", value, matched, err)
		}
	}
}

func TestServiceMatchesIPReturnsFalseOutsideProtectedTargets(t *testing.T) {
	repository := &fakeRepository{overlapRows: []whitelistrepo.Record{
		{ID: 2, Value: "198.51.100.0/24", ThreatType: "ip", ThreatTypeSub: "both", WhiteType: 3},
	}}
	service := NewService(repository, nil)
	matched, err := service.MatchesIP(
		context.Background(), netip.MustParseAddr("192.0.2.1"),
		models.WhitelistInternalAssetIP, models.WhitelistMonitoredIPRange,
	)
	if err != nil || matched {
		t.Fatalf("MatchesIP = %v, %v", matched, err)
	}
}

func TestServiceSearchMapsProductPage(t *testing.T) {
	repository := &fakeRepository{
		searchRows:  []whitelistrepo.Record{{ID: 1, Value: "example.com", ThreatType: "domain", ThreatTypeSub: "yes", WhiteType: 1}},
		searchTotal: 1,
	}
	service := NewService(repository, nil)

	page, err := service.Search(context.Background(), models.WhitelistQuery{Page: 1, PageSize: 20})
	if err != nil || page.Total != 1 || len(page.Rows) != 1 || !page.Rows[0].DomainWildcard {
		t.Fatalf("page = %#v, err = %v", page, err)
	}
}

func TestServiceCreateNormalizesChecksOverlapAndSubmitsPublish(t *testing.T) {
	repository := &fakeRepository{createdID: 22}
	store := &memoryStore{}
	service := NewService(repository, store)
	request := writeRequest("request-1", "key-1", " 192.0.2.99/24 ")

	result, err := service.Create(context.Background(), "operator", request)
	if err != nil {
		t.Fatal(err)
	}
	if result.Record == nil || result.Record.ID != 22 || result.Record.Target != "192.0.2.0/24" ||
		result.PublishStatus != models.ApplySubmitted || result.RequestID != "request-1" {
		t.Fatalf("result = %#v", result)
	}
	if repository.overlapTarget.WhiteType != 1 || repository.overlapTarget.ThreatType != "ip" ||
		repository.publishTypes[0] != whitelistrepo.PublishAuditStrategyWhiteIssued || repository.auditCalls != 1 {
		t.Fatalf("repository = %#v", repository)
	}
	if store.lastKey != "traffic:whitelist:idempotency:key-1" || store.lastTTL != 86400 {
		t.Fatalf("key=%q ttl=%d", store.lastKey, store.lastTTL)
	}
}

func TestServiceCreateRejectsDuplicate(t *testing.T) {
	repository := &fakeRepository{overlapRows: []whitelistrepo.Record{{
		ID: 1, Value: "192.0.2.1", ThreatType: "ip", ThreatTypeSub: "dst", WhiteType: 1,
	}}}
	service := NewService(repository, &memoryStore{})

	_, err := service.Create(context.Background(), "operator", writeRequest("request-1", "key-1", "192.0.2.1"))
	if !errors.Is(err, ErrDuplicateWhitelist) || repository.createCalls != 0 {
		t.Fatalf("error = %v, createCalls = %d", err, repository.createCalls)
	}
}

func TestServiceCreateRejectsOverlappingIP(t *testing.T) {
	repository := &fakeRepository{overlapRows: []whitelistrepo.Record{{
		ID: 1, Value: "192.0.2.0/24", ThreatType: "ip", ThreatTypeSub: "dst", WhiteType: 1,
	}}}
	service := NewService(repository, &memoryStore{})

	_, err := service.Create(context.Background(), "operator", writeRequest("request-1", "key-1", "192.0.2.64/26"))
	if !errors.Is(err, ErrWhitelistOverlap) || repository.createCalls != 0 {
		t.Fatalf("error = %v, createCalls = %d", err, repository.createCalls)
	}
}

func TestServiceUpdateExcludesSelf(t *testing.T) {
	repository := &fakeRepository{
		findRecord:  &whitelistrepo.Record{ID: 7, Value: "192.0.2.1", ThreatType: "ip", ThreatTypeSub: "dst", WhiteType: 1},
		overlapRows: []whitelistrepo.Record{{ID: 7, Value: "192.0.2.0/24", ThreatType: "ip", ThreatTypeSub: "dst", WhiteType: 1}},
	}
	service := NewService(repository, &memoryStore{})

	result, err := service.Update(context.Background(), "operator", 7, writeRequest("request-1", "key-1", "192.0.2.64/26"))
	if err != nil || result.Record == nil || repository.excludeID == nil || *repository.excludeID != 7 || repository.updateCalls != 1 {
		t.Fatalf("result=%#v repository=%#v err=%v", result, repository, err)
	}
}

func TestServiceDeleteReturnsNotFound(t *testing.T) {
	repository := &fakeRepository{findErr: whitelistrepo.ErrNotFound}
	service := NewService(repository, &memoryStore{})

	_, err := service.Delete(context.Background(), "operator", 88, models.ControlRequestMeta{RequestID: "request-1", IdempotencyKey: "key-1"})
	if !errors.Is(err, ErrWhitelistNotFound) || repository.deleteCalls != 0 {
		t.Fatalf("error = %v, deleteCalls = %d", err, repository.deleteCalls)
	}
}

func TestServicePublishFailureDoesNotReportSubmitted(t *testing.T) {
	repository := &fakeRepository{createdID: 2, publishErr: errors.New("publish unavailable")}
	service := NewService(repository, &memoryStore{})

	result, err := service.Create(context.Background(), "operator", writeRequest("request-1", "key-1", "192.0.2.1"))
	if !errors.Is(err, ErrWhitelistPublishUnavailable) || result.PublishStatus == models.ApplySubmitted {
		t.Fatalf("result=%#v error=%v", result, err)
	}
}

func TestServiceAuditFailureDoesNotReportSubmitted(t *testing.T) {
	repository := &fakeRepository{createdID: 2, auditErr: errors.New("audit unavailable")}
	service := NewService(repository, &memoryStore{})

	result, err := service.Create(context.Background(), "operator", writeRequest("request-1", "key-1", "192.0.2.1"))
	if !errors.Is(err, ErrWhitelistAuditUnavailable) || result.PublishStatus == models.ApplySubmitted {
		t.Fatalf("result=%#v error=%v", result, err)
	}
}

func TestServiceDuplicateIdempotencyKeyReplaysOriginalResult(t *testing.T) {
	repository := &fakeRepository{createdID: 2}
	service := NewService(repository, &memoryStore{})
	request := writeRequest("request-1", "key-1", "192.0.2.1")
	first, err := service.Create(context.Background(), "operator", request)
	if err != nil {
		t.Fatal(err)
	}
	request.RequestID = "request-2"
	second, err := service.Create(context.Background(), "operator", request)
	if err != nil {
		t.Fatal(err)
	}
	if second.RequestID != first.RequestID || repository.createCalls != 1 {
		t.Fatalf("first=%#v second=%#v createCalls=%d", first, second, repository.createCalls)
	}
}

func TestServiceDuplicateKeyWithDifferentActionConflicts(t *testing.T) {
	repository := &fakeRepository{createdID: 2}
	service := NewService(repository, &memoryStore{})
	_, err := service.Create(context.Background(), "operator", writeRequest("request-1", "key-1", "192.0.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.Create(context.Background(), "operator", writeRequest("request-2", "key-1", "192.0.2.2"))
	if !errors.Is(err, models.ErrIdempotencyConflict) {
		t.Fatalf("error = %v, want ErrIdempotencyConflict", err)
	}
}

func writeRequest(requestID, key, target string) models.TrafficWhitelistWriteRequest {
	return models.TrafficWhitelistWriteRequest{
		ControlRequestMeta: models.ControlRequestMeta{RequestID: requestID, IdempotencyKey: key},
		Category:           models.WhitelistTargetIntelligence, Direction: models.DirectionDestination,
		TargetType: models.WhitelistTargetIP, Target: target,
	}
}

type fakeRepository struct {
	searchRows  []whitelistrepo.Record
	searchTotal int64
	searchErr   error
	findRecord  *whitelistrepo.Record
	findErr     error
	overlapRows []whitelistrepo.Record
	overlapErr  error
	createdID   uint64
	createErr   error
	updateErr   error
	deleteErr   error
	publishErr  error
	auditErr    error

	overlapTarget whitelistrepo.NormalizedTarget
	excludeID     *uint64
	createCalls   int
	updateCalls   int
	deleteCalls   int
	publishTypes  []string
	auditCalls    int
}

func (repository *fakeRepository) Search(context.Context, models.WhitelistQuery) ([]whitelistrepo.Record, int64, error) {
	return repository.searchRows, repository.searchTotal, repository.searchErr
}
func (repository *fakeRepository) FindByID(_ context.Context, id uint64) (*whitelistrepo.Record, error) {
	if repository.findErr != nil {
		return nil, repository.findErr
	}
	if repository.findRecord != nil {
		copy := *repository.findRecord
		return &copy, nil
	}
	return &whitelistrepo.Record{ID: id, Value: "192.0.2.0/24", UserName: "operator", ThreatType: "ip", ThreatTypeSub: "dst", WhiteType: 1}, nil
}
func (repository *fakeRepository) FindOverlaps(_ context.Context, target whitelistrepo.NormalizedTarget, excludeID *uint64) ([]whitelistrepo.Record, error) {
	repository.overlapTarget = target
	if excludeID != nil {
		copy := *excludeID
		repository.excludeID = &copy
	}
	return repository.overlapRows, repository.overlapErr
}
func (repository *fakeRepository) Create(context.Context, whitelistrepo.Record) (uint64, error) {
	repository.createCalls++
	return repository.createdID, repository.createErr
}
func (repository *fakeRepository) Update(context.Context, uint64, whitelistrepo.Record) error {
	repository.updateCalls++
	return repository.updateErr
}
func (repository *fakeRepository) Delete(context.Context, uint64) error {
	repository.deleteCalls++
	return repository.deleteErr
}
func (repository *fakeRepository) Publish(_ context.Context, record whitelistrepo.PublishRecord) error {
	repository.publishTypes = append(repository.publishTypes, record.InfoType)
	return repository.publishErr
}
func (repository *fakeRepository) Audit(context.Context, whitelistrepo.AuditRecord) error {
	repository.auditCalls++
	return repository.auditErr
}
func (repository *fakeRepository) WithTransaction(ctx context.Context, operation func(whitelistrepo.Repository) error) error {
	return operation(repository)
}

type memoryStore struct {
	values  map[string]string
	lastKey string
	lastTTL int64
}

func (store *memoryStore) SetNX(_ context.Context, key, value string, ttl int64) (bool, error) {
	if store.values == nil {
		store.values = make(map[string]string)
	}
	store.lastKey = key
	store.lastTTL = ttl
	if _, exists := store.values[key]; exists {
		return false, nil
	}
	store.values[key] = value
	return true, nil
}
func (store *memoryStore) Get(_ context.Context, key string) (string, error) {
	value, exists := store.values[key]
	if !exists {
		return "", errors.New("missing idempotency record")
	}
	return value, nil
}
func (store *memoryStore) Set(_ context.Context, key, value string, ttl int64) error {
	store.lastKey = key
	store.lastTTL = ttl
	store.values[key] = value
	return nil
}
