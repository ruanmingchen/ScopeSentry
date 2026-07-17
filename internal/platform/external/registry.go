package external

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/platform/db/ob"
	"github.com/Autumn-27/ScopeSentry/internal/platform/secret"
	"github.com/Autumn-27/ScopeSentry/internal/utils/random"
)

// Connector 凭证用途(D04 凭证分离):federation 只读拉取 / ticket_sign 跳转签名。
const (
	PurposeFederation = "federation"
	PurposeTicketSign = "ticket_sign"
)

const (
	keyIDPrefix  = "extk_"
	secretLength = 48
)

// 错误定义。
var (
	ErrSystemNotFound     = errors.New("external system not found")
	ErrCredentialNotFound = errors.New("external credential not found")
	ErrCredentialDisabled = errors.New("external credential disabled")
	ErrPurposeMismatch    = errors.New("credential purpose mismatch")
	ErrNonceReplayed      = errors.New("ticket nonce replayed")
	ErrInvalidPurpose     = errors.New("invalid credential purpose")
)

// System 被纳管的外部系统(如运维平台)。
type System struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Kind         string    `json:"kind"`
	Status       int8      `json:"status"`
	AllowedScope []string  `json:"allowedScope"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Credential 外部凭证元数据(不含明文 secret)。
type Credential struct {
	KeyID      string     `json:"keyId"`
	SystemID   int64      `json:"systemId"`
	Purpose    string     `json:"purpose"`
	Scope      []string   `json:"scope"`
	RotatedAt  *time.Time `json:"rotatedAt,omitempty"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// ResolvedCredential 供中间件/验签使用的解析结果(含明文 secret, 仅进程内使用)。
type ResolvedCredential struct {
	KeyID    string
	SystemID int64
	Purpose  string
	Secret   string
	Scope    []string // 凭证 scope 与系统 allowed_scope 的交集
}

// Registry 外部系统与凭证注册表(P0-E5)。
type Registry interface {
	RegisterSystem(ctx context.Context, name, kind string, allowedScope []string) (int64, error)
	ListSystems(ctx context.Context) ([]System, error)
	IssueCredential(ctx context.Context, systemID int64, purpose string, scope []string) (keyID, plaintextSecret string, err error)
	RotateCredential(ctx context.Context, keyID string) (plaintextSecret string, err error)
	ListCredentials(ctx context.Context, systemID int64) ([]Credential, error)

	// Resolve* 供入站请求解析(含明文 secret, 不回显给外部)。
	Resolve(ctx context.Context, keyID, wantPurpose string) (*ResolvedCredential, error)
	MarkUsed(ctx context.Context, keyID string)

	// ConsumeTicketNonce 一次性消费跳转 nonce, 重复消费返回 ErrNonceReplayed。
	ConsumeTicketNonce(ctx context.Context, nonce string, exp time.Time) error
}

type registry struct {
	secrets secret.Store
}

// NewRegistry 创建外部系统注册表。
func NewRegistry() Registry {
	return &registry{secrets: secret.NewStore()}
}

func (r *registry) RegisterSystem(ctx context.Context, name, kind string, allowedScope []string) (int64, error) {
	if !ob.Available() {
		return 0, ob.ErrUnavailable
	}
	scopeJSON, _ := json.Marshal(allowedScope)
	const q = `INSERT INTO external_system (name, kind, status, allowed_scope_json)
		VALUES (?, ?, 1, CAST(? AS JSON))
		ON DUPLICATE KEY UPDATE kind = VALUES(kind), allowed_scope_json = VALUES(allowed_scope_json)`
	res, err := ob.DB.ExecContext(ctx, q, name, kind, string(scopeJSON))
	if err != nil {
		return 0, fmt.Errorf("register external system failed: %w", err)
	}
	id, _ := res.LastInsertId()
	if id == 0 {
		// upsert 命中已存在行时 LastInsertId 可能为 0, 回查。
		_ = ob.DB.QueryRowContext(ctx, `SELECT id FROM external_system WHERE name = ?`, name).Scan(&id)
	}
	return id, nil
}

func (r *registry) ListSystems(ctx context.Context) ([]System, error) {
	if !ob.Available() {
		return nil, ob.ErrUnavailable
	}
	const q = `SELECT id, name, kind, status, allowed_scope_json, created_at FROM external_system ORDER BY id`
	rows, err := ob.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []System
	for rows.Next() {
		var s System
		var scopeRaw []byte
		if err := rows.Scan(&s.ID, &s.Name, &s.Kind, &s.Status, &scopeRaw, &s.CreatedAt); err != nil {
			return nil, err
		}
		s.AllowedScope = parseScope(scopeRaw)
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *registry) IssueCredential(ctx context.Context, systemID int64, purpose string, scope []string) (string, string, error) {
	if !ob.Available() {
		return "", "", ob.ErrUnavailable
	}
	if purpose != PurposeFederation && purpose != PurposeTicketSign {
		return "", "", ErrInvalidPurpose
	}
	keyID := keyIDPrefix + random.GenerateString(24)
	plaintext := random.GenerateString(secretLength)

	// 密文只写不回显:存入 secret 存储(purpose+alias=key_id)。
	if err := r.secrets.Put(ctx, purpose, keyID, plaintext); err != nil {
		return "", "", fmt.Errorf("store credential secret failed: %w", err)
	}
	scopeJSON, _ := json.Marshal(scope)
	const q = `INSERT INTO external_credential
		(external_system_id, key_id, secret_ref, purpose, scope_json)
		VALUES (?, ?, ?, ?, CAST(? AS JSON))`
	if _, err := ob.DB.ExecContext(ctx, q, systemID, keyID, keyID, purpose, string(scopeJSON)); err != nil {
		return "", "", fmt.Errorf("insert external credential failed: %w", err)
	}
	// 明文 secret 仅在此一次返回给调用方(用于交付给运维平台), 之后不可回显。
	return keyID, plaintext, nil
}

func (r *registry) RotateCredential(ctx context.Context, keyID string) (string, error) {
	if !ob.Available() {
		return "", ob.ErrUnavailable
	}
	var purpose string
	err := ob.DB.QueryRowContext(ctx, `SELECT purpose FROM external_credential WHERE key_id = ?`, keyID).Scan(&purpose)
	if err == sql.ErrNoRows {
		return "", ErrCredentialNotFound
	}
	if err != nil {
		return "", err
	}
	plaintext := random.GenerateString(secretLength)
	if err := r.secrets.Rotate(ctx, purpose, keyID, plaintext); err != nil {
		return "", err
	}
	if _, err := ob.DB.ExecContext(ctx, `UPDATE external_credential SET rotated_at = ? WHERE key_id = ?`, time.Now(), keyID); err != nil {
		return "", err
	}
	return plaintext, nil
}

func (r *registry) ListCredentials(ctx context.Context, systemID int64) ([]Credential, error) {
	if !ob.Available() {
		return nil, ob.ErrUnavailable
	}
	const q = `SELECT key_id, external_system_id, purpose, scope_json, rotated_at, last_used_at, created_at
		FROM external_credential WHERE external_system_id = ? ORDER BY id`
	rows, err := ob.DB.QueryContext(ctx, q, systemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Credential
	for rows.Next() {
		var c Credential
		var scopeRaw []byte
		if err := rows.Scan(&c.KeyID, &c.SystemID, &c.Purpose, &scopeRaw, &c.RotatedAt, &c.LastUsedAt, &c.CreatedAt); err != nil {
			return nil, err
		}
		c.Scope = parseScope(scopeRaw)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *registry) Resolve(ctx context.Context, keyID, wantPurpose string) (*ResolvedCredential, error) {
	if !ob.Available() {
		return nil, ob.ErrUnavailable
	}
	const q = `SELECT c.external_system_id, c.purpose, c.scope_json, s.status, s.allowed_scope_json
		FROM external_credential c JOIN external_system s ON s.id = c.external_system_id
		WHERE c.key_id = ?`
	var systemID int64
	var purpose string
	var credScopeRaw, sysScopeRaw []byte
	var status int8
	err := ob.DB.QueryRowContext(ctx, q, keyID).Scan(&systemID, &purpose, &credScopeRaw, &status, &sysScopeRaw)
	if err == sql.ErrNoRows {
		return nil, ErrCredentialNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != 1 {
		return nil, ErrCredentialDisabled
	}
	if purpose != wantPurpose {
		return nil, ErrPurposeMismatch
	}
	sec, err := r.secrets.Reveal(ctx, purpose, keyID)
	if err != nil {
		return nil, fmt.Errorf("reveal credential secret failed: %w", err)
	}
	return &ResolvedCredential{
		KeyID:    keyID,
		SystemID: systemID,
		Purpose:  purpose,
		Secret:   sec,
		Scope:    intersectScope(parseScope(sysScopeRaw), parseScope(credScopeRaw)),
	}, nil
}

func (r *registry) MarkUsed(ctx context.Context, keyID string) {
	if !ob.Available() {
		return
	}
	_, _ = ob.DB.ExecContext(ctx, `UPDATE external_credential SET last_used_at = ? WHERE key_id = ?`, time.Now(), keyID)
}

func (r *registry) ConsumeTicketNonce(ctx context.Context, nonce string, exp time.Time) error {
	if !ob.Available() {
		return ob.ErrUnavailable
	}
	const q = `INSERT INTO ops_ticket_nonce (nonce, exp, consumed_at) VALUES (?, ?, ?)`
	_, err := ob.DB.ExecContext(ctx, q, nonce, exp, time.Now())
	if err != nil {
		// 主键冲突 => 已消费过 => 重放。
		return ErrNonceReplayed
	}
	return nil
}

func parseScope(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

// intersectScope 凭证 scope 与系统 allowed_scope 的交集。
// 任一为空视为"不额外限制", 返回另一方;都为空返回 nil(由调用方决定默认策略)。
func intersectScope(sys, cred []string) []string {
	if len(sys) == 0 {
		return cred
	}
	if len(cred) == 0 {
		return sys
	}
	set := make(map[string]struct{}, len(sys))
	for _, s := range sys {
		set[s] = struct{}{}
	}
	var out []string
	for _, c := range cred {
		if _, ok := set[c]; ok {
			out = append(out, c)
		}
	}
	return out
}
