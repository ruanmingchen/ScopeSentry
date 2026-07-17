package middleware

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/logger"
	"github.com/Autumn-27/ScopeSentry/internal/platform/external"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// federationSkewWindow 允许的时间戳偏移窗口(签名有效期);同时用作 nonce 缓存 TTL。
const federationSkewWindow = 5 * time.Minute

// FederationResolver 联邦凭证解析(便于测试注入;默认由 external.Registry 实现)。
type FederationResolver interface {
	Resolve(ctx context.Context, keyID, wantPurpose string) (*external.ResolvedCredential, error)
	MarkUsed(ctx context.Context, keyID string)
}

// nonceCache 进程内一次性 nonce 缓存(单机 appliance 形态足够;多实例时应换共享存储)。
type nonceCache struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func newNonceCache() *nonceCache { return &nonceCache{seen: make(map[string]time.Time)} }

// checkAndStore 若 nonce 未见过则记录并返回 true;已见过(重放)返回 false。
func (n *nonceCache) checkAndStore(nonce string, now time.Time) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	// 顺带清理过期项。
	for k, t := range n.seen {
		if now.Sub(t) > federationSkewWindow {
			delete(n.seen, k)
		}
	}
	if _, ok := n.seen[nonce]; ok {
		return false
	}
	n.seen[nonce] = now
	return true
}

var globalFederationNonces = newNonceCache()

// FederationHMACMiddleware 校验北向 Federation 请求的 HMAC 签名(P0-E3)。
// 头:X-Api-Key-Id / X-Timestamp / X-Nonce / X-Signature。
// 校验链:TLS(生产)→ 头完整 → 时间窗 → nonce 防重放 → 解析凭证(purpose=federation)→ 验签。
// 通过后将 systemId/keyId/scope 写入上下文供只读服务做权限过滤。
func FederationHMACMiddleware(resolver FederationResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isSecureRequest(c.Request) {
			federationAbort(c, http.StatusForbidden, "tls_required")
			return
		}

		keyID := c.GetHeader(external.HeaderKeyID)
		ts := c.GetHeader(external.HeaderTimestamp)
		nonce := c.GetHeader(external.HeaderNonce)
		sig := c.GetHeader(external.HeaderSignature)
		if keyID == "" || ts == "" || nonce == "" || sig == "" {
			federationAbort(c, http.StatusUnauthorized, "missing_signature_headers")
			return
		}

		// 时间窗校验。
		tsInt, err := strconv.ParseInt(ts, 10, 64)
		if err != nil {
			federationAbort(c, http.StatusUnauthorized, "bad_timestamp")
			return
		}
		now := time.Now()
		if d := now.Sub(time.Unix(tsInt, 0)); d > federationSkewWindow || d < -federationSkewWindow {
			federationAbort(c, http.StatusUnauthorized, "timestamp_out_of_window")
			return
		}

		// nonce 防重放。
		if !globalFederationNonces.checkAndStore(nonce, now) {
			federationAbort(c, http.StatusUnauthorized, "nonce_replayed")
			return
		}

		// 读取并复原 body(供验签与下游 handler 共用)。
		var body []byte
		if c.Request.Body != nil {
			body, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewReader(body))
		}

		cred, err := resolver.Resolve(c.Request.Context(), keyID, external.PurposeFederation)
		if err != nil {
			logger.Warn("federation resolve failed", zap.String("keyId", keyID), zap.Error(err))
			federationAbort(c, http.StatusUnauthorized, "invalid_credential")
			return
		}

		if !external.VerifyFederationRequest(cred.Secret, c.Request.Method, c.Request.URL.Path, ts, nonce, sig, body) {
			federationAbort(c, http.StatusUnauthorized, "signature_mismatch")
			return
		}

		resolver.MarkUsed(c.Request.Context(), keyID)
		c.Set("federationSystemID", cred.SystemID)
		c.Set("federationKeyID", cred.KeyID)
		c.Set("federationScope", cred.Scope)
		c.Next()
	}
}

// isSecureRequest 生产环境要求 TLS;回环地址(本机联调)放行。
func isSecureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if r.Header.Get("X-Forwarded-Proto") == "https" {
		return true
	}
	host := r.RemoteAddr
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		host = h
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func federationAbort(c *gin.Context, status int, code string) {
	c.AbortWithStatusJSON(status, gin.H{"error": code})
}
