package flows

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
	flowsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/flows"
	alertsservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/alerts"
)

const (
	defaultTransactionPageSize = 100
	maximumTransactionPageSize = 200
)

var (
	ErrInvalidArgument    = errors.New("invalid traffic flow request")
	ErrFlowNotFound       = errors.New("traffic flow not found")
	ErrServiceUnavailable = errors.New("traffic data source unavailable")
)

type Service interface {
	SearchFlows(context.Context, models.TrafficFlowSearchRequest) (*models.TrafficFlowPage, error)
	GetFlowDetail(context.Context, uint64, string, int, int) (*models.TrafficFlowDetail, error)
}

type ServiceOptions struct {
	Now      func() time.Time
	Location *time.Location
}

type FlowService struct {
	repository flowsrepo.Repository
	now        func() time.Time
	location   *time.Location
}

func NewService(repository flowsrepo.Repository, options ServiceOptions) *FlowService {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Location == nil {
		options.Location = time.Local
	}
	return &FlowService{repository: repository, now: options.Now, location: options.Location}
}

func (service *FlowService) SearchFlows(ctx context.Context, request models.TrafficFlowSearchRequest) (*models.TrafficFlowPage, error) {
	query, err := NormalizeFlowQuery(request, service.now(), service.location)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidArgument, err)
	}
	records, total, err := service.repository.SearchFlows(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
	}
	items := make([]models.TrafficFlowListItem, 0, len(records))
	for _, record := range records {
		items = append(items, mapFlowListItem(record))
	}
	return &models.TrafficFlowPage{
		Total:    total,
		List:     items,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

func (service *FlowService) GetFlowDetail(ctx context.Context, flowID uint64, flowTimeText string, txPage, txPageSize int) (*models.TrafficFlowDetail, error) {
	if flowID == 0 {
		return nil, fmt.Errorf("%w: flowId must be positive", ErrInvalidArgument)
	}
	flowTime, err := time.ParseInLocation(flowTimeLayout, strings.TrimSpace(flowTimeText), service.location)
	if err != nil || strings.TrimSpace(flowTimeText) == "" {
		return nil, fmt.Errorf("%w: flowTime must use %s", ErrInvalidArgument, flowTimeLayout)
	}
	if txPage < 0 {
		return nil, fmt.Errorf("%w: txPage must be positive", ErrInvalidArgument)
	}
	if txPage == 0 {
		txPage = 1
	}
	if txPageSize < 0 {
		return nil, fmt.Errorf("%w: txPageSize must be positive", ErrInvalidArgument)
	}
	if txPageSize == 0 {
		txPageSize = defaultTransactionPageSize
	} else if txPageSize > maximumTransactionPageSize {
		txPageSize = maximumTransactionPageSize
	}

	window := flowsrepo.TimeWindow{Begin: flowTime.Add(-time.Hour), End: flowTime.Add(time.Hour)}
	record, err := service.repository.FindFlow(ctx, flowID, window)
	if errors.Is(err, flowsrepo.ErrNotFound) {
		return nil, ErrFlowNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
	}

	total, err := service.repository.CountTransactions(ctx, flowID, window)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
	}
	offset := (txPage - 1) * txPageSize
	transactions := make([]models.TrafficTransactionItem, 0)
	if total > 0 {
		records, listErr := service.repository.ListTransactions(ctx, flowID, window, txPageSize, offset)
		if listErr != nil {
			return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, listErr)
		}
		transactions = make([]models.TrafficTransactionItem, 0, len(records))
		for _, transaction := range records {
			transactions = append(transactions, mapTransactionItem(transaction))
		}
	}
	return &models.TrafficFlowDetail{
		Flow: mapFlowListItem(*record),
		Transactions: models.TrafficTransactionPage{
			Total:    total,
			Page:     txPage,
			PageSize: txPageSize,
			HasMore:  int64(offset+len(transactions)) < total,
			List:     transactions,
		},
	}, nil
}

func mapFlowListItem(record flowsrepo.FlowRecord) models.TrafficFlowListItem {
	return models.TrafficFlowListItem{
		ID:              record.ID,
		FlowID:          record.FlowID,
		OccurredAt:      record.OccurredAt,
		SourceIP:        flowIPText(record.SourceIPv4, record.SourceIPv6),
		SourcePort:      record.SourcePort,
		DestinationIP:   flowIPText(record.DestinationIPv4, record.DestinationIPv6),
		DestinationPort: record.DestinationPort,
		Transport:       record.Transport,
		Application:     record.Application,
		PacketCount:     record.PacketCount,
		ByteCount:       record.ByteCount,
		UpBytes:         record.UpBytes,
		DownBytes:       record.DownBytes,
		Duration:        record.Duration,
	}
}

func mapTransactionItem(record flowsrepo.TransactionRecord) models.TrafficTransactionItem {
	parsed := alertsservice.ParseTransaction(alertsrepo.TransactionRecord{
		ID:             record.ID,
		FlowID:         record.FlowID,
		TxID:           record.TxID,
		OccurredAt:     record.OccurredAt,
		TrafficLogType: record.TrafficLogType,
		Content:        record.Content,
	})
	return models.TrafficTransactionItem{
		ID:             record.ID,
		TransactionID:  record.TxID,
		OccurredAt:     record.OccurredAt,
		Application:    parsed.Application,
		TrafficLogType: record.TrafficLogType,
		Evidence:       parsed.TrafficEvidence(),
	}
}

func flowIPText(ipv4 uint32, ipv6 string) string {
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
