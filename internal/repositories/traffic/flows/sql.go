package flows

import (
	"strings"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

const flowSelect = "SELECT " +
	"id, flow_start_time AS occurred_at, flow_id, " +
	"CAST(CONV(HEX(source_endpoint_ip), 16, 10) AS UNSIGNED) AS src_ipv4, " +
	"CAST(CONV(HEX(destination_endpoint_ip), 16, 10) AS UNSIGNED) AS dst_ipv4, " +
	"CASE WHEN protocol_layer3 = 6 THEN INET6_NTOA(source_endpoint_ip) ELSE '' END AS src_ipv6, " +
	"CASE WHEN protocol_layer3 = 6 THEN INET6_NTOA(destination_endpoint_ip) ELSE '' END AS dst_ipv6, " +
	"source_endpoint_port AS src_port, destination_endpoint_port AS dst_port, " +
	"CASE protocol_layer4 WHEN 6 THEN 'TCP' WHEN 17 THEN 'UDP' WHEN 1 THEN 'ICMP' ELSE CAST(protocol_layer4 AS CHAR) END AS ip_proto, " +
	"CASE traffic_log_type WHEN 6 THEN 'DNS' WHEN 4 THEN 'SMTP' WHEN 5 THEN 'TLS' WHEN 8 THEN 'HTTP' " +
	"WHEN 11 THEN 'FTP' WHEN 46 THEN 'STUN' WHEN 3 THEN 'UDP' WHEN 31 THEN 'SSH' " +
	"ELSE CONCAT('TYPE-', traffic_log_type) END AS application, " +
	"(pkts_toserver + pkts_toclient) AS pkt_count, (bytes_toserver + bytes_toclient) AS byte_count, " +
	"bytes_toserver AS up_bytes, bytes_toclient AS down_bytes, flow_duration AS duration"

func buildFlowWhere(query models.TrafficFlowQuery) (string, []any) {
	conditions := []string{"flow_end_time >= ?", "flow_end_time <= ?"}
	args := []any{query.BeginTime, query.EndTime}
	if query.FlowID != nil {
		conditions = append(conditions, "flow_id = ?")
		args = append(args, *query.FlowID)
	}
	if query.SourceIPv4 != nil {
		conditions = append(conditions, "source_endpoint_ip = UNHEX(LPAD(HEX(?), 8, '0'))")
		args = append(args, *query.SourceIPv4)
	}
	if query.SourceIPv6 != "" {
		conditions = append(conditions, "source_endpoint_ip = INET6_ATON(?)")
		args = append(args, query.SourceIPv6)
	}
	if query.DestinationIPv4 != nil {
		conditions = append(conditions, "destination_endpoint_ip = UNHEX(LPAD(HEX(?), 8, '0'))")
		args = append(args, *query.DestinationIPv4)
	}
	if query.DestinationIPv6 != "" {
		conditions = append(conditions, "destination_endpoint_ip = INET6_ATON(?)")
		args = append(args, query.DestinationIPv6)
	}
	if query.TransportProtocol != nil {
		conditions = append(conditions, "protocol_layer4 = ?")
		args = append(args, *query.TransportProtocol)
	}
	if query.TrafficLogType != nil {
		conditions = append(conditions, "traffic_log_type = ?")
		args = append(args, *query.TrafficLogType)
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func buildFlowSearchSQL(query models.TrafficFlowQuery) (string, string, []any) {
	where, args := buildFlowWhere(query)
	countSQL := "SELECT COUNT(1) FROM network_flow" + where
	listSQL := flowSelect + " FROM network_flow" + where + " ORDER BY flow_end_time DESC, id DESC LIMIT ? OFFSET ?"
	return countSQL, listSQL, args
}

const flowDetailSQL = flowSelect +
	" FROM network_flow WHERE flow_id = ? AND flow_end_time >= ? AND flow_end_time <= ?" +
	" ORDER BY flow_end_time DESC LIMIT 1"

const transactionSelect = "SELECT id, flow_id, tx_id, tx_time AS occurred_at, traffic_log_type, content FROM network_flow_tx"

const transactionCountSQL = "SELECT COUNT(1) FROM network_flow_tx" +
	" WHERE flow_id = ? AND tx_time >= ? AND tx_time <= ?"

const transactionListSQL = transactionSelect +
	" WHERE flow_id = ? AND tx_time >= ? AND tx_time <= ?" +
	" ORDER BY tx_time ASC, id ASC LIMIT ? OFFSET ?"
