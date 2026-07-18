package whitelist

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	whitelistrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/whitelist"
)

const (
	whitelistIdempotencyPrefix = "traffic:whitelist:idempotency:"
	whitelistIdempotencyTTL    = int64((24 * time.Hour) / time.Second)
)

var (
	ErrWhitelistUnavailable        = errors.New("traffic whitelist unavailable")
	ErrWhitelistNotFound           = errors.New("traffic whitelist not found")
	ErrWhitelistReadOnly           = errors.New("traffic whitelist source encoding is read-only")
	ErrWhitelistPublishUnavailable = errors.New("traffic whitelist publish unavailable")
	ErrWhitelistAuditUnavailable   = errors.New("traffic whitelist audit unavailable")
	ErrWhitelistIdempotency        = errors.New("traffic whitelist idempotency unavailable")
)

type idempotencyStore interface {
	SetNX(context.Context, string, string, int64) (bool, error)
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, int64) error
}

type idempotencyRecord struct {
	ActionDigest string                                `json:"actionDigest"`
	Result       models.TrafficWhitelistMutationResult `json:"result"`
}

type Service struct {
	repository whitelistrepo.Repository
	store      idempotencyStore
}

func NewService(repository whitelistrepo.Repository, store idempotencyStore) *Service {
	return &Service{repository: repository, store: store}
}

func (service *Service) Search(ctx context.Context, query models.WhitelistQuery) (models.TrafficWhitelistPage, error) {
	query.Page, query.PageSize = boundedQueryPage(query.Page, query.PageSize)
	query.Keyword = strings.TrimSpace(query.Keyword)
	if !validQueryCategory(query.Category) || !validQueryTargetType(query.TargetType) {
		return models.TrafficWhitelistPage{}, ErrInvalidWhitelist
	}
	records, total, err := service.repository.Search(ctx, query)
	if err != nil {
		return models.TrafficWhitelistPage{}, fmt.Errorf("%w: search", ErrWhitelistUnavailable)
	}
	rows := make([]models.TrafficWhitelist, 0, len(records))
	for _, record := range records {
		rows = append(rows, ToModel(sourceFromRepository(record)))
	}
	return models.TrafficWhitelistPage{Rows: rows, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

// MatchesIP reports whether an address is covered by an exact IP, CIDR, or IP
// range in one of the requested product categories.
func (service *Service) MatchesIP(
	ctx context.Context,
	ip netip.Addr,
	categories ...models.WhitelistCategory,
) (bool, error) {
	ip = ip.Unmap()
	if !ip.IsValid() {
		return false, ErrInvalidWhitelist
	}
	for _, category := range categories {
		whiteType := categoryCode(category)
		if whiteType == 0 {
			return false, ErrInvalidWhitelist
		}
		records, err := service.repository.FindOverlaps(ctx, whitelistrepo.NormalizedTarget{
			WhiteType: whiteType, ThreatType: "ip",
		}, nil)
		if err != nil {
			return false, fmt.Errorf("%w: match IP", ErrWhitelistUnavailable)
		}
		for _, record := range records {
			model := ToModel(sourceFromRepository(record))
			if model.Category != category || model.TargetType != models.WhitelistTargetIP {
				continue
			}
			_, start, end, err := normalizeIPTarget(model.Target)
			if err != nil {
				return false, fmt.Errorf("%w: invalid stored IP target", ErrWhitelistUnavailable)
			}
			if ip.BitLen() == start.BitLen() && start.Compare(ip) <= 0 && ip.Compare(end) <= 0 {
				return true, nil
			}
		}
	}
	return false, nil
}

func (service *Service) Create(
	ctx context.Context,
	actor string,
	request models.TrafficWhitelistWriteRequest,
) (models.TrafficWhitelistMutationResult, error) {
	normalized, target, err := ValidateWriteRequest(request)
	if err != nil {
		return models.TrafficWhitelistMutationResult{}, err
	}
	action, err := mutationDigestInput("create", 0, actor, normalized)
	if err != nil {
		return models.TrafficWhitelistMutationResult{}, ErrInvalidWhitelist
	}
	return service.executeIdempotent(ctx, normalized.ControlRequestMeta, action, func() (models.TrafficWhitelistMutationResult, error) {
		result := models.TrafficWhitelistMutationResult{RequestID: normalized.RequestID, PublishStatus: models.ApplyFailed}
		err := service.repository.WithTransaction(ctx, func(repository whitelistrepo.Repository) error {
			source, err := ToRecord(normalized)
			if err != nil {
				return err
			}
			source.UserName = strings.TrimSpace(actor)
			if err := checkRepositoryOverlaps(ctx, repository, target, source, nil); err != nil {
				return err
			}
			id, err := repository.Create(ctx, repositoryFromSource(source))
			if err != nil {
				return fmt.Errorf("%w: create", ErrWhitelistUnavailable)
			}
			if err := publish(ctx, repository, source.WhiteType); err != nil {
				return err
			}
			if err := repository.Audit(ctx, whitelistrepo.AuditRecord{
				UserName: actor, Operation: "白名单新增", Content: fmt.Sprintf("新增 category=%s id=%d", normalized.Category, id), Status: "成功",
			}); err != nil {
				return fmt.Errorf("%w: create audit", ErrWhitelistAuditUnavailable)
			}
			created, err := repository.FindByID(ctx, id)
			if err != nil {
				return fmt.Errorf("%w: reload created record", ErrWhitelistUnavailable)
			}
			model := ToModel(sourceFromRepository(*created))
			result.Record = &model
			return nil
		})
		if err != nil {
			return result, err
		}
		result.PublishStatus = models.ApplySubmitted
		return result, nil
	})
}

func (service *Service) Update(
	ctx context.Context,
	actor string,
	id uint64,
	request models.TrafficWhitelistWriteRequest,
) (models.TrafficWhitelistMutationResult, error) {
	if id == 0 {
		return models.TrafficWhitelistMutationResult{}, ErrInvalidWhitelist
	}
	normalized, target, err := ValidateWriteRequest(request)
	if err != nil {
		return models.TrafficWhitelistMutationResult{}, err
	}
	action, err := mutationDigestInput("update", id, actor, normalized)
	if err != nil {
		return models.TrafficWhitelistMutationResult{}, ErrInvalidWhitelist
	}
	return service.executeIdempotent(ctx, normalized.ControlRequestMeta, action, func() (models.TrafficWhitelistMutationResult, error) {
		result := models.TrafficWhitelistMutationResult{RequestID: normalized.RequestID, PublishStatus: models.ApplyFailed}
		err := service.repository.WithTransaction(ctx, func(repository whitelistrepo.Repository) error {
			old, err := findEditable(ctx, repository, id)
			if err != nil {
				return err
			}
			source, err := ToRecord(normalized)
			if err != nil {
				return err
			}
			source.ID = id
			source.UserName = strings.TrimSpace(actor)
			if err := checkRepositoryOverlaps(ctx, repository, target, source, &id); err != nil {
				return err
			}
			if err := repository.Update(ctx, id, repositoryFromSource(source)); err != nil {
				if errors.Is(err, whitelistrepo.ErrWriteConflict) {
					return ErrWhitelistNotFound
				}
				return fmt.Errorf("%w: update", ErrWhitelistUnavailable)
			}
			if err := publish(ctx, repository, old.WhiteType); err != nil {
				return err
			}
			if publishInfoType(old.WhiteType) != publishInfoType(source.WhiteType) {
				if err := publish(ctx, repository, source.WhiteType); err != nil {
					return err
				}
			}
			if err := repository.Audit(ctx, whitelistrepo.AuditRecord{
				UserName: actor, Operation: "白名单编辑", Content: fmt.Sprintf("编辑 id=%d", id), Status: "成功",
			}); err != nil {
				return fmt.Errorf("%w: update audit", ErrWhitelistAuditUnavailable)
			}
			updated, err := repository.FindByID(ctx, id)
			if err != nil {
				return fmt.Errorf("%w: reload updated record", ErrWhitelistUnavailable)
			}
			model := ToModel(sourceFromRepository(*updated))
			result.Record = &model
			return nil
		})
		if err != nil {
			return result, err
		}
		result.PublishStatus = models.ApplySubmitted
		return result, nil
	})
}

func (service *Service) Delete(
	ctx context.Context,
	actor string,
	id uint64,
	meta models.ControlRequestMeta,
) (models.TrafficWhitelistMutationResult, error) {
	if id == 0 {
		return models.TrafficWhitelistMutationResult{}, ErrInvalidWhitelist
	}
	action := fmt.Sprintf("delete:%d:%s", id, strings.TrimSpace(actor))
	return service.executeIdempotent(ctx, meta, action, func() (models.TrafficWhitelistMutationResult, error) {
		result := models.TrafficWhitelistMutationResult{RequestID: strings.TrimSpace(meta.RequestID), PublishStatus: models.ApplyFailed}
		err := service.repository.WithTransaction(ctx, func(repository whitelistrepo.Repository) error {
			old, err := findEditable(ctx, repository, id)
			if err != nil {
				return err
			}
			if err := repository.Delete(ctx, id); err != nil {
				if errors.Is(err, whitelistrepo.ErrWriteConflict) {
					return ErrWhitelistNotFound
				}
				return fmt.Errorf("%w: delete", ErrWhitelistUnavailable)
			}
			if err := publish(ctx, repository, old.WhiteType); err != nil {
				return err
			}
			if err := repository.Audit(ctx, whitelistrepo.AuditRecord{
				UserName: actor, Operation: "白名单删除", Content: fmt.Sprintf("删除 id=%d", id), Status: "成功",
			}); err != nil {
				return fmt.Errorf("%w: delete audit", ErrWhitelistAuditUnavailable)
			}
			model := ToModel(sourceFromRepository(*old))
			result.Record = &model
			return nil
		})
		if err != nil {
			return result, err
		}
		result.PublishStatus = models.ApplySubmitted
		return result, nil
	})
}

func (service *Service) executeIdempotent(
	ctx context.Context,
	meta models.ControlRequestMeta,
	action string,
	operation func() (models.TrafficWhitelistMutationResult, error),
) (models.TrafficWhitelistMutationResult, error) {
	requestID := strings.TrimSpace(meta.RequestID)
	keyPart := strings.TrimSpace(meta.IdempotencyKey)
	if requestID == "" || keyPart == "" || len(requestID) > 128 || len(keyPart) > 128 {
		return models.TrafficWhitelistMutationResult{}, ErrInvalidWhitelist
	}
	if service == nil || service.store == nil {
		return models.TrafficWhitelistMutationResult{}, ErrWhitelistIdempotency
	}
	digest := digestAction(action)
	key := whitelistIdempotencyPrefix + keyPart
	initial, _ := json.Marshal(idempotencyRecord{
		ActionDigest: digest,
		Result:       models.TrafficWhitelistMutationResult{RequestID: requestID, PublishStatus: models.ApplyUnknown},
	})
	acquired, err := service.store.SetNX(ctx, key, string(initial), whitelistIdempotencyTTL)
	if err != nil {
		return models.TrafficWhitelistMutationResult{}, fmt.Errorf("%w: acquire", ErrWhitelistIdempotency)
	}
	if !acquired {
		return service.replay(ctx, key, digest)
	}

	result, operationErr := operation()
	encoded, err := json.Marshal(idempotencyRecord{ActionDigest: digest, Result: result})
	if err != nil {
		return models.TrafficWhitelistMutationResult{RequestID: requestID, PublishStatus: models.ApplyUnknown}, fmt.Errorf("%w: encode", ErrWhitelistIdempotency)
	}
	if err := service.store.Set(ctx, key, string(encoded), whitelistIdempotencyTTL); err != nil {
		return models.TrafficWhitelistMutationResult{RequestID: requestID, PublishStatus: models.ApplyUnknown}, fmt.Errorf("%w: persist", ErrWhitelistIdempotency)
	}
	return result, operationErr
}

func (service *Service) replay(ctx context.Context, key, digest string) (models.TrafficWhitelistMutationResult, error) {
	encoded, err := service.store.Get(ctx, key)
	if err != nil {
		return models.TrafficWhitelistMutationResult{}, fmt.Errorf("%w: load", ErrWhitelistIdempotency)
	}
	var existing idempotencyRecord
	if err := json.Unmarshal([]byte(encoded), &existing); err != nil {
		return models.TrafficWhitelistMutationResult{}, fmt.Errorf("%w: decode", ErrWhitelistIdempotency)
	}
	if existing.ActionDigest != digest {
		return models.TrafficWhitelistMutationResult{}, models.ErrIdempotencyConflict
	}
	return existing.Result, nil
}

func checkRepositoryOverlaps(
	ctx context.Context,
	repository whitelistrepo.Repository,
	target NormalizedTarget,
	source SourceRecord,
	excludeID *uint64,
) error {
	records, err := repository.FindOverlaps(ctx, whitelistrepo.NormalizedTarget{WhiteType: source.WhiteType, ThreatType: source.ThreatType}, excludeID)
	if err != nil {
		return fmt.Errorf("%w: overlap lookup", ErrWhitelistUnavailable)
	}
	modelsToCheck := make([]models.TrafficWhitelist, 0, len(records))
	for _, record := range records {
		modelsToCheck = append(modelsToCheck, ToModel(sourceFromRepository(record)))
	}
	return ValidateNoOverlap(target, modelsToCheck, excludeID)
}

func findEditable(ctx context.Context, repository whitelistrepo.Repository, id uint64) (*whitelistrepo.Record, error) {
	record, err := repository.FindByID(ctx, id)
	if errors.Is(err, whitelistrepo.ErrNotFound) {
		return nil, ErrWhitelistNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: find record", ErrWhitelistUnavailable)
	}
	if !ToModel(sourceFromRepository(*record)).Editable {
		return nil, ErrWhitelistReadOnly
	}
	return record, nil
}

func publish(ctx context.Context, repository whitelistrepo.Repository, whiteType int) error {
	if err := repository.Publish(ctx, whitelistrepo.PublishRecord{InfoType: publishInfoType(whiteType)}); err != nil {
		return fmt.Errorf("%w: record submission", ErrWhitelistPublishUnavailable)
	}
	return nil
}

func publishInfoType(whiteType int) string {
	if whiteType == 3 {
		return whitelistrepo.PublishGlobalWhiteList
	}
	return whitelistrepo.PublishAuditStrategyWhiteIssued
}

func sourceFromRepository(record whitelistrepo.Record) SourceRecord {
	return SourceRecord{
		ID: record.ID, Value: record.Value, UserName: record.UserName, CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt, Remark: record.Remark, ThreatType: record.ThreatType,
		ThreatTypeSub: record.ThreatTypeSub, WhiteType: record.WhiteType,
	}
}

func repositoryFromSource(record SourceRecord) whitelistrepo.Record {
	return whitelistrepo.Record{
		ID: record.ID, Value: record.Value, UserName: record.UserName, CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt, Remark: record.Remark, ThreatType: record.ThreatType,
		ThreatTypeSub: record.ThreatTypeSub, WhiteType: record.WhiteType,
	}
}

func mutationDigestInput(operation string, id uint64, actor string, request models.TrafficWhitelistWriteRequest) (string, error) {
	payload := struct {
		Operation      string                     `json:"operation"`
		ID             uint64                     `json:"id"`
		Actor          string                     `json:"actor"`
		Category       models.WhitelistCategory   `json:"category"`
		Direction      models.WhitelistDirection  `json:"direction"`
		TargetType     models.WhitelistTargetType `json:"targetType"`
		Target         string                     `json:"target"`
		DomainWildcard bool                       `json:"domainWildcard"`
		Remark         string                     `json:"remark"`
	}{operation, id, strings.TrimSpace(actor), request.Category, request.Direction, request.TargetType, request.Target, request.DomainWildcard, request.Remark}
	encoded, err := json.Marshal(payload)
	return string(encoded), err
}

func digestAction(action string) string {
	sum := sha256.Sum256([]byte(action))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func boundedQueryPage(page, pageSize int) (int, int) {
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

func validQueryCategory(category models.WhitelistCategory) bool {
	return category == "" || category == models.WhitelistTargetIntelligence ||
		category == models.WhitelistInternalAssetIP || category == models.WhitelistMonitoredIPRange
}

func validQueryTargetType(targetType models.WhitelistTargetType) bool {
	return targetType == "" || targetType == models.WhitelistTargetIP ||
		targetType == models.WhitelistTargetDomain || targetType == models.WhitelistTargetURL
}
