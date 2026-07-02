// Package middleware provides HTTP middleware.
package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// SignConfig configures API request signing.
type SignConfig struct {
	Secret      string
	HeaderName  string
	ExpireAfter time.Duration
}

// DefaultSignConfig returns default signing configuration.
func DefaultSignConfig() SignConfig {
	return SignConfig{
		Secret:      "your-app-secret-change-in-production", // TODO: load from env
		HeaderName:  "X-Sign",
		ExpireAfter: 5 * time.Minute,
	}
}

// SignMiddleware validates request signatures.
func SignMiddleware(config SignConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip GET requests and non-critical endpoints
		if c.Request.Method == http.MethodGet {
			c.Next()
			return
		}

		// Get signature from header
		sig := c.GetHeader(config.HeaderName)
		if sig == "" {
			// For non-critical POST endpoints, allow without signature
			if !isCriticalEndpoint(c.FullPath()) {
				c.Next()
				return
			}
			c.JSON(http.StatusForbidden, gin.H{
				"code": 4031,
				"msg":  "请求缺少签名",
			})
			c.Abort()
			return
		}

		// Get timestamp from header or query
		tsStr := c.GetHeader("X-Timestamp")
		if tsStr == "" {
			tsStr = c.Query("_t")
		}
		if tsStr == "" {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 4032,
				"msg":  "请求缺少时间戳",
			})
			c.Abort()
			return
		}

		ts, err := strconv.ParseInt(tsStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 4033,
				"msg":  "无效的时间戳",
			})
			c.Abort()
			return
		}

		// Check timestamp freshness
		now := time.Now().Unix()
		if abs(now-ts) > int64(config.ExpireAfter.Seconds()) {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 4034,
				"msg":  "请求已过期",
			})
			c.Abort()
			return
		}

		// Calculate expected signature
		expected := calculateSign(c, config.Secret, tsStr)

		// Compare signatures (constant time)
		if !hmac.Equal([]byte(sig), []byte(expected)) {
			c.JSON(http.StatusForbidden, gin.H{
				"code": 4035,
				"msg":  "签名验证失败",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func calculateSign(c *gin.Context, secret, ts string) string {
	method := c.Request.Method
	path := c.FullPath()
	if path == "" {
		path = c.Request.URL.Path
	}

	// Build sign string: METHOD + path + timestamp + body_hash (simplified)
	// For MVP, we use a simplified signature without body hash
	signStr := fmt.Sprintf("%s|%s|%s", method, path, ts)

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(signStr))
	return hex.EncodeToString(h.Sum(nil))
}

func isCriticalEndpoint(path string) bool {
	critical := []string{
		"/api/v1/user/cancel-account",
		"/api/v1/admin/:admin",
	}
	for _, p := range critical {
		if path == p {
			return true
		}
	}
	return false
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// SignRequest creates a signature for client-side use.
func SignRequest(method, path, secret string, ts int64) string {
	signStr := fmt.Sprintf("%s|%s|%d", method, path, ts)
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(signStr))
	return hex.EncodeToString(h.Sum(nil))
}
