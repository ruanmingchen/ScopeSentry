package flows

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

const (
	flowTimeLayout  = "2006-01-02 15:04:05"
	defaultPageSize = 50
	maximumPageSize = 200
)

var applicationTrafficLogTypes = map[string]int{
	"DNS":  6,
	"SMTP": 4,
	"TLS":  5,
	"HTTP": 8,
	"FTP":  11,
	"STUN": 46,
	"SSH":  31,
}

func NormalizeFlowQuery(req models.TrafficFlowSearchRequest, now time.Time, location *time.Location) (models.TrafficFlowQuery, error) {
	if location == nil {
		location = time.Local
	}
	now = now.In(location)

	endTime, err := parseFlowTime(req.EndTime, now, location)
	if err != nil {
		return models.TrafficFlowQuery{}, fmt.Errorf("endTime: %w", err)
	}
	beginTime, err := parseFlowTime(req.BeginTime, endTime.AddDate(0, 0, -7), location)
	if err != nil {
		return models.TrafficFlowQuery{}, fmt.Errorf("beginTime: %w", err)
	}
	if beginTime.After(endTime) {
		return models.TrafficFlowQuery{}, fmt.Errorf("beginTime must not be after endTime")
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
	query := models.TrafficFlowQuery{
		Page:      page,
		PageSize:  pageSize,
		Offset:    (page - 1) * pageSize,
		BeginTime: beginTime,
		EndTime:   endTime,
	}

	if value := strings.TrimSpace(req.FlowID); value != "" {
		flowID, parseErr := strconv.ParseUint(value, 10, 64)
		if parseErr != nil || flowID == 0 {
			return models.TrafficFlowQuery{}, fmt.Errorf("flowId must be a positive integer")
		}
		query.FlowID = &flowID
	}
	if err := normalizeFlowIP(req.SourceIP, &query.SourceIPv4, &query.SourceIPv6); err != nil {
		return models.TrafficFlowQuery{}, fmt.Errorf("sourceIp: %w", err)
	}
	if err := normalizeFlowIP(req.DestinationIP, &query.DestinationIPv4, &query.DestinationIPv6); err != nil {
		return models.TrafficFlowQuery{}, fmt.Errorf("destinationIp: %w", err)
	}
	if transport := strings.ToUpper(strings.TrimSpace(req.Transport)); transport != "" {
		switch transport {
		case "TCP":
			query.TransportProtocol = integerPointer(6)
		case "UDP":
			query.TransportProtocol = integerPointer(17)
		case "ICMP":
			query.TransportProtocol = integerPointer(1)
		default:
			return models.TrafficFlowQuery{}, fmt.Errorf("transportProtocol must be one of TCP, UDP, ICMP")
		}
	}
	if application := strings.ToUpper(strings.TrimSpace(req.Application)); application != "" {
		trafficLogType, ok := applicationTrafficLogTypes[application]
		if !ok {
			return models.TrafficFlowQuery{}, fmt.Errorf("applicationProtocol must be one of DNS, HTTP, TLS, SMTP, FTP, STUN, SSH")
		}
		query.TrafficLogType = &trafficLogType
	}

	return query, nil
}

func integerPointer(value int) *int {
	return &value
}

func parseFlowTime(value string, fallback time.Time, location *time.Location) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseInLocation(flowTimeLayout, value, location)
	if err != nil {
		return time.Time{}, fmt.Errorf("must use %s", flowTimeLayout)
	}
	return parsed, nil
}

func normalizeFlowIP(value string, ipv4 **uint32, ipv6 *string) error {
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
