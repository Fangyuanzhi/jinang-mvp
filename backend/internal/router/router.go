package router

import (
	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/handler"
	"github.com/jinang/mvp-backend/internal/middleware"
)

// Register wires every route group onto the engine.
func Register(r *gin.Engine, d *handler.Deps) {
	r.GET("/healthz", handler.Healthz)
	r.GET("/ready", handler.Ready(d))

	api := r.Group("/api/v1")

	// Protected sub-tree: requires a valid JWT.
	protected := api.Group("")
	if d.JWT != nil && d.AuthSvc != nil {
		protected.Use(middleware.JWT(d.JWT.Parse, d.AuthSvc.IsRevoked))
	}

	// Auth endpoints (public login + protected bind/session).
	if d.AuthSvc != nil {
		ah := handler.NewAuthHandler(d.AuthSvc, d.JWT)
		ah.Register(api, protected)
	}

	// Contact endpoints (all protected).
	if d.Contact != nil {
		handler.NewContactHandler(d.Contact).Register(protected)
	}

	// Calendar node endpoints (all protected).
	if d.Node != nil {
		handler.NewNodeHandler(d.Node).Register(protected)
	}

	// Pouch endpoints (all protected).
	if d.Pouch != nil {
		handler.NewPouchHandler(d.Pouch, d.Special).Register(protected)
	}

	// Share endpoints (all protected).
	if d.Share != nil {
		handler.NewShareHandler(d.Share).Register(protected)
	}

	// User center endpoints (all protected).
	if d.User != nil && d.UserHistory != nil {
		handler.NewUserHandler(d.User, d.UserHistory, d.ExportWorker).Register(protected)
	}

	// Event tracking endpoints (allow anonymous tracking).
	if d.Event != nil {
		// Create a group that doesn't require auth
		tracking := api.Group("")
		handler.NewEventHandler(d.Event).Register(tracking)
	}

	// Apply rate limiting middleware
	if d.RDB != nil {
		limits := middleware.DefaultLimits()
		api.Use(middleware.NewEndpointLimiter(d.RDB, limits))
	}

	// Apply signature middleware for critical endpoints
	signConfig := middleware.DefaultSignConfig()
	r.Use(middleware.SignMiddleware(signConfig))
}
