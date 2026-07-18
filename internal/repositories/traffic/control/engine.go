package control

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

const (
	listProtocolsSQL   = "SELECT id, `index`, name, status FROM agreement_config ORDER BY `index`, id"
	updateProtocolSQL  = "UPDATE agreement_config SET status = ? WHERE name = ?"
	listBlockEngineSQL = "SELECT status FROM self_response_policy WHERE policy_name = ? LIMIT 1"
	listRuleEnginesSQL = `SELECT ru.type, ru.is_open
FROM ruleupdate ru
INNER JOIN (
	SELECT type, MAX(id) AS id
	FROM ruleupdate
	WHERE type IN (?, ?)
	GROUP BY type
) latest ON latest.id = ru.id
ORDER BY ru.type`
	listGlobalEnginesSQL  = "SELECT name, status FROM global_config WHERE name IN (?, ?, ?) ORDER BY name"
	updateGlobalEngineSQL = "UPDATE global_config SET status = ? WHERE name = ?"
	updateBlockEngineSQL  = "UPDATE self_response_policy SET status = ? WHERE policy_name = ?"
	updateRuleEngineSQL   = `UPDATE ruleupdate SET is_open = ?
WHERE id = (
	SELECT id FROM (
		SELECT id FROM ruleupdate WHERE type = 3 ORDER BY updatetime DESC, id DESC LIMIT 1
	) latest
)`
	publishConfigSQL = "UPDATE cp_to_engine_conf SET update_time = UNIX_TIMESTAMP() WHERE infoType = ?"
)

var publishInfoTypes = map[string]struct{}{
	"rules_open":                   {},
	"trojan_customself_api":        {},
	"ips_snort":                    {},
	"self_response_accused_switch": {},
	"attack_event":                 {},
}

func (repository *SQLRepository) ListProtocols(ctx context.Context) ([]ProtocolRecord, error) {
	rows, err := repository.db.QueryContext(ctx, listProtocolsSQL)
	if err != nil {
		return nil, fmt.Errorf("list traffic protocols: %w", err)
	}
	defer rows.Close()

	records := make([]ProtocolRecord, 0)
	for rows.Next() {
		var record ProtocolRecord
		var status int
		if err := rows.Scan(&record.ID, &record.Index, &record.Name, &status); err != nil {
			return nil, fmt.Errorf("scan traffic protocol: %w", err)
		}
		record.Enabled = status == 1
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate traffic protocols: %w", err)
	}
	return records, nil
}

func (repository *SQLRepository) UpdateProtocolStatus(ctx context.Context, name string, enabled bool) error {
	result, err := repository.db.ExecContext(ctx, updateProtocolSQL, boolInt(enabled), name)
	if err != nil {
		return fmt.Errorf("update traffic protocol status: %w", err)
	}
	return requireOneRow(result, "update traffic protocol status")
}

func (repository *SQLRepository) ListEngines(ctx context.Context) ([]EngineRecord, error) {
	records := make([]EngineRecord, 0, 6)

	var blockStatus int
	if err := repository.db.QueryRowContext(ctx, listBlockEngineSQL, "accused_default_blocking_policy").Scan(&blockStatus); err != nil {
		return nil, fmt.Errorf("query block engine: %w", err)
	}
	records = append(records, EngineRecord{
		ID: "block-engine", Label: "阻断引擎", Enabled: blockStatus == 1, Writable: true,
		BindingSource: "self_response_policy", BindingKey: "policy_name=accused_default_blocking_policy",
		SyncInfoType: "self_response_accused_switch",
	})

	ruleRows, err := repository.db.QueryContext(ctx, listRuleEnginesSQL, 1, 3)
	if err != nil {
		return nil, fmt.Errorf("query rule engines: %w", err)
	}
	for ruleRows.Next() {
		var ruleType, status int
		if err := ruleRows.Scan(&ruleType, &status); err != nil {
			_ = ruleRows.Close()
			return nil, fmt.Errorf("scan rule engine: %w", err)
		}
		switch ruleType {
		case 1:
			records = append(records, EngineRecord{
				ID: "intel-engine", Label: "情报检测引擎", Enabled: status == 1, Writable: false,
				BindingSource: "ruleupdate", BindingKey: "type=1", SyncInfoType: "trojan_customself_api",
			})
		case 3:
			records = append(records, EngineRecord{
				ID: "rule-engine", Label: "规则检测引擎", Enabled: status == 1, Writable: true,
				BindingSource: "ruleupdate", BindingKey: "type=3", SyncInfoType: "rules_open",
			})
		}
	}
	if err := ruleRows.Close(); err != nil {
		return nil, fmt.Errorf("close rule engine rows: %w", err)
	}
	if err := ruleRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rule engines: %w", err)
	}

	globalRows, err := repository.db.QueryContext(ctx, listGlobalEnginesSQL, "css_injection", "foreign_ip", "js_injection")
	if err != nil {
		return nil, fmt.Errorf("query global engines: %w", err)
	}
	defer globalRows.Close()
	for globalRows.Next() {
		var name string
		var status int
		if err := globalRows.Scan(&name, &status); err != nil {
			return nil, fmt.Errorf("scan global engine: %w", err)
		}
		if record, ok := globalEngineRecord(name, status == 1); ok {
			records = append(records, record)
		}
	}
	if err := globalRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate global engines: %w", err)
	}
	return records, nil
}

func (repository *SQLRepository) UpdateEngineStatus(ctx context.Context, id string, enabled bool) error {
	var (
		result sql.Result
		err    error
	)
	status := boolInt(enabled)
	switch id {
	case "block-engine":
		result, err = repository.db.ExecContext(ctx, updateBlockEngineSQL, status, "accused_default_blocking_policy")
	case "rule-engine":
		result, err = repository.db.ExecContext(ctx, updateRuleEngineSQL, status)
	case "js-injection-engine":
		result, err = repository.db.ExecContext(ctx, updateGlobalEngineSQL, status, "js_injection")
	case "css-injection-engine":
		result, err = repository.db.ExecContext(ctx, updateGlobalEngineSQL, status, "css_injection")
	case "foreign-ip-engine":
		result, err = repository.db.ExecContext(ctx, updateGlobalEngineSQL, status, "foreign_ip")
	default:
		return ErrUnsupportedEngine
	}
	if err != nil {
		return fmt.Errorf("update traffic engine status: %w", err)
	}
	return requireOneRow(result, "update traffic engine status")
}

func (repository *SQLRepository) PublishConfig(ctx context.Context, infoType string, payload []byte) error {
	if _, ok := publishInfoTypes[infoType]; !ok {
		return ErrUnsupportedConfig
	}
	if !json.Valid(payload) {
		return ErrInvalidConfig
	}
	result, err := repository.db.ExecContext(ctx, publishConfigSQL, infoType)
	if err != nil {
		return fmt.Errorf("publish traffic config: %w", err)
	}
	return requireOneRow(result, "publish traffic config")
}

func globalEngineRecord(name string, enabled bool) (EngineRecord, bool) {
	switch name {
	case "css_injection":
		return EngineRecord{ID: "css-injection-engine", Label: "CSS 注入检测引擎", Enabled: enabled, Writable: true, BindingSource: "global_config", BindingKey: "name=css_injection", SyncInfoType: "ips_snort"}, true
	case "foreign_ip":
		return EngineRecord{ID: "foreign-ip-engine", Label: "境外 IP 检测引擎", Enabled: enabled, Writable: true, BindingSource: "global_config", BindingKey: "name=foreign_ip", SyncInfoType: "attack_event"}, true
	case "js_injection":
		return EngineRecord{ID: "js-injection-engine", Label: "JS 注入检测引擎", Enabled: enabled, Writable: true, BindingSource: "global_config", BindingKey: "name=js_injection", SyncInfoType: "ips_snort"}, true
	default:
		return EngineRecord{}, false
	}
}
