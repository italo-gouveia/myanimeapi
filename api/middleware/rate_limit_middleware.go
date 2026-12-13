// api/middleware/rate_limit_middleware.go
// Package middleware provides HTTP middleware utilities for handling requests.
// This file defines a rate-limiting middleware that restricts the number of requests a client can make within a specified time window.
package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"myanimeapi/internal/errors"
	"myanimeapi/internal/logger"
)

// defaultPerMinuteLimit is the per-IP request budget for anonymous non-auth paths,
// resolved at package load from RATE_LIMIT_MAX_REQUESTS (default 50).
// Bumped via env var when running Locust against the local stack so
// load-test traffic from a single container IP does not get 429'd.
var defaultPerMinuteLimit = resolvePerMinuteLimit()

// authenticatedUserPerMinuteLimit is the per-user budget for authenticated non-auth paths,
// resolved from RATE_LIMIT_AUTHENTICATED_MAX_REQUESTS (default 200).
var authenticatedUserPerMinuteLimit = resolveAuthenticatedPerMinuteLimit()

func resolvePerMinuteLimit() int {
	if v := os.Getenv("RATE_LIMIT_MAX_REQUESTS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return 50
}

func resolveAuthenticatedPerMinuteLimit() int {
	if v := os.Getenv("RATE_LIMIT_AUTHENTICATED_MAX_REQUESTS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return 200
}

// RateLimiter is a struct that holds rate-limiting data for clients.
// It tracks the number of requests made by each client within a specified time window.
type RateLimiter struct {
	mu      sync.Mutex             // Mutex to ensure thread-safe access to the clients map
	clients map[string]*clientInfo // Map of client IPs to their request information
	clock   func() time.Time       // Custom clock function for testing purposes
}

// clientInfo holds information about a client's request activity.
type clientInfo struct {
	count    int       // Number of requests made by the client within the current time window
	lastSeen time.Time // Timestamp of the client's last request
}

// NewRateLimiter creates and returns a new RateLimiter instance.
// It initializes the clients map and sets the default clock to the current time.
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		clients: make(map[string]*clientInfo),
		clock:   time.Now, // Default to real time
	}
}

// SetClock sets a custom clock function for testing purposes.
// This allows the rate limiter to use a simulated time source instead of the system clock.
func (rl *RateLimiter) SetClock(clock func() time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.clock = clock
}

// StrictRateLimitMiddleware returns a middleware that enforces a strict per-IP rate limit
// with the given max requests per window. Intended for sensitive endpoints like password reset.
func (rl *RateLimiter) StrictRateLimitMiddleware(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log := logger.Get()
			ip := clientIP(r)
			key := "strict:" + r.URL.Path + ":" + ip

			rl.mu.Lock()
			if _, exists := rl.clients[key]; !exists {
				rl.clients[key] = &clientInfo{}
			}
			if rl.clock().Sub(rl.clients[key].lastSeen) > window {
				rl.clients[key].count = 0
			}
			rl.clients[key].count++
			rl.clients[key].lastSeen = rl.clock()
			count := rl.clients[key].count
			rl.mu.Unlock()

			if count > maxRequests {
				log.WithFields(map[string]interface{}{
					"ip":    ip,
					"path":  r.URL.Path,
					"count": count,
					"limit": maxRequests,
				}).Warning("Strict rate limit exceeded")
				errors.WriteErrorResponse(w, http.StatusTooManyRequests, errors.ErrTooManyRequests,
					"Too many requests",
					"You have exceeded the rate limit for this endpoint. Please try again later.",
					map[string]interface{}{"retry_after": window.String()},
				)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimitMiddleware is an HTTP middleware that enforces rate limits based on the client's IP address.
// It limits the number of requests a client can make within a specified time window.
// The rate limit is stricter for authentication-related endpoints (e.g., /auth/authenticate, /auth/register).
//
// Example usage:
//
//	rl := NewRateLimiter()
//	http.Handle("/path", rl.RateLimitMiddleware(myHandler))
//
// This will enforce rate limits for requests to "/path".
func (rl *RateLimiter) RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prometheus scrape endpoint is explicitly excluded from rate limiting
		// (see routes.go — /metrics must remain reachable to the scraper).
		if r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}

		log := logger.Get()
		ip := clientIP(r)
		window := time.Minute

		// Determine key and limit: auth endpoints always key by IP with a strict
		// limit; authenticated users key by user ID with a higher quota; everyone
		// else keys by IP with the default anonymous quota.
		var key string
		var limit int
		isAuthEndpoint := strings.HasPrefix(r.URL.Path, "/auth/authenticate") ||
			strings.HasPrefix(r.URL.Path, "/auth/register")

		switch {
		case isAuthEndpoint:
			key = ip
			limit = 5
		default:
			if userID, ok := r.Context().Value(UserContextKey).(uint); ok && userID != 0 {
				key = fmt.Sprintf("user:%d", userID)
				limit = authenticatedUserPerMinuteLimit
			} else {
				key = ip
				limit = defaultPerMinuteLimit
			}
		}

		rl.mu.Lock()
		if _, exists := rl.clients[key]; !exists {
			rl.clients[key] = &clientInfo{}
		}
		if rl.clock().Sub(rl.clients[key].lastSeen) > window {
			rl.clients[key].count = 0
		}
		rl.clients[key].count++
		rl.clients[key].lastSeen = rl.clock()
		count := rl.clients[key].count
		rl.mu.Unlock()

		if count > limit {
			log.WithFields(map[string]interface{}{
				"ip":         ip,
				"key":        key,
				"path":       r.URL.Path,
				"count":      count,
				"limit":      limit,
				"window":     window.String(),
				"user_agent": r.UserAgent(),
				"request_id": r.Context().Value(RequestIDContextKey),
			}).Warning("Rate limit exceeded")

			errors.WriteErrorResponse(w, http.StatusTooManyRequests, errors.ErrTooManyRequests, "Rate limit exceeded", "Please try again later.", nil)
			return
		}

		log.WithFields(map[string]interface{}{
			"ip":         ip,
			"key":        key,
			"path":       r.URL.Path,
			"count":      count,
			"limit":      limit,
			"window":     window.String(),
			"user_agent": r.UserAgent(),
			"request_id": r.Context().Value(RequestIDContextKey),
		}).Debug("Rate limit check passed")

		next.ServeHTTP(w, r)
	})
}

// clientIP extracts the real client IP, honouring X-Forwarded-For and X-Real-IP.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	addr := r.RemoteAddr
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		return addr[:idx]
	}
	return addr
}
