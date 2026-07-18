package flows

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/DATA-DOG/go-sqlmock"
)

var (
	flowColumns = []string{
		"id", "occurred_at", "flow_id", "src_ipv4", "dst_ipv4", "src_ipv6", "dst_ipv6",
		"src_port", "dst_port", "ip_proto", "application", "pkt_count", "byte_count",
		"up_bytes", "down_bytes", "duration",
	}
	transactionColumns = []string{"id", "flow_id", "tx_id", "occurred_at", "traffic_log_type", "content"}
)

func TestRepositorySearchFlowsUsesStablePagingAndTimeWindow(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()

	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\) FROM network_flow WHERE flow_end_time >= \\? AND flow_end_time <= \\?").
		WithArgs(begin, end).
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(1))
	mock.ExpectQuery("(?s)SELECT .* FROM network_flow WHERE flow_end_time >= \\? AND flow_end_time <= \\?.*ORDER BY flow_end_time DESC, id DESC LIMIT \\? OFFSET \\?").
		WithArgs(begin, end, 50, 0).
		WillReturnRows(flowRows(begin))

	items, total, err := repository.SearchFlows(context.Background(), models.TrafficFlowQuery{
		BeginTime: begin,
		EndTime:   end,
		Page:      1,
		PageSize:  50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != 10 || items[0].FlowID != 44 {
		t.Fatalf("unexpected result: total=%d items=%+v", total, items)
	}
	assertExpectations(t, mock)
}

func TestRepositorySearchFlowsAppliesIndexedFilters(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	flowID := uint64(44)
	source := uint32(0xc000020a)
	destination := uint32(0xc633640a)
	trafficLogType := 8
	query := models.TrafficFlowQuery{
		BeginTime:         begin,
		EndTime:           end,
		Page:              2,
		PageSize:          20,
		Offset:            20,
		FlowID:            &flowID,
		SourceIPv4:        &source,
		DestinationIPv4:   &destination,
		TransportProtocol: intPointer(6),
		TrafficLogType:    &trafficLogType,
	}
	args := []driver.Value{begin, end, flowID, source, destination, 6, trafficLogType}
	filterPattern := "(?s)flow_id = \\?.*source_endpoint_ip = UNHEX\\(LPAD\\(HEX\\(\\?\\), 8, '0'\\)\\).*" +
		"destination_endpoint_ip = UNHEX\\(LPAD\\(HEX\\(\\?\\), 8, '0'\\)\\).*protocol_layer4 = \\?.*traffic_log_type = \\?"

	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\) FROM network_flow.*" + filterPattern).
		WithArgs(args...).
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(0))
	listArgs := append(append([]driver.Value{}, args...), 20, 20)
	mock.ExpectQuery("(?s)SELECT .* FROM network_flow.*" + filterPattern + ".*ORDER BY flow_end_time DESC, id DESC LIMIT \\? OFFSET \\?").
		WithArgs(listArgs...).
		WillReturnRows(sqlmock.NewRows(flowColumns))

	items, total, err := repository.SearchFlows(context.Background(), query)
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("unexpected filtered result: total=%d items=%d err=%v", total, len(items), err)
	}
	assertExpectations(t, mock)
}

func TestRepositorySearchFlowsUsesBinaryIPv6Filters(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()

	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\).*source_endpoint_ip = INET6_ATON\\(\\?\\).*destination_endpoint_ip = INET6_ATON\\(\\?\\)").
		WithArgs(begin, end, "2001:db8::1", "2001:db8::2").
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(0))
	mock.ExpectQuery("(?s)SELECT .*source_endpoint_ip = INET6_ATON\\(\\?\\).*destination_endpoint_ip = INET6_ATON\\(\\?\\).*LIMIT \\? OFFSET \\?").
		WithArgs(begin, end, "2001:db8::1", "2001:db8::2", 50, 0).
		WillReturnRows(sqlmock.NewRows(flowColumns))

	_, _, err := repository.SearchFlows(context.Background(), models.TrafficFlowQuery{
		BeginTime:       begin,
		EndTime:         end,
		Page:            1,
		PageSize:        50,
		SourceIPv6:      "2001:db8::1",
		DestinationIPv6: "2001:db8::2",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertExpectations(t, mock)
}

func TestRepositorySearchFlowsReturnsDatabaseError(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	databaseErr := errors.New("database offline")
	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\) FROM network_flow").
		WithArgs(begin, end).
		WillReturnError(databaseErr)

	_, _, err := repository.SearchFlows(context.Background(), models.TrafficFlowQuery{BeginTime: begin, EndTime: end})
	if !errors.Is(err, databaseErr) {
		t.Fatalf("expected database error, got %v", err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryFindFlowUsesBoundedWindow(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	mock.ExpectQuery("(?s)SELECT .*FROM network_flow WHERE flow_id = \\? AND flow_end_time >= \\? AND flow_end_time <= \\?.*ORDER BY flow_end_time DESC LIMIT 1").
		WithArgs(uint64(44), begin, end).
		WillReturnRows(flowRows(begin))

	item, err := repository.FindFlow(context.Background(), 44, TimeWindow{Begin: begin, End: end})
	if err != nil || item.FlowID != 44 || item.ByteCount != 300 {
		t.Fatalf("unexpected flow: %+v err=%v", item, err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryFindFlowReturnsNotFound(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	mock.ExpectQuery("(?s)SELECT .*FROM network_flow WHERE flow_id = \\?").
		WithArgs(uint64(99), begin, end).
		WillReturnError(sql.ErrNoRows)

	_, err := repository.FindFlow(context.Background(), 99, TimeWindow{Begin: begin, End: end})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryCountsAndPagesTransactionsInDatabase(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\) FROM network_flow_tx WHERE flow_id = \\? AND tx_time >= \\? AND tx_time <= \\?").
		WithArgs(uint64(44), begin, end).
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(3))
	mock.ExpectQuery("(?s)SELECT .*FROM network_flow_tx WHERE flow_id = \\? AND tx_time >= \\? AND tx_time <= \\?.*ORDER BY tx_time ASC, id ASC LIMIT \\? OFFSET \\?").
		WithArgs(uint64(44), begin, end, 2, 2).
		WillReturnRows(sqlmock.NewRows(transactionColumns).
			AddRow(uint64(72), uint64(44), uint64(9), begin.Add(time.Minute), 6, `{"data":[]}`))

	total, err := repository.CountTransactions(context.Background(), 44, TimeWindow{Begin: begin, End: end})
	if err != nil || total != 3 {
		t.Fatalf("unexpected transaction count: total=%d err=%v", total, err)
	}
	items, err := repository.ListTransactions(context.Background(), 44, TimeWindow{Begin: begin, End: end}, 2, 2)
	if err != nil || len(items) != 1 || items[0].ID != 72 {
		t.Fatalf("unexpected transaction page: items=%+v err=%v", items, err)
	}
	assertExpectations(t, mock)
}

func newMockRepository(t *testing.T) (*SQLRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	return New(db), mock, func() { _ = db.Close() }
}

func testWindow() (time.Time, time.Time) {
	begin := time.Date(2026, 7, 18, 10, 0, 0, 0, time.UTC)
	return begin, begin.Add(2 * time.Hour)
}

func flowRows(occurredAt time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(flowColumns).AddRow(
		uint64(10), occurredAt, uint64(44), uint64(0xc0000201), uint64(0xc6336401), "", "",
		1234, 443, "TCP", "HTTP", uint64(3), uint64(300), uint64(100), uint64(200), uint64(10),
	)
}

func assertExpectations(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func intPointer(value int) *int {
	return &value
}
