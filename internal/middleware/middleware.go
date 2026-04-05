package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/tthomazini/rate-limiter-go/internal/limiter"
)

const blockedMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"

// RateLimiterMiddleware returns an http.Handler that enforces rate limits
// before delegating to next.
func RateLimiterMiddleware(rl *limiter.RateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := extractIP(r)
		token := r.Header.Get("API_KEY")

		allowed, err := rl.Allow(r.Context(), ip, token)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if !allowed {
			http.Error(w, blockedMessage, http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// extractIP returns the client IP, preferring X-Forwarded-For when available.
func extractIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		// The first entry is the original client IP.
		ip := strings.TrimSpace(strings.Split(forwarded, ",")[0])
		if ip != "" {
			return ip
		}
	}

	// Fallback to RemoteAddr, stripping the port.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
