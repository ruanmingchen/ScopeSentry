package response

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
	responseIdempotencyPrefix = "traffic:response:idempotency:"
	responseIdempotencyTTL    = int64((24 * time.Hour) / time.Second)
)

var ErrResponseIdempotency = errors.New("traffic response idempotency unavailable")

type idempotencyStore interface {
	SetNX(context.Context, string, string, int64) (bool, error)
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, int64) error
}

type responseIdempotencyRecord struct {
	ActionDigest string                       `json:"actionDigest"`
	Result       models.TrafficResponseResult `json:"result"`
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
	operation func() (models.TrafficResponseResult, error),
) (models.TrafficResponseResult, error) {
	requestID := strings.TrimSpace(meta.RequestID)
	keyPart := strings.TrimSpace(meta.IdempotencyKey)
	if requestID == "" || keyPart == "" || len(requestID) > 128 || len(keyPart) > 128 {
		return models.TrafficResponseResult{}, ErrInvalidResponseRequest
	}
	if idempotency == nil || idempotency.store == nil {
		return models.TrafficResponseResult{}, ErrResponseIdempotency
	}
	digest := responseActionDigest(action)
	key := responseIdempotencyPrefix + keyPart
	initial := responseIdempotencyRecord{
		ActionDigest: digest,
		Result: models.TrafficResponseResult{Receipt: models.ExecutionReceipt{
			RequestID: requestID, Status: models.ResponseRequested,
		}},
	}
	encoded, err := json.Marshal(initial)
	if err != nil {
		return models.TrafficResponseResult{}, fmt.Errorf("%w: encode initial record", ErrResponseIdempotency)
	}
	acquired, err := idempotency.store.SetNX(ctx, key, string(encoded), responseIdempotencyTTL)
	if err != nil {
		return models.TrafficResponseResult{}, fmt.Errorf("%w: acquire key", ErrResponseIdempotency)
	}
	if !acquired {
		return idempotency.replay(ctx, key, digest)
	}

	result, operationErr := operation()
	result.Receipt.RequestID = requestID
	encoded, err = json.Marshal(responseIdempotencyRecord{ActionDigest: digest, Result: result})
	if err != nil {
		return unknownResponseResult(requestID, "unable to persist final result"), fmt.Errorf("%w: encode final record", ErrResponseIdempotency)
	}
	if err := idempotency.store.Set(ctx, key, string(encoded), responseIdempotencyTTL); err != nil {
		return unknownResponseResult(requestID, "unable to persist final result"), fmt.Errorf("%w: persist final record", ErrResponseIdempotency)
	}
	return result, operationErr
}

func (idempotency *Idempotency) replay(ctx context.Context, key, digest string) (models.TrafficResponseResult, error) {
	encoded, err := idempotency.store.Get(ctx, key)
	if err != nil {
		return models.TrafficResponseResult{}, fmt.Errorf("%w: load existing record", ErrResponseIdempotency)
	}
	var existing responseIdempotencyRecord
	if err := json.Unmarshal([]byte(encoded), &existing); err != nil {
		return models.TrafficResponseResult{}, fmt.Errorf("%w: decode existing record", ErrResponseIdempotency)
	}
	if existing.ActionDigest != digest {
		return models.TrafficResponseResult{}, models.ErrIdempotencyConflict
	}
	return existing.Result, nil
}

func responseActionDigest(action string) string {
	sum := sha256.Sum256([]byte(action))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func unknownResponseResult(requestID, message string) models.TrafficResponseResult {
	return models.TrafficResponseResult{Receipt: models.ExecutionReceipt{
		RequestID: requestID, Status: models.ResponseUnknown, Message: message,
	}}
}

type RedisIdempotencyStore struct {
	client *redisdriver.Client
}

func NewRedisIdempotencyStore(client *redisdriver.Client) *RedisIdempotencyStore {
	return &RedisIdempotencyStore{client: client}
}

func (store *RedisIdempotencyStore) SetNX(ctx context.Context, key, value string, ttlSeconds int64) (bool, error) {
	if store == nil || store.client == nil {
		return false, ErrResponseIdempotency
	}
	return store.client.SetNX(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Result()
}

func (store *RedisIdempotencyStore) Get(ctx context.Context, key string) (string, error) {
	if store == nil || store.client == nil {
		return "", ErrResponseIdempotency
	}
	value, err := store.client.Get(ctx, key).Result()
	if errors.Is(err, redisdriver.Nil) {
		return "", ErrResponseIdempotency
	}
	return value, err
}

func (store *RedisIdempotencyStore) Set(ctx context.Context, key, value string, ttlSeconds int64) error {
	if store == nil || store.client == nil {
		return ErrResponseIdempotency
	}
	return store.client.Set(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
}
