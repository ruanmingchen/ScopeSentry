package models

import "time"

// TrafficAlertSearchRequest is the public search contract for read-only traffic alerts.
type TrafficAlertSearchRequest struct {
	Page          int    `json:"page"`
	PageSize      int    `json:"pageSize"`
	BeginTime     string `json:"beginTime"`
	EndTime       string `json:"endTime"`
	SourceIP      string `json:"sourceIp"`
	DestinationIP string `json:"destinationIp"`
	Severity      string `json:"severity"`
	SID           uint64 `json:"sid"`
	Keyword       string `json:"keyword"`
}

// TrafficAlertQuery is the validated repository query.
type TrafficAlertQuery struct {
	Page            int
	PageSize        int
	Offset          int
	BeginTime       time.Time
	EndTime         time.Time
	SourceIPv4      *uint32
	SourceIPv6      string
	DestinationIPv4 *uint32
	DestinationIPv6 string
	Severity        *int
	SID             *uint64
	Keyword         string
}

// TrafficAlertListItem is the stable, presentation-ready alert summary.
type TrafficAlertListItem struct {
	ID              uint64    `json:"id"`
	OccurredAt      time.Time `json:"occurredAt"`
	SID             uint64    `json:"sid"`
	Severity        string    `json:"severity"`
	Title           string    `json:"title"`
	Summary         string    `json:"summary"`
	ThreatType      string    `json:"threatType,omitempty"`
	SourceIP        string    `json:"sourceIp,omitempty"`
	SourcePort      int       `json:"sourcePort,omitempty"`
	DestinationIP   string    `json:"destinationIp,omitempty"`
	DestinationPort int       `json:"destinationPort,omitempty"`
	Protocol        int       `json:"protocol,omitempty"`
	Application     string    `json:"application,omitempty"`
}

// TrafficAlertDetail contains an alert and its bounded supporting evidence.
type TrafficAlertDetail struct {
	Alert         TrafficAlertListItem `json:"alert"`
	FlowID        uint64               `json:"flowId,omitempty"`
	TransactionID uint64               `json:"transactionId,omitempty"`
	RuleContent   string               `json:"ruleContent,omitempty"`
	Payload       string               `json:"payload,omitempty"`
	Flow          *TrafficFlowEvidence `json:"flow,omitempty"`
	Evidence      TrafficEvidence      `json:"evidence"`
}

// TrafficAlertPage is the service-layer page result. Handlers expose it using response.PageResponse.
type TrafficAlertPage struct {
	Total    int64                  `json:"total"`
	List     []TrafficAlertListItem `json:"list"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"pageSize"`
}
