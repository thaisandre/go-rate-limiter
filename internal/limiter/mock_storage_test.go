package limiter

import (
	"context"
	"sync"
	"time"
)

// MockStorage implements StorageStrategy using in-memory maps for testing.
type MockStorage struct {
	mu       sync.Mutex
	counters map[string]int64
	blocked  map[string]time.Time // value = expiry instant
	expiries map[string]time.Time // value = expiry instant for counters
}

// NewMockStorage creates a ready-to-use MockStorage.
func NewMockStorage() *MockStorage {
	return &MockStorage{
		counters: make(map[string]int64),
		blocked:  make(map[string]time.Time),
		expiries: make(map[string]time.Time),
	}
}

func (m *MockStorage) Increment(_ context.Context, key string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// If the key has expired, reset its counter.
	if exp, ok := m.expiries[key]; ok && time.Now().After(exp) {
		delete(m.counters, key)
		delete(m.expiries, key)
	}

	m.counters[key]++

	// Mimic Redis behaviour: first increment sets a 1-second TTL.
	if m.counters[key] == 1 {
		m.expiries[key] = time.Now().Add(time.Second)
	}

	return m.counters[key], nil
}

func (m *MockStorage) GetTTL(_ context.Context, key string) (time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	exp, ok := m.expiries[key]
	if !ok {
		return -2, nil // key does not exist
	}

	remaining := time.Until(exp)
	if remaining <= 0 {
		return -2, nil
	}
	return remaining, nil
}

func (m *MockStorage) SetExpire(_ context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.expiries[key] = time.Now().Add(duration)
	return nil
}

func (m *MockStorage) IsBlocked(_ context.Context, key string) (bool, time.Duration, error) {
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

func (m *MockStorage) Block(_ context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	blockedKey := "blocked:" + key
	m.blocked[blockedKey] = time.Now().Add(duration)
	return nil
}
