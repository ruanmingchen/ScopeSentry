package control

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const (
	ruleColumns   = "id, source, sid, gid, suricata_detail, status"
	findRuleSQL   = "SELECT " + ruleColumns + " FROM api_suricata_rule WHERE sid = ? ORDER BY id LIMIT 1"
	updateRuleSQL = "UPDATE api_suricata_rule SET status = ? WHERE sid = ?"
)

func (repository *SQLRepository) SearchRules(ctx context.Context, query RuleQuery) ([]RuleRecord, int64, error) {
	where, args := buildRuleFilter(query)
	countSQL := "SELECT COUNT(1) FROM api_suricata_rule " + where
	var total int64
	if err := repository.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count traffic rules: %w", err)
	}

	pageSize := query.PageSize
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	offset := query.Offset
	if offset < 0 {
		offset = 0
	}
	listArgs := append(append([]any{}, args...), pageSize, offset)
	listSQL := "SELECT " + ruleColumns + " FROM api_suricata_rule " + where + " ORDER BY sid, id LIMIT ? OFFSET ?"
	rows, err := repository.db.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query traffic rules: %w", err)
	}
	defer rows.Close()

	records := make([]RuleRecord, 0)
	for rows.Next() {
		record, err := scanRule(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan traffic rule: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate traffic rules: %w", err)
	}
	return records, total, nil
}

func (repository *SQLRepository) FindRule(ctx context.Context, sid uint64) (*RuleRecord, error) {
	record, err := scanRule(repository.db.QueryRowContext(ctx, findRuleSQL, sid))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find traffic rule: %w", err)
	}
	return &record, nil
}

func (repository *SQLRepository) UpdateRuleStatus(ctx context.Context, sid uint64, enabled bool) error {
	result, err := repository.db.ExecContext(ctx, updateRuleSQL, boolInt(enabled), sid)
	if err != nil {
		return fmt.Errorf("update traffic rule status: %w", err)
	}
	return requireOneRow(result, "update traffic rule status")
}

func buildRuleFilter(query RuleQuery) (string, []any) {
	clauses := []string{"1 = 1"}
	args := make([]any, 0)
	if query.Enabled != nil {
		clauses = append(clauses, "status = ?")
		args = append(args, boolInt(*query.Enabled))
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		clauses = append(clauses, "(CAST(sid AS CHAR) LIKE ? OR suricata_detail LIKE ? OR source LIKE ?)")
		args = append(args, like, like, like)
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

type ruleScanner interface {
	Scan(...any) error
}

func scanRule(scanner ruleScanner) (RuleRecord, error) {
	var record RuleRecord
	var status int
	if err := scanner.Scan(&record.ID, &record.Source, &record.SID, &record.GID, &record.Detail, &status); err != nil {
		return RuleRecord{}, err
	}
	record.Enabled = status == 1
	return record, nil
}
