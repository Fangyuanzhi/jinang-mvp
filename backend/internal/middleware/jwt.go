package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/service/auth"
)

// JWT enforces a Bearer token. On success it stores the *auth.Claims in the
// context under "claims" and the uid under "uid". Failures abort with 401.
func JWT(parse func(string) (*auth.Claims, error), revoked func(context.Context, string) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		if raw == "" || !strings.HasPrefix(raw, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": auth.CodeUnauthorized, "msg": "未登录", "data": nil})
			return
		}
		token := strings.TrimPrefix(raw, "Bearer ")
		claims, err := parse(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": auth.CodeTokenExpired, "msg": "token 无效或已过期", "data": nil})
			return
		}
		if revoked != nil && revoked(c.Request.Context(), claims.JTI) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": auth.CodeTokenRevoked, "msg": "token 已注销", "data": nil})
			return
		}
	c.Set("claims", claims)
	c.Set(ContextKeyUID, claims.UID)
	c.Next()
}
}

// UIDFrom extracts the authenticated uid from the context, or 0 if absent.
func UIDFrom(c *gin.Context) uint {
	if v, ok := c.Get("uid"); ok {
		if uid, ok2 := v.(uint); ok2 {
			return uid
		}
	}
	return 0
}
