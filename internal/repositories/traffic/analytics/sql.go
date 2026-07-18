package analytics

const (
	countAlertsSQL          = "SELECT COUNT(1) FROM api_vulnerabilities WHERE `time` >= ? AND `time` <= ?"
	countDistinctSourcesSQL = "SELECT COUNT(DISTINCT CONCAT(protocol_layer3, ':', HEX(src_addr))) " +
		"FROM api_vulnerabilities WHERE `time` >= ? AND `time` <= ?"
	countDistinctRulesSQL = "SELECT COUNT(DISTINCT matching_rule) FROM api_vulnerabilities " +
		"WHERE `time` >= ? AND `time` <= ?"
	alertTrendSQL = "SELECT FROM_UNIXTIME(FLOOR(UNIX_TIMESTAMP(`time`) / ?) * ?) AS bucket_start, " +
		"COUNT(1) AS alert_count, COUNT(DISTINCT CONCAT(protocol_layer3, ':', HEX(src_addr))) AS source_count " +
		"FROM api_vulnerabilities WHERE `time` >= ? AND `time` <= ? " +
		"GROUP BY FLOOR(UNIX_TIMESTAMP(`time`) / ?) ORDER BY bucket_start ASC"
	topSourcesSQL = "SELECT " +
		"CASE WHEN protocol_layer3 = 4 THEN CAST(CONV(HEX(src_addr), 16, 10) AS UNSIGNED) ELSE NULL END AS src_ipv4, " +
		"CASE WHEN protocol_layer3 = 6 THEN INET6_NTOA(src_addr) ELSE '' END AS src_ipv6, " +
		"CASE WHEN protocol_layer3 = 6 THEN INET6_NTOA(src_addr) ELSE INET_NTOA(CAST(CONV(HEX(src_addr), 16, 10) AS UNSIGNED)) END AS source_ip_text, " +
		"COALESCE(NULLIF(MAX(src_location), ''), 'unknown') AS location, COUNT(1) AS alert_count, " +
		"COALESCE(NULLIF(MAX(alert_threat_type), ''), NULLIF(MAX(event_threat_type), ''), 'unknown') AS top_threat " +
		"FROM api_vulnerabilities WHERE `time` >= ? AND `time` <= ? " +
		"GROUP BY protocol_layer3, src_addr ORDER BY alert_count DESC, source_ip_text ASC LIMIT ?"
	topRulesSQL = "SELECT matching_rule AS sid, " +
		"COALESCE(NULLIF(MAX(alert_threat_type), ''), CONCAT('SID ', matching_rule)) AS label, COUNT(1) AS alert_count " +
		"FROM api_vulnerabilities WHERE `time` >= ? AND `time` <= ? " +
		"GROUP BY matching_rule ORDER BY alert_count DESC, sid ASC LIMIT ?"
	severityDistributionSQL = "SELECT COALESCE(CAST(severity AS CHAR), 'unknown') AS severity_key, COUNT(1) AS alert_count " +
		"FROM api_vulnerabilities WHERE `time` >= ? AND `time` <= ? " +
		"GROUP BY severity_key ORDER BY alert_count DESC, severity_key ASC"
	threatDistributionSQL = "SELECT COALESCE(NULLIF(alert_threat_type, ''), NULLIF(event_threat_type, ''), 'unknown') AS threat_key, " +
		"COUNT(1) AS alert_count FROM api_vulnerabilities WHERE `time` >= ? AND `time` <= ? " +
		"GROUP BY threat_key ORDER BY alert_count DESC, threat_key ASC"
	dailyStatisticsSQL = "SELECT DATE_FORMAT(`time`, '%Y-%m-%d') AS stat_date, COUNT(1) AS alert_count, " +
		"COUNT(DISTINCT CONCAT(protocol_layer3, ':', HEX(src_addr))) AS source_count, " +
		"COUNT(DISTINCT CONCAT(protocol_layer3, ':', HEX(dst_addr))) AS target_count " +
		"FROM api_vulnerabilities WHERE `time` >= ? AND `time` <= ? " +
		"GROUP BY stat_date ORDER BY stat_date ASC"
	latestAlertsSQL = "SELECT av.id, av.`time` AS occurred_at, av.severity, " +
		"COALESCE(NULLIF(av.alert_threat_type, ''), NULLIF(av.event_threat_type, ''), 'unknown') AS threat_type, " +
		"CASE WHEN av.protocol_layer3 = 4 THEN CAST(CONV(HEX(av.src_addr), 16, 10) AS UNSIGNED) ELSE NULL END AS src_ipv4, " +
		"CASE WHEN av.protocol_layer3 = 6 THEN INET6_NTOA(av.src_addr) ELSE '' END AS src_ipv6, " +
		"CASE WHEN av.protocol_layer3 = 6 THEN INET6_NTOA(av.src_addr) ELSE INET_NTOA(CAST(CONV(HEX(av.src_addr), 16, 10) AS UNSIGNED)) END AS source_ip_text, " +
		"CASE WHEN av.protocol_layer3 = 4 THEN CAST(CONV(HEX(av.dst_addr), 16, 10) AS UNSIGNED) ELSE NULL END AS dst_ipv4, " +
		"CASE WHEN av.protocol_layer3 = 6 THEN INET6_NTOA(av.dst_addr) ELSE '' END AS dst_ipv6, " +
		"CASE WHEN av.protocol_layer3 = 6 THEN INET6_NTOA(av.dst_addr) ELSE INET_NTOA(CAST(CONV(HEX(av.dst_addr), 16, 10) AS UNSIGNED)) END AS destination_ip_text, " +
		"av.dst_port, av.matching_rule AS sid, av.flow_id, av.tx_id " +
		"FROM api_vulnerabilities av WHERE av.`time` >= ? AND av.`time` <= ? " +
		"ORDER BY av.`time` DESC, av.id DESC LIMIT ?"
	latestBlockRecordsSQL = "SELECT id, block_start_time, src_ip AS src_ipv4, COALESCE(src_location, '') AS location, " +
		"policy_name, block_end_time, alert_id, status FROM block_host " +
		"WHERE block_start_time >= ? AND block_start_time <= ? " +
		"ORDER BY block_start_time DESC, id DESC LIMIT ?"
	workbenchTotalSQL = "SELECT COALESCE(calculated_quantity, 0) FROM workbench_data " +
		"WHERE data_date = DATE(?) AND data_type = 'alert_count_all' " +
		"AND (src_attr = '' OR src_attr IS NULL) AND (dst_addr = '' OR dst_addr IS NULL) " +
		"AND (api_path = '' OR api_path IS NULL) AND (alert_threat_type = '' OR alert_threat_type IS NULL) " +
		"ORDER BY update_time DESC LIMIT 1"
	workbenchTrendSQL = "SELECT DATE_FORMAT(data_date, '%Y-%m-%d') AS data_date, calculated_quantity " +
		"FROM workbench_data WHERE data_type = 'alert_count_all' " +
		"AND data_date >= DATE(?) AND data_date <= DATE(?) " +
		"AND (src_attr = '' OR src_attr IS NULL) AND (dst_addr = '' OR dst_addr IS NULL) " +
		"AND (api_path = '' OR api_path IS NULL) AND (alert_threat_type = '' OR alert_threat_type IS NULL) " +
		"ORDER BY data_date ASC"
	loginTransactionsSQL = "SELECT id, flow_id, tx_id, tx_time AS occurred_at, traffic_log_type, content " +
		"FROM network_flow_tx WHERE tx_time >= ? AND tx_time <= ? AND traffic_log_type IN (8, 31) " +
		"AND content IS NOT NULL AND content != '' ORDER BY tx_time DESC, id DESC LIMIT ?"
)
