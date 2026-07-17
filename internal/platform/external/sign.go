// Package external 实现 ScopeSentry 与远程运维平台的对接面(计划 P0-E)。
//
// 本文件是对接**契约的代码化实现**:Federation 北向拉取的 HMAC 请求签名, 以及入站
// SSO 跳转 Ticket 的签名/验签。均为纯函数, 不依赖数据库, 便于双方对齐与单元自测;
// 运维平台侧按同一算法实现签名即可互通(运维平台尚不存在时, 可用本包函数充当 mock)。
//
// 安全基线(硬约束):
//   - 只用 HMAC-SHA256 + 共享密钥;密钥只写不回显, 经 secret 存储管理。
//   - Federation 请求签名覆盖 method/path/时间戳/nonce/body 摘要, 防篡改与重放。
//   - Ticket 含 exp+nonce, 一次性消费;签名覆盖全部声明字段。
//   - 所有比较使用常量时间比较, 防时序侧信道。
package external

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
)

// 签名/时间戳相关请求头(Federation 北向)。
const (
	HeaderKeyID     = "X-Api-Key-Id"
	HeaderTimestamp = "X-Timestamp" // Unix 秒
	HeaderNonce     = "X-Nonce"
	HeaderSignature = "X-Signature" // hex(HMAC-SHA256)
)

// TicketClaims 入站 SSO 跳转 Ticket 声明。
type TicketClaims struct {
	Sub          string `json:"sub"`                    // 运维平台侧用户标识
	Target       string `json:"target"`                 // 落地目标(如 operation-center/overview)
	DrilldownRef string `json:"drilldownRef,omitempty"` // 下钻引用, 不含明文明细
	Nonce        string `json:"nonce"`                  // 防重放一次性随机数
	KeyID        string `json:"keyId"`                  // 签发方凭证 key_id(purpose=ticket_sign)
	Iat          int64  `json:"iat"`                    // 签发时间(Unix 秒)
	Exp          int64  `json:"exp"`                    // 过期时间(Unix 秒)
}

// BodySHA256Hex 计算请求体的 SHA-256 十六进制摘要(空体为固定值)。
func BodySHA256Hex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// CanonicalFederationString 生成 Federation 请求的待签名规范字符串。
// 规范:method(大写)\npath\nts\nnonce\nsha256(body) hex。
func CanonicalFederationString(method, path, ts, nonce, bodyHashHex string) string {
	return strings.Join([]string{
		strings.ToUpper(method),
		path,
		ts,
		nonce,
		bodyHashHex,
	}, "\n")
}

// SignHMACHex 返回 hex(HMAC-SHA256(secret, msg))。
func SignHMACHex(secret, msg string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyHMACHex 常量时间校验 hex 签名。
func VerifyHMACHex(secret, msg, sigHex string) bool {
	want := SignHMACHex(secret, msg)
	return hmac.Equal([]byte(want), []byte(sigHex))
}

// SignFederationRequest 便捷:对一次 Federation 请求生成签名(供 mock/运维平台侧使用)。
func SignFederationRequest(secret, method, path, ts, nonce string, body []byte) string {
	msg := CanonicalFederationString(method, path, ts, nonce, BodySHA256Hex(body))
	return SignHMACHex(secret, msg)
}

// VerifyFederationRequest 校验 Federation 请求签名。
func VerifyFederationRequest(secret, method, path, ts, nonce, sigHex string, body []byte) bool {
	msg := CanonicalFederationString(method, path, ts, nonce, BodySHA256Hex(body))
	return VerifyHMACHex(secret, msg, sigHex)
}

// ErrTicketMalformed Ticket 格式非法。
var ErrTicketMalformed = errors.New("ticket malformed")

// ErrTicketSignature Ticket 签名校验失败。
var ErrTicketSignature = errors.New("ticket signature invalid")

// EncodeTicket 生成 Ticket 令牌:base64url(payloadJSON).hex(HMAC(payloadB64))。
// 由运维平台侧(或 mock/test)用 ticket_sign 密钥签发。
func EncodeTicket(secret string, claims TicketClaims) (string, error) {
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(payload)
	sig := SignHMACHex(secret, payloadB64)
	return payloadB64 + "." + sig, nil
}

// DecodeTicket 仅解码(不校验签名), 返回声明与两段原文。
func DecodeTicket(token string) (TicketClaims, string, string, error) {
	var claims TicketClaims
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return claims, "", "", ErrTicketMalformed
	}
	payloadB64, sigHex := parts[0], parts[1]
	raw, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return claims, "", "", ErrTicketMalformed
	}
	if err := json.Unmarshal(raw, &claims); err != nil {
		return claims, "", "", ErrTicketMalformed
	}
	return claims, payloadB64, sigHex, nil
}

// VerifyTicket 解码并用给定密钥常量时间校验签名, 返回声明。
// 注意:本函数只校验签名与格式, 不校验 exp/nonce, 由调用方(SSO consume)结合
// 时间窗与 nonce 防重放表完成完整校验。
func VerifyTicket(secret, token string) (TicketClaims, error) {
	claims, payloadB64, sigHex, err := DecodeTicket(token)
	if err != nil {
		return claims, err
	}
	if !VerifyHMACHex(secret, payloadB64, sigHex) {
		return claims, ErrTicketSignature
	}
	return claims, nil
}
