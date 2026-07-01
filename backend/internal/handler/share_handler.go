package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/middleware"
	"github.com/jinang/mvp-backend/internal/service/share"
)

// ShareHandler exposes /share/* endpoints.
type ShareHandler struct {
	svc *share.Service
}

// NewShareHandler builds a ShareHandler.
func NewShareHandler(svc *share.Service) *ShareHandler {
	return &ShareHandler{svc: svc}
}

// Register mounts share routes on a protected group.
func (h *ShareHandler) Register(g gin.IRouter) {
	g.POST("/share/pouch/:id/poster", h.GeneratePoster)
	g.POST("/share/invite/link", h.GenerateInviteLink)
	g.POST("/share/callback", h.RecordCallback)
	g.GET("/share/invitees", h.GetMyInvitees)
	g.POST("/share/duo/:id/join", h.JoinDuoPouch)
}

func (h *ShareHandler) GeneratePoster(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parseShareID(c)
	if !ok {
		Fail(c, 4001, "invalid pouch id")
		return
	}
	
	channel := c.DefaultQuery("channel", "mp")
	if channel != "mp" && channel != "h5" {
		channel = "mp"
	}
	
	result, err := h.svc.GeneratePoster(c.Request.Context(), uid, id, channel)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	
	OK(c, gin.H{
		"poster_url": result.PosterURL,
		"pouch_id":   result.PouchID,
		"rarity":     result.Rarity,
	})
}

func (h *ShareHandler) GenerateInviteLink(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	var body struct {
		InviteCode string `json:"invite_code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "请提供邀请码")
		return
	}
	
	link, err := h.svc.GenerateInviteLink(c.Request.Context(), uid, body.InviteCode)
	if err != nil {
		switch err {
		case share.ErrInvalidInviteCode:
			Fail(c, 4002, "无效的邀请码")
		default:
			Fail(c, 5000, err.Error())
		}
		return
	}
	
	OK(c, gin.H{
		"invite_link": link,
		"invite_code": body.InviteCode,
	})
}

func (h *ShareHandler) RecordCallback(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	var body struct {
		Kind     string `json:"kind" binding:"required"`
		Channel  string `json:"channel" binding:"required"`
		TargetID string `json:"target_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "参数有误")
		return
	}
	
	// Validate kind
	validKinds := map[string]bool{
		share.KindPouch: true,
		share.KindInvite: true,
		share.KindPoster: true,
	}
	if !validKinds[body.Kind] {
		Fail(c, 4003, "无效的类型")
		return
	}
	
	// Get device hash from headers for anti-fraud
	headers := extractHeaders(c)
	deviceHash := share.GenerateDeviceHash(headers)
	
	// Store device hash in context for potential future use
	c.Set("device_hash", deviceHash)
	
	if err := h.svc.RecordShareCallback(c.Request.Context(), uid, body.Kind, body.Channel, body.TargetID); err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	
	OK(c, gin.H{"recorded": true})
}

func (h *ShareHandler) GetMyInvitees(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	
	invitees, err := h.svc.GetMyInvitees(c.Request.Context(), uid)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	
	OK(c, gin.H{"invitees": invitees, "total": len(invitees)})
}

func (h *ShareHandler) JoinDuoPouch(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parseDuoID(c)
	if !ok {
		Fail(c, 4001, "invalid duo pouch id")
		return
	}
	
	if err := h.svc.JoinDuoPouch(c.Request.Context(), id, uid); err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	
	OK(c, gin.H{
		"joined": true,
		"message": "加入成功，双方各获得 +1 生成配额",
	})
}

func parseShareID(c *gin.Context) (uint, bool) {
	id := c.Param("id")
	var result uint
	_, err := fmt.Sscanf(id, "%d", &result)
	return result, err == nil && result > 0
}

func parseDuoID(c *gin.Context) (uint, bool) {
	id := c.Param("id")
	var result uint
	_, err := fmt.Sscanf(id, "%d", &result)
	return result, err == nil && result > 0
}

func extractHeaders(c *gin.Context) map[string]string {
	headers := make(map[string]string)
	headers["User-Agent"] = c.GetHeader("User-Agent")
	headers["platform"] = c.GetHeader("X-Platform")
	headers["model"] = c.GetHeader("X-Device-Model")
	return headers
}

// ShareMiddleware adds device fingerprint to context for anti-fraud.
func ShareMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		headers := extractHeaders(c)
		deviceHash := share.GenerateDeviceHash(headers)
		c.Set("device_hash", deviceHash)
		c.Next()
	}
}
