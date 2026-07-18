package flows

import (
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func TestNormalizeFlowQueryDefaultsToSevenDays(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, loc)

	got, err := NormalizeFlowQuery(models.TrafficFlowSearchRequest{}, now, loc)
	if err != nil {
		t.Fatal(err)
	}
	if !got.BeginTime.Equal(now.AddDate(0, 0, -7)) || !got.EndTime.Equal(now) {
		t.Fatalf("unexpected window: %v - %v", got.BeginTime, got.EndTime)
	}
	if got.Page != 1 || got.PageSize != 50 || got.Offset != 0 {
		t.Fatalf("unexpected paging: page=%d size=%d offset=%d", got.Page, got.PageSize, got.Offset)
	}
}

func TestNormalizeFlowQueryClampsWindowAndPageSize(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, loc)

	got, err := NormalizeFlowQuery(models.TrafficFlowSearchRequest{
		Page:      3,
		PageSize:  999,
		BeginTime: "2026-07-01 12:00:00",
		EndTime:   "2026-07-18 12:00:00",
	}, now, loc)
	if err != nil {
		t.Fatal(err)
	}
	if want := got.EndTime.AddDate(0, 0, -7); !got.BeginTime.Equal(want) {
		t.Fatalf("begin time was not clamped: got %v want %v", got.BeginTime, want)
	}
	if got.PageSize != 200 || got.Offset != 400 {
		t.Fatalf("unexpected paging: size=%d offset=%d", got.PageSize, got.Offset)
	}
}

func TestNormalizeFlowQueryRejectsInvalidFlowID(t *testing.T) {
	for _, value := range []string{"abc", "-1", "0"} {
		t.Run(value, func(t *testing.T) {
			_, err := NormalizeFlowQuery(models.TrafficFlowSearchRequest{FlowID: value}, time.Now(), time.UTC)
			if err == nil {
				t.Fatalf("expected flowId %q to fail", value)
			}
		})
	}
}

func TestNormalizeFlowQueryNormalizesIPv4AndIPv6(t *testing.T) {
	got, err := NormalizeFlowQuery(models.TrafficFlowSearchRequest{
		SourceIP:      "192.0.2.10",
		DestinationIP: "2001:db8::10",
	}, time.Now(), time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if got.SourceIPv4 == nil || *got.SourceIPv4 != 0xc000020a {
		t.Fatalf("unexpected IPv4 normalization: %v", got.SourceIPv4)
	}
	if got.DestinationIPv6 != "2001:db8::10" {
		t.Fatalf("unexpected IPv6 normalization: %q", got.DestinationIPv6)
	}
}

func TestNormalizeFlowQueryMapsTransportProtocols(t *testing.T) {
	for protocol, want := range map[string]int{"TCP": 6, "UDP": 17, "ICMP": 1} {
		t.Run(protocol, func(t *testing.T) {
			got, err := NormalizeFlowQuery(models.TrafficFlowSearchRequest{Transport: protocol}, time.Now(), time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			if got.TransportProtocol == nil || *got.TransportProtocol != want {
				t.Fatalf("unexpected transport protocol: %v", got.TransportProtocol)
			}
		})
	}
}

func TestNormalizeFlowQueryMapsApplicationProtocols(t *testing.T) {
	want := map[string]int{
		"DNS":  6,
		"HTTP": 8,
		"TLS":  5,
		"SMTP": 4,
		"FTP":  11,
		"STUN": 46,
		"SSH":  31,
	}
	for application, trafficLogType := range want {
		t.Run(application, func(t *testing.T) {
			got, err := NormalizeFlowQuery(models.TrafficFlowSearchRequest{Application: application}, time.Now(), time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			if got.TrafficLogType == nil || *got.TrafficLogType != trafficLogType {
				t.Fatalf("unexpected traffic log type: %v", got.TrafficLogType)
			}
		})
	}
}

func TestNormalizeFlowQueryRejectsInvalidFilters(t *testing.T) {
	cases := []models.TrafficFlowSearchRequest{
		{SourceIP: "not-an-ip"},
		{Transport: "SCTP"},
		{Application: "QUIC"},
		{BeginTime: "2026-07-18 12:00:00", EndTime: "2026-07-18 11:59:59"},
	}
	for _, req := range cases {
		if _, err := NormalizeFlowQuery(req, time.Now(), time.UTC); err == nil {
			t.Fatalf("expected request to fail: %+v", req)
		}
	}
}
