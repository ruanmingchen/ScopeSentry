package control

import (
	"context"
	"errors"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	controlrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/control"
)

func TestEngineQueriesProtocolsAndEngines(t *testing.T) {
	repository := &fakeControlRepository{
		protocols: []controlrepo.ProtocolRecord{{ID: 1, Name: "http", Enabled: true}},
		engines:   []controlrepo.EngineRecord{{ID: "rule-engine", Label: "规则检测引擎", Writable: true}},
	}
	service := NewEngineService(repository, &fakeRPCClient{}, NewIdempotency(&memoryIdempotencyStore{}))

	protocols, err := service.ListProtocols(context.Background())
	if err != nil || len(protocols) != 1 || protocols[0].Name != "http" {
		t.Fatalf("protocols = %#v, err = %v", protocols, err)
	}
	engines, err := service.ListEngines(context.Background())
	if err != nil || len(engines) != 1 || engines[0].ID != "rule-engine" {
		t.Fatalf("engines = %#v, err = %v", engines, err)
	}
}

func TestEngineAppliesProtocolAndRecordsFinalResult(t *testing.T) {
	repository := &fakeControlRepository{}
	rpc := &fakeRPCClient{result: trafficengine.Result{Code: 200, HTTPStatus: 200}}
	service := NewEngineService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}))

	result, err := service.UpdateProtocol(context.Background(), "operator", "http", models.TrafficStatusUpdateRequest{
		ControlRequestMeta: models.ControlRequestMeta{RequestID: "request-1", IdempotencyKey: "key-1"},
		Enabled:            true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ApplyStatus != models.ApplyApplied || result.DesiredStatus != "enabled" || result.AppliedStatus != "enabled" {
		t.Fatalf("result = %#v", result)
	}
	if repository.protocolUpdates != 1 || repository.publishCalls != 1 || repository.auditCalls != 1 || rpc.calls != 1 {
		t.Fatalf("repo=%#v rpc.calls=%d", repository, rpc.calls)
	}
	if rpc.path != trafficengine.PathRulesOpenSwitch {
		t.Fatalf("rpc path = %q", rpc.path)
	}
}

func TestEngineRPCBusinessRejectionReturnsFailed(t *testing.T) {
	repository := &fakeControlRepository{}
	rpc := &fakeRPCClient{err: trafficengine.ErrBusinessRejected}
	service := NewEngineService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}))

	result, err := service.UpdateEngine(context.Background(), "operator", "rule-engine", statusRequest("request-1", "key-1", true))
	if err != nil {
		t.Fatalf("business rejection returned transport error: %v", err)
	}
	if result.ApplyStatus != models.ApplyFailed || result.AppliedStatus != "unknown" {
		t.Fatalf("result = %#v", result)
	}
	if repository.publishCalls != 0 || repository.auditCalls != 1 {
		t.Fatalf("publish=%d audit=%d", repository.publishCalls, repository.auditCalls)
	}
}

func TestEngineRPCTimeoutReturnsUnknown(t *testing.T) {
	repository := &fakeControlRepository{}
	rpc := &fakeRPCClient{err: errors.New("request timeout")}
	service := NewEngineService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}))

	result, err := service.UpdateEngine(context.Background(), "operator", "rule-engine", statusRequest("request-1", "key-1", false))
	if err != nil {
		t.Fatalf("timeout result returned service error: %v", err)
	}
	if result.ApplyStatus != models.ApplyUnknown {
		t.Fatalf("result = %#v", result)
	}
}

func TestEngineDuplicateIdempotencyKeyReturnsOriginalResult(t *testing.T) {
	repository := &fakeControlRepository{}
	rpc := &fakeRPCClient{result: trafficengine.Result{Code: 200}}
	service := NewEngineService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}))
	request := statusRequest("request-1", "key-1", true)

	first, err := service.UpdateEngine(context.Background(), "operator", "rule-engine", request)
	if err != nil {
		t.Fatal(err)
	}
	request.RequestID = "request-2"
	second, err := service.UpdateEngine(context.Background(), "operator", "rule-engine", request)
	if err != nil {
		t.Fatal(err)
	}
	if second.RequestID != first.RequestID || second.ApplyStatus != first.ApplyStatus {
		t.Fatalf("first=%#v second=%#v", first, second)
	}
	if repository.engineUpdates != 1 || rpc.calls != 1 {
		t.Fatalf("engineUpdates=%d rpc.calls=%d", repository.engineUpdates, rpc.calls)
	}
}

func TestEngineDuplicateKeyWithDifferentActionConflicts(t *testing.T) {
	repository := &fakeControlRepository{}
	rpc := &fakeRPCClient{result: trafficengine.Result{Code: 200}}
	service := NewEngineService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}))

	_, err := service.UpdateEngine(context.Background(), "operator", "rule-engine", statusRequest("request-1", "key-1", true))
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.UpdateEngine(context.Background(), "operator", "rule-engine", statusRequest("request-2", "key-1", false))
	if !errors.Is(err, models.ErrIdempotencyConflict) {
		t.Fatalf("error = %v, want ErrIdempotencyConflict", err)
	}
}

func TestEngineAuditFailureDoesNotReportApplied(t *testing.T) {
	repository := &fakeControlRepository{auditErr: errors.New("audit unavailable")}
	rpc := &fakeRPCClient{result: trafficengine.Result{Code: 200}}
	service := NewEngineService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}))

	result, err := service.UpdateEngine(context.Background(), "operator", "rule-engine", statusRequest("request-1", "key-1", true))
	if !errors.Is(err, ErrAuditUnavailable) {
		t.Fatalf("error = %v, want ErrAuditUnavailable", err)
	}
	if result.ApplyStatus != models.ApplyUnknown {
		t.Fatalf("result = %#v", result)
	}
}

func TestEngineDatabaseUpdateFailureSkipsRPC(t *testing.T) {
	repository := &fakeControlRepository{engineUpdateErr: errors.New("database unavailable")}
	rpc := &fakeRPCClient{result: trafficengine.Result{Code: 200}}
	service := NewEngineService(repository, rpc, NewIdempotency(&memoryIdempotencyStore{}))

	result, err := service.UpdateEngine(context.Background(), "operator", "rule-engine", statusRequest("request-1", "key-1", true))
	if !errors.Is(err, ErrControlUnavailable) {
		t.Fatalf("error = %v, want ErrControlUnavailable", err)
	}
	if result.ApplyStatus != models.ApplyFailed || rpc.calls != 0 {
		t.Fatalf("result=%#v rpc.calls=%d", result, rpc.calls)
	}
}

func statusRequest(requestID, key string, enabled bool) models.TrafficStatusUpdateRequest {
	return models.TrafficStatusUpdateRequest{
		ControlRequestMeta: models.ControlRequestMeta{RequestID: requestID, IdempotencyKey: key},
		Enabled:            enabled,
	}
}

type fakeRPCClient struct {
	result  trafficengine.Result
	err     error
	calls   int
	path    string
	payload any
}

func (client *fakeRPCClient) Post(_ context.Context, _ string, path string, payload any) (trafficengine.Result, error) {
	client.calls++
	client.path = path
	client.payload = payload
	return client.result, client.err
}

type fakeControlRepository struct {
	protocols []controlrepo.ProtocolRecord
	engines   []controlrepo.EngineRecord
	rules     []controlrepo.RuleRecord
	rule      *controlrepo.RuleRecord
	total     int64

	protocolUpdates int
	engineUpdates   int
	ruleUpdates     int
	publishCalls    int
	auditCalls      int

	protocolUpdateErr error
	engineUpdateErr   error
	ruleUpdateErr     error
	publishErr        error
	auditErr          error
}

func (repository *fakeControlRepository) ListProtocols(context.Context) ([]controlrepo.ProtocolRecord, error) {
	return repository.protocols, nil
}
func (repository *fakeControlRepository) UpdateProtocolStatus(_ context.Context, _ string, _ bool) error {
	repository.protocolUpdates++
	return repository.protocolUpdateErr
}
func (repository *fakeControlRepository) ListEngines(context.Context) ([]controlrepo.EngineRecord, error) {
	return repository.engines, nil
}
func (repository *fakeControlRepository) UpdateEngineStatus(_ context.Context, _ string, _ bool) error {
	repository.engineUpdates++
	return repository.engineUpdateErr
}
func (repository *fakeControlRepository) SearchRules(context.Context, controlrepo.RuleQuery) ([]controlrepo.RuleRecord, int64, error) {
	return repository.rules, repository.total, nil
}
func (repository *fakeControlRepository) FindRule(context.Context, uint64) (*controlrepo.RuleRecord, error) {
	if repository.rule == nil {
		return nil, controlrepo.ErrNotFound
	}
	return repository.rule, nil
}
func (repository *fakeControlRepository) UpdateRuleStatus(_ context.Context, _ uint64, _ bool) error {
	repository.ruleUpdates++
	return repository.ruleUpdateErr
}
func (repository *fakeControlRepository) PublishConfig(_ context.Context, _ string, _ []byte) error {
	repository.publishCalls++
	return repository.publishErr
}
func (repository *fakeControlRepository) InsertAudit(_ context.Context, _ controlrepo.AuditRecord) error {
	repository.auditCalls++
	return repository.auditErr
}

type memoryIdempotencyStore struct {
	values map[string]string
}

func (store *memoryIdempotencyStore) SetNX(_ context.Context, key, value string, _ int64) (bool, error) {
	if store.values == nil {
		store.values = make(map[string]string)
	}
	if _, exists := store.values[key]; exists {
		return false, nil
	}
	store.values[key] = value
	return true, nil
}
func (store *memoryIdempotencyStore) Get(_ context.Context, key string) (string, error) {
	value, exists := store.values[key]
	if !exists {
		return "", errors.New("missing idempotency record")
	}
	return value, nil
}
func (store *memoryIdempotencyStore) Set(_ context.Context, key, value string, _ int64) error {
	store.values[key] = value
	return nil
}
