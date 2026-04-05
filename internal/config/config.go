package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration values.
type Config struct {
	RedisAddr            string
	RedisPassword        string
	RedisDB              int
	MaxRequestsPerSecIP  int
	MaxRequestsPerSecTok int
	BlockDurationSeconds int
	TokenConfigs         map[string]int
}

// Load reads configuration from environment variables, optionally loading
// a .env file first. Missing numeric values default to sensible fallbacks.
func Load() (*Config, error) {
	redisDB, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_DB: %w", err)
	}

	ipLimit, err := strconv.Atoi(getEnv("MAX_REQUESTS_PER_SECOND_IP", "10"))
	if err != nil {
		return nil, fmt.Errorf("invalid MAX_REQUESTS_PER_SECOND_IP: %w", err)
	}

	tokenLimit, err := strconv.Atoi(getEnv("MAX_REQUESTS_PER_SECOND_TOKEN", "10"))
	if err != nil {
		return nil, fmt.Errorf("invalid MAX_REQUESTS_PER_SECOND_TOKEN: %w", err)
	}

	blockDuration, err := strconv.Atoi(getEnv("BLOCK_DURATION_SECONDS", "300"))
	if err != nil {
		return nil, fmt.Errorf("invalid BLOCK_DURATION_SECONDS: %w", err)
	}

	tokenConfigs, err := parseTokenConfigs(os.Getenv("TOKEN_CONFIGS"))
	if err != nil {
		return nil, fmt.Errorf("invalid TOKEN_CONFIGS: %w", err)
	}

	return &Config{
		RedisAddr:            getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:        os.Getenv("REDIS_PASSWORD"),
		RedisDB:              redisDB,
		MaxRequestsPerSecIP:  ipLimit,
		MaxRequestsPerSecTok: tokenLimit,
		BlockDurationSeconds: blockDuration,
		TokenConfigs:         tokenConfigs,
	}, nil
}

// parseTokenConfigs parses a comma-separated list of "token=limit" pairs.
func parseTokenConfigs(raw string) (map[string]int, error) {
	configs := make(map[string]int)
	if raw == "" {
		return configs, nil
	}

	pairs := strings.Split(raw, ",")
	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}

		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("malformed token config entry: %q", pair)
		}

		token := strings.TrimSpace(parts[0])
		limit, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, fmt.Errorf("invalid limit for token %q: %w", token, err)
		}

		configs[token] = limit
	}

	return configs, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
