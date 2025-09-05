package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/pratikab/athena/backend/internal/auth"
)

type RateLimiter struct {
	client   *redis.Client
	requests int
	window   time.Duration
}

func NewRateLimiter(client *redis.Client, requests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		client:   client,
		requests: requests,
		window:   window,
	}
}

func (rl *RateLimiter) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get client IP for rate limiting
			clientIP := getClientIP(r)
			key := fmt.Sprintf("rate_limit:%s", clientIP)

			ctx := context.Background()
			
			// Get current count
			count, err := rl.client.Get(ctx, key).Int()
			if err != nil && err != redis.Nil {
				// If Redis is down, allow the request
				next.ServeHTTP(w, r)
				return
			}

			if count >= rl.requests {
				auth.WriteErrorResponse(w, http.StatusTooManyRequests, "Rate limit exceeded")
				return
			}

			// Increment counter
			pipe := rl.client.Pipeline()
			pipe.Incr(ctx, key)
			pipe.Expire(ctx, key, rl.window)
			_, err = pipe.Exec(ctx)
			if err != nil {
				// If Redis is down, allow the request
				next.ServeHTTP(w, r)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// UserSpecificRateLimit creates a rate limiter for specific user actions
func (rl *RateLimiter) UserSpecificRateLimit(action string, requests int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, err := auth.GetUserIDFromContext(r.Context())
			if err != nil {
				auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
				return
			}

			key := fmt.Sprintf("user_rate_limit:%s:%d", action, userID)
			ctx := context.Background()

			// Get current count
			count, err := rl.client.Get(ctx, key).Int()
			if err != nil && err != redis.Nil {
				// If Redis is down, allow the request
				next.ServeHTTP(w, r)
				return
			}

			if count >= requests {
				auth.WriteErrorResponse(w, http.StatusTooManyRequests, 
					fmt.Sprintf("Rate limit exceeded for %s. Max %d requests per %v", action, requests, window))
				return
			}

			// Increment counter
			pipe := rl.client.Pipeline()
			pipe.Incr(ctx, key)
			pipe.Expire(ctx, key, window)
			_, err = pipe.Exec(ctx)
			if err != nil {
				// If Redis is down, allow the request
				next.ServeHTTP(w, r)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// DailyOnDutyLimit enforces 1 on-duty request per student per day
func (rl *RateLimiter) DailyOnDutyLimit() func(http.Handler) http.Handler {
	return rl.UserSpecificRateLimit("on_duty_request", 1, 24*time.Hour)
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	
	// Fall back to RemoteAddr
	return r.RemoteAddr
}
