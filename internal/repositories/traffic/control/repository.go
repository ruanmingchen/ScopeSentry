package control

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrNotFound          = errors.New("traffic control record not found")
	ErrWriteConflict     = errors.New("traffic control write did not affect exactly one row")
	ErrUnsupportedEngine = errors.New("traffic engine is not writable")
	ErrUnsupportedConfig = errors.New("traffic config publish type is not supported")
	ErrInvalidConfig     = errors.New("traffic config payload is invalid")
)

type ProtocolRecord struct {
	ID      uint64
	Index   int
	Name    string
	Enabled bool
}

type EngineRecord struct {
	ID            string
	Label         string
	Enabled       bool
	Writable      bool
	BindingSource string
	BindingKey    string
	SyncInfoType  string
}

type RuleQuery struct {
	PageSize int
	Offset   int
	Keyword  string
	Enabled  *bool
}

type RuleRecord struct {
	ID      uint64
	Source  string
	SID     uint64
	GID     uint64
	Detail  string
	Enabled bool
}

type AuditRecord struct {
	UserName  string
	Operation string
	Content   string
	Status    string
}

type Repository interface {
	ListProtocols(context.Context) ([]ProtocolRecord, error)
	UpdateProtocolStatus(context.Context, string, bool) error
	ListEngines(context.Context) ([]EngineRecord, error)
	UpdateEngineStatus(context.Context, string, bool) error
	SearchRules(context.Context, RuleQuery) ([]RuleRecord, int64, error)
	FindRule(context.Context, uint64) (*RuleRecord, error)
	UpdateRuleStatus(context.Context, uint64, bool) error
	PublishConfig(context.Context, string, []byte) error
	InsertAudit(context.Context, AuditRecord) error
}

type SQLRepository struct {
	db *sql.DB
}

func New(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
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

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
