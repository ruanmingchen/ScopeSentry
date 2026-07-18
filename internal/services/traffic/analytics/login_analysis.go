package analytics

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	alertsrepository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/alerts"
	analyticsrepository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
	alertservice "github.com/Autumn-27/ScopeSentry/internal/services/traffic/alerts"
)

const loginTransactionSampleLimit = 3000

func (service *Service) LoginAnalysis(ctx context.Context, request models.TrafficAnalyticsRequest) (*models.TrafficLoginAnalysis, error) {
	window, dataAsOf, err := service.normalize(request)
	if err != nil {
		return nil, err
	}
	records, err := service.repository.TransactionsForLoginAnalysis(ctx, toRepositoryWindow(window), loginTransactionSampleLimit)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w", ErrServiceUnavailable)
	}
	result := &models.TrafficLoginAnalysis{
		TrafficAnalyticsMeta: NewAnalyticsMeta(window, dataAsOf, "network_flow_tx", nil),
		Attempts:             []models.TrafficLoginAttempt{},
	}
	support := map[string]bool{"HTTP": true, "SSH": false}
	for _, record := range records {
		protocol := loginProtocol(record)
		if protocol != "HTTP" {
			support[protocol] = false
			continue
		}
		parsed := alertservice.ParseTransaction(alertsrepository.TransactionRecord{
			ID: record.ID, FlowID: record.FlowID, TxID: record.TransactionID,
			OccurredAt: record.OccurredAt, TrafficLogType: record.TrafficLogType, Content: record.Content,
		})
		if parsed.HTTP == nil || strings.TrimSpace(parsed.HTTP.Username) == "" {
			continue
		}
		status := authenticationStatus(parsed.HTTP.StatusCode)
		result.Attempts = append(result.Attempts, models.TrafficLoginAttempt{
			TransactionID: record.TransactionID, OccurredAt: record.OccurredAt,
			Username: parsed.HTTP.Username, Protocol: protocol, AuthenticationStatus: status,
		})
		result.TotalAttempts++
		switch status {
		case "success":
			result.SuccessCount++
		case "failure":
			result.FailureCount++
		default:
			result.UnknownCount++
		}
	}
	result.Protocols = make([]models.TrafficProtocolSupport, 0, len(support))
	for protocol, supported := range support {
		result.Protocols = append(result.Protocols, models.TrafficProtocolSupport{Protocol: protocol, Supported: supported})
	}
	sort.Slice(result.Protocols, func(left, right int) bool {
		return result.Protocols[left].Protocol < result.Protocols[right].Protocol
	})
	return result, nil
}

func loginProtocol(record analyticsrepository.TransactionRecord) string {
	switch record.TrafficLogType {
	case 8:
		return "HTTP"
	case 31:
		return "SSH"
	default:
		return fmt.Sprintf("TYPE-%d", record.TrafficLogType)
	}
}

func authenticationStatus(statusCode string) string {
	statusCode = strings.TrimSpace(statusCode)
	if statusCode == "" {
		return "unknown"
	}
	if strings.HasPrefix(statusCode, "2") {
		return "success"
	}
	return "failure"
}
