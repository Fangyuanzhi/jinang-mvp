package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// OK responds with a success envelope.
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": data})
}

// Fail responds with a business error.
func Fail(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, gin.H{"code": code, "msg": msg, "data": nil})
}

// FailHTTP responds with a non-200 status (for validation errors).
func FailHTTP(c *gin.Context, status, code int, msg string) {
	c.JSON(status, gin.H{"code": code, "msg": msg, "data": nil})
}
