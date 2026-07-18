package response

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

var (
	ErrNotFound      = errors.New("traffic block record not found")
	ErrWriteConflict = errors.New("traffic block write did not affect exactly one row")
	ErrUnsupportedIP = errors.New("block_host supports IPv4 only")
	ErrInvalidQuery  = errors.New("invalid traffic block query")
)

type AuditRecord struct {
	UserName  string
	Operation string
	Content   string
	Status    string
}

type Repository interface {
	Search(context.Context, models.BlockQuery) ([]models.BlockRecord, int64, error)
	FindByID(context.Context, uint64) (*models.BlockRecord, error)
	FindActiveByIP(context.Context, netip.Addr) (*models.BlockRecord, error)
	InsertBlock(context.Context, models.BlockRecord) (uint64, error)
	SetSID(context.Context, uint64, uint64) error
	MarkUnblocked(context.Context, uint64, time.Time) error
	InsertAudit(context.Context, AuditRecord) error
}

type queryExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type SQLRepository struct {
	executor queryExecutor
}

func New(database *sql.DB) *SQLRepository {
	return &SQLRepository{executor: database}
}

func (repository *SQLRepository) Search(ctx context.Context, query models.BlockQuery) ([]models.BlockRecord, int64, error) {
	where, args, err := blockSearchWhere(query)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err := repository.executor.QueryRowContext(ctx, "SELECT COUNT(1) FROM block_host "+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count traffic block records: %w", err)
	}
	if total == 0 {
		return []models.BlockRecord{}, 0, nil
	}
	page, pageSize := boundedPage(query.Page, query.PageSize)
	rowArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := repository.executor.QueryContext(ctx,
		"SELECT "+blockColumns+" FROM block_host "+where+" ORDER BY block_start_time DESC, id DESC LIMIT ? OFFSET ?",
		rowArgs...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("search traffic block records: %w", err)
	}
	defer rows.Close()
	records, err := scanBlockRecords(rows)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (repository *SQLRepository) FindByID(ctx context.Context, id uint64) (*models.BlockRecord, error) {
	record, err := scanBlockRecord(repository.executor.QueryRowContext(ctx,
		"SELECT "+blockColumns+" FROM block_host WHERE id = ? LIMIT 1", id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find traffic block record: %w", err)
	}
	return &record, nil
}

func (repository *SQLRepository) FindActiveByIP(ctx context.Context, ip netip.Addr) (*models.BlockRecord, error) {
	value, err := ipv4Value(ip)
	if err != nil {
		return nil, err
	}
	record, err := scanBlockRecord(repository.executor.QueryRowContext(ctx,
		"SELECT "+blockColumns+" FROM block_host WHERE src_ip = ? AND status = 1 LIMIT 1", value,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find active traffic block: %w", err)
	}
	return &record, nil
}

func (repository *SQLRepository) InsertBlock(ctx context.Context, record models.BlockRecord) (uint64, error) {
	ip, err := netip.ParseAddr(strings.TrimSpace(record.IP))
	if err != nil {
		return 0, fmt.Errorf("%w: invalid IP", ErrInvalidQuery)
	}
	ipValue, err := ipv4Value(ip)
	if err != nil {
		return 0, err
	}
	result, err := repository.executor.ExecContext(ctx, insertBlockSQL,
		ipValue, record.SourcePort, record.SourceLocation, record.DestinationRange, record.HostIPBlockType,
		record.DestinationPort, record.PolicyName, record.StartedAt, epochTime(), record.ScheduleID,
		record.AlertID, record.Operator, record.SID, boolInt(record.Active),
	)
	if err != nil {
		return 0, fmt.Errorf("insert traffic block record: %w", err)
	}
	if err := requireOneRow(result, "insert traffic block record"); err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("insert traffic block record id: %w", err)
	}
	return uint64(id), nil
}

func (repository *SQLRepository) SetSID(ctx context.Context, id, sid uint64) error {
	result, err := repository.executor.ExecContext(ctx, setSIDSQL, sid, id)
	if err != nil {
		return fmt.Errorf("set traffic block SID: %w", err)
	}
	return requireOneRow(result, "set traffic block SID")
}

func (repository *SQLRepository) MarkUnblocked(ctx context.Context, id uint64, endedAt time.Time) error {
	result, err := repository.executor.ExecContext(ctx, markUnblockedSQL, endedAt, id)
	if err != nil {
		return fmt.Errorf("mark traffic block unblocked: %w", err)
	}
	return requireOneRow(result, "mark traffic block unblocked")
}

func (repository *SQLRepository) InsertAudit(ctx context.Context, record AuditRecord) error {
	result, err := repository.executor.ExecContext(ctx, insertAuditSQL,
		record.UserName, record.Operation, record.Content, record.Status,
	)
	if err != nil {
		return fmt.Errorf("insert traffic response audit: %w", err)
	}
	return requireOneRow(result, "insert traffic response audit")
}

func blockSearchWhere(query models.BlockQuery) (string, []any, error) {
	where := "WHERE 1 = 1"
	args := make([]any, 0, 2)
	if query.Active != nil {
		where += " AND status = ?"
		args = append(args, boolInt(*query.Active))
	}
	if value := strings.TrimSpace(query.IP); value != "" {
		ip, err := netip.ParseAddr(value)
		if err != nil {
			return "", nil, ErrInvalidQuery
		}
		ipValue, err := ipv4Value(ip)
		if err != nil {
			return "", nil, err
		}
		where += " AND src_ip = ?"
		args = append(args, ipValue)
	}
	return where, args, nil
}

func ipv4Value(ip netip.Addr) (uint64, error) {
	if !ip.IsValid() || !ip.Is4() {
		return 0, ErrUnsupportedIP
	}
	bytes := ip.As4()
	return uint64(binary.BigEndian.Uint32(bytes[:])), nil
}

func boundedPage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func epochTime() time.Time {
	return time.Date(1970, 1, 1, 0, 0, 0, 0, time.Local)
}

func requireOneRow(result sql.Result, operation string) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s affected rows: %w", operation, err)
	}
	if affected != 1 {
		return fmt.Errorf("%w: %s affected %d rows", ErrWriteConflict, operation, affected)
	}
	return nil
}

type rowScanner interface {
	Scan(...any) error
}

func scanBlockRecord(scanner rowScanner) (models.BlockRecord, error) {
	var (
		record models.BlockRecord
		end    time.Time
		status int
	)
	err := scanner.Scan(
		&record.ID, &record.SID, &record.StartedAt, &record.IP, &record.SourcePort,
		&record.SourceLocation, &record.DestinationRange, &record.HostIPBlockType,
		&record.DestinationPort, &record.PolicyName, &end, &record.ScheduleID,
		&record.Operator, &record.AlertID, &status,
	)
	if err != nil {
		return models.BlockRecord{}, err
	}
	record.Active = status == 1
	record.Reason = record.PolicyName
	record.ExecutionState = models.ResponseUnknown
	if !record.Active && end.After(epochTime()) {
		record.EndedAt = &end
	}
	return record, nil
}

func scanBlockRecords(rows *sql.Rows) ([]models.BlockRecord, error) {
	records := make([]models.BlockRecord, 0)
	for rows.Next() {
		record, err := scanBlockRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("scan traffic block record: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate traffic block records: %w", err)
	}
	return records, nil
}
