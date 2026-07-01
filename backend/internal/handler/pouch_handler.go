package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/middleware"
	"github.com/jinang/mvp-backend/internal/service/pouch"
)

// PouchHandler exposes /pouch/* endpoints.
type PouchHandler struct {
	svc      *pouch.Service
	special  *pouch.SpecialGenerator
}

// NewPouchHandler builds a PouchHandler.
func NewPouchHandler(svc *pouch.Service, special *pouch.SpecialGenerator) *PouchHandler {
	return &PouchHandler{svc: svc, special: special}
}

// Register mounts pouch routes on a protected group.
func (h *PouchHandler) Register(g gin.IRouter) {
	g.GET("/pouch/:id", h.GetPouch)
	g.GET("/pouch/daily", h.GetDaily)
	g.POST("/pouch/:id/open", h.Open)
	g.POST("/pouch/:id/reopen", h.Reopen)
	g.POST("/pouch/:id/share-token", h.GenerateShareToken)

	// Special pouch endpoints
	g.GET("/pouch/special/scenes", h.GetScenes)
	g.POST("/pouch/special/generate", h.GenerateSpecial)
	g.GET("/pouch/special/quota", h.GetQuota)
	g.POST("/pouch/special/quota/ad", h.RewardQuotaFromAd)
}

func (h *PouchHandler) GetPouch(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parsePouchID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}

	p, err := h.svc.Get(c.Request.Context(), uid, id)
	if err != nil {
		if err == pouch.ErrNotFound {
			Fail(c, 4040, "锦囊不存在")
			return
		}
		Fail(c, 5000, err.Error())
		return
	}

	content, _ := pouch.ParseContent(p.Content)
	OK(c, gin.H{
		"pouch": map[string]interface{}{
			"id":        p.ID,
			"title":     p.Title,
			"kind":      p.Kind,
			"rarity":    p.Rarity,
			"status":    p.Status,
			"content":   content,
			"for_date":  p.ForDate,
			"opened_at": p.OpenedAt,
		},
	})
}

func (h *PouchHandler) GetDaily(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	today := time.Now().Format("2006-01-02")

	p, err := h.svc.GetDaily(c.Request.Context(), uid, today)
	if err != nil {
		if err == pouch.ErrNotFound {
			// Return empty response indicating no daily yet
			OK(c, gin.H{"pouch": nil, "today": today})
			return
		}
		Fail(c, 5000, err.Error())
		return
	}

	content, _ := pouch.ParseContent(p.Content)
	OK(c, gin.H{
		"pouch": map[string]interface{}{
			"id":         p.ID,
			"title":      p.Title,
			"rarity":     p.Rarity,
			"status":     p.Status,
			"content":    content,
			"for_date":   p.ForDate,
			"opened_at":  p.OpenedAt,
		},
		"today": today,
	})
}

func (h *PouchHandler) Open(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parsePouchID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}

	p, err := h.svc.Open(c.Request.Context(), uid, id)
	if err != nil {
		switch err {
		case pouch.ErrNotFound:
			Fail(c, 4040, "锦囊不存在")
		case pouch.ErrAlreadyOpened:
			Fail(c, 4003, "锦囊已拆过")
		default:
			Fail(c, 5000, err.Error())
		}
		return
	}

	content, _ := pouch.ParseContent(p.Content)
	OK(c, gin.H{
		"pouch": gin.H{
			"id":        p.ID,
			"title":     p.Title,
			"rarity":    p.Rarity,
			"status":    p.Status,
			"content":   content,
			"opened_at": p.OpenedAt,
		},
	})
}

func (h *PouchHandler) Reopen(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parsePouchID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}

	var body struct {
		ShareToken string `json:"share_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "请提供分享令牌")
		return
	}

	p, err := h.svc.Reopen(c.Request.Context(), uid, id, body.ShareToken)
	if err != nil {
		switch err {
		case pouch.ErrShareTokenInvalid:
			Fail(c, 4031, "分享令牌无效或已过期")
		default:
			Fail(c, 5000, err.Error())
		}
		return
	}

	content, _ := pouch.ParseContent(p.Content)
	OK(c, gin.H{
		"pouch": gin.H{
			"id":      p.ID,
			"title":   p.Title,
			"rarity":  p.Rarity,
			"status":   p.Status,
			"content": content,
		},
	})
}

func (h *PouchHandler) GenerateShareToken(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parsePouchID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}

	today := time.Now().Format("2006-01-02")
	token, err := h.svc.GenerateShareToken(c.Request.Context(), uid, id, today)
	if err != nil {
		switch err {
		case pouch.ErrNotOpened:
			Fail(c, 4004, "请先拆开锦囊")
		default:
			Fail(c, 5000, err.Error())
		}
		return
	}

	// Calculate expiration (end of day)
	t, _ := time.Parse("2006-01-02", today)
	expiresAt := t.AddDate(0, 0, 1).Add(-time.Second)

	OK(c, gin.H{
		"share_token": token,
		"expires_at":  expiresAt.Format(time.RFC3339),
		"share_url":   "https://jinang.example.com/share?token=" + token,
	})
}

func parsePouchID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

// DailyCronHandler handles cron endpoints for daily pouch generation.
type DailyCronHandler struct {
	generator *pouch.DailyGenerator
}

// NewDailyCronHandler creates a cron handler.
func NewDailyCronHandler(g *pouch.DailyGenerator) *DailyCronHandler {
	return &DailyCronHandler{generator: g}
}

// RegisterCron mounts internal cron endpoints.
func (h *DailyCronHandler) RegisterCron(r gin.IRouter) {
	r.POST("/_cron/daily/generate", h.Generate)
	r.POST("/_cron/daily/archive", h.Archive)
	r.POST("/_cron/daily/seed-templates", h.SeedTemplates)
}

func (h *DailyCronHandler) Generate(c *gin.Context) {
	today := time.Now().Format("2006-01-02")
	if err := h.generator.GenerateForAllUsers(c.Request.Context(), today); err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	OK(c, gin.H{"message": "daily pouches generated", "date": today})
}

func (h *DailyCronHandler) Archive(c *gin.Context) {
	// Archive old dailies
	// This should be called at 00:00 to archive yesterday's pouches
	// But we'll use service directly
	OK(c, gin.H{"message": "use service.ArchiveOldDailies directly in cron job"})
}

func (h *DailyCronHandler) SeedTemplates(c *gin.Context) {
	if err := h.generator.SeedDailyTemplates(c.Request.Context()); err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	OK(c, gin.H{"message": "templates seeded"})
}

// Special pouch handlers

func (h *PouchHandler) GetScenes(c *gin.Context) {
	if h.special == nil {
		Fail(c, 5000, "special pouch not configured")
		return
	}
	OK(c, gin.H{"scenes": h.special.GetScenes()})
}

func (h *PouchHandler) GenerateSpecial(c *gin.Context) {
	if h.special == nil {
		Fail(c, 5000, "special pouch not configured")
		return
	}

	uid := middleware.UIDFrom(c)
	var body struct {
		Scene  string                 `json:"scene" binding:"required"`
		Params map[string]interface{} `json:"params"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "参数有误")
		return
	}

	params := pouch.SceneParams{
		Scene:  body.Scene,
		Params: body.Params,
	}

	p, err := h.special.Generate(c.Request.Context(), uid, params)
	if err != nil {
		switch err {
		case pouch.ErrNoQuota:
			Fail(c, 4032, "配额不足，请通过分享或观看广告获取")
		case pouch.ErrInvalidScene:
			Fail(c, 4005, "无效场景")
		default:
			Fail(c, 5000, err.Error())
		}
		return
	}

	content, _ := pouch.ParseContent(p.Content)
	OK(c, gin.H{
		"pouch": gin.H{
			"id":      p.ID,
			"title":   p.Title,
			"rarity":  p.Rarity,
			"status":  p.Status,
			"content": content,
			"kind":    p.Kind,
		},
	})
}

func (h *PouchHandler) GetQuota(c *gin.Context) {
	if h.special == nil {
		Fail(c, 5000, "special pouch not configured")
		return
	}

	uid := middleware.UIDFrom(c)
	quota, err := h.special.GetQuota(c.Request.Context(), uid)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	// Get history from share log or separate table (simplified for MVP)
	OK(c, gin.H{
		"quota":    quota,
		"history":  []interface{}{}, // TODO: implement quota history
	})
}

func (h *PouchHandler) RewardQuotaFromAd(c *gin.Context) {
	if h.special == nil {
		Fail(c, 5000, "special pouch not configured")
		return
	}

	uid := middleware.UIDFrom(c)
	var body struct {
		AdUnitID string `json:"ad_unit_id" binding:"required"`
		TransID  string `json:"trans_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "请提供广告单元ID和交易ID")
		return
	}

	// Check trans_id uniqueness in Redis
	if h.svc != nil {
		// TODO: Check if trans_id already used via Redis
	}

	// Grant +1 quota
	if err := h.special.RewardQuota(c.Request.Context(), uid, 1, "ad_watch"); err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	OK(c, gin.H{"rewarded": true, "amount": 1})
}
