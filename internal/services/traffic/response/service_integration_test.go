package response

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	responserepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/response"
)

func TestResponseWorkflowIntegration(t *testing.T) {
	harness := newResponseIntegrationHarness(t)
	harness.replayRequiredScenarios(t)
}

type responseIntegrationHarness struct{}

func newResponseIntegrationHarness(t *testing.T) *responseIntegrationHarness {
	t.Helper()
	return &responseIntegrationHarness{}
}

func (harness *responseIntegrationHarness) replayRequiredScenarios(t *testing.T) {
	t.Helper()
	t.Run("confirmed block is active", harness.confirmedBlockIsActive)
	t.Run("explicit rejection is historical", harness.explicitRejectionIsHistorical)
	t.Run("timeout stays active with reconciliation identifiers", harness.timeoutStaysActive)
	t.Run("connection loss stays active and retries", harness.connectionLossStaysActive)
	t.Run("duplicate request replays without a second callback", harness.duplicateRequestReplays)
	t.Run("unblock failure stays active then retry becomes historical", harness.unblockFailureThenRetry)
}

func (*responseIntegrationHarness) confirmedBlockIsActive(t *testing.T) {
	fixture := newIntegrationFixture(t, integrationEnginePlan{
		block: []integrationEngineResponse{confirmedEngineResponse("block-1")},
	})
	defer fixture.close()

	result, err := fixture.service.Block(context.Background(), integrationBlockRequest("request-1", "key-1"))
	if err != nil || result.Receipt.Status != models.ResponseApplied {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	assertReconciledCounts(t, fixture.service, 1, 0)
	if fixture.engine.calls(trafficengine.PathBlockHost) != 1 {
		t.Fatalf("block calls = %d, want 1", fixture.engine.calls(trafficengine.PathBlockHost))
	}
}

func (*responseIntegrationHarness) explicitRejectionIsHistorical(t *testing.T) {
	fixture := newIntegrationFixture(t, integrationEnginePlan{
		block: []integrationEngineResponse{{status: http.StatusUnprocessableEntity}},
	})
	defer fixture.close()

	result, err := fixture.service.Block(context.Background(), integrationBlockRequest("request-2", "key-2"))
	if !errors.Is(err, ErrResponseEngine) || result.Receipt.Status != models.ResponseFailed {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	assertReconciledCounts(t, fixture.service, 0, 1)
}

func (*responseIntegrationHarness) timeoutStaysActive(t *testing.T) {
	fixture := newIntegrationFixture(t, integrationEnginePlan{
		block: []integrationEngineResponse{{delay: 100 * time.Millisecond}},
	})
	defer fixture.close()

	result, err := fixture.service.Block(context.Background(), integrationBlockRequest("request-timeout", "key-timeout"))
	if !errors.Is(err, ErrResponseEngine) || result.Receipt.Status != models.ResponseUnknown {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	if result.Receipt.RequestID == "" || result.Record == nil || result.Record.ID == 0 || result.Record.SID == 0 {
		t.Fatalf("UNKNOWN result lacks reconciliation identifiers: %#v", result)
	}
	assertReconciledCounts(t, fixture.service, 1, 0)
	if fixture.engine.calls(trafficengine.PathBlockHost) != 3 {
		t.Fatalf("block calls = %d, want 3", fixture.engine.calls(trafficengine.PathBlockHost))
	}
}

func (*responseIntegrationHarness) connectionLossStaysActive(t *testing.T) {
	fixture := newIntegrationFixture(t, integrationEnginePlan{
		block: []integrationEngineResponse{{disconnect: true}},
	})
	defer fixture.close()

	result, err := fixture.service.Block(context.Background(), integrationBlockRequest("request-disconnect", "key-disconnect"))
	if !errors.Is(err, ErrResponseEngine) || result.Receipt.Status != models.ResponseUnknown {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
	assertReconciledCounts(t, fixture.service, 1, 0)
	if fixture.engine.calls(trafficengine.PathBlockHost) != 3 {
		t.Fatalf("block calls = %d, want 3", fixture.engine.calls(trafficengine.PathBlockHost))
	}
}

func (*responseIntegrationHarness) duplicateRequestReplays(t *testing.T) {
	fixture := newIntegrationFixture(t, integrationEnginePlan{
		block: []integrationEngineResponse{confirmedEngineResponse("block-duplicate")},
	})
	defer fixture.close()

	request := integrationBlockRequest("request-original", "key-duplicate")
	first, err := fixture.service.Block(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	request.RequestID = "request-replay"
	second, err := fixture.service.Block(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if first.Receipt.RequestID != second.Receipt.RequestID || first.Record == nil || second.Record == nil || first.Record.ID != second.Record.ID {
		t.Fatalf("first = %#v, second = %#v", first, second)
	}
	if fixture.engine.calls(trafficengine.PathBlockHost) != 1 || fixture.repository.recordCount() != 1 {
		t.Fatalf("block calls = %d, records = %d", fixture.engine.calls(trafficengine.PathBlockHost), fixture.repository.recordCount())
	}
}

func (*responseIntegrationHarness) unblockFailureThenRetry(t *testing.T) {
	fixture := newIntegrationFixture(t, integrationEnginePlan{
		block: []integrationEngineResponse{confirmedEngineResponse("block-unblock")},
		unblock: []integrationEngineResponse{
			{status: http.StatusServiceUnavailable},
			{status: http.StatusServiceUnavailable},
			{status: http.StatusUnprocessableEntity},
			{status: http.StatusServiceUnavailable},
			confirmedEngineResponse("unblock-retry"),
		},
	})
	defer fixture.close()

	blocked, err := fixture.service.Block(context.Background(), integrationBlockRequest("request-block", "key-block"))
	if err != nil || blocked.Record == nil {
		t.Fatalf("block result = %#v, err = %v", blocked, err)
	}
	failed, err := fixture.service.Unblock(context.Background(), blocked.Record.ID, integrationUnblockRequest("request-unblock-1", "key-unblock-1"))
	if !errors.Is(err, ErrResponseEngine) || failed.Receipt.Status != models.ResponseFailed {
		t.Fatalf("failed unblock = %#v, err = %v", failed, err)
	}
	assertReconciledCounts(t, fixture.service, 1, 0)

	applied, err := fixture.service.Unblock(context.Background(), blocked.Record.ID, integrationUnblockRequest("request-unblock-2", "key-unblock-2"))
	if err != nil || applied.Receipt.Status != models.ResponseApplied {
		t.Fatalf("retried unblock = %#v, err = %v", applied, err)
	}
	assertReconciledCounts(t, fixture.service, 0, 1)
	if fixture.engine.calls(trafficengine.PathUnblockHost) != 5 {
		t.Fatalf("unblock calls = %d, want 5", fixture.engine.calls(trafficengine.PathUnblockHost))
	}
}

type integrationFixture struct {
	service    *Service
	repository *integrationBlockRepository
	engine     *integrationEngine
}

func newIntegrationFixture(t *testing.T, plan integrationEnginePlan) *integrationFixture {
	t.Helper()
	engine := newIntegrationEngine(t, plan)
	client, err := trafficengine.NewClient(config.TrafficEngineConfig{BaseURL: engine.server.URL},
		trafficengine.WithHTTPClient(&http.Client{Timeout: 15 * time.Millisecond}),
		trafficengine.WithRetryDelay(0),
	)
	if err != nil {
		engine.close()
		t.Fatal(err)
	}
	repository := newIntegrationBlockRepository()
	service := NewService(repository, client, &fakePrechecker{}, NewIdempotency(&memoryResponseStore{}))
	service.now = func() time.Time { return time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC) }
	return &integrationFixture{service: service, repository: repository, engine: engine}
}

func (fixture *integrationFixture) close() {
	fixture.engine.close()
}

func integrationBlockRequest(requestID, key string) models.BlockRequest {
	return models.BlockRequest{
		ControlRequestMeta: models.ControlRequestMeta{RequestID: requestID, IdempotencyKey: key},
		IP:                 "192.0.2.44", Reason: "integration replay", Operator: "super_admin", AlertID: 44,
	}
}

func integrationUnblockRequest(requestID, key string) models.UnblockRequest {
	return models.UnblockRequest{
		ControlRequestMeta: models.ControlRequestMeta{RequestID: requestID, IdempotencyKey: key},
		Reason:             "integration release", Operator: "super_admin",
	}
}

func assertReconciledCounts(t *testing.T, service *Service, activeCount, historyCount int) {
	t.Helper()
	active := true
	activePage, err := service.Search(context.Background(), models.BlockQuery{Page: 1, PageSize: 20, Active: &active})
	if err != nil {
		t.Fatal(err)
	}
	inactive := false
	historyPage, err := service.Search(context.Background(), models.BlockQuery{Page: 1, PageSize: 20, Active: &inactive})
	if err != nil {
		t.Fatal(err)
	}
	if int(activePage.Total) != activeCount || len(activePage.Rows) != activeCount ||
		int(historyPage.Total) != historyCount || len(historyPage.Rows) != historyCount {
		t.Fatalf("active = %#v, history = %#v", activePage, historyPage)
	}
}

type integrationEnginePlan struct {
	block   []integrationEngineResponse
	unblock []integrationEngineResponse
}

type integrationEngineResponse struct {
	status     int
	body       string
	delay      time.Duration
	disconnect bool
}

func confirmedEngineResponse(receiptID string) integrationEngineResponse {
	body, _ := json.Marshal(map[string]any{
		"success": true, "engineCode": http.StatusOK, "message": "applied", "receiptId": receiptID,
	})
	return integrationEngineResponse{status: http.StatusOK, body: string(body)}
}

type integrationEngine struct {
	server    *httptest.Server
	mu        sync.Mutex
	responses map[string][]integrationEngineResponse
	counts    map[string]int
}

func newIntegrationEngine(t *testing.T, plan integrationEnginePlan) *integrationEngine {
	t.Helper()
	engine := &integrationEngine{
		responses: map[string][]integrationEngineResponse{
			trafficengine.PathBlockHost:   plan.block,
			trafficengine.PathUnblockHost: plan.unblock,
		},
		counts: make(map[string]int),
	}
	engine.server = httptest.NewServer(http.HandlerFunc(engine.serveHTTP))
	return engine
}

func (engine *integrationEngine) serveHTTP(writer http.ResponseWriter, request *http.Request) {
	engine.mu.Lock()
	index := engine.counts[request.URL.Path]
	engine.counts[request.URL.Path] = index + 1
	responses := engine.responses[request.URL.Path]
	response := integrationEngineResponse{status: http.StatusInternalServerError}
	if len(responses) > 0 {
		response = responses[len(responses)-1]
		if index < len(responses) {
			response = responses[index]
		}
	}
	engine.mu.Unlock()

	if response.disconnect {
		if hijacker, ok := writer.(http.Hijacker); ok {
			connection, _, err := hijacker.Hijack()
			if err == nil {
				_ = connection.Close()
				return
			}
		}
		panic("test server does not support connection hijacking")
	}
	if response.delay > 0 {
		select {
		case <-time.After(response.delay):
		case <-request.Context().Done():
			return
		}
	}
	if response.status == 0 {
		response.status = http.StatusOK
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(response.status)
	_, _ = writer.Write([]byte(response.body))
}

func (engine *integrationEngine) calls(path string) int {
	engine.mu.Lock()
	defer engine.mu.Unlock()
	return engine.counts[path]
}

func (engine *integrationEngine) close() {
	engine.server.Close()
}

type integrationBlockRepository struct {
	mu      sync.Mutex
	nextID  uint64
	records map[uint64]models.BlockRecord
	audits  []responserepo.AuditRecord
}

func newIntegrationBlockRepository() *integrationBlockRepository {
	return &integrationBlockRepository{nextID: 1, records: make(map[uint64]models.BlockRecord)}
}

func (repository *integrationBlockRepository) Search(_ context.Context, query models.BlockQuery) ([]models.BlockRecord, int64, error) {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	rows := make([]models.BlockRecord, 0)
	for _, record := range repository.records {
		if query.Active != nil && record.Active != *query.Active {
			continue
		}
		if query.IP != "" && record.IP != query.IP {
			continue
		}
		rows = append(rows, record)
	}
	return rows, int64(len(rows)), nil
}

func (repository *integrationBlockRepository) FindByID(_ context.Context, id uint64) (*models.BlockRecord, error) {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	record, ok := repository.records[id]
	if !ok {
		return nil, responserepo.ErrNotFound
	}
	copy := record
	return &copy, nil
}

func (repository *integrationBlockRepository) FindActiveByIP(_ context.Context, ip netip.Addr) (*models.BlockRecord, error) {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	for _, record := range repository.records {
		if record.Active && record.IP == ip.String() {
			copy := record
			return &copy, nil
		}
	}
	return nil, responserepo.ErrNotFound
}

func (repository *integrationBlockRepository) InsertBlock(_ context.Context, record models.BlockRecord) (uint64, error) {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	id := repository.nextID
	repository.nextID++
	record.ID = id
	repository.records[id] = record
	return id, nil
}

func (repository *integrationBlockRepository) SetSID(_ context.Context, id, sid uint64) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	record, ok := repository.records[id]
	if !ok || !record.Active || record.SID != 0 {
		return responserepo.ErrWriteConflict
	}
	record.SID = sid
	repository.records[id] = record
	return nil
}

func (repository *integrationBlockRepository) MarkUnblocked(_ context.Context, id uint64, endedAt time.Time) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	record, ok := repository.records[id]
	if !ok || !record.Active {
		return responserepo.ErrWriteConflict
	}
	record.Active = false
	record.EndedAt = &endedAt
	repository.records[id] = record
	return nil
}

func (repository *integrationBlockRepository) InsertAudit(_ context.Context, record responserepo.AuditRecord) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	repository.audits = append(repository.audits, record)
	return nil
}

func (repository *integrationBlockRepository) recordCount() int {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	return len(repository.records)
}

var _ responserepo.Repository = (*integrationBlockRepository)(nil)
