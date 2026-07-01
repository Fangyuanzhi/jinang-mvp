package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/jinang/mvp-backend/internal/middleware"
	"github.com/jinang/mvp-backend/internal/service/auth"
)

// AuthHandler exposes the /auth/* endpoints.
type AuthHandler struct {
	svc auth.AuthService
	jwt auth.JWTService
}

// NewAuthHandler builds an AuthHandler.
func NewAuthHandler(svc auth.AuthService, jwt auth.JWTService) *AuthHandler {
	return &AuthHandler{svc: svc, jwt: jwt}
}

// Register mounts auth routes on r. protected attaches JWT middleware first.
func (h *AuthHandler) Register(r gin.IRouter, protected gin.IRouter) {
	authGrp := r.Group("/auth")
	{
		authGrp.POST("/wx/mp/login", h.WxMpLogin)
		authGrp.POST("/wx/h5/qrcode", h.WxH5QrCode)
		authGrp.GET("/wx/h5/callback", h.WxH5Callback)
		authGrp.POST("/sms/send", h.SmsSend)
		authGrp.POST("/sms/login", h.SmsLogin)
		authGrp.POST("/password/login", h.PasswordLogin)
	}
	pauth := protected.Group("/auth")
	{
		pauth.POST("/bind/phone", h.BindPhone)
		pauth.POST("/bind/wechat", h.BindWeChat)
		pauth.POST("/logout", h.Logout)
		pauth.GET("/me", h.Me)
	}
}

// ---- wechat ----

func (h *AuthHandler) WxMpLogin(c *gin.Context) {
	var req struct{ Code string `json:"code" binding:"required"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, auth.CodeInvalidInput, "code 不能为空")
		return
	}
	res, err := h.svc.LoginByWeChatMP(c.Request.Context(), req.Code)
	h.respond(c, res, err)
}

func (h *AuthHandler) WxH5QrCode(c *gin.Context) {
	ticket, u, err := h.svc.StartWeChatH5QrCode(c.Request.Context())
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"ticket": ticket, "url": u})
}

func (h *AuthHandler) WxH5Callback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		Fail(c, auth.CodeInvalidInput, "code 不能为空")
		return
	}
	res, err := h.svc.LoginByWeChatH5(c.Request.Context(), code)
	h.respond(c, res, err)
}

// ---- sms / password ----

func (h *AuthHandler) SmsSend(c *gin.Context) {
	var req struct{ Phone string `json:"phone" binding:"required"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, auth.CodeInvalidInput, "手机号不能为空")
		return
	}
	if err := h.svc.SendSms(c.Request.Context(), req.Phone, c.ClientIP()); err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, gin.H{"sent": true})
}

func (h *AuthHandler) SmsLogin(c *gin.Context) {
	var req struct {
		Phone      string `json:"phone" binding:"required"`
		Code       string `json:"code" binding:"required"`
		InviteCode string `json:"invite_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, auth.CodeInvalidInput, "手机号与验证码不能为空")
		return
	}
	res, err := h.svc.LoginBySms(c.Request.Context(), req.Phone, req.Code, req.InviteCode)
	h.respond(c, res, err)
}

func (h *AuthHandler) PasswordLogin(c *gin.Context) {
	var req struct {
		Phone    string `json:"phone" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, auth.CodeInvalidInput, "手机号与密码不能为空")
		return
	}
	res, err := h.svc.LoginByPassword(c.Request.Context(), req.Phone, req.Password)
	h.respond(c, res, err)
}

// ---- bind / session (protected) ----

func (h *AuthHandler) BindPhone(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	if uid == 0 {
		FailHTTP(c, 401, auth.CodeUnauthorized, "未登录")
		return
	}
	var req struct {
		Phone string `json:"phone" binding:"required"`
		Code  string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, auth.CodeInvalidInput, "手机号与验证码不能为空")
		return
	}
	p, err := h.svc.BindPhone(c.Request.Context(), uid, req.Phone, req.Code)
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, p)
}

func (h *AuthHandler) BindWeChat(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	if uid == 0 {
		FailHTTP(c, 401, auth.CodeUnauthorized, "未登录")
		return
	}
	var req struct{ Code string `json:"code" binding:"required"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, auth.CodeInvalidInput, "code 不能为空")
		return
	}
	p, err := h.svc.BindWeChat(c.Request.Context(), uid, req.Code)
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, p)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	_ = uid
	// Token is in Authorization header; service blacklists its jti.
	raw := c.GetHeader("Authorization")
	if len(raw) > 7 {
		_ = h.svc.Logout(c.Request.Context(), raw[7:])
	}
	OK(c, gin.H{"logged_out": true})
}

func (h *AuthHandler) Me(c *gin.Context) {
	uid := middleware.UIDFrom(c)
	if uid == 0 {
		FailHTTP(c, 401, auth.CodeUnauthorized, "未登录")
		return
	}
	p, err := h.svc.Me(c.Request.Context(), uid)
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, p)
}

// ---- response helpers ----

func (h *AuthHandler) respond(c *gin.Context, res *auth.AuthResult, err error) {
	if err != nil {
		h.failBiz(c, err)
		return
	}
	OK(c, res)
}

// failBiz maps a service BizError to the envelope; 429/401-style codes get HTTP status.
func (h *AuthHandler) failBiz(c *gin.Context, err error) {
	if b, ok := auth.IsBizError(err); ok {
		switch b.Code {
		case auth.CodeSmsTooFrequent, auth.CodeSmsIpQuota:
			FailHTTP(c, 429, b.Code, b.Msg)
		case auth.CodeUnauthorized, auth.CodeTokenExpired, auth.CodeTokenRevoked:
			FailHTTP(c, 401, b.Code, b.Msg)
		default:
			Fail(c, b.Code, b.Msg)
		}
		return
	}
	Fail(c, auth.CodeInternal, "服务异常")
}
