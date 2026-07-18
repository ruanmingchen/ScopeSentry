package control

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type PackageRecord struct {
	ID          uint64
	Filename    string
	Type        int
	Enabled     bool
	RuleCount   int
	Status      string
	UpdatedAt   time.Time
	UserName    string
	Description string
}

type SuricataRuleRecord struct {
	Source  string
	SID     uint64
	GID     uint64
	Detail  string
	Enabled bool
}

type SlIntelRecord struct {
	RiskLevel     string
	ThreatList    string
	InfoName      string
	Time          string
	InfoType      string
	InfoDirection string
	PortList      string
	Provider      string
	Detail        string
	Confidence    string
	Source        string
	MitreAttack   string
}

type TempRuleRecord struct {
	ID        uint64
	CreatedAt time.Time
	UpdatedAt time.Time
	Enabled   bool
	Deleted   bool
	Info      string
	Protocol  string
	Port      string
	Remark    string
	ShowType  string
}

type KnowledgeRepository interface {
	ListPackages(context.Context) ([]PackageRecord, error)
	FindPackage(context.Context, uint64) (*PackageRecord, error)
	InsertPackage(context.Context, PackageRecord) (uint64, error)
	UpdatePackageStatus(context.Context, uint64, bool) error
	UpdatePackageResult(context.Context, uint64, string, int) error
	DeletePackage(context.Context, uint64) error
	UpsertSuricataRules(context.Context, []SuricataRuleRecord) error
	InsertSlIntelBatch(context.Context, []SlIntelRecord) error
	ListTempRules(context.Context) ([]TempRuleRecord, error)
	FindTempRule(context.Context, uint64) (*TempRuleRecord, error)
	CountActiveTempRules(context.Context) (int, error)
	CountExistingTempRule(context.Context, string, string) (int, error)
	InsertTempRule(context.Context, TempRuleRecord) (uint64, error)
	UpdateTempRuleStatus(context.Context, uint64, bool) error
	SoftDeleteTempRule(context.Context, uint64) error
	RestoreTempRule(context.Context, uint64) error
	PublishConfig(context.Context, string, []byte) error
	InsertAudit(context.Context, AuditRecord) error
}

const (
	packageColumns   = "id, filename, type, is_open, rule_num, status, updatetime, user_name, `desc`"
	listPackagesSQL  = "SELECT " + packageColumns + " FROM ruleupdate ORDER BY type, updatetime DESC, id DESC"
	findPackageSQL   = "SELECT " + packageColumns + " FROM ruleupdate WHERE id = ? LIMIT 1"
	insertPackageSQL = `INSERT INTO ruleupdate
	(filename, updatetime, status, type, is_open, rule_num, user_name, ` + "`desc`" + `)
VALUES (?, NOW(), ?, ?, ?, ?, ?, ?)`
	updatePackageStatusSQL   = "UPDATE ruleupdate SET is_open = ?, updatetime = NOW() WHERE id = ?"
	updatePackageResultSQL   = "UPDATE ruleupdate SET status = ?, rule_num = ?, updatetime = NOW() WHERE id = ?"
	deletePackageSQL         = "DELETE FROM ruleupdate WHERE id = ?"
	updateSuricataSQL        = "UPDATE api_suricata_rule SET source = ?, gid = ?, suricata_detail = ?, status = ? WHERE sid = ?"
	insertSuricataSQL        = "INSERT INTO api_suricata_rule (source, sid, gid, suricata_detail, status) VALUES (?, ?, ?, ?, ?)"
	tempRuleColumns          = "id, create_time, is_open, is_delete, info, protype, port, remark, showtype, upgrade_time"
	listTempRulesSQL         = "SELECT " + tempRuleColumns + " FROM temp_rule ORDER BY id DESC"
	findTempRuleSQL          = "SELECT " + tempRuleColumns + " FROM temp_rule WHERE id = ? LIMIT 1"
	countActiveTempRulesSQL  = "SELECT COUNT(1) FROM temp_rule WHERE is_delete = 0 AND is_open = 1"
	countExistingTempRuleSQL = "SELECT COUNT(1) FROM temp_rule WHERE info = ? AND protype = ? AND is_delete = 0"
	insertTempRuleSQL        = `INSERT INTO temp_rule
	(create_time, is_open, is_delete, info, protype, port, remark, upgrade_time)
VALUES (NOW(), 1, 0, ?, ?, ?, ?, NOW())`
	updateTempRuleStatusSQL = "UPDATE temp_rule SET is_open = ?, upgrade_time = NOW() WHERE id = ? AND is_delete = 0"
	softDeleteTempRuleSQL   = "UPDATE temp_rule SET is_delete = 1, is_open = 0, upgrade_time = NOW() WHERE id = ? AND is_delete = 0"
	restoreTempRuleSQL      = "UPDATE temp_rule SET is_delete = 0, is_open = 1, upgrade_time = NOW() WHERE id = ? AND is_delete = 1"
)

func (repository *SQLRepository) ListPackages(ctx context.Context) ([]PackageRecord, error) {
	rows, err := repository.db.QueryContext(ctx, listPackagesSQL)
	if err != nil {
		return nil, fmt.Errorf("list traffic knowledge packages: %w", err)
	}
	defer rows.Close()
	records := make([]PackageRecord, 0)
	for rows.Next() {
		record, err := scanPackage(rows)
		if err != nil {
			return nil, fmt.Errorf("scan traffic knowledge package: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate traffic knowledge packages: %w", err)
	}
	return records, nil
}

func (repository *SQLRepository) FindPackage(ctx context.Context, id uint64) (*PackageRecord, error) {
	record, err := scanPackage(repository.db.QueryRowContext(ctx, findPackageSQL, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find traffic knowledge package: %w", err)
	}
	return &record, nil
}

func (repository *SQLRepository) InsertPackage(ctx context.Context, record PackageRecord) (uint64, error) {
	result, err := repository.db.ExecContext(ctx, insertPackageSQL,
		record.Filename, record.Status, record.Type, boolInt(record.Enabled), record.RuleCount, record.UserName, record.Description,
	)
	if err != nil {
		return 0, fmt.Errorf("insert traffic knowledge package: %w", err)
	}
	if err := requireOneRow(result, "insert traffic knowledge package"); err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("insert traffic knowledge package id: %w", err)
	}
	if id < 1 {
		return 0, errors.New("insert traffic knowledge package returned an invalid id")
	}
	return uint64(id), nil
}

func (repository *SQLRepository) UpdatePackageStatus(ctx context.Context, id uint64, enabled bool) error {
	result, err := repository.db.ExecContext(ctx, updatePackageStatusSQL, boolInt(enabled), id)
	if err != nil {
		return fmt.Errorf("update traffic knowledge package status: %w", err)
	}
	return requireOneRow(result, "update traffic knowledge package status")
}

func (repository *SQLRepository) UpdatePackageResult(ctx context.Context, id uint64, status string, ruleCount int) error {
	result, err := repository.db.ExecContext(ctx, updatePackageResultSQL, status, ruleCount, id)
	if err != nil {
		return fmt.Errorf("update traffic knowledge package result: %w", err)
	}
	return requireOneRow(result, "update traffic knowledge package result")
}

func (repository *SQLRepository) DeletePackage(ctx context.Context, id uint64) error {
	result, err := repository.db.ExecContext(ctx, deletePackageSQL, id)
	if err != nil {
		return fmt.Errorf("delete traffic knowledge package: %w", err)
	}
	return requireOneRow(result, "delete traffic knowledge package")
}

func (repository *SQLRepository) UpsertSuricataRules(ctx context.Context, records []SuricataRuleRecord) error {
	if len(records) == 0 {
		return ErrInvalidConfig
	}
	transaction, err := repository.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin Suricata rule import: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = transaction.Rollback()
		}
	}()
	for _, record := range records {
		result, err := transaction.ExecContext(ctx, updateSuricataSQL,
			record.Source, record.GID, record.Detail, boolInt(record.Enabled), record.SID,
		)
		if err != nil {
			return fmt.Errorf("update Suricata rule: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil || affected > 1 {
			return fmt.Errorf("%w: update Suricata SID %d affected %d rows", ErrWriteConflict, record.SID, affected)
		}
		if affected == 1 {
			continue
		}
		result, err = transaction.ExecContext(ctx, insertSuricataSQL,
			record.Source, record.SID, record.GID, record.Detail, boolInt(record.Enabled),
		)
		if err != nil {
			return fmt.Errorf("insert Suricata rule: %w", err)
		}
		if err := requireOneRow(result, "insert Suricata rule"); err != nil {
			return err
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit Suricata rule import: %w", err)
	}
	committed = true
	return nil
}

func (repository *SQLRepository) InsertSlIntelBatch(ctx context.Context, records []SlIntelRecord) error {
	if len(records) == 0 || len(records) > 1000 {
		return ErrInvalidConfig
	}
	placeholders := make([]string, 0, len(records))
	args := make([]any, 0, len(records)*12)
	for _, record := range records {
		placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
		args = append(args, record.RiskLevel, record.ThreatList, record.InfoName, record.Time, record.InfoType,
			record.InfoDirection, record.PortList, record.Provider, record.Detail, record.Confidence, record.Source, record.MitreAttack)
	}
	statement := `INSERT INTO SlIntel
	(risk_level, threat_list, info_name, time, info_type, info_direction,
	 port_list, provider, detail, confidence, source, mitre_attck)
VALUES ` + strings.Join(placeholders, ", ")
	result, err := repository.db.ExecContext(ctx, statement, args...)
	if err != nil {
		return fmt.Errorf("insert SlIntel batch: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected != int64(len(records)) {
		return fmt.Errorf("%w: insert SlIntel affected %d rows", ErrWriteConflict, affected)
	}
	return nil
}

func (repository *SQLRepository) ListTempRules(ctx context.Context) ([]TempRuleRecord, error) {
	rows, err := repository.db.QueryContext(ctx, listTempRulesSQL)
	if err != nil {
		return nil, fmt.Errorf("list temporary traffic rules: %w", err)
	}
	defer rows.Close()
	records := make([]TempRuleRecord, 0)
	for rows.Next() {
		record, err := scanTempRule(rows)
		if err != nil {
			return nil, fmt.Errorf("scan temporary traffic rule: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate temporary traffic rules: %w", err)
	}
	return records, nil
}

func (repository *SQLRepository) FindTempRule(ctx context.Context, id uint64) (*TempRuleRecord, error) {
	record, err := scanTempRule(repository.db.QueryRowContext(ctx, findTempRuleSQL, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find temporary traffic rule: %w", err)
	}
	return &record, nil
}

func (repository *SQLRepository) CountActiveTempRules(ctx context.Context) (int, error) {
	var count int
	if err := repository.db.QueryRowContext(ctx, countActiveTempRulesSQL).Scan(&count); err != nil {
		return 0, fmt.Errorf("count temporary traffic rules: %w", err)
	}
	return count, nil
}

func (repository *SQLRepository) CountExistingTempRule(ctx context.Context, info, protocol string) (int, error) {
	var count int
	if err := repository.db.QueryRowContext(ctx, countExistingTempRuleSQL, info, protocol).Scan(&count); err != nil {
		return 0, fmt.Errorf("count existing temporary traffic rule: %w", err)
	}
	return count, nil
}

func (repository *SQLRepository) InsertTempRule(ctx context.Context, record TempRuleRecord) (uint64, error) {
	result, err := repository.db.ExecContext(ctx, insertTempRuleSQL, record.Info, record.Protocol, record.Port, record.Remark)
	if err != nil {
		return 0, fmt.Errorf("insert temporary traffic rule: %w", err)
	}
	if err := requireOneRow(result, "insert temporary traffic rule"); err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("insert temporary traffic rule id: %w", err)
	}
	if id < 1 {
		return 0, errors.New("insert temporary traffic rule returned an invalid id")
	}
	return uint64(id), nil
}

func (repository *SQLRepository) UpdateTempRuleStatus(ctx context.Context, id uint64, enabled bool) error {
	result, err := repository.db.ExecContext(ctx, updateTempRuleStatusSQL, boolInt(enabled), id)
	if err != nil {
		return fmt.Errorf("update temporary traffic rule status: %w", err)
	}
	return requireOneRow(result, "update temporary traffic rule status")
}

func (repository *SQLRepository) SoftDeleteTempRule(ctx context.Context, id uint64) error {
	result, err := repository.db.ExecContext(ctx, softDeleteTempRuleSQL, id)
	if err != nil {
		return fmt.Errorf("delete temporary traffic rule: %w", err)
	}
	return requireOneRow(result, "delete temporary traffic rule")
}

func (repository *SQLRepository) RestoreTempRule(ctx context.Context, id uint64) error {
	result, err := repository.db.ExecContext(ctx, restoreTempRuleSQL, id)
	if err != nil {
		return fmt.Errorf("restore temporary traffic rule: %w", err)
	}
	return requireOneRow(result, "restore temporary traffic rule")
}

type packageScanner interface{ Scan(...any) error }

func scanPackage(scanner packageScanner) (PackageRecord, error) {
	var record PackageRecord
	var enabled sql.NullInt64
	var ruleCount sql.NullInt64
	var status, userName, description sql.NullString
	var updatedAt sql.NullTime
	if err := scanner.Scan(&record.ID, &record.Filename, &record.Type, &enabled, &ruleCount, &status, &updatedAt, &userName, &description); err != nil {
		return PackageRecord{}, err
	}
	record.Enabled = enabled.Valid && enabled.Int64 == 1
	record.RuleCount = int(ruleCount.Int64)
	record.Status = status.String
	record.UpdatedAt = updatedAt.Time
	record.UserName = userName.String
	record.Description = description.String
	return record, nil
}

func scanTempRule(scanner packageScanner) (TempRuleRecord, error) {
	var record TempRuleRecord
	var createdAt, updatedAt sql.NullTime
	var enabled, deleted sql.NullInt64
	var info, protocol, port, remark, showType sql.NullString
	if err := scanner.Scan(&record.ID, &createdAt, &enabled, &deleted, &info, &protocol, &port, &remark, &showType, &updatedAt); err != nil {
		return TempRuleRecord{}, err
	}
	record.CreatedAt = createdAt.Time
	record.UpdatedAt = updatedAt.Time
	record.Enabled = enabled.Valid && enabled.Int64 == 1
	record.Deleted = deleted.Valid && deleted.Int64 == 1
	record.Info = info.String
	record.Protocol = protocol.String
	record.Port = port.String
	record.Remark = remark.String
	record.ShowType = showType.String
	return record, nil
}
