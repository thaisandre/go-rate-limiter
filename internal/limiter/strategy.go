package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// StorageStrategy abstracts the persistence layer used by the rate limiter.
type StorageStrategy interface {
	// Increment atomically increments the counter for key and returns the new value.
	Increment(ctx context.Context, key string) (int64, error)
	// GetTTL returns the remaining time-to-live for key.
	GetTTL(ctx context.Context, key string) (time.Duration, error)
	// SetExpire sets an expiration on the given key.
	SetExpire(ctx context.Context, key string, duration time.Duration) error
	// IsBlocked checks whether key is currently blocked and returns the remaining duration.
	IsBlocked(ctx context.Context, key string) (bool, time.Duration, error)
	// Block marks key as blocked for the specified duration.
	Block(ctx context.Context, key string, duration time.Duration) error
}

// RedisStorage implements StorageStrategy backed by Redis.
type RedisStorage struct {
	client *redis.Client
}

// NewRedisStorage creates a new RedisStorage with the provided Redis client.
func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{client: client}
}

func (r *RedisStorage) Increment(ctx context.Context, key string) (int64, error) {
	val, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("redis INCR %q: %w", key, err)
	}

	// First request for this window: set a 1-second TTL so the counter auto-expires.
	if val == 1 {
		if err := r.client.Expire(ctx, key, time.Second).Err(); err != nil {
			return val, fmt.Errorf("redis EXPIRE %q: %w", key, err)
		}
	}

	return val, nil
}

func (r *RedisStorage) GetTTL(ctx context.Context, key string) (time.Duration, error) {
	ttl, err := r.client.TTL(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("redis TTL %q: %w", key, err)
	}
	return ttl, nil
}

func (r *RedisStorage) SetExpire(ctx context.Context, key string, duration time.Duration) error {
	if err := r.client.Expire(ctx, key, duration).Err(); err != nil {
		return fmt.Errorf("redis EXPIRE %q: %w", key, err)
	}
	return nil
}

func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, time.Duration, error) {
	blockedKey := "blocked:" + key

	ttl, err := r.client.TTL(ctx, blockedKey).Result()
	if err != nil {
		return false, 0, fmt.Errorf("redis TTL %q: %w", blockedKey, err)
	}

	// TTL returns -2 when the key does not exist and -1 when it has no expiry.
	if ttl < 0 {
		return false, 0, nil
	}

	return true, ttl, nil
}

func (r *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	blockedKey := "blocked:" + key

	if err := r.client.Set(ctx, blockedKey, "1", duration).Err(); err != nil {
		return fmt.Errorf("redis SET %q: %w", blockedKey, err)
	}

	return nil
}
