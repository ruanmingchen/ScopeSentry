package response

import (
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	responserepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/response"
)

func TestServiceBlocksSingleIPWithConfirmedReceipt(t *testing.T) {
	repository := &fakeResponseRepository{insertID: 23}
	rpc := &fakeBlockRPC{blockReceipt: trafficengine.BlockReceipt{
		Outcome: trafficengine.ReceiptApplied, EngineCode: 200, Message: "blocked", ReceiptID: "receipt-23",
	}}
	service, store := newResponseService(repository, rpc, &fakePrechecker{})

	result, err := service.Block(context.Background(), blockRequest("request-1", "key-1", "192.0.2.1"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Record == nil || result.Record.ID != 23 || result.Record.SID != 1100000023 || !result.Record.Active {
		t.Fatalf("record = %#v", result.Record)
	}
	if result.Receipt.Status != models.ResponseApplied || result.Receipt.ReceiptID != "receipt-23" {
		t.Fatalf("receipt = %#v", result.Receipt)
	}
	if repository.insertCalls != 1 || repository.setSIDCalls != 1 || repository.auditCalls != 1 || rpc.blockCalls != 1 {
		t.Fatalf("repository = %#v, rpc = %#v", repository, rpc)
	}
	if store.lastKey != "traffic:response:idempotency:key-1" || store.lastTTL != 86400 {
		t.Fatalf("key = %q, ttl = %d", store.lastKey, store.lastTTL)
	}
}

func TestServiceSearchReturnsBoundedProductPage(t *testing.T) {
	repository := &fakeResponseRepository{
		searchRows:  []models.BlockRecord{{ID: 7, IP: "192.0.2.1", Active: true}},
		searchTotal: 1,
	}
	service, _ := newResponseService(repository, &fakeBlockRPC{}, &fakePrechecker{})
	page, err := service.Search(context.Background(), models.BlockQuery{Page: 0, PageSize: 500})
	if err != nil || page.Total != 1 || page.Page != 1 || page.PageSize != 200 || len(page.Rows) != 1 {
		t.Fatalf("page = %#v, err = %v", page, err)
	}
	if repository.lastSearchQuery.Page != 1 || repository.lastSearchQuery.PageSize != 200 {
		t.Fatalf("query = %#v", repository.lastSearchQuery)
	}
}

func TestServiceRejectsDuplicateActiveIPBeforeInsert(t *testing.T) {
	repository := &fakeResponseRepository{insertID: 23}
	rpc := &fakeBlockRPC{}
	service, _ := newResponseService(repository, rpc, &fakePrechecker{err: ErrAlreadyBlocked})

	result, err := service.Block(context.Background(), blockRequest("request-1", "key-1", "192.0.2.1"))
	if !errors.Is(err, ErrAlreadyBlocked) || result.Receipt.Status != models.ResponseFailed {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	if repository.insertCalls != 0 || rpc.blockCalls != 0 {
		t.Fatalf("insert calls = %d, rpc calls = %d", repository.insertCalls, rpc.blockCalls)
	}
}

func TestServiceRejectsWhitelistConflictBeforeInsert(t *testing.T) {
	repository := &fakeResponseRepository{insertID: 23}
	service, _ := newResponseService(repository, &fakeBlockRPC{}, &fakePrechecker{err: ErrResponseWhitelistConflict})

	_, err := service.Block(context.Background(), blockRequest("request-1", "key-1", "192.0.2.1"))
	if !errors.Is(err, ErrResponseWhitelistConflict) || repository.insertCalls != 0 {
		t.Fatalf("error = %v, insert calls = %d", err, repository.insertCalls)
	}
}

func TestServiceInsertFailureSkipsSIDAndRPC(t *testing.T) {
	repository := &fakeResponseRepository{insertErr: errors.New("insert failed")}
	rpc := &fakeBlockRPC{}
	service, _ := newResponseService(repository, rpc, &fakePrechecker{})

	result, err := service.Block(context.Background(), blockRequest("request-1", "key-1", "192.0.2.1"))
	if !errors.Is(err, ErrResponseUnavailable) || result.Receipt.Status != models.ResponseFailed {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	if repository.setSIDCalls != 0 || rpc.blockCalls != 0 {
		t.Fatalf("set SID calls = %d, rpc calls = %d", repository.setSIDCalls, rpc.blockCalls)
	}
}

func TestServiceExplicitBlockRejectionCompensatesActiveRecord(t *testing.T) {
	repository := &fakeResponseRepository{insertID: 23}
	rpc := &fakeBlockRPC{
		blockReceipt: trafficengine.BlockReceipt{Outcome: trafficengine.ReceiptFailed, EngineCode: 422, Message: "rejected"},
		blockErr:     trafficengine.ErrBusinessRejected,
	}
	service, _ := newResponseService(repository, rpc, &fakePrechecker{})

	result, err := service.Block(context.Background(), blockRequest("request-1", "key-1", "192.0.2.1"))
	if !errors.Is(err, ErrResponseEngine) || result.Receipt.Status != models.ResponseFailed {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	if result.Record == nil || result.Record.Active || repository.markUnblockedCalls != 1 {
		t.Fatalf("record = %#v, mark calls = %d", result.Record, repository.markUnblockedCalls)
	}
}

func TestServiceBlockTimeoutReturnsUnknownAndKeepsActiveForReconciliation(t *testing.T) {
	repository := &fakeResponseRepository{insertID: 23}
	rpc := &fakeBlockRPC{
		blockReceipt: trafficengine.BlockReceipt{Outcome: trafficengine.ReceiptUnknown},
		blockErr:     context.DeadlineExceeded,
	}
	service, _ := newResponseService(repository, rpc, &fakePrechecker{})

	result, err := service.Block(context.Background(), blockRequest("request-1", "key-1", "192.0.2.1"))
	if !errors.Is(err, ErrResponseEngine) || result.Receipt.Status != models.ResponseUnknown {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	if result.Record == nil || !result.Record.Active || repository.markUnblockedCalls != 0 {
		t.Fatalf("record = %#v, mark calls = %d", result.Record, repository.markUnblockedCalls)
	}
}

func TestServiceUnblockUpdatesRecordOnlyAfterConfirmedReceipt(t *testing.T) {
	repository := &fakeResponseRepository{findRecord: activeBlockRecord()}
	rpc := &fakeBlockRPC{unblockReceipt: trafficengine.BlockReceipt{
		Outcome: trafficengine.ReceiptApplied, EngineCode: 200, ReceiptID: "unblock-7",
	}}
	service, _ := newResponseService(repository, rpc, &fakePrechecker{})

	result, err := service.Unblock(context.Background(), 7, unblockRequest("request-7", "key-7"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Record == nil || result.Record.Active || result.Record.EndedAt == nil || result.Receipt.Status != models.ResponseApplied {
		t.Fatalf("result = %#v", result)
	}
	if repository.markUnblockedCalls != 1 || rpc.unblockCalls != 1 || rpc.lastUnblockSID != 1100000007 {
		t.Fatalf("repository = %#v, rpc = %#v", repository, rpc)
	}
}

func TestServiceUnblockRPCFailureKeepsRecordActive(t *testing.T) {
	repository := &fakeResponseRepository{findRecord: activeBlockRecord()}
	rpc := &fakeBlockRPC{
		unblockReceipt: trafficengine.BlockReceipt{Outcome: trafficengine.ReceiptFailed, EngineCode: 422},
		unblockErr:     trafficengine.ErrBusinessRejected,
	}
	service, _ := newResponseService(repository, rpc, &fakePrechecker{})

	result, err := service.Unblock(context.Background(), 7, unblockRequest("request-7", "key-7"))
	if !errors.Is(err, ErrResponseEngine) || result.Record == nil || !result.Record.Active || result.Receipt.Status != models.ResponseFailed {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	if repository.markUnblockedCalls != 0 {
		t.Fatalf("mark calls = %d, want 0", repository.markUnblockedCalls)
	}
}

func TestServiceDuplicateIdempotencyKeyReplaysWithoutSecondRPC(t *testing.T) {
	repository := &fakeResponseRepository{insertID: 23}
	rpc := &fakeBlockRPC{blockReceipt: trafficengine.BlockReceipt{
		Outcome: trafficengine.ReceiptApplied, EngineCode: 200, ReceiptID: "receipt-23",
	}}
	service, _ := newResponseService(repository, rpc, &fakePrechecker{})
	request := blockRequest("request-1", "same-key", "192.0.2.1")

	first, err := service.Block(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	request.RequestID = "request-2"
	second, err := service.Block(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if first.Receipt.RequestID != second.Receipt.RequestID || rpc.blockCalls != 1 || repository.insertCalls != 1 {
		t.Fatalf("first = %#v, second = %#v, rpc calls = %d", first, second, rpc.blockCalls)
	}
}

func blockRequest(requestID, key, ip string) models.BlockRequest {
	return models.BlockRequest{
		ControlRequestMeta: models.ControlRequestMeta{RequestID: requestID, IdempotencyKey: key},
		IP:                 ip, Reason: "manual response", Operator: "operator", AlertID: 42,
	}
}

func unblockRequest(requestID, key string) models.UnblockRequest {
	return models.UnblockRequest{
		ControlRequestMeta: models.ControlRequestMeta{RequestID: requestID, IdempotencyKey: key},
		Reason:             "release target", Operator: "operator",
	}
}

func activeBlockRecord() *models.BlockRecord {
	return &models.BlockRecord{ID: 7, SID: 1100000007, IP: "192.0.2.1", Active: true, Operator: "operator"}
}

func newResponseService(
	repository *fakeResponseRepository,
	rpc *fakeBlockRPC,
	prechecker *fakePrechecker,
) (*Service, *memoryResponseStore) {
	store := &memoryResponseStore{}
	service := NewService(repository, rpc, prechecker, NewIdempotency(store))
	service.now = func() time.Time { return time.Date(2026, 7, 18, 12, 0, 0, 0, time.Local) }
	return service, store
}

type fakeResponseRepository struct {
	searchRows         []models.BlockRecord
	searchTotal        int64
	searchErr          error
	lastSearchQuery    models.BlockQuery
	insertID           uint64
	insertErr          error
	setSIDErr          error
	markErr            error
	findRecord         *models.BlockRecord
	findErr            error
	auditErr           error
	insertCalls        int
	setSIDCalls        int
	markUnblockedCalls int
	auditCalls         int
}

func (repository *fakeResponseRepository) Search(_ context.Context, query models.BlockQuery) ([]models.BlockRecord, int64, error) {
	repository.lastSearchQuery = query
	return repository.searchRows, repository.searchTotal, repository.searchErr
}
func (repository *fakeResponseRepository) FindByID(context.Context, uint64) (*models.BlockRecord, error) {
	if repository.findRecord == nil {
		return nil, repository.findErr
	}
	copy := *repository.findRecord
	return &copy, repository.findErr
}
func (repository *fakeResponseRepository) FindActiveByIP(context.Context, netip.Addr) (*models.BlockRecord, error) {
	return nil, responserepo.ErrNotFound
}
func (repository *fakeResponseRepository) InsertBlock(_ context.Context, _ models.BlockRecord) (uint64, error) {
	repository.insertCalls++
	return repository.insertID, repository.insertErr
}
func (repository *fakeResponseRepository) SetSID(context.Context, uint64, uint64) error {
	repository.setSIDCalls++
	return repository.setSIDErr
}
func (repository *fakeResponseRepository) MarkUnblocked(context.Context, uint64, time.Time) error {
	repository.markUnblockedCalls++
	return repository.markErr
}
func (repository *fakeResponseRepository) InsertAudit(context.Context, responserepo.AuditRecord) error {
	repository.auditCalls++
	return repository.auditErr
}

type fakeBlockRPC struct {
	blockReceipt   trafficengine.BlockReceipt
	blockErr       error
	unblockReceipt trafficengine.BlockReceipt
	unblockErr     error
	blockCalls     int
	unblockCalls   int
	lastUnblockSID uint64
}

func (rpc *fakeBlockRPC) Block(context.Context, string, trafficengine.BlockHostCommand) (trafficengine.BlockReceipt, error) {
	rpc.blockCalls++
	return rpc.blockReceipt, rpc.blockErr
}
func (rpc *fakeBlockRPC) Unblock(_ context.Context, _ string, sid uint64) (trafficengine.BlockReceipt, error) {
	rpc.unblockCalls++
	rpc.lastUnblockSID = sid
	return rpc.unblockReceipt, rpc.unblockErr
}

type fakePrechecker struct {
	err error
}

func (prechecker *fakePrechecker) PrecheckBlock(context.Context, netip.Addr) error {
	return prechecker.err
}

type memoryResponseStore struct {
	values  map[string]string
	lastKey string
	lastTTL int64
}

func (store *memoryResponseStore) SetNX(_ context.Context, key, value string, ttl int64) (bool, error) {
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
func (store *memoryResponseStore) Get(_ context.Context, key string) (string, error) {
	value, exists := store.values[key]
	if !exists {
		return "", errors.New("missing response idempotency record")
	}
	return value, nil
}
func (store *memoryResponseStore) Set(_ context.Context, key, value string, ttl int64) error {
	store.lastKey = key
	store.lastTTL = ttl
	store.values[key] = value
	return nil
}
