package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	controlrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/control"
)

var (
	ErrControlUnavailable = errors.New("traffic control unavailable")
	ErrAuditUnavailable   = errors.New("traffic control audit unavailable")
)

type rpcClient interface {
	Post(context.Context, string, string, any) (trafficengine.Result, error)
}

type EngineService struct {
	repository  controlrepo.Repository
	rpc         rpcClient
	idempotency *Idempotency
}

func NewEngineService(repository controlrepo.Repository, rpc rpcClient, idempotency *Idempotency) *EngineService {
	return &EngineService{repository: repository, rpc: rpc, idempotency: idempotency}
}

func (service *EngineService) ListProtocols(ctx context.Context) ([]models.TrafficProtocol, error) {
	records, err := service.repository.ListProtocols(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: list protocols", ErrControlUnavailable)
	}
	items := make([]models.TrafficProtocol, 0, len(records))
	for _, record := range records {
		items = append(items, models.TrafficProtocol{
			ID: record.ID, Index: record.Index, Name: record.Name, DisplayName: strings.ToUpper(record.Name), Enabled: record.Enabled,
		})
	}
	return items, nil
}

func (service *EngineService) ListEngines(ctx context.Context) ([]models.TrafficEngine, error) {
	records, err := service.repository.ListEngines(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: list engines", ErrControlUnavailable)
	}
	items := make([]models.TrafficEngine, 0, len(records))
	for _, record := range records {
		item := models.TrafficEngine{
			ID: record.ID, Label: record.Label, Enabled: record.Enabled, Writable: record.Writable,
			BindingSource: record.BindingSource, BindingKey: record.BindingKey, SyncInfoType: record.SyncInfoType,
		}
		if !record.Writable {
			item.ReadOnlyReason = "engine binding is read-only"
		}
		items = append(items, item)
	}
	return items, nil
}

func (service *EngineService) UpdateProtocol(
	ctx context.Context,
	actor, name string,
	request models.TrafficStatusUpdateRequest,
) (models.ControlResult, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" {
		return models.ControlResult{}, ErrInvalidControlRequest
	}
	desired := statusText(request.Enabled)
	action := fmt.Sprintf("protocol:%s:%s:%s", actor, name, desired)
	return service.idempotency.Execute(ctx, request.ControlRequestMeta, action, func() (models.ControlResult, error) {
		payload := trafficengine.ProtocolSwitchRequest{Key: name, Value: boolInt(request.Enabled)}
		return service.execute(ctx, actor, request.RequestID, desired,
			func() error { return service.repository.UpdateProtocolStatus(ctx, name, request.Enabled) },
			trafficengine.PathRulesOpenSwitch, payload, "ips_snort", "流量采集启停", "协议 "+name,
		)
	})
}

func (service *EngineService) UpdateEngine(
	ctx context.Context,
	actor, id string,
	request models.TrafficStatusUpdateRequest,
) (models.ControlResult, error) {
	id = strings.TrimSpace(id)
	path, payload, infoType, ok := engineRPC(id, request.Enabled)
	if !ok {
		return models.ControlResult{}, ErrInvalidControlRequest
	}
	desired := statusText(request.Enabled)
	action := fmt.Sprintf("engine:%s:%s:%s", actor, id, desired)
	return service.idempotency.Execute(ctx, request.ControlRequestMeta, action, func() (models.ControlResult, error) {
		return service.execute(ctx, actor, request.RequestID, desired,
			func() error { return service.repository.UpdateEngineStatus(ctx, id, request.Enabled) },
			path, payload, infoType, "流量引擎启停", "引擎 "+id,
		)
	})
}

func (service *EngineService) execute(
	ctx context.Context,
	actor, requestID, desired string,
	update func() error,
	path string,
	payload any,
	infoType, operation, content string,
) (models.ControlResult, error) {
	result := models.ControlResult{RequestID: requestID, DesiredStatus: desired, AppliedStatus: "unknown"}
	if err := update(); err != nil {
		result.ApplyStatus = models.ApplyFailed
		result.Message = "desired state could not be recorded"
		_ = service.repository.InsertAudit(ctx, controlrepo.AuditRecord{UserName: actor, Operation: operation, Content: content, Status: "失败"})
		return result, fmt.Errorf("%w: record desired state", ErrControlUnavailable)
	}

	_, rpcErr := service.rpc.Post(ctx, requestID, path, payload)
	if rpcErr != nil {
		result.ApplyStatus = models.ApplyUnknown
		result.Message = "engine application status is unknown"
		if errors.Is(rpcErr, trafficengine.ErrBusinessRejected) {
			result.ApplyStatus = models.ApplyFailed
			result.Message = "engine rejected the requested state"
		}
		if auditErr := service.repository.InsertAudit(ctx, controlrepo.AuditRecord{UserName: actor, Operation: operation, Content: content, Status: "失败"}); auditErr != nil {
			result.ApplyStatus = models.ApplyUnknown
			return result, ErrAuditUnavailable
		}
		return result, nil
	}

	publishPayload, err := json.Marshal(payload)
	if err != nil || service.repository.PublishConfig(ctx, infoType, publishPayload) != nil {
		result.ApplyStatus = models.ApplyUnknown
		result.Message = "engine applied but config publication is unconfirmed"
		_ = service.repository.InsertAudit(ctx, controlrepo.AuditRecord{UserName: actor, Operation: operation, Content: content, Status: "失败"})
		return result, fmt.Errorf("%w: publish applied config", ErrControlUnavailable)
	}

	if err := service.repository.InsertAudit(ctx, controlrepo.AuditRecord{UserName: actor, Operation: operation, Content: content, Status: "成功"}); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		result.Message = "engine applied but audit was not recorded"
		return result, ErrAuditUnavailable
	}
	result.AppliedStatus = desired
	result.ApplyStatus = models.ApplyApplied
	result.Message = "engine confirmed the requested state"
	return result, nil
}

func engineRPC(id string, enabled bool) (string, any, string, bool) {
	flag := boolInt(enabled)
	switch id {
	case "block-engine":
		return trafficengine.PathAccusedSwitch, trafficengine.AccusedSwitchRequest{Enabled: flag}, "self_response_accused_switch", true
	case "rule-engine":
		return trafficengine.PathSuricataRule, struct{}{}, "rules_open", true
	case "js-injection-engine":
		return trafficengine.PathSnifferStatus, trafficengine.SnifferStatusRequest{Module: 10, Service: 1, Flag: flag}, "ips_snort", true
	case "css-injection-engine":
		return trafficengine.PathSnifferStatus, trafficengine.SnifferStatusRequest{Module: 10, Service: 0, Flag: flag}, "ips_snort", true
	case "foreign-ip-engine":
		return trafficengine.PathSnifferStatus, trafficengine.SnifferStatusRequest{Module: 10, Service: 21, Flag: flag}, "attack_event", true
	default:
		return "", nil, "", false
	}
}

func statusText(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
