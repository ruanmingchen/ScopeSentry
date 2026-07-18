package models

import "time"

// WhitelistCategory is the product-facing purpose of one traffic whitelist.
type WhitelistCategory string

const (
	WhitelistTargetIntelligence WhitelistCategory = "TARGET_INTELLIGENCE"
	WhitelistInternalAssetIP    WhitelistCategory = "INTERNAL_ASSET_IP"
	WhitelistMonitoredIPRange   WhitelistCategory = "MONITORED_IP_RANGE"
	WhitelistCategoryUnknown    WhitelistCategory = "UNKNOWN"
)

// WhitelistDirection describes which side of an IP conversation is matched.
type WhitelistDirection string

const (
	DirectionSource      WhitelistDirection = "SOURCE"
	DirectionDestination WhitelistDirection = "DESTINATION"
	DirectionAny         WhitelistDirection = "ANY"
	DirectionUnknown     WhitelistDirection = "UNKNOWN"
)

// WhitelistTargetType avoids overloading direction or wildcard fields.
type WhitelistTargetType string

const (
	WhitelistTargetIP      WhitelistTargetType = "IP"
	WhitelistTargetDomain  WhitelistTargetType = "DOMAIN"
	WhitelistTargetURL     WhitelistTargetType = "URL"
	WhitelistTargetUnknown WhitelistTargetType = "UNKNOWN"
)

// TrafficWhitelist is the stable product view of one existing strategy_white row.
type TrafficWhitelist struct {
	ID             uint64              `json:"id"`
	Category       WhitelistCategory   `json:"category"`
	Direction      WhitelistDirection  `json:"direction"`
	TargetType     WhitelistTargetType `json:"targetType"`
	Target         string              `json:"target"`
	DomainWildcard bool                `json:"domainWildcard"`
	Remark         string              `json:"remark,omitempty"`
	CreatedBy      string              `json:"createdBy,omitempty"`
	CreatedAt      time.Time           `json:"createdAt"`
	UpdatedAt      time.Time           `json:"updatedAt"`
	Editable       bool                `json:"editable"`
	SourceEncoding string              `json:"-"`
}

// TrafficWhitelistWriteRequest is shared by create and update services. HTTP
// write routes remain unpublished until the shared LicenseGuard exists.
type TrafficWhitelistWriteRequest struct {
	ControlRequestMeta
	Category       WhitelistCategory   `json:"category" binding:"required" validate:"required"`
	Direction      WhitelistDirection  `json:"direction" binding:"required" validate:"required"`
	TargetType     WhitelistTargetType `json:"targetType" binding:"required" validate:"required"`
	Target         string              `json:"target" binding:"required" validate:"required"`
	DomainWildcard bool                `json:"domainWildcard"`
	Remark         string              `json:"remark"`
}

// WhitelistQuery is the bounded read contract for the search API.
type WhitelistQuery struct {
	Page       int                 `json:"page"`
	PageSize   int                 `json:"pageSize"`
	Keyword    string              `json:"keyword"`
	Category   WhitelistCategory   `json:"category"`
	TargetType WhitelistTargetType `json:"targetType"`
}

// TrafficWhitelistPage contains a bounded whitelist search result.
type TrafficWhitelistPage struct {
	Rows     []TrafficWhitelist `json:"rows"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
}

// TrafficWhitelistMutationResult keeps persistence acceptance separate from
// an externally confirmed engine apply result.
type TrafficWhitelistMutationResult struct {
	Record        *TrafficWhitelist `json:"record,omitempty"`
	PublishStatus ApplyStatus       `json:"publishStatus"`
	RequestID     string            `json:"requestId"`
}
