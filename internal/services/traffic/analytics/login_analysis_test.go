package analytics

import (
	"context"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	repository "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/analytics"
)

func TestLoginAnalysisParsesHTTPAuthenticationAndMarksUnsupportedProtocols(t *testing.T) {
	fake := &loginFakeRepository{
		dashboardFakeRepository: newDashboardFakeRepository(),
		transactions: []repository.TransactionRecord{
			{ID: 1, TrafficLogType: 8, Content: `{"data":[{"username":"alice","status_code":"200"}]}`},
			{ID: 2, TrafficLogType: 8, Content: `{"data":[{"username":"alice","status_code":"401"}]}`},
			{ID: 3, TrafficLogType: 8, Content: `{"data":[{"username":"bob"}]}`},
			{ID: 4, TrafficLogType: 31, Content: `{"data":[{"username":"root"}]}`},
			{ID: 5, TrafficLogType: 99, Content: `{"data":[{"username":"nobody"}]}`},
		},
	}
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.LoginAnalysis(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalAttempts != 3 || result.SuccessCount != 1 || result.FailureCount != 1 || result.UnknownCount != 1 {
		t.Fatalf("login counts = %+v", result)
	}
	if len(result.Attempts) != 3 || result.Attempts[0].Username != "alice" || result.Attempts[0].AuthenticationStatus != "success" {
		t.Fatalf("login attempts = %+v", result.Attempts)
	}
	if !protocolSupport(result.Protocols, "HTTP") || protocolSupport(result.Protocols, "SSH") || protocolSupport(result.Protocols, "TYPE-99") {
		t.Fatalf("protocol support = %+v", result.Protocols)
	}
	if result.Source != "network_flow_tx" {
		t.Fatalf("source = %q", result.Source)
	}
}

func TestLoginAnalysisIgnoresHTTPRowsWithoutUsername(t *testing.T) {
	fake := &loginFakeRepository{
		dashboardFakeRepository: newDashboardFakeRepository(),
		transactions: []repository.TransactionRecord{
			{TrafficLogType: 8, Content: `{"data":[{"status_code":"200"}]}`},
			{TrafficLogType: 8, Content: `not-json`},
		},
	}
	service := NewDashboardService(fake, DashboardOptions{Now: fixedAnalyticsNow, Location: time.UTC})

	result, err := service.LoginAnalysis(context.Background(), models.TrafficAnalyticsRequest{})
	if err != nil || result.TotalAttempts != 0 || result.Attempts == nil {
		t.Fatalf("LoginAnalysis() = %+v, err=%v", result, err)
	}
}

func protocolSupport(protocols []models.TrafficProtocolSupport, name string) bool {
	for _, protocol := range protocols {
		if protocol.Protocol == name {
			return protocol.Supported
		}
	}
	return false
}

type loginFakeRepository struct {
	*dashboardFakeRepository
	transactions []repository.TransactionRecord
}

func (fake *loginFakeRepository) TransactionsForLoginAnalysis(ctx context.Context, window repository.TimeWindow, _ int) ([]repository.TransactionRecord, error) {
	if err := fake.begin(ctx, "loginAnalysis", window); err != nil {
		return nil, err
	}
	return append([]repository.TransactionRecord(nil), fake.transactions...), nil
}
