package alerts

import (
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func TestNormalizeAlertQueryDefaultsToSevenDays(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, loc)

	got, err := NormalizeAlertQuery(models.TrafficAlertSearchRequest{}, now, loc)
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

func TestNormalizeAlertQueryClampsWindowAndPageSize(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, loc)
	req := models.TrafficAlertSearchRequest{
		Page:      3,
		PageSize:  999,
		BeginTime: "2026-07-01 12:00:00",
		EndTime:   "2026-07-18 12:00:00",
	}

	got, err := NormalizeAlertQuery(req, now, loc)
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

func TestNormalizeAlertQueryRejectsReversedWindow(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	_, err := NormalizeAlertQuery(models.TrafficAlertSearchRequest{
		BeginTime: "2026-07-18 12:00:00",
		EndTime:   "2026-07-18 11:59:59",
	}, time.Now(), loc)
	if err == nil {
		t.Fatal("expected reversed time window to fail")
	}
}

func TestNormalizeAlertQueryNormalizesIPv4AndIPv6(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, loc)

	got, err := NormalizeAlertQuery(models.TrafficAlertSearchRequest{
		SourceIP:      "192.0.2.10",
		DestinationIP: "2001:db8::10",
	}, now, loc)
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

func TestNormalizeAlertQueryRejectsInvalidIP(t *testing.T) {
	_, err := NormalizeAlertQuery(models.TrafficAlertSearchRequest{SourceIP: "not-an-ip"}, time.Now(), time.UTC)
	if err == nil {
		t.Fatal("expected invalid IP to fail")
	}
}

func TestNormalizeAlertQueryMapsFourSeverities(t *testing.T) {
	cases := map[string]int{
		"critical": 3,
		"high":     2,
		"medium":   1,
		"low":      0,
	}
	for input, want := range cases {
		t.Run(input, func(t *testing.T) {
			got, err := NormalizeAlertQuery(models.TrafficAlertSearchRequest{Severity: input}, time.Now(), time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			if got.Severity == nil || *got.Severity != want {
				t.Fatalf("unexpected severity: %v", got.Severity)
			}
		})
	}
}

func TestNormalizeAlertQueryRejectsUnknownSeverityAndLongKeyword(t *testing.T) {
	if _, err := NormalizeAlertQuery(models.TrafficAlertSearchRequest{Severity: "urgent"}, time.Now(), time.UTC); err == nil {
		t.Fatal("expected unknown severity to fail")
	}
	keyword := make([]byte, 201)
	for i := range keyword {
		keyword[i] = 'a'
	}
	if _, err := NormalizeAlertQuery(models.TrafficAlertSearchRequest{Keyword: string(keyword)}, time.Now(), time.UTC); err == nil {
		t.Fatal("expected long keyword to fail")
	}
}
