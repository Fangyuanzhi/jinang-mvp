package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/middleware"
	"github.com/jinang/mvp-backend/internal/model"
	"github.com/jinang/mvp-backend/internal/service/contact"
)

// ContactHandler exposes /contacts/* endpoints (all JWT-protected).
type ContactHandler struct {
	svc *contact.Service
}

// NewContactHandler builds a ContactHandler.
func NewContactHandler(svc *contact.Service) *ContactHandler {
	return &ContactHandler{svc: svc}
}

// Register mounts contact routes on a JWT-protected group.
func (h *ContactHandler) Register(g gin.IRouter) {
	g.GET("/contacts", h.List)
	g.GET("/contacts/:id", h.Get)
	g.POST("/contacts", h.Create)
	g.PUT("/contacts/:id", h.Update)
	g.DELETE("/contacts/:id", h.Delete)
	g.POST("/contacts/import", h.Import)
	g.PUT("/contacts/:id/notify", h.SetNotify)
}

func (h *ContactHandler) List(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	cs, err := h.svc.List(c.Request.Context(), uid)
	if err != nil {
		Fail(c, 5000, err.Error())
		return
	}
	OK(c, gin.H{"items": cs})
}

func (h *ContactHandler) Get(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parseID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}
	item, err := h.svc.Get(c.Request.Context(), uid, id)
	h.respondContact(c, item, err)
}

func (h *ContactHandler) Create(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	var in contact.ContactInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, 4001, "请求参数有误")
		return
	}
	item, hint, err := h.svc.Create(c.Request.Context(), uid, in)
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"item": item, "hint": hint})
}

func (h *ContactHandler) Update(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parseID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}
	var in contact.ContactInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, 4001, "请求参数有误")
		return
	}
	item, err := h.svc.Update(c.Request.Context(), uid, id, in)
	h.respondContact(c, item, err)
}

func (h *ContactHandler) Delete(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parseID(c)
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

func (h *ContactHandler) Import(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	var body struct {
		Items []contact.ContactInput `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, 4001, "items 不能为空")
		return
	}
	created, updated, err := h.svc.Import(c.Request.Context(), uid, body.Items)
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"created": created, "updated": updated})
}

func (h *ContactHandler) SetNotify(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	id, ok := parseID(c)
	if !ok {
		Fail(c, 4001, "invalid id")
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	_ = c.ShouldBindJSON(&body)
	if err := h.svc.SetNotify(c.Request.Context(), uid, id, body.Enabled); err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"notify_enabled": body.Enabled})
}

func (h *ContactHandler) respondContact(c *gin.Context, item *model.Contact, err error) {
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"item": item})
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func (h *ContactHandler) failBiz(c *gin.Context, err error) {
	if err == contact.ErrNotFound {
		Fail(c, 4040, "联系人不存在")
		return
	}
	if err == contact.ErrNameRequired {
		Fail(c, 4001, "姓名不能为空")
		return
	}
	Fail(c, 5000, err.Error())
}
