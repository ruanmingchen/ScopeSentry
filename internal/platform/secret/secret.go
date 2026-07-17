// Package secret 提供机密引用存储(计划 P0-C2 ExternalCredentialStore 的底座)。
//
// 设计要点:
//   - 只写不回显:对外只暴露写入/轮换/存在性判断;明文仅由内部 Reveal 供签名等受控用途使用,
//     绝不通过任何 HTTP/API 回显(硬约束:密钥只写不可回显)。
//   - 密文落 OceanBase secret_ref 表;采用 AES-256-GCM 加密。
//   - 加密密钥由系统 SecretKey 派生(为空回退 PluginKey), SHA-256 归一为 32 字节。
package secret

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
	"github.com/Autumn-27/ScopeSentry/internal/platform/db/ob"
)

// ErrNotFound 机密不存在。
var ErrNotFound = errors.New("secret not found")

// ErrUnavailable OceanBase 不可用(复用 ob 包定义)。
var ErrUnavailable = ob.ErrUnavailable

// Store 机密引用存储接口。
type Store interface {
	// Put 写入或覆盖某 purpose+alias 的机密(明文入参, 内部加密)。
	Put(ctx context.Context, purpose, alias, plaintext string) error
	// Rotate 轮换机密并记录 rotated_at。
	Rotate(ctx context.Context, purpose, alias, newPlaintext string) error
	// Reveal 解密取明文, 仅供内部受控用途(如 HMAC 签名), 不得经 API 回显。
	Reveal(ctx context.Context, purpose, alias string) (string, error)
	// Exists 判断是否存在, 供 UI 展示"已配置"而不回显值。
	Exists(ctx context.Context, purpose, alias string) (bool, error)
}

type store struct{}

// NewStore 创建机密引用存储。
func NewStore() Store {
	return &store{}
}

func aeadCipher() (cipher.AEAD, error) {
	material := config.GetSecretKey()
	if material == "" {
		material = config.GetPluginKey()
	}
	key := sha256.Sum256([]byte(material))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func encrypt(plaintext string) (string, error) {
	aead, err := aeadCipher()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decrypt(cipherB64 string) (string, error) {
	aead, err := aeadCipher()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(cipherB64)
	if err != nil {
		return "", err
	}
	ns := aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("cipher too short")
	}
	nonce, ct := raw[:ns], raw[ns:]
	plain, err := aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s *store) Put(ctx context.Context, purpose, alias, plaintext string) error {
	if !ob.Available() {
		return ErrUnavailable
	}
	cipherB64, err := encrypt(plaintext)
	if err != nil {
		return fmt.Errorf("encrypt secret failed: %w", err)
	}
	const q = `INSERT INTO secret_ref (purpose, alias, cipher)
		VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE cipher = VALUES(cipher)`
	if _, err := ob.DB.ExecContext(ctx, q, purpose, alias, cipherB64); err != nil {
		return fmt.Errorf("put secret failed: %w", err)
	}
	return nil
}

func (s *store) Rotate(ctx context.Context, purpose, alias, newPlaintext string) error {
	if !ob.Available() {
		return ErrUnavailable
	}
	cipherB64, err := encrypt(newPlaintext)
	if err != nil {
		return fmt.Errorf("encrypt secret failed: %w", err)
	}
	const q = `INSERT INTO secret_ref (purpose, alias, cipher, rotated_at)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE cipher = VALUES(cipher), rotated_at = VALUES(rotated_at)`
	if _, err := ob.DB.ExecContext(ctx, q, purpose, alias, cipherB64, time.Now()); err != nil {
		return fmt.Errorf("rotate secret failed: %w", err)
	}
	return nil
}

func (s *store) Reveal(ctx context.Context, purpose, alias string) (string, error) {
	if !ob.Available() {
		return "", ErrUnavailable
	}
	var cipherB64 sql.NullString
	const q = `SELECT cipher FROM secret_ref WHERE purpose = ? AND alias = ?`
	err := ob.DB.QueryRowContext(ctx, q, purpose, alias).Scan(&cipherB64)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("reveal secret failed: %w", err)
	}
	if !cipherB64.Valid || cipherB64.String == "" {
		return "", ErrNotFound
	}
	return decrypt(cipherB64.String)
}

func (s *store) Exists(ctx context.Context, purpose, alias string) (bool, error) {
	if !ob.Available() {
		return false, ErrUnavailable
	}
	var cnt int
	const q = `SELECT COUNT(1) FROM secret_ref WHERE purpose = ? AND alias = ?`
	if err := ob.DB.QueryRowContext(ctx, q, purpose, alias).Scan(&cnt); err != nil {
		return false, fmt.Errorf("check secret failed: %w", err)
	}
	return cnt > 0, nil
}
