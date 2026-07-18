package response

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	responserepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/response"
)

var (
	ErrInvalidResponseRequest  = errors.New("invalid traffic response request")
	ErrResponseUnavailable     = errors.New("traffic response persistence unavailable")
	ErrResponseEngine          = errors.New("traffic response engine did not confirm execution")
	ErrResponseAudit           = errors.New("traffic response audit unavailable")
	ErrResponseNotFound        = errors.New("active traffic block not found")
	ErrInvalidResponseQuery    = errors.New("invalid traffic response query")
	ErrResponseReadUnavailable = errors.New("traffic response read unavailable")
)

type responseRPC interface {
	Block(context.Context, string, trafficengine.BlockHostCommand) (trafficengine.BlockReceipt, error)
	Unblock(context.Context, string, uint64) (trafficengine.BlockReceipt, error)
}

func (service *Service) Search(ctx context.Context, query models.BlockQuery) (models.TrafficBlockPage, error) {
	query.Page, query.PageSize = boundedResponsePage(query.Page, query.PageSize)
	query.IP = strings.TrimSpace(query.IP)
	if query.IP != "" {
		ip, err := netip.ParseAddr(query.IP)
		if err != nil || !ip.Is4() {
			return models.TrafficBlockPage{}, ErrInvalidResponseQuery
		}
		query.IP = ip.Unmap().String()
	}
	rows, total, err := service.repository.Search(ctx, query)
	if err != nil {
		if errors.Is(err, responserepo.ErrInvalidQuery) || errors.Is(err, responserepo.ErrUnsupportedIP) {
			return models.TrafficBlockPage{}, ErrInvalidResponseQuery
		}
		return models.TrafficBlockPage{}, fmt.Errorf("%w: search", ErrResponseReadUnavailable)
	}
	return models.TrafficBlockPage{
		Rows: rows, Total: total, Page: query.Page, PageSize: query.PageSize,
	}, nil
}

type blockPrechecker interface {
	PrecheckBlock(context.Context, netip.Addr) error
}

type Service struct {
	repository  responserepo.Repository
	rpc         responseRPC
	prechecker  blockPrechecker
	idempotency *Idempotency
	now         func() time.Time
}

func NewService(
	repository responserepo.Repository,
	rpc responseRPC,
	prechecker blockPrechecker,
	idempotency *Idempotency,
) *Service {
	return &Service{
		repository: repository, rpc: rpc, prechecker: prechecker, idempotency: idempotency,
		now: time.Now,
	}
}

func (service *Service) Block(ctx context.Context, request models.BlockRequest) (models.TrafficResponseResult, error) {
	ip, err := validateBlockRequest(&request)
	if err != nil {
		return models.TrafficResponseResult{}, err
	}
	action := fmt.Sprintf("block:%s:%s:%s:%d", request.Operator, ip, request.Reason, request.AlertID)
	return service.idempotency.Execute(ctx, request.ControlRequestMeta, action, func() (models.TrafficResponseResult, error) {
		result := models.TrafficResponseResult{Receipt: models.ExecutionReceipt{
			RequestID: request.RequestID, Action: models.ActionBlockIP, Status: models.ResponseRequested,
		}}
		if err := service.prechecker.PrecheckBlock(ctx, ip); err != nil {
			result.Receipt.Status = models.ResponseFailed
			result.Receipt.Message = "traffic response precheck rejected the target"
			return result, service.withAudit(ctx, request.Operator, "封禁主机", "封禁预检失败", "失败", err)
		}

		now := service.now()
		record := models.BlockRecord{
			IP: ip.String(), SourcePort: 0, DestinationRange: "any", HostIPBlockType: "any",
			DestinationPort: "0", PolicyName: request.Reason, ScheduleID: "0", Reason: request.Reason,
			Operator: request.Operator, Active: true, ExecutionState: models.ResponseExecuting,
			StartedAt: now, AlertID: request.AlertID, OccurredAt: request.OccurredAt,
		}
		id, err := service.repository.InsertBlock(ctx, record)
		if err != nil {
			result.Receipt.Status = models.ResponseFailed
			result.Receipt.Message = "block record could not be inserted"
			return result, service.withAudit(ctx, request.Operator, "封禁主机", "封禁记录写入失败", "失败", ErrResponseUnavailable)
		}
		record.ID = id
		result.Record = &record
		sid, err := EngineBlockSID(id)
		if err != nil || service.repository.SetSID(ctx, id, sid) != nil {
			endedAt := service.now()
			if compensateErr := service.repository.MarkUnblocked(ctx, id, endedAt); compensateErr == nil {
				record.Active = false
				record.EndedAt = &endedAt
			}
			record.ExecutionState = models.ResponseFailed
			result.Receipt.Status = models.ResponseFailed
			result.Receipt.Message = "block SID could not be recorded"
			return result, service.withAudit(ctx, request.Operator, "封禁主机", fmt.Sprintf("封禁 id=%d SID 写入失败", id), "失败", ErrResponseUnavailable)
		}
		record.SID = sid

		engineReceipt, rpcErr := service.rpc.Block(ctx, request.RequestID, trafficengine.BlockHostCommand{
			SourceIP: ipv4Number(ip), SourcePort: record.SourcePort, HostIPBlockType: record.HostIPBlockType,
			BlockDestinationRange: record.DestinationRange, DestinationPort: record.DestinationPort,
			SID: sid, PolicyName: record.PolicyName,
		})
		result.Receipt = executionReceipt(request.RequestID, models.ActionBlockIP, engineReceipt)
		record.ExecutionState = result.Receipt.Status
		switch result.Receipt.Status {
		case models.ResponseApplied:
			if err := service.audit(ctx, request.Operator, "封禁主机", fmt.Sprintf("封禁 id=%d sid=%d", id, sid), "成功"); err != nil {
				result.Receipt.Status = models.ResponseUnknown
				record.ExecutionState = models.ResponseUnknown
				return result, ErrResponseAudit
			}
			return result, nil
		case models.ResponseFailed:
			endedAt := service.now()
			if err := service.repository.MarkUnblocked(ctx, id, endedAt); err != nil {
				result.Receipt.Status = models.ResponseUnknown
				record.ExecutionState = models.ResponseUnknown
				return result, service.withAudit(ctx, request.Operator, "封禁主机", fmt.Sprintf("封禁 id=%d 补偿失败", id), "失败", errors.Join(ErrResponseEngine, ErrResponseUnavailable))
			}
			record.Active = false
			record.EndedAt = &endedAt
			return result, service.withAudit(ctx, request.Operator, "封禁主机", fmt.Sprintf("封禁 id=%d 引擎拒绝", id), "失败", ErrResponseEngine)
		default:
			baseErr := error(nil)
			if rpcErr != nil {
				baseErr = ErrResponseEngine
			}
			return result, service.withAudit(ctx, request.Operator, "封禁主机", fmt.Sprintf("封禁 id=%d 结果未知", id), "失败", baseErr)
		}
	})
}

func (service *Service) Unblock(
	ctx context.Context,
	id uint64,
	request models.UnblockRequest,
) (models.TrafficResponseResult, error) {
	if err := validateUnblockRequest(id, &request); err != nil {
		return models.TrafficResponseResult{}, err
	}
	action := fmt.Sprintf("unblock:%d:%s:%s", id, request.Operator, request.Reason)
	return service.idempotency.Execute(ctx, request.ControlRequestMeta, action, func() (models.TrafficResponseResult, error) {
		result := models.TrafficResponseResult{Receipt: models.ExecutionReceipt{
			RequestID: request.RequestID, Action: models.ActionUnblockIP, Status: models.ResponseRequested,
		}}
		record, err := service.repository.FindByID(ctx, id)
		if err != nil || record == nil || !record.Active {
			result.Receipt.Status = models.ResponseFailed
			result.Receipt.Message = "active block record was not found"
			return result, service.withAudit(ctx, request.Operator, "解禁主机", fmt.Sprintf("解禁 id=%d 记录不存在", id), "失败", ErrResponseNotFound)
		}
		result.Record = record
		if record.SID == 0 {
			result.Receipt.Status = models.ResponseFailed
			result.Receipt.Message = "active block record has no engine SID"
			return result, service.withAudit(ctx, request.Operator, "解禁主机", fmt.Sprintf("解禁 id=%d SID 缺失", id), "失败", ErrResponseUnavailable)
		}
		engineReceipt, rpcErr := service.rpc.Unblock(ctx, request.RequestID, record.SID)
		result.Receipt = executionReceipt(request.RequestID, models.ActionUnblockIP, engineReceipt)
		record.ExecutionState = result.Receipt.Status
		if result.Receipt.Status != models.ResponseApplied {
			baseErr := error(nil)
			if rpcErr != nil || result.Receipt.Status == models.ResponseFailed {
				baseErr = ErrResponseEngine
			}
			return result, service.withAudit(ctx, request.Operator, "解禁主机", fmt.Sprintf("解禁 id=%d 未确认", id), "失败", baseErr)
		}
		endedAt := service.now()
		if err := service.repository.MarkUnblocked(ctx, id, endedAt); err != nil {
			result.Receipt.Status = models.ResponseUnknown
			record.ExecutionState = models.ResponseUnknown
			return result, service.withAudit(ctx, request.Operator, "解禁主机", fmt.Sprintf("解禁 id=%d 状态更新失败", id), "失败", ErrResponseUnavailable)
		}
		record.Active = false
		record.EndedAt = &endedAt
		if err := service.audit(ctx, request.Operator, "解禁主机", fmt.Sprintf("解禁 id=%d sid=%d", id, record.SID), "成功"); err != nil {
			result.Receipt.Status = models.ResponseUnknown
			record.ExecutionState = models.ResponseUnknown
			return result, ErrResponseAudit
		}
		return result, nil
	})
}

func validateBlockRequest(request *models.BlockRequest) (netip.Addr, error) {
	request.IP = strings.TrimSpace(request.IP)
	request.Reason = strings.TrimSpace(request.Reason)
	request.Operator = strings.TrimSpace(request.Operator)
	ip, err := netip.ParseAddr(request.IP)
	if err != nil || !ip.Is4() || request.Reason == "" || len(request.Reason) > 64 ||
		request.Operator == "" || len(request.Operator) > 16 {
		return netip.Addr{}, ErrInvalidResponseRequest
	}
	return ip.Unmap(), nil
}

func boundedResponsePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

func validateUnblockRequest(id uint64, request *models.UnblockRequest) error {
	request.Reason = strings.TrimSpace(request.Reason)
	request.Operator = strings.TrimSpace(request.Operator)
	if id == 0 || request.Reason == "" || len(request.Reason) > 64 || request.Operator == "" || len(request.Operator) > 16 {
		return ErrInvalidResponseRequest
	}
	return nil
}

func executionReceipt(requestID string, action models.ResponseAction, receipt trafficengine.BlockReceipt) models.ExecutionReceipt {
	status := models.ResponseUnknown
	switch receipt.Outcome {
	case trafficengine.ReceiptApplied:
		status = models.ResponseApplied
	case trafficengine.ReceiptFailed:
		status = models.ResponseFailed
	}
	result := models.ExecutionReceipt{
		RequestID: requestID, Action: action, Status: status, EngineCode: receipt.EngineCode,
		Message: receipt.Message, ReceiptID: receipt.ReceiptID,
	}
	if status == models.ResponseApplied {
		now := time.Now()
		result.AppliedAt = &now
	}
	return result
}

func ipv4Number(ip netip.Addr) uint64 {
	bytes := ip.As4()
	return uint64(binary.BigEndian.Uint32(bytes[:]))
}

func (service *Service) audit(ctx context.Context, user, operation, content, status string) error {
	if err := service.repository.InsertAudit(ctx, responserepo.AuditRecord{
		UserName: user, Operation: operation, Content: content, Status: status,
	}); err != nil {
		return ErrResponseAudit
	}
	return nil
}

func (service *Service) withAudit(
	ctx context.Context,
	user, operation, content, status string,
	baseErr error,
) error {
	if auditErr := service.audit(ctx, user, operation, content, status); auditErr != nil {
		if baseErr == nil {
			return auditErr
		}
		return errors.Join(baseErr, auditErr)
	}
	return baseErr
}
