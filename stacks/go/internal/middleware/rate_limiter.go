package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// RateLimiter implements a simple in-memory rate limiter.
type RateLimiter struct {
	maxRequests int
	window      time.Duration
	mu          sync.Mutex
	requests    map[string][]time.Time
}

// NewRateLimiter creates a rate limiter with the given limits.
func NewRateLimiter(maxRequests int, windowSeconds int) *RateLimiter {
	return &RateLimiter{
		maxRequests: maxRequests,
		window:      time.Duration(windowSeconds) * time.Second,
		requests:    make(map[string][]time.Time),
	}
}

// Handler returns the rate limiting middleware handler.
func (rl *RateLimiter) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := r.RemoteAddr

		rl.mu.Lock()
		now := time.Now()
		windowStart := now.Add(-rl.window)

		// Clean old entries.
		cleaned := make([]time.Time, 0)
		for _, t := range rl.requests[clientIP] {
			if t.After(windowStart) {
				cleaned = append(cleaned, t)
			}
		}
		rl.requests[clientIP] = cleaned

		if len(cleaned) >= rl.maxRequests {
			rl.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.maxRequests))
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Too many requests, please try again later.",
			})
			return
		}

		rl.requests[clientIP] = append(cleaned, now)
		remaining := rl.maxRequests - len(rl.requests[clientIP])
		rl.mu.Unlock()

		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.maxRequests))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		next.ServeHTTP(w, r)
	})
}
