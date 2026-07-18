package models

import (
	"errors"
	"time"
)

// ApplyStatus separates request acceptance from an externally confirmed apply result.
type ApplyStatus string

const (
	ApplySubmitted ApplyStatus = "SUBMITTED"
	ApplyApplied   ApplyStatus = "APPLIED"
	ApplyFailed    ApplyStatus = "FAILED"
	ApplyUnknown   ApplyStatus = "UNKNOWN"
)

// Successful reports whether the external engine explicitly confirmed application.
func (status ApplyStatus) Successful() bool {
	return status == ApplyApplied
}

// ControlRequestMeta is required on every state-changing traffic request.
type ControlRequestMeta struct {
	RequestID      string `json:"requestId" binding:"required" validate:"required"`
	IdempotencyKey string `json:"idempotencyKey" binding:"required" validate:"required"`
}

// ControlResult exposes desired and externally observed state independently.
type ControlResult struct {
	RequestID     string      `json:"requestId"`
	ActionDigest  string      `json:"-"`
	DesiredStatus string      `json:"desiredStatus"`
	AppliedStatus string      `json:"appliedStatus"`
	ApplyStatus   ApplyStatus `json:"applyStatus"`
	Message       string      `json:"message,omitempty"`
}

// ErrIdempotencyConflict indicates that one key was reused for a different action.
var ErrIdempotencyConflict = errors.New("idempotency key already used for a different action")

// ReplayControlResult returns the original result only when the action digest is identical.
func ReplayControlResult(existing ControlResult, actionDigest string) (ControlResult, error) {
	if existing.ActionDigest != actionDigest {
		return ControlResult{}, ErrIdempotencyConflict
	}
	return existing, nil
}

// TrafficStatusUpdateRequest changes a single boolean control.
type TrafficStatusUpdateRequest struct {
	ControlRequestMeta
	Enabled bool `json:"enabled"`
}

// TrafficProtocol describes a configured traffic collection protocol.
type TrafficProtocol struct {
	ID          uint64 `json:"id"`
	Index       int    `json:"index"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Layer       string `json:"layer,omitempty"`
	Description string `json:"description,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// TrafficEngine describes a detection or response engine binding.
type TrafficEngine struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	Description    string `json:"description,omitempty"`
	BindingSource  string `json:"bindingSource"`
	BindingKey     string `json:"bindingKey"`
	SyncInfoType   string `json:"syncInfoType,omitempty"`
	Enabled        bool   `json:"enabled"`
	Writable       bool   `json:"writable"`
	ReadOnlyReason string `json:"readOnlyReason,omitempty"`
}

// TrafficRuleSearchRequest is the public Suricata rule search contract.
type TrafficRuleSearchRequest struct {
	Page      int    `json:"page"`
	PageSize  int    `json:"pageSize"`
	Keyword   string `json:"keyword"`
	Category  string `json:"category"`
	RiskLevel string `json:"riskLevel"`
	Enabled   *bool  `json:"enabled"`
}

// TrafficRule is a stable product view of api_suricata_rule.
type TrafficRule struct {
	ID        uint64 `json:"id"`
	SID       uint64 `json:"sid"`
	GID       uint64 `json:"gid"`
	Source    string `json:"source,omitempty"`
	Detail    string `json:"detail"`
	Name      string `json:"name"`
	Category  string `json:"category,omitempty"`
	RiskLevel string `json:"riskLevel,omitempty"`
	Enabled   bool   `json:"enabled"`
	HitCount  int64  `json:"hitCount"`
}

// TrafficRulePage contains a bounded rule search result.
type TrafficRulePage struct {
	Rows     []TrafficRule `json:"rows"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}

// TrafficRuleImportRequest imports a rule package already stored under a controlled path.
type TrafficRuleImportRequest struct {
	ControlRequestMeta
	RelativePath string `json:"relativePath" binding:"required" validate:"required"`
	SHA256       string `json:"sha256" binding:"required" validate:"required"`
}

// TrafficKnowledgePackage describes an existing ruleupdate row.
type TrafficKnowledgePackage struct {
	ID           uint64    `json:"id"`
	Filename     string    `json:"filename"`
	Type         int       `json:"type"`
	TypeLabel    string    `json:"typeLabel"`
	Enabled      bool      `json:"enabled"`
	RuleCount    int       `json:"ruleCount"`
	Status       string    `json:"status"`
	UpdatedAt    time.Time `json:"updatedAt"`
	UserName     string    `json:"userName,omitempty"`
	Description  string    `json:"description,omitempty"`
	Writable     bool      `json:"writable"`
	RelativePath string    `json:"relativePath,omitempty"`
}

// TrafficKnowledgeUploadRequest carries package metadata supplied alongside multipart content.
type TrafficKnowledgeUploadRequest struct {
	ControlRequestMeta
	Type        int    `json:"type" binding:"required" validate:"required"`
	Description string `json:"description"`
}

// TrafficKnowledgeImportResult reports a bounded file or row import.
type TrafficKnowledgeImportResult struct {
	ControlResult
	Filename     string `json:"filename,omitempty"`
	SHA256       string `json:"sha256,omitempty"`
	Size         int64  `json:"size,omitempty"`
	ImportedRows int64  `json:"importedRows,omitempty"`
}

// TrafficTempRule is a product view of one temp_rule row.
type TrafficTempRule struct {
	ID        uint64    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Enabled   bool      `json:"enabled"`
	Deleted   bool      `json:"deleted"`
	Info      string    `json:"info"`
	Protocol  string    `json:"protocol"`
	Port      string    `json:"port,omitempty"`
	Remark    string    `json:"remark,omitempty"`
	ShowType  string    `json:"showType,omitempty"`
}

// TrafficTempRuleCreateRequest creates one temporary rule.
type TrafficTempRuleCreateRequest struct {
	ControlRequestMeta
	Info     string `json:"info" binding:"required" validate:"required"`
	Protocol string `json:"protocol" binding:"required" validate:"required"`
	Port     string `json:"port"`
	Remark   string `json:"remark"`
}
