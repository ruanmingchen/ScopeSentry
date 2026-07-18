package response

const blockColumns = `id, sid, block_start_time, INET_NTOA(src_ip) AS src_ip_text,
src_port, src_location, block_dst_range, host_ip_block_type, dst_port,
policy_name, block_end_time, schedule_id, user_name, alert_id, status`

const insertBlockSQL = `INSERT INTO block_host (
src_ip, src_port, src_location, block_dst_range, host_ip_block_type,
dst_port, policy_name, block_start_time, block_end_time, schedule_id,
alert_id, user_name, sid, status
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

const setSIDSQL = `UPDATE block_host SET sid = ? WHERE id = ? AND status = 1 AND sid = 0`

const markUnblockedSQL = `UPDATE block_host SET status = 0, block_end_time = ? WHERE id = ? AND status = 1`

const insertAuditSQL = `INSERT INTO audit (user_name, operation, logtype, content, create_time, operation_status)
VALUES (?, ?, '操作', ?, NOW(), ?)`
