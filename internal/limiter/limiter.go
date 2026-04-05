package limiter

import (
	"context"
	"fmt"
	"time"
)

// RateLimiter enforces request rate limits per IP or API token.
type RateLimiter struct {
	storage           StorageStrategy
	ipLimit           int
	defaultTokenLimit int
	tokenConfigs      map[string]int
	blockDuration     time.Duration
}

// NewRateLimiter creates a RateLimiter with the given configuration.
func NewRateLimiter(
	storage StorageStrategy,
	ipLimit int,
	defaultTokenLimit int,
	tokenConfigs map[string]int,
	blockDuration time.Duration,
) *RateLimiter {
	return &RateLimiter{
		storage:           storage,
		ipLimit:           ipLimit,
		defaultTokenLimit: defaultTokenLimit,
		tokenConfigs:      tokenConfigs,
		blockDuration:     blockDuration,
	}
}

// Allow decides whether a request identified by ip and token should be permitted.
// When a token is provided it takes precedence over IP-based limiting.
// Returns true if the request is allowed, false if it should be rejected.
func (rl *RateLimiter) Allow(ctx context.Context, ip string, token string) (bool, error) {
	key, limit := rl.resolveKeyAndLimit(ip, token)

	// Check if the key is currently blocked.
	blocked, _, err := rl.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, fmt.Errorf("checking blocked status: %w", err)
	}
	if blocked {
		return false, nil
	}

	// Increment the sliding-window counter.
	count, err := rl.storage.Increment(ctx, key)
	if err != nil {
		return false, fmt.Errorf("incrementing counter: %w", err)
	}

	if count > int64(limit) {
		if err := rl.storage.Block(ctx, key, rl.blockDuration); err != nil {
			return false, fmt.Errorf("blocking key: %w", err)
		}
		return false, nil
	}

	return true, nil
}

// resolveKeyAndLimit returns the storage key and the applicable limit based on
// whether a token is provided.
func (rl *RateLimiter) resolveKeyAndLimit(ip, token string) (string, int) {
	if token != "" {
		limit := rl.defaultTokenLimit
		if custom, ok := rl.tokenConfigs[token]; ok {
			limit = custom
		}
		return "token:" + token, limit
	}
	return "ip:" + ip, rl.ipLimit
}
