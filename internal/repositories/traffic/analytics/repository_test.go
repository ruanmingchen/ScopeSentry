package analytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRepositoryCountQueriesUseTheSameTimeWindow(t *testing.T) {
	repository, mock, closeDB := newAnalyticsMockRepository(t)
	defer closeDB()
	window := analyticsTestWindow()

	tests := []struct {
		name    string
		pattern string
		call    func() (int64, error)
		want    int64
	}{
		{"alerts", "SELECT COUNT\\(1\\) FROM api_vulnerabilities WHERE `time` >= \\? AND `time` <= \\?", func() (int64, error) { return repository.CountAlerts(context.Background(), window) }, 12},
		{"sources", "SELECT COUNT\\(DISTINCT CONCAT.*FROM api_vulnerabilities WHERE `time` >= \\? AND `time` <= \\?", func() (int64, error) { return repository.CountDistinctSources(context.Background(), window) }, 4},
		{"rules", "SELECT COUNT\\(DISTINCT matching_rule\\).*FROM api_vulnerabilities WHERE `time` >= \\? AND `time` <= \\?", func() (int64, error) { return repository.CountDistinctRules(context.Background(), window) }, 3},
	}
	for _, test := range tests {
		mock.ExpectQuery("(?s)"+test.pattern).WithArgs(window.Begin, window.End).
			WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(test.want))
		got, err := test.call()
		if err != nil || got != test.want {
			t.Fatalf("%s count = %d, err=%v", test.name, got, err)
		}
	}
	assertAnalyticsExpectations(t, mock)
}

func TestRepositoryAggregateQueriesUseStableOrderingBucketsAndLimits(t *testing.T) {
	repository, mock, closeDB := newAnalyticsMockRepository(t)
	defer closeDB()
	window := analyticsTestWindow()

	mock.ExpectQuery("(?s)FROM_UNIXTIME\\(FLOOR\\(UNIX_TIMESTAMP\\(`time`\\) / \\?\\) \\* \\?\\).*WHERE `time` >= \\? AND `time` <= \\?.*ORDER BY bucket_start ASC").
		WithArgs(int64(900), int64(900), window.Begin, window.End, int64(900)).
		WillReturnRows(sqlmock.NewRows([]string{"bucket_start", "alert_count", "source_count"}).AddRow(window.Begin, 2, 1))
	trend, err := repository.AlertTrend(context.Background(), window, 15*time.Minute)
	if err != nil || len(trend) != 1 || trend[0].AlertCount != 2 {
		t.Fatalf("trend = %+v, err=%v", trend, err)
	}

	mock.ExpectQuery("(?s)FROM api_vulnerabilities.*GROUP BY protocol_layer3, src_addr.*ORDER BY alert_count DESC, source_ip_text ASC LIMIT \\?").
		WithArgs(window.Begin, window.End, 20).
		WillReturnRows(sqlmock.NewRows([]string{"src_ipv4", "src_ipv6", "source_ip_text", "location", "alert_count", "top_threat"}).
			AddRow(uint64(0xc0000201), "", "192.0.2.1", "CN", 5, "web_attack"))
	sources, err := repository.TopSources(context.Background(), window, 20)
	if err != nil || len(sources) != 1 || sources[0].Count != 5 {
		t.Fatalf("sources = %+v, err=%v", sources, err)
	}

	mock.ExpectQuery("(?s)GROUP BY matching_rule.*ORDER BY alert_count DESC, sid ASC LIMIT \\?").
		WithArgs(window.Begin, window.End, 20).
		WillReturnRows(sqlmock.NewRows([]string{"sid", "label", "alert_count"}).AddRow(2100010, "web_attack", 4))
	rules, err := repository.TopRules(context.Background(), window, 20)
	if err != nil || len(rules) != 1 || rules[0].SID != 2100010 {
		t.Fatalf("rules = %+v, err=%v", rules, err)
	}

	mock.ExpectQuery("(?s)COALESCE\\(CAST\\(severity AS CHAR\\), 'unknown'\\).*GROUP BY severity_key.*ORDER BY alert_count DESC, severity_key ASC").
		WithArgs(window.Begin, window.End).
		WillReturnRows(sqlmock.NewRows([]string{"bucket_key", "alert_count"}).AddRow("3", 7))
	severity, err := repository.SeverityDistribution(context.Background(), window)
	if err != nil || len(severity) != 1 || severity[0].Key != "3" {
		t.Fatalf("severity = %+v, err=%v", severity, err)
	}

	mock.ExpectQuery("(?s)COALESCE\\(NULLIF\\(alert_threat_type, ''\\).*GROUP BY threat_key.*ORDER BY alert_count DESC, threat_key ASC").
		WithArgs(window.Begin, window.End).
		WillReturnRows(sqlmock.NewRows([]string{"bucket_key", "alert_count"}).AddRow("web_attack", 6))
	threats, err := repository.ThreatDistribution(context.Background(), window)
	if err != nil || len(threats) != 1 || threats[0].Count != 6 {
		t.Fatalf("threats = %+v, err=%v", threats, err)
	}

	mock.ExpectQuery("(?s)DATE_FORMAT\\(`time`, '%Y-%m-%d'\\).*GROUP BY stat_date.*ORDER BY stat_date ASC").
		WithArgs(window.Begin, window.End).
		WillReturnRows(sqlmock.NewRows([]string{"stat_date", "alert_count", "source_count", "target_count"}).AddRow("2026-07-18", 8, 3, 2))
	daily, err := repository.DailyStatistics(context.Background(), window)
	if err != nil || len(daily) != 1 || daily[0].TargetCount != 2 {
		t.Fatalf("daily = %+v, err=%v", daily, err)
	}
	assertAnalyticsExpectations(t, mock)
}

func TestRepositoryLatestWorkbenchAndLoginQueriesAreBounded(t *testing.T) {
	repository, mock, closeDB := newAnalyticsMockRepository(t)
	defer closeDB()
	window := analyticsTestWindow()

	mock.ExpectQuery("(?s)FROM api_vulnerabilities av.*WHERE av\\.`time` >= \\? AND av\\.`time` <= \\?.*ORDER BY av\\.`time` DESC, av\\.id DESC LIMIT \\?").
		WithArgs(window.Begin, window.End, 10).
		WillReturnRows(sqlmock.NewRows(alertColumns()).AddRow(uint64(1), window.End, 3, "web_attack", uint64(0xc0000201), "", "192.0.2.1", uint64(0xc6336401), "", "198.51.100.1", 443, uint64(2100010), uint64(44), uint64(7)))
	alerts, err := repository.LatestAlerts(context.Background(), window, 10)
	if err != nil || len(alerts) != 1 || alerts[0].ID != 1 {
		t.Fatalf("alerts = %+v, err=%v", alerts, err)
	}

	mock.ExpectQuery("(?s)FROM block_host WHERE block_start_time >= \\? AND block_start_time <= \\?.*ORDER BY block_start_time DESC, id DESC LIMIT \\?").
		WithArgs(window.Begin, window.End, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "block_start_time", "src_ipv4", "location", "policy_name", "block_end_time", "alert_id", "status"}).
			AddRow(uint64(9), window.End, uint64(0xc0000201), "CN", "manual", window.End.Add(time.Hour), uint64(1), 1))
	blocks, err := repository.LatestBlockRecords(context.Background(), window, 10)
	if err != nil || len(blocks) != 1 || blocks[0].Status != 1 {
		t.Fatalf("blocks = %+v, err=%v", blocks, err)
	}

	mock.ExpectQuery("(?s)FROM workbench_data.*data_date = DATE\\(\\?\\).*ORDER BY update_time DESC LIMIT 1").
		WithArgs(window.End).
		WillReturnRows(sqlmock.NewRows([]string{"calculated_quantity"}).AddRow(11))
	mock.ExpectQuery("(?s)FROM workbench_data.*data_date >= DATE\\(\\?\\).*data_date <= DATE\\(\\?\\).*ORDER BY data_date ASC").
		WithArgs(window.Begin, window.End).
		WillReturnRows(sqlmock.NewRows([]string{"data_date", "calculated_quantity"}).AddRow("2026-07-18", 11))
	workbench, err := repository.WorkbenchKPI(context.Background(), window)
	if err != nil || workbench.TodayAlertTotal == nil || *workbench.TodayAlertTotal != 11 || len(workbench.DailyTrend) != 1 {
		t.Fatalf("workbench = %+v, err=%v", workbench, err)
	}

	mock.ExpectQuery("(?s)FROM network_flow_tx.*tx_time >= \\? AND tx_time <= \\?.*traffic_log_type IN \\(8, 31\\).*ORDER BY tx_time DESC, id DESC LIMIT \\?").
		WithArgs(window.Begin, window.End, 3000).
		WillReturnRows(sqlmock.NewRows(transactionColumns()).AddRow(uint64(5), uint64(44), uint64(7), window.End, 8, `{"http":{"username":"alice"}}`))
	transactions, err := repository.TransactionsForLoginAnalysis(context.Background(), window, 9000)
	if err != nil || len(transactions) != 1 || transactions[0].TrafficLogType != 8 {
		t.Fatalf("transactions = %+v, err=%v", transactions, err)
	}
	assertAnalyticsExpectations(t, mock)
}

func TestRepositoryReturnsEmptySlicesAndDatabaseErrors(t *testing.T) {
	repository, mock, closeDB := newAnalyticsMockRepository(t)
	defer closeDB()
	window := analyticsTestWindow()

	mock.ExpectQuery("(?s)FROM api_vulnerabilities.*GROUP BY matching_rule").WithArgs(window.Begin, window.End, 20).
		WillReturnRows(sqlmock.NewRows([]string{"sid", "label", "alert_count"}))
	items, err := repository.TopRules(context.Background(), window, 20)
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("empty items = %#v, err=%v", items, err)
	}

	databaseErr := errors.New("database offline")
	mock.ExpectQuery("(?s)SELECT COUNT\\(1\\) FROM api_vulnerabilities").WithArgs(window.Begin, window.End).WillReturnError(databaseErr)
	_, err = repository.CountAlerts(context.Background(), window)
	if !errors.Is(err, databaseErr) {
		t.Fatalf("error = %v, want database error", err)
	}
	assertAnalyticsExpectations(t, mock)
}

func newAnalyticsMockRepository(t *testing.T) (*SQLRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	return New(database), mock, func() { _ = database.Close() }
}

func analyticsTestWindow() TimeWindow {
	begin := time.Date(2026, 7, 18, 10, 0, 0, 0, time.UTC)
	return TimeWindow{Begin: begin, End: begin.Add(2 * time.Hour)}
}

func alertColumns() []string {
	return []string{"id", "occurred_at", "severity", "threat_type", "src_ipv4", "src_ipv6", "source_ip_text", "dst_ipv4", "dst_ipv6", "destination_ip_text", "dst_port", "sid", "flow_id", "tx_id"}
}

func transactionColumns() []string {
	return []string{"id", "flow_id", "tx_id", "occurred_at", "traffic_log_type", "content"}
}

func assertAnalyticsExpectations(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
