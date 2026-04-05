package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tthomazini/rate-limiter-go/internal/config"
	"github.com/tthomazini/rate-limiter-go/internal/handler"
	"github.com/tthomazini/rate-limiter-go/internal/limiter"
	"github.com/tthomazini/rate-limiter-go/internal/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	storage := limiter.NewRedisStorage(rdb)

	blockDuration := time.Duration(cfg.BlockDurationSeconds) * time.Second

	rl := limiter.NewRateLimiter(
		storage,
		cfg.MaxRequestsPerSecIP,
		cfg.MaxRequestsPerSecTok,
		cfg.TokenConfigs,
		blockDuration,
	)

	mux := http.NewServeMux()
	mux.Handle("/", handler.HelloHandler())

	srv := middleware.RateLimiterMiddleware(rl, mux)

	addr := ":8080"
	fmt.Printf("server listening on %s\n", addr)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
