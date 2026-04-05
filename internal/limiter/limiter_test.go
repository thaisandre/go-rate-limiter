package limiter

import (
	"context"
	"testing"
	"time"
)

func TestAllow_IPWithinLimit(t *testing.T) {
	storage := NewMockStorage()
	rl := NewRateLimiter(storage, 5, 10, nil, 5*time.Minute)

	ctx := context.Background()
	for i := 0; i < 5; i++ {
		allowed, err := rl.Allow(ctx, "192.168.1.1", "")
		if err != nil {
			t.Fatalf("unexpected error on request %d: %v", i+1, err)
		}
		if !allowed {
			t.Fatalf("request %d should have been allowed (limit=5)", i+1)
		}
	}
}

func TestAllow_IPExceedsLimit(t *testing.T) {
	storage := NewMockStorage()
	rl := NewRateLimiter(storage, 3, 10, nil, 5*time.Minute)

	ctx := context.Background()
	// First 3 requests should be allowed.
	for i := 0; i < 3; i++ {
		allowed, err := rl.Allow(ctx, "10.0.0.1", "")
		if err != nil {
			t.Fatalf("unexpected error on request %d: %v", i+1, err)
		}
		if !allowed {
			t.Fatalf("request %d should have been allowed", i+1)
		}
	}

	// 4th request exceeds the limit.
	allowed, err := rl.Allow(ctx, "10.0.0.1", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("request should have been blocked after exceeding IP limit")
	}
}

func TestAllow_TokenOverridesIP(t *testing.T) {
	storage := NewMockStorage()
	// IP limit = 2, default token limit = 5.
	rl := NewRateLimiter(storage, 2, 5, nil, 5*time.Minute)

	ctx := context.Background()
	// With a token, we should be able to make 5 requests even though IP limit is 2.
	for i := 0; i < 5; i++ {
		allowed, err := rl.Allow(ctx, "10.0.0.1", "my-token")
		if err != nil {
			t.Fatalf("unexpected error on request %d: %v", i+1, err)
		}
		if !allowed {
			t.Fatalf("request %d should have been allowed (token limit=5)", i+1)
		}
	}

	// 6th request with the token should be blocked.
	allowed, err := rl.Allow(ctx, "10.0.0.1", "my-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("request should have been blocked after exceeding token limit")
	}
}

func TestAllow_TokenWithCustomConfig(t *testing.T) {
	storage := NewMockStorage()
	tokenConfigs := map[string]int{
		"vip-token": 20,
	}
	rl := NewRateLimiter(storage, 5, 10, tokenConfigs, 5*time.Minute)

	ctx := context.Background()
	// vip-token has a custom limit of 20.
	for i := 0; i < 20; i++ {
		allowed, err := rl.Allow(ctx, "10.0.0.1", "vip-token")
		if err != nil {
			t.Fatalf("unexpected error on request %d: %v", i+1, err)
		}
		if !allowed {
			t.Fatalf("request %d should have been allowed (custom limit=20)", i+1)
		}
	}

	// 21st request exceeds the custom limit.
	allowed, err := rl.Allow(ctx, "10.0.0.1", "vip-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("request should have been blocked after exceeding custom token limit")
	}
}

func TestAllow_BlockedIPRejectsFurther(t *testing.T) {
	storage := NewMockStorage()
	rl := NewRateLimiter(storage, 2, 10, nil, 5*time.Minute)

	ctx := context.Background()
	// Exhaust the limit.
	for i := 0; i < 2; i++ {
		rl.Allow(ctx, "10.0.0.1", "")
	}
	// This triggers the block.
	allowed, _ := rl.Allow(ctx, "10.0.0.1", "")
	if allowed {
		t.Fatal("should have been blocked on limit exceed")
	}

	// Subsequent requests must also be rejected (blocked state).
	for i := 0; i < 3; i++ {
		allowed, err := rl.Allow(ctx, "10.0.0.1", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if allowed {
			t.Fatalf("request %d after block should have been rejected", i+1)
		}
	}
}

func TestAllow_BlockedTokenRejectsFurther(t *testing.T) {
	storage := NewMockStorage()
	rl := NewRateLimiter(storage, 10, 2, nil, 5*time.Minute)

	ctx := context.Background()
	// Exhaust token limit.
	for i := 0; i < 2; i++ {
		rl.Allow(ctx, "10.0.0.1", "tok-abc")
	}
	// Trigger block.
	allowed, _ := rl.Allow(ctx, "10.0.0.1", "tok-abc")
	if allowed {
		t.Fatal("should have been blocked on token limit exceed")
	}

	// Further requests with same token must be rejected.
	for i := 0; i < 3; i++ {
		allowed, err := rl.Allow(ctx, "10.0.0.1", "tok-abc")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if allowed {
			t.Fatalf("request %d after token block should have been rejected", i+1)
		}
	}
}

func TestAllow_TokenPrecedenceOverIP(t *testing.T) {
	storage := NewMockStorage()
	// IP limit = 2, token limit = 10.
	rl := NewRateLimiter(storage, 2, 10, nil, 5*time.Minute)

	ctx := context.Background()

	// First, exhaust the IP limit (no token).
	for i := 0; i < 2; i++ {
		rl.Allow(ctx, "10.0.0.1", "")
	}
	// IP is now at its limit; next IP-only request triggers block.
	allowed, _ := rl.Allow(ctx, "10.0.0.1", "")
	if allowed {
		t.Fatal("IP-only request should have been blocked")
	}

	// Even though the IP is blocked, requests with a token use a different key
	// and should still be allowed.
	allowed, err := rl.Allow(ctx, "10.0.0.1", "override-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !allowed {
		t.Fatal("token-based request should be allowed even when IP is blocked")
	}
}
