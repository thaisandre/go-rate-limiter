package config

import (
	"os"
	"testing"
)

// clearConfigEnv removes all env vars that Load() reads so tests are isolated.
func clearConfigEnv(t *testing.T) {
	t.Helper()
	vars := []string{
		"REDIS_ADDR", "REDIS_PASSWORD", "REDIS_DB",
		"MAX_REQUESTS_PER_SECOND_IP", "MAX_REQUESTS_PER_SECOND_TOKEN",
		"BLOCK_DURATION_SECONDS", "TOKEN_CONFIGS",
	}
	for _, v := range vars {
		t.Setenv(v, "")
		os.Unsetenv(v)
	}
}

func TestLoadConfig_Defaults(t *testing.T) {
	clearConfigEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.RedisAddr != "localhost:6379" {
		t.Errorf("expected RedisAddr=localhost:6379, got %q", cfg.RedisAddr)
	}
	if cfg.RedisPassword != "" {
		t.Errorf("expected empty RedisPassword, got %q", cfg.RedisPassword)
	}
	if cfg.RedisDB != 0 {
		t.Errorf("expected RedisDB=0, got %d", cfg.RedisDB)
	}
	if cfg.MaxRequestsPerSecIP != 10 {
		t.Errorf("expected MaxRequestsPerSecIP=10, got %d", cfg.MaxRequestsPerSecIP)
	}
	if cfg.MaxRequestsPerSecTok != 10 {
		t.Errorf("expected MaxRequestsPerSecTok=10, got %d", cfg.MaxRequestsPerSecTok)
	}
	if cfg.BlockDurationSeconds != 300 {
		t.Errorf("expected BlockDurationSeconds=300, got %d", cfg.BlockDurationSeconds)
	}
	if len(cfg.TokenConfigs) != 0 {
		t.Errorf("expected empty TokenConfigs, got %v", cfg.TokenConfigs)
	}
}

func TestLoadConfig_TokenConfigsParsing(t *testing.T) {
	clearConfigEnv(t)

	t.Setenv("TOKEN_CONFIGS", "abc=100,xyz=200")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(cfg.TokenConfigs) != 2 {
		t.Fatalf("expected 2 token configs, got %d", len(cfg.TokenConfigs))
	}

	if v, ok := cfg.TokenConfigs["abc"]; !ok || v != 100 {
		t.Errorf("expected abc=100, got %d (found=%v)", v, ok)
	}
	if v, ok := cfg.TokenConfigs["xyz"]; !ok || v != 200 {
		t.Errorf("expected xyz=200, got %d (found=%v)", v, ok)
	}
}
