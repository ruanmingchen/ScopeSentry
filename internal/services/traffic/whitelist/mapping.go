package whitelist

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
)

var ErrInvalidMapping = errors.New("invalid traffic whitelist mapping")

// SourceRecord mirrors only the existing strategy_white columns used by this
// feature. It is deliberately not serialized by handlers.
type SourceRecord struct {
	ID            uint64
	Value         string
	UserName      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Remark        string
	ThreatType    string
	ThreatTypeSub string
	WhiteType     int
}

// ToRecord maps an explicit product request onto the verified legacy encoding.
func ToRecord(request models.TrafficWhitelistWriteRequest) (SourceRecord, error) {
	record := SourceRecord{
		Value:     request.Target,
		Remark:    request.Remark,
		WhiteType: categoryCode(request.Category),
	}
	if record.WhiteType == 0 {
		return SourceRecord{}, fmt.Errorf("%w: unknown category %q", ErrInvalidMapping, request.Category)
	}

	switch request.TargetType {
	case models.WhitelistTargetIP:
		record.ThreatType = "ip"
		switch request.Direction {
		case models.DirectionSource:
			record.ThreatTypeSub = "src"
		case models.DirectionDestination:
			record.ThreatTypeSub = "dst"
		case models.DirectionAny:
			record.ThreatTypeSub = "both"
		default:
			return SourceRecord{}, fmt.Errorf("%w: unknown IP direction %q", ErrInvalidMapping, request.Direction)
		}
		if request.DomainWildcard {
			return SourceRecord{}, fmt.Errorf("%w: wildcard applies only to domains", ErrInvalidMapping)
		}
	case models.WhitelistTargetDomain:
		record.ThreatType = "domain"
		record.ThreatTypeSub = "no"
		if request.DomainWildcard {
			record.ThreatTypeSub = "yes"
			if !strings.HasPrefix(record.Value, "*.") {
				record.Value = "*." + record.Value
			}
		}
		if request.Direction != models.DirectionAny {
			return SourceRecord{}, fmt.Errorf("%w: domains require ANY direction", ErrInvalidMapping)
		}
	case models.WhitelistTargetURL:
		record.ThreatType = "url"
		if request.Direction != models.DirectionAny || request.DomainWildcard {
			return SourceRecord{}, fmt.Errorf("%w: URLs require ANY direction without wildcard", ErrInvalidMapping)
		}
	default:
		return SourceRecord{}, fmt.Errorf("%w: unknown target type %q", ErrInvalidMapping, request.TargetType)
	}

	if !allowedCombination(request.Category, request.TargetType, request.Direction) {
		return SourceRecord{}, fmt.Errorf("%w: category, target type, and direction are incompatible", ErrInvalidMapping)
	}
	return record, nil
}

// ToModel maps known legacy encodings to the public contract. Unknown or
// inconsistent source rows remain visible but cannot be edited.
func ToModel(record SourceRecord) models.TrafficWhitelist {
	model := models.TrafficWhitelist{
		ID:             record.ID,
		Category:       models.WhitelistCategoryUnknown,
		Direction:      models.DirectionUnknown,
		TargetType:     models.WhitelistTargetUnknown,
		Target:         record.Value,
		Remark:         record.Remark,
		CreatedBy:      record.UserName,
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
		SourceEncoding: sourceEncoding(record),
	}

	switch {
	case record.WhiteType == 1 && record.ThreatType == "ip" && record.ThreatTypeSub == "dst":
		model.Category = models.WhitelistTargetIntelligence
		model.Direction = models.DirectionDestination
		model.TargetType = models.WhitelistTargetIP
	case record.WhiteType == 1 && record.ThreatType == "domain" && (record.ThreatTypeSub == "yes" || record.ThreatTypeSub == "no"):
		model.Category = models.WhitelistTargetIntelligence
		model.Direction = models.DirectionAny
		model.TargetType = models.WhitelistTargetDomain
		model.DomainWildcard = record.ThreatTypeSub == "yes"
		if model.DomainWildcard {
			model.Target = strings.TrimPrefix(model.Target, "*.")
		}
	case record.WhiteType == 1 && record.ThreatType == "url" && record.ThreatTypeSub == "":
		model.Category = models.WhitelistTargetIntelligence
		model.Direction = models.DirectionAny
		model.TargetType = models.WhitelistTargetURL
	case record.WhiteType == 2 && record.ThreatType == "ip" && record.ThreatTypeSub == "src":
		model.Category = models.WhitelistInternalAssetIP
		model.Direction = models.DirectionSource
		model.TargetType = models.WhitelistTargetIP
	case record.WhiteType == 3 && record.ThreatType == "ip" && record.ThreatTypeSub == "both":
		model.Category = models.WhitelistMonitoredIPRange
		model.Direction = models.DirectionAny
		model.TargetType = models.WhitelistTargetIP
	default:
		return model
	}
	model.Editable = true
	return model
}

func categoryCode(category models.WhitelistCategory) int {
	switch category {
	case models.WhitelistTargetIntelligence:
		return 1
	case models.WhitelistInternalAssetIP:
		return 2
	case models.WhitelistMonitoredIPRange:
		return 3
	default:
		return 0
	}
}

func allowedCombination(category models.WhitelistCategory, targetType models.WhitelistTargetType, direction models.WhitelistDirection) bool {
	switch category {
	case models.WhitelistTargetIntelligence:
		return (targetType == models.WhitelistTargetIP && direction == models.DirectionDestination) ||
			((targetType == models.WhitelistTargetDomain || targetType == models.WhitelistTargetURL) && direction == models.DirectionAny)
	case models.WhitelistInternalAssetIP:
		return targetType == models.WhitelistTargetIP && direction == models.DirectionSource
	case models.WhitelistMonitoredIPRange:
		return targetType == models.WhitelistTargetIP && direction == models.DirectionAny
	default:
		return false
	}
}

func sourceEncoding(record SourceRecord) string {
	return fmt.Sprintf("whiteType=%d;threatType=%s;threatTypeSub=%s", record.WhiteType, record.ThreatType, record.ThreatTypeSub)
}
