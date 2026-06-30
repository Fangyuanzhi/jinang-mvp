package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Healthz is a liveness probe.
func Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Ready is a readiness probe (TODO: check db/redis connectivity).
func Ready(d *Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO(ready): ping db and redis; return 503 if any fails.
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}
