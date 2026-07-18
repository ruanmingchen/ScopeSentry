package alerts

import (
	"context"
	"errors"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

var ErrNotFound = errors.New("traffic record not found")

type TimeWindow struct {
	Begin time.Time
	End   time.Time
}

type AlertRecord struct {
	ID                    uint64
	FlowID                uint64
	TxID                  uint64
	OccurredAt            time.Time
	SID                   uint64
	RiskLevel             int
	SourceIPv4            uint32
	DestinationIPv4       uint32
	SourceIPv6            string
	DestinationIPv6       string
	SourcePort            int
	DestinationPort       int
	IPProtocol            int
	Application           string
	SourceLocation        string
	DestinationLocation   string
	AlertThreatType       string
	EventThreatType       string
	TrafficLogType        int
	ThreatTypeDescription string
	RuleMessage           string
	EventPayload          string
	RuleContent           string
}

type FlowRecord struct {
	FlowID          uint64
	OccurredAt      time.Time
	SourceIPv4      uint32
	DestinationIPv4 uint32
	SourceIPv6      string
	DestinationIPv6 string
	SourcePort      int
	DestinationPort int
	IPProtocol      string
	Application     string
	PacketCount     uint64
	ByteCount       uint64
	UpBytes         uint64
	DownBytes       uint64
	Duration        uint64
}

type TransactionRecord struct {
	ID             uint64
	FlowID         uint64
	TxID           uint64
	OccurredAt     time.Time
	TrafficLogType int
	Content        string
}

type Repository interface {
	SearchAlerts(context.Context, models.TrafficAlertQuery) ([]AlertRecord, int64, error)
	FindAlert(context.Context, uint64, TimeWindow) (*AlertRecord, error)
	FindFlow(context.Context, uint64, TimeWindow) (*FlowRecord, error)
	FindTransaction(context.Context, uint64, uint64, TimeWindow) (*TransactionRecord, error)
	FindDNSCandidates(context.Context, uint64, TimeWindow, int) ([]TransactionRecord, error)
}
