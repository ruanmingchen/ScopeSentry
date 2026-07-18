package models

import "time"

// ResponseAction is a bounded traffic response command.
type ResponseAction string

const (
	ActionBlockIP   ResponseAction = "BLOCK_IP"
	ActionUnblockIP ResponseAction = "UNBLOCK_IP"
)

// ResponseStatus separates request acceptance from confirmed engine state.
type ResponseStatus string

const (
	ResponseRequested ResponseStatus = "REQUESTED"
	ResponseExecuting ResponseStatus = "EXECUTING"
	ResponseApplied   ResponseStatus = "APPLIED"
	ResponseFailed    ResponseStatus = "FAILED"
	ResponseUnknown   ResponseStatus = "UNKNOWN"
)

// BlockRequest requests a single-IP block. Operator is assigned from the
// authenticated server-side identity and is never accepted from JSON.
type BlockRequest struct {
	ControlRequestMeta
	IP         string     `json:"ip" binding:"required" validate:"required"`
	Reason     string     `json:"reason" binding:"required" validate:"required"`
	Operator   string     `json:"-" validate:"required"`
	AlertID    uint64     `json:"alertId,omitempty"`
	OccurredAt *time.Time `json:"occurredAt,omitempty"`
}

// UnblockRequest requests release of one existing active block.
type UnblockRequest struct {
	ControlRequestMeta
	Reason   string `json:"reason" binding:"required" validate:"required"`
	Operator string `json:"-" validate:"required"`
}

// BlockQuery is the bounded block_host search contract.
type BlockQuery struct {
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	IP       string `json:"ip,omitempty"`
	Active   *bool  `json:"active,omitempty"`
}

// TrafficBlockPage contains a bounded block_host search result.
type TrafficBlockPage struct {
	Rows     []BlockRecord `json:"rows"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}

// BlockRecord is the stable product view of one existing block_host row.
type BlockRecord struct {
	ID               uint64         `json:"id"`
	SID              uint64         `json:"sid"`
	IP               string         `json:"ip"`
	SourcePort       uint16         `json:"sourcePort"`
	SourceLocation   string         `json:"sourceLocation,omitempty"`
	DestinationRange string         `json:"destinationRange"`
	HostIPBlockType  string         `json:"hostIpBlockType"`
	DestinationPort  string         `json:"destinationPort"`
	PolicyName       string         `json:"policyName"`
	ScheduleID       string         `json:"scheduleId"`
	Reason           string         `json:"reason,omitempty"`
	Operator         string         `json:"operator,omitempty"`
	Active           bool           `json:"active"`
	ExecutionState   ResponseStatus `json:"executionState"`
	StartedAt        time.Time      `json:"startedAt"`
	EndedAt          *time.Time     `json:"endedAt,omitempty"`
	AlertID          uint64         `json:"alertId,omitempty"`
	OccurredAt       *time.Time     `json:"occurredAt,omitempty"`
}

// ExecutionReceipt records the external engine's explicit or uncertain result.
type ExecutionReceipt struct {
	RequestID  string         `json:"requestId"`
	Action     ResponseAction `json:"action"`
	Status     ResponseStatus `json:"status"`
	EngineCode int            `json:"engineCode,omitempty"`
	Message    string         `json:"message,omitempty"`
	ReceiptID  string         `json:"receiptId,omitempty"`
	AppliedAt  *time.Time     `json:"appliedAt,omitempty"`
}

// TrafficResponseResult returns the persisted block_host view together with
// the independent engine execution receipt.
type TrafficResponseResult struct {
	Record  *BlockRecord     `json:"record,omitempty"`
	Receipt ExecutionReceipt `json:"receipt"`
}
