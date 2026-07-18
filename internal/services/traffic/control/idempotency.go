package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	redisdriver "github.com/redis/go-redis/v9"
)

const (
	idempotencyPrefix     = "traffic:control:idempotency:"
	idempotencyTTLSeconds = int64((24 * time.Hour) / time.Second)
)

var (
	ErrInvalidControlRequest  = errors.New("invalid traffic control request")
	ErrIdempotencyUnavailable = errors.New("traffic control idempotency unavailable")
)

type idempotencyStore interface {
	SetNX(context.Context, string, string, int64) (bool, error)
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, int64) error
}

type idempotencyRecord struct {
	RequestID    string               `json:"requestId"`
	ActionDigest string               `json:"actionDigest"`
	Result       models.ControlResult `json:"result"`
}

type Idempotency struct {
	store idempotencyStore
}

func NewIdempotency(store idempotencyStore) *Idempotency {
	return &Idempotency{store: store}
}

func (idempotency *Idempotency) Execute(
	ctx context.Context,
	meta models.ControlRequestMeta,
	action string,
	operation func() (models.ControlResult, error),
) (models.ControlResult, error) {
	requestID := strings.TrimSpace(meta.RequestID)
	keyPart := strings.TrimSpace(meta.IdempotencyKey)
	if requestID == "" || keyPart == "" || len(requestID) > 128 || len(keyPart) > 128 {
		return models.ControlResult{}, ErrInvalidControlRequest
	}
	if idempotency == nil || idempotency.store == nil {
		return models.ControlResult{}, ErrIdempotencyUnavailable
	}

	digest := actionDigest(action)
	key := idempotencyPrefix + keyPart
	initial := idempotencyRecord{
		RequestID:    requestID,
		ActionDigest: digest,
		Result: models.ControlResult{
			RequestID: requestID, ActionDigest: digest, ApplyStatus: models.ApplySubmitted,
			Message: "control request submitted",
		},
	}
	encoded, err := json.Marshal(initial)
	if err != nil {
		return models.ControlResult{}, fmt.Errorf("%w: encode initial record", ErrIdempotencyUnavailable)
	}

	acquired, err := idempotency.store.SetNX(ctx, key, string(encoded), idempotencyTTLSeconds)
	if err != nil {
		return models.ControlResult{}, fmt.Errorf("%w: acquire key", ErrIdempotencyUnavailable)
	}
	if !acquired {
		return idempotency.replay(ctx, key, digest)
	}

	result, operationErr := operation()
	result.RequestID = requestID
	result.ActionDigest = digest
	final := idempotencyRecord{RequestID: requestID, ActionDigest: digest, Result: result}
	encoded, err = json.Marshal(final)
	if err != nil {
		return unknownResult(requestID, digest, "unable to persist final result"), fmt.Errorf("%w: encode final record", ErrIdempotencyUnavailable)
	}
	if err := idempotency.store.Set(ctx, key, string(encoded), idempotencyTTLSeconds); err != nil {
		return unknownResult(requestID, digest, "unable to persist final result"), fmt.Errorf("%w: persist final record", ErrIdempotencyUnavailable)
	}
	return result, operationErr
}

func (idempotency *Idempotency) replay(ctx context.Context, key, digest string) (models.ControlResult, error) {
	encoded, err := idempotency.store.Get(ctx, key)
	if err != nil {
		return models.ControlResult{}, fmt.Errorf("%w: load existing record", ErrIdempotencyUnavailable)
	}
	var existing idempotencyRecord
	if err := json.Unmarshal([]byte(encoded), &existing); err != nil {
		return models.ControlResult{}, fmt.Errorf("%w: decode existing record", ErrIdempotencyUnavailable)
	}
	if existing.ActionDigest != digest {
		return models.ControlResult{}, models.ErrIdempotencyConflict
	}
	existing.Result.ActionDigest = existing.ActionDigest
	return existing.Result, nil
}

func actionDigest(action string) string {
	sum := sha256.Sum256([]byte(action))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func unknownResult(requestID, digest, message string) models.ControlResult {
	return models.ControlResult{
		RequestID: requestID, ActionDigest: digest, AppliedStatus: "unknown",
		ApplyStatus: models.ApplyUnknown, Message: message,
	}
}

type RedisIdempotencyStore struct {
	client *redisdriver.Client
}

func NewRedisIdempotencyStore(client *redisdriver.Client) *RedisIdempotencyStore {
	return &RedisIdempotencyStore{client: client}
}

func (store *RedisIdempotencyStore) SetNX(ctx context.Context, key, value string, ttlSeconds int64) (bool, error) {
	if store == nil || store.client == nil {
		return false, ErrIdempotencyUnavailable
	}
	return store.client.SetNX(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Result()
}

func (store *RedisIdempotencyStore) Get(ctx context.Context, key string) (string, error) {
	if store == nil || store.client == nil {
		return "", ErrIdempotencyUnavailable
	}
	value, err := store.client.Get(ctx, key).Result()
	if errors.Is(err, redisdriver.Nil) {
		return "", ErrIdempotencyUnavailable
	}
	return value, err
}

func (store *RedisIdempotencyStore) Set(ctx context.Context, key, value string, ttlSeconds int64) error {
	if store == nil || store.client == nil {
		return ErrIdempotencyUnavailable
	}
	return store.client.Set(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
}
