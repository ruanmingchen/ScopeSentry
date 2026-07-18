package whitelist

const whitelistColumns = `id, ip_domain_url, user_name, create_time, threat_type,
	update_time, remark, threat_type_sub, white_type`

const findWhitelistByIDSQL = `SELECT ` + whitelistColumns + `
FROM strategy_white WHERE id = ? LIMIT 1`

const insertWhitelistSQL = `INSERT INTO strategy_white
	(ip_domain_url, user_name, create_time, threat_type, update_time, remark, threat_type_sub, white_type)
VALUES (?, ?, NOW(), ?, NOW(), ?, ?, ?)`

const updateWhitelistSQL = `UPDATE strategy_white SET
	ip_domain_url = ?, user_name = ?, threat_type = ?, update_time = NOW(),
	remark = ?, threat_type_sub = ?, white_type = ?
WHERE id = ?`

const deleteWhitelistSQL = `DELETE FROM strategy_white WHERE id = ?`

const findPublishRowSQL = `SELECT id FROM cp_to_engine_conf
WHERE infoType = ? ORDER BY id LIMIT 1 FOR UPDATE`

const updatePublishRowSQL = `UPDATE cp_to_engine_conf
SET update_time = UNIX_TIMESTAMP() WHERE id = ? AND infoType = ?`

const insertPublishRowSQL = `INSERT INTO cp_to_engine_conf
	(create_time, update_time, infoType)
VALUES (UNIX_TIMESTAMP(), UNIX_TIMESTAMP(), ?)`

const insertAuditSQL = `INSERT INTO audit
	(user_name, operation, logtype, content, create_time, operation_status)
VALUES (?, ?, '操作', ?, NOW(), ?)`
