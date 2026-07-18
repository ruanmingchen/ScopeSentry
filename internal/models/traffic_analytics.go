package models

import "time"

// TrafficAnalyticsRequest defines the common read-only analytics window and TopN limit.
type TrafficAnalyticsRequest struct {
	BeginTime string `json:"beginTime"`
	EndTime   string `json:"endTime"`
	Limit     int    `json:"limit"`
}

// TrafficAnalyticsMeta makes the normalized statistical boundary and degradation explicit.
type TrafficAnalyticsMeta struct {
	BeginTime     string    `json:"beginTime"`
	EndTime       string    `json:"endTime"`
	DataAsOf      time.Time `json:"dataAsOf"`
	Source        string    `json:"source"`
	DegradedItems []string  `json:"degradedItems"`
}

type TrafficTrendPoint struct {
	BucketStart time.Time `json:"bucketStart"`
	AlertCount  int64     `json:"alertCount"`
	SourceCount int64     `json:"sourceCount"`
}

type TrafficSourceSummary struct {
	SourceIP  string `json:"sourceIp"`
	Location  string `json:"location"`
	Count     int64  `json:"count"`
	TopThreat string `json:"topThreat,omitempty"`
}

type TrafficLatestAlert struct {
	ID              uint64    `json:"id"`
	OccurredAt      time.Time `json:"occurredAt"`
	Severity        string    `json:"severity"`
	ThreatType      string    `json:"threatType"`
	SourceIP        string    `json:"sourceIp"`
	DestinationIP   string    `json:"destinationIp"`
	DestinationPort int       `json:"destinationPort"`
	SID             uint64    `json:"sid"`
	FlowID          uint64    `json:"flowId"`
	TransactionID   uint64    `json:"transactionId"`
}

type TrafficOverview struct {
	TrafficAnalyticsMeta
	TodayAlertCount   int64                  `json:"todayAlertCount"`
	ActiveSourceCount int64                  `json:"activeSourceCount"`
	ActiveRuleCount   int64                  `json:"activeRuleCount"`
	Trend             []TrafficTrendPoint    `json:"trend"`
	TopSources        []TrafficSourceSummary `json:"topSources"`
	LatestAlerts      []TrafficLatestAlert   `json:"latestAlerts"`
}

type TrafficWorkbenchPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type TrafficWorkbenchKPI struct {
	TrafficAnalyticsMeta
	TodayAlertTotal *int64                  `json:"todayAlertTotal,omitempty"`
	DailyTrend      []TrafficWorkbenchPoint `json:"dailyTrend"`
}

type TrafficDispositionItem struct {
	ID         uint64    `json:"id"`
	SourceIP   string    `json:"sourceIp"`
	Location   string    `json:"location,omitempty"`
	PolicyName string    `json:"policyName,omitempty"`
	StartedAt  time.Time `json:"startedAt"`
	EndsAt     time.Time `json:"endsAt"`
	AlertID    uint64    `json:"alertId"`
	Status     string    `json:"status"`
}

type TrafficLatestDisposition struct {
	TrafficAnalyticsMeta
	Rows  []TrafficDispositionItem `json:"rows"`
	Total int                      `json:"total"`
}
