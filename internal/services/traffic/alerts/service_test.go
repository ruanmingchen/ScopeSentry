package alerts

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	alertsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/alerts"
)

func TestServiceSearchMapsDetectionSemantics(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	repository := &fakeAlertRepository{
		search: func(_ context.Context, query models.TrafficAlertQuery) ([]alertsrepo.AlertRecord, int64, error) {
			if !query.BeginTime.Equal(now.AddDate(0, 0, -7)) || !query.EndTime.Equal(now) {
				t.Fatalf("unexpected normalized window: %v - %v", query.BeginTime, query.EndTime)
			}
			return []alertsrepo.AlertRecord{{
				ID: 10, OccurredAt: now, SID: 2100010, RiskLevel: 3,
				SourceIPv4: 0xc0000201, DestinationIPv6: "2001:db8::2",
				SourcePort: 1234, DestinationPort: 443, IPProtocol: 6,
				TrafficLogType: 8, ThreatTypeDescription: "Web 风险规则",
			}}, 1, nil
		},
	}
	service := NewService(repository, ServiceOptions{Now: func() time.Time { return now }, Location: time.UTC})

	page, err := service.SearchAlerts(context.Background(), models.TrafficAlertSearchRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.List) != 1 {
		t.Fatalf("unexpected page: %+v", page)
	}
	item := page.List[0]
	if item.SID != 2100010 || item.Severity != "critical" || item.SourceIP != "192.0.2.1" || item.DestinationIP != "2001:db8::2" {
		t.Fatalf("unexpected list mapping: %+v", item)
	}
	if !strings.Contains(item.Summary, "检测规则命中") || strings.Contains(item.Summary, "攻击成功") {
		t.Fatalf("unsafe alert semantics: %q", item.Summary)
	}
}

func TestServiceGetAlertDetailAssemblesHTTPWithinBoundedWindows(t *testing.T) {
	occurredAt := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	repository := &fakeAlertRepository{
		findAlert: func(_ context.Context, id uint64, window alertsrepo.TimeWindow) (*alertsrepo.AlertRecord, error) {
			if id != 10 || !window.Begin.Equal(occurredAt.Add(-time.Hour)) || !window.End.Equal(occurredAt.Add(time.Hour)) {
				t.Fatalf("unexpected alert lookup: id=%d window=%+v", id, window)
			}
			return baseAlertRecord(occurredAt), nil
		},
		findFlow: func(_ context.Context, flowID uint64, window alertsrepo.TimeWindow) (*alertsrepo.FlowRecord, error) {
			if flowID != 44 || !window.Begin.Equal(occurredAt.Add(-2*time.Hour)) || !window.End.Equal(occurredAt.Add(2*time.Hour)) {
				t.Fatalf("unexpected flow lookup: id=%d window=%+v", flowID, window)
			}
			return &alertsrepo.FlowRecord{FlowID: 44, OccurredAt: occurredAt, SourceIPv4: 0xc0000201, DestinationIPv4: 0xc6336401, IPProtocol: "TCP", Application: "HTTP", ByteCount: 300}, nil
		},
		findTransaction: func(_ context.Context, flowID, txID uint64, window alertsrepo.TimeWindow) (*alertsrepo.TransactionRecord, error) {
			if flowID != 44 || txID != 7 || !window.Begin.Equal(occurredAt.Add(-2*time.Hour)) || !window.End.Equal(occurredAt.Add(2*time.Hour)) {
				t.Fatalf("unexpected transaction lookup: flow=%d tx=%d window=%+v", flowID, txID, window)
			}
			return &alertsrepo.TransactionRecord{FlowID: 44, TxID: 7, TrafficLogType: 8, Content: `{"data":{"method":"GET","host":"example.test","uri":"/"}}`}, nil
		},
	}
	service := NewService(repository, ServiceOptions{Now: time.Now, Location: time.UTC})

	detail, err := service.GetAlertDetail(context.Background(), 10, "2026-07-18 11:00:00")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Flow == nil || detail.Flow.ByteCount != 300 || detail.Evidence.Status != models.EvidenceFound || detail.Evidence.HTTP == nil {
		t.Fatalf("unexpected HTTP detail: %+v", detail)
	}
	if detail.Evidence.HTTP.Method != "GET" || detail.FlowID != 44 || detail.TransactionID != 7 {
		t.Fatalf("unexpected correlation fields: %+v", detail)
	}
}

func TestServiceGetAlertDetailMergesDNSWithLimit(t *testing.T) {
	occurredAt := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	repository := detailRepository(occurredAt)
	repository.findTransaction = func(context.Context, uint64, uint64, alertsrepo.TimeWindow) (*alertsrepo.TransactionRecord, error) {
		return &alertsrepo.TransactionRecord{FlowID: 44, TxID: 7, TrafficLogType: 6, Content: `{"data":{"query_domain":"example.test"}}`}, nil
	}
	repository.findDNSCandidates = func(_ context.Context, flowID uint64, _ alertsrepo.TimeWindow, limit int) ([]alertsrepo.TransactionRecord, error) {
		if flowID != 44 || limit != 50 {
			t.Fatalf("unexpected DNS candidate query: flow=%d limit=%d", flowID, limit)
		}
		return []alertsrepo.TransactionRecord{{TxID: 8, TrafficLogType: 6, Content: `{"data":{"answer_ip":"192.0.2.10"}}`}}, nil
	}
	service := NewService(repository, ServiceOptions{Location: time.UTC})

	detail, err := service.GetAlertDetail(context.Background(), 10, "2026-07-18 11:00:00")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Evidence.Status != models.EvidenceFoundMerged || detail.Evidence.DNS == nil || len(detail.Evidence.DNS.Answers) != 1 {
		t.Fatalf("unexpected DNS evidence: %+v", detail.Evidence)
	}
}

func TestServiceGetAlertDetailEvidenceStatuses(t *testing.T) {
	occurredAt := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	tests := []struct {
		name       string
		mutate     func(*alertsrepo.AlertRecord)
		txError    error
		wantStatus models.TrafficEvidenceStatus
	}{
		{name: "no flow", mutate: func(record *alertsrepo.AlertRecord) { record.FlowID = 0 }, wantStatus: models.EvidenceNoL7},
		{name: "no transaction id", mutate: func(record *alertsrepo.AlertRecord) { record.TxID = 0 }, wantStatus: models.EvidenceNoTxID},
		{name: "transaction missing", mutate: func(*alertsrepo.AlertRecord) {}, txError: alertsrepo.ErrNotFound, wantStatus: models.EvidenceTransactionMiss},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := detailRepository(occurredAt)
			repository.findAlert = func(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.AlertRecord, error) {
				record := baseAlertRecord(occurredAt)
				test.mutate(record)
				return record, nil
			}
			repository.findTransaction = func(context.Context, uint64, uint64, alertsrepo.TimeWindow) (*alertsrepo.TransactionRecord, error) {
				return nil, test.txError
			}
			service := NewService(repository, ServiceOptions{Location: time.UTC})
			detail, err := service.GetAlertDetail(context.Background(), 10, "2026-07-18 11:00:00")
			if err != nil {
				t.Fatal(err)
			}
			if detail.Evidence.Status != test.wantStatus {
				t.Fatalf("got status %s want %s", detail.Evidence.Status, test.wantStatus)
			}
		})
	}
}

func TestServiceGetAlertDetailMapsNotFoundAndUnavailable(t *testing.T) {
	occurredAt := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	for name, repositoryError := range map[string]error{
		"not found":   alertsrepo.ErrNotFound,
		"unavailable": errors.New("database offline"),
	} {
		t.Run(name, func(t *testing.T) {
			repository := &fakeAlertRepository{findAlert: func(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.AlertRecord, error) {
				return nil, repositoryError
			}}
			service := NewService(repository, ServiceOptions{Location: time.UTC})
			_, err := service.GetAlertDetail(context.Background(), 10, occurredAt.Format(alertTimeLayout))
			want := ErrServiceUnavailable
			if errors.Is(repositoryError, alertsrepo.ErrNotFound) {
				want = ErrAlertNotFound
			}
			if !errors.Is(err, want) {
				t.Fatalf("got error %v want %v", err, want)
			}
		})
	}
}

func TestServiceHandlesMissingFieldsAndTruncatesPayload(t *testing.T) {
	occurredAt := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	repository := &fakeAlertRepository{findAlert: func(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.AlertRecord, error) {
		return &alertsrepo.AlertRecord{ID: 10, OccurredAt: occurredAt, EventPayload: strings.Repeat("p", maxPayloadSummaryBytes*2)}, nil
	}}
	service := NewService(repository, ServiceOptions{Location: time.UTC})
	detail, err := service.GetAlertDetail(context.Background(), 10, occurredAt.Format(alertTimeLayout))
	if err != nil {
		t.Fatal(err)
	}
	if detail.Alert.Title == "" || detail.Alert.Summary == "" || !strings.Contains(detail.Payload, truncationMarker) {
		t.Fatalf("missing safe fallbacks or payload truncation: %+v", detail)
	}
}

func TestServiceStatusReportsUnavailableAndSchemaMismatch(t *testing.T) {
	checks := []struct {
		name       string
		checker    fakeSourceChecker
		wantReason string
	}{
		{name: "unavailable", checker: fakeSourceChecker{availableErr: errors.New("offline")}, wantReason: "SOURCE_UNAVAILABLE"},
		{name: "schema", checker: fakeSourceChecker{schemaErr: errors.New("missing table")}, wantReason: "SCHEMA_INCOMPATIBLE"},
	}
	for _, test := range checks {
		t.Run(test.name, func(t *testing.T) {
			service := NewService(&fakeAlertRepository{}, ServiceOptions{SourceChecker: test.checker, Location: time.UTC})
			status, err := service.Status(context.Background())
			if err != nil || status.Available || status.ReasonCode != test.wantReason {
				t.Fatalf("unexpected status: %+v err=%v", status, err)
			}
		})
	}
}

func baseAlertRecord(occurredAt time.Time) *alertsrepo.AlertRecord {
	return &alertsrepo.AlertRecord{
		ID: 10, FlowID: 44, TxID: 7, OccurredAt: occurredAt, SID: 2100010,
		RiskLevel: 2, SourceIPv4: 0xc0000201, DestinationIPv4: 0xc6336401,
		SourcePort: 1234, DestinationPort: 443, IPProtocol: 6, TrafficLogType: 8,
		ThreatTypeDescription: "Example rule", RuleContent: "alert tcp any any -> any any",
	}
}

func detailRepository(occurredAt time.Time) *fakeAlertRepository {
	return &fakeAlertRepository{
		findAlert: func(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.AlertRecord, error) {
			return baseAlertRecord(occurredAt), nil
		},
		findFlow: func(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.FlowRecord, error) {
			return &alertsrepo.FlowRecord{FlowID: 44, OccurredAt: occurredAt}, nil
		},
	}
}

type fakeAlertRepository struct {
	search            func(context.Context, models.TrafficAlertQuery) ([]alertsrepo.AlertRecord, int64, error)
	findAlert         func(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.AlertRecord, error)
	findFlow          func(context.Context, uint64, alertsrepo.TimeWindow) (*alertsrepo.FlowRecord, error)
	findTransaction   func(context.Context, uint64, uint64, alertsrepo.TimeWindow) (*alertsrepo.TransactionRecord, error)
	findDNSCandidates func(context.Context, uint64, alertsrepo.TimeWindow, int) ([]alertsrepo.TransactionRecord, error)
}

func (fake *fakeAlertRepository) SearchAlerts(ctx context.Context, query models.TrafficAlertQuery) ([]alertsrepo.AlertRecord, int64, error) {
	if fake.search == nil {
		return nil, 0, nil
	}
	return fake.search(ctx, query)
}

func (fake *fakeAlertRepository) FindAlert(ctx context.Context, id uint64, window alertsrepo.TimeWindow) (*alertsrepo.AlertRecord, error) {
	if fake.findAlert == nil {
		return nil, alertsrepo.ErrNotFound
	}
	return fake.findAlert(ctx, id, window)
}

func (fake *fakeAlertRepository) FindFlow(ctx context.Context, flowID uint64, window alertsrepo.TimeWindow) (*alertsrepo.FlowRecord, error) {
	if fake.findFlow == nil {
		return nil, alertsrepo.ErrNotFound
	}
	return fake.findFlow(ctx, flowID, window)
}

func (fake *fakeAlertRepository) FindTransaction(ctx context.Context, flowID, txID uint64, window alertsrepo.TimeWindow) (*alertsrepo.TransactionRecord, error) {
	if fake.findTransaction == nil {
		return nil, alertsrepo.ErrNotFound
	}
	return fake.findTransaction(ctx, flowID, txID, window)
}

func (fake *fakeAlertRepository) FindDNSCandidates(ctx context.Context, flowID uint64, window alertsrepo.TimeWindow, limit int) ([]alertsrepo.TransactionRecord, error) {
	if fake.findDNSCandidates == nil {
		return nil, nil
	}
	return fake.findDNSCandidates(ctx, flowID, window, limit)
}

type fakeSourceChecker struct {
	availableErr error
	schemaErr    error
}

func (checker fakeSourceChecker) Available(context.Context) error {
	return checker.availableErr
}

func (checker fakeSourceChecker) CheckRequiredTables(context.Context) error {
	return checker.schemaErr
}
