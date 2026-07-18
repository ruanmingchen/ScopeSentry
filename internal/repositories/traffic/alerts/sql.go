package alerts

import (
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

const alertListSelect = "SELECT " +
	"av.id, av.flow_id, av.tx_id, av.`time` AS occurred_at, " +
	"av.matching_rule AS sid, av.severity AS risk_level, " +
	"CAST(CONV(HEX(av.src_addr), 16, 10) AS UNSIGNED) AS src_ipv4, " +
	"CAST(CONV(HEX(av.dst_addr), 16, 10) AS UNSIGNED) AS dst_ipv4, " +
	"CASE WHEN av.protocol_layer3 = 6 THEN INET6_NTOA(av.src_addr) ELSE '' END AS src_ipv6, " +
	"CASE WHEN av.protocol_layer3 = 6 THEN INET6_NTOA(av.dst_addr) ELSE '' END AS dst_ipv6, " +
	"av.src_port, av.dst_port, " +
	"CASE UPPER(av.protocol_layer4) WHEN 'TCP' THEN 6 WHEN 'UDP' THEN 17 WHEN 'ICMP' THEN 1 ELSE NULL END AS ip_proto, " +
	"av.protocol_layer7 AS application, av.src_location, '' AS dst_location, " +
	"av.alert_threat_type, av.event_threat_type, av.traffic_log_type, " +
	"attd.alert_threat_type_describe AS threat_type_desc, LEFT(asr.suricata_detail, 256) AS rule_msg"

const alertJoins = " FROM api_vulnerabilities av" +
	" LEFT JOIN api_suricata_rule asr ON av.matching_rule = asr.sid" +
	" LEFT JOIN api_threat_type_dic attd ON av.alert_threat_type = attd.alert_threat_type"

func buildAlertWhere(query models.TrafficAlertQuery) (string, []any) {
	conditions := []string{"av.`time` >= ?", "av.`time` <= ?"}
	args := []any{query.BeginTime, query.EndTime}
	if query.SID != nil {
		conditions = append(conditions, "av.matching_rule = ?")
		args = append(args, *query.SID)
	}
	if query.Severity != nil {
		conditions = append(conditions, "av.severity = ?")
		args = append(args, *query.Severity)
	}
	if query.SourceIPv4 != nil {
		conditions = append(conditions, "av.src_addr = UNHEX(LPAD(HEX(?), 8, '0'))")
		args = append(args, *query.SourceIPv4)
	}
	if query.SourceIPv6 != "" {
		conditions = append(conditions, "av.src_addr = INET6_ATON(?)")
		args = append(args, query.SourceIPv6)
	}
	if query.DestinationIPv4 != nil {
		conditions = append(conditions, "av.dst_addr = UNHEX(LPAD(HEX(?), 8, '0'))")
		args = append(args, *query.DestinationIPv4)
	}
	if query.DestinationIPv6 != "" {
		conditions = append(conditions, "av.dst_addr = INET6_ATON(?)")
		args = append(args, query.DestinationIPv6)
	}
	if query.Keyword != "" {
		conditions = append(conditions, "(CAST(av.matching_rule AS CHAR) LIKE CONCAT('%', ?, '%')"+
			" OR av.alert_threat_type LIKE CONCAT('%', ?, '%')"+
			" OR av.event_threat_type LIKE CONCAT('%', ?, '%')"+
			" OR attd.alert_threat_type_describe LIKE CONCAT('%', ?, '%')"+
			" OR asr.suricata_detail LIKE CONCAT('%', ?, '%'))")
		for range 5 {
			args = append(args, query.Keyword)
		}
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func buildAlertSearchSQL(query models.TrafficAlertQuery) (string, string, []any) {
	where, args := buildAlertWhere(query)
	countSQL := "SELECT COUNT(1)" + alertJoins + where
	listSQL := alertListSelect + alertJoins + where + " ORDER BY av.`time` DESC, av.id DESC LIMIT ? OFFSET ?"
	return countSQL, listSQL, args
}

const alertDetailSQL = alertListSelect +
	", av.event_payload, asr.suricata_detail AS rule_content" + alertJoins +
	" WHERE av.id = ? AND av.`time` >= ? AND av.`time` <= ? LIMIT 1"

const flowDetailSQL = "SELECT flow_id, flow_start_time AS occurred_at, " +
	"CAST(CONV(HEX(source_endpoint_ip), 16, 10) AS UNSIGNED) AS src_ipv4, " +
	"CAST(CONV(HEX(destination_endpoint_ip), 16, 10) AS UNSIGNED) AS dst_ipv4, " +
	"CASE WHEN protocol_layer3 = 6 THEN INET6_NTOA(source_endpoint_ip) ELSE '' END AS src_ipv6, " +
	"CASE WHEN protocol_layer3 = 6 THEN INET6_NTOA(destination_endpoint_ip) ELSE '' END AS dst_ipv6, " +
	"source_endpoint_port AS src_port, destination_endpoint_port AS dst_port, protocol_layer4 AS ip_proto, " +
	"CASE traffic_log_type WHEN 6 THEN 'DNS' WHEN 4 THEN 'SMTP' WHEN 5 THEN 'TLS' WHEN 8 THEN 'HTTP' " +
	"WHEN 11 THEN 'FTP' WHEN 46 THEN 'STUN' WHEN 3 THEN 'UDP' WHEN 31 THEN 'SSH' " +
	"ELSE CONCAT('TYPE-', traffic_log_type) END AS application, " +
	"(pkts_toserver + pkts_toclient) AS pkt_count, (bytes_toserver + bytes_toclient) AS byte_count, " +
	"bytes_toserver AS up_bytes, bytes_toclient AS down_bytes, flow_duration AS duration " +
	"FROM network_flow WHERE flow_id = ? AND flow_end_time >= ? AND flow_end_time <= ? " +
	"ORDER BY flow_end_time DESC LIMIT 1"

const transactionSelect = "SELECT id, flow_id, tx_id, tx_time AS occurred_at, traffic_log_type, content FROM network_flow_tx"

const transactionDetailSQL = transactionSelect +
	" WHERE flow_id = ? AND tx_id = ? AND tx_time >= ? AND tx_time <= ? LIMIT 1"

const dnsCandidatesSQL = transactionSelect +
	" WHERE flow_id = ? AND traffic_log_type = 6 AND tx_time >= ? AND tx_time <= ?" +
	" ORDER BY tx_time ASC, id ASC LIMIT ?"
