package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tthomazini/rate-limiter-go/internal/limiter"
)

// mockStorage implements limiter.StorageStrategy in-memory for middleware tests.
type mockStorage struct {
	mu       sync.Mutex
	counters map[string]int64
	blocked  map[string]time.Time
	expiries map[string]time.Time
}

func newMockStorage() *mockStorage {
	return &mockStorage{
		counters: make(map[string]int64),
		blocked:  make(map[string]time.Time),
		expiries: make(map[string]time.Time),
	}
}

func (m *mockStorage) Increment(_ context.Context, key string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if exp, ok := m.expiries[key]; ok && time.Now().After(exp) {
		delete(m.counters, key)
		delete(m.expiries, key)
	}

	m.counters[key]++
	if m.counters[key] == 1 {
		m.expiries[key] = time.Now().Add(time.Second)
	}
	return m.counters[key], nil
}

func (m *mockStorage) GetTTL(_ context.Context, key string) (time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	exp, ok := m.expiries[key]
	if !ok {
		return -2, nil
	}
	remaining := time.Until(exp)
	if remaining <= 0 {
		return -2, nil
	}
	return remaining, nil
}

func (m *mockStorage) SetExpire(_ context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.expiries[key] = time.Now().Add(duration)
	return nil
}

func (m *mockStorage) IsBlocked(_ context.Context, key string) (bool, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	blockedKey := "blocked:" + key
	exp, ok := m.blocked[blockedKey]
	if !ok {
		return false, 0, nil
	}
	remaining := time.Until(exp)
	if remaining <= 0 {
		delete(m.blocked, blockedKey)
		return false, 0, nil
	}
	return true, remaining, nil
}

func (m *mockStorage) Block(_ context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	blockedKey := "blocked:" + key
	m.blocked[blockedKey] = time.Now().Add(duration)
	return nil
}

// okHandler is a simple handler that always returns 200 OK.
var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
})

func TestMiddleware_AllowsRequest(t *testing.T) {
	storage := newMockStorage()
	rl := limiter.NewRateLimiter(storage, 10, 10, nil, 5*time.Minute)
	handler := RateLimiterMiddleware(rl, okHandler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestMiddleware_BlocksExcessRequests(t *testing.T) {
	storage := newMockStorage()
	rl := limiter.NewRateLimiter(storage, 3, 10, nil, 5*time.Minute)
	handler := RateLimiterMiddleware(rl, okHandler)

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.1:9999"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, rec.Code)
		}
	}

	// 4th request should be rate-limited.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:9999"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status 429, got %d", rec.Code)
	}
}

func TestMiddleware_ResponseBody(t *testing.T) {
	storage := newMockStorage()
	rl := limiter.NewRateLimiter(storage, 1, 10, nil, 5*time.Minute)
	handler := RateLimiterMiddleware(rl, okHandler)

	// First request is allowed.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.2:8080"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	// Second request triggers rate limit.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.2:8080"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	expected := "you have reached the maximum number of requests or actions allowed within a certain time frame"
	body := strings.TrimSpace(rec.Body.String())
	if body != expected {
		t.Fatalf("unexpected response body:\ngot:  %q\nwant: %q", body, expected)
	}
}

func TestMiddleware_UsesAPIKeyHeader(t *testing.T) {
	storage := newMockStorage()
	// IP limit = 1, token limit = 5.
	rl := limiter.NewRateLimiter(storage, 1, 5, nil, 5*time.Minute)
	handler := RateLimiterMiddleware(rl, okHandler)

	// With API_KEY header, token limit (5) applies, not IP limit (1).
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.3:1234"
		req.Header.Set("API_KEY", "test-key")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d with API_KEY: expected 200, got %d", i+1, rec.Code)
		}
	}

	// 6th request with API_KEY should be blocked.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.3:1234"
	req.Header.Set("API_KEY", "test-key")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding token limit, got %d", rec.Code)
	}
}

func TestMiddleware_ExtractsIPFromXForwardedFor(t *testing.T) {
	storage := newMockStorage()
	// IP limit = 2.
	rl := limiter.NewRateLimiter(storage, 2, 10, nil, 5*time.Minute)
	handler := RateLimiterMiddleware(rl, okHandler)

	// Two requests from "203.0.113.50" via X-Forwarded-For.
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.99:5555"
		req.Header.Set("X-Forwarded-For", "203.0.113.50, 70.41.3.18")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, rec.Code)
		}
	}

	// 3rd request from same forwarded IP should be blocked.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.99:5555"
	req.Header.Set("X-Forwarded-For", "203.0.113.50, 70.41.3.18")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 for forwarded IP, got %d", rec.Code)
	}

	// A request from a DIFFERENT forwarded IP should still be allowed.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.99:5555"
	req.Header.Set("X-Forwarded-For", "198.51.100.1")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("different forwarded IP should be allowed, got %d", rec.Code)
	}
}
