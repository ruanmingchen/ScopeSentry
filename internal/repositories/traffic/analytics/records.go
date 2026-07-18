package analytics

import (
	"context"
	"time"
)

// TimeWindow is the inclusive boundary used by all analytics SQL.
type TimeWindow struct {
	Begin time.Time
	End   time.Time
}

type TrendRecord struct {
	BucketStart time.Time
	AlertCount  int64
	SourceCount int64
}

type SourceRecord struct {
	SourceIPv4 uint32
	SourceIPv6 string
	SourceIP   string
	Location   string
	Count      int64
	TopThreat  string
}

type RuleRecord struct {
	SID   uint64
	Label string
	Count int64
}

type BucketRecord struct {
	Key   string
	Count int64
}

type DailyRecord struct {
	Date        string
	AlertCount  int64
	SourceCount int64
	TargetCount int64
}

type AlertRecord struct {
	ID              uint64
	OccurredAt      time.Time
	Severity        int
	ThreatType      string
	SourceIPv4      uint32
	SourceIPv6      string
	SourceIP        string
	DestinationIPv4 uint32
	DestinationIPv6 string
	DestinationIP   string
	DestinationPort int
	SID             uint64
	FlowID          uint64
	TransactionID   uint64
}

type BlockRecord struct {
	ID         uint64
	StartedAt  time.Time
	SourceIPv4 uint32
	Location   string
	PolicyName string
	EndsAt     time.Time
	AlertID    uint64
	Status     int
}

type WorkbenchPoint struct {
	Date  string
	Count int64
}

type WorkbenchRecord struct {
	TodayAlertTotal *int64
	DailyTrend      []WorkbenchPoint
}

type TransactionRecord struct {
	ID             uint64
	FlowID         uint64
	TransactionID  uint64
	OccurredAt     time.Time
	TrafficLogType int
	Content        string
}

type Repository interface {
	CountAlerts(context.Context, TimeWindow) (int64, error)
	CountDistinctSources(context.Context, TimeWindow) (int64, error)
	CountDistinctRules(context.Context, TimeWindow) (int64, error)
	AlertTrend(context.Context, TimeWindow, time.Duration) ([]TrendRecord, error)
	TopSources(context.Context, TimeWindow, int) ([]SourceRecord, error)
	TopRules(context.Context, TimeWindow, int) ([]RuleRecord, error)
	SeverityDistribution(context.Context, TimeWindow) ([]BucketRecord, error)
	ThreatDistribution(context.Context, TimeWindow) ([]BucketRecord, error)
	DailyStatistics(context.Context, TimeWindow) ([]DailyRecord, error)
	LatestAlerts(context.Context, TimeWindow, int) ([]AlertRecord, error)
	LatestBlockRecords(context.Context, TimeWindow, int) ([]BlockRecord, error)
	WorkbenchKPI(context.Context, TimeWindow) (*WorkbenchRecord, error)
	TransactionsForLoginAnalysis(context.Context, TimeWindow, int) ([]TransactionRecord, error)
}
