//go:build integration

package limiter

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func redisClient(t *testing.T) *redis.Client {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("skipping: unable to connect to Redis at %s: %v", addr, err)
	}
	return client
}

func TestRedisStorage_IncrementAndExpire(t *testing.T) {
	client := redisClient(t)
	defer client.Close()
	storage := NewRedisStorage(client)

	ctx := context.Background()
	key := "test:incr:" + time.Now().Format("20060102150405.000000000")

	// Clean up after the test.
	defer client.Del(ctx, key)

	val, err := storage.Increment(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 1 {
		t.Fatalf("expected counter=1, got %d", val)
	}

	// Key should have a TTL set (about 1 second).
	ttl, err := storage.GetTTL(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error getting TTL: %v", err)
	}
	if ttl <= 0 || ttl > time.Second {
		t.Fatalf("expected TTL between 0 and 1s, got %v", ttl)
	}

	// Second increment should return 2 and NOT reset the TTL.
	val, err = storage.Increment(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 2 {
		t.Fatalf("expected counter=2, got %d", val)
	}
}

func TestRedisStorage_BlockAndIsBlocked(t *testing.T) {
	client := redisClient(t)
	defer client.Close()
	storage := NewRedisStorage(client)

	ctx := context.Background()
	key := "test:block:" + time.Now().Format("20060102150405.000000000")
	blockedKey := "blocked:" + key

	defer client.Del(ctx, blockedKey)

	// Initially not blocked.
	blocked, _, err := storage.IsBlocked(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if blocked {
		t.Fatal("key should not be blocked initially")
	}

	// Block the key.
	err = storage.Block(ctx, key, 5*time.Second)
	if err != nil {
		t.Fatalf("unexpected error blocking: %v", err)
	}

	// Now it should be blocked.
	blocked, remaining, err := storage.IsBlocked(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !blocked {
		t.Fatal("key should be blocked after Block()")
	}
	if remaining <= 0 || remaining > 5*time.Second {
		t.Fatalf("expected remaining between 0 and 5s, got %v", remaining)
	}
}

func TestRedisStorage_IncrementResetsAfterTTL(t *testing.T) {
	client := redisClient(t)
	defer client.Close()
	storage := NewRedisStorage(client)

	ctx := context.Background()
	key := "test:reset:" + time.Now().Format("20060102150405.000000000")

	defer client.Del(ctx, key)

	val, err := storage.Increment(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 1 {
		t.Fatalf("expected 1, got %d", val)
	}

	// Wait for the 1-second TTL to expire.
	time.Sleep(1100 * time.Millisecond)

	// After TTL, counter should start fresh.
	val, err = storage.Increment(ctx, key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 1 {
		t.Fatalf("expected counter to reset to 1 after TTL, got %d", val)
	}
}
