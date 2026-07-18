package whitelist

import (
	"errors"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func TestValidateNormalizesSupportedTargets(t *testing.T) {
	tests := []struct {
		name       string
		request    models.TrafficWhitelistWriteRequest
		wantTarget string
	}{
		{name: "IPv4", request: ipRequest(" 192.0.2.1 "), wantTarget: "192.0.2.1"},
		{name: "IPv6", request: ipRequest("2001:0db8::1"), wantTarget: "2001:db8::1"},
		{name: "CIDR masks host bits", request: ipRequest("192.0.2.99/24"), wantTarget: "192.0.2.0/24"},
		{name: "IP range", request: ipRequest("192.0.2.1 - 192.0.2.10"), wantTarget: "192.0.2.1-192.0.2.10"},
		{
			name: "domain lowercase and trailing dot",
			request: models.TrafficWhitelistWriteRequest{
				Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny,
				TargetType: models.WhitelistTargetDomain, Target: " Example.COM. ", DomainWildcard: true,
			},
			wantTarget: "example.com",
		},
		{
			name: "URL scheme and host normalization",
			request: models.TrafficWhitelistWriteRequest{
				Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny,
				TargetType: models.WhitelistTargetURL, Target: "HTTPS://Example.COM./a?q=1",
			},
			wantTarget: "https://example.com/a?q=1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			normalized, _, err := ValidateWriteRequest(test.request)
			if err != nil {
				t.Fatalf("ValidateWriteRequest() error = %v", err)
			}
			if normalized.Target != test.wantTarget {
				t.Fatalf("Target = %q, want %q", normalized.Target, test.wantTarget)
			}
		})
	}
}

func TestValidateRejectsInvalidTargets(t *testing.T) {
	tests := []models.TrafficWhitelistWriteRequest{
		ipRequest(""),
		ipRequest("192.168.1"),
		ipRequest("192.0.2.10-192.0.2.1"),
		ipRequest("192.0.2.1-2001:db8::1"),
		ipRequest("192.0.2.1/33"),
		{Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny, TargetType: models.WhitelistTargetDomain, Target: "*.example.com", DomainWildcard: true},
		{Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny, TargetType: models.WhitelistTargetDomain, Target: "bad_domain"},
		{Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny, TargetType: models.WhitelistTargetURL, Target: "ftp://example.com/a"},
		{Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny, TargetType: models.WhitelistTargetURL, Target: "https://user:pass@example.com/a"},
		{Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny, TargetType: models.WhitelistTargetURL, Target: "https://example.com/a b"},
	}

	for _, request := range tests {
		if _, _, err := ValidateWriteRequest(request); !errors.Is(err, ErrInvalidWhitelist) {
			t.Fatalf("ValidateWriteRequest(%q) error = %v, want ErrInvalidWhitelist", request.Target, err)
		}
	}
}

func TestValidateRejectsDuplicateAndIPOverlap(t *testing.T) {
	candidateRequest := ipRequest("192.0.2.64/26")
	_, candidate, err := ValidateWriteRequest(candidateRequest)
	if err != nil {
		t.Fatal(err)
	}

	existing := []models.TrafficWhitelist{
		{ID: 1, Category: models.WhitelistTargetIntelligence, Direction: models.DirectionDestination, TargetType: models.WhitelistTargetIP, Target: "192.0.2.64/26"},
	}
	if err := ValidateNoOverlap(candidate, existing, nil); !errors.Is(err, ErrDuplicateWhitelist) {
		t.Fatalf("duplicate error = %v", err)
	}

	existing[0].Target = "192.0.2.0/24"
	if err := ValidateNoOverlap(candidate, existing, nil); !errors.Is(err, ErrWhitelistOverlap) {
		t.Fatalf("overlap error = %v", err)
	}
}

func TestValidateOverlapExcludesEditedRecord(t *testing.T) {
	_, candidate, err := ValidateWriteRequest(ipRequest("192.0.2.64/26"))
	if err != nil {
		t.Fatal(err)
	}
	excludeID := uint64(7)
	existing := []models.TrafficWhitelist{
		{ID: 7, Category: models.WhitelistTargetIntelligence, Direction: models.DirectionDestination, TargetType: models.WhitelistTargetIP, Target: "192.0.2.0/24"},
		{ID: 8, Category: models.WhitelistInternalAssetIP, Direction: models.DirectionSource, TargetType: models.WhitelistTargetIP, Target: "192.0.2.0/24"},
	}

	if err := ValidateNoOverlap(candidate, existing, &excludeID); err != nil {
		t.Fatalf("ValidateNoOverlap() error = %v", err)
	}
}

func TestValidateDuplicateDomainRespectsWildcardFlag(t *testing.T) {
	request := models.TrafficWhitelistWriteRequest{
		Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny,
		TargetType: models.WhitelistTargetDomain, Target: "Example.COM.", DomainWildcard: true,
	}
	_, candidate, err := ValidateWriteRequest(request)
	if err != nil {
		t.Fatal(err)
	}

	existing := []models.TrafficWhitelist{{
		ID: 3, Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny,
		TargetType: models.WhitelistTargetDomain, Target: "example.com", DomainWildcard: true,
	}}
	if err := ValidateNoOverlap(candidate, existing, nil); !errors.Is(err, ErrDuplicateWhitelist) {
		t.Fatalf("duplicate error = %v", err)
	}

	existing[0].DomainWildcard = false
	if err := ValidateNoOverlap(candidate, existing, nil); err != nil {
		t.Fatalf("exact and wildcard entries should remain distinct: %v", err)
	}
}

func ipRequest(target string) models.TrafficWhitelistWriteRequest {
	return models.TrafficWhitelistWriteRequest{
		Category: models.WhitelistTargetIntelligence, Direction: models.DirectionDestination,
		TargetType: models.WhitelistTargetIP, Target: target,
	}
}
