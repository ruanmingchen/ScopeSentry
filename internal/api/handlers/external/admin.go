package external

import (
	"strconv"

	"github.com/Autumn-27/ScopeSentry/internal/api/response"
	"github.com/gin-gonic/gin"
)

type registerSystemRequest struct {
	Name         string   `json:"name" binding:"required"`
	Kind         string   `json:"kind" binding:"required"` // ops_portal / other
	AllowedScope []string `json:"allowedScope"`
}

// RegisterSystem 注册被纳管的外部系统(P0-E5)。
func RegisterSystem(c *gin.Context) {
	var req registerSystemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "api.bad_request", err)
		return
	}
	id, err := registry.RegisterSystem(c.Request.Context(), req.Name, req.Kind, req.AllowedScope)
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	response.Success(c, gin.H{"id": id}, "api.success")
}

// ListSystems 列出外部系统。
func ListSystems(c *gin.Context) {
	list, err := registry.ListSystems(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	response.Success(c, gin.H{"list": list}, "")
}

type issueCredentialRequest struct {
	SystemID int64    `json:"systemId" binding:"required"`
	Purpose  string   `json:"purpose" binding:"required"` // federation / ticket_sign
	Scope    []string `json:"scope"`
}

// IssueCredential 为外部系统签发凭证。明文 secret 仅在响应中返回一次, 之后不可回显。
func IssueCredential(c *gin.Context) {
	var req issueCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "api.bad_request", err)
		return
	}
	keyID, secret, err := registry.IssueCredential(c.Request.Context(), req.SystemID, req.Purpose, req.Scope)
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	// 明文 secret 仅此一次返回, 用于交付运维平台;系统内不再保存明文。
	response.Success(c, gin.H{
		"keyId":   keyID,
		"secret":  secret,
		"purpose": req.Purpose,
		"notice":  "secret is shown only once and cannot be retrieved later",
	}, "api.success")
}

type rotateCredentialRequest struct {
	KeyID string `json:"keyId" binding:"required"`
}

// RotateCredential 轮换凭证密钥。新明文 secret 仅返回一次。
func RotateCredential(c *gin.Context) {
	var req rotateCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "api.bad_request", err)
		return
	}
	secret, err := registry.RotateCredential(c.Request.Context(), req.KeyID)
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	response.Success(c, gin.H{
		"keyId":  req.KeyID,
		"secret": secret,
		"notice": "secret is shown only once and cannot be retrieved later",
	}, "api.success")
}

// ListCredentials 列出某外部系统的凭证(元数据, 不含明文)。
func ListCredentials(c *gin.Context) {
	systemID, err := strconv.ParseInt(c.Query("systemId"), 10, 64)
	if err != nil {
		response.BadRequest(c, "api.bad_request", err)
		return
	}
	list, err := registry.ListCredentials(c.Request.Context(), systemID)
	if err != nil {
		response.InternalServerError(c, "api.error", err)
		return
	}
	response.Success(c, gin.H{"list": list}, "")
}
