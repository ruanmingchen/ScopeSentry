package whitelist

import (
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

func TestMappingProductModelToSourceRecord(t *testing.T) {
	tests := []struct {
		name       string
		request    models.TrafficWhitelistWriteRequest
		whiteType  int
		threatType string
		subType    string
	}{
		{
			name: "destination threat intelligence IP",
			request: models.TrafficWhitelistWriteRequest{
				Category:   models.WhitelistTargetIntelligence,
				Direction:  models.DirectionDestination,
				TargetType: models.WhitelistTargetIP,
				Target:     "192.0.2.10",
			},
			whiteType: 1, threatType: "ip", subType: "dst",
		},
		{
			name: "source internal asset IP",
			request: models.TrafficWhitelistWriteRequest{
				Category:   models.WhitelistInternalAssetIP,
				Direction:  models.DirectionSource,
				TargetType: models.WhitelistTargetIP,
				Target:     "10.0.0.1",
			},
			whiteType: 2, threatType: "ip", subType: "src",
		},
		{
			name: "any-direction monitored IP range",
			request: models.TrafficWhitelistWriteRequest{
				Category:   models.WhitelistMonitoredIPRange,
				Direction:  models.DirectionAny,
				TargetType: models.WhitelistTargetIP,
				Target:     "10.0.0.0/24",
			},
			whiteType: 3, threatType: "ip", subType: "both",
		},
		{
			name: "exact domain uses explicit wildcard false",
			request: models.TrafficWhitelistWriteRequest{
				Category:       models.WhitelistTargetIntelligence,
				Direction:      models.DirectionAny,
				TargetType:     models.WhitelistTargetDomain,
				Target:         "example.com",
				DomainWildcard: false,
			},
			whiteType: 1, threatType: "domain", subType: "no",
		},
		{
			name: "wildcard domain uses explicit wildcard true",
			request: models.TrafficWhitelistWriteRequest{
				Category:       models.WhitelistTargetIntelligence,
				Direction:      models.DirectionAny,
				TargetType:     models.WhitelistTargetDomain,
				Target:         "example.com",
				DomainWildcard: true,
			},
			whiteType: 1, threatType: "domain", subType: "yes",
		},
		{
			name: "URL has no overloaded subtype",
			request: models.TrafficWhitelistWriteRequest{
				Category:   models.WhitelistTargetIntelligence,
				Direction:  models.DirectionAny,
				TargetType: models.WhitelistTargetURL,
				Target:     "https://example.com/path",
			},
			whiteType: 1, threatType: "url", subType: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			record, err := ToRecord(test.request)
			if err != nil {
				t.Fatalf("ToRecord() error = %v", err)
			}
			if record.WhiteType != test.whiteType || record.ThreatType != test.threatType || record.ThreatTypeSub != test.subType {
				t.Fatalf("ToRecord() = %#v", record)
			}
		})
	}
}

func TestMappingRejectsIllegalProductCombinations(t *testing.T) {
	tests := []models.TrafficWhitelistWriteRequest{
		{Category: models.WhitelistInternalAssetIP, Direction: models.DirectionDestination, TargetType: models.WhitelistTargetIP, Target: "10.0.0.1"},
		{Category: models.WhitelistMonitoredIPRange, Direction: models.DirectionAny, TargetType: models.WhitelistTargetDomain, Target: "example.com"},
		{Category: models.WhitelistTargetIntelligence, Direction: models.DirectionSource, TargetType: models.WhitelistTargetIP, Target: "192.0.2.1"},
		{Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny, TargetType: models.WhitelistTargetURL, Target: "https://example.com", DomainWildcard: true},
	}

	for _, request := range tests {
		if _, err := ToRecord(request); err == nil {
			t.Fatalf("ToRecord(%#v) expected error", request)
		}
	}
}

func TestMappingSourceRecordToProductModel(t *testing.T) {
	record := SourceRecord{
		ID:            42,
		Value:         "*.example.com",
		ThreatType:    "domain",
		ThreatTypeSub: "yes",
		WhiteType:     1,
	}

	model := ToModel(record)
	if model.ID != 42 || model.Category != models.WhitelistTargetIntelligence ||
		model.Direction != models.DirectionAny || model.TargetType != models.WhitelistTargetDomain ||
		model.Target != "example.com" || !model.DomainWildcard || !model.Editable {
		t.Fatalf("ToModel() = %#v", model)
	}
}

func TestMappingWildcardDomainAddsLegacyValuePrefix(t *testing.T) {
	record, err := ToRecord(models.TrafficWhitelistWriteRequest{
		Category: models.WhitelistTargetIntelligence, Direction: models.DirectionAny,
		TargetType: models.WhitelistTargetDomain, Target: "example.com", DomainWildcard: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if record.Value != "*.example.com" || record.ThreatTypeSub != "yes" {
		t.Fatalf("record = %#v", record)
	}
}

func TestMappingUnknownSourceEncodingIsPreservedAndNotEditable(t *testing.T) {
	record := SourceRecord{
		ID:            99,
		Value:         "legacy-value",
		ThreatType:    "legacy",
		ThreatTypeSub: "odd",
		WhiteType:     9,
	}

	model := ToModel(record)
	if model.Category != models.WhitelistCategoryUnknown || model.Direction != models.DirectionUnknown || model.Editable {
		t.Fatalf("ToModel() = %#v", model)
	}
	if model.SourceEncoding != "whiteType=9;threatType=legacy;threatTypeSub=odd" {
		t.Fatalf("SourceEncoding = %q", model.SourceEncoding)
	}
}
