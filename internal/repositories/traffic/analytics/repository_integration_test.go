//go:build integration

package analytics

import (
	"context"
	"database/sql"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/platform/db/gybase"
)

func TestRepositoryIntegrationReadOnly(t *testing.T) {
	cfg, window, expected, ok := analyticsIntegrationConfig()
	if !ok {
		t.Skip("approved gybase read-only analytics replay is not configured")
	}
	database, err := sql.Open("mysql", gybase.BuildDSN(cfg))
	if err != nil {
		t.Fatal("open approved gybase read-only connection")
	}
	t.Cleanup(func() { _ = database.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	t.Cleanup(cancel)
	if err := database.PingContext(ctx); err != nil {
		t.Fatal("ping approved gybase read-only connection")
	}

	repository := New(database)
	alertCount, err := repository.CountAlerts(ctx, window)
	if err != nil || alertCount != expected.alertCount {
		t.Fatalf("fixed replay alert count mismatch: got %d", alertCount)
	}
	sourceCount, err := repository.CountDistinctSources(ctx, window)
	if err != nil || sourceCount != expected.sourceCount {
		t.Fatalf("fixed replay source count mismatch: got %d", sourceCount)
	}
	ruleCount, err := repository.CountDistinctRules(ctx, window)
	if err != nil || ruleCount != expected.ruleCount {
		t.Fatalf("fixed replay rule count mismatch: got %d", ruleCount)
	}
	trend, err := repository.AlertTrend(ctx, window, 15*time.Minute)
	if err != nil {
		t.Fatal("query fixed replay trend")
	}
	var trendTotal int64
	for _, point := range trend {
		trendTotal += point.AlertCount
	}
	if trendTotal != expected.alertCount {
		t.Fatalf("fixed replay trend total mismatch: got %d", trendTotal)
	}
	topSources, err := repository.TopSources(ctx, window, 20)
	if err != nil {
		t.Fatal("query fixed replay TopN sources")
	}
	if len(topSources) == 0 || topSources[0].SourceIP != expected.topSourceIP || topSources[0].Count != expected.topSourceCount {
		t.Fatal("fixed replay top source mismatch")
	}

	assertAnalyticsExplainUsesIndex(t, ctx, database, topSourcesSQL, window.Begin, window.End, 20)
	assertAnalyticsExplainUsesIndex(t, ctx, database, alertTrendSQL, int64(900), int64(900), window.Begin, window.End, int64(900))
	assertTopSourcesP95(t, ctx, repository, window)

	after, err := repository.CountAlerts(ctx, window)
	if err != nil || after != alertCount {
		t.Fatal("source count changed during read-only analytics replay")
	}
}

type analyticsExpected struct {
	alertCount     int64
	sourceCount    int64
	ruleCount      int64
	topSourceIP    string
	topSourceCount int64
}

func analyticsIntegrationConfig() (config.GybaseConfig, TimeWindow, analyticsExpected, bool) {
	if os.Getenv("GYBASE_ENABLE") != "true" && os.Getenv("GYBASE_ENABLE") != "1" {
		return config.GybaseConfig{}, TimeWindow{}, analyticsExpected{}, false
	}
	port, portErr := strconv.Atoi(os.Getenv("GYBASE_PORT"))
	begin, beginErr := time.ParseInLocation("2006-01-02 15:04:05", os.Getenv("GYBASE_ANALYTICS_BEGIN"), time.Local)
	end, endErr := time.ParseInLocation("2006-01-02 15:04:05", os.Getenv("GYBASE_ANALYTICS_END"), time.Local)
	alertCount, alertErr := strconv.ParseInt(os.Getenv("GYBASE_ANALYTICS_ALERT_COUNT"), 10, 64)
	sourceCount, sourceErr := strconv.ParseInt(os.Getenv("GYBASE_ANALYTICS_SOURCE_COUNT"), 10, 64)
	ruleCount, ruleErr := strconv.ParseInt(os.Getenv("GYBASE_ANALYTICS_RULE_COUNT"), 10, 64)
	topSourceCount, topSourceErr := strconv.ParseInt(os.Getenv("GYBASE_ANALYTICS_TOP_SOURCE_COUNT"), 10, 64)
	cfg := config.GybaseConfig{
		Enable: true, IP: os.Getenv("GYBASE_IP"), Port: port,
		Database: os.Getenv("GYBASE_DATABASE"), Username: os.Getenv("GYBASE_USER"),
		Password: os.Getenv("GYBASE_PASSWORD"), Params: os.Getenv("GYBASE_PARAMS"),
	}
	valid := portErr == nil && port > 0 && beginErr == nil && endErr == nil && !begin.After(end) &&
		alertErr == nil && sourceErr == nil && ruleErr == nil && topSourceErr == nil &&
		cfg.IP != "" && cfg.Database != "" && cfg.Username != "" && os.Getenv("GYBASE_ANALYTICS_TOP_SOURCE_IP") != ""
	if !valid {
		return config.GybaseConfig{}, TimeWindow{}, analyticsExpected{}, false
	}
	if cfg.Params == "" {
		cfg.Params = "charset=utf8mb4&parseTime=true&loc=Local&timeout=5s&readTimeout=15s"
	}
	return cfg, TimeWindow{Begin: begin, End: end}, analyticsExpected{
		alertCount: alertCount, sourceCount: sourceCount, ruleCount: ruleCount,
		topSourceIP: os.Getenv("GYBASE_ANALYTICS_TOP_SOURCE_IP"), topSourceCount: topSourceCount,
	}, true
}

func assertAnalyticsExplainUsesIndex(t *testing.T, ctx context.Context, database *sql.DB, statement string, args ...any) {
	t.Helper()
	rows, err := database.QueryContext(ctx, "EXPLAIN "+statement, args...)
	if err != nil {
		t.Fatal("execute approved read-only analytics EXPLAIN")
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal("read approved analytics EXPLAIN columns")
	}
	typeIndex, keyIndex := -1, -1
	for index, column := range columns {
		switch strings.ToLower(column) {
		case "type":
			typeIndex = index
		case "key":
			keyIndex = index
		}
	}
	if typeIndex < 0 || keyIndex < 0 {
		t.Fatal("approved analytics EXPLAIN omitted type or key")
	}
	found := false
	for rows.Next() {
		found = true
		values := make([]sql.RawBytes, len(columns))
		destinations := make([]any, len(columns))
		for index := range values {
			destinations[index] = &values[index]
		}
		if err := rows.Scan(destinations...); err != nil {
			t.Fatal("scan approved analytics EXPLAIN row")
		}
		if strings.EqualFold(string(values[typeIndex]), "ALL") || len(values[keyIndex]) == 0 {
			t.Fatal("approved analytics EXPLAIN selected a full scan")
		}
	}
	if err := rows.Err(); err != nil || !found {
		t.Fatal("iterate approved analytics EXPLAIN rows")
	}
}

func assertTopSourcesP95(t *testing.T, ctx context.Context, repository *SQLRepository, window TimeWindow) {
	t.Helper()
	durations := make([]time.Duration, 0, 20)
	for range 20 {
		started := time.Now()
		if _, err := repository.TopSources(ctx, window, 20); err != nil {
			t.Fatal("query approved TopN performance sample")
		}
		durations = append(durations, time.Since(started))
	}
	sort.Slice(durations, func(left, right int) bool { return durations[left] < durations[right] })
	if p95 := durations[18]; p95 >= 2*time.Second {
		t.Fatalf("approved TopN P95 exceeded 2s: %s", p95)
	}
}
