package alerts

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

const (
	alertTimeLayout     = "2006-01-02 15:04:05"
	defaultPageSize     = 50
	maximumPageSize     = 200
	maximumKeywordRunes = 200
)

var severityValues = map[string]int{
	"critical": 3,
	"high":     2,
	"medium":   1,
	"low":      0,
}

func NormalizeAlertQuery(req models.TrafficAlertSearchRequest, now time.Time, location *time.Location) (models.TrafficAlertQuery, error) {
	if location == nil {
		location = time.Local
	}
	now = now.In(location)

	endTime, err := parseAlertTime(req.EndTime, now, location)
	if err != nil {
		return models.TrafficAlertQuery{}, fmt.Errorf("endTime: %w", err)
	}
	beginDefault := endTime.AddDate(0, 0, -7)
	beginTime, err := parseAlertTime(req.BeginTime, beginDefault, location)
	if err != nil {
		return models.TrafficAlertQuery{}, fmt.Errorf("beginTime: %w", err)
	}
	if beginTime.After(endTime) {
		return models.TrafficAlertQuery{}, fmt.Errorf("beginTime must not be after endTime")
	}
	if earliest := endTime.AddDate(0, 0, -7); beginTime.Before(earliest) {
		beginTime = earliest
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = defaultPageSize
	} else if pageSize > maximumPageSize {
		pageSize = maximumPageSize
	}

	query := models.TrafficAlertQuery{
		Page:      page,
		PageSize:  pageSize,
		Offset:    (page - 1) * pageSize,
		BeginTime: beginTime,
		EndTime:   endTime,
		Keyword:   strings.TrimSpace(req.Keyword),
	}
	if utf8.RuneCountInString(query.Keyword) > maximumKeywordRunes {
		return models.TrafficAlertQuery{}, fmt.Errorf("keyword must not exceed %d characters", maximumKeywordRunes)
	}
	if err := normalizeIP(req.SourceIP, &query.SourceIPv4, &query.SourceIPv6); err != nil {
		return models.TrafficAlertQuery{}, fmt.Errorf("sourceIp: %w", err)
	}
	if err := normalizeIP(req.DestinationIP, &query.DestinationIPv4, &query.DestinationIPv6); err != nil {
		return models.TrafficAlertQuery{}, fmt.Errorf("destinationIp: %w", err)
	}
	if severity := strings.ToLower(strings.TrimSpace(req.Severity)); severity != "" {
		value, ok := severityValues[severity]
		if !ok {
			return models.TrafficAlertQuery{}, fmt.Errorf("severity must be one of critical, high, medium, low")
		}
		query.Severity = &value
	}
	if req.SID != 0 {
		sid := req.SID
		query.SID = &sid
	}

	return query, nil
}

func parseAlertTime(value string, fallback time.Time, location *time.Location) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseInLocation(alertTimeLayout, value, location)
	if err != nil {
		return time.Time{}, fmt.Errorf("must use %s", alertTimeLayout)
	}
	return parsed, nil
}

func normalizeIP(value string, ipv4 **uint32, ipv6 *string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	address, err := netip.ParseAddr(value)
	if err != nil {
		return fmt.Errorf("invalid IP address")
	}
	address = address.Unmap()
	if address.Is4() {
		bytes := address.As4()
		number := binary.BigEndian.Uint32(bytes[:])
		*ipv4 = &number
		return nil
	}
	*ipv6 = address.String()
	return nil
}
