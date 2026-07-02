package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/middleware"
	"github.com/jinang/mvp-backend/internal/service/event"
)

// EventHandler exposes event tracking endpoints.
type EventHandler struct {
	svc *event.Service
}

// NewEventHandler builds an EventHandler.
func NewEventHandler(svc *event.Service) *EventHandler {
	return &EventHandler{svc: svc}
}

// Register mounts event routes.
func (h *EventHandler) Register(g gin.IRouter) {
	// Public endpoint for anonymous events (page_view, etc.)
	g.POST("/events/batch", h.TrackBatch)
	// Protected admin metrics
	g.GET("/admin/metrics", h.GetMetrics)
}

// TrackBatchRequest represents a batch of events.
type TrackBatchRequest struct {
	Events []event.EventInput `json:"events" binding:"required,dive"`
	AnonID string             `json:"anon_id,omitempty"`
}

func (h *EventHandler) TrackBatch(c *gin.Context) {
	var body TrackBatchRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "参数有误")
		return
	}

	// Get user ID from JWT if available
	var userID *uint
	if uid, exists := c.Get(middleware.ContextKeyUID); exists {
		if id, ok := uid.(uint); ok {
			userID = &id
		}
	}

	// Get IP and UA
	ip := c.ClientIP()
	if ip == "" {
		ip = c.GetHeader("X-Forwarded-For")
		if ip == "" {
			ip = c.GetHeader("X-Real-IP")
		}
	}
	ua := c.GetHeader("User-Agent")

	// Fill in missing fields
	for i := range body.Events {
		if body.Events[i].UserID == nil && userID != nil {
			body.Events[i].UserID = userID
		}
		if body.Events[i].AnonID == "" {
			body.Events[i].AnonID = body.AnonID
		}
		if body.Events[i].IP == "" {
			body.Events[i].IP = ip
		}
		if body.Events[i].UA == "" {
			body.Events[i].UA = ua
		}
		if body.Events[i].TS == 0 {
			body.Events[i].TS = time.Now().UnixMilli()
		}
	}

	if err := h.svc.TrackBatch(c.Request.Context(), body.Events); err != nil {
		Fail(c, 5000, "上报失败")
		return
	}

	OK(c, gin.H{"tracked": len(body.Events)})
}

// GetMetrics returns aggregated metrics (internal use).
func (h *EventHandler) GetMetrics(c *gin.Context) {
	metric := c.Query("metric")
	if metric == "" {
		metric = "event_count"
	}

	fromStr := c.Query("from")
	toStr := c.Query("to")

	// Default to last 7 days
	now := time.Now()
	from := now.AddDate(0, 0, -7)
	to := now

	if fromStr != "" {
		if t, err := time.Parse("2006-01-02", fromStr); err == nil {
			from = t
		}
	}
	if toStr != "" {
		if t, err := time.Parse("2006-01-02", toStr); err == nil {
			to = t.Add(24 * time.Hour)
		}
	}

	data, err := h.svc.QueryMetrics(c.Request.Context(), metric, from, to)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	OK(c, gin.H{
		"metric": metric,
		"from":   from.Format("2006-01-02"),
		"to":     to.Format("2006-01-02"),
		"data":   data,
	})
}
