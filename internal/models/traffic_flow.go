package models

import "time"

// TrafficFlowSearchRequest is the public contract for read-only network flow searches.
type TrafficFlowSearchRequest struct {
	Page          int    `json:"page"`
	PageSize      int    `json:"pageSize"`
	BeginTime     string `json:"beginTime"`
	EndTime       string `json:"endTime"`
	FlowID        string `json:"flowId"`
	SourceIP      string `json:"sourceIp"`
	DestinationIP string `json:"destinationIp"`
	Transport     string `json:"transportProtocol"`
	Application   string `json:"applicationProtocol"`
}

// TrafficFlowQuery is the validated repository query.
type TrafficFlowQuery struct {
	Page              int
	PageSize          int
	Offset            int
	BeginTime         time.Time
	EndTime           time.Time
	FlowID            *uint64
	SourceIPv4        *uint32
	SourceIPv6        string
	DestinationIPv4   *uint32
	DestinationIPv6   string
	TransportProtocol *int
	TrafficLogType    *int
}

// TrafficFlowListItem is the stable, presentation-ready flow summary.
type TrafficFlowListItem struct {
	ID              uint64    `json:"id"`
	FlowID          uint64    `json:"flowId"`
	OccurredAt      time.Time `json:"occurredAt"`
	SourceIP        string    `json:"sourceIp,omitempty"`
	SourcePort      int       `json:"sourcePort,omitempty"`
	DestinationIP   string    `json:"destinationIp,omitempty"`
	DestinationPort int       `json:"destinationPort,omitempty"`
	Transport       string    `json:"transportProtocol,omitempty"`
	Application     string    `json:"applicationProtocol,omitempty"`
	PacketCount     uint64    `json:"packetCount,omitempty"`
	ByteCount       uint64    `json:"byteCount,omitempty"`
	UpBytes         uint64    `json:"upBytes,omitempty"`
	DownBytes       uint64    `json:"downBytes,omitempty"`
	Duration        uint64    `json:"duration,omitempty"`
}

// TrafficFlowPage is the service-layer flow page. Handlers expose it using response.PageResponse.
type TrafficFlowPage struct {
	Total    int64                 `json:"total"`
	List     []TrafficFlowListItem `json:"list"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"pageSize"`
}

// TrafficTransactionItem is one parsed network_flow_tx record.
type TrafficTransactionItem struct {
	ID             uint64          `json:"id"`
	TransactionID  uint64          `json:"transactionId"`
	OccurredAt     time.Time       `json:"occurredAt"`
	Application    string          `json:"application,omitempty"`
	TrafficLogType int             `json:"trafficLogType"`
	Evidence       TrafficEvidence `json:"evidence"`
}

// TrafficTransactionPage describes bounded, database-paged transaction evidence.
type TrafficTransactionPage struct {
	Total    int64                    `json:"txTotal"`
	Page     int                      `json:"txPage"`
	PageSize int                      `json:"txPageSize"`
	HasMore  bool                     `json:"txHasMore"`
	List     []TrafficTransactionItem `json:"transactions"`
}

// TrafficFlowDetail contains one flow and a bounded transaction page.
type TrafficFlowDetail struct {
	Flow         TrafficFlowListItem    `json:"flow"`
	Transactions TrafficTransactionPage `json:"transactionPage"`
}
