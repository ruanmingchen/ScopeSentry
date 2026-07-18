//go:build integration

package flows

import (
	"context"
	"database/sql"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/models"
	"github.com/Autumn-27/ScopeSentry/internal/platform/db/gybase"
)

func TestRepositoryIntegrationReadOnly(t *testing.T) {
	cfg, ok := integrationConfig()
	if !ok {
		t.Skip("approved gybase read-only connection is not configured")
	}

	database, err := sql.Open("mysql", gybase.BuildDSN(cfg))
	if err != nil {
		t.Fatal("open approved gybase connection")
	}
	t.Cleanup(func() { _ = database.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	if err := database.PingContext(ctx); err != nil {
		t.Fatal("ping approved gybase connection")
	}
	var one int
	if err := database.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatal("execute read-only connectivity query")
	}

	repository := New(database)
	end := time.Now()
	query := models.TrafficFlowQuery{
		Page:      1,
		PageSize:  1,
		Offset:    0,
		BeginTime: end.AddDate(0, 0, -7),
		EndTime:   end,
	}
	_, listSQL, args := buildFlowSearchSQL(query)
	assertExplainUsesIndex(t, ctx, database, listSQL, append(args, query.PageSize, query.Offset)...)

	before, totalBefore, err := repository.SearchFlows(ctx, query)
	if err != nil {
		t.Fatal("query read-only network flow page")
	}
	if len(before) == 0 {
		t.Skip("approved seven-day window has no network_flow rows")
	}

	known := before[0]
	window := TimeWindow{Begin: known.OccurredAt.Add(-time.Hour), End: known.OccurredAt.Add(time.Hour)}
	assertExplainUsesIndex(t, ctx, database, flowDetailSQL, known.FlowID, window.Begin, window.End)
	if _, err := repository.FindFlow(ctx, known.FlowID, window); err != nil {
		t.Fatal("query known read-only network flow detail")
	}

	if _, err := repository.CountTransactions(ctx, known.FlowID, window); err != nil {
		t.Fatal("count known read-only flow transactions")
	}
	assertExplainUsesIndex(t, ctx, database, transactionListSQL, known.FlowID, window.Begin, window.End, 1, 1)
	if _, err := repository.ListTransactions(ctx, known.FlowID, window, 1, 1); err != nil {
		t.Fatal("query read-only transaction second page")
	}

	filteredQuery := query
	filteredQuery.FlowID = &known.FlowID
	if known.SourceIPv6 != "" {
		filteredQuery.SourceIPv6 = known.SourceIPv6
	} else {
		filteredQuery.SourceIPv4 = &known.SourceIPv4
	}
	if known.DestinationIPv6 != "" {
		filteredQuery.DestinationIPv6 = known.DestinationIPv6
	} else {
		filteredQuery.DestinationIPv4 = &known.DestinationIPv4
	}
	_, filteredListSQL, filteredArgs := buildFlowSearchSQL(filteredQuery)
	assertExplainUsesIndex(t, ctx, database, filteredListSQL, append(filteredArgs, 1, 0)...)

	after, totalAfter, err := repository.SearchFlows(ctx, query)
	if err != nil {
		t.Fatal("repeat read-only network flow page")
	}
	if totalBefore != totalAfter || firstFlowIdentity(before) != firstFlowIdentity(after) {
		t.Fatal("source rows changed during read-only integration test")
	}
}

func assertExplainUsesIndex(t *testing.T, ctx context.Context, database *sql.DB, statement string, args ...any) {
	t.Helper()
	rows, err := database.QueryContext(ctx, "EXPLAIN "+statement, args...)
	if err != nil {
		t.Fatal("execute approved read-only EXPLAIN")
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal("read approved EXPLAIN columns")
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
		t.Fatal("approved EXPLAIN did not return type and key columns")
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
			t.Fatal("scan approved EXPLAIN row")
		}
		if strings.EqualFold(string(values[typeIndex]), "ALL") || len(values[keyIndex]) == 0 {
			t.Fatal("approved EXPLAIN selected a full scan instead of an index")
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal("iterate approved EXPLAIN rows")
	}
	if !found {
		t.Fatal("approved EXPLAIN returned no plan rows")
	}
}

func integrationConfig() (config.GybaseConfig, bool) {
	if os.Getenv("GYBASE_ENABLE") != "true" && os.Getenv("GYBASE_ENABLE") != "1" {
		return config.GybaseConfig{}, false
	}
	port, err := strconv.Atoi(os.Getenv("GYBASE_PORT"))
	if err != nil || port <= 0 {
		return config.GybaseConfig{}, false
	}
	cfg := config.GybaseConfig{
		Enable:   true,
		IP:       os.Getenv("GYBASE_IP"),
		Port:     port,
		Database: os.Getenv("GYBASE_DATABASE"),
		Username: os.Getenv("GYBASE_USER"),
		Password: os.Getenv("GYBASE_PASSWORD"),
		Params:   os.Getenv("GYBASE_PARAMS"),
	}
	if cfg.IP == "" || cfg.Database == "" || cfg.Username == "" {
		return config.GybaseConfig{}, false
	}
	if cfg.Params == "" {
		cfg.Params = "charset=utf8mb4&parseTime=true&loc=Local&timeout=5s&readTimeout=15s"
	}
	return cfg, true
}

func firstFlowIdentity(records []FlowRecord) string {
	if len(records) == 0 {
		return ""
	}
	return strconv.FormatUint(records[0].ID, 10) + "@" + records[0].OccurredAt.Format(time.RFC3339Nano)
}
