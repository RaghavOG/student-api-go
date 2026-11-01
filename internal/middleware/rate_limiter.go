package middleware

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type clientBucket struct {
	tokens     float64
	lastRefill time.Time
}

// RateLimiter implements a thread-safe token bucket rate limiter per client IP.
type RateLimiter struct {
	mu          sync.Mutex
	clients     map[string]*clientBucket
	rate        float64       // tokens per second
	burst       float64       // bucket capacity
	cleanupFreq time.Duration // frequency of purging stale clients
	ttl         time.Duration // idle time after which a client record is purged
}

// NewRateLimiter creates a new RateLimiter.
func NewRateLimiter(rate float64, burst int) *RateLimiter {
	rl := &RateLimiter{
		clients:     make(map[string]*clientBucket),
		rate:        rate,
		burst:       float64(burst),
		cleanupFreq: 2 * time.Minute,
		ttl:         5 * time.Minute,
	}

	// Periodic cleanup routine for long running server
	go rl.cleanupLoop()

	return rl
}

func (rl *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(rl.cleanupFreq)
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, client := range rl.clients {
			if now.Sub(client.lastRefill) > rl.ttl {
				delete(rl.clients, ip)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	client, exists := rl.clients[ip]
	if !exists {
		rl.clients[ip] = &clientBucket{
			tokens:     rl.burst - 1, // consume 1 token
			lastRefill: now,
		}
		return true
	}

	// Calculate tokens accumulated since last check
	elapsed := now.Sub(client.lastRefill).Seconds()
	client.lastRefill = now
	client.tokens += elapsed * rl.rate
	if client.tokens > rl.burst {
		client.tokens = rl.burst
	}

	if client.tokens >= 1.0 {
		client.tokens -= 1.0
		return true
	}

	return false
}

// Handler returns the rate limiting middleware.
func (rl *RateLimiter) Handler() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := extractIP(r)

			if !rl.allow(ip) {
				reqID := GetRequestID(r.Context())
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)

				resp := map[string]any{
					"success": false,
					"error": map[string]any{
						"code":    "RATE_LIMIT_EXCEEDED",
						"message": "Too many requests. Please slow down.",
					},
					"request_id": reqID,
				}
				_ = json.NewEncoder(w).Encode(resp)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func extractIP(r *http.Request) string {
	// Check X-Forwarded-For header
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}

	// Check X-Real-IP header
	xrip := r.Header.Get("X-Real-IP")
	if xrip != "" {
		return strings.TrimSpace(xrip)
	}

	// Fallback to RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
