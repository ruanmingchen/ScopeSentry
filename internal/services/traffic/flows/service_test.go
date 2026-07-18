package flows

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	flowsrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/traffic/flows"
)

func TestServiceSearchFlowsReturnsEmptyPage(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	repository := &fakeFlowRepository{search: func(_ context.Context, query models.TrafficFlowQuery) ([]flowsrepo.FlowRecord, int64, error) {
		if !query.BeginTime.Equal(now.AddDate(0, 0, -7)) || !query.EndTime.Equal(now) {
			t.Fatalf("unexpected window: %v - %v", query.BeginTime, query.EndTime)
		}
		return nil, 0, nil
	}}
	service := NewService(repository, ServiceOptions{Now: func() time.Time { return now }, Location: time.UTC})

	page, err := service.SearchFlows(context.Background(), models.TrafficFlowSearchRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 || len(page.List) != 0 || page.List == nil || page.Page != 1 || page.PageSize != 50 {
		t.Fatalf("unexpected empty page: %+v", page)
	}
}

func TestServiceSearchFlowsMapsIPv4AndIPv6(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	repository := &fakeFlowRepository{search: func(context.Context, models.TrafficFlowQuery) ([]flowsrepo.FlowRecord, int64, error) {
		return []flowsrepo.FlowRecord{
			{ID: 10, FlowID: 44, OccurredAt: now, SourceIPv4: 0xc0000201, DestinationIPv6: "2001:db8::2", Transport: "TCP", Application: "HTTP"},
			{ID: 11, FlowID: 45, OccurredAt: now, SourceIPv6: "2001:db8::3", DestinationIPv4: 0xc6336401, Transport: "UDP", Application: "DNS"},
		}, 2, nil
	}}
	service := NewService(repository, ServiceOptions{Now: func() time.Time { return now }, Location: time.UTC})

	page, err := service.SearchFlows(context.Background(), models.TrafficFlowSearchRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if page.List[0].SourceIP != "192.0.2.1" || page.List[0].DestinationIP != "2001:db8::2" {
		t.Fatalf("unexpected first flow: %+v", page.List[0])
	}
	if page.List[1].SourceIP != "2001:db8::3" || page.List[1].DestinationIP != "198.51.100.1" {
		t.Fatalf("unexpected second flow: %+v", page.List[1])
	}
}

func TestServiceGetFlowDetailPagesTransactions(t *testing.T) {
	flowTime := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	repository := &fakeFlowRepository{
		findFlow: func(_ context.Context, flowID uint64, window flowsrepo.TimeWindow) (*flowsrepo.FlowRecord, error) {
			assertDetailWindow(t, flowID, window, flowTime)
			return baseFlowRecord(flowTime), nil
		},
		countTransactions: func(_ context.Context, flowID uint64, window flowsrepo.TimeWindow) (int64, error) {
			assertDetailWindow(t, flowID, window, flowTime)
			return 5, nil
		},
		listTransactions: func(_ context.Context, flowID uint64, window flowsrepo.TimeWindow, limit, offset int) ([]flowsrepo.TransactionRecord, error) {
			assertDetailWindow(t, flowID, window, flowTime)
			if limit != 2 || offset != 2 {
				t.Fatalf("unexpected transaction paging: limit=%d offset=%d", limit, offset)
			}
			return []flowsrepo.TransactionRecord{
				{ID: 72, FlowID: 44, TxID: 9, OccurredAt: flowTime, TrafficLogType: 8, Content: `{"data":{"method":"GET","host":"example.test","uri":"/"}}`},
				{ID: 73, FlowID: 44, TxID: 10, OccurredAt: flowTime.Add(time.Second), TrafficLogType: 6, Content: `{"data":{"query_domain":"example.test","answer_ip":"192.0.2.10"}}`},
			}, nil
		},
	}
	service := NewService(repository, ServiceOptions{Location: time.UTC})

	detail, err := service.GetFlowDetail(context.Background(), 44, "2026-07-18 11:00:00", 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	page := detail.Transactions
	if page.Total != 5 || page.Page != 2 || page.PageSize != 2 || !page.HasMore || len(page.List) != 2 {
		t.Fatalf("unexpected transaction page: %+v", page)
	}
	if page.List[0].Evidence.HTTP == nil || page.List[0].Evidence.HTTP.Method != "GET" {
		t.Fatalf("unexpected HTTP transaction: %+v", page.List[0])
	}
	if page.List[1].Evidence.DNS == nil || page.List[1].Evidence.DNS.QueryDomain != "example.test" {
		t.Fatalf("unexpected DNS transaction: %+v", page.List[1])
	}
}

func TestServiceGetFlowDetailHandlesNoTransactions(t *testing.T) {
	flowTime := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	listCalls := 0
	repository := &fakeFlowRepository{
		findFlow: func(context.Context, uint64, flowsrepo.TimeWindow) (*flowsrepo.FlowRecord, error) {
			return baseFlowRecord(flowTime), nil
		},
		countTransactions: func(context.Context, uint64, flowsrepo.TimeWindow) (int64, error) { return 0, nil },
		listTransactions: func(context.Context, uint64, flowsrepo.TimeWindow, int, int) ([]flowsrepo.TransactionRecord, error) {
			listCalls++
			return nil, nil
		},
	}
	service := NewService(repository, ServiceOptions{Location: time.UTC})

	detail, err := service.GetFlowDetail(context.Background(), 44, "2026-07-18 11:00:00", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Transactions.Total != 0 || detail.Transactions.List == nil || listCalls != 0 {
		t.Fatalf("unexpected empty transaction page: %+v calls=%d", detail.Transactions, listCalls)
	}
	if detail.Transactions.Page != 1 || detail.Transactions.PageSize != 100 || detail.Transactions.HasMore {
		t.Fatalf("unexpected default transaction paging: %+v", detail.Transactions)
	}
}

func TestServiceGetFlowDetailKeepsMalformedTransactionAsSummary(t *testing.T) {
	flowTime := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	repository := detailRepository(flowTime)
	repository.countTransactions = func(context.Context, uint64, flowsrepo.TimeWindow) (int64, error) { return 1, nil }
	repository.listTransactions = func(context.Context, uint64, flowsrepo.TimeWindow, int, int) ([]flowsrepo.TransactionRecord, error) {
		return []flowsrepo.TransactionRecord{{ID: 72, FlowID: 44, TxID: 9, OccurredAt: flowTime, TrafficLogType: 8, Content: `{malformed`}}, nil
	}
	service := NewService(repository, ServiceOptions{Location: time.UTC})

	detail, err := service.GetFlowDetail(context.Background(), 44, "2026-07-18 11:00:00", 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	evidence := detail.Transactions.List[0].Evidence
	if evidence.Status != models.EvidenceNoL7 || evidence.RawSummary != `{malformed` {
		t.Fatalf("unexpected malformed transaction fallback: %+v", evidence)
	}
}

func TestServiceGetFlowDetailMapsNotFoundAndUnavailable(t *testing.T) {
	for name, repositoryError := range map[string]error{
		"not found":   flowsrepo.ErrNotFound,
		"unavailable": errors.New("database offline"),
	} {
		t.Run(name, func(t *testing.T) {
			repository := &fakeFlowRepository{findFlow: func(context.Context, uint64, flowsrepo.TimeWindow) (*flowsrepo.FlowRecord, error) {
				return nil, repositoryError
			}}
			service := NewService(repository, ServiceOptions{Location: time.UTC})
			_, err := service.GetFlowDetail(context.Background(), 44, "2026-07-18 11:00:00", 1, 100)
			want := ErrServiceUnavailable
			if errors.Is(repositoryError, flowsrepo.ErrNotFound) {
				want = ErrFlowNotFound
			}
			if !errors.Is(err, want) {
				t.Fatalf("got error %v want %v", err, want)
			}
		})
	}
}

func TestServiceMapsTransactionDatabaseErrors(t *testing.T) {
	flowTime := time.Date(2026, 7, 18, 11, 0, 0, 0, time.UTC)
	databaseErr := errors.New("database offline")
	tests := []struct {
		name   string
		mutate func(*fakeFlowRepository)
	}{
		{name: "count", mutate: func(repository *fakeFlowRepository) {
			repository.countTransactions = func(context.Context, uint64, flowsrepo.TimeWindow) (int64, error) { return 0, databaseErr }
		}},
		{name: "list", mutate: func(repository *fakeFlowRepository) {
			repository.countTransactions = func(context.Context, uint64, flowsrepo.TimeWindow) (int64, error) { return 1, nil }
			repository.listTransactions = func(context.Context, uint64, flowsrepo.TimeWindow, int, int) ([]flowsrepo.TransactionRecord, error) {
				return nil, databaseErr
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := detailRepository(flowTime)
			test.mutate(repository)
			service := NewService(repository, ServiceOptions{Location: time.UTC})
			_, err := service.GetFlowDetail(context.Background(), 44, "2026-07-18 11:00:00", 1, 100)
			if !errors.Is(err, ErrServiceUnavailable) {
				t.Fatalf("expected unavailable, got %v", err)
			}
		})
	}
}

func TestServiceRejectsInvalidDetailArguments(t *testing.T) {
	service := NewService(&fakeFlowRepository{}, ServiceOptions{Location: time.UTC})
	for _, call := range []func() error{
		func() error {
			_, err := service.GetFlowDetail(context.Background(), 0, "2026-07-18 11:00:00", 1, 100)
			return err
		},
		func() error { _, err := service.GetFlowDetail(context.Background(), 44, "", 1, 100); return err },
		func() error { _, err := service.GetFlowDetail(context.Background(), 44, "bad", 1, 100); return err },
		func() error {
			_, err := service.GetFlowDetail(context.Background(), 44, "2026-07-18 11:00:00", -1, 100)
			return err
		},
		func() error {
			_, err := service.GetFlowDetail(context.Background(), 44, "2026-07-18 11:00:00", 1, -1)
			return err
		},
	} {
		if err := call(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("expected invalid argument, got %v", err)
		}
	}
}

func baseFlowRecord(occurredAt time.Time) *flowsrepo.FlowRecord {
	return &flowsrepo.FlowRecord{
		ID: 10, FlowID: 44, OccurredAt: occurredAt, SourceIPv4: 0xc0000201,
		DestinationIPv4: 0xc6336401, SourcePort: 1234, DestinationPort: 443,
		Transport: "TCP", Application: "HTTP", PacketCount: 3, ByteCount: 300,
		UpBytes: 100, DownBytes: 200, Duration: 10,
	}
}

func detailRepository(flowTime time.Time) *fakeFlowRepository {
	return &fakeFlowRepository{findFlow: func(context.Context, uint64, flowsrepo.TimeWindow) (*flowsrepo.FlowRecord, error) {
		return baseFlowRecord(flowTime), nil
	}}
}

func assertDetailWindow(t *testing.T, flowID uint64, window flowsrepo.TimeWindow, center time.Time) {
	t.Helper()
	if flowID != 44 || !window.Begin.Equal(center.Add(-time.Hour)) || !window.End.Equal(center.Add(time.Hour)) {
		t.Fatalf("unexpected detail lookup: flow=%d window=%+v", flowID, window)
	}
}

type fakeFlowRepository struct {
	search            func(context.Context, models.TrafficFlowQuery) ([]flowsrepo.FlowRecord, int64, error)
	findFlow          func(context.Context, uint64, flowsrepo.TimeWindow) (*flowsrepo.FlowRecord, error)
	countTransactions func(context.Context, uint64, flowsrepo.TimeWindow) (int64, error)
	listTransactions  func(context.Context, uint64, flowsrepo.TimeWindow, int, int) ([]flowsrepo.TransactionRecord, error)
}

func (fake *fakeFlowRepository) SearchFlows(ctx context.Context, query models.TrafficFlowQuery) ([]flowsrepo.FlowRecord, int64, error) {
	if fake.search == nil {
		return nil, 0, nil
	}
	return fake.search(ctx, query)
}

func (fake *fakeFlowRepository) FindFlow(ctx context.Context, flowID uint64, window flowsrepo.TimeWindow) (*flowsrepo.FlowRecord, error) {
	if fake.findFlow == nil {
		return nil, flowsrepo.ErrNotFound
	}
	return fake.findFlow(ctx, flowID, window)
}

func (fake *fakeFlowRepository) CountTransactions(ctx context.Context, flowID uint64, window flowsrepo.TimeWindow) (int64, error) {
	if fake.countTransactions == nil {
		return 0, nil
	}
	return fake.countTransactions(ctx, flowID, window)
}

func (fake *fakeFlowRepository) ListTransactions(ctx context.Context, flowID uint64, window flowsrepo.TimeWindow, limit, offset int) ([]flowsrepo.TransactionRecord, error) {
	if fake.listTransactions == nil {
		return nil, nil
	}
	return fake.listTransactions(ctx, flowID, window, limit, offset)
}
