package alerts

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/DATA-DOG/go-sqlmock"
)

var (
	alertListColumns = []string{
		"id", "flow_id", "tx_id", "occurred_at", "sid", "risk_level",
		"src_ipv4", "dst_ipv4", "src_ipv6", "dst_ipv6", "src_port", "dst_port",
		"ip_proto", "application", "src_location", "dst_location", "alert_threat_type",
		"event_threat_type", "traffic_log_type", "threat_type_desc", "rule_msg",
	}
	alertDetailColumns = append(append([]string{}, alertListColumns...), "event_payload", "rule_content")
	flowColumns        = []string{
		"flow_id", "occurred_at", "src_ipv4", "dst_ipv4", "src_ipv6", "dst_ipv6",
		"src_port", "dst_port", "ip_proto", "application", "pkt_count", "byte_count",
		"up_bytes", "down_bytes", "duration",
	}
	transactionColumns = []string{"id", "flow_id", "tx_id", "occurred_at", "traffic_log_type", "content"}
)

func TestRepositorySearchAlertsWithoutFilters(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(1) FROM api_vulnerabilities av")).
		WithArgs(begin, end).
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(1))
	mock.ExpectQuery("(?s)SELECT .* FROM api_vulnerabilities av .*ORDER BY av\\.`time` DESC, av\\.id DESC LIMIT \\? OFFSET \\?").
		WithArgs(begin, end, 50, 0).
		WillReturnRows(alertListRow(begin))

	items, total, err := repository.SearchAlerts(context.Background(), models.TrafficAlertQuery{
		BeginTime: begin,
		EndTime:   end,
		Page:      1,
		PageSize:  50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != 10 || items[0].SID != 2100010 {
		t.Fatalf("unexpected search result: total=%d items=%+v", total, items)
	}
	assertExpectations(t, mock)
}

func TestRepositorySearchAlertsWithIPv4SIDSeverityAndKeyword(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	source := uint32(0xc000020a)
	sid := uint64(2100010)
	severity := 3
	query := models.TrafficAlertQuery{
		BeginTime:  begin,
		EndTime:    end,
		Page:       2,
		PageSize:   20,
		Offset:     20,
		SourceIPv4: &source,
		SID:        &sid,
		Severity:   &severity,
		Keyword:    "dns",
	}
	args := []driver.Value{begin, end, sid, severity, source, "dns", "dns", "dns", "dns", "dns"}

	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\).*av\\.matching_rule = \\?.*av\\.severity = \\?.*av\\.src_addr = UNHEX.*CAST\\(av\\.matching_rule AS CHAR\\) LIKE").
		WithArgs(args...).
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(0))
	listArgs := append(append([]driver.Value{}, args...), 20, 20)
	mock.ExpectQuery("(?s)SELECT .*av\\.matching_rule = \\?.*av\\.severity = \\?.*av\\.src_addr = UNHEX.*ORDER BY av\\.`time` DESC, av\\.id DESC LIMIT \\? OFFSET \\?").
		WithArgs(listArgs...).
		WillReturnRows(sqlmock.NewRows(alertListColumns))

	items, total, err := repository.SearchAlerts(context.Background(), query)
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("unexpected filtered result: total=%d items=%d err=%v", total, len(items), err)
	}
	assertExpectations(t, mock)
}

func TestRepositorySearchAlertsWithIPv6(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	query := models.TrafficAlertQuery{
		BeginTime:       begin,
		EndTime:         end,
		Page:            1,
		PageSize:        50,
		SourceIPv6:      "2001:db8::1",
		DestinationIPv6: "2001:db8::2",
	}

	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\).*av\\.src_addr = INET6_ATON\\(\\?\\).*av\\.dst_addr = INET6_ATON\\(\\?\\)").
		WithArgs(begin, end, "2001:db8::1", "2001:db8::2").
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(0))
	mock.ExpectQuery("(?s)SELECT .*av\\.src_addr = INET6_ATON\\(\\?\\).*av\\.dst_addr = INET6_ATON\\(\\?\\).*LIMIT \\? OFFSET \\?").
		WithArgs(begin, end, "2001:db8::1", "2001:db8::2", 50, 0).
		WillReturnRows(sqlmock.NewRows(alertListColumns))

	_, _, err := repository.SearchAlerts(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	assertExpectations(t, mock)
}

func TestRepositorySearchAlertsReturnsDatabaseError(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	databaseErr := errors.New("database offline")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(1) FROM api_vulnerabilities av")).
		WithArgs(begin, end).
		WillReturnError(databaseErr)

	_, _, err := repository.SearchAlerts(context.Background(), models.TrafficAlertQuery{BeginTime: begin, EndTime: end, Page: 1, PageSize: 50})
	if !errors.Is(err, databaseErr) {
		t.Fatalf("expected database error, got %v", err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryFindAlert(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	mock.ExpectQuery("(?s)SELECT .*asr\\.suricata_detail AS rule_content.*WHERE av\\.id = \\?.*av\\.`time` >= \\?.*av\\.`time` <= \\?.*LIMIT 1").
		WithArgs(uint64(10), begin, end).
		WillReturnRows(alertDetailRow(begin))

	item, err := repository.FindAlert(context.Background(), 10, TimeWindow{Begin: begin, End: end})
	if err != nil {
		t.Fatal(err)
	}
	if item.ID != 10 || item.EventPayload != `{"sample":true}` || item.RuleContent == "" {
		t.Fatalf("unexpected alert detail: %+v", item)
	}
	assertExpectations(t, mock)
}

func TestRepositoryFindAlertReturnsNotFound(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	mock.ExpectQuery("(?s)SELECT .*FROM api_vulnerabilities av.*WHERE av\\.id = \\?").
		WithArgs(uint64(99), begin, end).
		WillReturnError(sql.ErrNoRows)

	_, err := repository.FindAlert(context.Background(), 99, TimeWindow{Begin: begin, End: end})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryFindFlowAndTransaction(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	mock.ExpectQuery("(?s)SELECT .*FROM network_flow WHERE flow_id = \\?.*flow_end_time >= \\?.*flow_end_time <= \\?.*LIMIT 1").
		WithArgs(uint64(44), begin, end).
		WillReturnRows(sqlmock.NewRows(flowColumns).AddRow(
			uint64(44), begin, uint64(0xc0000201), uint64(0xc6336401), "", "", 1234, 443,
			"TCP", "HTTP", uint64(3), uint64(300), uint64(100), uint64(200), uint64(10),
		))
	flow, err := repository.FindFlow(context.Background(), 44, TimeWindow{Begin: begin, End: end})
	if err != nil || flow.FlowID != 44 || flow.ByteCount != 300 {
		t.Fatalf("unexpected flow: %+v err=%v", flow, err)
	}

	mock.ExpectQuery("(?s)SELECT .*FROM network_flow_tx WHERE flow_id = \\?.*tx_id = \\?.*tx_time >= \\?.*tx_time <= \\?.*LIMIT 1").
		WithArgs(uint64(44), uint64(7), begin, end).
		WillReturnRows(sqlmock.NewRows(transactionColumns).AddRow(uint64(70), uint64(44), uint64(7), begin, 8, `{"http":{}}`))
	tx, err := repository.FindTransaction(context.Background(), 44, 7, TimeWindow{Begin: begin, End: end})
	if err != nil || tx.TxID != 7 || tx.Content == "" {
		t.Fatalf("unexpected transaction: %+v err=%v", tx, err)
	}
	assertExpectations(t, mock)
}

func TestRepositoryFindDNSCandidates(t *testing.T) {
	repository, mock, closeDB := newMockRepository(t)
	defer closeDB()
	begin, end := testWindow()
	mock.ExpectQuery("(?s)SELECT .*FROM network_flow_tx WHERE flow_id = \\?.*traffic_log_type = 6.*tx_time >= \\?.*tx_time <= \\?.*ORDER BY tx_time ASC, id ASC LIMIT \\?").
		WithArgs(uint64(44), begin, end, 50).
		WillReturnRows(sqlmock.NewRows(transactionColumns).
			AddRow(uint64(1), uint64(44), uint64(1), begin, 6, `{"query_domain":"example.test"}`).
			AddRow(uint64(2), uint64(44), uint64(2), begin.Add(time.Second), 6, `{"dns_answers":["192.0.2.1"]}`))

	items, err := repository.FindDNSCandidates(context.Background(), 44, TimeWindow{Begin: begin, End: end}, 99)
	if err != nil || len(items) != 2 {
		t.Fatalf("unexpected DNS candidates: items=%d err=%v", len(items), err)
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

func alertListRow(occurredAt time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(alertListColumns).AddRow(
		uint64(10), uint64(44), uint64(7), occurredAt, uint64(2100010), 3,
		uint64(0xc0000201), uint64(0xc6336401), "", "", 1234, 443, 6, "HTTP",
		"", "", "web_attack", "command", 8, "Web attack", "Example rule",
	)
}

func alertDetailRow(occurredAt time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(alertDetailColumns).AddRow(
		uint64(10), uint64(44), uint64(7), occurredAt, uint64(2100010), 3,
		uint64(0xc0000201), uint64(0xc6336401), "", "", 1234, 443, 6, "HTTP",
		"", "", "web_attack", "command", 8, "Web attack", "Example rule",
		`{"sample":true}`, "alert tcp any any -> any any",
	)
}

func assertExpectations(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
