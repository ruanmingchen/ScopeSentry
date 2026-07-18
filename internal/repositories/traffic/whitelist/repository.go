package whitelist

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

const (
	PublishAuditStrategyWhiteIssued = "audit_strategy_white_issued"
	PublishGlobalWhiteList          = "global_white_list"
)

var (
	ErrNotFound               = errors.New("traffic whitelist record not found")
	ErrWriteConflict          = errors.New("traffic whitelist write did not affect exactly one row")
	ErrInvalidQuery           = errors.New("invalid traffic whitelist query")
	ErrUnsupportedPublishType = errors.New("unsupported traffic whitelist publish type")
)

type Record struct {
	ID            uint64
	Value         string
	UserName      string
	CreatedAt     time.Time
	ThreatType    string
	UpdatedAt     time.Time
	Remark        string
	ThreatTypeSub string
	WhiteType     int
}

type NormalizedTarget struct {
	WhiteType  int
	ThreatType string
}

type PublishRecord struct {
	InfoType string
}

type AuditRecord struct {
	UserName  string
	Operation string
	Content   string
	Status    string
}

type Repository interface {
	Search(context.Context, models.WhitelistQuery) ([]Record, int64, error)
	FindByID(context.Context, uint64) (*Record, error)
	FindOverlaps(context.Context, NormalizedTarget, *uint64) ([]Record, error)
	Create(context.Context, Record) (uint64, error)
	Update(context.Context, uint64, Record) error
	Delete(context.Context, uint64) error
	Publish(context.Context, PublishRecord) error
	Audit(context.Context, AuditRecord) error
	WithTransaction(context.Context, func(Repository) error) error
}

type queryExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type SQLRepository struct {
	db       *sql.DB
	executor queryExecutor
}

func New(database *sql.DB) *SQLRepository {
	return &SQLRepository{db: database, executor: database}
}

func (repository *SQLRepository) Search(ctx context.Context, query models.WhitelistQuery) ([]Record, int64, error) {
	where, args, err := searchWhere(query)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err := repository.executor.QueryRowContext(ctx, "SELECT COUNT(1) FROM strategy_white "+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count traffic whitelists: %w", err)
	}
	if total == 0 {
		return []Record{}, 0, nil
	}

	page, pageSize := boundedPage(query.Page, query.PageSize)
	rowArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := repository.executor.QueryContext(ctx,
		"SELECT "+whitelistColumns+" FROM strategy_white "+where+" ORDER BY update_time DESC, id DESC LIMIT ? OFFSET ?",
		rowArgs...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("search traffic whitelists: %w", err)
	}
	defer rows.Close()
	records, err := scanRecords(rows)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (repository *SQLRepository) FindByID(ctx context.Context, id uint64) (*Record, error) {
	record, err := scanRecord(repository.executor.QueryRowContext(ctx, findWhitelistByIDSQL, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find traffic whitelist: %w", err)
	}
	return &record, nil
}

func (repository *SQLRepository) FindOverlaps(ctx context.Context, target NormalizedTarget, excludeID *uint64) ([]Record, error) {
	if target.WhiteType < 1 || target.WhiteType > 3 || !validThreatType(target.ThreatType) {
		return nil, ErrInvalidQuery
	}
	query := "SELECT " + whitelistColumns + " FROM strategy_white WHERE white_type = ? AND threat_type = ?"
	args := []any{target.WhiteType, target.ThreatType}
	if excludeID != nil {
		query += " AND id <> ?"
		args = append(args, *excludeID)
	}
	query += " ORDER BY id"
	rows, err := repository.executor.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("find overlapping traffic whitelists: %w", err)
	}
	defer rows.Close()
	return scanRecords(rows)
}

func (repository *SQLRepository) Create(ctx context.Context, record Record) (uint64, error) {
	result, err := repository.executor.ExecContext(ctx, insertWhitelistSQL,
		record.Value, nullableString(record.UserName), record.ThreatType, nullableString(record.Remark),
		nullableString(record.ThreatTypeSub), record.WhiteType,
	)
	if err != nil {
		return 0, fmt.Errorf("create traffic whitelist: %w", err)
	}
	if err := requireOneRow(result, "create traffic whitelist"); err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("create traffic whitelist id: %w", err)
	}
	return uint64(id), nil
}

func (repository *SQLRepository) Update(ctx context.Context, id uint64, record Record) error {
	result, err := repository.executor.ExecContext(ctx, updateWhitelistSQL,
		record.Value, nullableString(record.UserName), record.ThreatType, nullableString(record.Remark),
		nullableString(record.ThreatTypeSub), record.WhiteType, id,
	)
	if err != nil {
		return fmt.Errorf("update traffic whitelist: %w", err)
	}
	return requireOneRow(result, "update traffic whitelist")
}

func (repository *SQLRepository) Delete(ctx context.Context, id uint64) error {
	result, err := repository.executor.ExecContext(ctx, deleteWhitelistSQL, id)
	if err != nil {
		return fmt.Errorf("delete traffic whitelist: %w", err)
	}
	return requireOneRow(result, "delete traffic whitelist")
}

func (repository *SQLRepository) Publish(ctx context.Context, record PublishRecord) error {
	if record.InfoType != PublishAuditStrategyWhiteIssued && record.InfoType != PublishGlobalWhiteList {
		return ErrUnsupportedPublishType
	}
	var id uint64
	err := repository.executor.QueryRowContext(ctx, findPublishRowSQL, record.InfoType).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		result, insertErr := repository.executor.ExecContext(ctx, insertPublishRowSQL, record.InfoType)
		if insertErr != nil {
			return fmt.Errorf("insert traffic whitelist publish record: %w", insertErr)
		}
		return requireOneRow(result, "insert traffic whitelist publish record")
	}
	if err != nil {
		return fmt.Errorf("find traffic whitelist publish record: %w", err)
	}
	result, err := repository.executor.ExecContext(ctx, updatePublishRowSQL, id, record.InfoType)
	if err != nil {
		return fmt.Errorf("update traffic whitelist publish record: %w", err)
	}
	return requireOneRow(result, "update traffic whitelist publish record")
}

func (repository *SQLRepository) Audit(ctx context.Context, record AuditRecord) error {
	result, err := repository.executor.ExecContext(ctx, insertAuditSQL,
		nullableString(record.UserName), nullableString(record.Operation), nullableString(record.Content), nullableString(record.Status),
	)
	if err != nil {
		return fmt.Errorf("insert traffic whitelist audit: %w", err)
	}
	return requireOneRow(result, "insert traffic whitelist audit")
}

func (repository *SQLRepository) WithTransaction(ctx context.Context, operation func(Repository) error) error {
	if repository.db == nil || repository.executor != repository.db {
		return errors.New("traffic whitelist transaction is unavailable")
	}
	transaction, err := repository.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin traffic whitelist transaction: %w", err)
	}
	txRepository := &SQLRepository{executor: transaction}
	if err := operation(txRepository); err != nil {
		if rollbackErr := transaction.Rollback(); rollbackErr != nil {
			return errors.Join(err, fmt.Errorf("rollback traffic whitelist transaction: %w", rollbackErr))
		}
		return err
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit traffic whitelist transaction: %w", err)
	}
	return nil
}

func searchWhere(query models.WhitelistQuery) (string, []any, error) {
	where := "WHERE 1 = 1"
	args := make([]any, 0, 5)
	if query.Category != "" {
		whiteType, ok := categoryWhiteType(query.Category)
		if !ok {
			return "", nil, ErrInvalidQuery
		}
		where += " AND white_type = ?"
		args = append(args, whiteType)
	}
	if query.TargetType != "" {
		threatType, ok := targetThreatType(query.TargetType)
		if !ok {
			return "", nil, ErrInvalidQuery
		}
		where += " AND threat_type = ?"
		args = append(args, threatType)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		where += " AND (ip_domain_url LIKE ? OR remark LIKE ? OR user_name LIKE ?)"
		args = append(args, like, like, like)
	}
	return where, args, nil
}

func categoryWhiteType(category models.WhitelistCategory) (int, bool) {
	switch category {
	case models.WhitelistTargetIntelligence:
		return 1, true
	case models.WhitelistInternalAssetIP:
		return 2, true
	case models.WhitelistMonitoredIPRange:
		return 3, true
	default:
		return 0, false
	}
}

func targetThreatType(targetType models.WhitelistTargetType) (string, bool) {
	switch targetType {
	case models.WhitelistTargetIP:
		return "ip", true
	case models.WhitelistTargetDomain:
		return "domain", true
	case models.WhitelistTargetURL:
		return "url", true
	default:
		return "", false
	}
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

func validThreatType(value string) bool {
	return value == "ip" || value == "domain" || value == "url"
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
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

func scanRecord(scanner rowScanner) (Record, error) {
	var (
		record                           Record
		value, user, threat, remark, sub sql.NullString
		createdAt, updatedAt             sql.NullTime
		whiteType                        sql.NullInt64
	)
	err := scanner.Scan(&record.ID, &value, &user, &createdAt, &threat, &updatedAt, &remark, &sub, &whiteType)
	if err != nil {
		return Record{}, err
	}
	record.Value = value.String
	record.UserName = user.String
	record.CreatedAt = createdAt.Time
	record.ThreatType = threat.String
	record.UpdatedAt = updatedAt.Time
	record.Remark = remark.String
	record.ThreatTypeSub = sub.String
	record.WhiteType = int(whiteType.Int64)
	return record, nil
}

func scanRecords(rows *sql.Rows) ([]Record, error) {
	records := make([]Record, 0)
	for rows.Next() {
		record, err := scanRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("scan traffic whitelist: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate traffic whitelists: %w", err)
	}
	return records, nil
}
