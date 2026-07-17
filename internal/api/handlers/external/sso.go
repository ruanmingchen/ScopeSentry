// Package external 实现入站 SSO 跳转消费与外部系统管理 API(计划 P0-E2/E5)。
package external

import (
	"net/http"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
	extsvc "github.com/Autumn-27/ScopeSentry/internal/platform/external"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// ssoSessionTTL 跳转换取的短时会话有效期(落地页需在此期间完成二次鉴权)。
const ssoSessionTTL = 5 * time.Minute

var registry = extsvc.NewRegistry()

type consumeRequest struct {
	Ticket string `json:"ticket"`
}

// SSOConsume 消费运维平台签发的跳转 Ticket(P0-E2)。
// 校验链:解析 → 解析 ticket_sign 凭证 → 验签 → exp → nonce 一次性消费 → 换短时会话 + 深链目标。
// 不在 URL/响应中返回任何明细;仅返回落地目标与短会话, 明细由落地页二次鉴权后查询。
func SSOConsume(c *gin.Context) {
	ticket := c.Query("ticket")
	if ticket == "" {
		var req consumeRequest
		_ = c.ShouldBindJSON(&req)
		ticket = req.Ticket
	}
	if ticket == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ticket_required"})
		return
	}

	// 1) 解析 keyId(尚未验签)。
	claims, _, _, err := extsvc.DecodeTicket(ticket)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ticket_malformed"})
		return
	}

	// 2) 解析签发方 ticket_sign 凭证密钥。
	cred, err := registry.Resolve(c.Request.Context(), claims.KeyID, extsvc.PurposeTicketSign)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_issuer"})
		return
	}

	// 3) 验签。
	if _, err := extsvc.VerifyTicket(cred.Secret, ticket); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ticket_signature_invalid"})
		return
	}

	// 4) 过期校验。
	now := time.Now()
	if claims.Exp <= 0 || now.After(time.Unix(claims.Exp, 0)) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ticket_expired"})
		return
	}

	// 5) nonce 一次性消费(防重放)。
	if claims.Nonce == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ticket_nonce_required"})
		return
	}
	if err := registry.ConsumeTicketNonce(c.Request.Context(), claims.Nonce, time.Unix(claims.Exp, 0)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ticket_replayed"})
		return
	}
	registry.MarkUsed(c.Request.Context(), claims.KeyID)

	// 6) 换取短时会话(落地页需二次鉴权)。
	session, err := issueShortSession(claims.Sub)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "session_issue_failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sessionToken": session,
		"target":       claims.Target,
		"drilldownRef": claims.DrilldownRef,
		"expiresIn":    int(ssoSessionTTL.Seconds()),
		"sub":          claims.Sub,
	})
}

func issueShortSession(sub string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":    sub,
		"source": "external_sso",
		"iat":    now.Unix(),
		"exp":    now.Add(ssoSessionTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.GlobalConfig.JWT.Secret))
}
