package alerts

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	alertsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/alerts"
)

const maxPayloadSummaryBytes = 4096

var (
	ErrInvalidArgument    = errors.New("invalid traffic alert request")
	ErrAlertNotFound      = errors.New("traffic alert not found")
	ErrServiceUnavailable = errors.New("traffic data source unavailable")
)

type Service interface {
	SearchAlerts(context.Context, models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error)
	GetAlertDetail(context.Context, uint64, string) (*models.TrafficAlertDetail, error)
	Status(context.Context) (*models.TrafficSourceStatus, error)
}

type SourceChecker interface {
	Available(context.Context) error
	CheckRequiredTables(context.Context) error
}

type ServiceOptions struct {
	Now           func() time.Time
	Location      *time.Location
	SourceChecker SourceChecker
}

type AlertService struct {
	repository    alertsrepo.Repository
	now           func() time.Time
	location      *time.Location
	sourceChecker SourceChecker
}

func NewService(repository alertsrepo.Repository, options ServiceOptions) *AlertService {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Location == nil {
		options.Location = time.Local
	}
	return &AlertService{
		repository:    repository,
		now:           options.Now,
		location:      options.Location,
		sourceChecker: options.SourceChecker,
	}
}

func (service *AlertService) SearchAlerts(ctx context.Context, request models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error) {
	query, err := NormalizeAlertQuery(request, service.now(), service.location)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidArgument, err)
	}
	records, total, err := service.repository.SearchAlerts(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
	}
	items := make([]models.TrafficAlertListItem, 0, len(records))
	for _, record := range records {
		items = append(items, mapAlertListItem(record))
	}
	return &models.TrafficAlertPage{
		Total:    total,
		List:     items,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

func (service *AlertService) GetAlertDetail(ctx context.Context, id uint64, occurredAtText string) (*models.TrafficAlertDetail, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidArgument)
	}
	occurredAt, err := time.ParseInLocation(alertTimeLayout, strings.TrimSpace(occurredAtText), service.location)
	if err != nil {
		return nil, fmt.Errorf("%w: occurredAt must use %s", ErrInvalidArgument, alertTimeLayout)
	}
	record, err := service.repository.FindAlert(ctx, id, alertsrepo.TimeWindow{
		Begin: occurredAt.Add(-time.Hour),
		End:   occurredAt.Add(time.Hour),
	})
	if errors.Is(err, alertsrepo.ErrNotFound) {
		return nil, ErrAlertNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
	}

	detail := &models.TrafficAlertDetail{
		Alert:         mapAlertListItem(*record),
		FlowID:        record.FlowID,
		TransactionID: record.TxID,
		RuleContent:   record.RuleContent,
		Payload:       truncateSummary(record.EventPayload, maxPayloadSummaryBytes),
		Evidence: models.TrafficEvidence{
			Status:      models.EvidenceNoL7,
			Application: applicationText(*record),
		},
	}
	if record.FlowID == 0 {
		return detail, nil
	}

	center := record.OccurredAt
	if center.IsZero() {
		center = occurredAt
	}
	evidenceWindow := alertsrepo.TimeWindow{Begin: center.Add(-2 * time.Hour), End: center.Add(2 * time.Hour)}
	flow, flowErr := service.repository.FindFlow(ctx, record.FlowID, evidenceWindow)
	if flowErr == nil {
		detail.Flow = mapFlowEvidence(*flow)
	} else if !errors.Is(flowErr, alertsrepo.ErrNotFound) {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, flowErr)
	}

	if record.TxID == 0 {
		detail.Evidence.Status = models.EvidenceNoTxID
		return detail, nil
	}
	transaction, transactionErr := service.repository.FindTransaction(ctx, record.FlowID, record.TxID, evidenceWindow)
	if errors.Is(transactionErr, alertsrepo.ErrNotFound) {
		detail.Evidence.Status = models.EvidenceTransactionMiss
		return detail, nil
	}
	if transactionErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, transactionErr)
	}

	parsed := ParseTransaction(*transaction)
	if parsed.DNS != nil {
		candidates, candidatesErr := service.repository.FindDNSCandidates(ctx, record.FlowID, evidenceWindow, 50)
		if candidatesErr != nil {
			return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, candidatesErr)
		}
		parsed = MergeDNSEvidence(parsed, candidates)
	}
	detail.Evidence = parsed.TrafficEvidence()
	return detail, nil
}

func (service *AlertService) Status(ctx context.Context) (*models.TrafficSourceStatus, error) {
	status := &models.TrafficSourceStatus{CheckedAt: service.now().In(service.location)}
	if service.sourceChecker == nil || service.sourceChecker.Available(ctx) != nil {
		status.ReasonCode = "SOURCE_UNAVAILABLE"
		return status, nil
	}
	if service.sourceChecker.CheckRequiredTables(ctx) != nil {
		status.ReasonCode = "SCHEMA_INCOMPATIBLE"
		return status, nil
	}
	status.Available = true
	return status, nil
}

func mapAlertListItem(record alertsrepo.AlertRecord) models.TrafficAlertListItem {
	return models.TrafficAlertListItem{
		ID:              record.ID,
		OccurredAt:      record.OccurredAt,
		SID:             record.SID,
		Severity:        severityText(record.RiskLevel),
		Title:           ruleTitle(record),
		Summary:         "检测规则命中",
		ThreatType:      firstNonEmpty(record.EventThreatType, record.AlertThreatType),
		SourceIP:        ipText(record.SourceIPv4, record.SourceIPv6),
		SourcePort:      record.SourcePort,
		DestinationIP:   ipText(record.DestinationIPv4, record.DestinationIPv6),
		DestinationPort: record.DestinationPort,
		Protocol:        record.IPProtocol,
		Application:     applicationText(record),
	}
}

func mapFlowEvidence(record alertsrepo.FlowRecord) *models.TrafficFlowEvidence {
	return &models.TrafficFlowEvidence{
		FlowID:          record.FlowID,
		OccurredAt:      record.OccurredAt,
		SourceIP:        ipText(record.SourceIPv4, record.SourceIPv6),
		SourcePort:      record.SourcePort,
		DestinationIP:   ipText(record.DestinationIPv4, record.DestinationIPv6),
		DestinationPort: record.DestinationPort,
		Protocol:        record.IPProtocol,
		Application:     record.Application,
		PacketCount:     record.PacketCount,
		ByteCount:       record.ByteCount,
		UpBytes:         record.UpBytes,
		DownBytes:       record.DownBytes,
		Duration:        record.Duration,
	}
}

func severityText(value int) string {
	switch value {
	case 3:
		return "critical"
	case 2:
		return "high"
	case 1:
		return "medium"
	default:
		return "low"
	}
}

func ruleTitle(record alertsrepo.AlertRecord) string {
	if title := firstNonEmpty(record.ThreatTypeDescription, record.AlertThreatType, record.RuleMessage); title != "" {
		return title
	}
	if record.SID != 0 {
		return fmt.Sprintf("SID %d", record.SID)
	}
	return "未命名检测规则"
}

func applicationText(record alertsrepo.AlertRecord) string {
	if strings.TrimSpace(record.Application) != "" {
		return record.Application
	}
	return trafficLogTypeText(record.TrafficLogType)
}

func ipText(ipv4 uint32, ipv6 string) string {
	if strings.TrimSpace(ipv6) != "" {
		if address, err := netip.ParseAddr(ipv6); err == nil {
			return address.String()
		}
		return ipv6
	}
	if ipv4 == 0 {
		return ""
	}
	var bytes [4]byte
	binary.BigEndian.PutUint32(bytes[:], ipv4)
	return netip.AddrFrom4(bytes).String()
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}
