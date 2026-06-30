package router

import (
	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/handler"
)

// Register wires every route group onto the engine.
func Register(r *gin.Engine, d *handler.Deps) {
	r.GET("/healthz", handler.Healthz)
	r.GET("/ready", handler.Ready(d))

	api := r.Group("/api/v1")
	{
		// TODO(routes): auth, contacts, calendar, pouch, share, user-center.
		_ = api
	}
}
