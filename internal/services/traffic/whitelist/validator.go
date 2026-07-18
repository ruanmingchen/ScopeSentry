package whitelist

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

var (
	ErrInvalidWhitelist   = errors.New("invalid traffic whitelist")
	ErrDuplicateWhitelist = errors.New("traffic whitelist already exists")
	ErrWhitelistOverlap   = errors.New("traffic whitelist overlaps an existing entry")
)

// NormalizedTarget is a validated target used for deterministic duplicate and
// overlap checks. Address bounds are meaningful only for IP targets.
type NormalizedTarget struct {
	Category       models.WhitelistCategory
	TargetType     models.WhitelistTargetType
	Canonical      string
	DomainWildcard bool
	start          netip.Addr
	end            netip.Addr
}

// ValidateWriteRequest validates the explicit product contract and returns a
// canonical value suitable for persistence.
func ValidateWriteRequest(request models.TrafficWhitelistWriteRequest) (models.TrafficWhitelistWriteRequest, NormalizedTarget, error) {
	if _, err := ToRecord(request); err != nil {
		return models.TrafficWhitelistWriteRequest{}, NormalizedTarget{}, fmt.Errorf("%w: %v", ErrInvalidWhitelist, err)
	}

	request.Target = strings.TrimSpace(request.Target)
	request.Remark = strings.TrimSpace(request.Remark)
	if request.Target == "" {
		return models.TrafficWhitelistWriteRequest{}, NormalizedTarget{}, fmt.Errorf("%w: target is required", ErrInvalidWhitelist)
	}
	if len(request.Target) > 300 {
		return models.TrafficWhitelistWriteRequest{}, NormalizedTarget{}, fmt.Errorf("%w: target exceeds 300 characters", ErrInvalidWhitelist)
	}

	target := NormalizedTarget{
		Category:       request.Category,
		TargetType:     request.TargetType,
		DomainWildcard: request.DomainWildcard,
	}
	var err error
	switch request.TargetType {
	case models.WhitelistTargetIP:
		target.Canonical, target.start, target.end, err = normalizeIPTarget(request.Target)
	case models.WhitelistTargetDomain:
		target.Canonical, err = normalizeDomain(request.Target)
	case models.WhitelistTargetURL:
		target.Canonical, err = normalizeURL(request.Target)
	default:
		err = fmt.Errorf("unsupported target type %q", request.TargetType)
	}
	if err != nil {
		return models.TrafficWhitelistWriteRequest{}, NormalizedTarget{}, fmt.Errorf("%w: %v", ErrInvalidWhitelist, err)
	}
	request.Target = target.Canonical
	return request, target, nil
}

// ValidateNoOverlap rejects exact duplicates and intersecting IP intervals in
// the same product category. excludeID supports edit-in-place checks.
func ValidateNoOverlap(candidate NormalizedTarget, existing []models.TrafficWhitelist, excludeID *uint64) error {
	for _, row := range existing {
		if excludeID != nil && row.ID == *excludeID {
			continue
		}
		if row.Category != candidate.Category || row.TargetType != candidate.TargetType {
			continue
		}
		request := models.TrafficWhitelistWriteRequest{
			Category:       row.Category,
			Direction:      row.Direction,
			TargetType:     row.TargetType,
			Target:         row.Target,
			DomainWildcard: row.DomainWildcard,
		}
		_, normalized, err := ValidateWriteRequest(request)
		if err != nil {
			return fmt.Errorf("%w: existing record %d is invalid", ErrInvalidWhitelist, row.ID)
		}
		if normalized.Canonical == candidate.Canonical && normalized.DomainWildcard == candidate.DomainWildcard {
			return fmt.Errorf("%w: record %d", ErrDuplicateWhitelist, row.ID)
		}
		if candidate.TargetType == models.WhitelistTargetIP && addressRangesOverlap(candidate, normalized) {
			return fmt.Errorf("%w: record %d", ErrWhitelistOverlap, row.ID)
		}
	}
	return nil
}

func normalizeIPTarget(value string) (string, netip.Addr, netip.Addr, error) {
	if strings.Count(value, "-") > 0 {
		parts := strings.Split(value, "-")
		if len(parts) != 2 {
			return "", netip.Addr{}, netip.Addr{}, errors.New("IP range must contain one start and one end")
		}
		start, err := netip.ParseAddr(strings.TrimSpace(parts[0]))
		if err != nil {
			return "", netip.Addr{}, netip.Addr{}, errors.New("invalid IP range start")
		}
		end, err := netip.ParseAddr(strings.TrimSpace(parts[1]))
		if err != nil {
			return "", netip.Addr{}, netip.Addr{}, errors.New("invalid IP range end")
		}
		start = start.Unmap()
		end = end.Unmap()
		if start.BitLen() != end.BitLen() {
			return "", netip.Addr{}, netip.Addr{}, errors.New("IP range versions differ")
		}
		if start.Compare(end) > 0 {
			return "", netip.Addr{}, netip.Addr{}, errors.New("IP range start exceeds end")
		}
		return start.String() + "-" + end.String(), start, end, nil
	}

	if strings.Contains(value, "/") {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(value))
		if err != nil {
			return "", netip.Addr{}, netip.Addr{}, errors.New("invalid CIDR")
		}
		prefix = prefix.Masked()
		start := prefix.Addr().Unmap()
		end := prefixLastAddress(prefix)
		return prefix.String(), start, end, nil
	}

	address, err := netip.ParseAddr(strings.TrimSpace(value))
	if err != nil {
		return "", netip.Addr{}, netip.Addr{}, errors.New("invalid IP address")
	}
	address = address.Unmap()
	return address.String(), address, address, nil
}

func prefixLastAddress(prefix netip.Prefix) netip.Addr {
	address := prefix.Masked().Addr()
	bytes := address.AsSlice()
	bits := prefix.Bits()
	for index := range bytes {
		remaining := bits - index*8
		switch {
		case remaining >= 8:
		case remaining <= 0:
			bytes[index] = 0xff
		default:
			bytes[index] |= byte(0xff >> remaining)
		}
	}
	last, _ := netip.AddrFromSlice(bytes)
	return last.Unmap()
}

func normalizeDomain(value string) (string, error) {
	domain := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(value)), ".")
	if domain == "" || len(domain) > 253 || strings.HasPrefix(domain, "*.") {
		return "", errors.New("invalid domain")
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return "", errors.New("domain must contain a public suffix")
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", errors.New("invalid domain label")
		}
		for _, character := range label {
			if !(character >= 'a' && character <= 'z') && !(character >= '0' && character <= '9') && character != '-' {
				return "", errors.New("invalid domain character")
			}
		}
	}
	tld := labels[len(labels)-1]
	if len(tld) < 2 {
		return "", errors.New("invalid domain suffix")
	}
	for _, character := range tld {
		if character < 'a' || character > 'z' {
			return "", errors.New("invalid domain suffix")
		}
	}
	return domain, nil
}

func normalizeURL(value string) (string, error) {
	for _, character := range value {
		if unicode.IsSpace(character) || unicode.IsControl(character) {
			return "", errors.New("URL contains whitespace or control characters")
		}
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.IsAbs() == false || parsed.Host == "" {
		return "", errors.New("invalid absolute URL")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("URL scheme must be http or https")
	}
	if parsed.User != nil {
		return "", errors.New("URL credentials are forbidden")
	}
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if host == "" {
		return "", errors.New("URL host is required")
	}
	if _, err := netip.ParseAddr(host); err != nil {
		if _, err := normalizeDomain(host); err != nil {
			return "", errors.New("invalid URL host")
		}
	}
	port := parsed.Port()
	if port != "" {
		portNumber, err := strconv.Atoi(port)
		if err != nil || portNumber < 1 || portNumber > 65535 {
			return "", errors.New("invalid URL port")
		}
		parsed.Host = net.JoinHostPort(host, port)
	} else if address, err := netip.ParseAddr(host); err == nil && address.Is6() {
		parsed.Host = "[" + host + "]"
	} else {
		parsed.Host = host
	}
	return parsed.String(), nil
}

func addressRangesOverlap(left, right NormalizedTarget) bool {
	return left.start.IsValid() && left.end.IsValid() && right.start.IsValid() && right.end.IsValid() &&
		left.start.BitLen() == right.start.BitLen() && left.start.Compare(right.end) <= 0 && right.start.Compare(left.end) <= 0
}
