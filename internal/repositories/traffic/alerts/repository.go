package alerts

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

func (repository *SQLRepository) SearchAlerts(ctx context.Context, query models.TrafficAlertQuery) ([]AlertRecord, int64, error) {
	countSQL, listSQL, args := buildAlertSearchSQL(query)
	var total int64
	if err := repository.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count traffic alerts: %w", err)
	}

	listArgs := append(append([]any{}, args...), query.PageSize, query.Offset)
	rows, err := repository.db.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query traffic alerts: %w", err)
	}
	defer rows.Close()

	items := make([]AlertRecord, 0)
	for rows.Next() {
		item, scanErr := scanAlert(rows, false)
		if scanErr != nil {
			return nil, 0, fmt.Errorf("scan traffic alert: %w", scanErr)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate traffic alerts: %w", err)
	}
	return items, total, nil
}

func (repository *SQLRepository) FindAlert(ctx context.Context, id uint64, window TimeWindow) (*AlertRecord, error) {
	item, err := scanAlert(repository.db.QueryRowContext(ctx, alertDetailSQL, id, window.Begin, window.End), true)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find traffic alert: %w", err)
	}
	return &item, nil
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

func (repository *SQLRepository) FindTransaction(ctx context.Context, flowID, txID uint64, window TimeWindow) (*TransactionRecord, error) {
	item, err := scanTransaction(repository.db.QueryRowContext(ctx, transactionDetailSQL, flowID, txID, window.Begin, window.End))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find traffic transaction: %w", err)
	}
	return &item, nil
}

func (repository *SQLRepository) FindDNSCandidates(ctx context.Context, flowID uint64, window TimeWindow, limit int) ([]TransactionRecord, error) {
	if limit < 1 || limit > 50 {
		limit = 50
	}
	rows, err := repository.db.QueryContext(ctx, dnsCandidatesSQL, flowID, window.Begin, window.End, limit)
	if err != nil {
		return nil, fmt.Errorf("find DNS transactions: %w", err)
	}
	defer rows.Close()
	items := make([]TransactionRecord, 0)
	for rows.Next() {
		item, scanErr := scanTransaction(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan DNS transaction: %w", scanErr)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate DNS transactions: %w", err)
	}
	return items, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAlert(scanner rowScanner, detail bool) (AlertRecord, error) {
	var (
		item                                                                 AlertRecord
		id, flowID, txID, sid, srcIPv4, dstIPv4                              sql.NullInt64
		riskLevel, srcPort, dstPort, ipProtocol, trafficLogType              sql.NullInt64
		occurredAt                                                           sql.NullTime
		srcIPv6, dstIPv6, application, srcLocation, dstLocation              sql.NullString
		alertThreatType, eventThreatType, threatTypeDescription, ruleMessage sql.NullString
		eventPayload, ruleContent                                            sql.NullString
	)
	destinations := []any{
		&id, &flowID, &txID, &occurredAt, &sid, &riskLevel,
		&srcIPv4, &dstIPv4, &srcIPv6, &dstIPv6, &srcPort, &dstPort,
		&ipProtocol, &application, &srcLocation, &dstLocation, &alertThreatType,
		&eventThreatType, &trafficLogType, &threatTypeDescription, &ruleMessage,
	}
	if detail {
		destinations = append(destinations, &eventPayload, &ruleContent)
	}
	if err := scanner.Scan(destinations...); err != nil {
		return AlertRecord{}, err
	}
	item.ID = uint64Value(id)
	item.FlowID = uint64Value(flowID)
	item.TxID = uint64Value(txID)
	item.OccurredAt = timeValue(occurredAt)
	item.SID = uint64Value(sid)
	item.RiskLevel = int(riskLevel.Int64)
	item.SourceIPv4 = uint32(srcIPv4.Int64)
	item.DestinationIPv4 = uint32(dstIPv4.Int64)
	item.SourceIPv6 = srcIPv6.String
	item.DestinationIPv6 = dstIPv6.String
	item.SourcePort = int(srcPort.Int64)
	item.DestinationPort = int(dstPort.Int64)
	item.IPProtocol = int(ipProtocol.Int64)
	item.Application = application.String
	item.SourceLocation = srcLocation.String
	item.DestinationLocation = dstLocation.String
	item.AlertThreatType = alertThreatType.String
	item.EventThreatType = eventThreatType.String
	item.TrafficLogType = int(trafficLogType.Int64)
	item.ThreatTypeDescription = threatTypeDescription.String
	item.RuleMessage = ruleMessage.String
	item.EventPayload = eventPayload.String
	item.RuleContent = ruleContent.String
	return item, nil
}

func scanFlow(scanner rowScanner) (FlowRecord, error) {
	var (
		item                                                 FlowRecord
		flowID, srcIPv4, dstIPv4, srcPort, dstPort           sql.NullInt64
		packetCount, byteCount, upBytes, downBytes, duration sql.NullInt64
		occurredAt                                           sql.NullTime
		srcIPv6, dstIPv6, ipProtocol, application            sql.NullString
	)
	if err := scanner.Scan(
		&flowID, &occurredAt, &srcIPv4, &dstIPv4, &srcIPv6, &dstIPv6,
		&srcPort, &dstPort, &ipProtocol, &application, &packetCount, &byteCount,
		&upBytes, &downBytes, &duration,
	); err != nil {
		return FlowRecord{}, err
	}
	item.FlowID = uint64Value(flowID)
	item.OccurredAt = timeValue(occurredAt)
	item.SourceIPv4 = uint32(srcIPv4.Int64)
	item.DestinationIPv4 = uint32(dstIPv4.Int64)
	item.SourceIPv6 = srcIPv6.String
	item.DestinationIPv6 = dstIPv6.String
	item.SourcePort = int(srcPort.Int64)
	item.DestinationPort = int(dstPort.Int64)
	item.IPProtocol = ipProtocol.String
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
