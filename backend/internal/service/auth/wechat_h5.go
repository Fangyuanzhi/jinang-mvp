package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"

	"github.com/jinang/mvp-backend/internal/config"
)

// wechatH5Client implements WeChatH5Client against the Open Platform oauth2 endpoints.
type wechatH5Client struct {
	cfg    config.WechatConfig
	client *http.Client
}

// NewWeChatH5Client returns a WeChat Open Platform (H5 scan) client.
func NewWeChatH5Client(cfg config.WechatConfig) WeChatH5Client {
	return &wechatH5Client{
		cfg:    cfg,
		client: &http.Client{Timeout: 8 * time.Second},
	}
}

func (w *wechatH5Client) QrCode(ctx context.Context) (string, string, error) {
	if w.cfg.OPAppID == "" || w.cfg.OPAppSecret == "" {
		return "", "", bizError(CodeWxConfigMissing, "微信开放平台未配置")
	}
	state := uuid.NewString()
	// Redirect URI must be registered on the Open Platform; we expose
	// /api/v1/auth/wx/h5/callback as the canonical target.
	q := url.Values{
		"appid":         {w.cfg.OPAppID},
		"redirect_uri":  {"https://example.com/api/v1/auth/wx/h5/callback"},
		"response_type": {"code"},
		"scope":         {"snsapi_login"},
		"state":         {state},
	}
	u := "https://open.weixin.qq.com/connect/qrconnect?" + q.Encode() + "#wechat_redirect"
	return state, u, nil
}

func (w *wechatH5Client) Callback(ctx context.Context, code string) (string, string, error) {
	if w.cfg.OPAppID == "" || w.cfg.OPAppSecret == "" {
		return "", "", bizError(CodeWxConfigMissing, "微信开放平台未配置")
	}
	u := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
		w.cfg.OPAppID, w.cfg.OPAppSecret, code,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", "", err
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	var out struct {
		OpenID  string `json:"openid"`
		UnionID string `json:"unionid"`
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	if out.ErrCode != 0 {
		return "", "", bizError(CodeWxCodeInvalid, fmt.Sprintf("微信回调失败: %d %s", out.ErrCode, out.ErrMsg))
	}
	return out.OpenID, out.UnionID, nil
}
