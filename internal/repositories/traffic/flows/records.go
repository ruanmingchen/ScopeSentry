package flows

import (
	"context"
	"errors"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

var ErrNotFound = errors.New("traffic flow not found")

type TimeWindow struct {
	Begin time.Time
	End   time.Time
}

type FlowRecord struct {
	ID              uint64
	FlowID          uint64
	OccurredAt      time.Time
	SourceIPv4      uint32
	DestinationIPv4 uint32
	SourceIPv6      string
	DestinationIPv6 string
	SourcePort      int
	DestinationPort int
	Transport       string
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
	SearchFlows(context.Context, models.TrafficFlowQuery) ([]FlowRecord, int64, error)
	FindFlow(context.Context, uint64, TimeWindow) (*FlowRecord, error)
	CountTransactions(context.Context, uint64, TimeWindow) (int64, error)
	ListTransactions(context.Context, uint64, TimeWindow, int, int) ([]TransactionRecord, error)
}
