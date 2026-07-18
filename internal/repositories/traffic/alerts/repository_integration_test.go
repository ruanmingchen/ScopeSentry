//go:build integration

package alerts

import (
	"context"
	"database/sql"
	"os"
	"strconv"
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
	query := models.TrafficAlertQuery{
		Page:      1,
		PageSize:  1,
		Offset:    0,
		BeginTime: end.AddDate(0, 0, -7),
		EndTime:   end,
	}
	before, totalBefore, err := repository.SearchAlerts(ctx, query)
	if err != nil {
		t.Fatal("query read-only traffic alert page")
	}
	if len(before) > 0 {
		center := before[0].OccurredAt
		if _, err := repository.FindAlert(ctx, before[0].ID, TimeWindow{
			Begin: center.Add(-time.Hour),
			End:   center.Add(time.Hour),
		}); err != nil {
			t.Fatal("query known read-only traffic alert detail")
		}
	}

	after, totalAfter, err := repository.SearchAlerts(ctx, query)
	if err != nil {
		t.Fatal("repeat read-only traffic alert page")
	}
	if totalBefore != totalAfter || firstAlertIdentity(before) != firstAlertIdentity(after) {
		t.Fatal("source rows changed during read-only integration test")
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

func firstAlertIdentity(records []AlertRecord) string {
	if len(records) == 0 {
		return ""
	}
	return strconv.FormatUint(records[0].ID, 10) + "@" + records[0].OccurredAt.Format(time.RFC3339Nano)
}
