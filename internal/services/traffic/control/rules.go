package control

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/trafficengine"
	controlrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/control"
)

var (
	ErrRuleNotFound = errors.New("traffic rule not found")
	messagePattern  = regexp.MustCompile(`(?i)msg\s*:\s*"([^"]*)"`)
	classPattern    = regexp.MustCompile(`(?i)classtype\s*:\s*([^;]+)`)
	priorityPattern = regexp.MustCompile(`(?i)priority\s*:\s*(\d+)`)
)

type RuleService struct {
	repository  controlrepo.Repository
	rpc         rpcClient
	idempotency *Idempotency
}

func NewRuleService(repository controlrepo.Repository, rpc rpcClient, idempotency *Idempotency) *RuleService {
	return &RuleService{repository: repository, rpc: rpc, idempotency: idempotency}
}

func (service *RuleService) SearchRules(ctx context.Context, request models.TrafficRuleSearchRequest) (*models.TrafficRulePage, error) {
	page := request.Page
	if page == 0 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	if page < 1 || pageSize < 1 || pageSize > 200 {
		return nil, ErrInvalidControlRequest
	}
	records, total, err := service.repository.SearchRules(ctx, controlrepo.RuleQuery{
		PageSize: pageSize, Offset: (page - 1) * pageSize, Keyword: strings.TrimSpace(request.Keyword), Enabled: request.Enabled,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: search rules", ErrControlUnavailable)
	}
	items := make([]models.TrafficRule, 0, len(records))
	for _, record := range records {
		items = append(items, mapRule(record))
	}
	return &models.TrafficRulePage{Rows: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (service *RuleService) GetRule(ctx context.Context, sid uint64) (*models.TrafficRule, error) {
	if sid == 0 {
		return nil, ErrInvalidControlRequest
	}
	record, err := service.repository.FindRule(ctx, sid)
	if errors.Is(err, controlrepo.ErrNotFound) {
		return nil, ErrRuleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: find rule", ErrControlUnavailable)
	}
	item := mapRule(*record)
	return &item, nil
}

func (service *RuleService) UpdateRule(
	ctx context.Context,
	actor string,
	sid uint64,
	request models.TrafficStatusUpdateRequest,
) (models.ControlResult, error) {
	if sid == 0 {
		return models.ControlResult{}, ErrInvalidControlRequest
	}
	desired := statusText(request.Enabled)
	action := fmt.Sprintf("rule:%s:%d:%s", actor, sid, desired)
	return service.idempotency.Execute(ctx, request.ControlRequestMeta, action, func() (models.ControlResult, error) {
		engineService := &EngineService{repository: service.repository, rpc: service.rpc}
		return engineService.execute(ctx, actor, request.RequestID, desired,
			func() error { return service.repository.UpdateRuleStatus(ctx, sid, request.Enabled) },
			trafficengine.PathSuricataRule, struct{}{}, "rules_open", "流量规则启停", fmt.Sprintf("SID %d", sid),
		)
	})
}

func mapRule(record controlrepo.RuleRecord) models.TrafficRule {
	name := fmt.Sprintf("SID %d", record.SID)
	if match := messagePattern.FindStringSubmatch(record.Detail); len(match) == 2 && strings.TrimSpace(match[1]) != "" {
		name = strings.TrimSpace(match[1])
	}
	category := "未分类"
	if match := classPattern.FindStringSubmatch(record.Detail); len(match) == 2 && strings.TrimSpace(match[1]) != "" {
		category = strings.TrimSpace(match[1])
	}
	priority := 2
	if match := priorityPattern.FindStringSubmatch(record.Detail); len(match) == 2 {
		if parsed, err := strconv.Atoi(match[1]); err == nil {
			priority = parsed
		}
	}
	riskLevel := "MEDIUM"
	if priority <= 1 {
		riskLevel = "HIGH"
	} else if priority >= 3 {
		riskLevel = "LOW"
	}
	return models.TrafficRule{
		ID: record.ID, Source: record.Source, SID: record.SID, GID: record.GID, Detail: record.Detail,
		Name: name, Category: category, RiskLevel: riskLevel, Enabled: record.Enabled,
	}
}
