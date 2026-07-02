package handler

import (
	"context"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/middleware"
	"github.com/jinang/mvp-backend/internal/service/user"
)

// UserHandler exposes /user/* endpoints.
type UserHandler struct {
	svc         *user.Service
	historySvc  *user.PouchHistoryService
	exportWorker *user.ExportWorker
}

// NewUserHandler builds a UserHandler.
func NewUserHandler(svc *user.Service, historySvc *user.PouchHistoryService, exportWorker *user.ExportWorker) *UserHandler {
	return &UserHandler{
		svc:          svc,
		historySvc:   historySvc,
		exportWorker: exportWorker,
	}
}

// Register mounts user routes on a protected group.
func (h *UserHandler) Register(g gin.IRouter) {
	g.GET("/user/profile", h.GetProfile)
	g.PUT("/user/profile", h.UpdateProfile)
	g.GET("/user/preferences", h.GetPreferences)
	g.PUT("/user/preferences", h.UpdatePreferences)
	g.GET("/user/pouches", h.ListPouches)
	g.POST("/user/pouches/:id/favorite", h.ToggleFavorite)
	g.DELETE("/user/pouches/:id", h.DeletePouch)
	g.GET("/user/quota", h.GetQuotaHistory)
	g.POST("/user/export", h.CreateExport)
	g.GET("/user/export/status", h.GetExportStatus)
	g.POST("/user/cancel-account", h.RequestCancellation)
	g.POST("/user/cancel-account/revoke", h.RevokeCancellation)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	profile, err := h.svc.GetProfile(c.Request.Context(), uid)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	OK(c, profile)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	var body user.ProfileUpdate
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "参数有误")
		return
	}

	if err := h.svc.UpdateProfile(c.Request.Context(), uid, body); err != nil {
		switch err {
		case user.ErrInvalidNickname:
			Fail(c, 4002, "昵称过长")
		default:
			Fail(c, 5000, err.Error())
		}
		return
	}

	OK(c, gin.H{"updated": true})
}

func (h *UserHandler) GetPreferences(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	prefs, err := h.svc.GetPreferences(c.Request.Context(), uid)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	OK(c, prefs)
}

func (h *UserHandler) UpdatePreferences(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	var body user.PreferencesUpdate
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "参数有误")
		return
	}

	if err := h.svc.UpdatePreferences(c.Request.Context(), uid, body); err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	OK(c, gin.H{"updated": true})
}

func (h *UserHandler) ListPouches(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	kind := c.Query("kind")
	status := c.Query("status")
	page := parsePage(c.DefaultQuery("page", "1"))
	pageSize := parsePageSize(c.DefaultQuery("page_size", "20"))

	items, total, err := h.historySvc.ListPouches(c.Request.Context(), uid, kind, status, page, pageSize)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	OK(c, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *UserHandler) ToggleFavorite(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	pouchID, ok := parseUserPouchID(c)
	if !ok {
		Fail(c, 4001, "invalid pouch id")
		return
	}

	isFav, err := h.historySvc.ToggleFavorite(c.Request.Context(), uid, pouchID)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	OK(c, gin.H{"is_favorite": isFav})
}

func (h *UserHandler) DeletePouch(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	pouchID, ok := parseUserPouchID(c)
	if !ok {
		Fail(c, 4001, "invalid pouch id")
		return
	}

	if err := h.historySvc.DeletePouch(c.Request.Context(), uid, pouchID); err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	OK(c, gin.H{"deleted": true})
}

func (h *UserHandler) GetQuotaHistory(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	page := parsePage(c.DefaultQuery("page", "1"))
	pageSize := parsePageSize(c.DefaultQuery("page_size", "20"))

	items, total, err := h.svc.GetQuotaHistory(c.Request.Context(), uid, page, pageSize)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	OK(c, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *UserHandler) CreateExport(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	var body struct {
		Format string `json:"format"` // json or csv
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		body.Format = "json" // default
	}

	job, err := h.svc.CreateExportJob(c.Request.Context(), uid, body.Format)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}

	// Trigger async processing (in production, this would be a queue)
	go func() {
		ctx := context.Background()
		h.exportWorker.ProcessJob(ctx, job.ID)
	}()

	OK(c, gin.H{
		"job_id": job.ID,
		"status": job.Status,
	})
}

func (h *UserHandler) GetExportStatus(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	jobID := parseExportJobID(c.Query("job_id"))
	if jobID == 0 {
		// List recent jobs
		jobs, err := h.svc.ListExportJobs(c.Request.Context(), uid, 10)
		if err != nil {
			Fail(c, 5000, err.Error())
			return
		}
		OK(c, gin.H{"jobs": jobs})
		return
	}

	job, err := h.svc.GetExportStatus(c.Request.Context(), jobID, uid)
	if err != nil {
		Fail(c, 4040, "export job not found")
		return
	}

	result := gin.H{
		"id":         job.ID,
		"status":     job.Status,
		"format":     job.Format,
		"created_at": job.CreatedAt,
	}

	if job.Status == "completed" {
		result["oss_url"] = job.OSSURL
		result["expires_at"] = job.ExpiresAt
		result["file_size"] = job.FileSize
	} else if job.Status == "failed" {
		result["error"] = job.ErrorMsg
	}

	OK(c, result)
}

func (h *UserHandler) RequestCancellation(c *gin.Context) {
	uid := middleware.UIDFrom(c)

	if err := h.svc.RequestCancellation(c.Request.Context(), uid); err != nil {
		switch err {
		case user.ErrAlreadyCancelled:
			Fail(c, 4003, "已提交注销申请")
		default:
			Fail(c, 5000, err.Error())
		}
		return
	}

	OK(c, gin.H{
		"cancel_requested": true,
		"message":          "账号将在7天后永久删除，期间可撤销",
		"revoke_before":    time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
	})
}

func (h *UserHandler) RevokeCancellation(c *gin.Context) {
	uid := middleware.UIDFrom(c)

	if err := h.svc.RevokeCancellation(c.Request.Context(), uid); err != nil {
		switch err {
		case user.ErrNotInCancellation:
			Fail(c, 4004, "未提交注销申请")
		case user.ErrCancellationExpired:
			Fail(c, 4005, "注销申请已过期，无法撤销")
		default:
			Fail(c, 5000, err.Error())
		}
		return
	}

	OK(c, gin.H{
		"cancel_revoked": true,
		"message":        "账号注销已撤销",
	})
}

func parsePage(s string) int {
	n, _ := strconv.Atoi(s)
	if n < 1 {
		return 1
	}
	return n
}

func parsePageSize(s string) int {
	n, _ := strconv.Atoi(s)
	if n < 1 || n > 100 {
		return 20
	}
	return n
}

func parseUserPouchID(c *gin.Context) (uint, bool) {
	id := c.Param("id")
	n, err := strconv.ParseUint(id, 10, 64)
	return uint(n), err == nil && n > 0
}

func parseExportJobID(s string) uint {
	n, _ := strconv.ParseUint(s, 10, 64)
	return uint(n)
}
