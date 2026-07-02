// Package middleware provides HTTP middleware.
package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimiter implements token bucket rate limiting using Redis.
type RateLimiter struct {
	rdb        *redis.Client
	window     time.Duration
	maxRequest int
}

// NewRateLimiter creates a rate limiter.
func NewRateLimiter(rdb *redis.Client, window time.Duration, maxRequest int) *RateLimiter {
	return &RateLimiter{
		rdb:        rdb,
		window:     window,
		maxRequest: maxRequest,
	}
}

// Middleware returns a Gin middleware for rate limiting.
// Key can be "ip" (by IP), "user" (by user ID), or "combined" (IP+user).
func (rl *RateLimiter) Middleware(keyType string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := rl.getKey(c, keyType)
		if key == "" {
			// No key to rate limit by, allow request
			c.Next()
			return
		}

		allowed, remaining, err := rl.allow(c.Request.Context(), key)
		if err != nil {
			// Redis error: allow but log
			c.Next()
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", rl.maxRequest))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		if !allowed {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code": 4290,
				"msg":  "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (rl *RateLimiter) getKey(c *gin.Context, keyType string) string {
	switch keyType {
	case "ip":
		ip := c.ClientIP()
		if ip == "" {
			ip = c.GetHeader("X-Forwarded-For")
		}
		return fmt.Sprintf("ratelimit:ip:%s", ip)
	case "user":
		if uid, exists := c.Get(ContextKeyUID); exists {
			return fmt.Sprintf("ratelimit:user:%v", uid)
		}
		return ""
	case "combined":
		ip := c.ClientIP()
		if ip == "" {
			ip = c.GetHeader("X-Forwarded-For")
		}
		if uid, exists := c.Get(ContextKeyUID); exists {
			return fmt.Sprintf("ratelimit:combined:%v:%s", uid, ip)
		}
		return fmt.Sprintf("ratelimit:ip:%s", ip)
	default:
		return ""
	}
}

func (rl *RateLimiter) allow(ctx context.Context, key string) (bool, int, error) {
	pipe := rl.rdb.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, rl.window)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return true, 0, err
	}

	count := incr.Val()
	remaining := rl.maxRequest - int(count)
	if remaining < 0 {
		remaining = 0
	}

	return count <= int64(rl.maxRequest), remaining, nil
}

// PerEndpointLimit defines rate limits for specific endpoints.
type PerEndpointLimit struct {
	Path       string
	Window     time.Duration
	MaxRequest int
	KeyType    string
}

// NewEndpointLimiter creates middleware with per-endpoint limits.
func NewEndpointLimiter(rdb *redis.Client, limits []PerEndpointLimit) gin.HandlerFunc {
	limiters := make(map[string]*RateLimiter)
	for _, l := range limits {
		limiters[l.Path] = NewRateLimiter(rdb, l.Window, l.MaxRequest)
	}

	return func(c *gin.Context) {
		path := c.FullPath()
		limiter, exists := limiters[path]
		if !exists {
			c.Next()
			return
		}

		middleware := limiter.Middleware(limiters[path].getKeyTypeFromLimits(limits, path))
		middleware(c)
	}
}

func (rl *RateLimiter) getKeyTypeFromLimits(limits []PerEndpointLimit, path string) string {
	for _, l := range limits {
		if l.Path == path {
			return l.KeyType
		}
	}
	return "ip"
}

// DefaultLimits provides default rate limit rules.
func DefaultLimits() []PerEndpointLimit {
	return []PerEndpointLimit{
		// SMS send: 5 per minute per IP
		{Path: "/api/v1/auth/sms/send", Window: time.Minute, MaxRequest: 5, KeyType: "ip"},
		// Special pouch generate: 10 per minute per user
		{Path: "/api/v1/pouch/special/generate", Window: time.Minute, MaxRequest: 10, KeyType: "user"},
		// Share callback: 30 per minute per user
		{Path: "/api/v1/share/callback", Window: time.Minute, MaxRequest: 30, KeyType: "user"},
	}
}
