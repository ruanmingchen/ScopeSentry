package models

import "time"

type TrafficEvidenceStatus string

const (
	EvidenceFound           TrafficEvidenceStatus = "FOUND"
	EvidenceFoundMerged     TrafficEvidenceStatus = "FOUND_AND_MERGED"
	EvidenceNoTxID          TrafficEvidenceStatus = "NO_TX_ID"
	EvidenceNoL7            TrafficEvidenceStatus = "NO_L7_TRANSACTION"
	EvidenceTransactionMiss TrafficEvidenceStatus = "TX_NOT_FOUND"
)

type TrafficEvidence struct {
	Status      TrafficEvidenceStatus `json:"status"`
	Application string                `json:"application,omitempty"`
	HTTP        *TrafficHTTPEvidence  `json:"http,omitempty"`
	DNS         *TrafficDNSEvidence   `json:"dns,omitempty"`
	RawSummary  string                `json:"rawSummary,omitempty"`
}

type TrafficHTTPEvidence struct {
	Method          string `json:"method,omitempty"`
	Host            string `json:"host,omitempty"`
	URI             string `json:"uri,omitempty"`
	StatusCode      string `json:"statusCode,omitempty"`
	RequestHeaders  string `json:"requestHeaders,omitempty"`
	RequestBody     string `json:"requestBody,omitempty"`
	ResponseHeaders string `json:"responseHeaders,omitempty"`
	ResponseBody    string `json:"responseBody,omitempty"`
	Username        string `json:"username,omitempty"`
}

type TrafficDNSEvidence struct {
	QueryDomain  string   `json:"queryDomain,omitempty"`
	QueryType    string   `json:"queryType,omitempty"`
	ResponseCode string   `json:"responseCode,omitempty"`
	Answers      []string `json:"answers,omitempty"`
}

type TrafficFlowEvidence struct {
	FlowID          uint64    `json:"flowId"`
	OccurredAt      time.Time `json:"occurredAt"`
	SourceIP        string    `json:"sourceIp,omitempty"`
	SourcePort      int       `json:"sourcePort,omitempty"`
	DestinationIP   string    `json:"destinationIp,omitempty"`
	DestinationPort int       `json:"destinationPort,omitempty"`
	Protocol        string    `json:"protocol,omitempty"`
	Application     string    `json:"application,omitempty"`
	PacketCount     uint64    `json:"packetCount,omitempty"`
	ByteCount       uint64    `json:"byteCount,omitempty"`
	UpBytes         uint64    `json:"upBytes,omitempty"`
	DownBytes       uint64    `json:"downBytes,omitempty"`
	Duration        uint64    `json:"duration,omitempty"`
}

type TrafficSourceStatus struct {
	Available  bool      `json:"available"`
	ReasonCode string    `json:"reasonCode,omitempty"`
	CheckedAt  time.Time `json:"checkedAt"`
}
