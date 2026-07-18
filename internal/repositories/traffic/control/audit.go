package control

import (
	"context"
	"fmt"
)

const insertAuditSQL = `INSERT INTO audit
	(user_name, operation, logtype, content, create_time, operation_status)
VALUES (?, ?, '操作', ?, NOW(), ?)`

func (repository *SQLRepository) InsertAudit(ctx context.Context, record AuditRecord) error {
	result, err := repository.db.ExecContext(ctx, insertAuditSQL,
		record.UserName, record.Operation, record.Content, record.Status,
	)
	if err != nil {
		return fmt.Errorf("insert traffic audit: %w", err)
	}
	return requireOneRow(result, "insert traffic audit")
}
