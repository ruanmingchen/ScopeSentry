package flows

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

type SQLRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func (repository *SQLRepository) SearchFlows(ctx context.Context, query models.TrafficFlowQuery) ([]FlowRecord, int64, error) {
	countSQL, listSQL, args := buildFlowSearchSQL(query)
	var total int64
	if err := repository.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count traffic flows: %w", err)
	}

	listArgs := append(append([]any{}, args...), query.PageSize, query.Offset)
	rows, err := repository.db.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query traffic flows: %w", err)
	}
	defer rows.Close()

	items := make([]FlowRecord, 0)
	for rows.Next() {
		item, scanErr := scanFlow(rows)
		if scanErr != nil {
			return nil, 0, fmt.Errorf("scan traffic flow: %w", scanErr)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate traffic flows: %w", err)
	}
	return items, total, nil
}

func (repository *SQLRepository) FindFlow(ctx context.Context, flowID uint64, window TimeWindow) (*FlowRecord, error) {
	item, err := scanFlow(repository.db.QueryRowContext(ctx, flowDetailSQL, flowID, window.Begin, window.End))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find traffic flow: %w", err)
	}
	return &item, nil
}

func (repository *SQLRepository) CountTransactions(ctx context.Context, flowID uint64, window TimeWindow) (int64, error) {
	var total int64
	if err := repository.db.QueryRowContext(ctx, transactionCountSQL, flowID, window.Begin, window.End).Scan(&total); err != nil {
		return 0, fmt.Errorf("count traffic transactions: %w", err)
	}
	return total, nil
}

func (repository *SQLRepository) ListTransactions(ctx context.Context, flowID uint64, window TimeWindow, limit, offset int) ([]TransactionRecord, error) {
	if limit < 1 || limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := repository.db.QueryContext(ctx, transactionListSQL, flowID, window.Begin, window.End, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query traffic transactions: %w", err)
	}
	defer rows.Close()

	items := make([]TransactionRecord, 0)
	for rows.Next() {
		item, scanErr := scanTransaction(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan traffic transaction: %w", scanErr)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate traffic transactions: %w", err)
	}
	return items, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanFlow(scanner rowScanner) (FlowRecord, error) {
	var (
		item                                                 FlowRecord
		id, flowID, srcIPv4, dstIPv4, srcPort, dstPort       sql.NullInt64
		packetCount, byteCount, upBytes, downBytes, duration sql.NullInt64
		occurredAt                                           sql.NullTime
		srcIPv6, dstIPv6, transport, application             sql.NullString
	)
	if err := scanner.Scan(
		&id, &occurredAt, &flowID, &srcIPv4, &dstIPv4, &srcIPv6, &dstIPv6,
		&srcPort, &dstPort, &transport, &application, &packetCount, &byteCount,
		&upBytes, &downBytes, &duration,
	); err != nil {
		return FlowRecord{}, err
	}
	item.ID = uint64Value(id)
	item.FlowID = uint64Value(flowID)
	item.OccurredAt = timeValue(occurredAt)
	item.SourceIPv4 = uint32(srcIPv4.Int64)
	item.DestinationIPv4 = uint32(dstIPv4.Int64)
	item.SourceIPv6 = srcIPv6.String
	item.DestinationIPv6 = dstIPv6.String
	item.SourcePort = int(srcPort.Int64)
	item.DestinationPort = int(dstPort.Int64)
	item.Transport = transport.String
	item.Application = application.String
	item.PacketCount = uint64Value(packetCount)
	item.ByteCount = uint64Value(byteCount)
	item.UpBytes = uint64Value(upBytes)
	item.DownBytes = uint64Value(downBytes)
	item.Duration = uint64Value(duration)
	return item, nil
}

func scanTransaction(scanner rowScanner) (TransactionRecord, error) {
	var (
		item                             TransactionRecord
		id, flowID, txID, trafficLogType sql.NullInt64
		occurredAt                       sql.NullTime
		content                          sql.NullString
	)
	if err := scanner.Scan(&id, &flowID, &txID, &occurredAt, &trafficLogType, &content); err != nil {
		return TransactionRecord{}, err
	}
	item.ID = uint64Value(id)
	item.FlowID = uint64Value(flowID)
	item.TxID = uint64Value(txID)
	item.OccurredAt = timeValue(occurredAt)
	item.TrafficLogType = int(trafficLogType.Int64)
	item.Content = content.String
	return item, nil
}

func uint64Value(value sql.NullInt64) uint64 {
	if !value.Valid || value.Int64 < 0 {
		return 0
	}
	return uint64(value.Int64)
}

func timeValue(value sql.NullTime) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time
}
