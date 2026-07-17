package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"time"

	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/platform/external"
	"github.com/gin-gonic/gin"
)

type fakeResolver struct {
	keyID  string
	secret string
	scope  []string
}

func (f *fakeResolver) Resolve(_ context.Context, keyID, wantPurpose string) (*external.ResolvedCredential, error) {
	if keyID != f.keyID || wantPurpose != external.PurposeFederation {
		return nil, external.ErrCredentialNotFound
	}
	return &external.ResolvedCredential{KeyID: keyID, SystemID: 1, Purpose: wantPurpose, Secret: f.secret, Scope: f.scope}, nil
}

func (f *fakeResolver) MarkUsed(_ context.Context, _ string) {}

func newFederationEngine(r FederationResolver) *gin.Engine {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	g := e.Group("/federation/v1")
	g.Use(FederationHMACMiddleware(r))
	g.GET("/overview", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	return e
}

func signedRequest(t *testing.T, secret, keyID, path, nonce string, ts int64) *http.Request {
	t.Helper()
	tsStr := strconv.FormatInt(ts, 10)
	sig := external.SignFederationRequest(secret, "GET", path, tsStr, nonce, nil)
	req := httptest.NewRequest("GET", path, nil)
	req.RemoteAddr = "127.0.0.1:5555" // 回环放行 TLS 检查
	req.Header.Set(external.HeaderKeyID, keyID)
	req.Header.Set(external.HeaderTimestamp, tsStr)
	req.Header.Set(external.HeaderNonce, nonce)
	req.Header.Set(external.HeaderSignature, sig)
	return req
}

func TestFederationMiddlewareValid(t *testing.T) {
	r := &fakeResolver{keyID: "extk_test", secret: "s3cr3t", scope: []string{"asm"}}
	e := newFederationEngine(r)

	w := httptest.NewRecorder()
	e.ServeHTTP(w, signedRequest(t, r.secret, r.keyID, "/federation/v1/overview", "n-valid", time.Now().Unix()))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestFederationMiddlewareMissingHeaders(t *testing.T) {
	r := &fakeResolver{keyID: "extk_test", secret: "s3cr3t"}
	e := newFederationEngine(r)

	req := httptest.NewRequest("GET", "/federation/v1/overview", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestFederationMiddlewareBadSignature(t *testing.T) {
	r := &fakeResolver{keyID: "extk_test", secret: "s3cr3t"}
	e := newFederationEngine(r)

	req := signedRequest(t, "wrong-secret", r.keyID, "/federation/v1/overview", "n-bad", time.Now().Unix())
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestFederationMiddlewareReplay(t *testing.T) {
	r := &fakeResolver{keyID: "extk_test", secret: "s3cr3t"}
	e := newFederationEngine(r)

	req1 := signedRequest(t, r.secret, r.keyID, "/federation/v1/overview", "n-replay", time.Now().Unix())
	w1 := httptest.NewRecorder()
	e.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("first request expected 200, got %d", w1.Code)
	}
	// 同 nonce 重放。
	req2 := signedRequest(t, r.secret, r.keyID, "/federation/v1/overview", "n-replay", time.Now().Unix())
	w2 := httptest.NewRecorder()
	e.ServeHTTP(w2, req2)
	if w2.Code != http.StatusUnauthorized {
		t.Fatalf("replayed nonce expected 401, got %d", w2.Code)
	}
}

func TestFederationMiddlewareExpiredTimestamp(t *testing.T) {
	r := &fakeResolver{keyID: "extk_test", secret: "s3cr3t"}
	e := newFederationEngine(r)

	old := time.Now().Add(-10 * time.Minute).Unix()
	req := signedRequest(t, r.secret, r.keyID, "/federation/v1/overview", "n-old", old)
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expired ts expected 401, got %d", w.Code)
	}
}
