package control

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	controlrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/control"
)

const (
	maxRulePackageBytes  = int64(500 << 20)
	maxIntelligenceBytes = int64(600 << 20)
	maxTempRules         = 100
	slIntelBatchSize     = 1000
)

var (
	ErrKnowledgeUnavailable = errors.New("traffic knowledge service unavailable")
	ErrKnowledgeNotFound    = errors.New("traffic knowledge record not found")
	ErrInvalidKnowledgeFile = errors.New("invalid traffic knowledge file")
	ErrTempRuleLimit        = errors.New("temporary traffic rule limit reached")
	ErrDuplicateTempRule    = errors.New("temporary traffic rule already exists")

	suricataSIDPattern = regexp.MustCompile(`(?i)sid\s*:\s*(\d+)`)
	suricataGIDPattern = regexp.MustCompile(`(?i)gid\s*:\s*(\d+)`)
)

type KnowledgeService struct {
	repository  controlrepo.KnowledgeRepository
	rpc         rpcClient
	idempotency *Idempotency
	files       *trafficengine.FileStore
}

func NewKnowledgeService(
	repository controlrepo.KnowledgeRepository,
	rpc rpcClient,
	idempotency *Idempotency,
	files *trafficengine.FileStore,
) *KnowledgeService {
	return &KnowledgeService{repository: repository, rpc: rpc, idempotency: idempotency, files: files}
}

func (service *KnowledgeService) ListPackages(ctx context.Context) ([]models.TrafficKnowledgePackage, error) {
	records, err := service.repository.ListPackages(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: list packages", ErrKnowledgeUnavailable)
	}
	items := make([]models.TrafficKnowledgePackage, 0, len(records))
	for _, record := range records {
		items = append(items, mapPackage(record))
	}
	return items, nil
}

func (service *KnowledgeService) UpdatePackage(
	ctx context.Context,
	actor string,
	id uint64,
	request models.TrafficStatusUpdateRequest,
) (models.ControlResult, error) {
	record, err := service.repository.FindPackage(ctx, id)
	if errors.Is(err, controlrepo.ErrNotFound) {
		return models.ControlResult{}, ErrKnowledgeNotFound
	}
	if err != nil {
		return models.ControlResult{}, fmt.Errorf("%w: find package", ErrKnowledgeUnavailable)
	}
	path, infoType, ok := knowledgeRPC(record.Type)
	if !ok {
		return models.ControlResult{}, ErrInvalidControlRequest
	}
	desired := statusText(request.Enabled)
	action := fmt.Sprintf("knowledge-package:%s:%d:%s", actor, id, desired)
	return service.idempotency.Execute(ctx, request.ControlRequestMeta, action, func() (models.ControlResult, error) {
		result := models.ControlResult{RequestID: request.RequestID, DesiredStatus: desired, AppliedStatus: "unknown"}
		if err := service.repository.UpdatePackageStatus(ctx, id, request.Enabled); err != nil {
			result.ApplyStatus = models.ApplyFailed
			result.Message = "package desired state could not be recorded"
			return result, fmt.Errorf("%w: update package", ErrKnowledgeUnavailable)
		}
		_, rpcErr := service.rpc.Post(ctx, request.RequestID, path, struct{}{})
		if rpcErr != nil {
			result.ApplyStatus, result.Message = rpcFailure(rpcErr)
			_ = service.audit(ctx, actor, "知识包启停", fmt.Sprintf("package %d", id), "失败")
			return result, nil
		}
		payload, _ := json.Marshal(map[string]any{"packageId": id, "enabled": request.Enabled})
		if err := service.repository.PublishConfig(ctx, infoType, payload); err != nil {
			result.ApplyStatus = models.ApplyUnknown
			result.Message = "package applied but publication is unconfirmed"
			return result, fmt.Errorf("%w: publish package", ErrKnowledgeUnavailable)
		}
		if err := service.audit(ctx, actor, "知识包启停", fmt.Sprintf("package %d", id), "成功"); err != nil {
			result.ApplyStatus = models.ApplyUnknown
			return result, ErrAuditUnavailable
		}
		result.AppliedStatus = desired
		result.ApplyStatus = models.ApplyApplied
		result.Message = "engine confirmed the package state"
		return result, nil
	})
}

func (service *KnowledgeService) DeletePackage(
	ctx context.Context,
	actor string,
	id uint64,
	meta models.ControlRequestMeta,
) (models.ControlResult, error) {
	record, err := service.repository.FindPackage(ctx, id)
	if errors.Is(err, controlrepo.ErrNotFound) {
		return models.ControlResult{}, ErrKnowledgeNotFound
	}
	if err != nil {
		return models.ControlResult{}, fmt.Errorf("%w: find package", ErrKnowledgeUnavailable)
	}
	path, infoType, ok := knowledgeRPC(record.Type)
	if !ok {
		return models.ControlResult{}, ErrInvalidControlRequest
	}
	action := fmt.Sprintf("knowledge-package-delete:%s:%d", actor, id)
	return service.idempotency.Execute(ctx, meta, action, func() (models.ControlResult, error) {
		result := models.ControlResult{RequestID: meta.RequestID, DesiredStatus: "deleted", AppliedStatus: "unknown"}
		if err := service.repository.DeletePackage(ctx, id); err != nil {
			result.ApplyStatus = models.ApplyFailed
			return result, fmt.Errorf("%w: delete package row", ErrKnowledgeUnavailable)
		}
		if err := service.files.DeleteFile(record.Filename); err != nil {
			result.ApplyStatus = models.ApplyUnknown
			result.Message = "package row deleted but file deletion failed"
			return result, fmt.Errorf("%w: delete package file", ErrKnowledgeUnavailable)
		}
		_, rpcErr := service.rpc.Post(ctx, meta.RequestID, path, struct{}{})
		if rpcErr != nil {
			result.ApplyStatus, result.Message = rpcFailure(rpcErr)
			return result, nil
		}
		payload, _ := json.Marshal(map[string]any{"packageId": id, "deleted": true})
		if err := service.repository.PublishConfig(ctx, infoType, payload); err != nil {
			result.ApplyStatus = models.ApplyUnknown
			return result, fmt.Errorf("%w: publish package deletion", ErrKnowledgeUnavailable)
		}
		if err := service.audit(ctx, actor, "知识包删除", fmt.Sprintf("package %d", id), "成功"); err != nil {
			result.ApplyStatus = models.ApplyUnknown
			return result, ErrAuditUnavailable
		}
		result.AppliedStatus = "deleted"
		result.ApplyStatus = models.ApplyApplied
		return result, nil
	})
}

func (service *KnowledgeService) ImportSuricata(
	ctx context.Context,
	actor string,
	reader io.Reader,
	originalName string,
	meta models.ControlRequestMeta,
) (models.TrafficKnowledgeImportResult, error) {
	var importResult models.TrafficKnowledgeImportResult
	action := fmt.Sprintf("suricata-import:%s:%s", actor, originalName)
	controlResult, err := service.idempotency.Execute(ctx, meta, action, func() (models.ControlResult, error) {
		result, detailErr := service.importSuricata(ctx, actor, reader, originalName, meta.RequestID, &importResult)
		return result, detailErr
	})
	importResult.ControlResult = controlResult
	return importResult, err
}

func (service *KnowledgeService) importSuricata(
	ctx context.Context,
	actor string,
	reader io.Reader,
	originalName, requestID string,
	importResult *models.TrafficKnowledgeImportResult,
) (models.ControlResult, error) {
	result := models.ControlResult{RequestID: requestID, DesiredStatus: "imported", AppliedStatus: "unknown"}
	stored, err := service.files.StoreUpload(reader, originalName, maxRulePackageBytes)
	if err != nil {
		result.ApplyStatus = models.ApplyFailed
		return result, fmt.Errorf("%w: store Suricata package", ErrInvalidKnowledgeFile)
	}
	importResult.Filename, importResult.SHA256, importResult.Size = stored.RelativePath, stored.SHA256, stored.Size
	keepFile := false
	defer func() {
		if !keepFile {
			_ = service.files.DeleteFile(stored.RelativePath)
		}
	}()

	records, err := parseSuricataFile(filepath.Join(service.files.Root(), filepath.FromSlash(stored.RelativePath)))
	if err != nil {
		result.ApplyStatus = models.ApplyFailed
		return result, err
	}
	importResult.ImportedRows = int64(len(records))
	if err := service.repository.UpsertSuricataRules(ctx, records); err != nil {
		result.ApplyStatus = models.ApplyFailed
		return result, fmt.Errorf("%w: upsert Suricata rules", ErrKnowledgeUnavailable)
	}
	packageID, err := service.repository.InsertPackage(ctx, controlrepo.PackageRecord{
		Filename: stored.RelativePath, Type: 3, Enabled: true, RuleCount: len(records), Status: "SUBMITTED", UserName: actor,
	})
	if err != nil {
		result.ApplyStatus = models.ApplyFailed
		return result, fmt.Errorf("%w: insert Suricata package", ErrKnowledgeUnavailable)
	}
	_, rpcErr := service.rpc.Post(ctx, requestID, trafficengine.PathSuricataRule, struct{}{})
	if rpcErr != nil {
		result.ApplyStatus, result.Message = rpcFailure(rpcErr)
		_ = service.repository.UpdatePackageResult(ctx, packageID, string(result.ApplyStatus), len(records))
		_ = service.audit(ctx, actor, "Suricata 规则导入", originalName, "失败")
		return result, nil
	}
	payload, _ := json.Marshal(map[string]any{"packageId": packageID, "sha256": stored.SHA256})
	if err := service.repository.PublishConfig(ctx, "rules_open", payload); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		return result, fmt.Errorf("%w: publish Suricata package", ErrKnowledgeUnavailable)
	}
	if err := service.repository.UpdatePackageResult(ctx, packageID, "APPLIED", len(records)); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		return result, fmt.Errorf("%w: record Suricata result", ErrKnowledgeUnavailable)
	}
	if err := service.audit(ctx, actor, "Suricata 规则导入", originalName, "成功"); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		return result, ErrAuditUnavailable
	}
	keepFile = true
	result.AppliedStatus = "imported"
	result.ApplyStatus = models.ApplyApplied
	result.Message = "Suricata rules applied"
	return result, nil
}

func (service *KnowledgeService) ImportSlIntel(
	ctx context.Context,
	actor string,
	reader io.Reader,
	originalName string,
	meta models.ControlRequestMeta,
) (models.TrafficKnowledgeImportResult, error) {
	var importResult models.TrafficKnowledgeImportResult
	action := fmt.Sprintf("slintel-import:%s:%s", actor, originalName)
	controlResult, err := service.idempotency.Execute(ctx, meta, action, func() (models.ControlResult, error) {
		result, detailErr := service.importSlIntel(ctx, actor, reader, originalName, meta.RequestID, &importResult)
		return result, detailErr
	})
	importResult.ControlResult = controlResult
	return importResult, err
}

func (service *KnowledgeService) importSlIntel(
	ctx context.Context,
	actor string,
	reader io.Reader,
	originalName, requestID string,
	importResult *models.TrafficKnowledgeImportResult,
) (models.ControlResult, error) {
	result := models.ControlResult{RequestID: requestID, DesiredStatus: "imported", AppliedStatus: "unknown"}
	stored, err := service.files.StoreUpload(reader, originalName, maxIntelligenceBytes)
	if err != nil {
		result.ApplyStatus = models.ApplyFailed
		return result, fmt.Errorf("%w: store intelligence package", ErrInvalidKnowledgeFile)
	}
	importResult.Filename, importResult.SHA256, importResult.Size = stored.RelativePath, stored.SHA256, stored.Size
	keepFile := false
	defer func() {
		if !keepFile {
			_ = service.files.DeleteFile(stored.RelativePath)
		}
	}()

	count, err := service.insertSlIntelCSV(ctx, filepath.Join(service.files.Root(), filepath.FromSlash(stored.RelativePath)))
	if err != nil {
		result.ApplyStatus = models.ApplyFailed
		return result, err
	}
	importResult.ImportedRows = int64(count)
	packageID, err := service.repository.InsertPackage(ctx, controlrepo.PackageRecord{
		Filename: stored.RelativePath, Type: 2, Enabled: true, RuleCount: count, Status: "SUBMITTED", UserName: actor,
	})
	if err != nil {
		result.ApplyStatus = models.ApplyFailed
		return result, fmt.Errorf("%w: insert intelligence package", ErrKnowledgeUnavailable)
	}
	_, rpcErr := service.rpc.Post(ctx, requestID, trafficengine.PathCustomRule, struct{}{})
	if rpcErr != nil {
		result.ApplyStatus, result.Message = rpcFailure(rpcErr)
		_ = service.repository.UpdatePackageResult(ctx, packageID, string(result.ApplyStatus), count)
		return result, nil
	}
	payload, _ := json.Marshal(map[string]any{"packageId": packageID, "sha256": stored.SHA256})
	if err := service.repository.PublishConfig(ctx, "trojan_customself_api", payload); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		return result, fmt.Errorf("%w: publish intelligence package", ErrKnowledgeUnavailable)
	}
	if err := service.repository.UpdatePackageResult(ctx, packageID, "APPLIED", count); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		return result, fmt.Errorf("%w: record intelligence result", ErrKnowledgeUnavailable)
	}
	if err := service.audit(ctx, actor, "情报导入", originalName, "成功"); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		return result, ErrAuditUnavailable
	}
	keepFile = true
	result.AppliedStatus = "imported"
	result.ApplyStatus = models.ApplyApplied
	result.Message = "intelligence applied"
	return result, nil
}

func (service *KnowledgeService) insertSlIntelCSV(ctx context.Context, path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("%w: open intelligence file", ErrInvalidKnowledgeFile)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	batch := make([]controlrepo.SlIntelRecord, 0, slIntelBatchSize)
	total := 0
	first := true
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return total, fmt.Errorf("%w: parse intelligence CSV", ErrInvalidKnowledgeFile)
		}
		if first && len(row) > 0 && strings.EqualFold(strings.TrimSpace(row[0]), "risk_level") {
			first = false
			continue
		}
		first = false
		if len(row) != 12 {
			return total, fmt.Errorf("%w: intelligence row must contain 12 columns", ErrInvalidKnowledgeFile)
		}
		for index := range row {
			row[index] = strings.TrimSpace(row[index])
		}
		batch = append(batch, controlrepo.SlIntelRecord{
			RiskLevel: row[0], ThreatList: row[1], InfoName: row[2], Time: row[3], InfoType: row[4], InfoDirection: row[5],
			PortList: row[6], Provider: row[7], Detail: row[8], Confidence: row[9], Source: row[10], MitreAttack: row[11],
		})
		if len(batch) == slIntelBatchSize {
			if err := service.repository.InsertSlIntelBatch(ctx, batch); err != nil {
				return total, fmt.Errorf("%w: insert intelligence batch", ErrKnowledgeUnavailable)
			}
			total += len(batch)
			batch = make([]controlrepo.SlIntelRecord, 0, slIntelBatchSize)
		}
	}
	if len(batch) > 0 {
		if err := service.repository.InsertSlIntelBatch(ctx, batch); err != nil {
			return total, fmt.Errorf("%w: insert intelligence batch", ErrKnowledgeUnavailable)
		}
		total += len(batch)
	}
	if total == 0 {
		return 0, ErrInvalidKnowledgeFile
	}
	return total, nil
}

func (service *KnowledgeService) ListTempRules(ctx context.Context) ([]models.TrafficTempRule, error) {
	records, err := service.repository.ListTempRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: list temporary rules", ErrKnowledgeUnavailable)
	}
	items := make([]models.TrafficTempRule, 0, len(records))
	for _, record := range records {
		items = append(items, mapTempRule(record))
	}
	return items, nil
}

func (service *KnowledgeService) AddTempRule(
	ctx context.Context,
	actor string,
	request models.TrafficTempRuleCreateRequest,
) (models.ControlResult, error) {
	info := strings.TrimSpace(request.Info)
	protocol := strings.TrimSpace(request.Protocol)
	if info == "" || protocol == "" {
		return models.ControlResult{}, ErrInvalidControlRequest
	}
	action := fmt.Sprintf("temp-rule-add:%s:%s:%s", actor, protocol, info)
	return service.idempotency.Execute(ctx, request.ControlRequestMeta, action, func() (models.ControlResult, error) {
		result := models.ControlResult{RequestID: request.RequestID, DesiredStatus: "enabled", AppliedStatus: "unknown"}
		count, err := service.repository.CountActiveTempRules(ctx)
		if err != nil {
			result.ApplyStatus = models.ApplyFailed
			return result, fmt.Errorf("%w: count temporary rules", ErrKnowledgeUnavailable)
		}
		if count >= maxTempRules {
			result.ApplyStatus = models.ApplyFailed
			return result, ErrTempRuleLimit
		}
		existing, err := service.repository.CountExistingTempRule(ctx, info, protocol)
		if err != nil {
			result.ApplyStatus = models.ApplyFailed
			return result, fmt.Errorf("%w: check temporary rule", ErrKnowledgeUnavailable)
		}
		if existing > 0 {
			result.ApplyStatus = models.ApplyFailed
			return result, ErrDuplicateTempRule
		}
		id, err := service.repository.InsertTempRule(ctx, controlrepo.TempRuleRecord{Info: info, Protocol: protocol, Port: request.Port, Remark: request.Remark})
		if err != nil {
			result.ApplyStatus = models.ApplyFailed
			return result, fmt.Errorf("%w: insert temporary rule", ErrKnowledgeUnavailable)
		}
		return service.applyTempRule(ctx, actor, request.RequestID, id, "新增临时规则", result, func() { _ = service.repository.SoftDeleteTempRule(ctx, id) })
	})
}

func (service *KnowledgeService) RestoreTempRule(
	ctx context.Context,
	actor string,
	id uint64,
	meta models.ControlRequestMeta,
) (models.ControlResult, error) {
	if id == 0 {
		return models.ControlResult{}, ErrInvalidControlRequest
	}
	action := fmt.Sprintf("temp-rule-restore:%s:%d", actor, id)
	return service.idempotency.Execute(ctx, meta, action, func() (models.ControlResult, error) {
		result := models.ControlResult{RequestID: meta.RequestID, DesiredStatus: "enabled", AppliedStatus: "unknown"}
		count, err := service.repository.CountActiveTempRules(ctx)
		if err != nil {
			result.ApplyStatus = models.ApplyFailed
			return result, fmt.Errorf("%w: count temporary rules", ErrKnowledgeUnavailable)
		}
		if count >= maxTempRules {
			result.ApplyStatus = models.ApplyFailed
			return result, ErrTempRuleLimit
		}
		if err := service.repository.RestoreTempRule(ctx, id); err != nil {
			result.ApplyStatus = models.ApplyFailed
			return result, fmt.Errorf("%w: restore temporary rule", ErrKnowledgeUnavailable)
		}
		return service.applyTempRule(ctx, actor, meta.RequestID, id, "恢复临时规则", result, func() { _ = service.repository.SoftDeleteTempRule(ctx, id) })
	})
}

func (service *KnowledgeService) UpdateTempRule(
	ctx context.Context,
	actor string,
	id uint64,
	request models.TrafficStatusUpdateRequest,
) (models.ControlResult, error) {
	desired := statusText(request.Enabled)
	action := fmt.Sprintf("temp-rule-status:%s:%d:%s", actor, id, desired)
	return service.idempotency.Execute(ctx, request.ControlRequestMeta, action, func() (models.ControlResult, error) {
		result := models.ControlResult{RequestID: request.RequestID, DesiredStatus: desired, AppliedStatus: "unknown"}
		if err := service.repository.UpdateTempRuleStatus(ctx, id, request.Enabled); err != nil {
			result.ApplyStatus = models.ApplyFailed
			return result, fmt.Errorf("%w: update temporary rule", ErrKnowledgeUnavailable)
		}
		return service.applyTempRule(ctx, actor, request.RequestID, id, "临时规则启停", result, nil)
	})
}

func (service *KnowledgeService) DeleteTempRule(
	ctx context.Context,
	actor string,
	id uint64,
	meta models.ControlRequestMeta,
) (models.ControlResult, error) {
	action := fmt.Sprintf("temp-rule-delete:%s:%d", actor, id)
	return service.idempotency.Execute(ctx, meta, action, func() (models.ControlResult, error) {
		result := models.ControlResult{RequestID: meta.RequestID, DesiredStatus: "deleted", AppliedStatus: "unknown"}
		if err := service.repository.SoftDeleteTempRule(ctx, id); err != nil {
			result.ApplyStatus = models.ApplyFailed
			return result, fmt.Errorf("%w: delete temporary rule", ErrKnowledgeUnavailable)
		}
		return service.applyTempRule(ctx, actor, meta.RequestID, id, "删除临时规则", result, nil)
	})
}

func (service *KnowledgeService) applyTempRule(
	ctx context.Context,
	actor, requestID string,
	id uint64,
	operation string,
	result models.ControlResult,
	rollback func(),
) (models.ControlResult, error) {
	_, rpcErr := service.rpc.Post(ctx, requestID, trafficengine.PathCustomRule, struct{}{})
	if rpcErr != nil {
		if rollback != nil {
			rollback()
		}
		result.ApplyStatus, result.Message = rpcFailure(rpcErr)
		_ = service.audit(ctx, actor, operation, fmt.Sprintf("temp rule %d", id), "失败")
		return result, nil
	}
	payload, _ := json.Marshal(map[string]any{"tempRuleId": id})
	if err := service.repository.PublishConfig(ctx, "trojan_customself_api", payload); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		return result, fmt.Errorf("%w: publish temporary rule", ErrKnowledgeUnavailable)
	}
	if err := service.audit(ctx, actor, operation, fmt.Sprintf("temp rule %d", id), "成功"); err != nil {
		result.ApplyStatus = models.ApplyUnknown
		return result, ErrAuditUnavailable
	}
	result.AppliedStatus = result.DesiredStatus
	result.ApplyStatus = models.ApplyApplied
	result.Message = "temporary rule applied"
	return result, nil
}

func (service *KnowledgeService) audit(ctx context.Context, actor, operation, content, status string) error {
	if err := service.repository.InsertAudit(ctx, controlrepo.AuditRecord{UserName: actor, Operation: operation, Content: content, Status: status}); err != nil {
		return ErrAuditUnavailable
	}
	return nil
}

func parseSuricataFile(path string) ([]controlrepo.SuricataRuleRecord, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: open Suricata file", ErrInvalidKnowledgeFile)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	records := make([]controlrepo.SuricataRuleRecord, 0)
	seen := make(map[uint64]struct{})
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		enabled := !strings.HasPrefix(line, "#")
		if !enabled {
			line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		}
		if !validSuricataAction(line) {
			continue
		}
		sidMatch := suricataSIDPattern.FindStringSubmatch(line)
		if len(sidMatch) != 2 {
			continue
		}
		sid, err := strconv.ParseUint(sidMatch[1], 10, 64)
		if err != nil || sid == 0 {
			return nil, ErrInvalidKnowledgeFile
		}
		if _, exists := seen[sid]; exists {
			return nil, fmt.Errorf("%w: duplicate SID %d", ErrInvalidKnowledgeFile, sid)
		}
		seen[sid] = struct{}{}
		gid := uint64(0)
		if gidMatch := suricataGIDPattern.FindStringSubmatch(line); len(gidMatch) == 2 {
			gid, _ = strconv.ParseUint(gidMatch[1], 10, 64)
		}
		records = append(records, controlrepo.SuricataRuleRecord{Source: "upload", SID: sid, GID: gid, Detail: line, Enabled: enabled})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%w: scan Suricata file", ErrInvalidKnowledgeFile)
	}
	if len(records) == 0 {
		return nil, ErrInvalidKnowledgeFile
	}
	return records, nil
}

func validSuricataAction(line string) bool {
	for _, prefix := range []string{"alert ", "drop ", "reject ", "pass "} {
		if strings.HasPrefix(strings.ToLower(line), prefix) {
			return true
		}
	}
	return false
}

func knowledgeRPC(packageType int) (string, string, bool) {
	switch packageType {
	case 2:
		return trafficengine.PathCustomRule, "trojan_customself_api", true
	case 3:
		return trafficengine.PathSuricataRule, "rules_open", true
	default:
		return "", "", false
	}
}

func rpcFailure(err error) (models.ApplyStatus, string) {
	if errors.Is(err, trafficengine.ErrBusinessRejected) {
		return models.ApplyFailed, "engine rejected the request"
	}
	return models.ApplyUnknown, "engine application status is unknown"
}

func mapPackage(record controlrepo.PackageRecord) models.TrafficKnowledgePackage {
	typeLabel := "未知"
	writable := false
	switch record.Type {
	case 1:
		typeLabel = "系统情报"
	case 2:
		typeLabel, writable = "自定义情报", true
	case 3:
		typeLabel, writable = "Suricata/API rules", true
	case 4:
		typeLabel = "证书"
	}
	return models.TrafficKnowledgePackage{
		ID: record.ID, Filename: record.Filename, RelativePath: record.Filename, Type: record.Type, TypeLabel: typeLabel,
		Enabled: record.Enabled, RuleCount: record.RuleCount, Status: record.Status, UpdatedAt: record.UpdatedAt,
		UserName: record.UserName, Description: record.Description, Writable: writable,
	}
}

func mapTempRule(record controlrepo.TempRuleRecord) models.TrafficTempRule {
	return models.TrafficTempRule{
		ID: record.ID, CreatedAt: record.CreatedAt, UpdatedAt: record.UpdatedAt, Enabled: record.Enabled,
		Deleted: record.Deleted, Info: record.Info, Protocol: record.Protocol, Port: record.Port, Remark: record.Remark, ShowType: record.ShowType,
	}
}
