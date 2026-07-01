package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/event"
	"github.com/jinang/mvp-backend/internal/middleware"
	"github.com/jinang/mvp-backend/internal/model"
	"github.com/jinang/mvp-backend/internal/service/node"
)

// NodeHandler exposes /nodes/* endpoints.
type NodeHandler struct {
	svc *node.Service
}

// NewNodeHandler builds a NodeHandler.
func NewNodeHandler(svc *node.Service) *NodeHandler {
	return &NodeHandler{svc: svc}
}

// Register mounts node routes on a JWT-protected group.
func (h *NodeHandler) Register(g gin.IRouter) {
	g.GET("/nodes", h.List)
	g.GET("/nodes/types", h.Types)
	g.POST("/nodes", h.Create)
	g.PUT("/nodes/:id", h.Update)
	g.DELETE("/nodes/:id", h.Delete)
}

func (h *NodeHandler) List(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	start := c.Query("start")
	end := c.Query("end")
	view := c.Query("view") // month | week
	nodeType := c.Query("type")

	// Normalize range from view if start/end not provided
	if start == "" || end == "" {
		ref := time.Now()
		if view == "" {
			view = "month"
		}
		start, end = node.ParseDateRange(view, ref)
	}

	nodes, err := h.svc.ListByRange(c.Request.Context(), uid, start, end, nodeType)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	OK(c, gin.H{"items": nodes, "start": start, "end": end})
}

func (h *NodeHandler) Types(c *gin.Context) {
	OK(c, gin.H{"items": h.svc.Types()})
}

func (h *NodeHandler) Create(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	var in node.NodeInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, 4001, "请求参数有误")
		return
	}
	n, err := h.svc.Create(c.Request.Context(), uid, in)
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"item": n})
}

func (h *NodeHandler) Update(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parseNodeID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}
	var in node.NodeInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, 4001, "请求参数有误")
		return
	}
	n, err := h.svc.Update(c.Request.Context(), uid, id, in)
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"item": n})
}

func (h *NodeHandler) Delete(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parseNodeID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), uid, id); err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}

func (h *NodeHandler) failBiz(c *gin.Context, err error) {
	switch err {
	case node.ErrNotFound:
		Fail(c, 4040, "节点不存在")
	case node.ErrTitleEmpty:
		Fail(c, 4001, "标题不能为空")
	case node.ErrDateEmpty:
		Fail(c, 4001, "日期不能为空")
	case node.ErrInvalidType:
		Fail(c, 4001, "无效的节点类型")
	default:
		Fail(c, 5000, err.Error())
	}
}

func parseNodeID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

// NodePouchSubscriber listens to node events to create pending pouches.
type NodePouchSubscriber struct {
	db  *gorm.DB
	log Logger
}

// Logger interface matches structured loggers.
type Logger interface {
	Error(msg string, fields ...interface{})
}

// ZapLoggerAdapter wraps *zap.Logger to match Logger interface.
type ZapLoggerAdapter struct {
	*zap.Logger
}

// Error implements Logger.Error.
func (a *ZapLoggerAdapter) Error(msg string, fields ...interface{}) {
	fs := make([]zap.Field, 0, len(fields)/2)
	for i := 0; i < len(fields)-1; i += 2 {
		key, ok := fields[i].(string)
		if !ok {
			continue
		}
		fs = append(fs, zap.Any(key, fields[i+1]))
	}
	a.Logger.Error(msg, fs...)
}

// NewNodePouchSubscriber creates a subscriber that generates pouches for user nodes.
func NewNodePouchSubscriber(db *gorm.DB, log Logger) *NodePouchSubscriber {
	return &NodePouchSubscriber{db: db, log: log}
}

// Register subscribes to node events.
func (s *NodePouchSubscriber) Register(bus *event.Bus) {
	bus.Subscribe(node.TopicCreated, s.onCreated)
	bus.Subscribe(node.TopicUpdated, s.onUpdated)
}

func (s *NodePouchSubscriber) onCreated(e event.Event) {
	n := e.Payload.(*model.CalendarNode)
	if n.UserID == 0 || n.NodeDate == "" {
		return
	}
	// Create a pending pouch for this node
	expiresAt, err := time.Parse("2006-01-02", n.NodeDate)
	if err != nil {
		s.log.Error("parse node date for pouch", "node_id", n.ID, "date", n.NodeDate)
		return
	}
	// Lead days: reminder is triggered LeadDays before the node date
	// Pouch expires on the node date itself
	pouch := model.Pouch{
		UserID:    n.UserID,
		Kind:      "node",
		Rarity:    "normal",
		SourceID:  strconv.FormatUint(uint64(n.ID), 10),
		Title:     n.Title,
		Status:    "pending",
		ExpiresAt: &expiresAt,
	}
	if err := s.db.Create(&pouch).Error; err != nil {
		s.log.Error("create pouch from node", "node_id", n.ID, "err", err)
	}
}

func (s *NodePouchSubscriber) onUpdated(e event.Event) {
	n := e.Payload.(*model.CalendarNode)
	// Update associated pouch if exists (sync title/date)
	if n.UserID == 0 {
		return
	}
	sourceID := strconv.FormatUint(uint64(n.ID), 10)
	updates := map[string]any{}
	if n.Title != "" {
		updates["title"] = n.Title
	}
	if n.NodeDate != "" {
		expiresAt, err := time.Parse("2006-01-02", n.NodeDate)
		if err == nil {
			updates["expires_at"] = expiresAt
		}
	}
	if len(updates) > 0 {
		if err := s.db.Model(&model.Pouch{}).
			Where("kind = ? AND source_id = ? AND user_id = ?", "node", sourceID, n.UserID).
			Updates(updates).Error; err != nil {
			s.log.Error("update pouch from node", "node_id", n.ID, "err", err)
		}
	}
}
