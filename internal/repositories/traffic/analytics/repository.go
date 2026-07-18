package analytics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const maximumLoginTransactions = 3000

type SQLRepository struct {
	db *sql.DB
}

func New(database *sql.DB) *SQLRepository {
	return &SQLRepository{db: database}
}

func (repository *SQLRepository) CountAlerts(ctx context.Context, window TimeWindow) (int64, error) {
	return repository.count(ctx, "count traffic alerts", countAlertsSQL, window)
}

func (repository *SQLRepository) CountDistinctSources(ctx context.Context, window TimeWindow) (int64, error) {
	return repository.count(ctx, "count traffic sources", countDistinctSourcesSQL, window)
}

func (repository *SQLRepository) CountDistinctRules(ctx context.Context, window TimeWindow) (int64, error) {
	return repository.count(ctx, "count traffic rules", countDistinctRulesSQL, window)
}

func (repository *SQLRepository) count(ctx context.Context, operation, query string, window TimeWindow) (int64, error) {
	var total int64
	if err := repository.db.QueryRowContext(ctx, query, window.Begin, window.End).Scan(&total); err != nil {
		return 0, fmt.Errorf("%s: %w", operation, err)
	}
	return total, nil
}

func (repository *SQLRepository) AlertTrend(ctx context.Context, window TimeWindow, bucket time.Duration) ([]TrendRecord, error) {
	seconds := int64(bucket / time.Second)
	return queryRecords(ctx, repository.db, "query traffic alert trend", alertTrendSQL,
		[]any{seconds, seconds, window.Begin, window.End, seconds},
		func(scanner rowScanner) (TrendRecord, error) {
			var record TrendRecord
			err := scanner.Scan(&record.BucketStart, &record.AlertCount, &record.SourceCount)
			return record, err
		})
}

func (repository *SQLRepository) TopSources(ctx context.Context, window TimeWindow, limit int) ([]SourceRecord, error) {
	return queryRecords(ctx, repository.db, "query top traffic sources", topSourcesSQL,
		[]any{window.Begin, window.End, limit}, scanSourceRecord)
}

func (repository *SQLRepository) TopRules(ctx context.Context, window TimeWindow, limit int) ([]RuleRecord, error) {
	return queryRecords(ctx, repository.db, "query top traffic rules", topRulesSQL,
		[]any{window.Begin, window.End, limit}, func(scanner rowScanner) (RuleRecord, error) {
			var record RuleRecord
			err := scanner.Scan(&record.SID, &record.Label, &record.Count)
			return record, err
		})
}

func (repository *SQLRepository) SeverityDistribution(ctx context.Context, window TimeWindow) ([]BucketRecord, error) {
	return repository.bucketRecords(ctx, "query traffic severity distribution", severityDistributionSQL, window)
}

func (repository *SQLRepository) ThreatDistribution(ctx context.Context, window TimeWindow) ([]BucketRecord, error) {
	return repository.bucketRecords(ctx, "query traffic threat distribution", threatDistributionSQL, window)
}

func (repository *SQLRepository) bucketRecords(ctx context.Context, operation, query string, window TimeWindow) ([]BucketRecord, error) {
	return queryRecords(ctx, repository.db, operation, query, []any{window.Begin, window.End},
		func(scanner rowScanner) (BucketRecord, error) {
			var record BucketRecord
			err := scanner.Scan(&record.Key, &record.Count)
			return record, err
		})
}

func (repository *SQLRepository) DailyStatistics(ctx context.Context, window TimeWindow) ([]DailyRecord, error) {
	return queryRecords(ctx, repository.db, "query daily traffic statistics", dailyStatisticsSQL,
		[]any{window.Begin, window.End}, func(scanner rowScanner) (DailyRecord, error) {
			var record DailyRecord
			err := scanner.Scan(&record.Date, &record.AlertCount, &record.SourceCount, &record.TargetCount)
			return record, err
		})
}

func (repository *SQLRepository) LatestAlerts(ctx context.Context, window TimeWindow, limit int) ([]AlertRecord, error) {
	return queryRecords(ctx, repository.db, "query latest traffic alerts", latestAlertsSQL,
		[]any{window.Begin, window.End, limit}, scanAlertRecord)
}

func (repository *SQLRepository) LatestBlockRecords(ctx context.Context, window TimeWindow, limit int) ([]BlockRecord, error) {
	return queryRecords(ctx, repository.db, "query latest block records", latestBlockRecordsSQL,
		[]any{window.Begin, window.End, limit}, func(scanner rowScanner) (BlockRecord, error) {
			var record BlockRecord
			var ipv4 uint64
			err := scanner.Scan(&record.ID, &record.StartedAt, &ipv4, &record.Location, &record.PolicyName,
				&record.EndsAt, &record.AlertID, &record.Status)
			record.SourceIPv4 = uint32(ipv4)
			return record, err
		})
}

func (repository *SQLRepository) WorkbenchKPI(ctx context.Context, window TimeWindow) (*WorkbenchRecord, error) {
	record := &WorkbenchRecord{DailyTrend: []WorkbenchPoint{}}
	var total int64
	err := repository.db.QueryRowContext(ctx, workbenchTotalSQL, window.End).Scan(&total)
	if err == nil {
		record.TodayAlertTotal = &total
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("query workbench alert total: %w", err)
	}
	trend, err := queryRecords(ctx, repository.db, "query workbench trend", workbenchTrendSQL,
		[]any{window.Begin, window.End}, func(scanner rowScanner) (WorkbenchPoint, error) {
			var point WorkbenchPoint
			err := scanner.Scan(&point.Date, &point.Count)
			return point, err
		})
	if err != nil {
		return nil, err
	}
	record.DailyTrend = trend
	return record, nil
}

func (repository *SQLRepository) TransactionsForLoginAnalysis(ctx context.Context, window TimeWindow, limit int) ([]TransactionRecord, error) {
	if limit < 1 || limit > maximumLoginTransactions {
		limit = maximumLoginTransactions
	}
	return queryRecords(ctx, repository.db, "query login transactions", loginTransactionsSQL,
		[]any{window.Begin, window.End, limit}, func(scanner rowScanner) (TransactionRecord, error) {
			var record TransactionRecord
			err := scanner.Scan(&record.ID, &record.FlowID, &record.TransactionID, &record.OccurredAt,
				&record.TrafficLogType, &record.Content)
			return record, err
		})
}

type rowScanner interface {
	Scan(...any) error
}

func scanSourceRecord(scanner rowScanner) (SourceRecord, error) {
	var record SourceRecord
	var ipv4 sql.NullInt64
	err := scanner.Scan(&ipv4, &record.SourceIPv6, &record.SourceIP, &record.Location, &record.Count, &record.TopThreat)
	if ipv4.Valid {
		record.SourceIPv4 = uint32(ipv4.Int64)
	}
	return record, err
}

func scanAlertRecord(scanner rowScanner) (AlertRecord, error) {
	var record AlertRecord
	var sourceIPv4, destinationIPv4 sql.NullInt64
	err := scanner.Scan(&record.ID, &record.OccurredAt, &record.Severity, &record.ThreatType,
		&sourceIPv4, &record.SourceIPv6, &record.SourceIP,
		&destinationIPv4, &record.DestinationIPv6, &record.DestinationIP,
		&record.DestinationPort, &record.SID, &record.FlowID, &record.TransactionID)
	if sourceIPv4.Valid {
		record.SourceIPv4 = uint32(sourceIPv4.Int64)
	}
	if destinationIPv4.Valid {
		record.DestinationIPv4 = uint32(destinationIPv4.Int64)
	}
	return record, err
}

func queryRecords[T any](ctx context.Context, database *sql.DB, operation, query string, args []any, scan func(rowScanner) (T, error)) ([]T, error) {
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	defer rows.Close()

	records := make([]T, 0)
	for rows.Next() {
		record, scanErr := scan(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: %w", operation, scanErr)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	return records, nil
}
