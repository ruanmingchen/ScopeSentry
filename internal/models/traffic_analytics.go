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
